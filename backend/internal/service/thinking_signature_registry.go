package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/tidwall/gjson"
)

// Issued thinking-signature registry.
//
// Anthropic binds a thinking block's signature to the organization that issued it,
// so a legitimate conversation that moves to another upstream account gets a 400
// "Invalid `signature` in `thinking` block". The signature rectifier rescues those
// requests by retrying with thinking turned into text. That same rescue also turns
// forged signatures into a 200, which is not what the official API does.
//
// The registry remembers a short hash of every signature this gateway has handed to
// a client. A group with strict_thinking_signatures then rectifies only when every
// signature in the failing request is one we issued; otherwise the upstream 400 is
// returned unchanged. Everything here is best effort and fails open: a registry
// problem must never fail a request or block a stream.

// ThinkingSignatureStore persists issued-signature hashes (Redis in production).
type ThinkingSignatureStore interface {
	// MarkIssued stores every hash with the given TTL.
	MarkIssued(ctx context.Context, hashes []string, ttl time.Duration) error
	// CountIssued returns how many of the given distinct hashes are stored.
	CountIssued(ctx context.Context, hashes []string) (int, error)
}

const (
	// thinkingSignatureHashBytes is how much of the SHA-256 digest is kept (hex encoded).
	thinkingSignatureHashBytes = 16

	thinkingSignatureRecordQueueSize       = 8192
	thinkingSignatureRecordBatchSize       = 256
	thinkingSignatureRecordFlushInterval   = 50 * time.Millisecond
	thinkingSignatureSettingsRefreshEvery  = 30 * time.Second
	thinkingSignatureStoreWriteTimeout     = 3 * time.Second
	thinkingSignatureStoreLookupTimeout    = 500 * time.Millisecond
	thinkingSignatureSettingsLoadTimeout   = 3 * time.Second
	thinkingSignatureStopTimeout           = 5 * time.Second
	thinkingSignatureWarnInterval          = time.Minute
	maxThinkingSignaturesPerResponse       = 256
	maxThinkingSignatureAccumulateBytes    = 256 << 10
	maxThinkingSignaturesCheckedPerRequest = 4096
	thinkingSignatureDefaultTTL            = time.Duration(DefaultSignatureRegistryTTLDays) * 24 * time.Hour
	thinkingSignatureRegistryLogComponent  = "service.thinking_signature_registry"
)

// Decision reasons (logged; also asserted in tests).
const (
	ThinkingSignatureReasonStrictOff         = "strict_off"
	ThinkingSignatureReasonNoSignatures      = "no_signatures"
	ThinkingSignatureReasonUnavailable       = "registry_unavailable"
	ThinkingSignatureReasonRecordingDisabled = "recording_disabled"
	ThinkingSignatureReasonLookupFailed      = "lookup_failed"
	ThinkingSignatureReasonRecentLoss        = "recent_record_loss"
	ThinkingSignatureReasonTooMany           = "too_many_signatures"
	ThinkingSignatureReasonAllKnown          = "all_known"
	ThinkingSignatureReasonUnknown           = "unknown_signature"
)

// HashThinkingSignature returns the short registry hash of a signature
// (first 16 bytes of SHA-256, hex encoded).
func HashThinkingSignature(signature string) string {
	sum := sha256.Sum256([]byte(signature))
	return hex.EncodeToString(sum[:thinkingSignatureHashBytes])
}

// ThinkingSignatureRegistry records issued signature hashes asynchronously and
// answers whether a request's signatures were all issued by this gateway.
type ThinkingSignatureRegistry struct {
	store          ThinkingSignatureStore
	settingService *SettingService

	queue chan string

	recordDisabled atomic.Bool
	ttl            atomic.Int64
	dropped        atomic.Uint64
	lastWarnAt     atomic.Int64
	// lastLossAt is when a hash we issued was last lost (queue full or store
	// write failed). Within one TTL of a loss an unknown signature may be ours,
	// so strict groups fall back to the rectifier.
	lastLossAt atomic.Int64

	now func() time.Time

	startOnce sync.Once
	started   atomic.Bool
	stopOnce  sync.Once
	stopCh    chan struct{}
	doneCh    chan struct{}
}

// NewThinkingSignatureRegistry builds the registry and starts its background writer.
// A nil store yields a registry that records nothing and always fails open.
func NewThinkingSignatureRegistry(store ThinkingSignatureStore, settingService *SettingService) *ThinkingSignatureRegistry {
	r := newThinkingSignatureRegistry(store, settingService)
	r.start()
	return r
}

func newThinkingSignatureRegistry(store ThinkingSignatureStore, settingService *SettingService) *ThinkingSignatureRegistry {
	r := &ThinkingSignatureRegistry{
		store:          store,
		settingService: settingService,
		queue:          make(chan string, thinkingSignatureRecordQueueSize),
		now:            time.Now,
		stopCh:         make(chan struct{}),
		doneCh:         make(chan struct{}),
	}
	r.ttl.Store(int64(thinkingSignatureDefaultTTL))
	return r
}

func (r *ThinkingSignatureRegistry) start() {
	if r == nil || r.store == nil {
		return
	}
	r.startOnce.Do(func() {
		r.started.Store(true)
		go r.run()
	})
}

// Stop flushes queued hashes and stops the background writer.
func (r *ThinkingSignatureRegistry) Stop() {
	if r == nil {
		return
	}
	r.stopOnce.Do(func() {
		close(r.stopCh)
		if !r.started.Load() {
			return
		}
		select {
		case <-r.doneCh:
		case <-time.After(thinkingSignatureStopTimeout):
		}
	})
}

// RecordingEnabled reports whether the gateway should collect signatures at all.
// It reads only an atomic flag, so it is safe on the streaming hot path.
func (r *ThinkingSignatureRegistry) RecordingEnabled() bool {
	return r != nil && r.store != nil && !r.recordDisabled.Load()
}

// RecordSignature queues a signature hash for storage. It never blocks: when the
// queue is full the hash is dropped and a warning is logged at most once a minute.
func (r *ThinkingSignatureRegistry) RecordSignature(signature string) {
	if signature == "" || !r.RecordingEnabled() {
		return
	}
	r.enqueue(HashThinkingSignature(signature))
}

func (r *ThinkingSignatureRegistry) enqueue(hash string) {
	select {
	case r.queue <- hash:
	default:
		n := r.dropped.Add(1)
		r.noteLoss()
		r.warnf("[ThinkingSignatureRegistry] record queue full, dropping signature hashes (dropped_total=%d)", n)
	}
}

func (r *ThinkingSignatureRegistry) run() {
	defer close(r.doneCh)
	r.refreshSettings()

	flushTicker := time.NewTicker(thinkingSignatureRecordFlushInterval)
	defer flushTicker.Stop()
	settingsTicker := time.NewTicker(thinkingSignatureSettingsRefreshEvery)
	defer settingsTicker.Stop()

	batch := make([]string, 0, thinkingSignatureRecordBatchSize)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		r.write(batch)
		batch = batch[:0]
	}
	for {
		select {
		case h := <-r.queue:
			batch = append(batch, h)
			if len(batch) >= thinkingSignatureRecordBatchSize {
				flush()
			}
		case <-flushTicker.C:
			flush()
		case <-settingsTicker.C:
			r.refreshSettings()
		case <-r.stopCh:
			for {
				select {
				case h := <-r.queue:
					batch = append(batch, h)
					if len(batch) >= thinkingSignatureRecordBatchSize {
						flush()
					}
				default:
					flush()
					return
				}
			}
		}
	}
}

func (r *ThinkingSignatureRegistry) write(hashes []string) {
	ctx, cancel := context.WithTimeout(context.Background(), thinkingSignatureStoreWriteTimeout)
	defer cancel()
	if err := r.store.MarkIssued(ctx, hashes, time.Duration(r.ttl.Load())); err != nil {
		r.noteLoss()
		r.warnf("[ThinkingSignatureRegistry] failed to store %d signature hashes: %v", len(hashes), err)
	}
}

func (r *ThinkingSignatureRegistry) noteLoss() {
	r.lastLossAt.Store(r.now().UnixNano())
}

// lossWithinTTL reports whether an issued hash was lost recently enough that it
// could still be presented by a client.
func (r *ThinkingSignatureRegistry) lossWithinTTL() bool {
	last := r.lastLossAt.Load()
	return last != 0 && r.now().UnixNano()-last < r.ttl.Load()
}

func (r *ThinkingSignatureRegistry) refreshSettings() {
	if r.settingService == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), thinkingSignatureSettingsLoadTimeout)
	defer cancel()
	settings, err := r.settingService.GetRectifierSettings(ctx)
	if err != nil {
		// Keep the last known values.
		return
	}
	r.applySettings(settings)
}

func (r *ThinkingSignatureRegistry) applySettings(settings *RectifierSettings) {
	r.recordDisabled.Store(!settings.IsSignatureRegistryRecordEnabled())
	r.ttl.Store(int64(time.Duration(settings.EffectiveSignatureRegistryTTLDays()) * 24 * time.Hour))
}

func (r *ThinkingSignatureRegistry) warnf(format string, args ...any) {
	now := r.now().UnixNano()
	last := r.lastWarnAt.Load()
	if last != 0 && now-last < int64(thinkingSignatureWarnInterval) {
		return
	}
	if !r.lastWarnAt.CompareAndSwap(last, now) {
		return
	}
	logger.LegacyPrintf(thinkingSignatureRegistryLogComponent, format, args...)
}

// ThinkingSignatureDecision is the outcome of the strict signature check.
type ThinkingSignatureDecision struct {
	// Rectify is true when the signature rectifier should run as usual; false means
	// the upstream 400 must be returned to the client unchanged.
	Rectify bool
	Reason  string
	// Checked and Unknown count distinct signatures; Unknown is only set on reject.
	Checked int
	Unknown int
}

// DecideSignatureRectify decides whether a thinking-signature 400 may be rectified.
//
//   - strict off: rectify (exactly today's behaviour, no lookup)
//   - no signatures in the sent request: rectify
//   - registry unavailable / recording disabled / lookup error: rectify (fail open)
//   - an issued hash was lost within the last TTL: rectify (fail open)
//   - every signature known: rectify
//   - any signature unknown: do not rectify
func (r *ThinkingSignatureRegistry) DecideSignatureRectify(ctx context.Context, strict bool, sentBody []byte) ThinkingSignatureDecision {
	if !strict {
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonStrictOff}
	}
	signatures := ExtractRequestThinkingSignatures(sentBody)
	if len(signatures) == 0 {
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonNoSignatures}
	}
	if r == nil || r.store == nil {
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonUnavailable, Checked: len(signatures)}
	}
	if r.recordDisabled.Load() {
		// Without recording the registry cannot vouch for anything; behave as before.
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonRecordingDisabled, Checked: len(signatures)}
	}
	if r.lossWithinTTL() {
		// Some of our own signatures may be missing from the store; keep today's behaviour.
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonRecentLoss, Checked: len(signatures)}
	}
	if len(signatures) > maxThinkingSignaturesCheckedPerRequest {
		// Unbounded lookups are not worth it; keep today's behaviour.
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonTooMany, Checked: len(signatures)}
	}
	hashes := make([]string, 0, len(signatures))
	for _, sig := range signatures {
		hashes = append(hashes, HashThinkingSignature(sig))
	}
	hashes = dedupeStrings(hashes)

	lookupCtx, cancel := context.WithTimeout(contextWithoutCancel(ctx), thinkingSignatureStoreLookupTimeout)
	defer cancel()
	known, err := r.store.CountIssued(lookupCtx, hashes)
	if err != nil {
		r.warnf("[ThinkingSignatureRegistry] signature lookup failed, falling back to rectifier: %v", err)
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonLookupFailed, Checked: len(hashes)}
	}
	if known >= len(hashes) {
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonAllKnown, Checked: len(hashes)}
	}
	return ThinkingSignatureDecision{Rectify: false, Reason: ThinkingSignatureReasonUnknown, Checked: len(hashes), Unknown: len(hashes) - known}
}

func contextWithoutCancel(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return context.WithoutCancel(ctx)
}

// ExtractRequestThinkingSignatures returns every non-empty signature of a
// `thinking` block in messages[].content[] of an Anthropic Messages request body.
func ExtractRequestThinkingSignatures(body []byte) []string {
	if len(body) == 0 || !bytes.Contains(body, thinkingSignatureFieldBytes) {
		return nil
	}
	var out []string
	gjson.GetBytes(body, "messages").ForEach(func(_, msg gjson.Result) bool {
		content := msg.Get("content")
		if !content.IsArray() {
			return true
		}
		content.ForEach(func(_, block gjson.Result) bool {
			if block.Get("type").String() != "thinking" {
				return true
			}
			sig := block.Get("signature")
			if sig.Type == gjson.String && sig.Str != "" {
				out = append(out, sig.Str)
			}
			return true
		})
		return true
	})
	return out
}

// ExtractResponseThinkingSignatures returns every non-empty signature of a
// `thinking` block in content[] of a non-streaming Anthropic Messages response.
func ExtractResponseThinkingSignatures(body []byte) []string {
	if len(body) == 0 || !bytes.Contains(body, thinkingSignatureFieldBytes) {
		return nil
	}
	var out []string
	gjson.GetBytes(body, "content").ForEach(func(_, block gjson.Result) bool {
		if block.Get("type").String() != "thinking" {
			return true
		}
		sig := block.Get("signature")
		if sig.Type == gjson.String && sig.Str != "" {
			out = append(out, sig.Str)
			if len(out) >= maxThinkingSignaturesPerResponse {
				return false
			}
		}
		return true
	})
	return out
}

var (
	thinkingSignatureFieldBytes       = []byte(`"signature"`)
	thinkingSignatureContentStopBytes = []byte(`content_block_stop`)
)

// thinkingSignatureStreamCollector assembles thinking signatures from Anthropic SSE
// event payloads (the JSON after "data:"). A signature can arrive on the
// content_block_start thinking block and/or in one or more signature_delta events;
// pieces are concatenated per block index and emitted on content_block_stop (or
// Finish for a stream that ends without one).
//
// Observe is cheap for the common case: events that mention neither "signature"
// nor (while a block is pending) content_block_stop are skipped with a byte scan.
type thinkingSignatureStreamCollector struct {
	emit    func(signature string)
	pending map[int64][]byte
	emitted int
}

func newThinkingSignatureStreamCollector(emit func(signature string)) *thinkingSignatureStreamCollector {
	return &thinkingSignatureStreamCollector{emit: emit}
}

// newThinkingSignatureRecorder returns a collector feeding the registry, or nil when
// recording does not apply (registry off, non-Anthropic account, non-Claude model).
func (s *GatewayService) newThinkingSignatureRecorder(account *Account, model string) *thinkingSignatureStreamCollector {
	if s == nil || !s.shouldRecordThinkingSignatures(account, model) {
		return nil
	}
	reg := s.thinkingSignatureRegistry
	return newThinkingSignatureStreamCollector(reg.RecordSignature)
}

func (s *GatewayService) shouldRecordThinkingSignatures(account *Account, model string) bool {
	if s == nil || !s.thinkingSignatureRegistry.RecordingEnabled() {
		return false
	}
	if account == nil || account.Platform != PlatformAnthropic {
		return false
	}
	return ResolveThinkingProtocol(model) == ThinkingProtocolAnthropicStrict
}

// recordResponseThinkingSignatures records signatures from a non-streaming response body.
func (s *GatewayService) recordResponseThinkingSignatures(account *Account, model string, body []byte) {
	if !s.shouldRecordThinkingSignatures(account, model) {
		return
	}
	for _, sig := range ExtractResponseThinkingSignatures(body) {
		s.thinkingSignatureRegistry.RecordSignature(sig)
	}
}

// Observe inspects one SSE data payload. Safe to call on a nil collector.
func (c *thinkingSignatureStreamCollector) Observe(data []byte) {
	if c == nil || len(data) == 0 {
		return
	}
	hasSignature := bytes.Contains(data, thinkingSignatureFieldBytes)
	if !hasSignature && (len(c.pending) == 0 || !bytes.Contains(data, thinkingSignatureContentStopBytes)) {
		return
	}
	switch gjson.GetBytes(data, "type").String() {
	case "content_block_start":
		block := gjson.GetBytes(data, "content_block")
		if block.Get("type").String() != "thinking" {
			return
		}
		idx := gjson.GetBytes(data, "index").Int()
		if sig := block.Get("signature"); sig.Type == gjson.String && sig.Str != "" {
			c.appendPiece(idx, sig.Str)
		}
	case "content_block_delta":
		delta := gjson.GetBytes(data, "delta")
		if delta.Get("type").String() != "signature_delta" {
			return
		}
		if sig := delta.Get("signature"); sig.Type == gjson.String && sig.Str != "" {
			c.appendPiece(gjson.GetBytes(data, "index").Int(), sig.Str)
		}
	case "content_block_stop":
		c.finishBlock(gjson.GetBytes(data, "index").Int())
	}
}

// ObserveString is Observe for string payloads.
func (c *thinkingSignatureStreamCollector) ObserveString(data string) {
	if c == nil || data == "" {
		return
	}
	if !strings.Contains(data, `"signature"`) &&
		(len(c.pending) == 0 || !strings.Contains(data, "content_block_stop")) {
		return
	}
	c.Observe([]byte(data))
}

func (c *thinkingSignatureStreamCollector) appendPiece(idx int64, piece string) {
	if c.pending == nil {
		c.pending = make(map[int64][]byte, 1)
	}
	if len(c.pending) >= maxThinkingSignaturesPerResponse {
		if _, ok := c.pending[idx]; !ok {
			return
		}
	}
	cur := c.pending[idx]
	if len(cur)+len(piece) > maxThinkingSignatureAccumulateBytes {
		// Not a real signature; stop tracking this block.
		delete(c.pending, idx)
		return
	}
	c.pending[idx] = append(cur, piece...)
}

func (c *thinkingSignatureStreamCollector) finishBlock(idx int64) {
	sig, ok := c.pending[idx]
	if !ok {
		return
	}
	delete(c.pending, idx)
	c.emitSignature(sig)
}

// Finish emits signatures of blocks that never saw content_block_stop. Safe on nil.
func (c *thinkingSignatureStreamCollector) Finish() {
	if c == nil || len(c.pending) == 0 {
		return
	}
	for idx, sig := range c.pending {
		delete(c.pending, idx)
		c.emitSignature(sig)
	}
}

func (c *thinkingSignatureStreamCollector) emitSignature(sig []byte) {
	if len(sig) == 0 || c.emitted >= maxThinkingSignaturesPerResponse || c.emit == nil {
		return
	}
	c.emitted++
	c.emit(string(sig))
}

// strictThinkingSignatureDecision applies the group's strict_thinking_signatures
// policy to a thinking-signature 400. Out-of-scope requests (non-Anthropic account,
// non-Claude model) always rectify as before.
func (s *GatewayService) strictThinkingSignatureDecision(ctx context.Context, account *Account, model string, sentBody []byte) ThinkingSignatureDecision {
	// Bedrock responses are not recorded, so the registry cannot vouch for them.
	if account == nil || account.Platform != PlatformAnthropic || account.IsBedrock() || ResolveThinkingProtocol(model) != ThinkingProtocolAnthropicStrict {
		return ThinkingSignatureDecision{Rectify: true, Reason: ThinkingSignatureReasonStrictOff}
	}
	strict := false
	if ctx != nil {
		if group, ok := ctx.Value(ctxkey.Group).(*Group); ok && group != nil {
			strict = group.StrictThinkingSignatures
		}
	}
	var registry *ThinkingSignatureRegistry
	if s != nil {
		registry = s.thinkingSignatureRegistry
	}
	return registry.DecideSignatureRectify(ctx, strict, sentBody)
}
