//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const adminTestModel = "gemini-4-argon-high"

type countingInternal500Cache struct{ increments atomic.Int64 }

func (c *countingInternal500Cache) IncrementInternal500Count(context.Context, int64) (int64, error) {
	return c.increments.Add(1), nil
}

func (c *countingInternal500Cache) ResetInternal500Count(context.Context, int64) error { return nil }

func adminTestAccount(id int64) *Account {
	return &Account{
		ID: id, Name: "acc", Platform: PlatformAntigravity, Type: AccountTypeOAuth,
		Status: StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{"access_token": "token", "project_id": "example-project"},
	}
}

func newAdminTestService(upstream HTTPUpstream) (*AntigravityGatewayService, *stubAntigravityAccountRepo, *countingInternal500Cache) {
	repo := &stubAntigravityAccountRepo{}
	internal500 := &countingInternal500Cache{}
	return &AntigravityGatewayService{
		tokenProvider:    &AntigravityTokenProvider{},
		httpUpstream:     upstream,
		accountRepo:      repo,
		rateLimitService: &RateLimitService{},
		internal500Cache: internal500,
		bare429Streaks:   newAntigravityBare429Streaks(),
	}, repo, internal500
}

// The admin "Test connection" sends one request whatever Google answers, and
// tells the admin that answer.
func TestAntigravityTestConnection_OneUpstreamCall(t *testing.T) {
	setupBare429Test(t)
	cases := []struct {
		name     string
		status   int
		body     string
		wantText []string
	}{
		{"bare 429", http.StatusTooManyRequests, bareAntigravity429Body,
			[]string{"Google 返回 429 Too Many Requests", "Resource has been exhausted (e.g. check quota)."}},
		{"503 overloaded", http.StatusServiceUnavailable, `{"error":{"code":503,"message":"The model is overloaded. Please try again later.","status":"UNAVAILABLE"}}`,
			[]string{"Google 返回 503 Service Unavailable", "The model is overloaded."}},
		{"503 capacity exhausted", http.StatusServiceUnavailable, modelCapacityExhausted503Body(adminTestModel),
			[]string{"Google 返回 503 Service Unavailable（MODEL_CAPACITY_EXHAUSTED）", "No capacity available"}},
		{"429 with retry delay", http.StatusTooManyRequests, `{"error":{"code":429,"message":"You have exhausted your capacity on this model.","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","metadata":{"model":"gemini-4-argon-high"},"reason":"RATE_LIMIT_EXCEEDED"},{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"0.5s"}]}}`,
			[]string{"Google 返回 429 Too Many Requests（RATE_LIMIT_EXCEEDED）", "exhausted your capacity"}},
		{"529", 529, `{"error":{"type":"overloaded_error","message":"Overloaded"}}`,
			[]string{"Google 返回 529：Overloaded"}},
		{"INTERNAL 500", http.StatusInternalServerError, `{"error":{"code":500,"message":"Internal error encountered.","status":"INTERNAL"}}`,
			[]string{"Google 返回 500 Internal Server Error", "Internal error encountered."}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			upstream := newCapacityUpstream(tc.status, tc.body)
			svc, repo, internal500 := newAdminTestService(upstream)
			start := time.Now()

			_, err := svc.TestConnectionWithPrompt(context.Background(), adminTestAccount(71), adminTestModel, "")
			require.Error(t, err)
			require.Equal(t, 1, upstream.callCount, "one upstream request")
			require.Less(t, time.Since(start), time.Second, "no waiting for a retry")
			for _, want := range tc.wantText {
				require.Contains(t, err.Error(), want)
			}
			require.Contains(t, err.Error(), "未重试")
			require.Empty(t, repo.modelRateLimitCalls, "the test cools nothing")
			require.False(t, svc.bare429Streaks.hasAccount(71))
			require.Zero(t, internal500.increments.Load(), "one test request is no INTERNAL 500 round")
		})
	}
}

func TestAntigravityTestConnection_SuccessIsOneCall(t *testing.T) {
	setupBare429Test(t)
	upstream := &queuedHTTPUpstreamStub{responses: []*http.Response{{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader("data: {\"response\":{\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"ok\"}]},\"finishReason\":\"STOP\"}]}}\n\n")),
	}}}
	svc, _, _ := newAdminTestService(upstream)

	result, err := svc.TestConnectionWithPrompt(context.Background(), adminTestAccount(72), adminTestModel, "")
	require.NoError(t, err)
	require.Equal(t, "ok", result.Text)
	require.Equal(t, 1, upstream.callCount)
}

// While the model is cooling, the test still sends nothing and says so.
func TestAntigravityTestConnection_CoolingModelMakesNoCall(t *testing.T) {
	setupBare429Test(t)
	upstream := newCapacityUpstream(http.StatusOK, "")
	svc, _, _ := newAdminTestService(upstream)
	account := adminTestAccount(73)
	modelKey := antigravity429ModelKey(context.Background(), account, adminTestModel)
	account.Extra = map[string]any{modelRateLimitsKey: map[string]any{
		modelKey: map[string]any{"rate_limit_reset_at": time.Now().Add(5 * time.Minute).UTC().Format(time.RFC3339)},
	}}

	_, err := svc.TestConnectionWithPrompt(context.Background(), account, adminTestModel, "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "当前限流中")
	require.Zero(t, upstream.callCount)
}

// Relay accounts keep the old test behaviour (retries, old message).
func TestAntigravityTestConnection_RelayAccountUnchanged(t *testing.T) {
	setupBare429Test(t)
	upstream := newCapacityUpstream(http.StatusTooManyRequests, bareAntigravity429Body)
	svc, _, _ := newAdminTestService(upstream)
	account := adminTestAccount(74)
	account.Type = AccountTypeUpstream
	account.Credentials["api_key"] = "relay-key"

	_, err := svc.TestConnectionWithPrompt(context.Background(), account, adminTestModel, "")
	require.Error(t, err)
	require.Equal(t, antigravityMaxRetries, upstream.callCount)
	require.Contains(t, err.Error(), "API 返回 429")
}
