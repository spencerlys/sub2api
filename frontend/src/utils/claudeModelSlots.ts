/**
 * Claude client model slots for Antigravity keys.
 *
 * Claude Code (and Claude Desktop, the VS Code extension and CC Switch's
 * Claude app) expose model tiers — Fable, Opus, Sonnet, Haiku — plus a default
 * model, and let each tier point at any model ID. An Antigravity group serves
 * both Gemini 4 and Claude models on /antigravity/v1/messages, so the presets
 * below fill EVERY slot: no request ever leaves the client with a model ID the
 * group cannot serve.
 *
 * This is the single source of truth for the CC Switch deeplink, the Claude
 * Code env / settings.json snippets, the Claude Desktop model list and the
 * import dialog descriptions. Every ID here must be a key of the backend's
 * DefaultAntigravityModelMapping (enforced by the guide model fixture tests).
 *
 * Gemini 4 tier choice:
 *  - Fable  → Neon xHigh: Fable is Claude Code's top tier and Neon is the only
 *    Fable/Opus candidate with an xhigh thinking level (Carbon stops at high).
 *    Gemini 4 is billed per model family, not per thinking level, so xhigh only
 *    costs extra thinking tokens, and only when the user picks Fable.
 *  - Opus   → Carbon High: Carbon's deepest level.
 *  - Sonnet → Hydrogen High, Haiku (and background tasks) → Hydrogen Low:
 *    Hydrogen is the cheapest advertised Gemini 4 family. Argon is not used: it
 *    is priced like Carbon and is not in the advertised Antigravity catalog.
 *  - Default → Neon High: everyday turns run on Neon without xhigh latency.
 */

export type ClaudeModelTier = 'fable' | 'opus' | 'sonnet' | 'haiku'
export type AntigravityClaudePreset = 'gemini4' | 'claude55'

export interface ClaudeModelSlots {
  /** Default model (ANTHROPIC_MODEL). */
  model: string
  fable: string
  opus: string
  sonnet: string
  haiku: string
}

export const ANTIGRAVITY_CLAUDE_MODEL_PRESETS: Readonly<Record<AntigravityClaudePreset, Readonly<ClaudeModelSlots>>> = {
  gemini4: {
    model: 'gemini-4-neon-high',
    fable: 'gemini-4-neon-xhigh',
    opus: 'gemini-4-carbon-high',
    sonnet: 'gemini-4-hydrogen-high',
    haiku: 'gemini-4-hydrogen-low'
  },
  claude55: {
    model: 'claude-sonnet-5-5-high',
    fable: 'claude-fable-5-1',
    opus: 'claude-opus-5-5-high',
    sonnet: 'claude-sonnet-5-5-high',
    // Antigravity has no Haiku model; Sonnet 5.5 Low is the fast tier.
    haiku: 'claude-sonnet-5-5-low'
  }
}

/** Display name suffix CC Switch shows for each imported preset. */
export const ANTIGRAVITY_CLAUDE_PRESET_LABELS: Readonly<Record<AntigravityClaudePreset, string>> = {
  gemini4: 'Gemini 4',
  claude55: 'Claude 5.5'
}

export const CLAUDE_MODEL_TIERS: readonly ClaudeModelTier[] = ['fable', 'opus', 'sonnet', 'haiku']

export const CLAUDE_TIER_ENV_NAMES: Readonly<Record<ClaudeModelTier, string>> = {
  fable: 'ANTHROPIC_DEFAULT_FABLE_MODEL',
  opus: 'ANTHROPIC_DEFAULT_OPUS_MODEL',
  sonnet: 'ANTHROPIC_DEFAULT_SONNET_MODEL',
  haiku: 'ANTHROPIC_DEFAULT_HAIKU_MODEL'
}

/** Claude model each tier stands in for, so Claude Desktop applies that model's limits. */
const CLAUDE_DESKTOP_BEHAVES_AS: Readonly<Record<ClaudeModelTier, string>> = {
  fable: 'claude-fable-5-2',
  opus: 'claude-opus-5-5',
  sonnet: 'claude-sonnet-5-5',
  haiku: 'claude-haiku-5-5'
}

/** Claude Code env entries (ANTHROPIC_MODEL + one per tier) for a preset, in display order. */
export function claudeModelSlotEnv(slots: ClaudeModelSlots): [string, string][] {
  return [
    ['ANTHROPIC_MODEL', slots.model],
    ...CLAUDE_MODEL_TIERS.map((tier): [string, string] => [CLAUDE_TIER_ENV_NAMES[tier], slots[tier]])
  ]
}

/** Every distinct model ID a preset can send. */
export function claudeModelSlotIds(slots: ClaudeModelSlots): string[] {
  return Array.from(new Set([slots.model, ...CLAUDE_MODEL_TIERS.map((tier) => slots[tier])]))
}

/**
 * Short human label for a model ID, e.g. gemini-4-neon-xhigh → "Neon xHigh",
 * claude-sonnet-5-5-low → "Sonnet 5.5 Low".
 */
export function shortModelLabel(id: string): string {
  const level = (value: string) => (value === 'xhigh' ? 'xHigh' : value.charAt(0).toUpperCase() + value.slice(1))
  const gemini = /^gemini-4-([a-z]+)(?:-([a-z]+))?$/.exec(id)
  if (gemini) {
    return [level(gemini[1]), gemini[2] ? level(gemini[2]) : ''].filter(Boolean).join(' ')
  }
  const claude = /^claude-([a-z]+)-(\d+)(?:-(\d+))?(?:-([a-z]+))?$/.exec(id)
  if (claude) {
    const version = claude[3] ? `${claude[2]}.${claude[3]}` : claude[2]
    return [level(claude[1]), version, claude[4] ? level(claude[4]) : ''].filter(Boolean).join(' ')
  }
  return id
}

/**
 * Claude Desktop `inferenceModels` entries for a preset: the default model
 * first (Claude Desktop picks the first entry as its default), then one entry
 * per tier marked with `anthropicFamilyTier`, so tier aliases such as `opus`
 * resolve to the mapped model.
 */
export function claudeDesktopInferenceModels(slots: ClaudeModelSlots): Record<string, string | boolean>[] {
  const entries: Record<string, string | boolean>[] = []
  const byName = new Map<string, Record<string, string | boolean>>()
  const add = (name: string, tier?: ClaudeModelTier) => {
    let entry = byName.get(name)
    if (!entry) {
      entry = { name, labelOverride: shortModelLabel(name) }
      byName.set(name, entry)
      entries.push(entry)
    }
    if (tier && !entry.anthropicFamilyTier) {
      entry.anthropicFamilyTier = tier
      entry.isFamilyDefault = true
      if (name.startsWith('gemini-')) {
        entry.behavesAs = CLAUDE_DESKTOP_BEHAVES_AS[tier]
      }
    }
  }
  add(slots.model)
  for (const tier of CLAUDE_MODEL_TIERS) {
    add(slots[tier], tier)
  }
  // The default model, when it is not itself a tier model, still needs limits.
  const first = entries[0]
  if (!first.anthropicFamilyTier && slots.model.startsWith('gemini-')) {
    first.behavesAs = CLAUDE_DESKTOP_BEHAVES_AS.sonnet
  }
  return entries
}
