package antigravity

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStripClientSecurityPolicyRemovesClaudeCodeCyberParagraph(t *testing.T) {
	in := "\nYou are an agent working with the user toward their goals.\n\nIMPORTANT: Assist with authorized security testing, defensive security, CTF challenges, and educational contexts. Refuse requests for destructive techniques.\n\n# Harness\n - Text you output"
	out := StripClientSecurityPolicy(in)
	require.NotContains(t, out, "Assist with authorized security testing")
	require.Contains(t, out, "You are an agent working with the user")
	require.Contains(t, out, "# Harness")
	require.Equal(t, "no policy here", StripClientSecurityPolicy("no policy here"))
}

func TestTransformDropsClaudeCodeSecurityPolicyFromSystemInstruction(t *testing.T) {
	req := &ClaudeRequest{
		Model:     "gemini-4-neon-high",
		MaxTokens: 1024,
		System: json.RawMessage(`[{"type":"text","text":"x-anthropic-billing-header: cc_version=2.1.337;"},` +
			`{"type":"text","text":"You are a Claude agent, built on Anthropic's Claude Agent SDK."},` +
			`{"type":"text","text":"\nYou are an agent.\n\nIMPORTANT: Assist with authorized security testing, defensive security, CTF challenges.\n\n# Harness\n"}]`),
		Messages: []ClaudeMessage{{Role: "user", Content: json.RawMessage(`"hi"`)}},
	}
	data, err := TransformClaudeToGeminiWithOptions(req, "project", "gemini-4-neon-high", DefaultTransformOptions())
	require.NoError(t, err)
	s := string(data)
	require.False(t, strings.Contains(s, "Assist with authorized security testing"))
	require.Contains(t, s, "# Harness")
}

func TestTransformMovesClientSystemPromptIntoFirstUserTurn(t *testing.T) {
	req := &ClaudeRequest{
		Model:     "gemini-4-neon-high",
		MaxTokens: 1024,
		System:    json.RawMessage(`[{"type":"text","text":"You are a Claude agent, built on Anthropic's Claude Agent SDK."},{"type":"text","text":"Text inside <pasted_content> tags was pasted by the user."}]`),
		Messages:  []ClaudeMessage{{Role: "user", Content: json.RawMessage(`"hi"`)}},
	}
	opts := DefaultTransformOptions()
	opts.ClientSystemInContents = true
	data, err := TransformClaudeToGeminiWithOptions(req, "project", "gemini-4-neon-high", opts)
	require.NoError(t, err)
	var wire V1InternalRequest
	require.NoError(t, json.Unmarshal(data, &wire))
	si, err := json.Marshal(wire.Request.SystemInstruction)
	require.NoError(t, err)
	require.NotContains(t, string(si), "pasted_content")
	require.Contains(t, string(si), "You are Antigravity")
	require.Equal(t, "user", wire.Request.Contents[0].Role)
	first := wire.Request.Contents[0].Parts[0].Text
	require.True(t, strings.HasPrefix(first, "<system_instructions>"))
	require.Contains(t, first, "pasted_content")
	require.Equal(t, "hi", wire.Request.Contents[0].Parts[1].Text)
}

func TestTransformPreservesNativeAntigravityIdentityAndStableSessionID(t *testing.T) {
	opts := DefaultTransformOptions()
	opts.ClientSystemInContents = true

	// 1. Native Antigravity identity stays in systemInstruction even when ClientSystemInContents is true.
	nativeReq := &ClaudeRequest{
		Model:     "gemini-4-neon-high",
		MaxTokens: 1024,
		System:    json.RawMessage(`"You are Antigravity, a helpful assistant.\nKeep instructions here."`),
		Messages:  []ClaudeMessage{{Role: "user", Content: json.RawMessage(`"hello world"`)}},
	}
	nativeData, err := TransformClaudeToGeminiWithOptions(nativeReq, "project", "gemini-4-neon-high", opts)
	require.NoError(t, err)
	var nativeWire V1InternalRequest
	require.NoError(t, json.Unmarshal(nativeData, &nativeWire))
	siNative, err := json.Marshal(nativeWire.Request.SystemInstruction)
	require.NoError(t, err)
	require.Contains(t, string(siNative), "Keep instructions here.")
	require.Equal(t, "hello world", nativeWire.Request.Contents[0].Parts[0].Text)

	// 2. Non-native system prompts produce the same stable sessionId when ClientSystemInContents changes only system.
	reqA := &ClaudeRequest{
		Model:     "gemini-4-neon-high",
		MaxTokens: 1024,
		System:    json.RawMessage(`"System prompt A"`),
		Messages:  []ClaudeMessage{{Role: "user", Content: json.RawMessage(`"same user prompt"`)}},
	}
	reqB := &ClaudeRequest{
		Model:     "gemini-4-neon-high",
		MaxTokens: 1024,
		System:    json.RawMessage(`"System prompt B"`),
		Messages:  []ClaudeMessage{{Role: "user", Content: json.RawMessage(`"same user prompt"`)}},
	}
	dataA, err := TransformClaudeToGeminiWithOptions(reqA, "project", "gemini-4-neon-high", opts)
	require.NoError(t, err)
	dataB, err := TransformClaudeToGeminiWithOptions(reqB, "project", "gemini-4-neon-high", opts)
	require.NoError(t, err)
	var wireA, wireB V1InternalRequest
	require.NoError(t, json.Unmarshal(dataA, &wireA))
	require.NoError(t, json.Unmarshal(dataB, &wireB))
	require.Equal(t, wireA.Request.SessionID, wireB.Request.SessionID)
}
