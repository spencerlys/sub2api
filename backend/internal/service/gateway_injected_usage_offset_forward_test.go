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
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const injectedUsageTestOffset = 358

// smallChunkReader returns at most n bytes per Read so SSE events arrive split
// across many reads.
type smallChunkReader struct {
	r io.Reader
	n int
}

func (s *smallChunkReader) Read(p []byte) (int, error) {
	if len(p) > s.n {
		p = p[:s.n]
	}
	return s.r.Read(p)
}

func resetInjectedPromptUsageOffsetsCacheForTest(t *testing.T) {
	t.Helper()
	injectedPromptUsageOffsetsCache.Store(nil)
	t.Cleanup(func() { injectedPromptUsageOffsetsCache.Store(nil) })
}

type injectedUsageForwardCase struct {
	groupFlag       bool
	realClaudeCode  bool
	stream          bool
	storedHash      string // "" = current hash
	requestBody     string
	upstreamPayload func(stream bool) string
	// signatureRetry makes the first upstream call fail with a thinking
	// signature error so the rectifier retry path serves the response.
	signatureRetry bool
}

type injectedUsageForwardOutcome struct {
	result     *ForwardResult
	clientBody string
	wireBodies []string
}

func injectedUsageStreamPayload(input, cacheCreation, cacheRead int) string {
	usage := fmt.Sprintf(`{"input_tokens":%d,"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":%d},"output_tokens":1,"service_tier":"standard"}`,
		input, cacheCreation, cacheRead, cacheCreation)
	deltaUsage := fmt.Sprintf(`{"input_tokens":%d,"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d,"output_tokens":42}`, input, cacheCreation, cacheRead)
	return strings.Join([]string{
		"event: message_start",
		`data: {"type":"message_start","message":{"id":"msg_x","type":"message","role":"assistant","model":"claude-sonnet-4-6","content":[],"stop_reason":null,"usage":` + usage + `}}`,
		"", "event: content_block_start",
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		"", "event: content_block_delta",
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"usage input_tokens 9"}}`,
		"", "event: content_block_stop",
		`data: {"type":"content_block_stop","index":0}`,
		"", "event: message_delta",
		`data: {"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":` + deltaUsage + `}`,
		"", "event: message_stop", `data: {"type":"message_stop"}`, "", "",
	}, "\n")
}

func injectedUsageJSONPayload(input, cacheCreation, cacheRead int) string {
	return fmt.Sprintf(`{"id":"msg_x","type":"message","role":"assistant","model":"claude-sonnet-4-6","content":[{"type":"text","text":"usage input_tokens 9"}],"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":%d,"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":%d},"output_tokens":42,"service_tier":"standard"}}`,
		input, cacheCreation, cacheRead, cacheCreation)
}

func runInjectedUsageForward(t *testing.T, tc injectedUsageForwardCase) injectedUsageForwardOutcome {
	t.Helper()
	gin.SetMode(gin.TestMode)
	resetGatewayForwardingSettingsCacheForTest(t)
	resetInjectedPromptUsageOffsetsCacheForTest(t)

	hash := tc.storedHash
	if hash == "" {
		hash = ClaudeOAuthInjectedTemplateHash(true, "", "")
	}
	repo := &gatewayTTLSettingRepo{data: map[string]string{
		SettingKeyClaudeOAuthInjectedPromptUsageOffsets: fmt.Sprintf(`{"template_hash":%q,"offsets":{"claude-sonnet-4-6":%d,"claude-sonnet-4":1}}`, hash, injectedUsageTestOffset),
	}}
	cfg := &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}

	var outcome injectedUsageForwardOutcome
	calls := 0
	upstream := &systemOneHTTPUpstream{do: func(req *http.Request) (*http.Response, error) {
		calls++
		wire, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		_ = req.Body.Close()
		outcome.wireBodies = append(outcome.wireBodies, string(wire))
		if tc.signatureRetry && calls == 1 {
			return &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{"Content-Type": []string{"application/json"}},
				Body: io.NopCloser(strings.NewReader(`{"type":"error","error":{"type":"invalid_request_error","message":"messages.1.content.0: Invalid ` + "`signature`" + ` in ` + "`thinking`" + ` block"}}`))}, nil
		}
		contentType := "application/json"
		if tc.stream {
			contentType = "text/event-stream"
		}
		header := http.Header{"Content-Type": []string{contentType}, "X-Request-Id": []string{"req_injected_usage"}}
		return &http.Response{StatusCode: http.StatusOK, Header: header,
			Body: io.NopCloser(&smallChunkReader{r: strings.NewReader(tc.upstreamPayload(tc.stream)), n: 7})}, nil
	}}
	svc := &GatewayService{
		cfg:              cfg,
		httpUpstream:     upstream,
		rateLimitService: &RateLimitService{cfg: cfg},
		deferredService:  &DeferredService{},
		settingService:   NewSettingService(repo, cfg),
	}
	account := &Account{
		ID: 901, Name: "oauth-a", Platform: PlatformAnthropic, Type: AccountTypeOAuth,
		Status: StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{"access_token": "oauth-token"},
	}
	group := &Group{ID: 77, Name: "b2b", Platform: PlatformAnthropic, Status: StatusActive, Hydrated: true, ExcludeInjectedPromptUsage: tc.groupFlag}
	ctx := context.WithValue(context.Background(), ctxkey.Group, group)
	ctx, _ = WithGatewayTokenRequestPricing(ctx)
	if tc.realClaudeCode {
		ctx = SetClaudeCodeClient(ctx, true)
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	c.Request.Header.Set("User-Agent", "third-party-client/1.0")

	body := strings.Replace(tc.requestBody, `"stream":STREAM`, fmt.Sprintf(`"stream":%t`, tc.stream), 1)
	parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(body)), PlatformAnthropic)
	require.NoError(t, err)
	result, err := svc.Forward(ctx, c, account, parsed)
	require.NoError(t, err)
	require.NotNil(t, result)
	outcome.result = result
	outcome.clientBody = rec.Body.String()
	return outcome
}

// clientVisibleUsage returns the final usage a client derives from the
// response: the JSON usage, or message_start usage overlaid by message_delta.
func clientVisibleUsage(t *testing.T, body string, stream bool) injectedUsageCounts {
	t.Helper()
	if !stream {
		u, _ := readInjectedUsageCounts([]byte(body), "usage")
		return u
	}
	var u injectedUsageCounts
	for _, line := range strings.Split(body, "\n") {
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := []byte(strings.TrimPrefix(line, "data: "))
		prefix := "usage"
		if gjson.GetBytes(data, "type").String() == "message_start" {
			prefix = "message.usage"
		}
		counts, present := readInjectedUsageCounts(data, prefix)
		if present.input {
			u.Input = counts.Input
		}
		if present.cacheCreation {
			u.CacheCreation = counts.CacheCreation
		}
		if present.cacheRead {
			u.CacheRead = counts.CacheRead
		}
		if present.creation5m {
			u.Creation5m = counts.Creation5m
		}
		if present.creation1h {
			u.Creation1h = counts.Creation1h
		}
	}
	return u
}

func requireBilledEqualsClientVisible(t *testing.T, outcome injectedUsageForwardOutcome, stream bool) injectedUsageCounts {
	t.Helper()
	visible := clientVisibleUsage(t, outcome.clientBody, stream)
	billed := outcome.result.Usage.billingUsageTokens()
	require.Equal(t, visible.Input, billed.InputTokens, "billed input == client-visible input")
	require.Equal(t, visible.CacheRead, billed.CacheReadTokens, "billed cache read == client-visible")
	require.Equal(t, visible.CacheCreation, billed.CacheCreationTokens, "billed cache creation == client-visible")
	require.Equal(t, visible.Creation5m, billed.CacheCreation5mTokens)
	require.Equal(t, visible.Creation1h, billed.CacheCreation1hTokens)
	require.Equal(t, 42, billed.OutputTokens)
	return visible
}

const injectedUsageThirdPartyRequest = `{"model":"claude-sonnet-4-6","stream":STREAM,"max_tokens":64,"messages":[{"role":"user","content":"hello there"}]}`

func TestForwardInjectedUsageOffset(t *testing.T) {
	for _, stream := range []bool{false, true} {
		name := map[bool]string{false: "nonstream", true: "stream"}[stream]
		payload := func(stream bool) string {
			if stream {
				return injectedUsageStreamPayload(1508, 0, 0)
			}
			return injectedUsageJSONPayload(1508, 0, 0)
		}

		t.Run(name+"/flag off leaves the response byte-identical", func(t *testing.T) {
			out := runInjectedUsageForward(t, injectedUsageForwardCase{stream: stream, requestBody: injectedUsageThirdPartyRequest, upstreamPayload: payload})
			require.Equal(t, payload(stream), out.clientBody)
			require.Equal(t, 1508, out.result.Usage.InputTokens)
			require.Nil(t, out.result.AccountUsage, "no adjustment, no separate account usage")
			require.Contains(t, out.wireBodies[0], "You are Claude Code", "mimic injection ran")
		})

		t.Run(name+"/flag on subtracts the offset from client and billed usage", func(t *testing.T) {
			off := runInjectedUsageForward(t, injectedUsageForwardCase{stream: stream, requestBody: injectedUsageThirdPartyRequest, upstreamPayload: payload})
			on := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, stream: stream, requestBody: injectedUsageThirdPartyRequest, upstreamPayload: payload})
			require.Equal(t, off.wireBodies, on.wireBodies, "the upstream request is never changed")

			visible := requireBilledEqualsClientVisible(t, on, stream)
			require.Equal(t, 1508-injectedUsageTestOffset, visible.Input)
			require.Equal(t, 1508-injectedUsageTestOffset, on.result.Usage.InputTokens)
			require.NotNil(t, on.result.AccountUsage)
			require.Equal(t, 1508, on.result.AccountUsage.InputTokens, "account cost keeps the upstream input")
			// Only the input_tokens numbers differ from the upstream bytes.
			want := strings.ReplaceAll(payload(stream), `"input_tokens":1508`, fmt.Sprintf(`"input_tokens":%d`, 1508-injectedUsageTestOffset))
			require.Equal(t, want, on.clientBody)
		})

		t.Run(name+"/flag on but real Claude Code client: unchanged", func(t *testing.T) {
			out := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, realClaudeCode: true, stream: stream, requestBody: injectedUsageThirdPartyRequest, upstreamPayload: payload})
			require.NotContains(t, out.wireBodies[0], "You are Claude Code", "no injection for real Claude Code")
			require.Equal(t, payload(stream), out.clientBody)
			require.Equal(t, 1508, out.result.Usage.InputTokens)
		})

		t.Run(name+"/flag on but template hash mismatch: unchanged", func(t *testing.T) {
			out := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, storedHash: strings.Repeat("0", 64), stream: stream, requestBody: injectedUsageThirdPartyRequest, upstreamPayload: payload})
			require.Equal(t, payload(stream), out.clientBody)
			require.Equal(t, 1508, out.result.Usage.InputTokens)
		})

		t.Run(name+"/flag on, model without an entry: unchanged", func(t *testing.T) {
			req := strings.Replace(injectedUsageThirdPartyRequest, "claude-sonnet-4-6", "claude-sonnet-4-5", 1)
			out := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, stream: stream, requestBody: req, upstreamPayload: payload})
			require.Equal(t, payload(stream), out.clientBody)
			require.Equal(t, 1508, out.result.Usage.InputTokens)
		})

		t.Run(name+"/flag on, signature rectifier retry gets the same treatment", func(t *testing.T) {
			req := `{"model":"claude-sonnet-4-6","stream":STREAM,"max_tokens":64,"messages":[{"role":"user","content":"hi"},{"role":"assistant","content":[{"type":"thinking","thinking":"t","signature":"bad"},{"type":"text","text":"x"}]},{"role":"user","content":"again"}]}`
			out := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, signatureRetry: true, stream: stream, requestBody: req, upstreamPayload: payload})
			require.Len(t, out.wireBodies, 2, "served by the rectifier retry")
			require.Contains(t, out.wireBodies[1], "You are Claude Code")
			visible := requireBilledEqualsClientVisible(t, out, stream)
			require.Equal(t, 1508-injectedUsageTestOffset, visible.Input)
		})

		t.Run(name+"/client sent no cache_control: cache buckets reported as input", func(t *testing.T) {
			cachePayload := func(stream bool) string {
				if stream {
					return injectedUsageStreamPayload(20, 1600, 0)
				}
				return injectedUsageJSONPayload(20, 1600, 0)
			}
			out := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, stream: stream, requestBody: injectedUsageThirdPartyRequest, upstreamPayload: cachePayload})
			visible := requireBilledEqualsClientVisible(t, out, stream)
			require.Equal(t, injectedUsageCounts{Input: 20 + 1600 - injectedUsageTestOffset}, visible)
		})

		t.Run(name+"/client sent no cache_control, large cache_read: still billed as official input", func(t *testing.T) {
			cachePayload := func(stream bool) string {
				if stream {
					return injectedUsageStreamPayload(20, 100, 9000)
				}
				return injectedUsageJSONPayload(20, 100, 9000)
			}
			out := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, stream: stream, requestBody: injectedUsageThirdPartyRequest, upstreamPayload: cachePayload})
			visible := requireBilledEqualsClientVisible(t, out, stream)
			require.Equal(t, injectedUsageCounts{Input: 20 + 100 + 9000 - injectedUsageTestOffset}, visible)
			// The account served the upstream split; its cost follows that, not the client's.
			require.NotNil(t, out.result.AccountUsage)
			require.Equal(t, 20, out.result.AccountUsage.InputTokens)
			require.Equal(t, 100, out.result.AccountUsage.CacheCreationInputTokens)
			require.Equal(t, 9000, out.result.AccountUsage.CacheReadInputTokens)
			require.Equal(t, out.result.Usage.OutputTokens, out.result.AccountUsage.OutputTokens)
			require.Equal(t, 9000, out.result.accountStatsUsage().CacheReadInputTokens)
		})

		t.Run(name+"/client sent no cache_control, hash mismatch: caches not folded", func(t *testing.T) {
			cachePayload := func(stream bool) string {
				if stream {
					return injectedUsageStreamPayload(20, 100, 9000)
				}
				return injectedUsageJSONPayload(20, 100, 9000)
			}
			out := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, storedHash: strings.Repeat("0", 64), stream: stream, requestBody: injectedUsageThirdPartyRequest, upstreamPayload: cachePayload})
			require.Equal(t, cachePayload(stream), out.clientBody)
			require.Equal(t, 9000, out.result.Usage.CacheReadInputTokens)
		})

		t.Run(name+"/client sent cache_control: offset taken from cache_read", func(t *testing.T) {
			req := `{"model":"claude-sonnet-4-6","stream":STREAM,"max_tokens":64,"messages":[{"role":"user","content":[{"type":"text","text":"hello there","cache_control":{"type":"ephemeral"}}]}]}`
			cachePayload := func(stream bool) string {
				if stream {
					return injectedUsageStreamPayload(20, 100, 5000)
				}
				return injectedUsageJSONPayload(20, 100, 5000)
			}
			out := runInjectedUsageForward(t, injectedUsageForwardCase{groupFlag: true, stream: stream, requestBody: req, upstreamPayload: cachePayload})
			visible := requireBilledEqualsClientVisible(t, out, stream)
			require.Equal(t, injectedUsageCounts{Input: 20, CacheCreation: 100, Creation1h: 100, CacheRead: 5000 - injectedUsageTestOffset}, visible)
		})
	}
}
