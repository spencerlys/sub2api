//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/stretchr/testify/require"
)

// recordingPlatformModelStore mirrors the Redis store's rules in memory: one
// record per (model, account) holding the client request id, a mark once
// enough distinct accounts and requests agree and the model was not served
// recently, a short mark for a model never served, and a success clearing
// everything.
type recordingPlatformModelStore struct {
	mu          sync.Mutex
	models      map[string]time.Time
	notFound    map[string]map[int64]string
	served      map[string]bool
	servedEver  map[string]bool
	marks       []string
	records     []PlatformModelNotFoundRecord
	servedCalls []string
	lists       int
	listErr     error
	recordErr   error
	// listGate, when set, blocks ListPlatformModelsUnavailable until closed.
	listGate chan struct{}
}

func (r *recordingPlatformModelStore) RecordPlatformModelNotFound(_ context.Context, rec PlatformModelNotFoundRecord) (PlatformModelNotFoundResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.recordErr != nil {
		return PlatformModelNotFoundResult{}, r.recordErr
	}
	r.records = append(r.records, rec)
	if r.notFound == nil {
		r.notFound = map[string]map[int64]string{}
	}
	if r.notFound[rec.Model] == nil {
		r.notFound[rec.Model] = map[int64]string{}
	}
	r.notFound[rec.Model][rec.AccountID] = rec.RequestID
	requests := map[string]bool{}
	for _, id := range r.notFound[rec.Model] {
		requests[id] = true
	}
	res := PlatformModelNotFoundResult{Accounts: len(r.notFound[rec.Model]), Requests: len(requests)}
	if res.Accounts < rec.MinAccounts || res.Requests < rec.MinRequests || r.served[rec.Model] {
		return res, nil
	}
	until := rec.Until
	if !r.servedEver[rec.Model] {
		until = rec.UnservedUntil
	}
	if !until.After(time.Now()) {
		return res, nil
	}
	if r.models == nil {
		r.models = map[string]time.Time{}
	}
	r.models[rec.Model] = until
	r.marks = append(r.marks, rec.Platform+":"+rec.Model)
	res.Marked, res.Until = true, until
	return res, nil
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

func (r *recordingPlatformModelStore) ClearPlatformModelUnavailable(_ context.Context, _ string, model string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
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

func (r *recordingPlatformModelStore) listCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lists
}

func (r *recordingPlatformModelStore) ListPlatformModelsUnavailable(context.Context, string) (map[string]time.Time, error) {
	r.mu.Lock()
	r.lists++
	gate := r.listGate
	r.mu.Unlock()
	if gate != nil {
		<-gate
	}
	r.mu.Lock()
	defer r.mu.Unlock()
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

func requestCtx(id string) context.Context {
	return context.WithValue(context.Background(), ctxkey.ClientRequestID, id)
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

func TestHandleUpstreamModelNotFound_RecordsAnthropicModelNotFound(t *testing.T) {
	const model = "claude-sonnet-4-5-20250929"
	notFound := []byte(`{"type":"error","error":{"type":"not_found_error","message":"model: claude-sonnet-4-5-20250929"}}`)
	oauth := func() *Account {
		return &Account{ID: 1, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true}
	}
	for _, tc := range []struct {
		name        string
		account     *Account
		requested   string
		body        []byte
		ttl         time.Duration
		minAccounts int
		ctx         context.Context
		wantRecord  bool
	}{
		{name: "oauth exact model", account: oauth(), requested: model, body: notFound, ttl: time.Hour, minAccounts: 1, ctx: requestCtx("r1"), wantRecord: true},
		{name: "setup token", account: &Account{ID: 2, Platform: PlatformAnthropic, Type: AccountTypeSetupToken, Status: StatusActive}, requested: model, body: notFound, ttl: time.Hour, minAccounts: 1, ctx: requestCtx("r1"), wantRecord: true},
		{name: "default min accounts 0 is off", account: oauth(), requested: model, body: notFound, ttl: time.Hour, minAccounts: 0, ctx: requestCtx("r1")},
		{name: "ttl 0 is off", account: oauth(), requested: model, body: notFound, ttl: 0, minAccounts: 1, ctx: requestCtx("r1")},
		{name: "no request id", account: oauth(), requested: model, body: notFound, ttl: time.Hour, minAccounts: 1, ctx: context.Background()},
		{name: "api key account", account: &Account{ID: 3, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, Status: StatusActive}, requested: model, body: notFound, ttl: time.Hour, minAccounts: 1, ctx: requestCtx("r1")},
		{name: "names a different model", account: oauth(), requested: "claude-opus-4-1-20250805", body: notFound, ttl: time.Hour, minAccounts: 1, ctx: requestCtx("r1")},
		{name: "entitlement wording", account: oauth(), requested: model, body: []byte(`{"type":"error","error":{"type":"permission_error","message":"Your organization does not have access to claude-sonnet-4-5-20250929"}}`), ttl: time.Hour, minAccounts: 1, ctx: requestCtx("r1")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Gateway.AnthropicModelNotFoundTTL = tc.ttl
			cfg.Gateway.AnthropicModelNotFoundMinAccounts = tc.minAccounts
			cfg.Gateway.AnthropicModelNotFoundUnservedMarkTTL = time.Hour
			repo := &modelCooldownRepo{}
			store := &recordingPlatformModelStore{}
			svc := NewRateLimitService(repo, nil, cfg, nil, nil)
			svc.SetPlatformModelUnavailableStore(store)

			status := http.StatusNotFound
			if tc.name == "entitlement wording" {
				status = http.StatusForbidden
			}
			svc.HandleUpstreamModelNotFound(tc.ctx, tc.account, tc.requested, status, tc.body)

			require.NotEmpty(t, repo.scopes, "the per-account cooldown is always written")
			if tc.wantRecord {
				require.Len(t, store.records, 1)
				require.Equal(t, model, store.records[0].Model)
				require.Equal(t, "r1", store.records[0].RequestID)
				require.Equal(t, anthropicModelNotFoundMinRequests, store.records[0].MinRequests)
				require.Empty(t, store.marks, "one request never marks, even with min_accounts 1")
				return
			}
			require.Empty(t, store.records)
		})
	}
}

// With the defaults (min_accounts 0) the platform-wide store is never touched:
// no record, no read, no success write.
func TestAnthropicModelNotFound_DefaultConfigTouchesNoStore(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.AnthropicModelNotFoundTTL = 7 * 24 * time.Hour
	cfg.Gateway.AnthropicModelNotFoundUnservedMarkTTL = time.Hour
	cfg.Gateway.AnthropicModelNotFoundSuccessLookback = 720 * time.Hour
	store := &recordingPlatformModelStore{models: map[string]time.Time{thresholdModel: time.Now().Add(time.Hour)}}
	svc := NewRateLimitService(&modelCooldownRepo{}, nil, cfg, nil, nil)
	svc.SetPlatformModelUnavailableStore(store)

	for i, id := range []int64{1, 2, 3, 4} {
		reportNotFoundIn(svc, requestCtx(fmt.Sprintf("req-%d", i)), id)
	}
	svc.NoteAnthropicModelServed(&Account{ID: 9, Platform: PlatformAnthropic, Type: AccountTypeOAuth}, thresholdModel)
	require.Nil(t, svc.anthropicNotFoundModels(context.Background()), "a leftover mark is not honoured while off")
	time.Sleep(20 * time.Millisecond)

	store.mu.Lock()
	defer store.mu.Unlock()
	require.Empty(t, store.records)
	require.Empty(t, store.servedCalls)
	require.Zero(t, store.lists)
}

func newThresholdRateLimitService(store *recordingPlatformModelStore) *RateLimitService {
	cfg := &config.Config{}
	cfg.Gateway.AnthropicModelNotFoundTTL = 7 * 24 * time.Hour
	cfg.Gateway.AnthropicModelNotFoundMinAccounts = 3
	cfg.Gateway.AnthropicModelNotFoundUnservedMarkTTL = time.Hour
	cfg.Gateway.AnthropicModelNotFoundSuccessLookback = 720 * time.Hour
	svc := NewRateLimitService(&modelCooldownRepo{}, nil, cfg, nil, nil)
	svc.SetPlatformModelUnavailableStore(store)
	return svc
}

const thresholdModel = "claude-sonnet-4-5-20250929"

var thresholdNotFound = []byte(`{"type":"error","error":{"type":"not_found_error","message":"model: claude-sonnet-4-5-20250929"}}`)

func reportNotFoundIn(svc *RateLimitService, ctx context.Context, accountID int64) {
	acc := &Account{ID: accountID, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true}
	svc.HandleUpstreamModelNotFound(ctx, acc, thresholdModel, http.StatusNotFound, thresholdNotFound)
}

// reportNotFound reports each 404 from its own client request.
func reportNotFound(svc *RateLimitService, accountID int64) {
	reportNotFoundIn(svc, requestCtx(fmt.Sprintf("req-%d", accountID)), accountID)
}

// One client request failing over across several accounts can never mark a
// model by itself; a second, distinct request is needed.
func TestAnthropicModelNotFound_SingleRequestFailoverDoesNotMark(t *testing.T) {
	store := &recordingPlatformModelStore{servedEver: map[string]bool{thresholdModel: true}}
	svc := newThresholdRateLimitService(store)
	one := requestCtx("one-request")

	for id := int64(1); id <= 4; id++ {
		reportNotFoundIn(svc, one, id)
	}
	require.Empty(t, store.marks, "four accounts from one request do not mark")
	require.Empty(t, svc.anthropicNotFoundModels(context.Background()))

	reportNotFoundIn(svc, requestCtx("another-request"), 5)
	require.Equal(t, []string{"anthropic:" + thresholdModel}, store.marks)
	require.Contains(t, svc.anthropicNotFoundModels(context.Background()), thresholdModel, "the mark is visible at once on this instance")
}

func TestAnthropicModelNotFound_MarksOnlyAfterThreeDistinctAccounts(t *testing.T) {
	store := &recordingPlatformModelStore{servedEver: map[string]bool{thresholdModel: true}}
	svc := newThresholdRateLimitService(store)

	reportNotFound(svc, 1)
	reportNotFound(svc, 1)
	reportNotFound(svc, 2)
	require.Empty(t, store.marks, "one or two accounts may be an account-level limit")
	require.Empty(t, svc.anthropicNotFoundModels(context.Background()))

	reportNotFound(svc, 3)
	require.Equal(t, []string{"anthropic:" + thresholdModel}, store.marks)
	until := svc.anthropicNotFoundModels(context.Background())[thresholdModel]
	require.WithinDuration(t, time.Now().Add(7*24*time.Hour), until, time.Minute, "a model served before gets the full TTL")
}

// A model no account was ever seen serving (e.g. a staggered rollout) is
// marked only for the short unserved TTL.
func TestAnthropicModelNotFound_UnservedModelMarkIsShort(t *testing.T) {
	store := &recordingPlatformModelStore{}
	svc := newThresholdRateLimitService(store)
	for id := int64(1); id <= 3; id++ {
		reportNotFound(svc, id)
	}
	require.Equal(t, []string{"anthropic:" + thresholdModel}, store.marks)
	require.WithinDuration(t, time.Now().Add(7*24*time.Hour), store.records[2].Until, time.Minute)
	require.WithinDuration(t, time.Now().Add(time.Hour), store.records[2].UnservedUntil, time.Minute)
	require.WithinDuration(t, time.Now().Add(time.Hour), svc.anthropicNotFoundModels(context.Background())[thresholdModel], time.Minute)

	store2 := &recordingPlatformModelStore{}
	svc2 := newThresholdRateLimitService(store2)
	svc2.cfg.Gateway.AnthropicModelNotFoundUnservedMarkTTL = 0
	for id := int64(1); id <= 3; id++ {
		reportNotFound(svc2, id)
	}
	require.True(t, store2.records[2].UnservedUntil.IsZero(), "0 = never mark a model that was never served")
	require.Empty(t, store2.marks)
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

func TestAnthropicModelNotFound_AdminClear(t *testing.T) {
	store := &recordingPlatformModelStore{}
	svc := newThresholdRateLimitService(store)
	for id := int64(1); id <= 3; id++ {
		reportNotFound(svc, id)
	}
	marks, err := svc.AnthropicModelNotFoundMarks(context.Background())
	require.NoError(t, err)
	require.Contains(t, marks, thresholdModel)

	cleared, err := svc.ClearAnthropicModelNotFoundMark(context.Background(), thresholdModel)
	require.NoError(t, err)
	require.True(t, cleared)
	require.Empty(t, svc.anthropicNotFoundModels(context.Background()), "cleared locally at once")
	marks, err = svc.AnthropicModelNotFoundMarks(context.Background())
	require.NoError(t, err)
	require.Empty(t, marks)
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

func TestClaimServedWrite_MapStaysBounded(t *testing.T) {
	r := &anthropicModelNotFoundRegistry{}
	now := time.Now()
	for i := 0; i < 5*anthropicModelServedWritesMax; i++ {
		require.True(t, r.claimServedWrite(fmt.Sprintf("model-%d", i), false, now))
		require.LessOrEqual(t, len(r.servedWrites), anthropicModelServedWritesMax)
	}
	// Entries past the throttle interval are dropped first when full.
	later := now.Add(anthropicModelServedWriteInterval)
	require.True(t, r.claimServedWrite("fresh", false, later))
	require.Len(t, r.servedWrites, 1)
	require.False(t, r.claimServedWrite("fresh", false, later), "throttling still works")
}

func TestAnthropicModelNotFound_RecordErrorFailsOpen(t *testing.T) {
	store := &recordingPlatformModelStore{recordErr: errors.New("redis down")}
	svc := newThresholdRateLimitService(store)
	for id := int64(1); id <= 3; id++ {
		reportNotFound(svc, id)
	}
	require.Empty(t, svc.anthropicNotFoundModels(context.Background()))
}

// makeSnapshotStale ages the cached snapshot past its refresh period.
func makeSnapshotStale(r *anthropicModelNotFoundRegistry) {
	old := r.snapshot.Load()
	r.snapshot.Store(&anthropicModelNotFoundSnapshot{models: old.models, fetchedAt: time.Now().Add(-time.Minute)})
}

func TestAnthropicNotFoundModels_CachesAndFailsOpen(t *testing.T) {
	store := &recordingPlatformModelStore{models: map[string]time.Time{
		"claude-live":    time.Now().Add(time.Hour),
		"claude-expired": time.Now().Add(-time.Second),
	}}
	svc := newThresholdRateLimitService(store)

	got := svc.anthropicNotFoundModels(context.Background())
	require.Contains(t, got, "claude-live")
	require.NotContains(t, got, "claude-expired")
	svc.anthropicNotFoundModels(context.Background())
	require.Equal(t, 1, store.listCount(), "the set is cached in process between refreshes")

	store.mu.Lock()
	store.listErr = errors.New("redis down")
	store.mu.Unlock()
	makeSnapshotStale(svc.anthropicModelNotFound)
	require.Contains(t, svc.anthropicNotFoundModels(context.Background()), "claude-live", "a stale snapshot is served while refreshing")
	require.Eventually(t, func() bool {
		return len(svc.anthropicNotFoundModels(context.Background())) == 0
	}, 2*time.Second, 5*time.Millisecond, "a failed refresh fails open")
}

// A stale snapshot is returned at once while one background refresh is stuck
// on Redis; concurrent readers neither block nor start more reads.
func TestAnthropicNotFoundModels_ReadDoesNotBlockDuringRefresh(t *testing.T) {
	store := &recordingPlatformModelStore{models: map[string]time.Time{"claude-old": time.Now().Add(time.Hour)}}
	svc := newThresholdRateLimitService(store)
	require.Contains(t, svc.anthropicNotFoundModels(context.Background()), "claude-old")
	require.Equal(t, 1, store.listCount())

	gate := make(chan struct{})
	store.mu.Lock()
	store.listGate = gate
	store.models = map[string]time.Time{"claude-new": time.Now().Add(time.Hour)}
	store.mu.Unlock()
	makeSnapshotStale(svc.anthropicModelNotFound)

	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got := svc.anthropicNotFoundModels(context.Background())
			if _, ok := got["claude-old"]; !ok {
				t.Error("stale snapshot not served")
			}
		}()
	}
	wg.Wait()
	require.Less(t, time.Since(start), 200*time.Millisecond, "readers do not wait for the refresh")
	require.Eventually(t, func() bool { return store.listCount() == 2 }, time.Second, 2*time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	require.Equal(t, 2, store.listCount(), "single flight: one refresh in progress")

	close(gate)
	require.Eventually(t, func() bool {
		_, ok := svc.anthropicNotFoundModels(context.Background())["claude-new"]
		return ok
	}, 2*time.Second, 5*time.Millisecond)
}

func TestAnthropicModelNotFoundQuorum(t *testing.T) {
	for _, tc := range []struct {
		cooled, total int
		want          bool
	}{
		{0, 0, false}, {0, 5, false}, {1, 1, true}, {2, 2, true},
		{2, 3, false}, {3, 4, true}, {3, 6, false}, {5, 10, false}, {6, 10, true},
		{16, 21, true}, {2, 20, false}, {10, 21, false},
	} {
		if got := anthropicModelNotFoundQuorum(tc.cooled, tc.total); got != tc.want {
			t.Fatalf("quorum(%d,%d)=%v want %v", tc.cooled, tc.total, got, tc.want)
		}
	}
}
