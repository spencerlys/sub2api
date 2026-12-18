//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type fastModeCreditsRepo struct {
	rotatedClaudeTokenRepo
	rateLimitCalls      int
	modelRateLimitCalls int
}

func (r *fastModeCreditsRepo) SetRateLimited(context.Context, int64, time.Time) error {
	r.rateLimitCalls++
	return nil
}

func (r *fastModeCreditsRepo) SetModelRateLimit(context.Context, int64, string, time.Time, ...string) error {
	r.modelRateLimitCalls++
	return nil
}

func (r *fastModeCreditsRepo) UpdateSessionWindow(context.Context, int64, *time.Time, *time.Time, string) error {
	return nil
}

func forwardWithUpstream429(t *testing.T, model, upstreamBody string) (*httptest.ResponseRecorder, *fastModeCreditsRepo, int, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	account := &Account{
		ID: 98, Platform: PlatformAnthropic, Type: AccountTypeOAuth,
		Status: StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{"access_token": "token"},
	}
	repo := &fastModeCreditsRepo{rotatedClaudeTokenRepo: rotatedClaudeTokenRepo{account: account}}
	cfg := &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}
	calls := 0
	upstream := &systemOneHTTPUpstream{do: func(req *http.Request) (*http.Response, error) {
		calls++
		_, _ = io.Copy(io.Discard, req.Body)
		_ = req.Body.Close()
		return &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(upstreamBody)),
		}, nil
	}}
	svc := &GatewayService{
		cfg: cfg, accountRepo: repo, httpUpstream: upstream,
		claudeTokenProvider: NewClaudeTokenProvider(repo, newClaudeTokenCacheStub(), nil),
		rateLimitService:    &RateLimitService{cfg: cfg, accountRepo: repo},
		deferredService:     &DeferredService{},
	}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	body := []byte(`{"model":"` + model + `","max_tokens":32,"speed":"fast","messages":[{"role":"user","content":"hello"}]}`)
	parsed, err := ParseGatewayRequest(NewRequestBodyRef(body), PlatformAnthropic)
	require.NoError(t, err)
	_, err = svc.Forward(context.Background(), c, account, parsed)
	return rec, repo, calls, err
}

// A fast-mode request on an organization without usage credits: return
// Anthropic's message to the client, do not fail over, do not bench the account.
func TestForward_FastModeCreditsRequiredReturnsWithoutFailover(t *testing.T) {
	for name, upstreamBody := range map[string]string{"detailed": fastModeCreditsBodyDetailed, "bare": fastModeCreditsBodyBare} {
		t.Run(name, func(t *testing.T) {
			rec, repo, calls, err := forwardWithUpstream429(t, "claude-opus-5-5", upstreamBody)

			require.Error(t, err)
			var failover *UpstreamFailoverError
			require.False(t, asFailover(err, &failover), "must not fail over: every account without credits repeats the rejection")
			require.Equal(t, 1, calls)
			require.Zero(t, repo.rateLimitCalls, "account must stay schedulable")
			require.Zero(t, repo.modelRateLimitCalls)
			require.Equal(t, http.StatusTooManyRequests, rec.Code)
			require.Contains(t, rec.Body.String(), "Usage credits are required for fast mode.")
			require.NotContains(t, rec.Body.String(), "org_level_disabled", "organization details stay private")
		})
	}
}

// An ordinary 429 keeps failing over.
func TestForward_PlainRateLimitStillFailsOver(t *testing.T) {
	_, _, calls, err := forwardWithUpstream429(t, "claude-opus-5-5", `{"type":"error","error":{"type":"rate_limit_error","message":"This request would exceed your rate limit."}}`)

	var failover *UpstreamFailoverError
	require.True(t, asFailover(err, &failover))
	require.Equal(t, http.StatusTooManyRequests, failover.StatusCode)
	require.Equal(t, 1, calls)
}

// Fable credits differ per account: keep failing over (the model pause skips it next time).
func TestForward_FableCreditsRequiredStillFailsOver(t *testing.T) {
	_, repo, _, err := forwardWithUpstream429(t, "claude-fable-5", `{"type":"error","error":{"type":"rate_limit_error","message":"Usage credits are required for this model.","details":{"error_code":"credits_required","model":"claude-fable-5","exhausted_included_allowance":false}}}`)

	var failover *UpstreamFailoverError
	require.True(t, asFailover(err, &failover))
	require.Equal(t, 1, repo.modelRateLimitCalls)
	require.Zero(t, repo.rateLimitCalls)
}

func asFailover(err error, target **UpstreamFailoverError) bool {
	if err == nil {
		return false
	}
	fe, ok := err.(*UpstreamFailoverError)
	if ok {
		*target = fe
	}
	return ok
}
