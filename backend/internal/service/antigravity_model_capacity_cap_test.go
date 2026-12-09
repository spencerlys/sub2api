//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func modelCapacityExhausted503Body(model string) string {
	return `{"error":{"code":503,"message":"No capacity available for model ` + model + ` on the server","status":"UNAVAILABLE","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"MODEL_CAPACITY_EXHAUSTED","domain":"cloudcode-pa.googleapis.com","metadata":{"model":"` + model + `"}}]}}`
}

// capacityUpstream answers every call with one status/body and records when
// each call arrived.
type capacityUpstream struct {
	queuedHTTPUpstreamStub
	mu    sync.Mutex
	times []time.Time
}

func newCapacityUpstream(status int, body string) *capacityUpstream {
	u := &capacityUpstream{}
	u.onCall = func(_ *http.Request, s *queuedHTTPUpstreamStub) {
		u.mu.Lock()
		u.times = append(u.times, time.Now())
		u.mu.Unlock()
		s.responses = append(s.responses, &http.Response{
			StatusCode: status,
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader(body)),
		})
	}
	return u
}

func clearModelCapacityCooldown(t *testing.T, model string) {
	t.Helper()
	forget := func() {
		modelCapacityExhaustedMu.Lock()
		delete(modelCapacityExhaustedUntil, model)
		modelCapacityExhaustedMu.Unlock()
	}
	forget()
	t.Cleanup(forget)
}

func runCapacityLoop(t *testing.T, account *Account, upstream HTTPUpstream, repo *stubAntigravityAccountRepo) (*antigravityRetryLoopResult, error) {
	t.Helper()
	svc := &AntigravityGatewayService{accountRepo: repo}
	result, err := svc.antigravityRetryLoop(antigravityRetryLoopParams{
		prefix:         "[test]",
		ctx:            context.Background(),
		account:        account,
		accessToken:    "token",
		action:         "streamGenerateContent",
		body:           []byte(`{"input":"test"}`),
		c:              newBare429TestContext(),
		httpUpstream:   upstream,
		accountRepo:    repo,
		requestedModel: "gemini-4-argon-high",
		handleError:    svc.handleUpstreamError,
	})
	if result != nil && result.resp != nil {
		_ = result.resp.Body.Close()
	}
	return result, err
}

// 503 MODEL_CAPACITY_EXHAUSTED on an OAuth account: three requests to the same
// account in all (waits 2 s, then 5 s), then the same end state as after the
// old 60 retries: the 503 is handed back for the caller to fail over, no model
// cooldown, and the 10-second dedupe window for the model.
func TestModelCapacityExhausted_OAuthAccount_ThreeCallsThenHandsBack(t *testing.T) {
	setupBare429Test(t)
	const model = "gemini-capacity-cap-a"
	clearModelCapacityCooldown(t, model)
	upstream := newCapacityUpstream(http.StatusServiceUnavailable, modelCapacityExhausted503Body(model))
	repo := &stubAntigravityAccountRepo{}

	start := time.Now()
	result, err := runCapacityLoop(t, bare429Account(61), upstream, repo)
	require.NoError(t, err)
	require.Equal(t, http.StatusServiceUnavailable, result.resp.StatusCode)
	require.Equal(t, antigravityModelCapacityOAuthMaxAttempts, upstream.callCount)
	require.Empty(t, repo.modelRateLimitCalls, "capacity exhaustion sets no model cooldown")

	require.Len(t, upstream.times, 3)
	require.InDelta(t, 2.0, upstream.times[1].Sub(upstream.times[0]).Seconds(), 0.5)
	require.InDelta(t, 5.0, upstream.times[2].Sub(upstream.times[1]).Seconds(), 0.5)

	modelCapacityExhaustedMu.RLock()
	until, ok := modelCapacityExhaustedUntil[model]
	modelCapacityExhaustedMu.RUnlock()
	require.True(t, ok)
	require.WithinDuration(t, time.Now().Add(antigravityModelCapacityCooldown), until, 2*time.Second)
	require.Less(t, time.Since(start), 10*time.Second)

	// A second request inside the dedupe window makes one call and hands back.
	second := newCapacityUpstream(http.StatusServiceUnavailable, modelCapacityExhausted503Body(model))
	result, err = runCapacityLoop(t, bare429Account(62), second, repo)
	require.NoError(t, err)
	require.Equal(t, http.StatusServiceUnavailable, result.resp.StatusCode)
	require.Equal(t, 1, second.callCount)
}

// A retry inside the cap that succeeds is returned as before.
func TestModelCapacityExhausted_OAuthAccount_SuccessOnSecondCall(t *testing.T) {
	setupBare429Test(t)
	const model = "gemini-capacity-cap-b"
	clearModelCapacityCooldown(t, model)
	upstream := &queuedHTTPUpstreamStub{responses: []*http.Response{
		{StatusCode: http.StatusServiceUnavailable, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(modelCapacityExhausted503Body(model)))},
		{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("ok"))},
	}}
	result, err := runCapacityLoop(t, bare429Account(63), upstream, &stubAntigravityAccountRepo{})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, result.resp.StatusCode)
	require.Equal(t, 2, upstream.callCount)
}

func TestModelCapacityOAuthCap_ConstantsAgree(t *testing.T) {
	require.Equal(t, 3, antigravityModelCapacityOAuthMaxAttempts)
	require.Equal(t, []time.Duration{2 * time.Second, 5 * time.Second}, antigravityModelCapacityOAuthRetryWaits[:])
}
