package service

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/tidwall/gjson"
)

// Anthropic reporting that a model does not exist (404 not_found_error
// "model: <name>") is usually a platform fact, but not always: some accounts
// get it for a model that works on others (plan or verification gated). Each
// definitive 404 is therefore recorded per (model, account); the model is
// marked platform-wide only when enough distinct accounts got it within
// gateway.anthropic_model_not_found_ttl (gateway.anthropic_model_not_found_min_accounts)
// and no Anthropic account served it within
// gateway.anthropic_model_not_found_success_lookback. A success clears any
// mark at once. Marked models are answered locally with the same 404, so the
// retired model is not probed again through other accounts. Redis errors fail
// open (behave as if nothing were recorded).

// PlatformModelUnavailableStore persists per-account definitive 404s, recent
// successes and the resulting platform-wide marks. Implemented by the Redis
// temp-unschedulable cache.
type PlatformModelUnavailableStore interface {
	// RecordPlatformModelNotFound records accountID's 404 for model until the
	// given time and marks the model platform-wide when at least minAccounts
	// distinct accounts have a live record and no success was recorded. It
	// returns the distinct account count and whether the model is now marked.
	RecordPlatformModelNotFound(ctx context.Context, platform, model string, accountID int64, until time.Time, minAccounts int) (int, bool, error)
	// RecordPlatformModelServed records a success for lookback (0 = do not
	// record) and clears the platform-wide mark and 404 records of model.
	// It reports whether a mark was cleared.
	RecordPlatformModelServed(ctx context.Context, platform, model string, lookback time.Duration) (bool, error)
	ListPlatformModelsUnavailable(ctx context.Context, platform string) (map[string]time.Time, error)
}

const (
	// anthropicModelNotFoundSnapshotTTL bounds how stale the in-process copy of
	// the platform-wide set may be (one Redis read per instance per period).
	anthropicModelNotFoundSnapshotTTL = 10 * time.Second
	// anthropicModelNotFoundReadTimeout keeps a slow Redis from delaying requests.
	anthropicModelNotFoundReadTimeout = 300 * time.Millisecond
	// anthropicModelServedWriteInterval throttles success writes per model per
	// process; a success for a currently marked model is written at once.
	anthropicModelServedWriteInterval = 10 * time.Minute
	anthropicModelServedWriteTimeout  = 2 * time.Second
)

type anthropicModelNotFoundRegistry struct {
	store PlatformModelUnavailableStore

	mu        sync.Mutex
	snapshot  map[string]time.Time
	fetchedAt time.Time

	servedMu     sync.Mutex
	servedWrites map[string]time.Time
}

// cachedMarked reports whether model is in the cached snapshot (no I/O).
func (r *anthropicModelNotFoundRegistry) cachedMarked(model string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.snapshot[model]
	return ok
}

// claimServedWrite reports whether a success write for model is due now and,
// if so, reserves it.
func (r *anthropicModelNotFoundRegistry) claimServedWrite(model string, force bool, now time.Time) bool {
	r.servedMu.Lock()
	defer r.servedMu.Unlock()
	if r.servedWrites == nil {
		r.servedWrites = map[string]time.Time{}
	}
	if last, ok := r.servedWrites[model]; ok && !force && now.Sub(last) < anthropicModelServedWriteInterval {
		return false
	}
	r.servedWrites[model] = now
	return true
}

func (r *anthropicModelNotFoundRegistry) releaseServedWrite(model string) {
	r.servedMu.Lock()
	delete(r.servedWrites, model)
	r.servedMu.Unlock()
}

func (r *anthropicModelNotFoundRegistry) models(ctx context.Context) map[string]time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.fetchedAt.IsZero() && time.Since(r.fetchedAt) < anthropicModelNotFoundSnapshotTTL {
		return r.snapshot
	}
	readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), anthropicModelNotFoundReadTimeout)
	defer cancel()
	models, err := r.store.ListPlatformModelsUnavailable(readCtx, PlatformAnthropic)
	if err != nil {
		// Fail open: behave as if nothing were recorded until the next refresh.
		slog.Warn("anthropic_model_not_found_list_failed", "error", err)
		models = nil
	}
	r.snapshot = models
	r.fetchedAt = time.Now()
	return r.snapshot
}

func (r *anthropicModelNotFoundRegistry) invalidate() {
	r.mu.Lock()
	r.fetchedAt = time.Time{}
	r.mu.Unlock()
}

// SetPlatformModelUnavailableStore wires the optional platform-wide store.
func (s *RateLimitService) SetPlatformModelUnavailableStore(store PlatformModelUnavailableStore) {
	if store == nil {
		s.anthropicModelNotFound = nil
		return
	}
	s.anthropicModelNotFound = &anthropicModelNotFoundRegistry{store: store}
}

func (s *RateLimitService) anthropicModelNotFoundMinAccounts() int {
	if s == nil || s.cfg == nil || s.cfg.Gateway.AnthropicModelNotFoundMinAccounts < 1 {
		return 1
	}
	return s.cfg.Gateway.AnthropicModelNotFoundMinAccounts
}

func (s *RateLimitService) anthropicModelSuccessLookback() time.Duration {
	if s == nil || s.cfg == nil || s.cfg.Gateway.AnthropicModelNotFoundSuccessLookback < 0 {
		return 0
	}
	return s.cfg.Gateway.AnthropicModelNotFoundSuccessLookback
}

func (s *RateLimitService) anthropicModelNotFoundTTL() time.Duration {
	if s == nil || s.cfg == nil || s.anthropicModelNotFound == nil {
		return 0
	}
	return s.cfg.Gateway.AnthropicModelNotFoundTTL
}

// anthropicNotFoundModels returns the live platform-wide set (nil when the
// feature is off or Redis failed).
func (s *RateLimitService) anthropicNotFoundModels(ctx context.Context) map[string]time.Time {
	if s.anthropicModelNotFoundTTL() <= 0 {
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
// the store mark the model platform-wide once enough distinct accounts agree
// and nothing served it recently. The per-account cooldown is written
// separately.
func (s *RateLimitService) markAnthropicPlatformModelNotFound(ctx context.Context, account *Account, requestedModel string, statusCode int, body []byte) {
	ttl := s.anthropicModelNotFoundTTL()
	if ttl <= 0 || account == nil || account.Platform != PlatformAnthropic || !account.IsAnthropicOAuthOrSetupToken() || account.IsPoolMode() {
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
	until := time.Now().Add(ttl)
	minAccounts := s.anthropicModelNotFoundMinAccounts()
	accounts, marked, err := s.anthropicModelNotFound.store.RecordPlatformModelNotFound(ctx, PlatformAnthropic, model, account.ID, until, minAccounts)
	if err != nil {
		slog.Warn("anthropic_model_not_found_record_failed", "model", model, "account_id", account.ID, "error", err)
		return
	}
	if !marked {
		slog.Info("anthropic_model_not_found_recorded", "model", model, "account_id", account.ID, "distinct_accounts", accounts, "min_accounts", minAccounts)
		return
	}
	s.anthropicModelNotFound.invalidate()
	slog.Warn("anthropic_model_not_found_marked_platform_wide", "model", model, "account_id", account.ID, "distinct_accounts", accounts, "until", until)
}

// NoteAnthropicModelServed records that an Anthropic account successfully
// served the given upstream model names. Writes are throttled per model per
// process and run off the request path; a success for a marked model clears
// the mark at once.
func (s *RateLimitService) NoteAnthropicModelServed(account *Account, models ...string) {
	if s.anthropicModelNotFoundTTL() <= 0 || account == nil || account.Platform != PlatformAnthropic {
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
					registry.invalidate()
					slog.Warn("anthropic_model_not_found_cleared_by_success", "model", model, "account_id", account.ID)
				}
			}(model)
		}
	}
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

// AnthropicModelNotFoundOnAllCandidates reports whether every account that
// could serve model is excluded by a model-not-found cooldown for it (the two
// reasons written when the upstream said the model does not exist). Then the
// "no available accounts" outcome is really Anthropic's 404, not a capacity
// problem. Returns the upstream model name to echo.
func (s *GatewayService) AnthropicModelNotFoundOnAllCandidates(ctx context.Context, groupID *int64, model string) (string, bool) {
	if s == nil {
		return "", false
	}
	candidates, ok := s.anthropicModelNotFoundCandidates(ctx, groupID, strings.TrimSpace(model))
	if !ok {
		return "", false
	}
	name := ""
	for _, acc := range candidates {
		key := ""
		for _, scope := range acc.modelRateLimitKeysForRequest(ctx, model) {
			if !acc.isRateLimitActiveForKey(scope) {
				continue
			}
			switch acc.modelRateLimitReason(scope) {
			case upstreamModelNotFoundReason, upstreamModelUnavailableReason:
				key = scope
			}
			if key != "" {
				break
			}
		}
		if key == "" || (name != "" && name != key) {
			return "", false
		}
		name = key
	}
	return name, name != ""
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
