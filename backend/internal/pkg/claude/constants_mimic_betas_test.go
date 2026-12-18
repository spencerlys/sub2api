package claude

import (
	"strings"
	"testing"
)

// The mimic list must equal what a real Claude Code main-loop request sends,
// token for token and in order (Claude Code 2.1.352, local capture 2026-12-19).
func TestFullClaudeCodeMimicryBetas_MatchesCapturedCLI(t *testing.T) {
	const captured = "claude-code-20250219,oauth-2025-04-20,interleaved-thinking-2025-05-14," +
		"context-management-2025-06-27,prompt-caching-scope-2026-01-05,per-turn-control-2026-07-01," +
		"mid-conversation-tool-changes-2026-07-01,tool-provenance-2026-10-26,thinking-token-count-2026-05-13," +
		"advanced-tool-use-2025-11-20,mid-conversation-system-clear-at-2026-08-21,effort-2025-11-24," +
		"thinking-binding-controls-2026-08-01,extended-cache-ttl-2025-04-11,cache-diagnosis-2026-04-07"
	if got := strings.Join(FullClaudeCodeMimicryBetas(), ","); got != captured {
		t.Fatalf("mimic betas drifted from the captured CLI:\n got  %s\n want %s", got, captured)
	}
	for _, b := range FullClaudeCodeMimicryBetas() {
		if b == BetaMidConversationOutputConfig {
			t.Fatalf("%s is not a Claude Code token", b)
		}
	}
}
