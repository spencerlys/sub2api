package service

import (
	"encoding/json"
	"testing"
)

func anthropicErrorBody(t *testing.T, message string) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"type": "error",
		"error": map[string]any{
			"type":    "invalid_request_error",
			"message": message,
		},
	})
	if err != nil {
		t.Fatalf("marshal error body: %v", err)
	}
	return body
}

func TestThinkingSignatureErrorMatch(t *testing.T) {
	cases := []struct {
		name    string
		message string
		want    bool
	}{
		{"invalid signature", "messages.0.content.0: Invalid `signature` in `thinking` block", true},
		{"thinking order", "messages.1.content.0.type: Expected `thinking` or `redacted_thinking`, but found `text`. When `thinking` is enabled, a final `assistant` message must start with a thinking block.", true},
		{"thinking order without backticks", "Expected thinking or redacted_thinking, but found tool_use", true},
		{"thinking modified", "thinking or redacted_thinking blocks in the latest assistant message cannot be modified", true},
		{"thinking without text", "messages.1.content.0.thinking: each thinking block must contain thinking", true},
		// Seen in production 2026-12-17: an unsupported context_management edit
		// type was retried twice as a signature error and still failed.
		{"context management edit tag", "context_management.edits.0: Input tag 'compact_20260112' found using 'type' does not match any of the expected tags: 'clear_thinking_20251015', 'clear_tool_uses_20250919'", false},
		{"unrelated expected value", "thinking.budget_tokens: expected a value of at least 1024", false},
		{"prompt too long", "prompt is too long: 210000 tokens > 200000 maximum", false},
	}
	s := &GatewayService{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := anthropicErrorBody(t, tc.message)
			if got := s.isThinkingBlockSignatureError(body); got != tc.want {
				t.Fatalf("isThinkingBlockSignatureError(%q) = %v, want %v", tc.message, got, tc.want)
			}
		})
	}
}

func TestAntigravitySignatureErrorMatch(t *testing.T) {
	cases := []struct {
		name    string
		message string
		want    bool
	}{
		{"thought signature", "Invalid thought_signature in function call", true},
		{"thinking order", "Expected `thinking` or `redacted_thinking`, but found `text`", true},
		{"context management edit tag", "context_management.edits.0: Input tag 'compact_20260112' found using 'type' does not match any of the expected tags: 'clear_thinking_20251015', 'clear_tool_uses_20250919'", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := anthropicErrorBody(t, tc.message)
			if got := isSignatureRelatedError(body); got != tc.want {
				t.Fatalf("isSignatureRelatedError(%q) = %v, want %v", tc.message, got, tc.want)
			}
		})
	}
}
