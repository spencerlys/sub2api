package service

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/tidwall/gjson"
)

// Anthropic reporting that a model does not exist (404 not_found_error
// "model: <name>") is usually a platform fact, but not always: some accounts
// get it for a model that works on others (plan or verification gated), and a
// new model can reach accounts at different times. Hiding a model
// platform-wide is therefore opt-in: gateway.anthropic_model_not_found_min_accounts
// defaults to 0, and then nothing is recorded, read or marked.
//
// When enabled, each definitive 404 is recorded per (model, account) together
// with the client request it came from. The model is marked platform-wide only
// when at least min_accounts distinct accounts, reached by at least two
// distinct client requests, got it within gateway.anthropic_model_not_found_ttl
// and no Anthropic account served it within
// gateway.anthropic_model_not_found_success_lookback. A model no Anthropic
// account was ever seen serving is marked for at most
// gateway.anthropic_model_not_found_unserved_mark_ttl. A success clears any
// mark at once. Marked models are answered locally with the same 404, so the
// retired model is not probed again through other accounts. Redis errors fail
// open (behave as if nothing were recorded).
//
// Independent of this setting, a request whose every candidate account is
// excluded only by its own model-not-found cooldown is answered with
// Anthropic's 404 instead of 503 (AnthropicModelNotFoundOnAllCandidates): that
// is per-group state and hides nothing.

// PlatformModelNotFoundRecord is one account's definitive 404 for a model.
type PlatformModelNotFoundRecord struct {
	Platform  string
	Model     string
	AccountID int64
	// RequestID identifies the client request; marks need several distinct ones.
	RequestID string
	// Until is how long the record lives and the mark lifetime for a model
	// that was served before.
	Until time.Time
	// UnservedUntil is the mark lifetime for a model no account was ever seen
	// serving (zero = never mark such a model).
	UnservedUntil time.Time
	MinAccounts   int
	MinRequests   int
}

// PlatformModelNotFoundResult reports the live records after a 404 was recorded.
type PlatformModelNotFoundResult struct {
	Accounts int
	Requests int
	Marked   bool
	Until    time.Time
}

// PlatformModelUnavailableStore persists per-account definitive 404s, recent
// successes and the resulting platform-wide marks. Implemented by the Redis
// temp-unschedulable cache.
type PlatformModelUnavailableStore interface {
	// RecordPlatformModelNotFound records one account's 404 and marks the
	// model platform-wide when the record's thresholds are met and the model
	// was not served within the success lookback.
	RecordPlatformModelNotFound(ctx context.Context, rec PlatformModelNotFoundRecord) (PlatformModelNotFoundResult, error)
	// RecordPlatformModelServed records a success for lookback (0 = do not
	// record a recent success), remembers that the model was served at all,
	// and clears the platform-wide mark and 404 records of model. It reports
	// whether a mark was cleared.
	RecordPlatformModelServed(ctx context.Context, platform, model string, lookback time.Duration) (bool, error)
	ListPlatformModelsUnavailable(ctx context.Context, platform string) (map[string]time.Time, error)
	// ClearPlatformModelUnavailable removes the mark and 404 records of model.
	ClearPlatformModelUnavailable(ctx context.Context, platform, model string) (bool, error)
}

const (
	// anthropicModelNotFoundSnapshotTTL bounds how stale the in-process copy of
	// the platform-wide set may be (one Redis read per instance per period).
	anthropicModelNotFoundSnapshotTTL = 10 * time.Second
	// anthropicModelNotFoundReadTimeout keeps a slow Redis from delaying requests.
	anthropicModelNotFoundReadTimeout = 300 * time.Millisecond
	// anthropicModelNotFoundMinRequests: the accounts behind a mark must have
	// been reached by at least this many distinct client requests, so one
	// request failing over across accounts can never mark a model by itself.
	anthropicModelNotFoundMinRequests = 2
	// anthropicModelServedWriteInterval throttles success writes per model per
	// process; a success for a currently marked model is written at once.
	anthropicModelServedWriteInterval = 10 * time.Minute
	anthropicModelServedWriteTimeout  = 2 * time.Second
	// anthropicModelServedWritesMax bounds the per-model throttle map.
	anthropicModelServedWritesMax = 1024
)

type anthropicModelNotFoundSnapshot struct {
	models    map[string]time.Time
	fetchedAt time.Time
}

type anthropicModelNotFoundRegistry struct {
	store PlatformModelUnavailableStore

	// snapshot is read lock-free on the request path; a stale one is served
	// while a single background refresh runs.
	snapshot   atomic.Pointer[anthropicModelNotFoundSnapshot]
	loadMu     sync.Mutex  // serializes the first-ever (blocking) load
	refreshing atomic.Bool // single-flight guard for background refreshes
	edits      atomic.Uint64

	servedMu     sync.Mutex
	servedWrites map[string]time.Time
}

// cachedMarked reports whether model is in the cached snapshot (no I/O).
func (r *anthropicModelNotFoundRegistry) cachedMarked(model string) bool {
	snap := r.snapshot.Load()
	if snap == nil {
		return false
	}
	_, ok := snap.models[model]
	return ok
}

// claimServedWrite reports whether a success write for model is due now and,
// if so, reserves it. The map is bounded: when full, entries past the
// throttle interval are dropped, and if that is not enough it starts over.
func (r *anthropicModelNotFoundRegistry) claimServedWrite(model string, force bool, now time.Time) bool {
	r.servedMu.Lock()
	defer r.servedMu.Unlock()
	if r.servedWrites == nil {
		r.servedWrites = map[string]time.Time{}
	}
	last, ok := r.servedWrites[model]
	if ok && !force && now.Sub(last) < anthropicModelServedWriteInterval {
		return false
	}
	if !ok && len(r.servedWrites) >= anthropicModelServedWritesMax {
		for name, at := range r.servedWrites {
			if now.Sub(at) >= anthropicModelServedWriteInterval {
				delete(r.servedWrites, name)
			}
		}
		if len(r.servedWrites) >= anthropicModelServedWritesMax {
			r.servedWrites = map[string]time.Time{}
		}
	}
	r.servedWrites[model] = now
	return true
}

func (r *anthropicModelNotFoundRegistry) releaseServedWrite(model string) {
	r.servedMu.Lock()
	delete(r.servedWrites, model)
	r.servedMu.Unlock()
}

func (r *anthropicModelNotFoundRegistry) fetch(base context.Context) *anthropicModelNotFoundSnapshot {
	readCtx, cancel := context.WithTimeout(base, anthropicModelNotFoundReadTimeout)
	defer cancel()
	models, err := r.store.ListPlatformModelsUnavailable(readCtx, PlatformAnthropic)
	if err != nil {
		// Fail open: behave as if nothing were recorded until the next refresh.
		slog.Warn("anthropic_model_not_found_list_failed", "error", err)
		models = nil
	}
	return &anthropicModelNotFoundSnapshot{models: models, fetchedAt: time.Now()}
}

// models returns the cached platform-wide set. Only the first-ever call waits
// for Redis (bounded by the read timeout); afterwards a stale snapshot is
// returned at once and refreshed in the background.
func (r *anthropicModelNotFoundRegistry) models(ctx context.Context) map[string]time.Time {
	snap := r.snapshot.Load()
	if snap == nil {
		r.loadMu.Lock()
		snap = r.snapshot.Load()
		if snap == nil {
			snap = r.fetch(context.WithoutCancel(ctx))
			r.snapshot.Store(snap)
		}
		r.loadMu.Unlock()
		return snap.models
	}
	if time.Since(snap.fetchedAt) >= anthropicModelNotFoundSnapshotTTL {
		r.refreshAsync()
	}
	return snap.models
}

func (r *anthropicModelNotFoundRegistry) refreshAsync() {
	if !r.refreshing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer r.refreshing.Store(false)
		edits := r.edits.Load()
		snap := r.fetch(context.Background())
		if r.edits.Load() != edits {
			// A local mark or clear landed while reading: keep it; the snapshot
			// stays stale, so the next request refreshes again.
			return
		}
		r.snapshot.Store(snap)
	}()
}

// apply records a local mark (until non-zero) or clear in the snapshot so this
// instance sees it at once.
func (r *anthropicModelNotFoundRegistry) apply(model string, until time.Time) {
	r.edits.Add(1)
	for {
		old := r.snapshot.Load()
		if old == nil {
			return // the first load reads the store anyway
		}
		next := make(map[string]time.Time, len(old.models)+1)
		for name, at := range old.models {
			next[name] = at
		}
		if until.IsZero() {
			delete(next, model)
		} else {
			next[model] = until
		}
		if r.snapshot.CompareAndSwap(old, &anthropicModelNotFoundSnapshot{models: next, fetchedAt: old.fetchedAt}) {
			return
		}
	}
}

// SetPlatformModelUnavailableStore wires the optional platform-wide store.
func (s *RateLimitService) SetPlatformModelUnavailableStore(store PlatformModelUnavailableStore) {
	if store == nil {
		s.anthropicModelNotFound = nil
		return
	}
	s.anthropicModelNotFound = &anthropicModelNotFoundRegistry{store: store}
}

// anthropicModelNotFoundEnabled reports whether platform-wide marking is on:
// a store is wired, the record TTL is positive and min_accounts is at least 1.
func (s *RateLimitService) anthropicModelNotFoundEnabled() bool {
	return s != nil && s.cfg != nil && s.anthropicModelNotFound != nil &&
		s.cfg.Gateway.AnthropicModelNotFoundTTL > 0 && s.cfg.Gateway.AnthropicModelNotFoundMinAccounts > 0
}

func (s *RateLimitService) anthropicModelSuccessLookback() time.Duration {
	if s == nil || s.cfg == nil || s.cfg.Gateway.AnthropicModelNotFoundSuccessLookback < 0 {
		return 0
	}
	return s.cfg.Gateway.AnthropicModelNotFoundSuccessLookback
}

// anthropicNotFoundModels returns the live platform-wide set (nil when the
// feature is off or Redis failed). When off, no Redis read happens.
func (s *RateLimitService) anthropicNotFoundModels(ctx context.Context) map[string]time.Time {
	if !s.anthropicModelNotFoundEnabled() {
		return nil
	}
	models := s.anthropicModelNotFound.models(ctx)
	if len(models) == 0 {
		return nil
	}
	now := time.Now()
	live := make(map[string]time.Time, len(models))
	for model, until := range models {
		if until.After(now) {
			live[model] = until
		}
	}
	return live
}

// anthropicModelNotFoundRequestID identifies the client request behind ctx
// (the server-generated client request id, else the request id).
func anthropicModelNotFoundRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, _ := ctx.Value(ctxkey.ClientRequestID).(string); strings.TrimSpace(id) != "" {
		return strings.TrimSpace(id)
	}
	if id, _ := ctx.Value(ctxkey.RequestID).(string); strings.TrimSpace(id) != "" {
		return strings.TrimSpace(id)
	}
	return ""
}

// anthropicDefinitiveModelNotFound extracts <name> from Anthropic's exact
// "this model does not exist" answer: HTTP 404, error.type not_found_error and
// error.message exactly "model: <name>".
func anthropicDefinitiveModelNotFound(statusCode int, body []byte) (string, bool) {
	if statusCode != http.StatusNotFound || gjson.GetBytes(body, "error.type").String() != "not_found_error" {
		return "", false
	}
	const prefix = "model: "
	msg := gjson.GetBytes(body, "error.message").String()
	if !strings.HasPrefix(msg, prefix) {
		return "", false
	}
	model := msg[len(prefix):]
	if model == "" || strings.TrimSpace(model) != model || strings.ContainsAny(model, " \t\r\n") {
		return "", false
	}
	return model, true
}

// markAnthropicPlatformModelNotFound records an Anthropic OAuth/setup-token
// account's definitive 404 for exactly the model this gateway sent, and lets
// the store mark the model platform-wide once enough distinct accounts and
// client requests agree and nothing served it recently. Does nothing (no
// Redis access) while the feature is off. The per-account cooldown is written
// separately.
func (s *RateLimitService) markAnthropicPlatformModelNotFound(ctx context.Context, account *Account, requestedModel string, statusCode int, body []byte) {
	if !s.anthropicModelNotFoundEnabled() || account == nil || account.Platform != PlatformAnthropic || !account.IsAnthropicOAuthOrSetupToken() || account.IsPoolMode() {
		return
	}
	model, ok := anthropicDefinitiveModelNotFound(statusCode, body)
	if !ok {
		return
	}
	requestedModel = strings.TrimSpace(requestedModel)
	mapped := strings.TrimSpace(account.GetMappedModel(requestedModel))
	sent := false
	for _, candidate := range []string{requestedModel, mapped, claude.NormalizeModelID(requestedModel), claude.NormalizeModelID(mapped)} {
		if candidate != "" && candidate == model {
			sent = true
			break
		}
	}
	if !sent {
		return
	}
	requestID := anthropicModelNotFoundRequestID(ctx)
	if requestID == "" {
		// Distinct requests cannot be told apart: record nothing.
		return
	}
	now := time.Now()
	until := now.Add(s.cfg.Gateway.AnthropicModelNotFoundTTL)
	var unservedUntil time.Time
	if unserved := s.cfg.Gateway.AnthropicModelNotFoundUnservedMarkTTL; unserved > 0 {
		unservedUntil = now.Add(unserved)
		if unservedUntil.After(until) {
			unservedUntil = until
		}
	}
	rec := PlatformModelNotFoundRecord{
		Platform:      PlatformAnthropic,
		Model:         model,
		AccountID:     account.ID,
		RequestID:     requestID,
		Until:         until,
		UnservedUntil: unservedUntil,
		MinAccounts:   s.cfg.Gateway.AnthropicModelNotFoundMinAccounts,
		MinRequests:   anthropicModelNotFoundMinRequests,
	}
	res, err := s.anthropicModelNotFound.store.RecordPlatformModelNotFound(ctx, rec)
	if err != nil {
		slog.Warn("anthropic_model_not_found_record_failed", "model", model, "account_id", account.ID, "error", err)
		return
	}
	if !res.Marked || !res.Until.After(now) {
		slog.Info("anthropic_model_not_found_recorded", "model", model, "account_id", account.ID,
			"distinct_accounts", res.Accounts, "distinct_requests", res.Requests, "min_accounts", rec.MinAccounts)
		return
	}
	s.anthropicModelNotFound.apply(model, res.Until)
	slog.Warn("anthropic_model_not_found_marked_platform_wide", "model", model, "account_id", account.ID,
		"distinct_accounts", res.Accounts, "distinct_requests", res.Requests, "until", res.Until)
}

// NoteAnthropicModelServed records that an Anthropic account successfully
// served the given upstream model names. Writes are throttled per model per
// process and run off the request path; a success for a marked model clears
// the mark at once. Does nothing while the feature is off.
func (s *RateLimitService) NoteAnthropicModelServed(account *Account, models ...string) {
	if !s.anthropicModelNotFoundEnabled() || account == nil || account.Platform != PlatformAnthropic {
		return
	}
	registry := s.anthropicModelNotFound
	lookback := s.anthropicModelSuccessLookback()
	now := time.Now()
	seen := make(map[string]struct{}, len(models)*2)
	for _, raw := range models {
		raw = strings.TrimSpace(raw)
		for _, model := range []string{raw, claude.NormalizeModelID(raw)} {
			if model == "" {
				continue
			}
			if _, dup := seen[model]; dup {
				continue
			}
			seen[model] = struct{}{}
			if !registry.claimServedWrite(model, registry.cachedMarked(model), now) {
				continue
			}
			go func(model string) {
				ctx, cancel := context.WithTimeout(context.Background(), anthropicModelServedWriteTimeout)
				defer cancel()
				cleared, err := registry.store.RecordPlatformModelServed(ctx, PlatformAnthropic, model, lookback)
				if err != nil {
					registry.releaseServedWrite(model)
					slog.Warn("anthropic_model_served_record_failed", "model", model, "error", err)
					return
				}
				if cleared {
					registry.apply(model, time.Time{})
					slog.Warn("anthropic_model_not_found_cleared_by_success", "model", model, "account_id", account.ID)
				}
			}(model)
		}
	}
}

// AnthropicModelNotFoundMarks lists the live platform-wide marks straight from
// the store (admin view; works whether or not marking is enabled).
func (s *RateLimitService) AnthropicModelNotFoundMarks(ctx context.Context) (map[string]time.Time, error) {
	if s == nil || s.anthropicModelNotFound == nil {
		return map[string]time.Time{}, nil
	}
	return s.anthropicModelNotFound.store.ListPlatformModelsUnavailable(ctx, PlatformAnthropic)
}

// ClearAnthropicModelNotFoundMark removes the platform-wide mark and the
// per-account 404 records of model. Other instances drop it within one
// snapshot period.
func (s *RateLimitService) ClearAnthropicModelNotFoundMark(ctx context.Context, model string) (bool, error) {
	model = strings.TrimSpace(model)
	if s == nil || s.anthropicModelNotFound == nil || model == "" {
		return false, nil
	}
	cleared, err := s.anthropicModelNotFound.store.ClearPlatformModelUnavailable(ctx, PlatformAnthropic, model)
	if err != nil {
		return false, err
	}
	s.anthropicModelNotFound.apply(model, time.Time{})
	if cleared {
		slog.Warn("anthropic_model_not_found_cleared_by_admin", "model", model)
	}
	return cleared, nil
}

// anthropicOAuthWireModel is the model name an Anthropic OAuth/setup-token
// account sends upstream for model, or "" when the account remaps it (the
// caller then cannot assume one upstream name for every candidate).
func anthropicOAuthWireModel(account *Account, model string) string {
	wire := claude.NormalizeModelID(model)
	if claude.NormalizeModelID(account.GetMappedModel(model)) != wire {
		return ""
	}
	return wire
}

// anthropicModelNotFoundCandidates lists the accounts plain Anthropic scheduling
// would consider for model. ok=false when the request is not plain Anthropic
// scheduling (composite pool, Claude Code fallback group) or listing failed.
func (s *GatewayService) anthropicModelNotFoundCandidates(ctx context.Context, groupID *int64, model string) ([]*Account, bool) {
	if GenericCompositePoolActive(ctx) {
		return nil, false
	}
	if _, resolvedGroupID, err := s.checkClaudeCodeRestriction(ctx, groupID); err != nil || derefGroupID(resolvedGroupID) != derefGroupID(groupID) {
		return nil, false
	}
	accounts, useMixed, err := s.listSchedulableAccounts(ctx, groupID, PlatformAnthropic, false)
	if err != nil {
		return nil, false
	}
	out := make([]*Account, 0, len(accounts))
	for i := range accounts {
		acc := &accounts[i]
		if !s.gatewaySchedulingPlatformMatchesAccount(ctx, acc, PlatformAnthropic, useMixed) || !s.gatewaySchedulingModelSupported(ctx, acc, model) {
			continue
		}
		out = append(out, acc)
	}
	return out, len(out) > 0
}

// AnthropicModelNotFoundForRequest reports whether a plain Anthropic request
// must be answered locally with 404 because Anthropic already said the model
// does not exist. schedModel is the model scheduling matches accounts on,
// sendModel the name forwarded (after group channel mapping). It only
// short-circuits when every candidate is an Anthropic OAuth/setup-token account
// that would send the same recorded upstream name; otherwise it fails open.
func (s *GatewayService) AnthropicModelNotFoundForRequest(ctx context.Context, groupID *int64, schedModel, sendModel string) (string, bool) {
	if s == nil || s.rateLimitService == nil {
		return "", false
	}
	notFound := s.rateLimitService.anthropicNotFoundModels(ctx)
	if len(notFound) == 0 {
		return "", false
	}
	wire := claude.NormalizeModelID(strings.TrimSpace(sendModel))
	if _, hit := notFound[wire]; !hit {
		return "", false
	}
	candidates, ok := s.anthropicModelNotFoundCandidates(ctx, groupID, strings.TrimSpace(schedModel))
	if !ok {
		return "", false
	}
	for _, acc := range candidates {
		if acc.Platform != PlatformAnthropic || !acc.IsAnthropicOAuthOrSetupToken() || acc.IsPoolMode() {
			return "", false
		}
		if anthropicOAuthWireModel(acc, strings.TrimSpace(sendModel)) != wire {
			return "", false
		}
	}
	return wire, true
}

// anthropicModelNotFoundQuorumCandidates lists every active, schedulable
// account in the group that could serve model, ignoring transient state (rate
// limit windows, temporary pauses, scheduling thresholds). The quorum is judged
// against this list: accounts that serve the model but are cooling down must
// keep the answer a capacity error, never a model 404.
func (s *GatewayService) anthropicModelNotFoundQuorumCandidates(ctx context.Context, groupID *int64, model string) ([]*Account, bool) {
	if GenericCompositePoolActive(ctx) || s.accountRepo == nil {
		return nil, false
	}
	if _, resolvedGroupID, err := s.checkClaudeCodeRestriction(ctx, groupID); err != nil || derefGroupID(resolvedGroupID) != derefGroupID(groupID) {
		return nil, false
	}
	// Scheduling decides whether Antigravity accounts join Anthropic requests.
	_, useMixed, err := s.listSchedulableAccounts(ctx, groupID, PlatformAnthropic, false)
	if err != nil {
		return nil, false
	}
	platforms := []string{PlatformAnthropic}
	if useMixed {
		platforms = append(platforms, PlatformAntigravity)
	}
	includeGrouped := groupID == nil && s.cfg != nil && s.cfg.UsesSharedSimpleModePool()
	accounts, err := s.accountRepo.ListModelAvailabilityCandidates(ctx, groupID, platforms, includeGrouped)
	if err != nil {
		return nil, false
	}
	out := make([]*Account, 0, len(accounts))
	for i := range accounts {
		acc := &accounts[i]
		if !s.gatewaySchedulingPlatformMatchesAccount(ctx, acc, PlatformAnthropic, useMixed) || !s.gatewaySchedulingModelSupported(ctx, acc, model) {
			continue
		}
		out = append(out, acc)
	}
	return out, len(out) > 0
}

// AnthropicModelNotFoundOnAllCandidates reports whether the accounts that could
// serve model are (by quorum) excluded by a cooldown written because Anthropic
// answered 404 not_found_error for it. Then the "no available accounts" outcome
// is really Anthropic's 404, not a capacity problem. Plan or entitlement
// rejections ("not available on your plan") never count: other accounts may
// serve the model. Returns the upstream model name to echo.
func (s *GatewayService) AnthropicModelNotFoundOnAllCandidates(ctx context.Context, groupID *int64, model string) (string, bool) {
	if s == nil {
		return "", false
	}
	candidates, ok := s.anthropicModelNotFoundQuorumCandidates(ctx, groupID, strings.TrimSpace(model))
	if !ok {
		return "", false
	}
	name := ""
	cooled := 0
	for _, acc := range candidates {
		key := ""
		for _, scope := range acc.modelRateLimitKeysForRequest(ctx, model) {
			if !acc.isRateLimitActiveForKey(scope) {
				continue
			}
			switch acc.modelRateLimitReason(scope) {
			case upstreamModelNotFoundReason, upstreamModelGoneReason:
				key = scope
			}
			if key != "" {
				break
			}
		}
		if key == "" {
			// Not cooled for a missing model: serving it, or blocked for another
			// reason (rate window, proxy down, plan-gated). Counts against the quorum.
			continue
		}
		if name != "" && name != key {
			return "", false
		}
		name = key
		cooled++
	}
	if !anthropicModelNotFoundQuorum(cooled, len(candidates)) {
		return "", false
	}
	return name, name != ""
}

// anthropicModelNotFoundQuorum is true when the "model does not exist"
// cooldowns cover the group: every candidate, or at least 3 of them and more
// than half. It is only consulted once no candidate could be selected, and the
// candidates include accounts in a transient pause, so a majority means most of
// the group's accounts were told the model does not exist. Requiring every
// candidate turned a retired model's 404 back into a 503 whenever a few
// accounts were down for unrelated reasons (proxy outage, token refresh).
func anthropicModelNotFoundQuorum(cooled, total int) bool {
	if cooled == 0 || total == 0 {
		return false
	}
	if cooled == total {
		return true
	}
	return cooled >= 3 && cooled*2 > total
}

// FilterAnthropicNotFoundModels drops models Anthropic reported as not
// existing from a model listing.
func (s *GatewayService) FilterAnthropicNotFoundModels(ctx context.Context, models []string) []string {
	if s == nil || s.rateLimitService == nil || len(models) == 0 {
		return models
	}
	notFound := s.rateLimitService.anthropicNotFoundModels(ctx)
	if len(notFound) == 0 {
		return models
	}
	out := make([]string, 0, len(models))
	for _, model := range models {
		base := normalizeClaudeCodeLongContextModel(model) // "[1m]" variants list the same upstream model
		if _, hit := notFound[base]; hit {
			continue
		}
		if _, hit := notFound[claude.NormalizeModelID(base)]; hit {
			continue
		}
		out = append(out, model)
	}
	return out
}
