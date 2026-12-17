//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const retiredAnthropicModel = "claude-sonnet-4-5-20250929"

const retiredAnthropicModel404 = `{"type":"error","error":{"type":"not_found_error","message":"model: claude-sonnet-4-5-20250929"}}`

// fakePlatformModelStore mirrors the Redis store's rules in memory: one 404
// record per (model, account), a mark once minAccounts distinct accounts agree
// and the model was not served, and a success clearing everything.
type fakePlatformModelStore struct {
	mu       sync.Mutex
	models   map[string]time.Time
	notFound map[string]map[int64]bool
	served   map[string]bool
	listErr  error
	marks    []string
}

func (f *fakePlatformModelStore) RecordPlatformModelNotFound(_ context.Context, platform, model string, accountID int64, until time.Time, minAccounts int) (int, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.notFound == nil {
		f.notFound = map[string]map[int64]bool{}
	}
	if f.notFound[model] == nil {
		f.notFound[model] = map[int64]bool{}
	}
	f.notFound[model][accountID] = true
	count := len(f.notFound[model])
	if count < minAccounts || f.served[model] {
		return count, false, nil
	}
	if f.models == nil {
		f.models = map[string]time.Time{}
	}
	f.models[model] = until
	f.marks = append(f.marks, platform+":"+model)
	return count, true, nil
}

func (f *fakePlatformModelStore) RecordPlatformModelServed(_ context.Context, _ string, model string, _ time.Duration) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.served == nil {
		f.served = map[string]bool{}
	}
	f.served[model] = true
	_, cleared := f.models[model]
	delete(f.models, model)
	delete(f.notFound, model)
	return cleared, nil
}

func (f *fakePlatformModelStore) isServed(model string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.served[model]
}

func (f *fakePlatformModelStore) ListPlatformModelsUnavailable(context.Context, string) (map[string]time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make(map[string]time.Time, len(f.models))
	for k, v := range f.models {
		out[k] = v
	}
	return out, nil
}

// modelNotFoundAccountRepo records per-account model cooldowns and serves the
// model catalog for /v1/models.
type modelNotFoundAccountRepo struct {
	service.AccountRepository
	mu        sync.Mutex
	accounts  []service.Account
	cooldowns []string
}

func (r *modelNotFoundAccountRepo) SetModelRateLimit(_ context.Context, id int64, scope string, _ time.Time, reason ...string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cooldowns = append(r.cooldowns, scope+":"+strings.Join(reason, ","))
	return nil
}

func (r *modelNotFoundAccountRepo) ListSchedulableByGroupID(context.Context, int64) ([]service.Account, error) {
	return r.accounts, nil
}

func (r *modelNotFoundAccountRepo) ListModelAvailabilityCandidates(context.Context, *int64, []string, bool) ([]service.Account, error) {
	return r.accounts, nil
}

type modelNotFoundHarness struct {
	h        *GatewayHandler
	upstream *stickyWritebackUpstream
	store    *fakePlatformModelStore
	repo     *modelNotFoundAccountRepo
	key      *service.APIKey
}

func newModelNotFoundHarness(t *testing.T, store *fakePlatformModelStore, accounts []*service.Account, responses map[int64]func() *http.Response) *modelNotFoundHarness {
	t.Helper()
	groupID := int64(9700)
	group := &service.Group{
		ID: groupID, Hydrated: true, Platform: service.PlatformAnthropic, Status: service.StatusActive,
		RateMultiplier: 1, SubscriptionType: service.SubscriptionTypeStandard,
	}
	for _, acc := range accounts {
		acc.AccountGroups = []service.AccountGroup{{AccountID: acc.ID, GroupID: groupID}}
	}
	repo := &modelNotFoundAccountRepo{}
	for _, acc := range accounts {
		repo.accounts = append(repo.accounts, *acc)
	}
	cfg := &config.Config{RunMode: config.RunModeSimple}
	cfg.Gateway.AnthropicModelNotFoundTTL = 7 * 24 * time.Hour
	cfg.Gateway.AnthropicModelNotFoundMinAccounts = 3
	cfg.Gateway.AnthropicModelNotFoundSuccessLookback = 720 * time.Hour
	rateLimit := service.NewRateLimitService(repo, nil, cfg, nil, nil)
	if store != nil {
		rateLimit.SetPlatformModelUnavailableStore(store)
	}
	upstream := &stickyWritebackUpstream{responses: responses}
	snapshot := service.NewSchedulerSnapshotService(&fakeSchedulerCache{accounts: accounts}, nil, nil, nil, nil)
	gw := service.NewGatewayService(
		repo, &fakeGroupRepo{group: group}, nil, nil, nil, nil, nil, &stickyWritebackCache{}, cfg,
		snapshot, nil, service.NewBillingService(cfg, nil), rateLimit, nil, nil, upstream,
		&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billingCache.Stop)
	h := &GatewayHandler{
		gatewayService: gw, billingCacheService: billingCache, cfg: cfg, maxAccountSwitches: 3,
		concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatClaude, 0),
	}
	key := &service.APIKey{ID: 9702, UserID: 9703, GroupID: &groupID, Group: group, User: &service.User{ID: 9703, Balance: 100}}
	return &modelNotFoundHarness{h: h, upstream: upstream, store: store, repo: repo, key: key}
}

func (m *modelNotFoundHarness) serve(t *testing.T, path, body string, handle func(*gin.Context)) (*httptest.ResponseRecorder, *gin.Context) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	method := http.MethodPost
	if body == "" {
		method = http.MethodGet
	}
	c.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(string(middleware.ContextKeyAPIKey), m.key)
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 9703})
	handle(c)
	return rec, c
}

func setupTokenAccount(id int64) *service.Account {
	return &service.Account{
		ID: id, Platform: service.PlatformAnthropic, Type: service.AccountTypeSetupToken,
		Status: service.StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{"access_token": "sk-ant-oat-test"},
	}
}

func apiKeyPassthroughAccount(id int64) *service.Account {
	return &service.Account{
		ID: id, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5,
		Credentials: map[string]any{"api_key": "test-key"},
		Extra:       map[string]any{"anthropic_passthrough": true},
	}
}

func jsonResponse(status int, body string) func() *http.Response {
	return func() *http.Response {
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       &stickyWritebackBody{Reader: strings.NewReader(body), finish: func() {}},
		}
	}
}

func requireAnthropicModelNotFound(t *testing.T, rec *httptest.ResponseRecorder, c *gin.Context) {
	t.Helper()
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	var got map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, map[string]any{"type": "error", "error": map[string]any{"type": "not_found_error", "message": "model: " + retiredAnthropicModel}}, got)
	reason, _ := c.Get(service.OpsClientBusinessLimitedReasonKey)
	require.Equal(t, service.OpsClientBusinessLimitedReasonLocalModelConfiguration, reason)
}

const retiredModelMessagesBody = `{"model":"claude-sonnet-4-5-20250929","max_tokens":16,"messages":[{"role":"user","content":"hi"}]}`

// Once the third distinct account gets the definitive 404 the model is marked
// platform-wide; the failover loop then answers locally and later requests
// never reach upstream.
func TestGatewayMessagesAnthropicModelNotFound_MarkedAfterThreeAccounts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePlatformModelStore{}
	a, b, c3, d := setupTokenAccount(9711), setupTokenAccount(9712), setupTokenAccount(9713), setupTokenAccount(9714)
	m := newModelNotFoundHarness(t, store, []*service.Account{a, b, c3, d}, map[int64]func() *http.Response{
		a.ID:  jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		b.ID:  jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		c3.ID: jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		d.ID:  jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
	})

	rec, c := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

	require.Len(t, m.upstream.seen, 3, "the fourth account is not probed once three agree")
	require.Equal(t, []string{"anthropic:" + retiredAnthropicModel}, store.marks)
	require.NotEmpty(t, m.repo.cooldowns, "the per-account cooldown is still written")
	requireAnthropicModelNotFound(t, rec, c)

	rec2, c2 := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)
	require.Len(t, m.upstream.seen, 3)
	requireAnthropicModelNotFound(t, rec2, c2)

	rec3, cc := m.serve(t, "/v1/messages/count_tokens", retiredModelMessagesBody, m.h.CountTokens)
	require.Len(t, m.upstream.seen, 3)
	requireAnthropicModelNotFound(t, rec3, cc)
}

// One or two accounts answering 404 may be an account-level (plan or
// verification) limit: nothing is marked platform-wide.
func TestGatewayMessagesAnthropicModelNotFound_TwoAccountsDoNotMark(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePlatformModelStore{}
	a, b := setupTokenAccount(9715), setupTokenAccount(9716)
	m := newModelNotFoundHarness(t, store, []*service.Account{a, b}, map[int64]func() *http.Response{
		a.ID: jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		b.ID: jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
	})

	m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

	require.Len(t, m.upstream.seen, 2)
	require.Empty(t, store.marks)
	require.Len(t, store.notFound[retiredAnthropicModel], 2, "each account's 404 is recorded")
}

func TestGatewayMessagesAnthropicModelNotFound_RecordedModelAnsweredLocally(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePlatformModelStore{models: map[string]time.Time{retiredAnthropicModel: time.Now().Add(time.Hour)}}
	a := setupTokenAccount(9721)
	m := newModelNotFoundHarness(t, store, []*service.Account{a}, map[int64]func() *http.Response{
		a.ID: jsonResponse(http.StatusOK, `{"id":"msg_1","type":"message","role":"assistant","model":"x","content":[],"usage":{"input_tokens":1,"output_tokens":1}}`),
	})

	rec, c := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

	require.Empty(t, m.upstream.seen)
	requireAnthropicModelNotFound(t, rec, c)
}

// A candidate that is not an Anthropic OAuth/setup-token account (here an
// API-key passthrough account) may still serve the model: fail open.
func TestGatewayMessagesAnthropicModelNotFound_MixedCandidatesFailOpen(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePlatformModelStore{models: map[string]time.Time{retiredAnthropicModel: time.Now().Add(time.Hour)}}
	a, relay := setupTokenAccount(9731), apiKeyPassthroughAccount(9732)
	ok := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-4-5-20250929","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`
	m := newModelNotFoundHarness(t, store, []*service.Account{a, relay}, map[int64]func() *http.Response{
		a.ID:     jsonResponse(http.StatusOK, ok),
		relay.ID: jsonResponse(http.StatusOK, ok),
	})

	rec, _ := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Len(t, m.upstream.seen, 1)
	// The success proves the model exists: the platform-wide mark is cleared.
	require.Eventually(t, func() bool { return store.isServed(retiredAnthropicModel) }, 2*time.Second, 10*time.Millisecond)
	got, err := store.ListPlatformModelsUnavailable(context.Background(), service.PlatformAnthropic)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestGatewayMessagesAnthropicModelNotFound_StoreErrorFailsOpen(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePlatformModelStore{listErr: errors.New("redis down"), models: map[string]time.Time{retiredAnthropicModel: time.Now().Add(time.Hour)}}
	a := setupTokenAccount(9741)
	ok := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-4-5-20250929","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`
	m := newModelNotFoundHarness(t, store, []*service.Account{a}, map[int64]func() *http.Response{a.ID: jsonResponse(http.StatusOK, ok)})

	rec, _ := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, m.upstream.seen, 1)
}

func cooledAccount(id int64, reason string) *service.Account {
	acc := setupTokenAccount(id)
	acc.Extra = map[string]any{"model_rate_limits": map[string]any{
		retiredAnthropicModel: map[string]any{
			"rate_limited_at":     time.Now().Add(-time.Minute).UTC().Format(time.RFC3339),
			"rate_limit_reset_at": time.Now().Add(20 * time.Hour).UTC().Format(time.RFC3339),
			"reason":              reason,
		},
	}}
	return acc
}

// Every candidate is excluded only by a "model does not exist" cooldown: the
// answer is Anthropic's 404, not 503 "No available accounts".
func TestGatewayMessagesAnthropicModelNotFound_AllCandidatesCooledFor404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name    string
		reasons []string
		want404 bool
	}{
		{name: "upstream 404 cooldown", reasons: []string{"upstream_404_model_not_found", "upstream_model_unavailable"}, want404: true},
		{name: "other cooldown keeps 503", reasons: []string{"upstream_404_model_not_found", "some_rate_limit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := cooledAccount(9751, tc.reasons[0]), cooledAccount(9752, tc.reasons[1])
			m := newModelNotFoundHarness(t, nil, []*service.Account{a, b}, map[int64]func() *http.Response{})

			rec, c := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

			require.Empty(t, m.upstream.seen)
			if tc.want404 {
				requireAnthropicModelNotFound(t, rec, c)
				return
			}
			require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
		})
	}
}

func TestGatewayModelsHidesAnthropicNotFoundModels(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePlatformModelStore{models: map[string]time.Time{retiredAnthropicModel: time.Now().Add(time.Hour)}}
	a := setupTokenAccount(9761)
	m := newModelNotFoundHarness(t, store, []*service.Account{a}, map[int64]func() *http.Response{})

	rec, _ := m.serve(t, "/v1/models", "", m.h.Models)

	require.Equal(t, http.StatusOK, rec.Code)
	require.NotContains(t, rec.Body.String(), retiredAnthropicModel)
	require.Contains(t, rec.Body.String(), "claude-haiku-4-5-20251001")
}
