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

// recordingPlatformModelStore mirrors the Redis store's rules in memory.
type recordingPlatformModelStore struct {
	mu          sync.Mutex
	models      map[string]time.Time
	notFound    map[string]map[int64]bool
	served      map[string]bool
	marks       []string
	records     []string
	servedCalls []string
	lists       int
	listErr     error
	recordErr   error
}

func (r *recordingPlatformModelStore) RecordPlatformModelNotFound(_ context.Context, platform, model string, accountID int64, until time.Time, minAccounts int) (int, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.recordErr != nil {
		return 0, false, r.recordErr
	}
	r.records = append(r.records, platform+":"+model)
	if r.notFound == nil {
		r.notFound = map[string]map[int64]bool{}
	}
	if r.notFound[model] == nil {
		r.notFound[model] = map[int64]bool{}
	}
	r.notFound[model][accountID] = true
	count := len(r.notFound[model])
	if count < minAccounts || r.served[model] {
		return count, false, nil
	}
	if r.models == nil {
		r.models = map[string]time.Time{}
	}
	r.models[model] = until
	r.marks = append(r.marks, platform+":"+model)
	return count, true, nil
}

func (r *recordingPlatformModelStore) RecordPlatformModelServed(_ context.Context, _ string, model string, _ time.Duration) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.servedCalls = append(r.servedCalls, model)
	if r.served == nil {
		r.served = map[string]bool{}
	}
	r.served[model] = true
	_, cleared := r.models[model]
	delete(r.models, model)
	delete(r.notFound, model)
	return cleared, nil
}

func (r *recordingPlatformModelStore) servedCallCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.servedCalls)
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
		name       string
		account    *Account
		requested  string
		body       []byte
		ttl        time.Duration
		wantRecord bool
	}{
		{name: "oauth exact model", account: oauth(), requested: model, body: notFound, ttl: time.Hour, wantRecord: true},
		{name: "setup token", account: &Account{ID: 2, Platform: PlatformAnthropic, Type: AccountTypeSetupToken, Status: StatusActive}, requested: model, body: notFound, ttl: time.Hour, wantRecord: true},
		{name: "feature off", account: oauth(), requested: model, body: notFound, ttl: 0},
		{name: "api key account", account: &Account{ID: 3, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, Status: StatusActive}, requested: model, body: notFound, ttl: time.Hour},
		{name: "names a different model", account: oauth(), requested: "claude-opus-4-1-20250805", body: notFound, ttl: time.Hour},
		{name: "entitlement wording", account: oauth(), requested: model, body: []byte(`{"type":"error","error":{"type":"permission_error","message":"Your organization does not have access to claude-sonnet-4-5-20250929"}}`), ttl: time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Gateway.AnthropicModelNotFoundTTL = tc.ttl
			cfg.Gateway.AnthropicModelNotFoundMinAccounts = 1
			repo := &modelCooldownRepo{}
			store := &recordingPlatformModelStore{}
			svc := NewRateLimitService(repo, nil, cfg, nil, nil)
			svc.SetPlatformModelUnavailableStore(store)

			status := http.StatusNotFound
			if tc.name == "entitlement wording" {
				status = http.StatusForbidden
			}
			svc.HandleUpstreamModelNotFound(context.Background(), tc.account, tc.requested, status, tc.body)

			if tc.wantRecord {
				require.Equal(t, []string{"anthropic:" + model}, store.records)
				require.NotEmpty(t, repo.scopes, "per-account cooldown is kept")
				require.Contains(t, svc.anthropicNotFoundModels(context.Background()), model)
				return
			}
			require.Empty(t, store.records)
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

func newThresholdRateLimitService(store *recordingPlatformModelStore) *RateLimitService {
	cfg := &config.Config{}
	cfg.Gateway.AnthropicModelNotFoundTTL = 7 * 24 * time.Hour
	cfg.Gateway.AnthropicModelNotFoundMinAccounts = 3
	cfg.Gateway.AnthropicModelNotFoundSuccessLookback = 720 * time.Hour
	svc := NewRateLimitService(&modelCooldownRepo{}, nil, cfg, nil, nil)
	svc.SetPlatformModelUnavailableStore(store)
	return svc
}

const thresholdModel = "claude-sonnet-4-5-20250929"

var thresholdNotFound = []byte(`{"type":"error","error":{"type":"not_found_error","message":"model: claude-sonnet-4-5-20250929"}}`)

func reportNotFound(svc *RateLimitService, accountID int64) {
	acc := &Account{ID: accountID, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true}
	svc.HandleUpstreamModelNotFound(context.Background(), acc, thresholdModel, http.StatusNotFound, thresholdNotFound)
}

func TestAnthropicModelNotFound_MarksOnlyAfterThreeDistinctAccounts(t *testing.T) {
	store := &recordingPlatformModelStore{}
	svc := newThresholdRateLimitService(store)

	reportNotFound(svc, 1)
	reportNotFound(svc, 1)
	reportNotFound(svc, 2)
	require.Empty(t, store.marks, "one or two accounts may be an account-level limit")
	require.Empty(t, svc.anthropicNotFoundModels(context.Background()))

	reportNotFound(svc, 3)
	require.Equal(t, []string{"anthropic:" + thresholdModel}, store.marks)
	require.Contains(t, svc.anthropicNotFoundModels(context.Background()), thresholdModel, "the mark is visible at once on this instance")
}

func TestAnthropicModelNotFound_RecentSuccessBlocksMark(t *testing.T) {
	store := &recordingPlatformModelStore{}
	svc := newThresholdRateLimitService(store)
	served := &Account{ID: 9, Platform: PlatformAnthropic, Type: AccountTypeOAuth}

	svc.NoteAnthropicModelServed(served, thresholdModel)
	require.Eventually(t, func() bool { return store.servedCallCount() > 0 }, 2*time.Second, 5*time.Millisecond)

	for id := int64(1); id <= 4; id++ {
		reportNotFound(svc, id)
	}
	require.Empty(t, store.marks)
}

func TestAnthropicModelNotFound_SuccessAfterMarkClearsIt(t *testing.T) {
	store := &recordingPlatformModelStore{}
	svc := newThresholdRateLimitService(store)
	for id := int64(1); id <= 3; id++ {
		reportNotFound(svc, id)
	}
	require.Contains(t, svc.anthropicNotFoundModels(context.Background()), thresholdModel)

	svc.NoteAnthropicModelServed(&Account{ID: 9, Platform: PlatformAnthropic, Type: AccountTypeAPIKey}, thresholdModel)

	require.Eventually(t, func() bool {
		return len(svc.anthropicNotFoundModels(context.Background())) == 0
	}, 2*time.Second, 5*time.Millisecond, "a success clears the mark")
	store.mu.Lock()
	defer store.mu.Unlock()
	require.Empty(t, store.notFound[thresholdModel], "and the per-account records")
}

func TestNoteAnthropicModelServed_ThrottledPerModel(t *testing.T) {
	store := &recordingPlatformModelStore{}
	svc := newThresholdRateLimitService(store)
	acc := &Account{ID: 9, Platform: PlatformAnthropic, Type: AccountTypeOAuth}

	svc.NoteAnthropicModelServed(acc, thresholdModel)
	require.Eventually(t, func() bool { return store.servedCallCount() == 1 }, 2*time.Second, 5*time.Millisecond)
	for i := 0; i < 50; i++ {
		svc.NoteAnthropicModelServed(acc, thresholdModel)
	}
	time.Sleep(50 * time.Millisecond)
	require.Equal(t, 1, store.servedCallCount(), "at most one write per model per interval")

	svc.NoteAnthropicModelServed(&Account{ID: 10, Platform: PlatformOpenAI}, "gpt-5")
	svc.NoteAnthropicModelServed(acc, "")
	time.Sleep(50 * time.Millisecond)
	require.Equal(t, 1, store.servedCallCount(), "non-Anthropic accounts and empty names are ignored")
}

func TestAnthropicModelNotFound_RecordErrorFailsOpen(t *testing.T) {
	store := &recordingPlatformModelStore{recordErr: errors.New("redis down")}
	svc := newThresholdRateLimitService(store)
	for id := int64(1); id <= 3; id++ {
		reportNotFound(svc, id)
	}
	require.Empty(t, svc.anthropicNotFoundModels(context.Background()))
}
