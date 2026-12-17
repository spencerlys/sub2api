package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestInjectedPromptUsageOffsetLookupIsExact(t *testing.T) {
	raw := `{"template_hash":"` + strings.Repeat("a", 64) + `","offsets":{"Claude-Opus-5":510,"claude-opus-5-5":508,"claude-sonnet-4-6":{"no_client_system":358,"with_client_system":380},"claude-haiku-4-5-20251001":{"with_client_system":99}}}`
	settings, err := parseInjectedPromptUsageOffsetSettings(raw)
	require.NoError(t, err)

	key, entry, ok := settings.lookup("claude-opus-5-5")
	require.True(t, ok)
	require.Equal(t, "claude-opus-5-5", key)
	v, ok := entry.forShape(claudeOAuthSystemInjectionNoClientSystem)
	require.True(t, ok)
	require.Equal(t, 508, v)

	_, entry, ok = settings.lookup("claude-opus-5")
	require.True(t, ok)
	v, _ = entry.forShape(claudeOAuthSystemInjectionClientSystemMoved)
	require.Equal(t, 510, v, "a bare number applies to both shapes")

	_, _, ok = settings.lookup("claude-opus-5-6")
	require.False(t, ok, "no prefix matching")
	_, _, ok = settings.lookup("claude-opus")
	require.False(t, ok)

	_, entry, ok = settings.lookup("claude-sonnet-4-6-20260101")
	require.True(t, ok, "date suffix is stripped")
	v, _ = entry.forShape(claudeOAuthSystemInjectionNoClientSystem)
	require.Equal(t, 358, v)
	v, _ = entry.forShape(claudeOAuthSystemInjectionClientSystemMoved)
	require.Equal(t, 380, v)
	_, ok = entry.forShape(claudeOAuthSystemInjectionClientSystemDropped)
	require.False(t, ok)

	_, entry, ok = settings.lookup("claude-haiku-4-5")
	require.True(t, ok, "stored keys are normalized too")
	_, ok = entry.forShape(claudeOAuthSystemInjectionNoClientSystem)
	require.False(t, ok, "a shape without a value gets no offset")
}

func TestNormalizeInjectedPromptUsageOffsetSettingsValidation(t *testing.T) {
	hash := strings.Repeat("b", 64)
	n := func(v int) *int { return &v }
	_, err := NormalizeInjectedPromptUsageOffsetSettings(&InjectedPromptUsageOffsetSettings{
		Offsets: map[string]InjectedPromptUsageOffset{"claude-opus-5-5": {NoClientSystem: n(508)}},
	})
	require.Error(t, err, "template hash is required with offsets")

	_, err = NormalizeInjectedPromptUsageOffsetSettings(&InjectedPromptUsageOffsetSettings{
		TemplateHash: hash, Offsets: map[string]InjectedPromptUsageOffset{"claude-opus-5-5": {NoClientSystem: n(0)}},
	})
	require.Error(t, err)

	_, err = NormalizeInjectedPromptUsageOffsetSettings(&InjectedPromptUsageOffsetSettings{
		TemplateHash: hash, Offsets: map[string]InjectedPromptUsageOffset{"claude-opus-5-5": {NoClientSystem: n(1)}, "claude-opus-5-5-20260101": {NoClientSystem: n(2)}},
	})
	require.Error(t, err, "duplicate after normalization")

	out, err := NormalizeInjectedPromptUsageOffsetSettings(&InjectedPromptUsageOffsetSettings{})
	require.NoError(t, err)
	require.False(t, out.Active())

	var bad InjectedPromptUsageOffset
	require.Error(t, json.Unmarshal([]byte(`{"base":3}`), &bad))

	data, err := json.Marshal(map[string]InjectedPromptUsageOffset{"a": {NoClientSystem: n(5), WithClientSystem: n(5)}, "b": {WithClientSystem: n(7)}})
	require.NoError(t, err)
	require.JSONEq(t, `{"a":5,"b":{"with_client_system":7}}`, string(data))
}

func TestClaudeOAuthInjectedTemplateHash(t *testing.T) {
	def := computeClaudeOAuthInjectedTemplateHash(true, "", "")
	require.Len(t, def, 64)
	require.Equal(t, def, ClaudeOAuthInjectedTemplateHash(true, "", ""))
	require.Equal(t, def, computeClaudeOAuthInjectedTemplateHash(true, "", "not json"), "invalid config falls back to the default blocks, like the request path")
	require.Equal(t, def, computeClaudeOAuthInjectedTemplateHash(true, "", `{"blocks":[]}`))
	require.NotEqual(t, def, computeClaudeOAuthInjectedTemplateHash(false, "", ""))
	require.NotEqual(t, def, computeClaudeOAuthInjectedTemplateHash(true, "another expansion", ""))
	custom := `[{"type":"text","text":"{billing_header}"},{"type":"text","text":"{claude_code_system_prompt}"}]`
	require.NotEqual(t, def, computeClaudeOAuthInjectedTemplateHash(true, "", custom))
	require.NotEqual(t,
		computeClaudeOAuthInjectedTemplateHash(true, "", `[{"type":"text","text":"x","cache_control":true}]`),
		computeClaudeOAuthInjectedTemplateHash(true, "", `[{"type":"text","text":"x"}]`))
	// Memoized value follows the inputs.
	require.Equal(t, computeClaudeOAuthInjectedTemplateHash(true, "", custom), ClaudeOAuthInjectedTemplateHash(true, "", custom))
	require.Equal(t, def, ClaudeOAuthInjectedTemplateHash(true, "", ""))
}

func TestRewriteSystemForNonClaudeCodeReportsInjectionShape(t *testing.T) {
	body := []byte(`{"model":"claude-opus-5-5","messages":[{"role":"user","content":"hi"}]}`)
	_, shape := rewriteSystemForNonClaudeCodeWithPromptBlocksDetailed(body, nil, "", "")
	require.Equal(t, claudeOAuthSystemInjectionNoClientSystem, shape)

	withSystem := []byte(`{"model":"claude-opus-5-5","system":"be brief","messages":[{"role":"user","content":"hi"}]}`)
	out, shape := rewriteSystemForNonClaudeCodeWithPromptBlocksDetailed(withSystem, "be brief", "", "")
	require.Equal(t, claudeOAuthSystemInjectionClientSystemMoved, shape)
	require.Equal(t, claudeOAuthClientSystemInstructionPrefix+"be brief", gjson.GetBytes(out, "messages.0.content.0.text").String())
	require.Equal(t, claudeOAuthClientSystemAckText, gjson.GetBytes(out, "messages.1.content.0.text").String())
	require.Equal(t, string(out), string(rewriteSystemForNonClaudeCodeWithPromptBlocks(withSystem, "be brief", "", "")))

	ccSystem := strings.TrimSpace(claudeCodeSystemPrompt)
	_, shape = rewriteSystemForNonClaudeCodeWithPromptBlocksDetailed(body, ccSystem, "", "")
	require.Equal(t, claudeOAuthSystemInjectionClientSystemDropped, shape)
}
