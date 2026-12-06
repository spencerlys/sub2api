package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
)

type fingerprintCaptureUpstream struct {
	doCalls        int
	doWithTLSCalls int
	lastProfile    *tlsfingerprint.Profile
	lastHeaders    http.Header
}

func (u *fingerprintCaptureUpstream) okResponse() *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
	}
}

func (u *fingerprintCaptureUpstream) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	u.doCalls++
	if req != nil {
		u.lastHeaders = req.Header.Clone()
	}
	return u.okResponse(), nil
}

func (u *fingerprintCaptureUpstream) DoWithTLS(req *http.Request, _ string, _ int64, _ int, profile *tlsfingerprint.Profile) (*http.Response, error) {
	u.doWithTLSCalls++
	u.lastProfile = profile
	if req != nil {
		u.lastHeaders = req.Header.Clone()
	}
	return u.okResponse(), nil
}

func headerValueCI(h http.Header, name string) string {
	for k, vals := range h {
		if strings.EqualFold(k, name) && len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}

func testTLSServiceForFingerprint() *TLSFingerprintProfileService {
	return &TLSFingerprintProfileService{}
}

func newTestAccountWithTLS(platform, accType string, enabled bool) *Account {
	extra := map[string]any{}
	if enabled {
		extra["enable_tls_fingerprint"] = true
	}
	return &Account{
		ID:          101,
		Platform:    platform,
		Type:        accType,
		Concurrency: 2,
		Extra:       extra,
	}
}

func TestAllConcretePlatformsSupportTLSAndHeaderOverridesExceptBedrock(t *testing.T) {
	concretePlatforms := domain.ConcretePlatformIDs()
	require.Len(t, concretePlatforms, 13)

	accountTypes := []string{
		AccountTypeAPIKey,
		AccountTypeOAuth,
		AccountTypeSetupToken,
		AccountTypeUpstream,
		AccountTypeServiceAccount,
	}

	tlsSvc := testTLSServiceForFingerprint()

	for _, platform := range concretePlatforms {
		for _, accType := range accountTypes {
			acc := newTestAccountWithTLS(platform, accType, true)
			require.True(t, acc.IsHeaderOverrideEligible(), "header override should be eligible for %s/%s", platform, accType)
			if platform == PlatformAntigravity {
				// Antigravity is isolated from the Node.js TLS fingerprint.
				require.False(t, acc.IsTLSFingerprintEnabled(), "TLS must stay off for %s/%s", platform, accType)
				require.Nil(t, tlsSvc.ResolveTLSProfile(acc), "ResolveTLSProfile must be nil for %s/%s", platform, accType)
			} else {
				require.True(t, acc.IsTLSFingerprintEnabled(), "TLS should be enabled for %s/%s", platform, accType)
				require.NotNil(t, tlsSvc.ResolveTLSProfile(acc), "ResolveTLSProfile should return profile for %s/%s", platform, accType)
			}

			disabled := newTestAccountWithTLS(platform, accType, false)
			require.False(t, disabled.IsTLSFingerprintEnabled(), "TLS should be disabled when extra flag is off for %s/%s", platform, accType)
			require.Nil(t, tlsSvc.ResolveTLSProfile(disabled), "ResolveTLSProfile should be nil when disabled for %s/%s", platform, accType)
		}
	}

	bedrock := newTestAccountWithTLS(PlatformAnthropic, AccountTypeBedrock, true)
	require.False(t, bedrock.IsTLSFingerprintEnabled())
	require.Nil(t, tlsSvc.ResolveTLSProfile(bedrock))
	require.False(t, bedrock.IsHeaderOverrideEligible())

	var nilAcc *Account
	require.False(t, nilAcc.IsTLSFingerprintEnabled())
	require.Nil(t, tlsSvc.ResolveTLSProfile(nilAcc))
	require.False(t, nilAcc.IsHeaderOverrideEligible())
}

func TestDoUpstreamWithAccountTLS_Dispatch(t *testing.T) {
	tlsSvc := testTLSServiceForFingerprint()

	for _, platform := range domain.ConcretePlatformIDs() {
		t.Run(platform+"/enabled", func(t *testing.T) {
			up := &fingerprintCaptureUpstream{}
			acc := newTestAccountWithTLS(platform, AccountTypeAPIKey, true)
			req := httptest.NewRequest(http.MethodPost, "https://example.com/v1/test", nil)

			resp, err := doUpstreamWithAccountTLS(up, tlsSvc, req, "", acc, acc.Concurrency)
			require.NoError(t, err)
			_ = resp.Body.Close()

			if platform == PlatformAntigravity {
				require.Equal(t, 0, up.doWithTLSCalls)
				require.Equal(t, 1, up.doCalls)
				require.Nil(t, up.lastProfile)
				return
			}
			require.Equal(t, 1, up.doWithTLSCalls)
			require.Equal(t, 0, up.doCalls)
			require.NotNil(t, up.lastProfile)
		})

		t.Run(platform+"/disabled", func(t *testing.T) {
			up := &fingerprintCaptureUpstream{}
			acc := newTestAccountWithTLS(platform, AccountTypeAPIKey, false)
			req := httptest.NewRequest(http.MethodPost, "https://example.com/v1/test", nil)

			resp, err := doUpstreamWithAccountTLS(up, tlsSvc, req, "", acc, acc.Concurrency)
			require.NoError(t, err)
			_ = resp.Body.Close()

			require.Equal(t, 0, up.doWithTLSCalls)
			require.Equal(t, 1, up.doCalls)
			require.Nil(t, up.lastProfile)
		})
	}

	t.Run("nil tls service falls back to Do", func(t *testing.T) {
		up := &fingerprintCaptureUpstream{}
		acc := newTestAccountWithTLS(PlatformOpenAI, AccountTypeOAuth, true)
		req := httptest.NewRequest(http.MethodPost, "https://example.com/v1/test", nil)

		resp, err := doUpstreamWithAccountTLS(up, nil, req, "", acc, acc.Concurrency)
		require.NoError(t, err)
		_ = resp.Body.Close()

		require.Equal(t, 0, up.doWithTLSCalls)
		require.Equal(t, 1, up.doCalls)
	})
}

func TestGatewayHelpersUseTLSFingerprintAndHeaderOverrides(t *testing.T) {
	tlsSvc := testTLSServiceForFingerprint()

	t.Run("OpenAIGatewayService.doOpenAIHTTPUpstream", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			enabled bool
		}{
			{"tls_enabled", true},
			{"tls_disabled", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				up := &fingerprintCaptureUpstream{}
				svc := &OpenAIGatewayService{httpUpstream: up}
				svc.SetTLSFingerprintProfileService(tlsSvc)
				acc := newTestAccountWithTLS(PlatformOpenAI, AccountTypeOAuth, tc.enabled)
				req := httptest.NewRequest(http.MethodPost, "https://api.openai.com/v1/responses", nil)

				resp, err := svc.doOpenAIHTTPUpstream(req, "", acc)
				require.NoError(t, err)
				_ = resp.Body.Close()

				if tc.enabled {
					require.Equal(t, 1, up.doWithTLSCalls)
					require.Equal(t, 0, up.doCalls)
					require.NotNil(t, up.lastProfile)
				} else {
					require.Equal(t, 0, up.doWithTLSCalls)
					require.Equal(t, 1, up.doCalls)
				}
			})
		}
	})

	t.Run("GeminiMessagesCompatService.doGeminiUpstream", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			enabled bool
		}{
			{"tls_enabled", true},
			{"tls_disabled", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				up := &fingerprintCaptureUpstream{}
				svc := &GeminiMessagesCompatService{httpUpstream: up}
				svc.SetTLSFingerprintProfileService(tlsSvc)
				acc := newTestAccountWithTLS(PlatformGemini, AccountTypeOAuth, tc.enabled)
				acc.Credentials = map[string]any{
					credKeyHeaderOverrideEnabled: true,
					credKeyHeaderOverrides: map[string]any{
						"X-Static-Gemini": "gemini-ok",
						"X-Blocked-Var":   "user-{{user_id}}",
					},
				}
				req := httptest.NewRequest(http.MethodPost, "https://generativelanguage.googleapis.com/v1beta/models", nil)

				resp, err := svc.doGeminiUpstream(req, "", acc)
				require.NoError(t, err)
				_ = resp.Body.Close()

				if tc.enabled {
					require.Equal(t, 1, up.doWithTLSCalls)
					require.Equal(t, 0, up.doCalls)
					require.NotNil(t, up.lastProfile)
				} else {
					require.Equal(t, 0, up.doWithTLSCalls)
					require.Equal(t, 1, up.doCalls)
				}
				require.Equal(t, "gemini-ok", headerValueCI(up.lastHeaders, "X-Static-Gemini"))
				require.Empty(t, headerValueCI(up.lastHeaders, "X-Blocked-Var"))
			})
		}
	})

	t.Run("AntigravityGatewayService.doAntigravityUpstream", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			enabled bool
		}{
			{"tls_enabled", true},
			{"tls_disabled", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				up := &fingerprintCaptureUpstream{}
				svc := &AntigravityGatewayService{httpUpstream: up}
				svc.SetTLSFingerprintProfileService(tlsSvc)
				acc := newTestAccountWithTLS(PlatformAntigravity, AccountTypeOAuth, tc.enabled)
				acc.Credentials = map[string]any{
					credKeyHeaderOverrideEnabled: true,
					credKeyHeaderOverrides: map[string]any{
						"X-Static-AG":   "ag-ok",
						"X-Blocked-Var": "key-{{api_key_id}}",
					},
				}
				req := httptest.NewRequest(http.MethodPost, "https://daily-cloudcode-pa.sandbox.googleapis.com/v1internal", nil)

				resp, err := svc.doAntigravityUpstream(req, "", acc)
				require.NoError(t, err)
				_ = resp.Body.Close()

				// Antigravity never uses the Node.js TLS fingerprint, even when a
				// stale enable_tls_fingerprint=true is still stored on the account.
				require.False(t, acc.IsTLSFingerprintEnabled())
				require.Equal(t, 0, up.doWithTLSCalls)
				require.Equal(t, 1, up.doCalls)
				require.Equal(t, "ag-ok", headerValueCI(up.lastHeaders, "X-Static-AG"))
				require.Empty(t, headerValueCI(up.lastHeaders, "X-Blocked-Var"))
			})
		}
	})

	t.Run("GrokQuotaService.doGrokQuotaUpstream", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			enabled bool
		}{
			{"tls_enabled", true},
			{"tls_disabled", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				up := &fingerprintCaptureUpstream{}
				svc := &GrokQuotaService{httpUpstream: up}
				svc.SetTLSFingerprintProfileService(tlsSvc)
				acc := newTestAccountWithTLS(PlatformGrok, AccountTypeOAuth, tc.enabled)
				req := httptest.NewRequest(http.MethodGet, "https://api.x.ai/v1/api-key", nil)

				resp, err := svc.doGrokQuotaUpstream(req, "", acc, acc.Concurrency)
				require.NoError(t, err)
				_ = resp.Body.Close()

				if tc.enabled {
					require.Equal(t, 1, up.doWithTLSCalls)
					require.Equal(t, 0, up.doCalls)
					require.NotNil(t, up.lastProfile)
				} else {
					require.Equal(t, 0, up.doWithTLSCalls)
					require.Equal(t, 1, up.doCalls)
				}
			})
		}
	})
}

func TestOAuthVariableTemplatesRemainRestrictedToAPIKey(t *testing.T) {
	ctx := WithHeaderOverrideRequestScope(context.Background(), 42, 99, nil)

	oauthPlatforms := []string{PlatformAnthropic, PlatformOpenAI, PlatformGemini, PlatformAntigravity, PlatformGrok}
	for _, platform := range oauthPlatforms {
		acc := &Account{
			Platform: platform,
			Type:     AccountTypeOAuth,
			Credentials: map[string]any{
				credKeyHeaderOverrideEnabled: true,
				credKeyHeaderOverrides: map[string]any{
					"X-Static": "ok",
					"X-Var":    "user-{{user_id}}",
				},
			},
		}
		h := make(http.Header)
		acc.ApplyHeaderOverrides(ctx, h)
		require.Equal(t, "ok", headerValueCI(h, "X-Static"), platform)
		require.Empty(t, headerValueCI(h, "X-Var"), platform)
	}

	apiKeyAcc := &Account{
		Platform: PlatformGemini,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			credKeyHeaderOverrideEnabled: true,
			credKeyHeaderOverrides: map[string]any{
				"X-Static": "ok",
				"X-Var":    "user-{{user_id}}",
			},
		},
	}
	h := make(http.Header)
	apiKeyAcc.ApplyHeaderOverrides(ctx, h)
	require.Equal(t, "ok", headerValueCI(h, "X-Static"))
	require.Equal(t, "user-42", headerValueCI(h, "X-Var"))
}

func TestGeminiModelsGETStripsUserHeaderOverrideScope(t *testing.T) {
	up := &fingerprintCaptureUpstream{}
	tlsSvc := testTLSServiceForFingerprint()
	svc := &GeminiMessagesCompatService{httpUpstream: up}
	svc.SetTLSFingerprintProfileService(tlsSvc)

	acc := newTestAccountWithTLS(PlatformGemini, AccountTypeAPIKey, true)
	acc.Credentials = map[string]any{
		credKeyHeaderOverrideEnabled: true,
		credKeyHeaderOverrides: map[string]any{
			"X-Static": "gemini-models",
			"X-User":   "u-{{user_id}}",
		},
	}

	ctx := WithHeaderOverrideRequestScope(context.Background(), 777, 888, nil)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://generativelanguage.googleapis.com/v1beta/models", nil)
	require.NoError(t, err)

	res, err := svc.doGeminiModelsGET(req, acc)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, 1, up.doWithTLSCalls)
	require.Equal(t, "gemini-models", headerValueCI(up.lastHeaders, "X-Static"))
	require.Empty(t, headerValueCI(up.lastHeaders, "X-User"), "models list request must not leak inbound user_id")
}
