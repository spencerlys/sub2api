package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateAccountAppliesOptimalDefaultsAcrossPlatforms(t *testing.T) {
	t.Run("Anthropic OAuth and setup-token start on the Pro tier when fields are omitted", func(t *testing.T) {
		for _, accountType := range []string{AccountTypeOAuth, AccountTypeSetupToken} {
			repo := &upstreamBillingProbeAccountRepo{}
			svc := &adminServiceImpl{accountRepo: repo}

			created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
				Name:                 "claude-" + accountType,
				Platform:             PlatformAnthropic,
				Type:                 accountType,
				Credentials:          map[string]any{"access_token": "tok"},
				SkipDefaultGroupBind: true,
			})
			require.NoError(t, err, accountType)
			require.Equal(t, 2, created.Priority, accountType)
			require.Equal(t, 2, created.Concurrency, accountType)
			require.NotNil(t, created.LoadFactor, accountType)
			require.Equal(t, 3, *created.LoadFactor, accountType)
			require.True(t, created.AutoPauseOnExpired)
			require.Equal(t, true, created.Extra["enable_tls_fingerprint"])
			require.Equal(t, true, created.Extra["session_id_masking_enabled"])
			require.Equal(t, 2, created.Extra["max_sessions"])
			require.Equal(t, 10, created.Extra["session_idle_timeout_minutes"])
			require.Equal(t, 25, created.Extra["base_rpm"])
			require.Equal(t, "tiered", created.Extra["rpm_strategy"])
			require.Equal(t, 5, created.Extra["rpm_sticky_buffer"])
			require.Equal(t, 10, created.Extra["window_cost_limit"])
			require.Equal(t, 3, created.Extra["window_cost_sticky_reserve"])
			require.Equal(t, true, created.Credentials["intercept_warmup_requests"])
			// The scheduler reads the same values back.
			require.Equal(t, 2, created.GetMaxSessions())
			require.Equal(t, 25, created.GetBaseRPM())
			require.Equal(t, 10.0, created.GetWindowCostLimit())
			require.Equal(t, 3.0, created.GetWindowCostStickyReserve())
		}
	})

	t.Run("Anthropic OAuth keeps explicit values from the caller", func(t *testing.T) {
		repo := &upstreamBillingProbeAccountRepo{}
		svc := &adminServiceImpl{accountRepo: repo}
		loadFactor := 8

		// Max 5x values sent explicitly, as JSON numbers arrive (float64).
		created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:        "claude-max5",
			Platform:    PlatformAnthropic,
			Type:        AccountTypeOAuth,
			Concurrency: 5,
			Priority:    1,
			LoadFactor:  &loadFactor,
			Credentials: map[string]any{"access_token": "tok"},
			Extra: map[string]any{
				"max_sessions":                 float64(5),
				"session_idle_timeout_minutes": float64(15),
				"base_rpm":                     float64(50),
				"rpm_strategy":                 "sticky_exempt",
				"rpm_sticky_buffer":            float64(10),
				"window_cost_limit":            float64(45),
				"window_cost_sticky_reserve":   float64(10),
			},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 1, created.Priority)
		require.Equal(t, 5, created.Concurrency)
		require.NotNil(t, created.LoadFactor)
		require.Equal(t, 8, *created.LoadFactor)
		require.Equal(t, float64(5), created.Extra["max_sessions"])
		require.Equal(t, float64(15), created.Extra["session_idle_timeout_minutes"])
		require.Equal(t, float64(50), created.Extra["base_rpm"])
		require.Equal(t, "sticky_exempt", created.Extra["rpm_strategy"])
		require.Equal(t, float64(10), created.Extra["rpm_sticky_buffer"])
		require.Equal(t, float64(45), created.Extra["window_cost_limit"])
		require.Equal(t, float64(10), created.Extra["window_cost_sticky_reserve"])
	})

	t.Run("Anthropic OAuth fills only the fields left out", func(t *testing.T) {
		repo := &upstreamBillingProbeAccountRepo{}
		svc := &adminServiceImpl{accountRepo: repo}

		created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "claude-partial",
			Platform:             PlatformAnthropic,
			Type:                 AccountTypeSetupToken,
			Concurrency:          4,
			Credentials:          map[string]any{"access_token": "tok"},
			Extra:                map[string]any{"base_rpm": float64(40), "window_cost_limit": float64(20)},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 4, created.Concurrency)
		// An explicit concurrency without a load factor keeps falling back to concurrency.
		require.Nil(t, created.LoadFactor)
		require.Equal(t, 2, created.Priority)
		require.Equal(t, 2, created.Extra["max_sessions"])
		require.Equal(t, float64(40), created.Extra["base_rpm"])
		require.NotContains(t, created.Extra, "rpm_sticky_buffer")
		require.Equal(t, float64(20), created.Extra["window_cost_limit"])
		require.NotContains(t, created.Extra, "window_cost_sticky_reserve")
	})

	t.Run("Anthropic OAuth respects explicit opt-outs", func(t *testing.T) {
		repo := &upstreamBillingProbeAccountRepo{}
		svc := &adminServiceImpl{accountRepo: repo}

		created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:        "claude-oauth-optout",
			Platform:    PlatformAnthropic,
			Type:        AccountTypeOAuth,
			Concurrency: 3,
			Priority:    50,
			Credentials: map[string]any{"access_token": "tok", "intercept_warmup_requests": false},
			Extra: map[string]any{
				"enable_tls_fingerprint": false, "session_id_masking_enabled": false,
				"max_sessions": 0, "base_rpm": 0, "window_cost_limit": float64(0),
			},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 3, created.Concurrency)
		require.Nil(t, created.LoadFactor)
		require.Equal(t, 50, created.Priority)
		require.Equal(t, false, created.Extra["enable_tls_fingerprint"])
		require.Equal(t, false, created.Extra["session_id_masking_enabled"])
		require.NotContains(t, created.Extra, "max_sessions")
		require.NotContains(t, created.Extra, "base_rpm")
		require.NotContains(t, created.Extra, "window_cost_limit")
		require.NotContains(t, created.Extra, "window_cost_sticky_reserve")
		require.Zero(t, created.GetWindowCostLimit())
		require.Equal(t, false, created.Credentials["intercept_warmup_requests"])
	})

	t.Run("Other Anthropic types and OpenAI OAuth keep their defaults and get no 5h cap", func(t *testing.T) {
		repo := &upstreamBillingProbeAccountRepo{}
		svc := &adminServiceImpl{accountRepo: repo}

		apiKeyAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "claude-console",
			Platform:             PlatformAnthropic,
			Type:                 AccountTypeAPIKey,
			Credentials:          map[string]any{"api_key": "sk-ant-test"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 30, apiKeyAcc.Concurrency)
		require.Equal(t, 60, *apiKeyAcc.LoadFactor)
		require.Equal(t, 2, apiKeyAcc.Priority)
		for _, key := range []string{"max_sessions", "base_rpm", "window_cost_limit"} {
			require.NotContains(t, apiKeyAcc.Extra, key)
		}

		openAIAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "openai-oauth",
			Platform:             PlatformOpenAI,
			Type:                 AccountTypeOAuth,
			Credentials:          map[string]any{"access_token": "tok"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 8, openAIAcc.Concurrency)
		require.Equal(t, 15, *openAIAcc.LoadFactor)
		require.Equal(t, 1, openAIAcc.Priority)
		for _, key := range []string{"max_sessions", "base_rpm", "window_cost_limit"} {
			require.NotContains(t, openAIAcc.Extra, key)
		}
	})

	t.Run("Bedrock stays excluded from TLS fingerprint and defaults to Tier-2 overflow", func(t *testing.T) {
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
		require.Equal(t, 30, created.Concurrency)
		require.NotNil(t, created.LoadFactor)
		require.Equal(t, 60, *created.LoadFactor)
		require.Equal(t, 2, created.Priority)
		require.NotContains(t, created.Extra, "enable_tls_fingerprint")
	})

	t.Run("OpenAI, Grok, Antigravity, OpenCode, and CN accounts get Tier-1 subscription vs Tier-2 overflow defaults", func(t *testing.T) {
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
		require.Nil(t, grokAcc.LoadFactor)
		require.Equal(t, 1, grokAcc.Priority)
		require.Equal(t, true, grokAcc.Extra["enable_tls_fingerprint"])

		agAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "ag-oauth",
			Platform:             PlatformAntigravity,
			Type:                 AccountTypeOAuth,
			Credentials:          map[string]any{"access_token": "tok"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		// Antigravity is isolated from the Anthropic Max 20x defaults: warm-up
		// concurrency and no TLS fingerprint (its real client is not Node.js).
		require.Equal(t, 1, agAcc.Concurrency)
		require.NotNil(t, agAcc.LoadFactor)
		require.Equal(t, 1, *agAcc.LoadFactor)
		require.Equal(t, 1, agAcc.Priority)
		_, hasTLS := agAcc.Extra["enable_tls_fingerprint"]
		require.False(t, hasTLS)
		require.False(t, agAcc.IsTLSFingerprintEnabled())
		require.Equal(t, true, agAcc.Credentials["intercept_warmup_requests"])

		kimiCodingAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "kimi-coding",
			Platform:             "kimi",
			Type:                 AccountTypeAPIKey,
			Credentials:          map[string]any{"api_key": "sk-kimi-coding", "account_mode": "coding"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 8, kimiCodingAcc.Concurrency)
		require.NotNil(t, kimiCodingAcc.LoadFactor)
		require.Equal(t, 15, *kimiCodingAcc.LoadFactor)
		require.Equal(t, 1, kimiCodingAcc.Priority)
		require.Equal(t, true, kimiCodingAcc.Extra["enable_tls_fingerprint"])

		kimiPaygAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "kimi-payg",
			Platform:             "kimi",
			Type:                 AccountTypeAPIKey,
			Credentials:          map[string]any{"api_key": "sk-kimi-payg", "account_mode": "payg"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 30, kimiPaygAcc.Concurrency)
		require.NotNil(t, kimiPaygAcc.LoadFactor)
		require.Equal(t, 60, *kimiPaygAcc.LoadFactor)
		require.Equal(t, 2, kimiPaygAcc.Priority)
		require.Equal(t, true, kimiPaygAcc.Extra["enable_tls_fingerprint"])

		openCodeGoAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "opencode-go",
			Platform:             PlatformOpenCodeGo,
			Type:                 AccountTypeAPIKey,
			Credentials:          map[string]any{"api_key": "sk-oc-go", "account_mode": "go"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 8, openCodeGoAcc.Concurrency)
		require.NotNil(t, openCodeGoAcc.LoadFactor)
		require.Equal(t, 15, *openCodeGoAcc.LoadFactor)
		require.Equal(t, 1, openCodeGoAcc.Priority)

		openCodeZenAcc, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
			Name:                 "opencode-zen",
			Platform:             PlatformOpenCodeGo,
			Type:                 AccountTypeAPIKey,
			Credentials:          map[string]any{"api_key": "sk-oc-zen", "account_mode": "zen"},
			SkipDefaultGroupBind: true,
		})
		require.NoError(t, err)
		require.Equal(t, 30, openCodeZenAcc.Concurrency)
		require.NotNil(t, openCodeZenAcc.LoadFactor)
		require.Equal(t, 60, *openCodeZenAcc.LoadFactor)
		require.Equal(t, 2, openCodeZenAcc.Priority)
	})
}
