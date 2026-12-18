//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const retiredAnthropicModel = "claude-sonnet-4-5-20250929"

const retiredAnthropicModel404 = `{"type":"error","error":{"type":"not_found_error","message":"model: claude-sonnet-4-5-20250929"}}`

// fakePlatformModelStore mirrors the Redis store's rules in memory: one 404
// record per (model, account) with its client request id, a mark once enough
// distinct accounts and requests agree and the model was not served (short
// for a model never served), and a success clearing everything.
type fakePlatformModelStore struct {
	mu         sync.Mutex
	models     map[string]time.Time
	notFound   map[string]map[int64]string
	served     map[string]bool
	servedEver map[string]bool
	listErr    error
	marks      []string
	records    int
	lists      int
}

func (f *fakePlatformModelStore) RecordPlatformModelNotFound(_ context.Context, rec service.PlatformModelNotFoundRecord) (service.PlatformModelNotFoundResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.records++
	if f.notFound == nil {
		f.notFound = map[string]map[int64]string{}
	}
	if f.notFound[rec.Model] == nil {
		f.notFound[rec.Model] = map[int64]string{}
	}
	f.notFound[rec.Model][rec.AccountID] = rec.RequestID
	requests := map[string]bool{}
	for _, id := range f.notFound[rec.Model] {
		requests[id] = true
	}
	res := service.PlatformModelNotFoundResult{Accounts: len(f.notFound[rec.Model]), Requests: len(requests)}
	if res.Accounts < rec.MinAccounts || res.Requests < rec.MinRequests || f.served[rec.Model] {
		return res, nil
	}
	until := rec.Until
	if !f.servedEver[rec.Model] {
		until = rec.UnservedUntil
	}
	if !until.After(time.Now()) {
		return res, nil
	}
	if f.models == nil {
		f.models = map[string]time.Time{}
	}
	f.models[rec.Model] = until
	f.marks = append(f.marks, rec.Platform+":"+rec.Model)
	res.Marked, res.Until = true, until
	return res, nil
}

func (f *fakePlatformModelStore) ClearPlatformModelUnavailable(_ context.Context, _ string, model string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, cleared := f.models[model]
	delete(f.models, model)
	delete(f.notFound, model)
	return cleared, nil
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
	f.lists++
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
	// paused are group accounts scheduling skips for now (rate window, temporary
	// pause) but that still serve the model; only the availability list has them.
	paused []service.Account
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
	r.mu.Lock()
	defer r.mu.Unlock()
	return append(append([]service.Account(nil), r.accounts...), r.paused...), nil
}

type modelNotFoundHarness struct {
	h        *GatewayHandler
	upstream *stickyWritebackUpstream
	store    *fakePlatformModelStore
	repo     *modelNotFoundAccountRepo
	key      *service.APIKey
	requests int
}

// enabledModelNotFoundConfig turns platform-wide marking on (it is off by default).
func enabledModelNotFoundConfig(cfg *config.Config) {
	cfg.Gateway.AnthropicModelNotFoundMinAccounts = 3
}

func newModelNotFoundHarness(t *testing.T, store *fakePlatformModelStore, accounts []*service.Account, responses map[int64]func() *http.Response) *modelNotFoundHarness {
	t.Helper()
	return newModelNotFoundHarnessWith(t, store, accounts, responses, enabledModelNotFoundConfig)
}

// newModelNotFoundHarnessWith starts from the shipped defaults (marking off)
// and applies configure.
func newModelNotFoundHarnessWith(t *testing.T, store *fakePlatformModelStore, accounts []*service.Account, responses map[int64]func() *http.Response, configure func(*config.Config)) *modelNotFoundHarness {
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
	cfg.Gateway.AnthropicModelNotFoundMinAccounts = 0
	cfg.Gateway.AnthropicModelNotFoundUnservedMarkTTL = time.Hour
	cfg.Gateway.AnthropicModelNotFoundSuccessLookback = 720 * time.Hour
	if configure != nil {
		configure(cfg)
	}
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
	m.requests++
	// Like the ClientRequestID middleware: every request carries its own id.
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), ctxkey.ClientRequestID, fmt.Sprintf("test-request-%d", m.requests)))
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

// One client request failing over across accounts that all answer 404 never
// marks the model by itself; a second, distinct request completes the mark,
// after which requests are answered locally and never reach upstream.
func TestGatewayMessagesAnthropicModelNotFound_SingleRequestFailoverDoesNotMark(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePlatformModelStore{servedEver: map[string]bool{retiredAnthropicModel: true}}
	a, b, c3, d := setupTokenAccount(9711), setupTokenAccount(9712), setupTokenAccount(9713), setupTokenAccount(9714)
	m := newModelNotFoundHarness(t, store, []*service.Account{a, b, c3, d}, map[int64]func() *http.Response{
		a.ID:  jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		b.ID:  jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		c3.ID: jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		d.ID:  jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
	})

	m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

	firstAttempts := len(m.upstream.seen)
	require.GreaterOrEqual(t, firstAttempts, 3)
	require.Empty(t, store.marks, "one request failing over across accounts does not mark")
	require.Len(t, store.notFound[retiredAnthropicModel], firstAttempts, "each account's 404 is recorded")
	require.NotEmpty(t, m.repo.cooldowns, "the per-account cooldown is still written")

	rec2, c2 := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)
	require.Equal(t, []string{"anthropic:" + retiredAnthropicModel}, store.marks, "a second request completes the mark")
	requireAnthropicModelNotFound(t, rec2, c2)
	probes := len(m.upstream.seen)

	rec3, c3c := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)
	require.Len(t, m.upstream.seen, probes, "a marked model is answered locally")
	requireAnthropicModelNotFound(t, rec3, c3c)

	rec4, cc := m.serve(t, "/v1/messages/count_tokens", retiredModelMessagesBody, m.h.CountTokens)
	require.Len(t, m.upstream.seen, probes)
	requireAnthropicModelNotFound(t, rec4, cc)
}

// With the shipped defaults nothing is recorded or read platform-wide, even
// after several requests all failing over across 404ing accounts.
func TestGatewayMessagesAnthropicModelNotFound_DefaultConfigNeverMarks(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePlatformModelStore{}
	a, b, c3 := setupTokenAccount(9781), setupTokenAccount(9782), setupTokenAccount(9783)
	m := newModelNotFoundHarnessWith(t, store, []*service.Account{a, b, c3}, map[int64]func() *http.Response{
		a.ID:  jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		b.ID:  jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
		c3.ID: jsonResponse(http.StatusNotFound, retiredAnthropicModel404),
	}, nil)

	for i := 0; i < 3; i++ {
		m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)
	}
	m.serve(t, "/v1/models", "", m.h.Models)

	require.Len(t, m.upstream.seen, 9, "every request still reaches upstream")
	require.NotEmpty(t, m.repo.cooldowns, "per-account cooldowns are written")
	store.mu.Lock()
	defer store.mu.Unlock()
	require.Zero(t, store.records, "no platform-wide record is written")
	require.Zero(t, store.lists, "and nothing is read")
	require.Empty(t, store.marks)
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
		{name: "upstream 404 cooldown", reasons: []string{"upstream_404_model_not_found", "upstream_404_model_unavailable"}, want404: true},
		{name: "plan-gated cooldown keeps 503", reasons: []string{"upstream_model_unavailable", "upstream_model_unavailable"}},
		{name: "other cooldown keeps 503", reasons: []string{"upstream_404_model_not_found", "some_rate_limit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := cooledAccount(9751, tc.reasons[0]), cooledAccount(9752, tc.reasons[1])
			// Shipped defaults (platform-wide marking off) and no record TTL:
			// this answer depends on neither.
			store := &fakePlatformModelStore{}
			m := newModelNotFoundHarnessWith(t, store, []*service.Account{a, b}, map[int64]func() *http.Response{}, func(cfg *config.Config) {
				cfg.Gateway.AnthropicModelNotFoundTTL = 0
			})

			rec, c := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

			require.Empty(t, m.upstream.seen)
			require.Zero(t, store.lists)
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

// Candidates excluded for unrelated reasons (e.g. a proxy outage) must not
// turn a retired model's 404 back into a 503, and the request must not sit in
// the no-account wait first. A minority of 404s still reads as capacity.
func TestGatewayMessagesAnthropicModelNotFound_QuorumOfCandidates(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name    string
		cooled  int
		other   int
		want404 bool
	}{
		{name: "19 of 20 cooled", cooled: 19, other: 1, want404: true},
		{name: "16 of 21 cooled", cooled: 16, other: 5, want404: true},
		{name: "half cooled keeps 503", cooled: 5, other: 5},
		{name: "2 of 20 cooled keeps 503 (gated model)", cooled: 2, other: 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var accounts []*service.Account
			id := int64(9800)
			for i := 0; i < tc.cooled; i++ {
				id++
				accounts = append(accounts, cooledAccount(id, "upstream_404_model_unavailable"))
			}
			for i := 0; i < tc.other; i++ {
				id++
				accounts = append(accounts, cooledAccount(id, "some_rate_limit"))
			}
			store := &fakePlatformModelStore{}
			m := newModelNotFoundHarnessWith(t, store, accounts, map[int64]func() *http.Response{}, func(cfg *config.Config) {
				cfg.Gateway.Scheduling.NoAccountWaitTimeout = 2 * time.Second
			})

			start := time.Now()
			rec, c := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)
			elapsed := time.Since(start)

			require.Empty(t, m.upstream.seen)
			if tc.want404 {
				requireAnthropicModelNotFound(t, rec, c)
				require.Less(t, elapsed, time.Second, "a retired model must not wait for an account")
				return
			}
			require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
		})
	}
}

// Accounts that serve the model but are paused for now (rate window, temporary
// pause) are left out of scheduling, not out of the group. A few "model does
// not exist" cooldowns must not outvote them into a model 404: the answer stays
// a capacity error the client retries.
func TestGatewayMessagesAnthropicModelNotFound_PausedServingAccountsKeep503(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var accounts []*service.Account
	for id := int64(9901); id <= 9903; id++ {
		accounts = append(accounts, cooledAccount(id, "upstream_404_model_unavailable"))
	}
	store := &fakePlatformModelStore{}
	m := newModelNotFoundHarnessWith(t, store, accounts, map[int64]func() *http.Response{}, nil)
	for id := int64(9911); id <= 9918; id++ {
		acc := setupTokenAccount(id)
		acc.AccountGroups = []service.AccountGroup{{AccountID: id, GroupID: 9700}}
		m.repo.paused = append(m.repo.paused, *acc)
	}

	rec, _ := m.serve(t, "/v1/messages", retiredModelMessagesBody, m.h.Messages)

	require.Empty(t, m.upstream.seen)
	require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
}
