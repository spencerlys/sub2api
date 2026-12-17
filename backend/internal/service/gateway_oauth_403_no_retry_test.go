//go:build unit

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// An OAuth/setup-token 403 must not be replayed on the same account: the
// account was just refused, and repeating the request is a ban-risk pattern.
// Forward sends exactly one request and returns a failover error at once.
func TestForward_OAuth403FailsOverWithoutSameAccountRetry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, accountType := range []string{AccountTypeOAuth, AccountTypeSetupToken} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/stream=%t", accountType, stream), func(t *testing.T) {
				account := &Account{
					ID: 81, Platform: PlatformAnthropic, Type: accountType,
					Status: StatusActive, Schedulable: true, Concurrency: 1,
					Credentials: map[string]any{"access_token": "token"},
				}
				repo := &rotatedClaudeTokenRepo{account: account}
				cfg := &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}
				calls := 0
				upstream := &systemOneHTTPUpstream{do: func(req *http.Request) (*http.Response, error) {
					calls++
					_, _ = io.Copy(io.Discard, req.Body)
					_ = req.Body.Close()
					return &http.Response{
						StatusCode: http.StatusForbidden,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(`{"type":"error","error":{"type":"permission_error","message":"Request not allowed"}}`)),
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
				body := []byte(`{"model":"claude-sonnet-4-6","max_tokens":32,"messages":[{"role":"user","content":"hello"}]}`)
				if stream {
					body = []byte(`{"model":"claude-sonnet-4-6","stream":true,"max_tokens":32,"messages":[{"role":"user","content":"hello"}]}`)
				}
				parsed, err := ParseGatewayRequest(NewRequestBodyRef(body), PlatformAnthropic)
				require.NoError(t, err)

				result, err := svc.Forward(context.Background(), c, account, parsed)

				require.Nil(t, result)
				var failover *UpstreamFailoverError
				require.ErrorAs(t, err, &failover)
				require.Equal(t, http.StatusForbidden, failover.StatusCode)
				require.Equal(t, 1, calls, "a 403 on an OAuth account must not be retried on the same account")
				require.False(t, c.Writer.Written(), "leave the response available for account failover")
			})
		}
	}
}

func TestShouldRetryUpstreamError_OAuthNeverRetriesOnSameAccount(t *testing.T) {
	svc := &GatewayService{}
	for _, accountType := range []string{AccountTypeOAuth, AccountTypeSetupToken} {
		account := &Account{Platform: PlatformAnthropic, Type: accountType}
		for _, status := range []int{401, 403, 429, 500, 529} {
			require.False(t, svc.shouldRetryUpstreamError(account, status), "type=%s status=%d", accountType, status)
		}
	}
	// API-key accounts keep their existing behaviour (codes not handled by the account are retried).
	apiKey := &Account{Platform: PlatformAnthropic, Type: AccountTypeAPIKey}
	require.Equal(t, !apiKey.ShouldHandleErrorCode(http.StatusForbidden), svc.shouldRetryUpstreamError(apiKey, http.StatusForbidden))
}
