//go:build unit

package service

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type recordingPlatformModelStore struct {
	mu      sync.Mutex
	models  map[string]time.Time
	marks   []string
	lists   int
	listErr error
}

func (r *recordingPlatformModelStore) MarkPlatformModelUnavailable(_ context.Context, platform, model string, until time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.models == nil {
		r.models = map[string]time.Time{}
	}
	r.models[model] = until
	r.marks = append(r.marks, platform+":"+model)
	return nil
}

func (r *recordingPlatformModelStore) ListPlatformModelsUnavailable(context.Context, string) (map[string]time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lists++
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := map[string]time.Time{}
	for k, v := range r.models {
		out[k] = v
	}
	return out, nil
}

type modelCooldownRepo struct {
	AccountRepository
	scopes []string
}

func (r *modelCooldownRepo) SetModelRateLimit(_ context.Context, _ int64, scope string, _ time.Time, _ ...string) error {
	r.scopes = append(r.scopes, scope)
	return nil
}

func TestAnthropicDefinitiveModelNotFound(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		model  string
		ok     bool
	}{
		{"exact", http.StatusNotFound, `{"type":"error","error":{"type":"not_found_error","message":"model: claude-sonnet-4-5-20250929"}}`, "claude-sonnet-4-5-20250929", true},
		{"wrong status", http.StatusBadRequest, `{"type":"error","error":{"type":"not_found_error","message":"model: claude-x"}}`, "", false},
		{"wrong type", http.StatusNotFound, `{"type":"error","error":{"type":"invalid_request_error","message":"model: claude-x"}}`, "", false},
		{"extra words", http.StatusNotFound, `{"type":"error","error":{"type":"not_found_error","message":"model: claude-x is not available"}}`, "", false},
		{"other resource", http.StatusNotFound, `{"type":"error","error":{"type":"not_found_error","message":"Not Found"}}`, "", false},
		{"empty name", http.StatusNotFound, `{"type":"error","error":{"type":"not_found_error","message":"model: "}}`, "", false},
		{"html", http.StatusNotFound, `<html>404</html>`, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model, ok := anthropicDefinitiveModelNotFound(tc.status, []byte(tc.body))
			require.Equal(t, tc.ok, ok)
			require.Equal(t, tc.model, model)
		})
	}
}

func TestHandleUpstreamModelNotFound_MarksAnthropicModelPlatformWide(t *testing.T) {
	const model = "claude-sonnet-4-5-20250929"
	notFound := []byte(`{"type":"error","error":{"type":"not_found_error","message":"model: claude-sonnet-4-5-20250929"}}`)
	oauth := func() *Account {
		return &Account{ID: 1, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true}
	}
	for _, tc := range []struct {
		name      string
		account   *Account
		requested string
		body      []byte
		ttl       time.Duration
		wantMark  bool
	}{
		{name: "oauth exact model", account: oauth(), requested: model, body: notFound, ttl: time.Hour, wantMark: true},
		{name: "setup token", account: &Account{ID: 2, Platform: PlatformAnthropic, Type: AccountTypeSetupToken, Status: StatusActive}, requested: model, body: notFound, ttl: time.Hour, wantMark: true},
		{name: "feature off", account: oauth(), requested: model, body: notFound, ttl: 0},
		{name: "api key account", account: &Account{ID: 3, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, Status: StatusActive}, requested: model, body: notFound, ttl: time.Hour},
		{name: "names a different model", account: oauth(), requested: "claude-opus-4-1-20250805", body: notFound, ttl: time.Hour},
		{name: "entitlement wording", account: oauth(), requested: model, body: []byte(`{"type":"error","error":{"type":"permission_error","message":"Your organization does not have access to claude-sonnet-4-5-20250929"}}`), ttl: time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Gateway.AnthropicModelNotFoundTTL = tc.ttl
			repo := &modelCooldownRepo{}
			store := &recordingPlatformModelStore{}
			svc := NewRateLimitService(repo, nil, cfg, nil, nil)
			svc.SetPlatformModelUnavailableStore(store)

			status := http.StatusNotFound
			if tc.name == "entitlement wording" {
				status = http.StatusForbidden
			}
			svc.HandleUpstreamModelNotFound(context.Background(), tc.account, tc.requested, status, tc.body)

			if tc.wantMark {
				require.Equal(t, []string{"anthropic:" + model}, store.marks)
				require.NotEmpty(t, repo.scopes, "per-account cooldown is kept")
				require.Contains(t, svc.anthropicNotFoundModels(context.Background()), model)
				return
			}
			require.Empty(t, store.marks)
		})
	}
}

func TestAnthropicNotFoundModels_CachesAndFailsOpen(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.AnthropicModelNotFoundTTL = time.Hour
	store := &recordingPlatformModelStore{models: map[string]time.Time{
		"claude-live":    time.Now().Add(time.Hour),
		"claude-expired": time.Now().Add(-time.Second),
	}}
	svc := NewRateLimitService(nil, nil, cfg, nil, nil)
	svc.SetPlatformModelUnavailableStore(store)

	got := svc.anthropicNotFoundModels(context.Background())
	require.Contains(t, got, "claude-live")
	require.NotContains(t, got, "claude-expired")
	svc.anthropicNotFoundModels(context.Background())
	require.Equal(t, 1, store.lists, "the set is cached in process between refreshes")

	store.listErr = errors.New("redis down")
	svc.anthropicModelNotFound.invalidate()
	require.Empty(t, svc.anthropicNotFoundModels(context.Background()))
}
