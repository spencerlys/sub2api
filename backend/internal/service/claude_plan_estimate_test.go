package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClassifyClaudePlan_NearestOnLogScale(t *testing.T) {
	// Boundaries are the geometric means: sqrt(27*135) ≈ 60.374, sqrt(135*550) ≈ 272.489.
	for _, tc := range []struct {
		full float64
		want string
	}{
		{1, ClaudePlanPro},
		{27, ClaudePlanPro},
		{60.37, ClaudePlanPro},
		{60.38, ClaudePlanMax5x},
		{135, ClaudePlanMax5x},
		{272.48, ClaudePlanMax5x},
		{272.50, ClaudePlanMax20x},
		{550, ClaudePlanMax20x},
		{5000, ClaudePlanMax20x},
		{0, ""},
		{-10, ""},
		{math.Inf(1), ""},
		{math.NaN(), ""},
	} {
		require.Equal(t, tc.want, ClassifyClaudePlan(tc.full), "full window $%v", tc.full)
	}
}

func TestEstimateClaudePlan_RequiresEnoughEvidence(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	at := start.Add(3 * time.Hour)
	base := ClaudePlanSample{WindowCostUSD: 40, Utilization: 0.3, WindowStart: start, MeasuredAt: at}

	estimate, ok := EstimateClaudePlan(base)
	require.True(t, ok)
	require.Equal(t, ClaudePlanMax5x, estimate.Plan)
	require.Equal(t, 133.33, estimate.FullWindowUSD)
	require.Equal(t, 40.0, estimate.WindowCostUSD)
	require.Equal(t, 0.3, estimate.Utilization)
	require.Equal(t, start, estimate.WindowStart)
	require.Equal(t, at, estimate.MeasuredAt)

	for name, mutate := range map[string]func(*ClaudePlanSample){
		"utilisation below 10%":      func(s *ClaudePlanSample) { s.Utilization = 0.099 },
		"utilisation not a fraction": func(s *ClaudePlanSample) { s.Utilization = 42 },
		"cost below $5":              func(s *ClaudePlanSample) { s.WindowCostUSD = 4.99 },
		"no cost":                    func(s *ClaudePlanSample) { s.WindowCostUSD = 0 },
		"no measurement time":        func(s *ClaudePlanSample) { s.MeasuredAt = time.Time{} },
		"no window start":            func(s *ClaudePlanSample) { s.WindowStart = time.Time{} },
	} {
		t.Run(name, func(t *testing.T) {
			sample := base
			mutate(&sample)
			estimate, ok := EstimateClaudePlan(sample)
			require.False(t, ok)
			require.Nil(t, estimate)
		})
	}

	// Exactly at both thresholds is enough: $5 at 10% implies a $50 window (Pro).
	estimate, ok = EstimateClaudePlan(ClaudePlanSample{WindowCostUSD: 5, Utilization: 0.10, WindowStart: start, MeasuredAt: at})
	require.True(t, ok)
	require.Equal(t, ClaudePlanPro, estimate.Plan)

	// Calibration points classify as their own plan.
	for plan, cost := range map[string]float64{ClaudePlanPro: 13.5, ClaudePlanMax5x: 67.5, ClaudePlanMax20x: 275} {
		estimate, ok := EstimateClaudePlan(ClaudePlanSample{WindowCostUSD: cost, Utilization: 0.5, WindowStart: start, MeasuredAt: at})
		require.True(t, ok)
		require.Equal(t, plan, estimate.Plan)
	}
}

func TestShouldReplaceClaudePlanEstimate(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	stored := &ClaudePlanEstimate{Plan: ClaudePlanMax20x, WindowCostUSD: 200, MeasuredAt: now.Add(-48 * time.Hour)}
	newer := func(cost float64, age time.Duration) *ClaudePlanEstimate {
		return &ClaudePlanEstimate{Plan: ClaudePlanMax5x, WindowCostUSD: cost, MeasuredAt: now.Add(-age)}
	}

	require.True(t, ShouldReplaceClaudePlanEstimate(nil, newer(6, 0), now), "first estimate is stored")
	require.False(t, ShouldReplaceClaudePlanEstimate(stored, nil, now))
	require.True(t, ShouldReplaceClaudePlanEstimate(stored, newer(200.01, 0), now), "more gateway cost is better evidence")
	require.False(t, ShouldReplaceClaudePlanEstimate(stored, newer(200, 0), now), "equal evidence keeps the stored estimate")
	require.False(t, ShouldReplaceClaudePlanEstimate(stored, newer(30, 0), now), "a thinner sample must not flip a recent estimate")

	older := &ClaudePlanEstimate{Plan: ClaudePlanMax5x, WindowCostUSD: 500, MeasuredAt: stored.MeasuredAt.Add(-time.Minute)}
	require.False(t, ShouldReplaceClaudePlanEstimate(stored, older, now), "never go back to an older reading")

	week := &ClaudePlanEstimate{Plan: ClaudePlanMax20x, WindowCostUSD: 200, MeasuredAt: now.Add(-claudePlanEstimateRefreshAfter)}
	require.True(t, ShouldReplaceClaudePlanEstimate(week, newer(30, 0), now), "a week-old estimate gives way to a newer sample")
	almost := &ClaudePlanEstimate{Plan: ClaudePlanMax20x, WindowCostUSD: 200, MeasuredAt: now.Add(-claudePlanEstimateRefreshAfter + time.Minute)}
	require.False(t, ShouldReplaceClaudePlanEstimate(almost, newer(30, 0), now))
}

func TestClaudePlanEstimateExtraRoundTrip(t *testing.T) {
	estimate := &ClaudePlanEstimate{
		Plan:          ClaudePlanMax5x,
		FullWindowUSD: 133.33,
		WindowCostUSD: 40,
		Utilization:   0.3,
		WindowStart:   time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		MeasuredAt:    time.Date(2026, 12, 1, 13, 0, 0, 0, time.UTC),
	}
	// Extra comes back from JSONB as plain JSON values.
	raw, err := json.Marshal(map[string]any{ClaudePlanEstimateExtraKey: estimate.ExtraValue()})
	require.NoError(t, err)
	var extra map[string]any
	require.NoError(t, json.Unmarshal(raw, &extra))
	require.Equal(t, estimate, ClaudePlanEstimateFromExtra(extra))

	for name, value := range map[string]any{
		"absent":       nil,
		"not a map":    "max_5x",
		"unknown plan": map[string]any{"plan": "team", "full_window_usd": 100.0, "window_cost_usd": 30.0, "utilization": 0.3, "window_start": "2026-12-01T10:00:00Z", "measured_at": "2026-12-01T13:00:00Z"},
		"no time":      map[string]any{"plan": "pro", "full_window_usd": 30.0, "window_cost_usd": 6.0, "utilization": 0.2, "window_start": "2026-12-01T10:00:00Z"},
		"no evidence":  map[string]any{"plan": "pro", "full_window_usd": 30.0, "utilization": 0.2, "window_start": "2026-12-01T10:00:00Z", "measured_at": "2026-12-01T13:00:00Z"},
	} {
		require.Nil(t, ClaudePlanEstimateFromExtra(map[string]any{ClaudePlanEstimateExtraKey: value}), name)
	}
}

func TestClaudePlanReadingFromAccount(t *testing.T) {
	end := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	at := end.Add(-time.Hour)
	account := func(mutate func(*Account)) *Account {
		a := &Account{
			ID: 1, Platform: PlatformAnthropic, Type: AccountTypeOAuth, SessionWindowEnd: &end,
			Extra: map[string]any{
				"session_window_utilization":    0.4,
				PassiveUsage5hSampledAtExtraKey: at.Format(time.RFC3339),
				// The shared sample time moves on weekly-only readings and must not be
				// used while the 5h one exists.
				"passive_usage_sampled_at": end.Format(time.RFC3339),
			},
		}
		if mutate != nil {
			mutate(a)
		}
		return a
	}

	reading, ok := claudePlanReadingFromAccount(account(nil))
	require.True(t, ok)
	require.Equal(t, ClaudePlanSample{Utilization: 0.4, WindowStart: end.Add(-5 * time.Hour), MeasuredAt: at}, reading)

	_, ok = claudePlanReadingFromAccount(account(func(a *Account) { a.Type = AccountTypeSetupToken }))
	require.True(t, ok, "setup-token accounts carry the same headers")

	for name, mutate := range map[string]func(*Account){
		"api key account":     func(a *Account) { a.Type = AccountTypeAPIKey },
		"other platform":      func(a *Account) { a.Platform = PlatformOpenAI },
		"no window":           func(a *Account) { a.SessionWindowEnd = nil },
		"cleared utilisation": func(a *Account) { a.Extra["session_window_utilization"] = nil },
		"low utilisation":     func(a *Account) { a.Extra["session_window_utilization"] = 0.05 },
		"no sample time at all": func(a *Account) {
			delete(a.Extra, PassiveUsage5hSampledAtExtraKey)
			delete(a.Extra, "passive_usage_sampled_at")
		},
		"undated reading, shared time before the window": func(a *Account) {
			delete(a.Extra, PassiveUsage5hSampledAtExtraKey)
			a.Extra["passive_usage_sampled_at"] = end.Add(-6 * time.Hour).Format(time.RFC3339)
		},
		"reading from the previous window": func(a *Account) {
			a.Extra[PassiveUsage5hSampledAtExtraKey] = end.Add(-6 * time.Hour).Format(time.RFC3339)
		},
		"reading after the window": func(a *Account) {
			a.Extra[PassiveUsage5hSampledAtExtraKey] = end.Add(time.Minute).Format(time.RFC3339)
		},
	} {
		_, ok := claudePlanReadingFromAccount(account(mutate))
		require.False(t, ok, name)
	}
}

// Readings taken before the 5h timestamp existed are dated by the shared sample
// time, at most the window's end.
func TestClaudePlanReadingFromAccount_UndatedReadingUsesSharedSampleTime(t *testing.T) {
	end := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	account := func(sharedAt time.Time) *Account {
		return &Account{
			ID: 1, Platform: PlatformAnthropic, Type: AccountTypeOAuth, SessionWindowEnd: &end,
			Extra: map[string]any{"session_window_utilization": 0.4, "passive_usage_sampled_at": sharedAt.Format(time.RFC3339)},
		}
	}

	inWindow := end.Add(-2 * time.Hour)
	reading, ok := claudePlanReadingFromAccount(account(inWindow))
	require.True(t, ok)
	require.Equal(t, ClaudePlanSample{Utilization: 0.4, WindowStart: end.Add(-5 * time.Hour), MeasuredAt: inWindow}, reading)

	reading, ok = claudePlanReadingFromAccount(account(end.Add(3 * time.Hour)))
	require.True(t, ok)
	require.Equal(t, end, reading.MeasuredAt, "a later weekly-only sample must not reach past the window")
}

func TestKeepStoredClaudePlanEstimate(t *testing.T) {
	stored := map[string]any{ClaudePlanEstimateExtraKey: map[string]any{"plan": "pro"}}
	next := map[string]any{"x": 1, ClaudePlanEstimateExtraKey: map[string]any{"plan": "max_20x"}}
	keepStoredClaudePlanEstimate(next, stored)
	require.Equal(t, map[string]any{"plan": "pro"}, next[ClaudePlanEstimateExtraKey], "a client cannot overwrite the estimate")

	next = map[string]any{ClaudePlanEstimateExtraKey: map[string]any{"plan": "max_20x"}}
	keepStoredClaudePlanEstimate(next, nil)
	require.NotContains(t, next, ClaudePlanEstimateExtraKey, "a client cannot create an estimate")

	next = map[string]any{"x": 1}
	keepStoredClaudePlanEstimate(next, stored)
	require.Contains(t, next, ClaudePlanEstimateExtraKey, "an edit that omits the key keeps the estimate")
}

// --- ClaudePlanEstimateService ---

type claudePlanAccountsFake struct {
	accounts []Account
	listErr  error
	updates  []ueCall
}

func (f *claudePlanAccountsFake) ListByPlatform(_ context.Context, platform string) ([]Account, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]Account, 0, len(f.accounts))
	for _, a := range f.accounts {
		if a.Platform == platform {
			out = append(out, a)
		}
	}
	return out, nil
}

func (f *claudePlanAccountsFake) UpdateExtra(_ context.Context, id int64, updates map[string]any) error {
	f.updates = append(f.updates, ueCall{ID: id, Updates: updates})
	for i := range f.accounts {
		if f.accounts[i].ID == id {
			for k, v := range updates {
				f.accounts[i].Extra[k] = v
			}
		}
	}
	return nil
}

type claudePlanCostsFake struct {
	cost  map[int64]float64
	calls [][]AccountCostRange
}

func (f *claudePlanCostsFake) SumAccountStandardCostInRanges(_ context.Context, ranges []AccountCostRange) (map[int64]float64, error) {
	f.calls = append(f.calls, ranges)
	out := make(map[int64]float64, len(ranges))
	for _, r := range ranges {
		out[r.AccountID] = f.cost[r.AccountID]
	}
	return out, nil
}

func claudePlanTestAccount(id int64, platform, accountType string, end time.Time, utilization float64, at time.Time) Account {
	return Account{
		ID: id, Platform: platform, Type: accountType, SessionWindowEnd: &end,
		Extra: map[string]any{
			"session_window_utilization":    utilization,
			PassiveUsage5hSampledAtExtraKey: at.UTC().Format(time.RFC3339),
		},
	}
}

func TestClaudePlanEstimateService_RunOnce(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	end := now.Add(2 * time.Hour)
	at := now.Add(-time.Minute)
	accounts := &claudePlanAccountsFake{accounts: []Account{
		claudePlanTestAccount(1, PlatformAnthropic, AccountTypeOAuth, end, 0.4, at),      // $60 / 40% -> $150 Max 5x
		claudePlanTestAccount(2, PlatformAnthropic, AccountTypeSetupToken, end, 0.5, at), // $3 -> too little cost
		claudePlanTestAccount(3, PlatformAnthropic, AccountTypeOAuth, end, 0.05, at),     // too little utilisation, never summed
		claudePlanTestAccount(4, PlatformAnthropic, AccountTypeAPIKey, end, 0.9, at),     // not a subscription account
		claudePlanTestAccount(5, PlatformOpenAI, AccountTypeOAuth, end, 0.9, at),         // other platform
	}}
	costs := &claudePlanCostsFake{cost: map[int64]float64{1: 60, 2: 3}}
	svc := NewClaudePlanEstimateService(accounts, costs, time.Minute)
	svc.now = func() time.Time { return now }

	updated, err := svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, updated)

	require.Len(t, costs.calls, 1, "one aggregate query per run, not one per account")
	require.ElementsMatch(t, []AccountCostRange{
		{AccountID: 1, Start: end.Add(-5 * time.Hour), End: at.Truncate(time.Second)},
		{AccountID: 2, Start: end.Add(-5 * time.Hour), End: at.Truncate(time.Second)},
	}, costs.calls[0], "cost is summed from the window start up to the reading")

	require.Len(t, accounts.updates, 1)
	require.Equal(t, int64(1), accounts.updates[0].ID)
	require.Equal(t, []string{ClaudePlanEstimateExtraKey}, keysOf(accounts.updates[0].Updates), "the estimator writes nothing else")
	stored := ClaudePlanEstimateFromExtra(accounts.accounts[0].Extra)
	require.NotNil(t, stored)
	require.Equal(t, ClaudePlanMax5x, stored.Plan)
	require.Equal(t, 150.0, stored.FullWindowUSD)

	// An unchanged reading is not summed again.
	updated, err = svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Zero(t, updated)
	require.Len(t, costs.calls, 1)

	// The window resets: utilisation is cleared, the stored estimate stays.
	accounts.accounts[0].Extra["session_window_utilization"] = nil
	updated, err = svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Zero(t, updated)
	require.Equal(t, stored, ClaudePlanEstimateFromExtra(accounts.accounts[0].Extra))

	// A thin early reading of the next window does not replace it.
	nextEnd := end.Add(5 * time.Hour)
	nextAt := end.Add(time.Hour)
	now = nextAt.Add(time.Minute)
	accounts.accounts[0].SessionWindowEnd = &nextEnd
	accounts.accounts[0].Extra["session_window_utilization"] = 0.2
	accounts.accounts[0].Extra[PassiveUsage5hSampledAtExtraKey] = nextAt.Format(time.RFC3339)
	costs.cost[1] = 8 // $8 / 20% -> $40 Pro, but only $8 of evidence against $60
	updated, err = svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Zero(t, updated)
	require.Equal(t, ClaudePlanMax5x, ClaudePlanEstimateFromExtra(accounts.accounts[0].Extra).Plan)

	// A later reading of that window with more evidence does.
	laterAt := nextAt.Add(2 * time.Hour)
	now = laterAt.Add(time.Minute)
	accounts.accounts[0].Extra["session_window_utilization"] = 0.9
	accounts.accounts[0].Extra[PassiveUsage5hSampledAtExtraKey] = laterAt.Format(time.RFC3339)
	costs.cost[1] = 450 // $450 / 90% -> $500 Max 20x
	updated, err = svc.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, updated)
	require.Equal(t, ClaudePlanMax20x, ClaudePlanEstimateFromExtra(accounts.accounts[0].Extra).Plan)
}

func TestClaudePlanEstimateService_RunOnceErrors(t *testing.T) {
	svc := NewClaudePlanEstimateService(&claudePlanAccountsFake{listErr: errors.New("db down")}, &claudePlanCostsFake{}, time.Minute)
	_, err := svc.RunOnce(context.Background())
	require.Error(t, err)

	// Without a cost reader the service is inert.
	inert := NewClaudePlanEstimateService(&claudePlanAccountsFake{}, nil, time.Minute)
	updated, err := inert.RunOnce(context.Background())
	require.NoError(t, err)
	require.Zero(t, updated)
	inert.Start()
	inert.Stop()
}

func keysOf(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
