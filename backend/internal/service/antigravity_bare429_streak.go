package service

import (
	"context"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// A bare 429 that comes back on the same account and model right after its
// cooldown means the quota is still gone. With a flat one-minute cooldown, a
// client that keeps retrying reaches Google about once a minute for as long as
// the quota stays gone (2026-12-06: 22 bare 429s on one account in 34 minutes,
// 66–127 s apart). Repeated bare 429s therefore climb this ladder; a one-off
// bare 429 keeps the configured fallback cooldown (the first rung) as before.
//
// A rung below the configured fallback cooldown is raised to it, so a deployment
// with a long fallback never gets a shorter cooldown from the ladder.
var antigravityBare429Ladder = []time.Duration{
	0, // first rung: getDefaultRateLimitDuration(), today's cooldown
	2 * time.Minute,
	5 * time.Minute,
	15 * time.Minute,
	30 * time.Minute,
}

const (
	// antigravityBare429StreakMinWindow is the least time after the previous bare
	// 429 within which another one continues the streak. The window is
	// max(this, 2x the previous cooldown); a streak with no bare 429 in it ends.
	antigravityBare429StreakMinWindow = 10 * time.Minute
	// antigravityBare429StreakMaxEntries bounds the tracker. Live streaks are at
	// most accounts x models; past this, new streaks are not tracked and get the
	// first rung, exactly as before the ladder existed.
	antigravityBare429StreakMaxEntries = 4096
	// antigravityBare429StreakSweepEvery is how often ended streaks are dropped.
	antigravityBare429StreakSweepEvery = 5 * time.Minute
)

// antigravityBare429Streak is one account+model's run of consecutive bare-429
// cooldowns.
type antigravityBare429Streak struct {
	count    int           // consecutive bare-429 cooldowns, 1 for the first
	lastAt   time.Time     // the latest bare 429 that set a cooldown
	until    time.Time     // when that cooldown ends
	cooldown time.Duration // the cooldown it set
}

func (e antigravityBare429Streak) ended(now time.Time) bool {
	window := 2 * e.cooldown
	if window < antigravityBare429StreakMinWindow {
		window = antigravityBare429StreakMinWindow
	}
	return now.Sub(e.lastAt) > window
}

// antigravityBare429Streaks keeps the streaks in process memory. They are
// advisory: losing them on a restart only starts every ladder over at today's
// cooldown, and production runs one instance. The model rate-limit record in
// account extra holds only a reset time, and carrying a counter there would mean
// changing the repository write path and the scheduler snapshot for it.
type antigravityBare429Streaks struct {
	mu        sync.Mutex
	now       func() time.Time
	byAccount map[int64]map[string]antigravityBare429Streak
	size      int
	lastSweep time.Time
}

func newAntigravityBare429Streaks() *antigravityBare429Streaks {
	return &antigravityBare429Streaks{
		now:       time.Now,
		byAccount: make(map[int64]map[string]antigravityBare429Streak),
	}
}

func antigravityBare429Rung(count int, base time.Duration) time.Duration {
	if count <= 1 {
		return base
	}
	// No builtin min/max: a test file in this package declares its own max(int, int).
	idx := len(antigravityBare429Ladder) - 1
	if count-1 < idx {
		idx = count - 1
	}
	if rung := antigravityBare429Ladder[idx]; rung > base {
		return rung
	}
	return base
}

// record registers a bare 429 that is cooling accountID/model and returns the
// cooldown to apply, the streak count, and whether this 429 is a new step past
// the first rung (worth one log line).
//
// A bare 429 that arrives while the cooldown this streak set is still running
// keeps the current rung: it is the same exhaustion seen again, by a request
// that was already in flight, or by the retry loop and its caller applying one
// response twice. Only a bare 429 after that cooldown ended, within the window,
// climbs the ladder.
func (t *antigravityBare429Streaks) record(accountID int64, model string, base time.Duration) (cooldown time.Duration, count int, escalated bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now()
	if now.Sub(t.lastSweep) >= antigravityBare429StreakSweepEvery || t.size >= antigravityBare429StreakMaxEntries {
		t.sweepLocked(now)
	}

	prev, ok := t.byAccount[accountID][model]
	switch {
	case !ok || prev.ended(now):
		count = 1
	case now.Before(prev.until):
		count = prev.count
	default:
		count = prev.count + 1
		escalated = true
	}
	cooldown = antigravityBare429Rung(count, base)

	models := t.byAccount[accountID]
	if models == nil {
		if t.size >= antigravityBare429StreakMaxEntries {
			return cooldown, count, escalated
		}
		models = make(map[string]antigravityBare429Streak)
		t.byAccount[accountID] = models
	}
	if _, exists := models[model]; !exists {
		if t.size >= antigravityBare429StreakMaxEntries {
			return cooldown, count, escalated
		}
		t.size++
	}
	models[model] = antigravityBare429Streak{count: count, lastAt: now, until: now.Add(cooldown), cooldown: cooldown}
	return cooldown, count, escalated
}

// hasAccount reports whether any streak is live for accountID, so a success can
// skip resolving its model key when there is nothing to reset.
func (t *antigravityBare429Streaks) hasAccount(accountID int64) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.byAccount[accountID]) > 0
}

// reset ends the streak for accountID/model.
func (t *antigravityBare429Streaks) reset(accountID int64, model string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	models := t.byAccount[accountID]
	if _, ok := models[model]; !ok {
		return
	}
	delete(models, model)
	t.size--
	if len(models) == 0 {
		delete(t.byAccount, accountID)
	}
}

func (t *antigravityBare429Streaks) sweepLocked(now time.Time) {
	t.lastSweep = now
	for accountID, models := range t.byAccount {
		for model, e := range models {
			if e.ended(now) {
				delete(models, model)
				t.size--
			}
		}
		if len(models) == 0 {
			delete(t.byAccount, accountID)
		}
	}
}

// bare429Cooldown returns the cooldown for a bare 429 that is cooling
// account/modelKey now: base for a one-off, a rung of the ladder for a repeat.
// Only call it where the cooldown is applied, so a bare 429 that does not cool
// the account (the request already cooled another) never advances the streak.
func (s *AntigravityGatewayService) bare429Cooldown(account *Account, modelKey string, base time.Duration) time.Duration {
	if s == nil || s.bare429Streaks == nil || account == nil || modelKey == "" {
		return base
	}
	cooldown, count, escalated := s.bare429Streaks.record(account.ID, modelKey, base)
	if escalated {
		logger.LegacyPrintf("service.antigravity_gateway", "[antigravity] bare_429_cooldown_escalated account=%d model=%s streak=%d cooldown=%v",
			account.ID, modelKey, count, cooldown)
	}
	return cooldown
}

// resetBare429Streak ends the account/model streak after a successful response.
func (s *AntigravityGatewayService) resetBare429Streak(ctx context.Context, account *Account, requestedModel string) {
	if s == nil || s.bare429Streaks == nil || account == nil || !s.bare429Streaks.hasAccount(account.ID) {
		return
	}
	if modelKey := antigravity429ModelKey(ctx, account, requestedModel); modelKey != "" {
		s.bare429Streaks.reset(account.ID, modelKey)
	}
}
