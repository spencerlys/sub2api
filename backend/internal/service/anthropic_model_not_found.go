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

// Anthropic itself reporting that a model does not exist (404 not_found_error
// "model: <name>") is a platform fact, not an account fact: every OAuth account
// gets the same answer. Probing the retired model again through another account
// every time a per-account cooldown expires is abnormal traffic real Claude Code
// never sends, so the model is recorded platform-wide and requests for it are
// answered locally with the same 404 until the record expires
// (gateway.anthropic_model_not_found_ttl, 0 = off). Redis errors fail open.

// PlatformModelUnavailableStore persists models a platform reported as not
// existing. Implemented by the Redis temp-unschedulable cache.
type PlatformModelUnavailableStore interface {
	MarkPlatformModelUnavailable(ctx context.Context, platform, model string, until time.Time) error
	ListPlatformModelsUnavailable(ctx context.Context, platform string) (map[string]time.Time, error)
}

const (
	// anthropicModelNotFoundSnapshotTTL bounds how stale the in-process copy of
	// the platform-wide set may be (one Redis read per instance per period).
	anthropicModelNotFoundSnapshotTTL = 10 * time.Second
	// anthropicModelNotFoundReadTimeout keeps a slow Redis from delaying requests.
	anthropicModelNotFoundReadTimeout = 300 * time.Millisecond
)

type anthropicModelNotFoundRegistry struct {
	store PlatformModelUnavailableStore

	mu        sync.Mutex
	snapshot  map[string]time.Time
	fetchedAt time.Time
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

// markAnthropicPlatformModelNotFound records the model platform-wide when an
// Anthropic OAuth/setup-token account got the definitive 404 for exactly the
// model this gateway sent. The per-account cooldown is written separately.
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
	if err := s.anthropicModelNotFound.store.MarkPlatformModelUnavailable(ctx, PlatformAnthropic, model, until); err != nil {
		slog.Warn("anthropic_model_not_found_mark_failed", "model", model, "account_id", account.ID, "error", err)
		return
	}
	s.anthropicModelNotFound.invalidate()
	slog.Warn("anthropic_model_not_found_marked_platform_wide", "model", model, "account_id", account.ID, "until", until)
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
