//go:build unit

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// runLoopWith429 runs the retry loop against an upstream that always answers
// status/body and counts the cooldowns the loop applies.
func runLoopWith429(t *testing.T, svc *AntigravityGatewayService, account *Account, headers http.Header, body string) (calls, cooled int, result *antigravityRetryLoopResult, err error) {
	t.Helper()
	upstream := &queuedHTTPUpstreamStub{}
	upstream.onCall = func(_ *http.Request, s *queuedHTTPUpstreamStub) {
		s.responses = append(s.responses, &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Header:     headers.Clone(),
			Body:       io.NopCloser(strings.NewReader(body)),
		})
	}
	result, err = svc.antigravityRetryLoop(antigravityRetryLoopParams{
		prefix:         "[test]",
		ctx:            context.Background(),
		account:        account,
		accessToken:    "token",
		action:         "streamGenerateContent",
		body:           []byte(`{"input":"test"}`),
		c:              newBare429TestContext(),
		httpUpstream:   upstream,
		accountRepo:    svc.accountRepo,
		requestedModel: bare429StreakModel,
		handleError: func(ctx context.Context, prefix string, acc *Account, statusCode int, headers http.Header, body []byte, requestedModel string, groupID int64, sessionHash string, isStickySession bool) *handleModelRateLimitResult {
			cooled++
			return svc.handleUpstreamError(ctx, prefix, acc, statusCode, headers, body, requestedModel, groupID, sessionHash, isStickySession)
		},
	})
	if result != nil && result.resp != nil {
		_ = result.resp.Body.Close()
	}
	return upstream.callCount, cooled, result, err
}

// A bare 429 on an OAuth account ends the attempts on that account after the
// first response: one upstream call, one cooldown, one streak step, and the 429
// handed back as after the retries.
func TestBare429_OAuthAccount_OneUpstreamCallThenCooled(t *testing.T) {
	setupBare429Test(t)
	svc, repo, _ := newBare429StreakService(t)
	account := bare429Account(41)

	calls, cooled, result, err := runLoopWith429(t, svc, account, http.Header{}, bareAntigravity429Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusTooManyRequests, result.resp.StatusCode)
	require.Equal(t, 1, calls, "no same-account retry after a bare 429")
	require.Equal(t, 1, cooled, "the cooldown is applied once")
	require.Equal(t, map[int64]bool{41: true}, cooledAccounts(repo))
	require.Equal(t, 1, bare429StreakCount(svc, account))
}

// Relay accounts and other platforms keep the default same-account retries.
func TestBare429_NonOAuthAccount_KeepsDefaultRetries(t *testing.T) {
	setupBare429Test(t)
	svc, _, _ := newBare429StreakService(t)
	account := bare429Account(42)
	account.Type = AccountTypeUpstream

	calls, cooled, _, err := runLoopWith429(t, svc, account, http.Header{}, bareAntigravity429Body)
	require.NoError(t, err)
	require.Equal(t, antigravityMaxRetries, calls)
	require.Equal(t, 1, cooled)
}

// A 429 that names a reason without a time is not bare: today's default
// retries stay.
func TestBare429_NamedReasonWithoutTime_KeepsDefaultRetries(t *testing.T) {
	setupBare429Test(t)
	svc, _, _ := newBare429StreakService(t)
	body := `{"error":{"code":429,"message":"Resource has been exhausted (e.g. check quota).","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"SOME_REASON"}]}}`

	calls, cooled, _, err := runLoopWith429(t, svc, bare429Account(43), http.Header{}, body)
	require.NoError(t, err)
	require.Equal(t, antigravityMaxRetries, calls)
	require.Equal(t, 1, cooled)
}

// A 429 with a short retryDelay keeps the smart retry: one retry after the
// delay, then a model cooldown and an account switch.
func TestBare429_ShortRetryDelay_SmartRetryUnchanged(t *testing.T) {
	setupBare429Test(t)
	svc, repo, _ := newBare429StreakService(t)
	body := `{"error":{"code":429,"status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","metadata":{"model":"gemini-4-argon-high"},"reason":"RATE_LIMIT_EXCEEDED"},{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"0.5s"}]}}`

	calls, _, _, err := runLoopWith429(t, svc, bare429Account(44), http.Header{}, body)
	switchErr, ok := IsAntigravityAccountSwitchError(err)
	require.True(t, ok, "%v", err)
	require.Equal(t, int64(44), switchErr.OriginalAccountID)
	require.Equal(t, 1+antigravitySmartRetryMaxAttempts, calls)
	require.True(t, cooledAccounts(repo)[44])
	require.False(t, svc.bare429Streaks.hasAccount(44), "not a bare 429")
}

// End to end on the Gemini path: one upstream call, the account is cooled, and
// the request fails over with the 429.
func TestBare429_ForwardGemini_FailsOverAfterOneCall(t *testing.T) {
	setupBare429Test(t)
	t.Setenv(antigravityFallbackSecondsEnv, "")
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	body, err := json.Marshal(map[string]any{
		"contents": []map[string]any{{"role": "user", "parts": []map[string]any{{"text": "hello"}}}},
	})
	require.NoError(t, err)
	c.Request = httptest.NewRequest(http.MethodPost, "/antigravity/v1beta/models/gemini-2.5-flash:streamGenerateContent", bytes.NewReader(body))

	upstream := &fixed429Upstream{body: bareAntigravity429Body}
	repo := &stubAntigravityAccountRepo{}
	cfg := &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize, AntigravityFallbackCooldownMinutes: 1}}
	svc := &AntigravityGatewayService{
		settingService: NewSettingService(&antigravitySettingRepoStub{}, cfg),
		tokenProvider:  &AntigravityTokenProvider{},
		httpUpstream:   upstream,
		accountRepo:    repo,
		bare429Streaks: newAntigravityBare429Streaks(),
	}
	account := &Account{
		ID: 45, Name: "acc", Platform: PlatformAntigravity, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{
			"access_token": "token",
			"project_id":   "example-project",
			"model_mapping": map[string]any{
				"gemini-2.5-flash": "gemini-2.5-flash",
			},
		},
	}

	_, err = svc.ForwardGemini(context.Background(), c, account, "gemini-2.5-flash", "streamGenerateContent", true, body, false)
	var failover *UpstreamFailoverError
	require.ErrorAs(t, err, &failover)
	require.Equal(t, http.StatusTooManyRequests, failover.StatusCode)
	require.Equal(t, 1, upstream.calls)
	require.Equal(t, map[int64]bool{45: true}, cooledAccounts(repo))
	require.True(t, svc.bare429Streaks.hasAccount(45))
}
