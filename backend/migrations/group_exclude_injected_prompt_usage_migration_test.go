package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupExcludeInjectedPromptUsageMigration(t *testing.T) {
	content, err := FS.ReadFile("255_group_exclude_injected_prompt_usage.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql,
		"ADD COLUMN IF NOT EXISTS exclude_injected_prompt_usage BOOLEAN NOT NULL DEFAULT FALSE")
	require.Contains(t, sql, "COMMENT ON COLUMN groups.exclude_injected_prompt_usage")
}
