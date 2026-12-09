package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestSumAccountStandardCostInRanges_OneQueryForAllAccounts(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	repo := newUsageLogRepositoryWithSQL(nil, db)

	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	ranges := []service.AccountCostRange{
		{AccountID: 1, Start: start, End: start.Add(3 * time.Hour)},
		{AccountID: 2, Start: start.Add(time.Hour), End: start.Add(90 * time.Minute)},
	}
	mock.ExpectQuery(regexp.QuoteMeta(accountStandardCostInRangesQuery)).
		WithArgs(
			pq.Array([]int64{1, 2}),
			pq.Array([]string{"2026-12-01T10:00:00Z", "2026-12-01T11:00:00Z"}),
			pq.Array([]string{"2026-12-01T13:00:00Z", "2026-12-01T11:30:00Z"}),
		).
		WillReturnRows(sqlmock.NewRows([]string{"account_id", "standard_cost"}).AddRow(int64(1), 42.5))

	costs, err := repo.SumAccountStandardCostInRanges(context.Background(), ranges)
	require.NoError(t, err)
	require.Equal(t, map[int64]float64{1: 42.5, 2: 0}, costs)
	require.NoError(t, mock.ExpectationsWereMet())

	// Each account is bounded by its own range and summed at list price.
	require.Contains(t, accountStandardCostInRangesQuery, "SUM(u.total_cost)")
	require.Contains(t, accountStandardCostInRangesQuery, "u.created_at >= r.start_at AND u.created_at <= r.end_at")

	empty, err := repo.SumAccountStandardCostInRanges(context.Background(), nil)
	require.NoError(t, err)
	require.Empty(t, empty)
}

func TestClaudePlanEstimateExtraUpdateIsSchedulerNeutral(t *testing.T) {
	require.False(t, shouldEnqueueSchedulerOutboxForExtraUpdates(map[string]any{
		service.ClaudePlanEstimateExtraKey: map[string]any{"plan": service.ClaudePlanMax5x},
	}))
	require.False(t, shouldEnqueueSchedulerOutboxForExtraUpdates(map[string]any{
		"session_window_utilization":            0.4,
		service.PassiveUsage5hSampledAtExtraKey: "2026-12-01T13:00:00Z",
		"passive_usage_sampled_at":              "2026-12-01T13:00:00Z",
	}))
	require.Nil(t, filterSchedulerExtra(map[string]any{
		service.ClaudePlanEstimateExtraKey: map[string]any{"plan": service.ClaudePlanMax5x},
	}), "the scheduler snapshot never carries the estimate")
}
