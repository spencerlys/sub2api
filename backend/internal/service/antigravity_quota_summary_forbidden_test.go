//go:build unit

package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	"github.com/stretchr/testify/require"
)

const quotaSummaryVerifyBody = `{"error":{"code":403,"message":"Verify your account to continue.","status":"PERMISSION_DENIED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"VALIDATION_REQUIRED","domain":"cloudcode-pa.googleapis.com","metadata":{"validation_url":"https://accounts.google.com/signin/continue?sarp=1&scc=1"}}]}}`

// fetchQuotaWithSummaryAnswer runs FetchQuota against a server whose model list and
// tier calls succeed and whose quota summary call answers as given.
func fetchQuotaWithSummaryAnswer(t *testing.T, status int, summaryBody string) *UsageInfo {
	t.Helper()
	t.Setenv(antigravityForwardBaseURLEnv, "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1internal:fetchAvailableModels":
			_, _ = w.Write([]byte(`{"models":{"gemini-4-neon":{"quotaInfo":{"remainingFraction":0.5,"resetTime":"2026-12-10T09:00:00Z"}}}}`))
		case "/v1internal:retrieveUserQuotaSummary":
			w.WriteHeader(status)
			_, _ = w.Write([]byte(summaryBody))
		case "/v1internal:loadCodeAssist":
			_, _ = w.Write([]byte(`{"paidTier":{"id":"g1-pro-tier"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	oldBaseURLs := append([]string(nil), antigravity.BaseURLs...)
	oldAvailability := antigravity.DefaultURLAvailability
	t.Cleanup(func() {
		antigravity.BaseURLs = oldBaseURLs
		antigravity.DefaultURLAvailability = oldAvailability
	})
	antigravity.BaseURLs = []string{server.URL}
	antigravity.DefaultURLAvailability = antigravity.NewURLAvailability(time.Minute)

	res, err := NewAntigravityQuotaFetcher(nil, &config.Config{}).FetchQuota(context.Background(), &Account{
		ID:       1,
		Platform: PlatformAntigravity,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"access_token": "token",
			"project_id":   "project",
			"plan_type":    "Free",
		},
	}, "")
	require.NoError(t, err)
	require.NotNil(t, res)
	require.NotNil(t, res.UsageInfo)
	return res.UsageInfo
}

// The model list call can succeed for an account Google wants verified; the refusal
// then shows only on the summary call. The account must be reported as needing
// verification, with Google's link.
func TestFetchQuota_SummaryVerificationRequiredFlagsTheAccount(t *testing.T) {
	info := fetchQuotaWithSummaryAnswer(t, http.StatusForbidden, quotaSummaryVerifyBody)

	require.True(t, info.IsForbidden)
	require.True(t, info.NeedsVerify)
	require.False(t, info.IsBanned)
	require.Equal(t, forbiddenTypeValidation, info.ForbiddenType)
	require.Equal(t, "https://accounts.google.com/signin/continue?sarp=1&scc=1", info.ValidationURL)
	require.Contains(t, info.AntigravityQuota, "gemini-4-neon", "the per-model figures are still returned")
	require.Empty(t, info.AntigravityQuotaGroups)
	require.Equal(t, apiCacheTTL, antigravityCacheTTL(info))
}

func TestFetchQuota_SummaryTermsOfServiceBanFlagsTheAccount(t *testing.T) {
	info := fetchQuotaWithSummaryAnswer(t, http.StatusForbidden,
		`{"error":{"code":403,"message":"This service has been disabled in this account for violation of Terms of Service.","status":"PERMISSION_DENIED"}}`)

	require.True(t, info.IsForbidden)
	require.True(t, info.IsBanned)
	require.False(t, info.NeedsVerify)
	require.Equal(t, forbiddenTypeViolation, info.ForbiddenType)
}

// The summary is optional. A 403 that names no account problem, or any other failure,
// must not mark a working account.
func TestFetchQuota_OtherSummaryFailuresLeaveTheAccountAlone(t *testing.T) {
	for name, answer := range map[string]struct {
		status int
		body   string
	}{
		"plain 403":    {http.StatusForbidden, `{"error":{"code":403,"message":"The caller does not have permission","status":"PERMISSION_DENIED"}}`},
		"server error": {http.StatusInternalServerError, `{"error":{"code":500,"message":"Verify your account to continue."}}`},
	} {
		t.Run(name, func(t *testing.T) {
			info := fetchQuotaWithSummaryAnswer(t, answer.status, answer.body)

			require.False(t, info.IsForbidden)
			require.False(t, info.NeedsVerify)
			require.False(t, info.IsBanned)
			require.Empty(t, info.ForbiddenType)
			require.Empty(t, info.ValidationURL)
			require.Contains(t, info.AntigravityQuota, "gemini-4-neon")
		})
	}
}
