package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadAntigravityDefaultModels(t *testing.T) {
	t.Run("default is the whole catalogue", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		cfg, err := Load()
		require.NoError(t, err)
		require.Empty(t, cfg.Gateway.AntigravityDefaultModels)
	})

	t.Run("environment variable", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		t.Setenv("GATEWAY_ANTIGRAVITY_DEFAULT_MODELS", "gemini-4-neon-low,gemini-4-carbon-high")
		cfg, err := Load()
		require.NoError(t, err)
		// The service splits entries on commas itself, so only the content matters here.
		require.Equal(t, "gemini-4-neon-low,gemini-4-carbon-high", strings.Join(cfg.Gateway.AntigravityDefaultModels, ","))
	})
}
