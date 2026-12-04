package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateAccountAppliesOptimalDefaultsAcrossPlatforms(t *testing.T) {
	t.Run("Anthropic OAuth gets full anti-ban defaults when omitted", func(t *testing.T) {
		repo := &upstreamBillingProbeAccountRepo{}
		svc := &adminServiceImpl{accountRepo: repo}

		created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "claude-oauth",
			Platform:             PlatformAnthropic,
			Type:                 AccountTypeOAuth,
			Credentials:          map[string]any{"access_token": "tok"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 5, created.Concurrency)
		require.Equal(t, 1, created.Priority)
		require.True(t, created.AutoPauseOnExpired)
		require.Equal(t, true, created.Extra["enable_tls_fingerprint"])
		require.Equal(t, true, created.Extra["session_id_masking_enabled"])
		require.Equal(t, 5, created.Extra["max_sessions"])
		require.Equal(t, 10, created.Extra["session_idle_timeout_minutes"])
		require.Equal(t, 50, created.Extra["base_rpm"])
		require.Equal(t, "tiered", created.Extra["rpm_strategy"])
		require.Equal(t, 10, created.Extra["rpm_sticky_buffer"])
		require.Equal(t, true, created.Credentials["intercept_warmup_requests"])
	})

	t.Run("Anthropic OAuth respects explicit opt-outs", func(t *testing.T) {
		repo := &upstreamBillingProbeAccountRepo{}
		svc := &adminServiceImpl{accountRepo: repo}

		created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "claude-oauth-optout",
			Platform:             PlatformAnthropic,
			Type:                 AccountTypeOAuth,
			Concurrency:          3,
			Priority:             50,
			Credentials:          map[string]any{"access_token": "tok", "intercept_warmup_requests": false},
			Extra:                map[string]any{"enable_tls_fingerprint": false, "session_id_masking_enabled": false, "max_sessions": 0, "base_rpm": 0},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 3, created.Concurrency)
		require.Equal(t, 50, created.Priority)
		require.Equal(t, false, created.Extra["enable_tls_fingerprint"])
		require.Equal(t, false, created.Extra["session_id_masking_enabled"])
		require.NotContains(t, created.Extra, "max_sessions")
		require.NotContains(t, created.Extra, "base_rpm")
		require.Equal(t, false, created.Credentials["intercept_warmup_requests"])
	})

	t.Run("Bedrock stays excluded from TLS fingerprint and defaults to concurrency 10", func(t *testing.T) {
		repo := &upstreamBillingProbeAccountRepo{}
		svc := &adminServiceImpl{accountRepo: repo}

		created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "bedrock-acc",
			Platform:             PlatformAnthropic,
			Type:                 AccountTypeBedrock,
			Credentials:          map[string]any{"aws_region": "us-east-1"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 10, created.Concurrency)
		require.Equal(t, 1, created.Priority)
		require.NotContains(t, created.Extra, "enable_tls_fingerprint")
	})

	t.Run("OpenAI, Grok, Antigravity, and CN API Key accounts get optimal defaults", func(t *testing.T) {
		repo := &upstreamBillingProbeAccountRepo{}
		svc := &adminServiceImpl{accountRepo: repo}

		grokAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "grok-oauth",
			Platform:             PlatformGrok,
			Type:                 AccountTypeOAuth,
			Credentials:          map[string]any{"access_token": "tok"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 1, grokAcc.Concurrency)
		require.Equal(t, true, grokAcc.Extra["enable_tls_fingerprint"])

		agAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "ag-oauth",
			Platform:             PlatformAntigravity,
			Type:                 AccountTypeOAuth,
			Credentials:          map[string]any{"access_token": "tok"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 5, agAcc.Concurrency)
		require.Equal(t, true, agAcc.Extra["enable_tls_fingerprint"])
		require.Equal(t, true, agAcc.Credentials["intercept_warmup_requests"])

		kimiAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "kimi-apikey",
			Platform:             "kimi",
			Type:                 AccountTypeAPIKey,
			Credentials:          map[string]any{"api_key": "sk-kimi"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 10, kimiAcc.Concurrency)
		require.Equal(t, true, kimiAcc.Extra["enable_tls_fingerprint"])
	})
}
