//go:build unit

package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type fixedModelDiagnoser struct {
	result service.ModelAvailabilityDiagnosis
	calls  int
}

func (d *fixedModelDiagnoser) DiagnoseModelAvailabilityForPlatform(context.Context, *int64, string, string) service.ModelAvailabilityDiagnosis {
	d.calls++
	return d.result
}

func TestNoAccountWaitBudget(t *testing.T) {
	ctx := context.Background()
	groupID := int64(1)
	ok := service.ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
	budget := 5 * time.Second
	noAccount := service.ErrNoAvailableAccounts
	for _, tc := range []struct {
		name   string
		budget time.Duration
		err    error
		diag   service.ModelAvailabilityDiagnosis
		want   time.Duration
	}{
		{name: "feature off", budget: 0, err: noAccount, diag: ok, want: 0},
		{name: "transient no account", budget: budget, err: noAccount, diag: ok, want: budget},
		{name: "wrapped scheduler reason", budget: budget, err: fmt.Errorf("%w supporting model: m (rpm_limited=2)", noAccount), diag: ok, want: budget},
		{name: "other error", budget: budget, err: errors.New("database down"), diag: ok, want: 0},
		{name: "channel pricing restriction", budget: budget, err: fmt.Errorf("%w supporting model: m (channel pricing restriction)", noAccount), diag: ok, want: 0},
		{name: "composite platform unknown", budget: budget, err: fmt.Errorf("%w supporting model: m (composite target platform unknown)", noAccount), diag: ok, want: 0},
		{name: "no accounts in group", budget: budget, err: noAccount, diag: service.ModelAvailabilityDiagnosis{}, want: 0},
		{name: "model not supported", budget: budget, err: noAccount, diag: service.ModelAvailabilityDiagnosis{HasAccountsInPool: true}, want: 0},
		{name: "cooldown longer than budget", budget: budget, err: noAccount, diag: service.ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true, RetryAfterSeconds: 60}, want: 0},
		{name: "cooldown within budget", budget: budget, err: noAccount, diag: service.ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true, RetryAfterSeconds: 3}, want: budget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diag := &fixedModelDiagnoser{result: tc.diag}
			require.Equal(t, tc.want, noAccountWaitBudget(ctx, tc.budget, tc.err, diag, &groupID, "claude-sonnet-4.5", service.PlatformAnthropic))
		})
	}
}

func TestPollWithPing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	newCtx := func(ctx context.Context) (*gin.Context, *httptest.ResponseRecorder) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil).WithContext(ctx)
		return c, rec
	}
	helper := NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatClaude, 30*time.Millisecond)

	t.Run("stops on success and pings streams while waiting", func(t *testing.T) {
		c, rec := newCtx(context.Background())
		tries := 0
		streamStarted := false
		got := helper.pollWithPing(c, 2*time.Second, 50*time.Millisecond, true, &streamStarted, func() bool {
			tries++
			return tries == 3
		})
		require.True(t, got)
		require.Equal(t, 3, tries)
		require.True(t, streamStarted)
		require.Contains(t, rec.Body.String(), `data: {"type": "ping"}`)
	})

	t.Run("bounded by the budget", func(t *testing.T) {
		c, rec := newCtx(context.Background())
		tries := 0
		streamStarted := false
		start := time.Now()
		got := helper.pollWithPing(c, 300*time.Millisecond, 50*time.Millisecond, false, &streamStarted, func() bool {
			tries++
			return false
		})
		require.False(t, got)
		require.Less(t, time.Since(start), time.Second)
		require.LessOrEqual(t, tries, 6, "one try per interval at most")
		require.Positive(t, tries)
		require.False(t, streamStarted, "non-stream requests get no pings")
		require.Empty(t, rec.Body.String())
	})

	t.Run("client disconnect ends the wait", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		c, _ := newCtx(ctx)
		streamStarted := false
		time.AfterFunc(80*time.Millisecond, cancel)
		start := time.Now()
		got := helper.pollWithPing(c, 10*time.Second, 50*time.Millisecond, true, &streamStarted, func() bool { return false })
		require.False(t, got)
		require.Less(t, time.Since(start), 2*time.Second)
	})
}

// availableAfterSchedulerCache reports the account as unschedulable until
// availableAt, emulating an account that frees up while the request waits.
type availableAfterSchedulerCache struct {
	fakeSchedulerCache
	mu          sync.Mutex
	availableAt time.Time
	snapshots   atomic.Int32
}

func (f *availableAfterSchedulerCache) current() []*service.Account {
	f.mu.Lock()
	defer f.mu.Unlock()
	if time.Now().After(f.availableAt) {
		return f.accounts
	}
	out := make([]*service.Account, 0, len(f.accounts))
	for _, acc := range f.accounts {
		cp := *acc
		cp.Schedulable = false
		out = append(out, &cp)
	}
	return out
}

func (f *availableAfterSchedulerCache) GetSnapshot(context.Context, service.SchedulerBucket) ([]*service.Account, bool, error) {
	f.snapshots.Add(1)
	return f.current(), true, nil
}

func (f *availableAfterSchedulerCache) GetAccount(_ context.Context, id int64) (*service.Account, error) {
	for _, acc := range f.current() {
		if acc.ID == id {
			return acc, nil
		}
	}
	return nil, nil
}

func TestGatewayMessagesNoAccountWait(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name        string
		stream      bool
		budget      time.Duration
		availableIn time.Duration
		cancelAfter time.Duration
		wantStatus  int
		wantCalls   int
		maxDuration time.Duration
		minDuration time.Duration
	}{
		{name: "off answers at once", budget: 0, availableIn: 300 * time.Millisecond, wantStatus: http.StatusServiceUnavailable, wantCalls: 0, maxDuration: 250 * time.Millisecond},
		{name: "account frees up within budget", budget: 3 * time.Second, availableIn: 700 * time.Millisecond, wantStatus: http.StatusOK, wantCalls: 1, minDuration: 500 * time.Millisecond, maxDuration: 2500 * time.Millisecond},
		{name: "streaming account frees up within budget", stream: true, budget: 3 * time.Second, availableIn: 700 * time.Millisecond, wantStatus: http.StatusOK, wantCalls: 1, minDuration: 500 * time.Millisecond, maxDuration: 2500 * time.Millisecond},
		{name: "budget spent", budget: 800 * time.Millisecond, availableIn: time.Hour, wantStatus: http.StatusServiceUnavailable, wantCalls: 0, minDuration: 700 * time.Millisecond, maxDuration: 2 * time.Second},
		{name: "client disconnects while waiting", budget: 10 * time.Second, availableIn: time.Hour, cancelAfter: 300 * time.Millisecond, wantCalls: 0, maxDuration: 2 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groupID := int64(9600)
			group := &service.Group{
				ID: groupID, Hydrated: true, Platform: service.PlatformAnthropic, Status: service.StatusActive,
				RateMultiplier: 1, SubscriptionType: service.SubscriptionTypeStandard,
			}
			account := &service.Account{
				ID: 9601, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
				Status: service.StatusActive, Schedulable: true, Concurrency: 1,
				Credentials:   map[string]any{"api_key": "test-key"},
				Extra:         map[string]any{"anthropic_passthrough": true},
				AccountGroups: []service.AccountGroup{{AccountID: 9601, GroupID: groupID}},
			}
			responseBody := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-4.5","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`
			contentType := "application/json"
			if tc.stream {
				responseBody = compatStreamUsagePartialStream + compatStreamUsageCompletion
				contentType = "text/event-stream"
			}
			upstream := &stickyWritebackUpstream{responses: map[int64]func() *http.Response{
				account.ID: func() *http.Response {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{contentType}},
						Body:       &stickyWritebackBody{Reader: strings.NewReader(responseBody), finish: func() {}},
					}
				},
			}}
			cfg := &config.Config{RunMode: config.RunModeSimple}
			cfg.Gateway.Scheduling.NoAccountWaitTimeout = tc.budget
			schedCache := &availableAfterSchedulerCache{fakeSchedulerCache: fakeSchedulerCache{accounts: []*service.Account{account}}, availableAt: time.Now().Add(tc.availableIn)}
			snapshot := service.NewSchedulerSnapshotService(schedCache, nil, nil, nil, nil)
			gw := service.NewGatewayService(
				nil, &fakeGroupRepo{group: group}, nil, nil, nil, nil, nil, &stickyWritebackCache{}, cfg,
				snapshot, nil, service.NewBillingService(cfg, nil), nil, nil, nil, upstream,
				&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
			)
			billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billingCache.Stop)
			h := &GatewayHandler{
				gatewayService: gw, billingCacheService: billingCache, cfg: cfg, maxAccountSwitches: 1,
				concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatClaude, 200*time.Millisecond),
			}
			requestBody := fmt.Sprintf(`{"model":"claude-sonnet-4.5","max_tokens":16,"stream":%t,"messages":[{"role":"user","content":"no account wait test"}]}`, tc.stream)
			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			if tc.cancelAfter > 0 {
				time.AfterFunc(tc.cancelAfter, cancel)
			}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(requestBody)).WithContext(ctx)
			c.Request.Header.Set("Content-Type", "application/json")
			key := &service.APIKey{ID: 9602, UserID: 9603, GroupID: &groupID, Group: group, User: &service.User{ID: 9603, Balance: 100}}
			c.Set(string(middleware.ContextKeyAPIKey), key)
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 9603})

			start := time.Now()
			h.Messages(c)
			elapsed := time.Since(start)

			require.Len(t, upstream.seen, tc.wantCalls, "waiting must never send anything upstream")
			if tc.wantStatus != 0 {
				require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
			}
			require.LessOrEqual(t, elapsed, tc.maxDuration)
			require.GreaterOrEqual(t, elapsed, tc.minDuration)
			if tc.stream && tc.wantStatus == http.StatusOK {
				body := rec.Body.String()
				require.Contains(t, body, `data: {"type": "ping"}`, "streams keep receiving wait pings")
				require.Less(t, strings.Index(body, `data: {"type": "ping"}`), strings.Index(body, "message_start"))
			}
			if tc.budget == 0 {
				require.LessOrEqual(t, schedCache.snapshots.Load(), int32(3), "feature off: no re-selection")
			}
		})
	}
}
