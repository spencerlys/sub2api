package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadAntigravityAllowedModelPrefixes(t *testing.T) {
	t.Run("default is no restriction", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		cfg, err := Load()
		require.NoError(t, err)
		require.Empty(t, cfg.Gateway.AntigravityAllowedModelPrefixes)
	})

	t.Run("environment variable", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		t.Setenv("GATEWAY_ANTIGRAVITY_ALLOWED_MODEL_PREFIXES", "gemini-4-")
		cfg, err := Load()
		require.NoError(t, err)
		// The service splits entries on commas itself, so only the content matters here.
		require.Equal(t, "gemini-4-", strings.Join(cfg.Gateway.AntigravityAllowedModelPrefixes, ","))
	})
}
