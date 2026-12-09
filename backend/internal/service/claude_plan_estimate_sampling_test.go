package service

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The 5h reading gets its own timestamp; the shared passive_usage_sampled_at
// also moves on weekly-only samples and would date the 5h reading too late.
func TestSamplePassiveUsage_DatesTheFiveHourReading(t *testing.T) {
	repo := &sessionWindowMockRepo{}
	svc := newRateLimitServiceForTest(repo)
	headers := http.Header{}
	headers.Set("anthropic-ratelimit-unified-5h-status", "allowed")
	headers.Set("anthropic-ratelimit-unified-5h-reset", strconv.FormatInt(time.Now().Add(3*time.Hour).Unix(), 10))
	headers.Set("anthropic-ratelimit-unified-5h-utilization", "0.42")

	svc.UpdateSessionWindow(context.Background(), &Account{ID: 9, Platform: PlatformAnthropic, Type: AccountTypeOAuth}, headers)

	require.NotEmpty(t, repo.updateExtraCalls)
	sample := repo.updateExtraCalls[len(repo.updateExtraCalls)-1].Updates
	require.Equal(t, 0.42, sample["session_window_utilization"])
	sampledAt, ok := sample[PassiveUsage5hSampledAtExtraKey].(string)
	require.True(t, ok)
	require.Equal(t, sample["passive_usage_sampled_at"], sampledAt)
	parsed, err := time.Parse(time.RFC3339, sampledAt)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now(), parsed, 2*time.Second)
	require.NotContains(t, sample, ClaudePlanEstimateExtraKey, "the hot path never estimates")
}

func TestSamplePassiveUsage_WeeklyOnlyLeavesFiveHourTimestamp(t *testing.T) {
	repo := &sessionWindowMockRepo{}
	svc := newRateLimitServiceForTest(repo)
	headers := http.Header{}
	headers.Set("anthropic-ratelimit-unified-7d-utilization", "0.63")
	headers.Set("anthropic-ratelimit-unified-7d-reset", strconv.FormatInt(time.Now().Add(72*time.Hour).Unix(), 10))

	svc.UpdateSessionWindow(context.Background(), &Account{ID: 9, Platform: PlatformAnthropic, Type: AccountTypeOAuth}, headers)

	require.Len(t, repo.updateExtraCalls, 1)
	require.Contains(t, repo.updateExtraCalls[0].Updates, "passive_usage_sampled_at")
	require.NotContains(t, repo.updateExtraCalls[0].Updates, PassiveUsage5hSampledAtExtraKey)
}

func TestSyncActiveToPassive_DatesTheFiveHourReading(t *testing.T) {
	repo := &sessionWindowMockRepo{}
	svc := &AccountUsageService{accountRepo: repo}
	reset := time.Now().Add(2 * time.Hour)
	svc.syncActiveToPassive(context.Background(), &Account{ID: 9, Platform: PlatformAnthropic, Type: AccountTypeOAuth}, &UsageInfo{
		FiveHour: &UsageProgress{Utilization: 37, ResetsAt: &reset},
	})

	require.Len(t, repo.updateExtraCalls, 1)
	updates := repo.updateExtraCalls[0].Updates
	require.InDelta(t, 0.37, updates["session_window_utilization"], 1e-9)
	require.Equal(t, updates["passive_usage_sampled_at"], updates[PassiveUsage5hSampledAtExtraKey])
}

type claudePlanUpdateAccountRepo struct {
	sessionWindowMockRepo
	account *Account
	saved   *Account
}

func (r *claudePlanUpdateAccountRepo) GetByID(context.Context, int64) (*Account, error) {
	return r.account, nil
}

func (r *claudePlanUpdateAccountRepo) Update(_ context.Context, account *Account) error {
	r.saved = account
	return nil
}

// Only the estimator writes the estimate: an account edit can neither forge
// nor drop it, so an owner cannot dress up an account for the administrator.
func TestUpdateAccount_KeepsStoredClaudePlanEstimate(t *testing.T) {
	stored := map[string]any{"plan": ClaudePlanPro, "full_window_usd": 30.0, "window_cost_usd": 9.0, "utilization": 0.3,
		"window_start": "2026-12-01T10:00:00Z", "measured_at": "2026-12-01T13:00:00Z"}
	newRepo := func() *claudePlanUpdateAccountRepo {
		return &claudePlanUpdateAccountRepo{account: &Account{
			ID: 3, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Status: StatusActive,
			Extra: map[string]any{ClaudePlanEstimateExtraKey: stored},
		}}
	}

	repo := newRepo()
	svc := &adminServiceImpl{accountRepo: repo}
	_, err := svc.UpdateAccount(context.Background(), 3, &UpdateAccountInput{Extra: map[string]any{
		"note":                     "edited",
		ClaudePlanEstimateExtraKey: map[string]any{"plan": ClaudePlanMax20x},
	}})
	require.NoError(t, err)
	require.NotNil(t, repo.saved)
	require.Equal(t, stored, repo.saved.Extra[ClaudePlanEstimateExtraKey])
	require.Equal(t, "edited", repo.saved.Extra["note"])

	// The account form never sends the key back (the DTO lifts it out of extra).
	repo = newRepo()
	svc = &adminServiceImpl{accountRepo: repo}
	_, err = svc.UpdateAccount(context.Background(), 3, &UpdateAccountInput{Extra: map[string]any{"note": "edited"}})
	require.NoError(t, err)
	require.Equal(t, stored, repo.saved.Extra[ClaudePlanEstimateExtraKey])
}
