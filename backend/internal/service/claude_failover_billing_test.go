//go:build unit

package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestClaudeFailover_AnthropicBilledExactlyAsReported(t *testing.T) {
	// Opus 5.5: 40k input + 2k cache read + 1k output, reported by the new account.
	// Official: 0.16 + 2000 x $0.20/MTok (0.0004) + 0.02 = 0.1804.
	log := recordClaudeUsageForTest(t, 1.0, false, &ForwardResult{
		RequestID: "failover_as_reported",
		Model:     "claude-opus-5-5",
		Usage:     ClaudeUsage{InputTokens: 40000, CacheReadInputTokens: 2000, OutputTokens: 1000},
	}, anthropicAccountForTest(), true)
	require.Equal(t, 40000, log.InputTokens)
	require.Equal(t, 2000, log.CacheReadTokens)
	require.InDelta(t, 0.1804, log.TotalCost, 1e-12)
}

func TestClaudeFailover_OtherPlatformsKeepForcedCacheBilling(t *testing.T) {
	log := recordClaudeUsageForTest(t, 1.0, false, &ForwardResult{
		RequestID: "failover_antigravity",
		Model:     "claude-opus-5-5",
		Usage:     ClaudeUsage{InputTokens: 40000, CacheReadInputTokens: 2000, OutputTokens: 1000},
	}, &Account{ID: 12, Platform: PlatformAntigravity}, true)
	require.Equal(t, 0, log.InputTokens)
	require.Equal(t, 42000, log.CacheReadTokens)
}

func TestClaudeFailover_PassthroughClientUsageEqualsRecordedUsage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	body := `{"id":"msg_fo","type":"message","model":"claude-opus-5-5","content":[{"type":"text","text":"ok"}],` +
		`"usage":{"input_tokens":40000,"output_tokens":1000,"cache_read_input_tokens":2000,"cache_creation_input_tokens":0}}`
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewBufferString(body)),
	}
	account := anthropicAccountForTest()
	svc := &GatewayService{cfg: &config.Config{}}
	// The handler marks a sticky request that failed over to this account.
	usage, err := svc.handleNonStreamingResponseAnthropicAPIKeyPassthrough(WithForceCacheBilling(context.Background()), resp, c, account, "")
	require.NoError(t, err)

	log := recordClaudeUsageForTest(t, 1.0, false, &ForwardResult{
		RequestID: "failover_passthrough",
		Model:     "claude-opus-5-5",
		Usage:     *usage,
	}, account, true)

	client := gjson.Get(rec.Body.String(), "usage")
	require.Equal(t, client.Get("input_tokens").Int(), int64(log.InputTokens))
	require.Equal(t, client.Get("output_tokens").Int(), int64(log.OutputTokens))
	require.Equal(t, client.Get("cache_read_input_tokens").Int(), int64(log.CacheReadTokens))
	require.Equal(t, client.Get("cache_creation_input_tokens").Int(), int64(log.CacheCreationTokens))
	require.JSONEq(t, body, rec.Body.String(), "client sees the upstream usage unchanged")
	require.InDelta(t, 0.1804, log.TotalCost, 1e-12)
}
