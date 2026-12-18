//go:build unit

package service

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Bodies as Anthropic sent them on 2026-12-18 for a speed=fast request on
// claude-opus-5-5 through accounts without usage credits.
const (
	fastModeCreditsBodyDetailed = `{"type":"error","error":{"type":"rate_limit_error","message":"Usage credits are required for fast mode.","details":{"error_code":"credits_required","can_user_purchase_credits":true,"has_chargeable_saved_payment_method":true,"disabled_reason":"org_level_disabled","exhausted_included_allowance":false}},"request_id":"req_x"}`
	fastModeCreditsBodyBare     = `{"type":"error","error":{"type":"rate_limit_error","message":"Usage credits are required for fast mode."},"request_id":"req_y"}`
)

func TestIsAnthropicFeatureCreditsRequired(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   bool
	}{
		{"fast mode with details", http.StatusTooManyRequests, fastModeCreditsBodyDetailed, true},
		{"fast mode without details", http.StatusTooManyRequests, fastModeCreditsBodyBare, true},
		{"allowance exhausted", http.StatusTooManyRequests, `{"type":"error","error":{"message":"Usage credits are required.","details":{"error_code":"credits_required","exhausted_included_allowance":true}}}`, false},
		{"exhausted flag missing", http.StatusTooManyRequests, `{"type":"error","error":{"message":"Usage credits are required for this model.","details":{"error_code":"credits_required","model":"claude-opus-5"}}}`, false},
		{"other error code", http.StatusTooManyRequests, `{"type":"error","error":{"message":"x","details":{"error_code":"rate_limited","exhausted_included_allowance":false}}}`, false},
		{"plain rate limit", http.StatusTooManyRequests, `{"type":"error","error":{"type":"rate_limit_error","message":"This request would exceed your rate limit."}}`, false},
		{"not a 429", http.StatusBadRequest, fastModeCreditsBodyDetailed, false},
		{"empty body", http.StatusTooManyRequests, ``, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, isAnthropicFeatureCreditsRequired(tc.status, []byte(tc.body)))
		})
	}
}

func TestHandleUpstreamError_FastModeCreditsRequiredDoesNotBenchAccount(t *testing.T) {
	// The credit reset is the start of next month: before the fix this benched
	// the account for every model until then.
	creditReset := time.Now().Add(14 * 24 * time.Hour).Truncate(time.Second)
	headers := http.Header{}
	headers.Set("anthropic-ratelimit-unified-reset", strconv.FormatInt(creditReset.Unix(), 10))

	for name, body := range map[string]string{"detailed": fastModeCreditsBodyDetailed, "bare": fastModeCreditsBodyBare} {
		t.Run(name, func(t *testing.T) {
			repo := &anthropicWindowLimitRepo{}
			svc := NewRateLimitService(repo, nil, nil, nil, nil)
			account := &Account{ID: 98, Type: AccountTypeOAuth, Platform: PlatformAnthropic}

			shouldDisable := svc.HandleUpstreamError(context.Background(), account, http.StatusTooManyRequests, headers, []byte(body), "claude-opus-5-5")

			require.False(t, shouldDisable)
			require.Zero(t, repo.rateLimitCalls, "fast mode without credits must not rate limit the account")
			require.Zero(t, repo.modelRateLimitCalls, "the model itself stays available")
			require.Zero(t, repo.tempUnschedCalls)
		})
	}
}

func TestHandleUpstreamError_ExhaustedAllowanceCreditsRequiredStillBenchesAccount(t *testing.T) {
	resetAt := time.Now().Add(5 * 24 * time.Hour).Truncate(time.Second)
	headers := http.Header{}
	headers.Set("anthropic-ratelimit-unified-reset", strconv.FormatInt(resetAt.Unix(), 10))
	repo := &anthropicWindowLimitRepo{}
	svc := NewRateLimitService(repo, nil, nil, nil, nil)
	account := &Account{ID: 42, Type: AccountTypeOAuth, Platform: PlatformAnthropic}
	body := []byte(`{"type":"error","error":{"type":"rate_limit_error","message":"Usage credits are required.","details":{"error_code":"credits_required","exhausted_included_allowance":true}}}`)

	svc.HandleUpstreamError(context.Background(), account, http.StatusTooManyRequests, headers, body, "claude-opus-5-5")

	require.Equal(t, 1, repo.rateLimitCalls)
	require.Equal(t, resetAt, repo.lastRateLimitReset)
}

func TestHandleUpstreamError_RejectedWindowWinsOverFastModeCredits(t *testing.T) {
	reset5h := time.Now().Add(2 * time.Hour).Truncate(time.Second)
	headers := http.Header{}
	headers.Set("anthropic-ratelimit-unified-5h-status", "rejected")
	headers.Set("anthropic-ratelimit-unified-5h-utilization", "1.0")
	headers.Set("anthropic-ratelimit-unified-5h-reset", strconv.FormatInt(reset5h.Unix(), 10))
	headers.Set("anthropic-ratelimit-unified-reset", strconv.FormatInt(reset5h.Unix(), 10))
	repo := &anthropicWindowLimitRepo{}
	svc := NewRateLimitService(repo, nil, nil, nil, nil)
	account := &Account{ID: 42, Type: AccountTypeOAuth, Platform: PlatformAnthropic}

	svc.HandleUpstreamError(context.Background(), account, http.StatusTooManyRequests, headers, []byte(fastModeCreditsBodyDetailed), "claude-opus-5-5")

	require.Equal(t, 1, repo.rateLimitCalls, "an explicitly rejected 5h window is a real account limit")
	require.Equal(t, reset5h, repo.lastRateLimitReset)
}
