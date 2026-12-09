//go:build unit

package service

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

const bare429StreakModel = "gemini-4-argon-high"

type fakeBare429Clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeBare429Clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeBare429Clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func newBare429StreaksWithClock() (*antigravityBare429Streaks, *fakeBare429Clock) {
	clock := &fakeBare429Clock{t: time.Date(2026, 12, 6, 21, 0, 0, 0, time.UTC)}
	streaks := newAntigravityBare429Streaks()
	streaks.now = clock.now
	return streaks, clock
}

// The service as production builds it: a one-minute fallback cooldown (the
// config default) and a streak tracker, here on a fake clock.
func newBare429StreakService(t *testing.T) (*AntigravityGatewayService, *stubAntigravityAccountRepo, *fakeBare429Clock) {
	t.Helper()
	t.Setenv(antigravityFallbackSecondsEnv, "")
	streaks, clock := newBare429StreaksWithClock()
	repo := &stubAntigravityAccountRepo{}
	cfg := &config.Config{Gateway: config.GatewayConfig{AntigravityFallbackCooldownMinutes: 1}}
	svc := &AntigravityGatewayService{accountRepo: repo, settingService: &SettingService{cfg: cfg}, bare429Streaks: streaks}
	return svc, repo, clock
}

// cooldownSince returns the cooldown the latest calls after `before` set on the
// account's model key, measured from start.
func cooldownSince(t *testing.T, repo *stubAntigravityAccountRepo, before int, account *Account, start time.Time) time.Duration {
	t.Helper()
	modelKey := antigravity429ModelKey(context.Background(), account, bare429StreakModel)
	require.NotEmpty(t, modelKey)
	var got time.Duration
	found := false
	for _, call := range repo.modelRateLimitCalls[before:] {
		if call.accountID == account.ID && call.modelKey == modelKey {
			got = call.resetAt.Sub(start)
			found = true
		}
	}
	require.True(t, found, "account %d model %s was not cooled", account.ID, modelKey)
	return got
}

// applyUpstream429 runs one 429 through the cooldown path and returns the
// cooldown it set on the model.
func applyUpstream429(t *testing.T, svc *AntigravityGatewayService, repo *stubAntigravityAccountRepo, account *Account, headers http.Header, body string) time.Duration {
	t.Helper()
	before := len(repo.modelRateLimitCalls)
	start := time.Now()
	svc.handleUpstreamError(context.Background(), "[test]", account, http.StatusTooManyRequests, headers, []byte(body), bare429StreakModel, 0, "", false)
	return cooldownSince(t, repo, before, account, start)
}

func applyBare429(t *testing.T, svc *AntigravityGatewayService, repo *stubAntigravityAccountRepo, account *Account) time.Duration {
	t.Helper()
	return applyUpstream429(t, svc, repo, account, http.Header{}, bareAntigravity429Body)
}

func requireCooldown(t *testing.T, want, got time.Duration, msgAndArgs ...any) {
	t.Helper()
	require.InDelta(t, want.Seconds(), got.Seconds(), 2, msgAndArgs...)
}

func bare429StreakCount(svc *AntigravityGatewayService, account *Account) int {
	modelKey := antigravity429ModelKey(context.Background(), account, bare429StreakModel)
	t := svc.bare429Streaks
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.byAccount[account.ID][modelKey].count
}

func TestBare429Streak_OneOffKeepsTodaysCooldown(t *testing.T) {
	svc, repo, clock := newBare429StreakService(t)
	account := bare429Account(41)

	requireCooldown(t, time.Minute, applyBare429(t, svc, repo, account), "first bare 429")
	require.Equal(t, 1, bare429StreakCount(svc, account))

	// A bare 429 long after the last one is a new one-off.
	clock.advance(11 * time.Minute)
	requireCooldown(t, time.Minute, applyBare429(t, svc, repo, account), "bare 429 after a quiet window")
	require.Equal(t, 1, bare429StreakCount(svc, account))

	// Without a tracker (and for upstream relay accounts) nothing escalates.
	plain := &AntigravityGatewayService{accountRepo: repo, settingService: svc.settingService}
	relay := bare429Account(42)
	relay.Type = AccountTypeUpstream
	for i := 0; i < 3; i++ {
		requireCooldown(t, time.Minute, applyBare429(t, plain, repo, bare429Account(43)), "no tracker, repeat %d", i)
		requireCooldown(t, time.Minute, applyBare429(t, svc, repo, relay), "relay account, repeat %d", i)
		clock.advance(61 * time.Second)
	}
}

// 2026-12-06: bare 429s on one account and model every 66–127 s for 34 minutes.
func TestBare429Streak_RepeatsClimbTheLadderAndCap(t *testing.T) {
	svc, repo, clock := newBare429StreakService(t)
	account := bare429Account(41)

	ladder := []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute, 30 * time.Minute, 30 * time.Minute}
	for i, want := range ladder {
		requireCooldown(t, want, applyBare429(t, svc, repo, account), "bare 429 #%d", i+1)
		require.Equal(t, i+1, bare429StreakCount(svc, account))
		clock.advance(want + 7*time.Second) // the next one right after this cooldown ends
	}
}

// A bare 429 while the streak's own cooldown still runs (a request already in
// flight, or the retry loop and its caller applying one response twice) keeps
// the rung instead of climbing.
func TestBare429Streak_HitDuringCooldownKeepsRung(t *testing.T) {
	svc, repo, clock := newBare429StreakService(t)
	account := bare429Account(41)

	requireCooldown(t, time.Minute, applyBare429(t, svc, repo, account))
	clock.advance(61 * time.Second)
	requireCooldown(t, 2*time.Minute, applyBare429(t, svc, repo, account))
	requireCooldown(t, 2*time.Minute, applyBare429(t, svc, repo, account), "same instant, second application")
	clock.advance(30 * time.Second)
	requireCooldown(t, 2*time.Minute, applyBare429(t, svc, repo, account), "inside the cooldown")
	require.Equal(t, 2, bare429StreakCount(svc, account))

	clock.advance(2*time.Minute + time.Second)
	requireCooldown(t, 5*time.Minute, applyBare429(t, svc, repo, account), "after the cooldown")
}

func TestBare429Streak_EndsAfterQuietWindow(t *testing.T) {
	svc, repo, clock := newBare429StreakService(t)
	account := bare429Account(41)

	for _, d := range []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 15 * time.Minute} {
		requireCooldown(t, d, applyBare429(t, svc, repo, account))
		clock.advance(d + time.Second)
	}
	// The window after a 15-minute cooldown is 30 minutes from that bare 429;
	// this one comes 28 minutes after it.
	clock.advance(13*time.Minute - time.Second)
	requireCooldown(t, 30*time.Minute, applyBare429(t, svc, repo, account), "still inside the window")

	// The window after a 30-minute cooldown is 60 minutes.
	clock.advance(60*time.Minute + time.Second)
	requireCooldown(t, time.Minute, applyBare429(t, svc, repo, account), "after the window the streak starts over")
	require.Equal(t, 1, bare429StreakCount(svc, account))
}

// A 429 that says when the account resets keeps Google's time and neither
// advances nor ends the bare-429 streak.
func TestBare429Streak_ExplicitResetIsUnaffected(t *testing.T) {
	svc, repo, clock := newBare429StreakService(t)
	account := bare429Account(41)

	requireCooldown(t, time.Minute, applyBare429(t, svc, repo, account))
	clock.advance(61 * time.Second)

	retryAfter := http.Header{}
	retryAfter.Set("Retry-After", "2460")
	requireCooldown(t, 41*time.Minute, applyUpstream429(t, svc, repo, account, retryAfter, bareAntigravity429Body), "Retry-After wins")

	quotaBody := `{"error":{"code":429,"message":"Individual quota reached.","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"QUOTA_EXHAUSTED","metadata":{"quotaResetDelay":"41m15s"}}]}}`
	requireCooldown(t, 41*time.Minute+15*time.Second, applyUpstream429(t, svc, repo, account, http.Header{}, quotaBody), "reset in the body wins")

	reasonOnly := `{"error":{"code":429,"message":"Resource has been exhausted (e.g. check quota).","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"SOME_REASON"}]}}`
	requireCooldown(t, time.Minute, applyUpstream429(t, svc, repo, account, http.Header{}, reasonOnly), "a named reason without a time is not bare")
	require.Equal(t, 1, bare429StreakCount(svc, account), "none of them touched the streak")

	requireCooldown(t, 2*time.Minute, applyBare429(t, svc, repo, account), "the next bare 429 continues from the last bare one")
}

func TestBare429Streak_SuccessResets(t *testing.T) {
	setupBare429Test(t)
	svc, repo, clock := newBare429StreakService(t)
	account := bare429Account(41)

	for _, d := range []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute} {
		requireCooldown(t, d, applyBare429(t, svc, repo, account))
		clock.advance(d + time.Second)
	}

	runOK := func(acc *Account, model string) {
		t.Helper()
		result, err := svc.antigravityRetryLoop(antigravityRetryLoopParams{
			prefix:         "[test]",
			ctx:            context.Background(),
			account:        acc,
			accessToken:    "token",
			action:         "streamGenerateContent",
			body:           []byte(`{"input":"test"}`),
			httpUpstream:   &recordingOKUpstream{},
			requestedModel: model,
			handleError:    svc.handleUpstreamError,
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, result.resp.StatusCode)
		_ = result.resp.Body.Close()
	}

	runOK(account, "claude-sonnet-4-5")
	require.Equal(t, 3, bare429StreakCount(svc, account), "a success on another model leaves this streak")

	runOK(account, bare429StreakModel)
	require.False(t, svc.bare429Streaks.hasAccount(account.ID), "a success on the model ends its streak")
	requireCooldown(t, time.Minute, applyBare429(t, svc, repo, account), "the next bare 429 is a one-off again")
}

// A success paid with AI credits says nothing about the free quota, so it does
// not end the streak.
func TestBare429Streak_CreditsSuccessDoesNotReset(t *testing.T) {
	setupBare429Test(t)
	svc, repo, _ := newBare429StreakService(t)
	account := bare429Account(41)
	requireCooldown(t, time.Minute, applyBare429(t, svc, repo, account))

	modelKey := antigravity429ModelKey(context.Background(), account, bare429StreakModel)
	account.Extra = map[string]any{
		"allow_overages": true,
		modelRateLimitsKey: map[string]any{
			modelKey: map[string]any{"rate_limit_reset_at": time.Now().Add(time.Minute).UTC().Format(time.RFC3339)},
		},
	}
	upstream := &recordingOKUpstream{}
	result, err := svc.antigravityRetryLoop(antigravityRetryLoopParams{
		prefix:         "[test]",
		ctx:            context.Background(),
		account:        account,
		accessToken:    "token",
		action:         "streamGenerateContent",
		body:           []byte(`{"input":"test"}`),
		httpUpstream:   upstream,
		requestedModel: bare429StreakModel,
		handleError:    svc.handleUpstreamError,
	})
	require.NoError(t, err)
	_ = result.resp.Body.Close()
	require.Equal(t, 1, upstream.calls)
	require.Equal(t, 1, bare429StreakCount(svc, account))
}

// The rule from 2026-11-16 still holds with the ladder: one request cools at
// most one account for a bare 429, and only that cooling advances a streak.
func TestBare429Streak_RequestCoolsAtMostOneAccount(t *testing.T) {
	setupBare429Test(t)
	svc, repo, clock := newBare429StreakService(t)
	first, second := bare429Account(13), bare429Account(6)

	request := newBare429TestContext()
	loop := func(account *Account) {
		t.Helper()
		result, err := svc.antigravityRetryLoop(antigravityRetryLoopParams{
			prefix:         "[test]",
			ctx:            context.Background(),
			account:        account,
			accessToken:    "token",
			action:         "streamGenerateContent",
			body:           []byte(`{"input":"test"}`),
			c:              request,
			httpUpstream:   &fixed429Upstream{body: bareAntigravity429Body},
			requestedModel: bare429StreakModel,
			handleError:    svc.handleUpstreamError,
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusTooManyRequests, result.resp.StatusCode)
		_ = result.resp.Body.Close()
		// The caller applies the 429 it got back once more, as compat/Gemini/Claude do.
		svc.handleUpstreamErrorAfterRetryLoop(context.Background(), request, "[test]", account, http.StatusTooManyRequests, http.Header{}, []byte(bareAntigravity429Body), bare429StreakModel, 0, "", false)
	}

	loop(first)
	loop(second)
	require.Equal(t, map[int64]bool{13: true}, cooledAccounts(repo), "only the first account is cooled")
	require.Equal(t, 1, bare429StreakCount(svc, first), "the loop and its caller count as one bare 429")
	require.False(t, svc.bare429Streaks.hasAccount(second.ID), "the skipped account has no streak")

	// The next request reaches account 13 again after its cooldown, then 6.
	clock.advance(61 * time.Second)
	request = newBare429TestContext()
	before := len(repo.modelRateLimitCalls)
	loop(first)
	// The latest cooldown is the caller's, applied just before loop returned.
	requireCooldown(t, 2*time.Minute, cooldownSince(t, repo, before, first, time.Now()))
	loop(second)
	require.Equal(t, 2, bare429StreakCount(svc, first))
	require.False(t, svc.bare429Streaks.hasAccount(second.ID))
}

// lockedModelRateLimitRepo records model cooldowns from many goroutines.
type lockedModelRateLimitRepo struct {
	AccountRepository
	mu      sync.Mutex
	resetAt []time.Time
}

func (r *lockedModelRateLimitRepo) SetModelRateLimit(_ context.Context, _ int64, _ string, resetAt time.Time, _ ...string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.resetAt = append(r.resetAt, resetAt)
	return nil
}

// Many requests in flight get the same bare 429 at once after the previous
// cooldown ended: the streak climbs one rung, not one per request.
func TestBare429Streak_ConcurrentBare429sClimbOneRung(t *testing.T) {
	svc, repo, clock := newBare429StreakService(t)
	account := bare429Account(41)
	requireCooldown(t, time.Minute, applyBare429(t, svc, repo, account))
	clock.advance(61 * time.Second)

	locked := &lockedModelRateLimitRepo{}
	svc.accountRepo = locked
	const workers = 32
	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc.handleUpstreamError(context.Background(), "[test]", bare429Account(41), http.StatusTooManyRequests, http.Header{}, []byte(bareAntigravity429Body), bare429StreakModel, 0, "", false)
		}()
	}
	wg.Wait()

	require.Equal(t, 2, bare429StreakCount(svc, account))
	require.NotEmpty(t, locked.resetAt)
	for _, resetAt := range locked.resetAt {
		requireCooldown(t, 2*time.Minute, resetAt.Sub(start))
	}
}

// Run with -race: records, resets, lookups and sweeps from many goroutines.
func TestBare429Streaks_ConcurrentUse(t *testing.T) {
	streaks, clock := newBare429StreaksWithClock()
	var escalations sync.Map
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				accountID := int64(i % 8)
				model := []string{"gemini-a", "gemini-b", "claude-c"}[(g+i)%3]
				_, count, escalated := streaks.record(accountID, model, time.Minute)
				if escalated {
					escalations.Store(count, true)
				}
				if i%17 == 0 {
					streaks.reset(accountID, model)
				}
				_ = streaks.hasAccount(accountID)
				if g == 0 && i%10 == 0 {
					clock.advance(61 * time.Second)
				}
			}
		}(g)
	}
	wg.Wait()

	streaks.mu.Lock()
	defer streaks.mu.Unlock()
	total := 0
	for _, models := range streaks.byAccount {
		require.NotEmpty(t, models)
		total += len(models)
	}
	require.Equal(t, total, streaks.size, "size matches the entries")
}

func TestBare429Streaks_BoundedAndSwept(t *testing.T) {
	streaks, clock := newBare429StreaksWithClock()
	for i := 0; i < antigravityBare429StreakMaxEntries+100; i++ {
		cooldown, count, _ := streaks.record(int64(i), "gemini-a", time.Minute)
		require.Equal(t, time.Minute, cooldown)
		require.Equal(t, 1, count)
	}
	require.Equal(t, antigravityBare429StreakMaxEntries, streaks.size, "the tracker stops growing at its cap")
	require.False(t, streaks.hasAccount(int64(antigravityBare429StreakMaxEntries+1)), "past the cap a streak is not tracked")

	// Once the streaks have ended, the next record sweeps them away.
	clock.advance(antigravityBare429StreakMinWindow + time.Second)
	streaks.record(1, "gemini-a", time.Minute)
	require.Equal(t, 1, streaks.size)
	require.Len(t, streaks.byAccount, 1)
}

func TestBare429Rung_NeverBelowConfiguredFallback(t *testing.T) {
	require.Equal(t, time.Minute, antigravityBare429Rung(1, time.Minute))
	require.Equal(t, 2*time.Minute, antigravityBare429Rung(2, time.Minute))
	require.Equal(t, 30*time.Minute, antigravityBare429Rung(99, time.Minute))
	// A deployment with a 10-minute fallback never gets a shorter cooldown.
	require.Equal(t, 10*time.Minute, antigravityBare429Rung(2, 10*time.Minute))
	require.Equal(t, 10*time.Minute, antigravityBare429Rung(3, 10*time.Minute))
	require.Equal(t, 15*time.Minute, antigravityBare429Rung(4, 10*time.Minute))
}
