//go:build unit

package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Each rejecting case mirrors a 400 Anthropic actually returned to one of our
// OAuth accounts; the message must match Anthropic's wording.
func TestAnthropicRequestShapeError(t *testing.T) {
	const userMsg = `"messages":[{"role":"user","content":"hi"}]`
	cases := []struct {
		name      string
		model     string
		body      string
		mimic     bool
		finalBeta string
		want      string
	}{
		{"unknown field", "claude-opus-5-5", `{"model":"m","max_tokens":8,"bogus_field":1,` + userMsg + `}`, true, "",
			"bogus_field: Extra inputs are not permitted"},
		{"safeguards field", "claude-opus-5-5", `{"model":"m","max_tokens":8,"safeguards":{},` + userMsg + `}`, true, "",
			"safeguards: Extra inputs are not permitted"},
		{"unknown field from real Claude Code is left to upstream", "claude-opus-5-5", `{"model":"m","max_tokens":8,"bogus_field":1,` + userMsg + `}`, false, "", ""},
		{"CLI-shaped body passes", "claude-opus-5-5",
			`{"model":"claude-opus-5-5","max_tokens":128000,"stream":true,"system":[{"type":"text","text":"x"}],"metadata":{"user_id":"u"},` +
				`"thinking":{"type":"adaptive","display":"omitted"},"output_config":{"effort":"high"},"context_management":{"edits":[{"type":"clear_thinking_20251015","keep":"all"}]},` +
				`"diagnostics":{"previous_message_id":null},"tools":[],` + userMsg + `}`, true, "", ""},
		{"beta-gated fields stay allowed", "claude-opus-5-5", `{"model":"m","max_tokens":8,"fallbacks":"default","speed":"fast","cache_control":{"type":"ephemeral"},` + userMsg + `}`, true, "", ""},
		{"temperature out of range", "claude-sonnet-4-6", `{"model":"m","max_tokens":8,"temperature":1.5,` + userMsg + `}`, true, "", "temperature: range: 0..1"},
		{"temperature not a number", "claude-sonnet-4-6", `{"model":"m","max_tokens":8,"temperature":"hot",` + userMsg + `}`, true, "", "temperature: Input should be a valid number"},
		{"temperature on opus 5", "claude-opus-5", `{"model":"m","max_tokens":8,"temperature":0.7,` + userMsg + `}`, true, "", "`temperature` is deprecated for this model."},
		{"temperature on opus 5.5", "claude-opus-5-5", `{"model":"m","max_tokens":8,"temperature":0.2,` + userMsg + `}`, false, "", "`temperature` is deprecated for this model."},
		{"default temperature on opus 5 is accepted", "claude-opus-5", `{"model":"m","max_tokens":8,"temperature":1,` + userMsg + `}`, true, "", ""},
		{"temperature on sonnet 4.6 is accepted", "claude-sonnet-4-6", `{"model":"m","max_tokens":8,"temperature":0.3,` + userMsg + `}`, true, "", ""},
		{"top_k on opus 4.8", "claude-opus-4-8-20260101", `{"model":"m","max_tokens":8,"top_k":5,` + userMsg + `}`, true, "", "`top_k` is deprecated for this model."},
		{"invalid speed", "claude-opus-5-5", `{"model":"m","max_tokens":8,"speed":"bogus",` + userMsg + `}`, false, "", "speed: Input should be 'fast' or 'standard', got 'bogus'"},
		{"display updates without its beta", "claude-opus-5-5", `{"model":"m","max_tokens":8,"thinking":{"type":"adaptive","display":"updates"},` + userMsg + `}`, true, "",
			"thinking.adaptive.display: Input should be 'summarized', 'omitted'"},
		{"display updates with its beta", "claude-opus-5-5", `{"model":"m","max_tokens":8,"thinking":{"type":"adaptive","display":"updates"},` + userMsg + `}`, true, "oauth-2025-04-20,thinking-display-updates-2026-08-18", ""},
		{"display updates from real Claude Code", "claude-opus-5-5", `{"model":"m","max_tokens":8,"thinking":{"type":"adaptive","display":"updates"},` + userMsg + `}`, false, "", ""},
		{"compact edit without its beta", "claude-opus-5-5", `{"model":"m","max_tokens":8,"context_management":{"edits":[{"type":"compact_20260112"}]},` + userMsg + `}`, true, "",
			"context_management.edits.0: Input tag 'compact_20260112' found using 'type' does not match any of the expected tags: 'clear_thinking_20251015', 'clear_tool_uses_20250919'"},
		{"compact edit with its beta", "claude-opus-5-5", `{"model":"m","max_tokens":8,"context_management":{"edits":[{"type":"compact_20260112"}]},` + userMsg + `}`, true, "compact-2026-01-12", ""},
		{"max_tokens over the cap", "claude-opus-5", `{"model":"m","max_tokens":131072,` + userMsg + `}`, true, "",
			"max_tokens: 131072 > 128000, which is the maximum allowed number of output tokens for claude-opus-5"},
		{"max_tokens at the cap", "claude-opus-5", `{"model":"m","max_tokens":128000,` + userMsg + `}`, true, "", ""},
		{"max_tokens on a model with unknown cap", "claude-haiku-4-5-20251001", `{"model":"m","max_tokens":200000,` + userMsg + `}`, true, "", ""},
		{"assistant prefill", "claude-opus-5-5", `{"model":"m","max_tokens":8,"messages":[{"role":"user","content":"hi"},{"role":"assistant","content":[{"type":"text","text":"{"}]}]}`, false, "",
			"This model does not support assistant message prefill. The conversation must end with a user message."},
		{"assistant prefill as a string", "claude-sonnet-4-6", `{"model":"m","max_tokens":8,"messages":[{"role":"user","content":"hi"},{"role":"assistant","content":"Sure"}]}`, true, "",
			"This model does not support assistant message prefill. The conversation must end with a user message."},
		{"pause_turn continuation is not prefill", "claude-opus-5-5", `{"model":"m","max_tokens":8,"messages":[{"role":"user","content":"hi"},{"role":"assistant","content":[{"type":"server_tool_use","id":"s","name":"web_search","input":{}}]}]}`, true, "", ""},
		{"prefill on haiku 4.5 is accepted", "claude-haiku-4-5-20251001", `{"model":"m","max_tokens":8,"messages":[{"role":"user","content":"hi"},{"role":"assistant","content":"Sure"}]}`, true, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, anthropicRequestShapeError([]byte(tc.body), tc.model, tc.mimic, tc.finalBeta))
		})
	}
}

func forwardShapeGuardRequest(t *testing.T, userAgent, body string) (*httptest.ResponseRecorder, int, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	account := &Account{
		ID: 7, Platform: PlatformAnthropic, Type: AccountTypeOAuth,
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
			StatusCode: http.StatusBadRequest,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"type":"error","error":{"type":"invalid_request_error","message":"upstream"}}`)),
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
	c.Request.Header.Set("User-Agent", userAgent)
	parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(body)), PlatformAnthropic)
	require.NoError(t, err)
	_, err = svc.Forward(context.Background(), c, account, parsed)
	return rec, calls, err
}

func TestForwardAnswersKnownInvalidRequestWithoutUpstream(t *testing.T) {
	_, calls, err := forwardShapeGuardRequest(t, "python-urllib/3.12",
		`{"model":"claude-opus-5-5","max_tokens":32,"bogus_field":true,"messages":[{"role":"user","content":"hi"}]}`)
	var known *KnownInvalidRequestError
	require.True(t, errors.As(err, &known), "err=%v", err)
	require.Equal(t, "bogus_field: Extra inputs are not permitted", known.Message)
	require.Zero(t, calls, "the account must not send a request Anthropic rejects")
}

func TestForwardSendsValidThirdPartyRequestUpstream(t *testing.T) {
	_, calls, err := forwardShapeGuardRequest(t, "python-urllib/3.12",
		`{"model":"claude-opus-5-5","max_tokens":32,"messages":[{"role":"user","content":"hi"}]}`)
	var known *KnownInvalidRequestError
	require.False(t, errors.As(err, &known), "err=%v", err)
	require.Equal(t, 1, calls)
}

func TestForwardLeavesRealClaudeCodeFieldsToUpstream(t *testing.T) {
	userID := `{\"device_id\":\"d1\",\"account_uuid\":\"\",\"session_id\":\"11111111-2222-4333-8444-555555555555\"}`
	_, calls, err := forwardShapeGuardRequest(t, "claude-cli/2.1.352 (external, cli)",
		`{"model":"claude-opus-5-5","max_tokens":32,"new_cli_field":{},"metadata":{"user_id":"`+userID+`"},"messages":[{"role":"user","content":"hi"}]}`)
	var known *KnownInvalidRequestError
	require.False(t, errors.As(err, &known), "err=%v", err)
	require.Equal(t, 1, calls)
}
