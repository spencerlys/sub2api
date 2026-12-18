package service

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// Request-side half of the injected prompt usage offset (settings live in
// injected_prompt_usage_offset_settings.go).
//
// Forward decides once per upstream attempt whether an offset applies and puts
// an *injectedUsageAdjuster on the gin context. The response handlers rewrite
// only the usage numbers in the client-visible JSON/SSE with sjson (every other
// byte is left alone) and derive the billed usage from the rewritten numbers,
// so the client and the bill always see the same values.
//
// Bucket rules (offset = calibrated injected tokens):
//   - Client sent no cache_control anywhere: the official API would report no
//     cache buckets (the gateway's own breakpoints caused them), so usage is
//     reported and billed exactly as the official API would:
//     input = input + cache_read + cache_creation - offset, both caches 0.
//     This can bill more than the upstream-reported split (cache reads become
//     input); price parity with the official API is the requirement.
//   - Client sent cache_control: the injected blocks sit at the very start of
//     the prompt, inside any cached prefix: subtract from cache_read if it can
//     absorb the offset, else from cache_creation (1h part first, then 5m),
//     else from input.
//   - If the offset cannot be absorbed (total below the offset, or no bucket
//     large enough), nothing is changed. No bucket ever goes negative.
//
// Without an applicable offset (no entry, template hash mismatch, flag off)
// no adjuster exists, so usage is never folded without the offset.

const injectedUsageAdjusterKey = "injected_prompt_usage_adjuster"

type injectedUsageMode string

const (
	injectedUsageModeNone          injectedUsageMode = ""
	injectedUsageModeCollapse      injectedUsageMode = "collapse_to_input"
	injectedUsageModeCacheRead     injectedUsageMode = "cache_read"
	injectedUsageModeCacheCreation injectedUsageMode = "cache_creation"
	injectedUsageModeInput         injectedUsageMode = "input"
)

// injectedUsageCounts holds the prompt-side usage numbers of one usage object.
type injectedUsageCounts struct {
	Input         int
	CacheCreation int
	CacheRead     int
	Creation5m    int
	Creation1h    int
}

func (u injectedUsageCounts) creationTotal() int {
	if u.CacheCreation > 0 {
		return u.CacheCreation
	}
	return max(u.Creation5m, 0) + max(u.Creation1h, 0)
}

type injectedUsagePlan struct {
	mode injectedUsageMode
	// creationTTL is "1h" or "5m" when the cache_creation breakdown absorbs the offset.
	creationTTL string
}

// planInjectedUsageAdjustment picks where the offset is taken from.
func planInjectedUsageAdjustment(u injectedUsageCounts, offset int, clientCacheControl bool) (injectedUsagePlan, bool) {
	if offset <= 0 || u.Input < 0 || u.CacheRead < 0 || u.CacheCreation < 0 || u.Creation5m < 0 || u.Creation1h < 0 {
		return injectedUsagePlan{}, false
	}
	if !clientCacheControl {
		if u.Input+u.CacheRead+u.creationTotal() >= offset {
			return injectedUsagePlan{mode: injectedUsageModeCollapse}, true
		}
		return injectedUsagePlan{}, false
	}
	if u.CacheRead >= offset {
		return injectedUsagePlan{mode: injectedUsageModeCacheRead}, true
	}
	if u.creationTotal() >= offset {
		switch {
		case u.Creation1h >= offset:
			return injectedUsagePlan{mode: injectedUsageModeCacheCreation, creationTTL: "1h"}, true
		case u.Creation5m >= offset:
			return injectedUsagePlan{mode: injectedUsageModeCacheCreation, creationTTL: "5m"}, true
		case u.Creation1h == 0 && u.Creation5m == 0:
			return injectedUsagePlan{mode: injectedUsageModeCacheCreation}, true
		}
		// A breakdown exists but no part can absorb the offset; keep the
		// aggregate and its parts consistent by not touching them.
	}
	if u.Input >= offset {
		return injectedUsagePlan{mode: injectedUsageModeInput}, true
	}
	return injectedUsagePlan{}, false
}

// apply returns the adjusted counts. The plan must come from planInjectedUsageAdjustment.
func (p injectedUsagePlan) apply(u injectedUsageCounts, offset int) injectedUsageCounts {
	switch p.mode {
	case injectedUsageModeCollapse:
		return injectedUsageCounts{Input: u.Input + u.CacheRead + u.creationTotal() - offset}
	case injectedUsageModeCacheRead:
		u.CacheRead -= offset
	case injectedUsageModeCacheCreation:
		if u.CacheCreation > 0 {
			u.CacheCreation -= offset
		}
		switch p.creationTTL {
		case "1h":
			u.Creation1h -= offset
		case "5m":
			u.Creation5m -= offset
		}
	case injectedUsageModeInput:
		u.Input -= offset
	}
	return u
}

// injectedUsageFieldPresence records which usage fields a JSON usage object carries.
type injectedUsageFieldPresence struct {
	input, cacheCreation, cacheRead, creation5m, creation1h bool
}

func (p injectedUsageFieldPresence) any() bool {
	return p.input || p.cacheCreation || p.cacheRead || p.creation5m || p.creation1h
}

const (
	injectedUsageFieldInput         = "input_tokens"
	injectedUsageFieldCacheCreation = "cache_creation_input_tokens"
	injectedUsageFieldCacheRead     = "cache_read_input_tokens"
	injectedUsageFieldCreation5m    = "cache_creation.ephemeral_5m_input_tokens"
	injectedUsageFieldCreation1h    = "cache_creation.ephemeral_1h_input_tokens"
)

func readInjectedUsageField(usage gjson.Result, path string) (int, bool) {
	v := usage.Get(path)
	if !v.Exists() || v.Type != gjson.Number {
		return 0, false
	}
	return int(v.Int()), true
}

// readInjectedUsageCounts reads the usage object at prefix ("usage" or "message.usage").
func readInjectedUsageCounts(data []byte, prefix string) (injectedUsageCounts, injectedUsageFieldPresence) {
	var counts injectedUsageCounts
	var present injectedUsageFieldPresence
	usage := gjson.GetBytes(data, prefix)
	if !usage.IsObject() {
		return counts, present
	}
	counts.Input, present.input = readInjectedUsageField(usage, injectedUsageFieldInput)
	counts.CacheCreation, present.cacheCreation = readInjectedUsageField(usage, injectedUsageFieldCacheCreation)
	counts.CacheRead, present.cacheRead = readInjectedUsageField(usage, injectedUsageFieldCacheRead)
	counts.Creation5m, present.creation5m = readInjectedUsageField(usage, injectedUsageFieldCreation5m)
	counts.Creation1h, present.creation1h = readInjectedUsageField(usage, injectedUsageFieldCreation1h)
	return counts, present
}

// writeInjectedUsageCounts rewrites the present fields whose value changed.
// sjson replaces only the number literal, every other byte is kept.
func writeInjectedUsageCounts(data []byte, prefix string, before, after injectedUsageCounts, present injectedUsageFieldPresence) ([]byte, bool) {
	type field struct {
		present       bool
		path          string
		before, after int
	}
	fields := [...]field{
		{present.input, injectedUsageFieldInput, before.Input, after.Input},
		{present.cacheCreation, injectedUsageFieldCacheCreation, before.CacheCreation, after.CacheCreation},
		{present.cacheRead, injectedUsageFieldCacheRead, before.CacheRead, after.CacheRead},
		{present.creation5m, injectedUsageFieldCreation5m, before.Creation5m, after.Creation5m},
		{present.creation1h, injectedUsageFieldCreation1h, before.Creation1h, after.Creation1h},
	}
	out := data
	changed := false
	for _, f := range fields {
		if !f.present || f.before == f.after {
			continue
		}
		next, err := sjson.SetBytes(out, prefix+"."+f.path, f.after)
		if err != nil {
			return data, false
		}
		out = next
		changed = true
	}
	return out, changed
}

// injectedUsageAdjuster is created per upstream attempt by Forward when an
// offset applies. It is used by one response handler goroutine only.
type injectedUsageAdjuster struct {
	offset             int
	modelKey           string
	shape              claudeOAuthSystemInjection
	clientCacheControl bool
	templateHash       string
	accountID          int64
	groupID            int64
	requestID          string

	// streaming state: the plan is made on the first usage-bearing event.
	planned  bool
	plan     injectedUsagePlan
	original injectedUsageCounts

	// upstream is the usage as the upstream reported it, merged the same way as
	// the billed usage; touched once any usage was seen.
	upstream ClaudeUsage
	touched  bool
}

// noteUpstreamPatch records an SSE usage patch before it is adjusted.
func (a *injectedUsageAdjuster) noteUpstreamPatch(patch *sseUsagePatch) {
	if a == nil || patch == nil {
		return
	}
	mergeSSEUsagePatch(&a.upstream, patch)
	a.touched = true
}

// accountUsage returns the usage the account really served: billed with the
// adjusted token fields replaced by the upstream values. nil when nothing was
// adjusted.
func (a *injectedUsageAdjuster) accountUsage(billed ClaudeUsage) *ClaudeUsage {
	if a == nil || !a.touched {
		return nil
	}
	out := billed
	out.InputTokens = a.upstream.InputTokens
	out.CacheReadInputTokens = a.upstream.CacheReadInputTokens
	out.CacheCreationInputTokens = a.upstream.CacheCreationInputTokens
	out.CacheCreation5mTokens = a.upstream.CacheCreation5mTokens
	out.CacheCreation1hTokens = a.upstream.CacheCreation1hTokens
	if out == billed {
		return nil
	}
	return &out
}

func (a *injectedUsageAdjuster) shapeName() string {
	if a.shape == claudeOAuthSystemInjectionClientSystemMoved {
		return "with_client_system"
	}
	return "no_client_system"
}

func (a *injectedUsageAdjuster) logApplied(where string, before, after injectedUsageCounts) {
	// Audit trail: one line per adjusted request, enough to recompute the bill.
	slog.Info("injected_prompt_usage_offset_applied",
		"where", where,
		"request_id", a.requestID,
		"account_id", a.accountID,
		"group_id", a.groupID,
		"model", a.modelKey,
		"shape", a.shapeName(),
		"offset", a.offset,
		"mode", string(a.plan.mode),
		"creation_ttl", a.plan.creationTTL,
		"client_cache_control", a.clientCacheControl,
		"template_hash", a.templateHash,
		"before_input", before.Input,
		"before_cache_creation", before.CacheCreation,
		"before_cache_read", before.CacheRead,
		"after_input", after.Input,
		"after_cache_creation", after.CacheCreation,
		"after_cache_read", after.CacheRead,
	)
}

func (a *injectedUsageAdjuster) logSkipped(where, reason string, counts injectedUsageCounts) {
	slog.Debug("injected_prompt_usage_offset_skipped",
		"where", where,
		"reason", reason,
		"request_id", a.requestID,
		"account_id", a.accountID,
		"group_id", a.groupID,
		"model", a.modelKey,
		"offset", a.offset,
		"input", counts.Input,
		"cache_creation", counts.CacheCreation,
		"cache_read", counts.CacheRead,
	)
}

// adjustNonStreamBody rewrites body.usage and sets the billed usage from the
// rewritten numbers.
func (a *injectedUsageAdjuster) adjustNonStreamBody(body []byte, usage *ClaudeUsage) []byte {
	if a == nil || usage == nil {
		return body
	}
	a.upstream, a.touched = *usage, true
	before, present := readInjectedUsageCounts(body, "usage")
	if !present.any() {
		a.logSkipped("non_stream", "no_usage", before)
		return body
	}
	plan, ok := planInjectedUsageAdjustment(before, a.offset, a.clientCacheControl)
	if !ok {
		a.logSkipped("non_stream", "no_bucket_can_absorb_offset", before)
		return body
	}
	a.plan, a.planned, a.original = plan, true, before
	after := plan.apply(before, a.offset)
	out, changed := writeInjectedUsageCounts(body, "usage", before, after, present)
	if !changed {
		a.logSkipped("non_stream", "rewrite_failed", before)
		return body
	}
	a.syncBilledUsage(usage, after, present)
	a.logApplied("non_stream", before, after)
	return out
}

// syncBilledUsage copies the client-visible adjusted numbers into the billed usage.
func (a *injectedUsageAdjuster) syncBilledUsage(usage *ClaudeUsage, after injectedUsageCounts, present injectedUsageFieldPresence) {
	collapse := a.plan.mode == injectedUsageModeCollapse
	if present.input {
		usage.InputTokens = after.Input
	}
	if present.cacheRead || collapse {
		usage.CacheReadInputTokens = after.CacheRead
	}
	if present.cacheCreation || collapse {
		usage.CacheCreationInputTokens = after.CacheCreation
	}
	if present.creation5m || collapse {
		usage.CacheCreation5mTokens = after.Creation5m
	}
	if present.creation1h || collapse {
		usage.CacheCreation1hTokens = after.Creation1h
	}
}

// adjustSSEData rewrites the usage of a message_start / message_delta event
// payload. It returns the new payload and true when something changed.
func (a *injectedUsageAdjuster) adjustSSEData(eventType string, data []byte) ([]byte, bool) {
	if a == nil {
		return data, false
	}
	var prefix string
	switch eventType {
	case "message_start":
		prefix = "message.usage"
	case "message_delta":
		prefix = "usage"
	default:
		return data, false
	}
	counts, present := readInjectedUsageCounts(data, prefix)
	if !present.any() {
		return data, false
	}

	if !a.planned {
		a.planned = true
		a.original = counts
		plan, ok := planInjectedUsageAdjustment(counts, a.offset, a.clientCacheControl)
		if !ok {
			a.logSkipped(eventType, "no_bucket_can_absorb_offset", counts)
			return data, false
		}
		a.plan = plan
		after := plan.apply(counts, a.offset)
		out, changed := writeInjectedUsageCounts(data, prefix, counts, after, present)
		if !changed {
			a.plan = injectedUsagePlan{}
			a.logSkipped(eventType, "rewrite_failed", counts)
			return data, false
		}
		a.logApplied(eventType, counts, after)
		return out, true
	}
	if a.plan.mode == injectedUsageModeNone || eventType != "message_delta" {
		return data, false
	}

	// Later events (message_delta) repeat cumulative usage. Apply the same plan
	// to whichever of its fields they carry.
	after := counts
	switch a.plan.mode {
	case injectedUsageModeCollapse:
		merged := a.original
		if present.input {
			merged.Input = counts.Input
		}
		if present.cacheRead {
			merged.CacheRead = counts.CacheRead
		}
		if present.cacheCreation {
			merged.CacheCreation = counts.CacheCreation
		}
		if present.creation5m {
			merged.Creation5m = counts.Creation5m
		}
		if present.creation1h {
			merged.Creation1h = counts.Creation1h
		}
		if plan, ok := planInjectedUsageAdjustment(merged, a.offset, a.clientCacheControl); !ok || plan.mode != injectedUsageModeCollapse {
			a.logSkipped(eventType, "delta_cannot_collapse", merged)
			return data, false
		}
		after = a.plan.apply(merged, a.offset)
	case injectedUsageModeCacheRead:
		if !present.cacheRead || counts.CacheRead < a.offset {
			if present.cacheRead {
				a.logSkipped(eventType, "delta_cache_read_below_offset", counts)
			}
			return data, false
		}
		after.CacheRead -= a.offset
	case injectedUsageModeCacheCreation:
		if present.cacheCreation {
			if counts.CacheCreation < a.offset {
				a.logSkipped(eventType, "delta_cache_creation_below_offset", counts)
				return data, false
			}
			after.CacheCreation -= a.offset
		}
		switch a.plan.creationTTL {
		case "1h":
			if present.creation1h && counts.Creation1h >= a.offset {
				after.Creation1h -= a.offset
			}
		case "5m":
			if present.creation5m && counts.Creation5m >= a.offset {
				after.Creation5m -= a.offset
			}
		}
	case injectedUsageModeInput:
		if !present.input || counts.Input < a.offset {
			if present.input && counts.Input > 0 {
				a.logSkipped(eventType, "delta_input_below_offset", counts)
			}
			return data, false
		}
		after.Input -= a.offset
	}
	return writeInjectedUsageCounts(data, prefix, counts, after, present)
}

func setInjectedUsageAdjuster(c *gin.Context, a *injectedUsageAdjuster) {
	if c == nil {
		return
	}
	if a == nil {
		if _, exists := c.Get(injectedUsageAdjusterKey); !exists {
			return
		}
	}
	c.Set(injectedUsageAdjusterKey, a)
}

func injectedUsageAdjusterFromContext(c *gin.Context) *injectedUsageAdjuster {
	if c == nil {
		return nil
	}
	v, ok := c.Get(injectedUsageAdjusterKey)
	if !ok {
		return nil
	}
	a, _ := v.(*injectedUsageAdjuster)
	return a
}

// injectedUsageGroup returns the request's billing group when it has the
// exclude_injected_prompt_usage flag on. The billing group (frozen at auth
// time) wins over the routing group, which fallback routing may replace.
func injectedUsageGroup(ctx context.Context) *Group {
	if ctx == nil {
		return nil
	}
	group := gatewayTokenRequestBillingGroupFromContext(ctx)
	if group == nil {
		if g, ok := ctx.Value(ctxkey.Group).(*Group); ok && IsGroupContextValid(g) {
			group = g
		}
	}
	if group == nil || !group.ExcludeInjectedPromptUsage {
		return nil
	}
	return group
}

// requestBodyHasCacheControl reports whether the client's request sets
// cache_control anywhere (top level, system, tools, message content blocks or
// content nested in tool_result blocks).
func requestBodyHasCacheControl(body []byte) bool {
	if gjson.GetBytes(body, "cache_control").Exists() {
		return true
	}
	hasInArray := func(arr gjson.Result) bool {
		found := false
		if arr.IsArray() {
			arr.ForEach(func(_, item gjson.Result) bool {
				if item.Get("cache_control").Exists() {
					found = true
					return false
				}
				return true
			})
		}
		return found
	}
	if hasInArray(gjson.GetBytes(body, "system")) || hasInArray(gjson.GetBytes(body, "tools")) {
		return true
	}
	found := false
	gjson.GetBytes(body, "messages").ForEach(func(_, msg gjson.Result) bool {
		content := msg.Get("content")
		if hasInArray(content) {
			found = true
			return false
		}
		content.ForEach(func(_, block gjson.Result) bool {
			if hasInArray(block.Get("content")) {
				found = true
				return false
			}
			return true
		})
		return !found
	})
	return found
}

var injectedUsageTemplateMismatchWarnAt atomic.Int64

const injectedUsageTemplateMismatchWarnEvery = time.Minute

// resolveInjectedUsageAdjuster decides whether the injected-prompt usage
// offset applies to this request. All of these must hold: the billing group
// has the flag on, the account is Anthropic, the system blocks were actually
// injected, the client's system prompt was not dropped, the model has a
// calibrated offset for the request shape, and the stored template hash
// matches the template used for this request.
func (s *GatewayService) resolveInjectedUsageAdjuster(ctx context.Context, account *Account, group *Group, model string, injection claudeOAuthSystemInjection, clientCacheControl bool, injectionEnabled bool, expansionPrompt, blocksConfig string) *injectedUsageAdjuster {
	if group == nil || account == nil || account.Platform != PlatformAnthropic || injection == claudeOAuthSystemInjectionNone {
		return nil
	}
	if s == nil || s.settingService == nil {
		return nil
	}
	cfg := s.settingService.injectedPromptUsageOffsetsCached(ctx)
	if !cfg.Active() {
		return nil
	}
	key, entry, ok := cfg.lookup(model)
	if !ok {
		return nil
	}
	if injection == claudeOAuthSystemInjectionClientSystemDropped {
		slog.Debug("injected_prompt_usage_offset_skipped", "reason", "client_system_prompt_replaced", "account_id", account.ID, "group_id", group.ID, "model", key)
		return nil
	}
	offset, ok := entry.forShape(injection)
	if !ok {
		slog.Debug("injected_prompt_usage_offset_skipped", "reason", "no_offset_for_shape", "account_id", account.ID, "group_id", group.ID, "model", key)
		return nil
	}
	hash := ClaudeOAuthInjectedTemplateHash(injectionEnabled, expansionPrompt, blocksConfig)
	if hash != cfg.TemplateHash {
		now := time.Now().UnixNano()
		last := injectedUsageTemplateMismatchWarnAt.Load()
		if now-last >= int64(injectedUsageTemplateMismatchWarnEvery) && injectedUsageTemplateMismatchWarnAt.CompareAndSwap(last, now) {
			slog.Warn("injected_prompt_usage_offset_template_mismatch",
				"stored_template_hash", cfg.TemplateHash,
				"current_template_hash", hash,
				"group_id", group.ID,
				"model", key,
				"action", "no offset applied; recalibrate and store the current hash")
		}
		return nil
	}
	return &injectedUsageAdjuster{
		offset:             offset,
		modelKey:           key,
		shape:              injection,
		clientCacheControl: clientCacheControl,
		templateHash:       hash,
		accountID:          account.ID,
		groupID:            group.ID,
	}
}
