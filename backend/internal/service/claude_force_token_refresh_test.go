//go:build unit

package service

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

const anthropicRevoked401Body = `{"type":"error","error":{"type":"authentication_error","message":"OAuth access token has been revoked."},"request_id":"req_example"}`

// claudeRevokedRepo keeps one durable account row and applies the mutations
// the 401 handler and the refresh service make, so both can run against it.
type claudeRevokedRepo struct {
	mockAccountRepoForGemini
	mu               sync.Mutex
	stored           *Account
	updateExtraErr   error
	extraUpdates     []map[string]any
	tempCalls        int
	lastTempUntil    time.Time
	lastTempReason   string
	clearTempCalls   int
	setErrorCalls    int
	lastErrorMsg     string
	updateCredsCalls int
}

func newClaudeRevokedRepo(account *Account) *claudeRevokedRepo {
	return &claudeRevokedRepo{stored: account}
}

func (r *claudeRevokedRepo) snapshot() *Account {
	copied := *r.stored
	copied.Credentials = shallowCopyMap(r.stored.Credentials)
	copied.Extra = shallowCopyMap(r.stored.Extra)
	if r.stored.TempUnschedulableUntil != nil {
		until := *r.stored.TempUnschedulableUntil
		copied.TempUnschedulableUntil = &until
	}
	return &copied
}

func (r *claudeRevokedRepo) GetByID(_ context.Context, id int64) (*Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stored == nil || r.stored.ID != id {
		return nil, errors.New("account not found")
	}
	return r.snapshot(), nil
}

func (r *claudeRevokedRepo) UpdateExtra(_ context.Context, _ int64, updates map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.updateExtraErr != nil {
		return r.updateExtraErr
	}
	r.extraUpdates = append(r.extraUpdates, shallowCopyMap(updates))
	if r.stored.Extra == nil {
		r.stored.Extra = map[string]any{}
	}
	for k, v := range updates {
		r.stored.Extra[k] = v
	}
	return nil
}

// SetTempUnschedulable mirrors the SQL: it only ever extends the hold.
func (r *claudeRevokedRepo) SetTempUnschedulable(_ context.Context, _ int64, until time.Time, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tempCalls++
	r.lastTempUntil = until
	r.lastTempReason = reason
	if r.stored.TempUnschedulableUntil == nil || r.stored.TempUnschedulableUntil.Before(until) {
		r.stored.TempUnschedulableUntil = &until
		r.stored.TempUnschedulableReason = reason
	}
	return nil
}

func (r *claudeRevokedRepo) ClearTempUnschedulable(context.Context, int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clearTempCalls++
	r.stored.TempUnschedulableUntil = nil
	r.stored.TempUnschedulableReason = ""
	return nil
}

func (r *claudeRevokedRepo) SetError(_ context.Context, _ int64, msg string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.setErrorCalls++
	r.lastErrorMsg = msg
	r.stored.Status = StatusError
	r.stored.ErrorMessage = msg
	return nil
}

func (r *claudeRevokedRepo) UpdateCredentials(_ context.Context, _ int64, credentials map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updateCredsCalls++
	r.stored.Credentials = shallowCopyMap(credentials)
	return nil
}

func (r *claudeRevokedRepo) forceRefreshRequests() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, updates := range r.extraUpdates {
		if v, ok := updates[claudeForceTokenRefreshExtraKey].(bool); ok && v {
			n++
		}
	}
	return n
}

func newRevokedTestAnthropicAccount(id int64) *Account {
	return &Account{
		ID:          id,
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Status:      StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{
			"access_token":  "revoked-access-token",
			"refresh_token": "refresh-token-1",
			"expires_at":    time.Now().Add(6 * time.Hour).Format(time.RFC3339),
		},
	}
}

// claudeForcedRefreshExecutor uses the real ClaudeTokenRefresher eligibility
// (CanRefresh/NeedsRefresh/CacheKey) and replaces only the upstream call.
type claudeForcedRefreshExecutor struct {
	*ClaudeTokenRefresher
	mu    sync.Mutex
	calls int
	err   error
}

func (e *claudeForcedRefreshExecutor) Refresh(_ context.Context, account *Account) (map[string]any, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls++
	if e.err != nil {
		return nil, e.err
	}
	creds := shallowCopyMap(account.Credentials)
	creds["access_token"] = "fresh-access-token"
	creds["refresh_token"] = "refresh-token-2"
	creds["expires_at"] = time.Now().Add(8 * time.Hour).Format(time.RFC3339)
	return creds, nil
}

func (e *claudeForcedRefreshExecutor) callCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.calls
}

func newClaudeForcedRefreshService(repo *claudeRevokedRepo) *TokenRefreshService {
	cfg := &config.Config{TokenRefresh: config.TokenRefreshConfig{MaxRetries: 3, RetryBackoffSeconds: 0}}
	svc := NewTokenRefreshService(repo, nil, nil, nil, nil, nil, nil, cfg, nil)
	svc.SetRefreshAPI(NewOAuthRefreshAPI(repo, nil))
	return svc
}

// runClaudeRefreshCycle runs one background candidate page for the stored
// account, exactly as processRefreshContext would after listing it.
func runClaudeRefreshCycle(t *testing.T, svc *TokenRefreshService, repo *claudeRevokedRepo, exec *claudeForcedRefreshExecutor) tokenRefreshPageStats {
	t.Helper()
	state := &tokenRefreshProviderState{
		service:      svc,
		registration: tokenRefreshRegistration{platform: PlatformAnthropic, refresher: exec, executor: exec},
		poolGate:     newTokenRefreshConcurrencyGate(1),
	}
	repo.mu.Lock()
	candidate := *repo.snapshot()
	repo.mu.Unlock()
	return svc.processCandidatePage(context.Background(), []Account{candidate},
		map[string]*tokenRefreshProviderState{PlatformAnthropic: state}, 30*time.Minute)
}

func TestIsAnthropicOAuthTokenRevokedBody(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"revoked", anthropicRevoked401Body, true},
		{"revoked_without_period_or_request_id", `{"type":"error","error":{"type":"authentication_error","message":"OAuth access token has been revoked"}}`, true},
		{"revoked_case_insensitive", `{"type":"error","error":{"type":"authentication_error","message":"OAUTH ACCESS TOKEN HAS BEEN REVOKED."}}`, true},
		{"expired", `{"type":"error","error":{"type":"authentication_error","message":"OAuth token has expired. Please obtain a new token or refresh your existing token."}}`, false},
		{"invalid_bearer", `{"type":"error","error":{"type":"authentication_error","message":"Invalid bearer token"}}`, false},
		{"revoked_phrase_wrong_type", `{"type":"error","error":{"type":"permission_error","message":"OAuth access token has been revoked."}}`, false},
		{"openai_token_revoked_code", `{"error":{"code":"token_revoked","message":"Your authentication token has been revoked."}}`, false},
		{"plain_text", `OAuth access token has been revoked`, false},
		{"empty", ``, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, isAnthropicOAuthTokenRevokedBody([]byte(tc.body)))
		})
	}
}

func TestRateLimitService_AnthropicRevoked401RequestsOneForcedRefreshAndHolds(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9101)
	repo := newClaudeRevokedRepo(account)
	invalidator := &tokenCacheInvalidatorRecorder{}
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	svc.SetTokenCacheInvalidator(invalidator)
	request := repo.snapshot()

	before := time.Now()
	shouldDisable := svc.HandleUpstreamError(context.Background(), request, http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))

	require.True(t, shouldDisable)
	require.Equal(t, 0, repo.setErrorCalls, "a revoked token first gets one forced refresh, not an error")
	require.Equal(t, 0, repo.updateCredsCalls, "credentials must never be written from the request snapshot")
	require.Len(t, invalidator.accounts, 1)
	require.Equal(t, 1, repo.forceRefreshRequests())
	require.Equal(t, "401_revoked", repo.stored.Extra[claudeForceTokenRefreshReasonExtraKey])
	require.NotEmpty(t, repo.stored.Extra[claudeForceTokenRefreshAtExtraKey])
	require.NotNil(t, repo.stored.TempUnschedulableUntil)
	require.WithinDuration(t, before.Add(claudeRevokedTokenHold), *repo.stored.TempUnschedulableUntil, 5*time.Second)
	require.Contains(t, repo.stored.TempUnschedulableReason, "OAuth access token has been revoked")
	require.Contains(t, repo.stored.TempUnschedulableReason, "forced token refresh")

	// The plain OAuth 401 cooldown (10 minutes by default) must not put the
	// account back in rotation while the forced refresh is pending.
	require.False(t, repo.snapshot().IsSchedulable())
	require.True(t, repo.stored.TempUnschedulableUntil.After(time.Now().Add(time.Hour)))

	// Another revoked answer while the refresh is still pending (e.g. an
	// in-flight request) re-holds the account but does not request a second refresh.
	shouldDisable = svc.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))
	require.True(t, shouldDisable)
	require.Equal(t, 1, repo.forceRefreshRequests())
	require.Equal(t, 0, repo.setErrorCalls)
	require.Equal(t, 2, repo.tempCalls)
}

func TestRateLimitService_AnthropicRevoked401UsesDurableExtraNotSnapshot(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9102)
	account.Extra = map[string]any{
		claudeForceTokenRefreshedAtExtraKey: time.Now().Add(-5 * time.Minute).UTC().Format(time.RFC3339),
	}
	repo := newClaudeRevokedRepo(account)
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	// The scheduler snapshot does not carry the force-refresh keys.
	request := repo.snapshot()
	request.Extra = nil

	shouldDisable := svc.HandleUpstreamError(context.Background(), request, http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))

	require.True(t, shouldDisable)
	require.Equal(t, 1, repo.setErrorCalls)
	require.Contains(t, repo.lastErrorMsg, "revoked again within 30m after a forced token refresh")
	require.Equal(t, 0, repo.forceRefreshRequests(), "no second forced refresh in the same episode")
	require.Equal(t, 0, repo.tempCalls)
}

func TestRateLimitService_AnthropicRevoked401AfterWindowStartsNewEpisode(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9103)
	account.Extra = map[string]any{
		claudeForceTokenRefreshedAtExtraKey: time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339),
	}
	repo := newClaudeRevokedRepo(account)
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)

	svc.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))

	require.Equal(t, 0, repo.setErrorCalls)
	require.Equal(t, 1, repo.forceRefreshRequests())
	require.Equal(t, 1, repo.tempCalls)
}

func TestRateLimitService_AnthropicRevoked401MarkerWriteFailureKeepsPlainCooldown(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9104)
	repo := newClaudeRevokedRepo(account)
	repo.updateExtraErr = errors.New("database unavailable")
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)

	before := time.Now()
	shouldDisable := svc.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))

	require.True(t, shouldDisable)
	require.Equal(t, 0, repo.setErrorCalls)
	require.Equal(t, 1, repo.tempCalls)
	require.WithinDuration(t, before.Add(10*time.Minute), repo.lastTempUntil, 5*time.Second,
		"without the marker nothing would resolve a long hold")
}

func TestRateLimitService_AnthropicNonRevoked401KeepsCooldown(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9105)
	repo := newClaudeRevokedRepo(account)
	invalidator := &tokenCacheInvalidatorRecorder{}
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	svc.SetTokenCacheInvalidator(invalidator)
	body := `{"type":"error","error":{"type":"authentication_error","message":"OAuth token has expired. Please obtain a new token or refresh your existing token."}}`

	before := time.Now()
	shouldDisable := svc.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(body))

	require.True(t, shouldDisable)
	require.Equal(t, 0, repo.setErrorCalls)
	require.Empty(t, repo.extraUpdates, "an expired token is refreshed by the normal expiry path")
	require.Equal(t, 1, repo.tempCalls)
	require.WithinDuration(t, before.Add(10*time.Minute), repo.lastTempUntil, 5*time.Second)
	require.Equal(t, "OAuth 401: OAuth token has expired. Please obtain a new token or refresh your existing token.", repo.lastTempReason)
	require.Len(t, invalidator.accounts, 1)
}

func TestRateLimitService_AnthropicRevoked401NonOAuthStillSetsError(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9106)
	account.Type = AccountTypeSetupToken
	repo := newClaudeRevokedRepo(account)
	svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)

	svc.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))

	require.Equal(t, 1, repo.setErrorCalls)
	require.Empty(t, repo.extraUpdates)
	require.Equal(t, 0, repo.tempCalls)
}

func TestRateLimitService_Revoked401BodyOnOtherPlatformsUnchanged(t *testing.T) {
	for _, tc := range []struct {
		platform  string
		wantExtra map[string]any
	}{
		{platform: PlatformOpenAI},
		{platform: PlatformGemini},
		{platform: PlatformAntigravity, wantExtra: map[string]any{
			antigravityForceTokenRefreshExtraKey:       true,
			antigravityForceTokenRefreshReasonExtraKey: "401_invalid",
		}},
	} {
		t.Run(tc.platform, func(t *testing.T) {
			account := newRevokedTestAnthropicAccount(9110)
			account.Platform = tc.platform
			repo := newClaudeRevokedRepo(account)
			svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)

			before := time.Now()
			shouldDisable := svc.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))

			require.True(t, shouldDisable)
			require.Equal(t, 0, repo.setErrorCalls)
			require.Equal(t, 1, repo.tempCalls)
			require.WithinDuration(t, before.Add(10*time.Minute), repo.lastTempUntil, 5*time.Second)
			require.Equal(t, "OAuth 401: OAuth access token has been revoked.", repo.lastTempReason)
			require.NotContains(t, repo.stored.Extra, claudeForceTokenRefreshExtraKey)
			if tc.wantExtra == nil {
				require.Empty(t, repo.extraUpdates)
				return
			}
			require.Len(t, repo.extraUpdates, 1)
			for k, v := range tc.wantExtra {
				require.Equal(t, v, repo.extraUpdates[0][k])
			}
		})
	}
}

func TestClaudeTokenRefresher_NeedsRefresh_ForceRefreshMarker(t *testing.T) {
	refresher := NewClaudeTokenRefresher(nil)
	account := newRevokedTestAnthropicAccount(9120)

	require.False(t, refresher.NeedsRefresh(account, 30*time.Minute), "a token far from expiry is not refreshed")

	account.Extra = map[string]any{claudeForceTokenRefreshExtraKey: true}
	require.True(t, refresher.NeedsRefresh(account, 30*time.Minute), "a revoked token is refreshed before expires_at")

	account.Type = AccountTypeSetupToken
	require.False(t, refresher.NeedsRefresh(account, 30*time.Minute), "the marker applies to OAuth accounts only")
}

func TestTokenRefreshService_ClaudeForcedRefreshSuccessRestoresScheduling(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9130)
	repo := newClaudeRevokedRepo(account)
	rateLimit := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	svc := newClaudeForcedRefreshService(repo)
	exec := &claudeForcedRefreshExecutor{ClaudeTokenRefresher: NewClaudeTokenRefresher(nil)}

	rateLimit.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))
	require.False(t, repo.snapshot().IsSchedulable())

	stats := runClaudeRefreshCycle(t, svc, repo, exec)

	require.Equal(t, 1, stats.needsRefresh, "the marker makes the background cycle refresh a token far from expiry")
	require.Equal(t, 1, stats.refreshed)
	require.Equal(t, 1, exec.callCount())
	require.Equal(t, "fresh-access-token", repo.stored.Credentials["access_token"])
	require.Equal(t, false, repo.stored.Extra[claudeForceTokenRefreshExtraKey])
	require.NotEmpty(t, repo.stored.Extra[claudeForceTokenRefreshedAtExtraKey])
	require.True(t, repo.snapshot().IsSchedulable(), "a successful forced refresh puts the account back in rotation")
	require.Equal(t, 0, repo.setErrorCalls)

	// The next cycle does not refresh again.
	require.Equal(t, 0, runClaudeRefreshCycle(t, svc, repo, exec).needsRefresh)
	require.Equal(t, 1, exec.callCount())

	// Revoked again right after the forced refresh: error, no second refresh.
	rateLimit.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))
	require.Equal(t, 1, repo.setErrorCalls)
	require.Equal(t, StatusError, repo.stored.Status)
	require.Contains(t, repo.lastErrorMsg, "revoked again")
	require.Equal(t, 1, repo.forceRefreshRequests())
	require.Equal(t, 0, runClaudeRefreshCycle(t, svc, repo, exec).needsRefresh)
	require.Equal(t, 1, exec.callCount())
}

func TestTokenRefreshService_ClaudeForcedRefreshRejectedSetsError(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9131)
	repo := newClaudeRevokedRepo(account)
	rateLimit := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	svc := newClaudeForcedRefreshService(repo)
	exec := &claudeForcedRefreshExecutor{
		ClaudeTokenRefresher: NewClaudeTokenRefresher(nil),
		err:                  errors.New(`token refresh failed: status 400, body: {"error":"invalid_grant","error_description":"account_on_hold"}`),
	}

	rateLimit.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))
	stats := runClaudeRefreshCycle(t, svc, repo, exec)

	require.Equal(t, 1, stats.failed)
	require.Equal(t, 1, exec.callCount(), "a permanent rejection is not retried")
	require.Equal(t, 1, repo.setErrorCalls)
	require.Equal(t, StatusError, repo.stored.Status)
	require.Contains(t, repo.lastErrorMsg, "invalid_grant")
	require.Equal(t, false, repo.stored.Extra[claudeForceTokenRefreshExtraKey])
	require.Empty(t, repo.stored.Extra[claudeForceTokenRefreshedAtExtraKey])
	require.Equal(t, 0, repo.clearTempCalls)
}

func TestTokenRefreshService_ClaudeForcedRefreshRetryableFailureKeepsHold(t *testing.T) {
	account := newRevokedTestAnthropicAccount(9132)
	repo := newClaudeRevokedRepo(account)
	rateLimit := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	svc := newClaudeForcedRefreshService(repo)
	exec := &claudeForcedRefreshExecutor{
		ClaudeTokenRefresher: NewClaudeTokenRefresher(nil),
		err:                  errors.New("token refresh failed: status 500, body: internal error"),
	}

	rateLimit.HandleUpstreamError(context.Background(), repo.snapshot(), http.StatusUnauthorized, http.Header{}, []byte(anthropicRevoked401Body))
	hold := *repo.stored.TempUnschedulableUntil
	runClaudeRefreshCycle(t, svc, repo, exec)

	require.Equal(t, 0, repo.setErrorCalls)
	require.Equal(t, true, repo.stored.Extra[claudeForceTokenRefreshExtraKey], "the refresh is still pending")
	require.Equal(t, hold, *repo.stored.TempUnschedulableUntil, "the 10m retry cooldown must not shorten the hold")
	require.False(t, repo.snapshot().IsSchedulable())
}
