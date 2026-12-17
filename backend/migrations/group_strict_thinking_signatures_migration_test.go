package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupStrictThinkingSignaturesMigration(t *testing.T) {
	content, err := FS.ReadFile("255_group_strict_thinking_signatures.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql,
		"ADD COLUMN IF NOT EXISTS strict_thinking_signatures BOOLEAN NOT NULL DEFAULT FALSE")
	require.Contains(t, sql, "COMMENT ON COLUMN groups.strict_thinking_signatures")
}
