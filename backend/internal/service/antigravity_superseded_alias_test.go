package service

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestAntigravitySavedMappingRoutesSupersededClaudeAlias(t *testing.T) {
	saved := func(m map[string]any) *Account {
		return &Account{Platform: domain.PlatformAntigravity, Credentials: map[string]any{"model_mapping": m}}
	}

	t.Run("saved mapping that allows the served ID also routes the client ID", func(t *testing.T) {
		a := saved(map[string]any{"claude-fable-5-1": "claude-fable-5-1", "gemini-4-neon-high": "gemini-4-neon-high"})
		require.Equal(t, "claude-fable-5-1", a.GetModelMapping()["claude-fable-5-2"])
	})

	t.Run("a removed model stays removed", func(t *testing.T) {
		a := saved(map[string]any{"gemini-4-neon-high": "gemini-4-neon-high"})
		_, ok := a.GetModelMapping()["claude-fable-5-2"]
		require.False(t, ok)
	})

	t.Run("an explicit rule wins", func(t *testing.T) {
		a := saved(map[string]any{"claude-fable-5-1": "claude-fable-5-1", "claude-fable-5-2": "claude-opus-5-5-high"})
		require.Equal(t, "claude-opus-5-5-high", a.GetModelMapping()["claude-fable-5-2"])
	})

	t.Run("a wildcard rule wins", func(t *testing.T) {
		a := saved(map[string]any{"claude-fable-5-1": "claude-fable-5-1", "claude-fable-*": "claude-opus-5-5-high"})
		_, ok := a.GetModelMapping()["claude-fable-5-2"]
		require.False(t, ok)
	})

	t.Run("every alias is in the default mapping with the same target", func(t *testing.T) {
		for alias, served := range antigravitySupersededClaudeAliases {
			require.Equal(t, served, domain.DefaultAntigravityModelMapping[alias])
		}
	})
}
