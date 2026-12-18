package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
)

// An identity still holding our retired x-stainless defaults moves to the
// current ones on read; one learned from a real client keeps its values.
func TestGetOrCreateFingerprintHealsRetiredStainlessDefaults(t *testing.T) {
	ua := "claude-cli/" + claude.CLICurrentVersion + " (external, cli)"
	retired := &Fingerprint{UserAgent: ua, ClientID: "cid", UpdatedAt: time.Now().Unix(),
		StainlessLang: "js", StainlessOS: "Linux", StainlessArch: "arm64", StainlessRuntime: "node",
		StainlessPackageVersion: "0.94.0", StainlessRuntimeVersion: "v24.3.0"}
	cache := &stubIdentityCache{fingerprint: retired}
	fp, err := NewIdentityService(cache).GetOrCreateFingerprint(context.Background(), 1, headersWithUA("third-party/1.0"))
	require.NoError(t, err)
	require.Equal(t, claude.StainlessPackageVersion, fp.StainlessPackageVersion)
	require.Equal(t, claude.StainlessRuntimeVersion, fp.StainlessRuntimeVersion)
	require.Equal(t, "Linux", fp.StainlessOS, "only the two retired values change")
	require.Equal(t, "cid", fp.ClientID)
	require.Equal(t, 1, cache.setCalls, "healed identity is written back")

	learned := &Fingerprint{UserAgent: ua, ClientID: "cid", UpdatedAt: time.Now().Unix(),
		StainlessOS: "Windows", StainlessArch: "x64", StainlessPackageVersion: "0.128.0", StainlessRuntimeVersion: "v26.3.0"}
	cache = &stubIdentityCache{fingerprint: learned}
	fp, err = NewIdentityService(cache).GetOrCreateFingerprint(context.Background(), 1, headersWithUA("third-party/1.0"))
	require.NoError(t, err)
	require.Equal(t, "v26.3.0", fp.StainlessRuntimeVersion)
	require.Equal(t, "Windows", fp.StainlessOS)
	require.Zero(t, cache.setCalls)
}

const driftTestUserID = `{\"device_id\":\"a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2\",\"account_uuid\":\"\",\"session_id\":\"d87c8e99-1156-4349-a57f-678cb7e87a05\"}`

func buildDriftRequest(t *testing.T, mimic bool, clientHeaders map[string]string, messages string) *http.Request {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	for k, v := range clientHeaders {
		c.Request.Header.Set(k, v)
	}
	account := &Account{ID: 1, Platform: PlatformAnthropic, Type: AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "tok"}, Status: StatusActive, Schedulable: true}
	body := []byte(`{"model":"claude-opus-5-5","max_tokens":64,"stream":true,"metadata":{"user_id":"` + driftTestUserID + `"},"messages":` + messages + `}`)
	svc := &GatewayService{cfg: &config.Config{}}
	req, _, err := svc.buildUpstreamRequest(context.Background(), c, account, body, "tok", "oauth", "claude-opus-5-5", true, mimic)
	require.NoError(t, err)
	return req
}

// Mimic requests carry the headers a real Claude Code main-loop request has.
func TestBuildUpstreamRequestMimicSendsClaudeCodeRequestHeaders(t *testing.T) {
	first := `[{"role":"user","content":"hi"}]`
	req := buildDriftRequest(t, true, map[string]string{"User-Agent": "third-party/1.0"}, first)
	h := req.Header
	require.Equal(t, "main", getHeaderRaw(h, "x-claude-code-request-class"))
	require.Equal(t, "main", getHeaderRaw(h, "x-claude-1p-request-class"))
	require.Equal(t, "[]", getHeaderRaw(h, "x-claude-code-sandy-plover"))
	require.Equal(t, "d87c8e99-1156-4349-a57f-678cb7e87a05", getHeaderRaw(h, "X-Claude-Code-Session-Id"))
	require.Equal(t, "gzip, deflate, br, zstd", getHeaderRaw(h, "Accept-Encoding"))
	require.Empty(t, getHeaderRaw(h, "x-stainless-helper-method"), "Claude Code streams without it")
	require.Equal(t, claude.StainlessPackageVersion, getHeaderRaw(h, "X-Stainless-Package-Version"))
	require.Equal(t, claude.StainlessRuntimeVersion, getHeaderRaw(h, "X-Stainless-Runtime-Version"))

	// The prompt id stays through the tool loop and changes with the next prompt.
	p1 := getHeaderRaw(h, "x-claude-code-prompt-id")
	require.Len(t, p1, 36)
	require.Equal(t, byte('4'), p1[14], "shaped like the CLI's random v4 UUIDs")
	toolLoop := `[{"role":"user","content":"hi"},{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"x","input":{}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}]`
	require.Equal(t, p1, getHeaderRaw(buildDriftRequest(t, true, nil, toolLoop).Header, "x-claude-code-prompt-id"))
	next := `[{"role":"user","content":"hi"},{"role":"assistant","content":"hello"},{"role":"user","content":"again"}]`
	require.NotEqual(t, p1, getHeaderRaw(buildDriftRequest(t, true, nil, next).Header, "x-claude-code-prompt-id"))
}

// A real Claude Code client's own request hints reach upstream; names that
// look like local secrets do not.
func TestBuildUpstreamRequestPassthroughKeepsClaudeCodeRequestHints(t *testing.T) {
	req := buildDriftRequest(t, false, map[string]string{
		"User-Agent":                            "claude-cli/2.1.352 (external, cli)",
		"x-claude-code-request-class":           "main",
		"x-claude-1p-request-class":             "main",
		"x-claude-code-prompt-id":               "7b621ec4-cc80-419d-adaa-637941f61e81",
		"x-claude-code-sandy-plover":            "[]",
		"x-claude-code-agent-id":                "agent-1",
		"X-Claude-Code-Ide-Authorization":       "secret",
		"x-claude-code-tunnel-credential-epoch": "3",
	}, `[{"role":"user","content":"hi"}]`)
	h := req.Header
	require.Equal(t, "main", getHeaderRaw(h, "x-claude-code-request-class"))
	require.Equal(t, "main", getHeaderRaw(h, "x-claude-1p-request-class"))
	require.Equal(t, "7b621ec4-cc80-419d-adaa-637941f61e81", getHeaderRaw(h, "x-claude-code-prompt-id"))
	require.Equal(t, "[]", getHeaderRaw(h, "x-claude-code-sandy-plover"))
	require.Equal(t, "agent-1", getHeaderRaw(h, "x-claude-code-agent-id"))
	require.Empty(t, getHeaderRaw(h, "X-Claude-Code-Ide-Authorization"))
	require.Empty(t, getHeaderRaw(h, "x-claude-code-tunnel-credential-epoch"))
}

// In mimic mode the account's stored machine (x-stainless-*) wins over the
// defaults, so one account reports one machine whichever client uses it.
func TestBuildUpstreamRequestMimicUsesAccountStainlessIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	c.Request.Header.Set("User-Agent", "third-party/1.0")
	cache := &stubIdentityCache{fingerprint: &Fingerprint{
		UserAgent: "claude-cli/" + claude.CLICurrentVersion + " (external, cli)", ClientID: "cid", UpdatedAt: time.Now().Unix(),
		StainlessLang: "js", StainlessOS: "Windows", StainlessArch: "x64", StainlessRuntime: "node",
		StainlessPackageVersion: "0.128.0", StainlessRuntimeVersion: "v26.3.0"}}
	account := &Account{ID: 1, Platform: PlatformAnthropic, Type: AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "tok"}, Status: StatusActive, Schedulable: true}
	body := []byte(`{"model":"claude-opus-5-5","max_tokens":64,"metadata":{"user_id":"` + driftTestUserID + `"},"messages":[{"role":"user","content":"hi"}]}`)
	svc := &GatewayService{cfg: &config.Config{}, identityService: NewIdentityService(cache)}
	req, _, err := svc.buildUpstreamRequest(context.Background(), c, account, body, "tok", "oauth", "claude-opus-5-5", false, true)
	require.NoError(t, err)
	require.Equal(t, "Windows", getHeaderRaw(req.Header, "X-Stainless-OS"))
	require.Equal(t, "x64", getHeaderRaw(req.Header, "X-Stainless-Arch"))
	require.Equal(t, "v26.3.0", getHeaderRaw(req.Header, "X-Stainless-Runtime-Version"))
	require.Contains(t, getHeaderRaw(req.Header, "User-Agent"), "claude-cli/")
}
