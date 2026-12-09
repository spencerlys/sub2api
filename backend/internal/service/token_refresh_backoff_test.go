//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func proxyConnectRefusedError() error {
	return fmt.Errorf("request failed: %w", &url.Error{
		Op:  "Post",
		URL: "https://auth.example.com/v1/oauth/token",
		Err: &net.OpError{Op: "proxyconnect", Net: "tcp", Err: errors.New("dial tcp proxy.example.com:3128: connect: connection refused")},
	})
}

func tokenEndpoint500Error() error {
	return errors.New("token refresh failed: status 500, body: internal server error")
}

// sequenceRefreshExecutor keeps ClaudeTokenRefresher eligibility and returns
// the queued errors in order, then errDefault (nil = success).
type sequenceRefreshExecutor struct {
	*ClaudeTokenRefresher
	mu         sync.Mutex
	errs       []error
	errDefault error
	calls      int
}

func (e *sequenceRefreshExecutor) Refresh(_ context.Context, account *Account) (map[string]any, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls++
	err := e.errDefault
	if len(e.errs) > 0 {
		err, e.errs = e.errs[0], e.errs[1:]
	}
	if err != nil {
		return nil, err
	}
	creds := shallowCopyMap(account.Credentials)
	creds["access_token"] = fmt.Sprintf("access-token-%d", e.calls)
	creds["expires_at"] = time.Now().Add(8 * time.Hour).Format(time.RFC3339)
	return creds, nil
}

func (e *sequenceRefreshExecutor) callCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.calls
}

func (e *sequenceRefreshExecutor) set(errDefault error, queued ...error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.errDefault = errDefault
	e.errs = queued
}

func newBackoffTestAccount(id int64) *Account {
	proxyID := int64(31)
	return &Account{
		ID:          id,
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 1,
		ProxyID:     &proxyID,
		Proxy:       &Proxy{ID: proxyID, Protocol: "http", Host: "proxy.example.com", Port: 3128},
		Credentials: map[string]any{
			"access_token":  "access-token-0",
			"refresh_token": "refresh-token-0",
			"expires_at":    time.Now().Add(10 * time.Minute).Format(time.RFC3339),
		},
	}
}

type backoffHarness struct {
	t    *testing.T
	repo *claudeRevokedRepo
	svc  *TokenRefreshService
	exec *sequenceRefreshExecutor
}

func newBackoffHarness(t *testing.T, account *Account) *backoffHarness {
	repo := newClaudeRevokedRepo(account)
	return &backoffHarness{
		t:    t,
		repo: repo,
		svc:  newClaudeForcedRefreshService(repo),
		exec: &sequenceRefreshExecutor{ClaudeTokenRefresher: NewClaudeTokenRefresher(nil), errDefault: proxyConnectRefusedError()},
	}
}

func (h *backoffHarness) cycle() tokenRefreshPageStats {
	h.t.Helper()
	state := &tokenRefreshProviderState{
		service:      h.svc,
		registration: tokenRefreshRegistration{platform: PlatformAnthropic, refresher: h.exec, executor: h.exec},
		poolGate:     newTokenRefreshConcurrencyGate(1),
	}
	h.repo.mu.Lock()
	candidate := *h.repo.snapshot()
	if h.repo.stored.Proxy != nil {
		proxy := *h.repo.stored.Proxy
		candidate.Proxy = &proxy
	}
	h.repo.mu.Unlock()
	return h.svc.processCandidatePage(context.Background(), []Account{candidate},
		map[string]*tokenRefreshProviderState{PlatformAnthropic: state}, 30*time.Minute)
}

// elapse makes the current backoff entry due without waiting.
func (h *backoffHarness) elapse() {
	h.svc.refreshBackoff.mu.Lock()
	defer h.svc.refreshBackoff.mu.Unlock()
	entry := h.svc.refreshBackoff.entries[h.repo.stored.ID]
	require.NotNil(h.t, entry)
	entry.next = time.Now().Add(-time.Second)
}

func (h *backoffHarness) entry() *tokenRefreshBackoffEntry {
	h.svc.refreshBackoff.mu.Lock()
	defer h.svc.refreshBackoff.mu.Unlock()
	entry := h.svc.refreshBackoff.entries[h.repo.stored.ID]
	if entry == nil {
		return nil
	}
	copied := *entry
	return &copied
}

func (h *backoffHarness) holdUntil() time.Time {
	h.repo.mu.Lock()
	defer h.repo.mu.Unlock()
	if h.repo.stored.TempUnschedulableUntil == nil {
		return time.Time{}
	}
	return *h.repo.stored.TempUnschedulableUntil
}

func TestIsTokenRefreshNetworkError(t *testing.T) {
	dialTimeout := &net.OpError{Op: "proxyconnect", Net: "tcp", Err: context.DeadlineExceeded}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"proxy_connect_refused", proxyConnectRefusedError(), true},
		{"socks_connect", &net.OpError{Op: "socks connect", Net: "tcp", Err: errors.New("connection refused")}, true},
		{"direct_dial_refused", fmt.Errorf("request failed: %w", &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}), true},
		{"dns", fmt.Errorf("request failed: %w", &net.DNSError{Err: "no such host", Name: "auth.example.com", IsNotFound: true}), true},
		{"proxy_dial_attempt_timeout", &refreshAttemptTimeoutError{err: fmt.Errorf("request failed: %w", dialTimeout)}, true},
		{"http_500", tokenEndpoint500Error(), false},
		{"invalid_grant", errors.New(`token refresh failed: status 400, body: {"error":"invalid_grant"}`), false},
		{"attempt_timeout", &refreshAttemptTimeoutError{err: context.DeadlineExceeded}, false},
		{"url_error_deadline", fmt.Errorf("request failed: %w", &url.Error{Op: "Post", URL: "https://auth.example.com", Err: context.DeadlineExceeded}), false},
		{"canceled", context.Canceled, false},
		{"text_only_is_not_trusted", errors.New("proxyconnect tcp: connection refused"), false},
		{"nil", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, isTokenRefreshNetworkError(tc.err))
		})
	}
}

func TestTokenRefreshNetworkBackoffDelay(t *testing.T) {
	want := []time.Duration{
		15 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour,
		4 * time.Hour, 6 * time.Hour, 6 * time.Hour, 6 * time.Hour,
	}
	for i, d := range want {
		require.Equal(t, d, tokenRefreshNetworkBackoffDelay(i+1), "failure %d", i+1)
	}
	require.Equal(t, 6*time.Hour, tokenRefreshNetworkBackoffDelay(1000))
}

func TestTokenRefreshService_NetworkFailureBackoffLadder(t *testing.T) {
	h := newBackoffHarness(t, newBackoffTestAccount(9201))

	// First failure: today's inner retries, then a 15m hold with the reason.
	before := time.Now()
	stats := h.cycle()
	require.Equal(t, 1, stats.failed)
	require.Equal(t, 3, h.exec.callCount(), "the first failed run keeps the inner retries")
	require.WithinDuration(t, before.Add(15*time.Minute), h.holdUntil(), 5*time.Second)
	reason := h.repo.stored.TempUnschedulableReason
	require.True(t, strings.HasPrefix(reason, "token refresh network error (1 in a row), next attempt after "), reason)
	require.Contains(t, reason, "proxyconnect")
	require.False(t, h.repo.snapshot().IsSchedulable())

	// Cycles inside the backoff make no attempt at all.
	for i := 0; i < 3; i++ {
		stats = h.cycle()
		require.Equal(t, 1, stats.skipped)
		require.Equal(t, 0, stats.needsRefresh)
	}
	require.Equal(t, 3, h.exec.callCount())

	// Each due attempt is a single try and doubles the wait, capped at 6h.
	for i, wait := range []time.Duration{30 * time.Minute, time.Hour, 2 * time.Hour, 4 * time.Hour, 6 * time.Hour, 6 * time.Hour} {
		h.elapse()
		calls := h.exec.callCount()
		before = time.Now()
		stats = h.cycle()
		require.Equal(t, 1, stats.failed)
		require.Equal(t, calls+1, h.exec.callCount(), "no inner retries while backing off")
		require.WithinDuration(t, before.Add(wait), h.entry().next, 5*time.Second)
		require.WithinDuration(t, before.Add(wait), h.holdUntil(), 5*time.Second)
		require.Contains(t, h.repo.stored.TempUnschedulableReason, fmt.Sprintf("(%d in a row)", i+2))
		require.Equal(t, 1, h.cycle().skipped)
	}

	require.Equal(t, 0, h.repo.setErrorCalls, "a dead proxy must not mark the account error")
	require.Equal(t, StatusActive, h.repo.stored.Status)

	// Success resets the backoff and lifts the hold.
	h.exec.set(nil)
	h.elapse()
	stats = h.cycle()
	require.Equal(t, 1, stats.refreshed)
	require.Nil(t, h.entry())
	require.True(t, h.repo.snapshot().IsSchedulable())

	// The next network failure starts again at 15m.
	h.repo.mu.Lock()
	h.repo.stored.Credentials["expires_at"] = time.Now().Add(10 * time.Minute).Format(time.RFC3339)
	h.repo.mu.Unlock()
	h.exec.set(proxyConnectRefusedError())
	calls := h.exec.callCount()
	before = time.Now()
	h.cycle()
	require.Equal(t, calls+3, h.exec.callCount())
	require.WithinDuration(t, before.Add(15*time.Minute), h.entry().next, 5*time.Second)
}

func TestTokenRefreshService_HTTPRefreshFailureKeepsRetryCooldown(t *testing.T) {
	h := newBackoffHarness(t, newBackoffTestAccount(9202))
	h.exec.set(tokenEndpoint500Error())

	before := time.Now()
	stats := h.cycle()

	require.Equal(t, 1, stats.failed)
	require.Equal(t, 3, h.exec.callCount(), "HTTP-level failures keep the inner retries")
	require.WithinDuration(t, before.Add(tokenRefreshTempUnschedDuration), h.holdUntil(), 5*time.Second)
	require.True(t, strings.HasPrefix(h.repo.stored.TempUnschedulableReason, "token refresh retry exhausted: token refresh failed: status 500"))
	require.Equal(t, 0, h.entry().networkFailures)

	// The cooldown expires on its own schedule and the next run retries fully.
	h.elapse()
	h.repo.mu.Lock()
	h.repo.stored.TempUnschedulableUntil = nil
	h.repo.mu.Unlock()
	h.cycle()
	require.Equal(t, 6, h.exec.callCount())
}

func TestTokenRefreshService_HTTPResponseRestartsNetworkLadder(t *testing.T) {
	h := newBackoffHarness(t, newBackoffTestAccount(9203))
	h.cycle()
	h.elapse()
	h.cycle()
	require.Equal(t, 2, h.entry().networkFailures)

	// A run in which any attempt got an HTTP response is not a network failure.
	h.elapse()
	h.exec.set(proxyConnectRefusedError(), tokenEndpoint500Error())
	h.cycle()
	require.Equal(t, 0, h.entry().networkFailures)
	require.True(t, strings.HasPrefix(h.repo.lastTempReason, "token refresh retry exhausted:"))

	h.elapse()
	h.repo.mu.Lock()
	h.repo.stored.TempUnschedulableUntil = nil
	h.repo.mu.Unlock()
	before := time.Now()
	h.cycle()
	require.Equal(t, 1, h.entry().networkFailures)
	require.WithinDuration(t, before.Add(15*time.Minute), h.entry().next, 5*time.Second)
}

func TestTokenRefreshService_NetworkBackoffResetsOnProxyOrCredentialChange(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Account)
	}{
		{"proxy_assignment", func(a *Account) {
			proxyID := int64(32)
			a.ProxyID = &proxyID
			a.Proxy = &Proxy{ID: proxyID, Protocol: "http", Host: "proxy2.example.com", Port: 3128}
		}},
		{"proxy_endpoint", func(a *Account) { a.Proxy.Port = 3129 }},
		{"refresh_token", func(a *Account) { a.Credentials["refresh_token"] = "refresh-token-reauthorized" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newBackoffHarness(t, newBackoffTestAccount(9204))
			h.cycle()
			h.elapse()
			h.cycle()
			require.Equal(t, 2, h.entry().networkFailures)
			require.Equal(t, 1, h.cycle().skipped)
			calls := h.exec.callCount()

			h.repo.mu.Lock()
			tc.change(h.repo.stored)
			h.repo.mu.Unlock()
			h.exec.set(nil)
			stats := h.cycle()

			require.Equal(t, 0, stats.skipped, "a change is noticed before the hold ends")
			require.Equal(t, 1, stats.refreshed)
			require.Equal(t, calls+1, h.exec.callCount())
			require.Nil(t, h.entry())
			require.GreaterOrEqual(t, h.repo.clearTempCalls, 1)
			require.True(t, h.repo.snapshot().IsSchedulable())
		})
	}
}

func TestTokenRefreshService_NetworkBackoffChangeLiftsHoldWithoutRefresh(t *testing.T) {
	h := newBackoffHarness(t, newBackoffTestAccount(9205))
	h.cycle()
	require.False(t, h.repo.snapshot().IsSchedulable())

	// Re-authorized: new refresh token and a fresh access token, so no refresh is due.
	h.repo.mu.Lock()
	h.repo.stored.Credentials["refresh_token"] = "refresh-token-reauthorized"
	h.repo.stored.Credentials["expires_at"] = time.Now().Add(8 * time.Hour).Format(time.RFC3339)
	h.repo.mu.Unlock()
	calls := h.exec.callCount()
	stats := h.cycle()

	require.Equal(t, 0, stats.needsRefresh)
	require.Equal(t, calls, h.exec.callCount())
	require.Nil(t, h.entry())
	require.Equal(t, 1, h.repo.clearTempCalls)
	require.True(t, h.repo.snapshot().IsSchedulable())
}

func TestTokenRefreshService_NetworkBackoffClearedHoldRetriesOnce(t *testing.T) {
	h := newBackoffHarness(t, newBackoffTestAccount(9206))
	h.cycle()
	require.Equal(t, 1, h.cycle().skipped)

	// An administrator clears the temp-unschedulable state before the backoff ends.
	h.repo.mu.Lock()
	h.repo.stored.TempUnschedulableUntil = nil
	h.repo.stored.TempUnschedulableReason = ""
	h.repo.mu.Unlock()
	calls := h.exec.callCount()
	h.cycle()

	require.Equal(t, calls+1, h.exec.callCount(), "one attempt, no inner retries")
	require.Equal(t, 2, h.entry().networkFailures)
}

func TestTokenRefreshBackoff_StateIsBounded(t *testing.T) {
	var b tokenRefreshBackoff
	now := time.Now()
	for id := int64(1); id <= tokenRefreshBackoffMaxEntries; id++ {
		b.recordNetworkFailure(id, "fp", now.Add(time.Duration(id)*time.Millisecond))
	}
	require.Len(t, b.entries, tokenRefreshBackoffMaxEntries)

	b.recordNetworkFailure(tokenRefreshBackoffMaxEntries+1, "fp", now.Add(time.Hour))
	require.Len(t, b.entries, tokenRefreshBackoffMaxEntries)
	require.NotContains(t, b.entries, int64(1), "the least recently updated entry goes first")
	require.Contains(t, b.entries, int64(tokenRefreshBackoffMaxEntries+1))

	// Stale entries are dropped in bulk once the map is full again.
	later := now.Add(tokenRefreshBackoffEntryTTL + 2*time.Hour)
	b.recordNetworkFailure(tokenRefreshBackoffMaxEntries+2, "fp", later)
	require.Len(t, b.entries, 1)

	// A stale entry is ignored (and dropped) rather than continuing an old ladder.
	failures, _ := b.recordNetworkFailure(7, "fp", now)
	require.Equal(t, 1, failures)
	require.Equal(t, 0, b.networkFailures(7, "fp", now.Add(tokenRefreshBackoffEntryTTL+time.Minute)))
	require.NotContains(t, b.entries, int64(7))
	failures, _ = b.recordNetworkFailure(7, "fp", now.Add(tokenRefreshBackoffEntryTTL+time.Minute))
	require.Equal(t, 1, failures)
}

func TestTokenRefreshService_RevokedHoldUsesBackoffCadence(t *testing.T) {
	account := newBackoffTestAccount(9207)
	account.Credentials["expires_at"] = time.Now().Add(6 * time.Hour).Format(time.RFC3339)
	h := newBackoffHarness(t, account)
	rateLimit := NewRateLimitService(h.repo, nil, &config.Config{}, nil, nil)
	rateLimit.HandleUpstreamError(context.Background(), h.repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))
	hold := h.holdUntil()

	// The forced refresh hits a dead proxy: the 24h hold stays, and the
	// in-process backoff spaces the attempts even though the hold's reason is
	// not the retry-exhausted one the candidate query filters on.
	h.cycle()
	require.Equal(t, 3, h.exec.callCount())
	require.Equal(t, hold, h.holdUntil())
	require.Equal(t, 1, h.cycle().skipped)
	require.Equal(t, 3, h.exec.callCount())

	// Same for HTTP-level failures: today's 10-minute cadence.
	h.elapse()
	h.exec.set(tokenEndpoint500Error())
	h.cycle()
	require.Equal(t, 4, h.exec.callCount())
	require.Equal(t, 1, h.cycle().skipped)
	require.Equal(t, 4, h.exec.callCount())
	require.WithinDuration(t, time.Now().Add(tokenRefreshTempUnschedDuration), h.entry().next, 5*time.Second)
}
