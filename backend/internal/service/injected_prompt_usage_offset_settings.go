package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Injected prompt usage offsets.
//
// On the Claude OAuth mimic path the gateway replaces the client's system
// prompt with Claude Code system blocks (and, when the client sent a system
// prompt, moves it into a leading user/assistant message pair). Anthropic counts
// those injected tokens in usage. Groups with exclude_injected_prompt_usage take
// a calibrated per-model token count back out of client-visible and billed usage.
//
// The offsets are only valid for the injected template they were measured with,
// so the setting stores the template hash next to the offsets; when the current
// template hash differs, no offset is applied.

const (
	injectedPromptUsageOffsetsCacheTTL      = 60 * time.Second
	injectedPromptUsageOffsetsErrorCacheTTL = 5 * time.Second
	injectedPromptUsageOffsetsMaxEntries    = 200
	injectedPromptUsageOffsetsMaxModelLen   = 100
	injectedPromptUsageOffsetMaxTokens      = 100000
	// injectedPromptTemplateHashVersion is bumped whenever the hash input layout changes.
	injectedPromptTemplateHashVersion = 1
)

var injectedPromptUsageModelDateSuffix = regexp.MustCompile(`-\d{8}$`)

var injectedPromptTemplateHashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// InjectedPromptUsageOffset is the calibrated injected token count for one model.
//
// The extra tokens differ by request shape: when the client sent a system
// prompt, the mimic path also adds a "[System Instructions]" wrapper and an
// assistant acknowledgement message. A shape without a value gets no offset.
// In JSON a bare number sets both shapes; an object sets them separately.
type InjectedPromptUsageOffset struct {
	NoClientSystem   *int `json:"no_client_system,omitempty"`
	WithClientSystem *int `json:"with_client_system,omitempty"`
}

func (o InjectedPromptUsageOffset) MarshalJSON() ([]byte, error) {
	if o.NoClientSystem != nil && o.WithClientSystem != nil && *o.NoClientSystem == *o.WithClientSystem {
		return json.Marshal(*o.NoClientSystem)
	}
	type plain InjectedPromptUsageOffset
	return json.Marshal(plain(o))
}

func (o *InjectedPromptUsageOffset) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*o = InjectedPromptUsageOffset{}
		return nil
	}
	if trimmed[0] != '{' {
		var n int
		if err := json.Unmarshal(data, &n); err != nil {
			return fmt.Errorf("offset must be an integer or an object: %w", err)
		}
		a, b := n, n
		*o = InjectedPromptUsageOffset{NoClientSystem: &a, WithClientSystem: &b}
		return nil
	}
	type plain InjectedPromptUsageOffset
	var p plain
	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return fmt.Errorf("offset object: %w", err)
	}
	*o = InjectedPromptUsageOffset(p)
	return nil
}

// forShape returns the offset for the given injection shape.
func (o InjectedPromptUsageOffset) forShape(shape claudeOAuthSystemInjection) (int, bool) {
	var v *int
	switch shape {
	case claudeOAuthSystemInjectionNoClientSystem:
		v = o.NoClientSystem
	case claudeOAuthSystemInjectionClientSystemMoved:
		v = o.WithClientSystem
	}
	if v == nil || *v <= 0 {
		return 0, false
	}
	return *v, true
}

// InjectedPromptUsageOffsetSettings is the stored setting.
type InjectedPromptUsageOffsetSettings struct {
	// TemplateHash is the injected template hash the offsets were calibrated
	// with (see ClaudeOAuthInjectedTemplateHash).
	TemplateHash string `json:"template_hash"`
	// Offsets maps a normalized upstream model ID to its offset.
	Offsets map[string]InjectedPromptUsageOffset `json:"offsets"`
}

// Active reports whether any offset is configured.
func (s *InjectedPromptUsageOffsetSettings) Active() bool {
	return s != nil && len(s.Offsets) > 0
}

// lookup returns the offset entry for an upstream model ID. Matching is exact
// after normalization (lower case, trailing -YYYYMMDD date suffix removed), so
// "claude-opus-5" never matches "claude-opus-5-5".
func (s *InjectedPromptUsageOffsetSettings) lookup(model string) (string, InjectedPromptUsageOffset, bool) {
	if !s.Active() {
		return "", InjectedPromptUsageOffset{}, false
	}
	key := normalizeInjectedPromptUsageModelID(model)
	if key == "" {
		return "", InjectedPromptUsageOffset{}, false
	}
	entry, ok := s.Offsets[key]
	return key, entry, ok
}

func normalizeInjectedPromptUsageModelID(model string) string {
	id := strings.ToLower(strings.TrimSpace(model))
	return injectedPromptUsageModelDateSuffix.ReplaceAllString(id, "")
}

// NormalizeInjectedPromptUsageOffsetSettings validates the settings and
// normalizes model keys. It returns a bad-request error on invalid input.
func NormalizeInjectedPromptUsageOffsetSettings(in *InjectedPromptUsageOffsetSettings) (*InjectedPromptUsageOffsetSettings, error) {
	const code = "INVALID_INJECTED_PROMPT_USAGE_OFFSETS"
	if in == nil {
		return &InjectedPromptUsageOffsetSettings{Offsets: map[string]InjectedPromptUsageOffset{}}, nil
	}
	out := &InjectedPromptUsageOffsetSettings{
		TemplateHash: strings.ToLower(strings.TrimSpace(in.TemplateHash)),
		Offsets:      make(map[string]InjectedPromptUsageOffset, len(in.Offsets)),
	}
	if len(in.Offsets) > injectedPromptUsageOffsetsMaxEntries {
		return nil, infraerrors.BadRequest(code, fmt.Sprintf("too many offsets (max %d)", injectedPromptUsageOffsetsMaxEntries))
	}
	validValue := func(v *int) bool {
		return v == nil || (*v > 0 && *v <= injectedPromptUsageOffsetMaxTokens)
	}
	for rawKey, entry := range in.Offsets {
		key := normalizeInjectedPromptUsageModelID(rawKey)
		if key == "" || len(key) > injectedPromptUsageOffsetsMaxModelLen {
			return nil, infraerrors.BadRequest(code, fmt.Sprintf("invalid model id %q", rawKey))
		}
		if _, dup := out.Offsets[key]; dup {
			return nil, infraerrors.BadRequest(code, fmt.Sprintf("model id %q is listed more than once after normalization", key))
		}
		if entry.NoClientSystem == nil && entry.WithClientSystem == nil {
			return nil, infraerrors.BadRequest(code, fmt.Sprintf("model %q has no offset", key))
		}
		if !validValue(entry.NoClientSystem) || !validValue(entry.WithClientSystem) {
			return nil, infraerrors.BadRequest(code, fmt.Sprintf("model %q offset must be between 1 and %d", key, injectedPromptUsageOffsetMaxTokens))
		}
		out.Offsets[key] = entry
	}
	if len(out.Offsets) > 0 && !injectedPromptTemplateHashPattern.MatchString(out.TemplateHash) {
		return nil, infraerrors.BadRequest(code, "template_hash must be the 64-character hex hash shown as current_template_hash")
	}
	return out, nil
}

type cachedInjectedPromptUsageOffsets struct {
	settings  *InjectedPromptUsageOffsetSettings
	expiresAt int64
}

var injectedPromptUsageOffsetsCache atomic.Pointer[cachedInjectedPromptUsageOffsets]

func parseInjectedPromptUsageOffsetSettings(raw string) (*InjectedPromptUsageOffsetSettings, error) {
	if strings.TrimSpace(raw) == "" {
		return &InjectedPromptUsageOffsetSettings{Offsets: map[string]InjectedPromptUsageOffset{}}, nil
	}
	var stored InjectedPromptUsageOffsetSettings
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return nil, err
	}
	return NormalizeInjectedPromptUsageOffsetSettings(&stored)
}

// GetInjectedPromptUsageOffsetSettings returns the stored settings straight from
// the database (admin API).
func (s *SettingService) GetInjectedPromptUsageOffsetSettings(ctx context.Context) (*InjectedPromptUsageOffsetSettings, error) {
	value, err := s.settingRepo.GetValue(ctx, SettingKeyClaudeOAuthInjectedPromptUsageOffsets)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return &InjectedPromptUsageOffsetSettings{Offsets: map[string]InjectedPromptUsageOffset{}}, nil
		}
		return nil, fmt.Errorf("get injected prompt usage offsets: %w", err)
	}
	settings, err := parseInjectedPromptUsageOffsetSettings(value)
	if err != nil {
		return nil, fmt.Errorf("parse injected prompt usage offsets: %w", err)
	}
	return settings, nil
}

// SetInjectedPromptUsageOffsetSettings validates and stores the settings and
// refreshes this instance's cache. Other instances pick it up within the cache TTL.
func (s *SettingService) SetInjectedPromptUsageOffsetSettings(ctx context.Context, in *InjectedPromptUsageOffsetSettings) (*InjectedPromptUsageOffsetSettings, error) {
	normalized, err := NormalizeInjectedPromptUsageOffsetSettings(in)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("marshal injected prompt usage offsets: %w", err)
	}
	if err := s.settingRepo.Set(ctx, SettingKeyClaudeOAuthInjectedPromptUsageOffsets, string(data)); err != nil {
		return nil, err
	}
	injectedPromptUsageOffsetsCache.Store(&cachedInjectedPromptUsageOffsets{
		settings:  normalized,
		expiresAt: time.Now().Add(injectedPromptUsageOffsetsCacheTTL).UnixNano(),
	})
	return normalized, nil
}

// injectedPromptUsageOffsetsCached is the request-path reader. It fails closed:
// on any read or parse error no offset is applied.
func (s *SettingService) injectedPromptUsageOffsetsCached(ctx context.Context) *InjectedPromptUsageOffsetSettings {
	if s == nil || s.settingRepo == nil {
		return nil
	}
	if cached := injectedPromptUsageOffsetsCache.Load(); cached != nil && time.Now().UnixNano() < cached.expiresAt {
		return cached.settings
	}
	dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), gatewayForwardingDBTimeout)
	defer cancel()
	settings, err := s.GetInjectedPromptUsageOffsetSettings(dbCtx)
	ttl := injectedPromptUsageOffsetsCacheTTL
	if err != nil {
		slog.Warn("injected_prompt_usage_offsets_load_failed", "error", err)
		settings = nil
		ttl = injectedPromptUsageOffsetsErrorCacheTTL
	}
	injectedPromptUsageOffsetsCache.Store(&cachedInjectedPromptUsageOffsets{
		settings:  settings,
		expiresAt: time.Now().Add(ttl).UnixNano(),
	})
	return settings
}

// CurrentClaudeOAuthInjectedTemplateHash returns the hash of the injected
// template the gateway currently uses. Store it with the offsets.
func (s *SettingService) CurrentClaudeOAuthInjectedTemplateHash(ctx context.Context) string {
	enabled, prompt, blocks := s.GetClaudeOAuthSystemPromptInjectionSettings(ctx)
	return ClaudeOAuthInjectedTemplateHash(enabled, prompt, blocks)
}

type injectedTemplateHashMemo struct {
	enabled bool
	prompt  string
	blocks  string
	hash    string
}

var injectedTemplateHashLast atomic.Pointer[injectedTemplateHashMemo]

// ClaudeOAuthInjectedTemplateHash hashes everything that determines the
// injected token count on the native /v1/messages mimic path, except the
// per-request values that cannot be fixed in advance:
//   - the injection switch;
//   - the effective system blocks (configured, or the built-in default when the
//     configuration is empty or invalid, as the request path does), with their
//     cache_control;
//   - the static text substituted into the blocks: the Claude Code identity
//     prompt, the expansion prompt and the billing header format, so a code
//     release that changes them also changes the hash;
//   - the wrapper text used when the client's system prompt is moved into the
//     messages.
//
// {cc_version} and {fp} stay unexpanded: the CLI version can change at runtime
// and the fingerprint differs per request. Both may move the count by a token
// or two; that residual error is accepted and visible in the audit log.
func ClaudeOAuthInjectedTemplateHash(enabled bool, expansionPrompt, blocksConfig string) string {
	if memo := injectedTemplateHashLast.Load(); memo != nil && memo.enabled == enabled && memo.prompt == expansionPrompt && memo.blocks == blocksConfig {
		return memo.hash
	}
	hash := computeClaudeOAuthInjectedTemplateHash(enabled, expansionPrompt, blocksConfig)
	injectedTemplateHashLast.Store(&injectedTemplateHashMemo{enabled: enabled, prompt: expansionPrompt, blocks: blocksConfig, hash: hash})
	return hash
}

type injectedTemplateHashBlock struct {
	Type         string `json:"type"`
	Text         string `json:"text"`
	CacheControl any    `json:"cache_control,omitempty"`
}

type injectedTemplateHashInput struct {
	Version            int                         `json:"v"`
	Enabled            bool                        `json:"enabled"`
	Blocks             []injectedTemplateHashBlock `json:"blocks,omitempty"`
	ClientSystemPrefix string                      `json:"client_system_prefix,omitempty"`
	ClientSystemAck    string                      `json:"client_system_ack,omitempty"`
}

func computeClaudeOAuthInjectedTemplateHash(enabled bool, expansionPrompt, blocksConfig string) string {
	input := injectedTemplateHashInput{Version: injectedPromptTemplateHashVersion, Enabled: enabled}
	if enabled {
		blocks, ok := injectedTemplateHashBlocks(blocksConfig, expansionPrompt)
		if !ok {
			blocks, _ = injectedTemplateHashBlocks("", expansionPrompt)
		}
		input.Blocks = blocks
		input.ClientSystemPrefix = claudeOAuthClientSystemInstructionPrefix
		input.ClientSystemAck = claudeOAuthClientSystemAckText
	}
	data, _ := json.Marshal(input)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// injectedTemplateHashBlocks mirrors buildClaudeOAuthSystemPromptBlocksJSON
// without the per-request expansion. ok=false means the request path would
// fall back to the default blocks.
func injectedTemplateHashBlocks(blocksConfig, expansionPrompt string) ([]injectedTemplateHashBlock, bool) {
	blocks, err := parseClaudeOAuthSystemPromptBlocksConfig(blocksConfig)
	if err != nil {
		return nil, false
	}
	if len(blocks) == 0 {
		blocks = defaultClaudeOAuthSystemPromptBlockConfig()
	}
	replacer := strings.NewReplacer(
		"{billing_header}", fmt.Sprintf(claudeCodeBillingAttributionFormat, "{cc_version}", "{fp}"),
		"{claude_code_system_prompt}", claudeCodeSystemPrompt,
		"{claude_code_expansion_prompt}", defaultClaudeOAuthExpansionPrompt(expansionPrompt),
	)
	out := make([]injectedTemplateHashBlock, 0, len(blocks))
	for _, block := range blocks {
		if block.Enabled != nil && !*block.Enabled {
			continue
		}
		blockType := strings.TrimSpace(block.Type)
		if blockType == "" {
			blockType = "text"
		}
		if blockType != "text" {
			return nil, false
		}
		if block.Text == "" {
			continue
		}
		text := replacer.Replace(block.Text)
		if strings.TrimSpace(text) == "" {
			continue
		}
		cacheControl, err := decodeClaudeOAuthSystemPromptCacheControl(block.CacheControl)
		if err != nil {
			return nil, false
		}
		out = append(out, injectedTemplateHashBlock{Type: blockType, Text: text, CacheControl: cacheControl})
	}
	return out, true
}
