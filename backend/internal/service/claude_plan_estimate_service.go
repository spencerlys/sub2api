package service

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// claudePlanEstimateInterval is how often utilisation readings are turned into
// estimates. A reading lives until the next 5h window starts, so ten minutes
// catches each window several times, including close to its end.
const claudePlanEstimateInterval = 10 * time.Minute

// AccountCostRange selects one account's usage_logs rows with Start <= created_at <= End.
type AccountCostRange struct {
	AccountID int64
	Start     time.Time
	End       time.Time
}

// ClaudePlanWindowCostReader sums list-price cost (usage_logs.total_cost) for
// many accounts in one query. Accounts without rows map to 0.
type ClaudePlanWindowCostReader interface {
	SumAccountStandardCostInRanges(ctx context.Context, ranges []AccountCostRange) (map[int64]float64, error)
}

// ClaudePlanEstimateAccountRepository is the part of AccountRepository the estimator uses.
type ClaudePlanEstimateAccountRepository interface {
	ListByPlatform(ctx context.Context, platform string) ([]Account, error)
	UpdateExtra(ctx context.Context, id int64, updates map[string]any) error
}

// ClaudePlanEstimateService periodically estimates the plan of Claude OAuth and
// setup-token accounts and persists the best estimate on Account.Extra.
//
// It runs off the request path on purpose. The gateway hot path only records
// the utilisation reading and its timestamp (one existing Extra write); the
// accounts list reads the stored estimate from Extra with no query of its own.
// Each run costs one account listing, one usage_logs aggregate for all
// accounts with a new reading, and one Extra write per improved estimate.
type ClaudePlanEstimateService struct {
	accounts ClaudePlanEstimateAccountRepository
	costs    ClaudePlanWindowCostReader
	interval time.Duration
	now      func() time.Time

	mu sync.Mutex
	// evaluated remembers the last reading looked at per account, so a reading
	// that did not improve the estimate is not summed again every run.
	evaluated map[int64]time.Time

	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

func NewClaudePlanEstimateService(accounts ClaudePlanEstimateAccountRepository, costs ClaudePlanWindowCostReader, interval time.Duration) *ClaudePlanEstimateService {
	return &ClaudePlanEstimateService{
		accounts:  accounts,
		costs:     costs,
		interval:  interval,
		now:       time.Now,
		evaluated: make(map[int64]time.Time),
		stopCh:    make(chan struct{}),
	}
}

func (s *ClaudePlanEstimateService) Start() {
	if s == nil || s.accounts == nil || s.costs == nil || s.interval <= 0 {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		s.runOnceWithTimeout()
		for {
			select {
			case <-ticker.C:
				s.runOnceWithTimeout()
			case <-s.stopCh:
				return
			}
		}
	}()
}

func (s *ClaudePlanEstimateService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
	s.wg.Wait()
}

func (s *ClaudePlanEstimateService) runOnceWithTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if updated, err := s.RunOnce(ctx); err != nil {
		slog.Warn("claude_plan_estimate_run_failed", "error", err)
	} else if updated > 0 {
		slog.Info("claude_plan_estimate_updated", "accounts", updated)
	}
}

type claudePlanPending struct {
	accountID int64
	reading   ClaudePlanSample
	stored    *ClaudePlanEstimate
}

// RunOnce evaluates every new utilisation reading and returns how many stored
// estimates changed.
func (s *ClaudePlanEstimateService) RunOnce(ctx context.Context) (int, error) {
	if s == nil || s.accounts == nil || s.costs == nil {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	accounts, err := s.accounts.ListByPlatform(ctx, PlatformAnthropic)
	if err != nil {
		return 0, err
	}

	evaluated := make(map[int64]time.Time, len(accounts))
	pending := make([]claudePlanPending, 0)
	ranges := make([]AccountCostRange, 0)
	for i := range accounts {
		account := &accounts[i]
		last, seen := s.evaluated[account.ID]
		if seen {
			evaluated[account.ID] = last
		}
		reading, ok := claudePlanReadingFromAccount(account)
		if !ok || (seen && !reading.MeasuredAt.After(last)) {
			continue
		}
		stored := ClaudePlanEstimateFromExtra(account.Extra)
		if stored != nil && !reading.MeasuredAt.After(stored.MeasuredAt) {
			continue
		}
		pending = append(pending, claudePlanPending{accountID: account.ID, reading: reading, stored: stored})
		// Cost up to the reading, not up to now: later requests are not in it.
		ranges = append(ranges, AccountCostRange{AccountID: account.ID, Start: reading.WindowStart, End: reading.MeasuredAt})
	}
	// Forget accounts that left the listing (deleted, disabled or moved platform).
	s.evaluated = evaluated
	if len(ranges) == 0 {
		return 0, nil
	}

	costs, err := s.costs.SumAccountStandardCostInRanges(ctx, ranges)
	if err != nil {
		return 0, err
	}

	now := s.now()
	updated := 0
	for _, item := range pending {
		s.evaluated[item.accountID] = item.reading.MeasuredAt
		sample := item.reading
		sample.WindowCostUSD = costs[item.accountID]
		candidate, ok := EstimateClaudePlan(sample)
		if !ok || !ShouldReplaceClaudePlanEstimate(item.stored, candidate, now) {
			continue
		}
		if err := s.accounts.UpdateExtra(ctx, item.accountID, map[string]any{ClaudePlanEstimateExtraKey: candidate.ExtraValue()}); err != nil {
			delete(s.evaluated, item.accountID) // retry this reading next run
			slog.Warn("claude_plan_estimate_store_failed", "account_id", item.accountID, "error", err)
			continue
		}
		updated++
	}
	return updated, nil
}
