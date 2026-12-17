//go:build unit

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// recordClaudeUsageForTest bills one request through RecordUsage (resolver +
// grouped key, as in production) and returns the written usage log.
func recordClaudeUsageForTest(t *testing.T, groupRate float64, longContextSwitch bool, result *ForwardResult, account *Account, forceCacheBilling bool) *UsageLog {
	t.Helper()
	repo := &openAIRecordUsageBestEffortLogRepoStub{}
	svc, apiKey := newGatewayRecordUsageServiceWithResolverForTest(repo)
	apiKey.Group.RateMultiplier = groupRate
	apiKey.Group.LongContextPricingEnabled = longContextSwitch
	if result.Duration == 0 {
		result.Duration = time.Second
	}
	err := svc.RecordUsage(context.Background(), &RecordUsageInput{
		Result:            result,
		APIKey:            apiKey,
		User:              &User{ID: 1},
		Account:           account,
		ForceCacheBilling: forceCacheBilling,
	})
	require.NoError(t, err)
	require.NotNil(t, repo.lastLog)
	return repo.lastLog
}

func anthropicAccountForTest() *Account {
	return &Account{ID: 11, Platform: PlatformAnthropic, Type: AccountTypeAPIKey}
}

func TestClaudeWebSearch_ChargedAtOfficialPerSearchPrice(t *testing.T) {
	// Opus 5.5: 40k input x $4/MTok = $0.16, 1k output x $20/MTok = $0.02,
	// 3 searches x $10/1000 = $0.03 -> $0.21.
	log := recordClaudeUsageForTest(t, 1.0, false, &ForwardResult{
		RequestID: "web_search_official",
		Model:     "claude-opus-5-5",
		Usage:     ClaudeUsage{InputTokens: 40000, OutputTokens: 1000, WebSearchRequests: 3},
	}, anthropicAccountForTest(), false)
	require.InDelta(t, 0.16, log.InputCost, 1e-12)
	require.InDelta(t, 0.02, log.OutputCost, 1e-12)
	require.InDelta(t, 0.21, log.TotalCost, 1e-12)
	require.InDelta(t, 0.21, log.ActualCost, 1e-12)
}

func TestClaudeWebSearch_UsesTheTokenRateMultiplier(t *testing.T) {
	log := recordClaudeUsageForTest(t, 2.0, false, &ForwardResult{
		RequestID: "web_search_multiplier",
		Model:     "claude-opus-5-5",
		Usage:     ClaudeUsage{InputTokens: 40000, OutputTokens: 1000, WebSearchRequests: 3},
	}, anthropicAccountForTest(), false)
	require.InDelta(t, 0.21, log.TotalCost, 1e-12)
	require.InDelta(t, 0.42, log.ActualCost, 1e-12)
}

func TestClaudeWebSearch_NotChargedForNonClaudeModels(t *testing.T) {
	require.False(t, claudeWebSearchBillable(ClaudeUsage{WebSearchRequests: 2}, "kimi-k3"))
	require.True(t, claudeWebSearchBillable(ClaudeUsage{WebSearchRequests: 2}, "claude-sonnet-5"))
	require.Zero(t, claudeWebSearchFee(ClaudeUsage{}, "claude-sonnet-5"))
	require.InDelta(t, 0.02, claudeWebSearchFee(ClaudeUsage{WebSearchRequests: 2}, "claude-sonnet-5"), 1e-12)
}

const claudeServerUsageBody = `{"id":"msg_ws","type":"message","model":"claude-opus-5-5","content":[{"type":"text","text":"ok"}],` +
	`"usage":{"input_tokens":40000,"output_tokens":1000,"cache_read_input_tokens":0,"cache_creation_input_tokens":0,` +
	`"server_tool_use":{"web_search_requests":3,"web_fetch_requests":2},"inference_geo":"us"}}`

func TestClaudeServerUsage_ParsedFromNonStreamBodies(t *testing.T) {
	usage := parseClaudeUsageFromResponseBody([]byte(claudeServerUsageBody))
	require.Equal(t, 3, usage.WebSearchRequests)
	require.Equal(t, "us", usage.InferenceGeo)

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewBufferString(claudeServerUsageBody)),
	}
	svc := &GatewayService{cfg: &config.Config{}, rateLimitService: &RateLimitService{}}
	native, err := svc.handleNonStreamingResponse(context.Background(), resp, c, anthropicAccountForTest(), "claude-opus-5-5", "claude-opus-5-5")
	require.NoError(t, err)
	require.Equal(t, 3, native.WebSearchRequests)
	require.Equal(t, "us", native.InferenceGeo)
	require.JSONEq(t, claudeServerUsageBody, rec.Body.String(), "upstream usage reaches the client unchanged")
}

// Stream usage is cumulative: message_start may report 0 searches, every
// message_delta reports the running total. The final value is billed once.
var claudeServerUsageStream = []string{
	`{"type":"message_start","message":{"id":"msg_ws","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"usage":{"input_tokens":40000,"output_tokens":1,"server_tool_use":{"web_search_requests":0},"inference_geo":"us"}}}`,
	`{"type":"message_delta","delta":{"stop_reason":null},"usage":{"output_tokens":400,"server_tool_use":{"web_search_requests":2}}}`,
	`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":1000,"server_tool_use":{"web_search_requests":3}}}`,
	`{"type":"message_stop"}`,
}

func TestClaudeServerUsage_NativeStreamTakesFinalCumulativeValue(t *testing.T) {
	svc := &GatewayService{}
	usage := &ClaudeUsage{}
	for _, data := range claudeServerUsageStream {
		var event map[string]any
		require.NoError(t, json.Unmarshal([]byte(data), &event))
		mergeSSEUsagePatch(usage, svc.extractSSEUsagePatch(event))
	}
	require.Equal(t, 3, usage.WebSearchRequests)
	require.Equal(t, "us", usage.InferenceGeo)
	require.Equal(t, 40000, usage.InputTokens)
	require.Equal(t, 1000, usage.OutputTokens)
}

func TestClaudeServerUsage_PassthroughStreamTakesFinalCumulativeValue(t *testing.T) {
	usage := &ClaudeUsage{}
	for _, data := range claudeServerUsageStream {
		parseSSEUsagePassthrough(data, usage)
	}
	require.Equal(t, 3, usage.WebSearchRequests)
	require.Equal(t, "us", usage.InferenceGeo)
}

func TestClaudeServerUsage_ConvertedStreamTakesFinalCumulativeValue(t *testing.T) {
	usage := ClaudeUsage{}
	for _, data := range claudeServerUsageStream {
		var event apicompat.AnthropicStreamEvent
		require.NoError(t, json.Unmarshal([]byte(data), &event))
		if event.Message != nil {
			mergeAnthropicUsage(&usage, event.Message.Usage)
		}
		if event.Usage != nil {
			mergeAnthropicUsage(&usage, *event.Usage)
		}
	}
	require.Equal(t, 3, usage.WebSearchRequests)
	require.Equal(t, "us", usage.InferenceGeo)
}

func TestClaudeInferenceGeo_USAppliesOfficialPremium(t *testing.T) {
	for _, tc := range []struct {
		name  string
		model string
		geo   string
		want  float64
	}{
		// Opus 5.5: (0.16 + 0.02) x 1.1 = 0.198.
		{name: "us", model: "claude-opus-5-5", geo: "us", want: 0.198},
		{name: "global", model: "claude-opus-5-5", geo: "global", want: 0.18},
		{name: "unreported", model: "claude-opus-5-5", geo: "", want: 0.18},
		// Opus 4.5 predates inference_geo: 40000 x $5/MTok + 1000 x $25/MTok = 0.225.
		{name: "pre-4.6", model: "claude-opus-4-5", geo: "us", want: 0.225},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := recordClaudeUsageForTest(t, 1.0, false, &ForwardResult{
				RequestID: "geo_" + tc.name,
				Model:     tc.model,
				Usage:     ClaudeUsage{InputTokens: 40000, OutputTokens: 1000, InferenceGeo: tc.geo},
			}, anthropicAccountForTest(), false)
			require.InDelta(t, tc.want, log.TotalCost, 1e-12)
			require.InDelta(t, tc.want, log.ActualCost, 1e-12)
		})
	}
}

func TestClaudeModelSupportsInferenceGeo(t *testing.T) {
	for model, want := range map[string]bool{
		"claude-opus-4-6":            true,
		"claude-sonnet-4-6":          true,
		"claude-opus-4-7-20260416":   true,
		"claude-opus-4.8":            true,
		"claude-opus-5":              true,
		"claude-sonnet-5":            true,
		"claude-haiku-5-5":           true,
		"claude-mythos-5-2":          true,
		"claude-fable-5":             true,
		"claude-mythos-preview":      true,
		"claude-opus-4-5":            false,
		"claude-sonnet-4-5-20250929": false,
		"claude-haiku-4-5":           false,
		"claude-opus-4-20250514":     false,
		"claude-opus-4-1":            false,
		"claude-3-7-sonnet-20250219": false,
		"gpt-5.4":                    false,
	} {
		require.Equal(t, want, claudeModelSupportsInferenceGeo(model), model)
	}
}
