package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// Upstream 400 exactly as Anthropic returns it for a tampered signature.
const strictSigUpstream400 = `{"type":"error","error":{"type":"invalid_request_error","message":"messages.1.content.0: Invalid ` + "`signature`" + ` in ` + "`thinking`" + ` block"},"request_id":"req_strict_sig"}`

type strictSigUpstream struct {
	t      *testing.T
	bodies [][]byte
	// respond returns the response for the n-th call (1-based) given the wire body.
	respond func(n int, body []byte) *http.Response
}

func (u *strictSigUpstream) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	return u.DoWithTLS(req, "", 0, 0, nil)
}

func (u *strictSigUpstream) DoWithTLS(req *http.Request, _ string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	require.NoError(u.t, err)
	_ = req.Body.Close()
	u.bodies = append(u.bodies, body)
	return u.respond(len(u.bodies), body), nil
}

type strictSigSettingRepo struct {
	SettingRepository
	values map[string]string
}

func (r *strictSigSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := r.values[key]; ok {
		return v, nil
	}
	return "", ErrSettingNotFound
}

func (r *strictSigSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *strictSigSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(r.values))
	for k, v := range r.values {
		out[k] = v
	}
	return out, nil
}

type strictSigAccountRepo struct {
	AccountRepository
}

func strictSigJSONResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}, "X-Request-Id": []string{"req_strict_sig"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func strictSigSSEResponse(events ...string) *http.Response {
	var b strings.Builder
	for _, ev := range events {
		name := gjson.Get(ev, "type").String()
		fmt.Fprintf(&b, "event: %s\ndata: %s\n\n", name, ev)
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader(b.String())),
	}
}

const strictSigOKResponse = `{"id":"msg_ok","type":"message","role":"assistant","model":"claude-sonnet-4-6","content":[{"type":"text","text":"done"}],"stop_reason":"end_turn","usage":{"input_tokens":5,"output_tokens":3}}`

func newStrictSigService(t *testing.T, upstream HTTPUpstream, store ThinkingSignatureStore) (*GatewayService, *ThinkingSignatureRegistry) {
	t.Helper()
	cfg := &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}
	svc := &GatewayService{
		cfg:              cfg,
		httpUpstream:     upstream,
		settingService:   NewSettingService(&strictSigSettingRepo{values: map[string]string{}}, cfg),
		rateLimitService: &RateLimitService{cfg: cfg, accountRepo: &strictSigAccountRepo{}},
		deferredService:  &DeferredService{},
	}
	var reg *ThinkingSignatureRegistry
	if store != nil {
		reg = newThinkingSignatureRegistry(store, nil)
		reg.start()
		t.Cleanup(reg.Stop)
	}
	svc.SetThinkingSignatureRegistry(reg)
	return svc, reg
}

func strictSigAccount() *Account {
	return &Account{
		ID: 9101, Name: "strict-sig", Platform: PlatformAnthropic, Type: AccountTypeOAuth,
		Status: StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{"access_token": "test-token"},
	}
}

func strictSigRequestBody(signature string, stream bool) []byte {
	return []byte(fmt.Sprintf(`{"model":"claude-sonnet-4-6","stream":%t,"max_tokens":2048,"thinking":{"type":"enabled","budget_tokens":1024},"messages":[
		{"role":"user","content":"first question"},
		{"role":"assistant","content":[{"type":"thinking","thinking":"earlier reasoning","signature":%q},{"type":"text","text":"earlier answer"}]},
		{"role":"user","content":"follow up"}
	]}`, stream, signature))
}

func strictSigForward(t *testing.T, svc *GatewayService, group *Group, body []byte) (*httptest.ResponseRecorder, *ForwardResult, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	parsed, err := ParseGatewayRequest(NewRequestBodyRef(body), PlatformAnthropic)
	require.NoError(t, err)
	ctx := context.Background()
	if group != nil {
		ctx = context.WithValue(ctx, ctxkey.Group, group)
	}
	result, err := svc.Forward(ctx, c, strictSigAccount(), parsed)
	return rec, result, err
}

// sentSignatures returns the thinking signatures in an upstream wire body.
func sentSignatures(body []byte) []string {
	return ExtractRequestThinkingSignatures(body)
}

func TestForward_StrictGroupUnknownSignatureReturnsUpstream400(t *testing.T) {
	for _, tc := range []struct{ stream, failoverOn400 bool }{{false, false}, {true, false}, {false, true}} {
		stream := tc.stream
		t.Run(fmt.Sprintf("stream=%t/failover_on_400=%t", tc.stream, tc.failoverOn400), func(t *testing.T) {
			store := newMemThinkingSignatureStore()
			store.add("some-other-signature-we-issued")
			upstream := &strictSigUpstream{t: t, respond: func(n int, _ []byte) *http.Response {
				if n == 1 {
					return strictSigJSONResponse(http.StatusBadRequest, strictSigUpstream400)
				}
				return strictSigJSONResponse(http.StatusOK, strictSigOKResponse)
			}}
			svc, _ := newStrictSigService(t, upstream, store)
			// With FailoverOn400 a signature 400 would otherwise switch accounts instead of reaching the client.
			svc.cfg.Gateway.FailoverOn400 = tc.failoverOn400

			forged := "EqQBCkYIBxgCKkB-forged-signature-bytes"
			rec, result, err := strictSigForward(t, svc, &Group{ID: 1, StrictThinkingSignatures: true}, strictSigRequestBody(forged, stream))

			require.Error(t, err)
			require.Nil(t, result)
			require.Len(t, upstream.bodies, 1, "no rectifier retry for an unknown signature")
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Equal(t, strictSigUpstream400, rec.Body.String(), "the client receives the upstream 400 body unchanged")
			require.Equal(t, []string{forged}, sentSignatures(upstream.bodies[0]), "the request sent upstream keeps the signature")
			require.Equal(t, 1, store.lookupCalls)
		})
	}
}

func TestForward_StrictGroupIssuedSignatureIsRectified(t *testing.T) {
	cases := []struct {
		name          string
		issueStream   bool
		issueResponse func() *http.Response
		issued        string
	}{
		{
			name:        "issued by non-streaming response",
			issueStream: false,
			issued:      "EqQBnonstream-issued-signature",
			issueResponse: func() *http.Response {
				return strictSigJSONResponse(http.StatusOK, `{"id":"msg_issue","type":"message","role":"assistant","model":"claude-sonnet-4-6","content":[{"type":"thinking","thinking":"reasoning","signature":"EqQBnonstream-issued-signature"},{"type":"text","text":"answer"}],"stop_reason":"end_turn","usage":{"input_tokens":5,"output_tokens":3}}`)
			},
		},
		{
			name:        "issued by streaming response with split signature_delta",
			issueStream: true,
			issued:      "EqQBstream-part-one/stream-part-two",
			issueResponse: func() *http.Response {
				return strictSigSSEResponse(
					`{"type":"message_start","message":{"id":"msg_issue","type":"message","role":"assistant","model":"claude-sonnet-4-6","content":[],"usage":{"input_tokens":5}}}`,
					`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`,
					`{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"reasoning"}}`,
					`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"EqQBstream-part-one/"}}`,
					`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"stream-part-two"}}`,
					`{"type":"content_block_stop","index":0}`,
					`{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`,
					`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"answer"}}`,
					`{"type":"content_block_stop","index":1}`,
					`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":3}}`,
					`{"type":"message_stop"}`,
				)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newMemThinkingSignatureStore()
			strictGroup := &Group{ID: 1, StrictThinkingSignatures: true}

			// Turn 1: the gateway returns a thinking block; its signature gets recorded.
			issuing := &strictSigUpstream{t: t, respond: func(int, []byte) *http.Response { return tc.issueResponse() }}
			svc, reg := newStrictSigService(t, issuing, store)
			first := []byte(fmt.Sprintf(`{"model":"claude-sonnet-4-6","stream":%t,"max_tokens":2048,"thinking":{"type":"enabled","budget_tokens":1024},"messages":[{"role":"user","content":"first question"}]}`, tc.issueStream))
			rec, _, err := strictSigForward(t, svc, strictGroup, first)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, rec.Code)
			reg.Stop() // flush the async writer
			require.True(t, store.has(tc.issued), "signature returned to the client must be recorded")

			// Turn 2: the conversation lands on an account that rejects the signature.
			var retryBody []byte
			upstream := &strictSigUpstream{t: t, respond: func(n int, body []byte) *http.Response {
				if n == 1 {
					return strictSigJSONResponse(http.StatusBadRequest, strictSigUpstream400)
				}
				retryBody = body
				return strictSigJSONResponse(http.StatusOK, strictSigOKResponse)
			}}
			svc.httpUpstream = upstream
			rec, result, err := strictSigForward(t, svc, strictGroup, strictSigRequestBody(tc.issued, false))

			require.NoError(t, err)
			require.NotNil(t, result)
			require.Len(t, upstream.bodies, 2, "rectifier retries once for a signature we issued")
			require.Equal(t, http.StatusOK, rec.Code)
			require.Contains(t, rec.Body.String(), "done")
			require.Equal(t, []string{tc.issued}, sentSignatures(upstream.bodies[0]))
			require.Empty(t, sentSignatures(retryBody), "retry is the usual rectified body (thinking turned into text)")
		})
	}
}

func TestForward_StrictGroupFailsOpenWhenRegistryErrors(t *testing.T) {
	store := newMemThinkingSignatureStore()
	store.lookupErr = errors.New("redis: connection refused")
	upstream := &strictSigUpstream{t: t, respond: func(n int, _ []byte) *http.Response {
		if n == 1 {
			return strictSigJSONResponse(http.StatusBadRequest, strictSigUpstream400)
		}
		return strictSigJSONResponse(http.StatusOK, strictSigOKResponse)
	}}
	svc, _ := newStrictSigService(t, upstream, store)

	rec, _, err := strictSigForward(t, svc, &Group{ID: 1, StrictThinkingSignatures: true}, strictSigRequestBody("unknown-sig", false))
	require.NoError(t, err)
	require.Len(t, upstream.bodies, 2)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestForward_NonStrictGroupKeepsRectifyingAndRequestShapeUnchanged(t *testing.T) {
	run := func(t *testing.T, group *Group) (*strictSigUpstream, *memThinkingSignatureStore, *httptest.ResponseRecorder) {
		store := newMemThinkingSignatureStore()
		upstream := &strictSigUpstream{t: t, respond: func(n int, _ []byte) *http.Response {
			if n == 1 {
				return strictSigJSONResponse(http.StatusBadRequest, strictSigUpstream400)
			}
			return strictSigJSONResponse(http.StatusOK, strictSigOKResponse)
		}}
		svc, _ := newStrictSigService(t, upstream, store)
		rec, _, err := strictSigForward(t, svc, group, strictSigRequestBody("unknown-sig", false))
		require.NoError(t, err)
		return upstream, store, rec
	}

	offUpstream, offStore, offRec := run(t, &Group{ID: 1, StrictThinkingSignatures: false})
	require.Len(t, offUpstream.bodies, 2, "strict off: rectifier retries exactly as before")
	require.Equal(t, http.StatusOK, offRec.Code)
	require.Zero(t, offStore.lookupCalls, "strict off: no registry lookup")

	noGroupUpstream, _, noGroupRec := run(t, nil)
	require.Len(t, noGroupUpstream.bodies, 2)
	require.Equal(t, http.StatusOK, noGroupRec.Code)

	// Strict mode must not change what Anthropic sees on the first attempt.
	store := newMemThinkingSignatureStore()
	strictUpstream := &strictSigUpstream{t: t, respond: func(int, []byte) *http.Response {
		return strictSigJSONResponse(http.StatusBadRequest, strictSigUpstream400)
	}}
	svc, _ := newStrictSigService(t, strictUpstream, store)
	_, _, _ = strictSigForward(t, svc, &Group{ID: 1, StrictThinkingSignatures: true}, strictSigRequestBody("unknown-sig", false))
	require.Len(t, strictUpstream.bodies, 1)
	require.Equal(t, string(offUpstream.bodies[0]), string(strictUpstream.bodies[0]))
}

func TestForward_RecordsSignaturesOnlyForAnthropicClaude(t *testing.T) {
	store := newMemThinkingSignatureStore()
	svc, _ := newStrictSigService(t, nil, store)

	nonAnthropic := &Account{ID: 1, Platform: PlatformOpenAI}
	require.Nil(t, svc.newThinkingSignatureRecorder(nonAnthropic, "claude-sonnet-4-6"))
	require.Nil(t, svc.newThinkingSignatureRecorder(strictSigAccount(), "deepseek-v4-pro"))
	require.NotNil(t, svc.newThinkingSignatureRecorder(strictSigAccount(), "claude-sonnet-4-6"))

	svc.recordResponseThinkingSignatures(strictSigAccount(), "glm-5", []byte(`{"content":[{"type":"thinking","thinking":"x","signature":"glm-sig"}]}`))
	svc.thinkingSignatureRegistry.Stop()
	require.False(t, store.has("glm-sig"))

	var noRegistry GatewayService
	require.Nil(t, noRegistry.newThinkingSignatureRecorder(strictSigAccount(), "claude-sonnet-4-6"))
}
