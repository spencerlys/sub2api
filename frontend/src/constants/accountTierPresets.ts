import type { AccountListItem } from '@/types'

/**
 * Tier presets are defined per provider. Each provider has its own preset list,
 * its own default values and its own saved overrides, so tuning (for example)
 * Anthropic Max 20x never changes what Antigravity accounts receive.
 */
export type TierProvider = 'anthropic' | 'antigravity' | 'openai' | 'gemini' | 'grok' | 'other'

export const TIER_PROVIDERS: TierProvider[] = ['anthropic', 'antigravity', 'openai', 'gemini', 'grok', 'other']

export type AccountTierPresetId =
  | 'warmup'
  | 'pro'
  | 'max5'
  | 'max20'
  | 'ultra5'
  | 'ultra20'
  | 'ag_pro'
  | 'ag_ultra'
  | 'grok_oauth'
  | 'tier2_api'

export interface AccountTierPresetValues {
  priority: number
  concurrency: number
  load_factor: number
  enable_tls_fingerprint: boolean
  // Anthropic OAuth / SetupToken quota & anti-ban controls
  max_sessions: number
  session_idle_timeout_minutes: number
  base_rpm: number
  rpm_sticky_buffer: number
  window_cost_limit: number
  window_cost_sticky_reserve: number
}

export interface AccountTierPresetDefinition {
  id: AccountTierPresetId
  badgeTone: 'amber' | 'sky' | 'indigo' | 'emerald' | 'purple' | 'fuchsia' | 'zinc' | 'teal'
  defaults: AccountTierPresetValues
}

export type ProviderPresetValues = Partial<Record<AccountTierPresetId, AccountTierPresetValues>>
export type ProviderPresetMap = Record<TierProvider, ProviderPresetValues>

/** v2 stores overrides per provider: { [provider]: { [presetId]: values } }. */
export const ACCOUNT_TIER_STORAGE_KEY = 'sub2api:admin:account_tier_presets:v2'
/** v1 stored one shared map for every platform; it was tuned for Anthropic. */
export const LEGACY_ACCOUNT_TIER_STORAGE_KEY = 'sub2api:admin:account_tier_presets:v1'

const NO_ANTHROPIC_CONTROLS = {
  max_sessions: 0,
  session_idle_timeout_minutes: 10,
  base_rpm: 0,
  rpm_sticky_buffer: 0,
  window_cost_limit: 0,
  window_cost_sticky_reserve: 10
}

const WARMUP: AccountTierPresetDefinition = {
  id: 'warmup',
  badgeTone: 'amber',
  defaults: {
    priority: 1,
    concurrency: 3,
    load_factor: 6,
    enable_tls_fingerprint: true,
    max_sessions: 3,
    session_idle_timeout_minutes: 10,
    base_rpm: 35,
    rpm_sticky_buffer: 8,
    window_cost_limit: 40,
    window_cost_sticky_reserve: 10
  }
}

const PRO: AccountTierPresetDefinition = {
  id: 'pro',
  badgeTone: 'sky',
  defaults: {
    priority: 2,
    concurrency: 2,
    load_factor: 3,
    enable_tls_fingerprint: true,
    max_sessions: 2,
    session_idle_timeout_minutes: 10,
    base_rpm: 25,
    rpm_sticky_buffer: 5,
    window_cost_limit: 10,
    window_cost_sticky_reserve: 3
  }
}

const MAX5: AccountTierPresetDefinition = {
  id: 'max5',
  badgeTone: 'indigo',
  defaults: {
    priority: 1,
    concurrency: 5,
    load_factor: 8,
    enable_tls_fingerprint: true,
    max_sessions: 5,
    session_idle_timeout_minutes: 10,
    base_rpm: 50,
    rpm_sticky_buffer: 10,
    window_cost_limit: 45,
    window_cost_sticky_reserve: 10
  }
}

const MAX20: AccountTierPresetDefinition = {
  id: 'max20',
  badgeTone: 'emerald',
  defaults: {
    priority: 1,
    concurrency: 8,
    load_factor: 15,
    enable_tls_fingerprint: true,
    max_sessions: 8,
    session_idle_timeout_minutes: 10,
    base_rpm: 80,
    rpm_sticky_buffer: 15,
    window_cost_limit: 0,
    window_cost_sticky_reserve: 10
  }
}

const ULTRA5: AccountTierPresetDefinition = {
  id: 'ultra5',
  badgeTone: 'purple',
  defaults: { ...MAX5.defaults }
}

const ULTRA20: AccountTierPresetDefinition = {
  id: 'ultra20',
  badgeTone: 'fuchsia',
  defaults: { ...MAX20.defaults }
}

const TIER2_API: AccountTierPresetDefinition = {
  id: 'tier2_api',
  badgeTone: 'teal',
  defaults: {
    priority: 2,
    concurrency: 30,
    load_factor: 60,
    enable_tls_fingerprint: true,
    ...NO_ANTHROPIC_CONTROLS
  }
}

const GROK_OAUTH: AccountTierPresetDefinition = {
  id: 'grok_oauth',
  badgeTone: 'zinc',
  defaults: {
    priority: 1,
    concurrency: 1,
    load_factor: 1,
    enable_tls_fingerprint: true,
    ...NO_ANTHROPIC_CONTROLS
  }
}

// Antigravity: one personal Google account behaves like one IDE user. Keep
// concurrency low and never use the Node.js TLS fingerprint (the backend
// ignores it for Antigravity anyway).
const AG_WARMUP: AccountTierPresetDefinition = {
  id: 'warmup',
  badgeTone: 'amber',
  defaults: { priority: 1, concurrency: 1, load_factor: 1, enable_tls_fingerprint: false, ...NO_ANTHROPIC_CONTROLS }
}

const AG_PRO: AccountTierPresetDefinition = {
  id: 'ag_pro',
  badgeTone: 'sky',
  defaults: { priority: 2, concurrency: 1, load_factor: 2, enable_tls_fingerprint: false, ...NO_ANTHROPIC_CONTROLS }
}

const AG_ULTRA: AccountTierPresetDefinition = {
  id: 'ag_ultra',
  badgeTone: 'fuchsia',
  defaults: { priority: 1, concurrency: 2, load_factor: 3, enable_tls_fingerprint: false, ...NO_ANTHROPIC_CONTROLS }
}

function clonePreset(def: AccountTierPresetDefinition): AccountTierPresetDefinition {
  return { ...def, defaults: { ...def.defaults } }
}

export const PROVIDER_TIER_PRESETS: Record<TierProvider, AccountTierPresetDefinition[]> = {
  anthropic: [WARMUP, PRO, MAX5, MAX20, TIER2_API].map(clonePreset),
  antigravity: [AG_WARMUP, AG_PRO, AG_ULTRA].map(clonePreset),
  openai: [WARMUP, PRO, ULTRA5, ULTRA20, TIER2_API].map(clonePreset),
  gemini: [WARMUP, PRO, ULTRA5, ULTRA20, TIER2_API].map(clonePreset),
  grok: [GROK_OAUTH, PRO, TIER2_API].map(clonePreset),
  other: [PRO, MAX5, MAX20, TIER2_API].map(clonePreset)
}

export const DEFAULT_ACTIVE_PRESET: Record<TierProvider, AccountTierPresetId> = {
  anthropic: 'max20',
  antigravity: 'warmup',
  openai: 'ultra20',
  gemini: 'ultra20',
  grok: 'grok_oauth',
  other: 'tier2_api'
}

export function providerForPlatform(platform: string | undefined | null): TierProvider {
  switch (platform) {
    case 'anthropic':
    case 'antigravity':
    case 'openai':
    case 'gemini':
    case 'grok':
      return platform
    default:
      return 'other'
  }
}

export function providerForAccount(account: Pick<AccountListItem, 'platform'>): TierProvider {
  return providerForPlatform(account.platform)
}

export function presetDefinitionsFor(provider: TierProvider): AccountTierPresetDefinition[] {
  return PROVIDER_TIER_PRESETS[provider]
}

export function findPresetDefinition(
  provider: TierProvider,
  id: AccountTierPresetId | 'custom'
): AccountTierPresetDefinition | undefined {
  return PROVIDER_TIER_PRESETS[provider].find((p) => p.id === id)
}

export function createDefaultProviderValues(provider: TierProvider): ProviderPresetValues {
  const values: ProviderPresetValues = {}
  for (const def of PROVIDER_TIER_PRESETS[provider]) {
    values[def.id] = { ...def.defaults }
  }
  return values
}

export function createDefaultProviderPresetMap(): ProviderPresetMap {
  const map = {} as ProviderPresetMap
  for (const provider of TIER_PROVIDERS) {
    map[provider] = createDefaultProviderValues(provider)
  }
  return map
}

function mergeSaved(target: ProviderPresetValues, provider: TierProvider, saved: unknown): void {
  if (!saved || typeof saved !== 'object') return
  const savedMap = saved as Partial<Record<AccountTierPresetId, Partial<AccountTierPresetValues>>>
  for (const def of PROVIDER_TIER_PRESETS[provider]) {
    const override = savedMap[def.id]
    if (override && typeof override === 'object') {
      target[def.id] = { ...(target[def.id] as AccountTierPresetValues), ...override }
    }
  }
  if (provider === 'antigravity') {
    for (const def of PROVIDER_TIER_PRESETS.antigravity) {
      const v = target[def.id]
      if (v) v.enable_tls_fingerprint = false
    }
  }
}

/**
 * Builds the preset map from defaults plus saved overrides. v2 overrides are
 * per provider; legacy v1 overrides (one shared map) are applied to Anthropic
 * only, because that is what they were tuned for.
 */
export function loadProviderPresetMap(storage: Pick<Storage, 'getItem'> | undefined): ProviderPresetMap {
  const map = createDefaultProviderPresetMap()
  if (!storage) return map
  try {
    const raw = storage.getItem(ACCOUNT_TIER_STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<Record<TierProvider, unknown>>
      for (const provider of TIER_PROVIDERS) {
        mergeSaved(map[provider], provider, parsed?.[provider])
      }
      return map
    }
    const legacy = storage.getItem(LEGACY_ACCOUNT_TIER_STORAGE_KEY)
    if (legacy) {
      mergeSaved(map.anthropic, 'anthropic', JSON.parse(legacy))
    }
  } catch {
    // Ignore storage read errors
  }
  return map
}

export function isAnthropicSubscriptionAccount(account: Pick<AccountListItem, 'platform' | 'type'>): boolean {
  return account.platform === 'anthropic' && (account.type === 'oauth' || account.type === 'setup-token')
}

export function isBedrockAccount(account: Pick<AccountListItem, 'platform' | 'type'>): boolean {
  return account.platform === 'anthropic' && account.type === 'bedrock'
}

export type AccountPayloadKind = 'anthropic_sub' | 'bedrock' | 'antigravity' | 'standard'

export function buildBulkUpdatePayloadForKind(
  kind: AccountPayloadKind,
  values: AccountTierPresetValues
): Record<string, unknown> {
  const priority = Math.max(1, Math.round(values.priority || 1))
  const concurrency = Math.max(1, Math.round(values.concurrency || 1))
  const loadFactor = Math.max(1, Math.round(values.load_factor || concurrency))

  if (kind === 'bedrock') {
    return {
      priority,
      concurrency,
      load_factor: loadFactor
    }
  }

  if (kind === 'antigravity') {
    // Clears any stale flag left by older builds; the backend never applies the
    // TLS fingerprint to Antigravity.
    return {
      priority,
      concurrency,
      load_factor: loadFactor,
      extra: { enable_tls_fingerprint: false }
    }
  }

  if (kind === 'anthropic_sub') {
    const maxSessions = Math.max(0, Math.round(values.max_sessions || 0))
    const baseRpm = Math.max(0, Math.round(values.base_rpm || 0))
    const windowCostLimit = Math.max(0, Number(values.window_cost_limit || 0))
    return {
      priority,
      concurrency,
      load_factor: loadFactor,
      extra: {
        enable_tls_fingerprint: Boolean(values.enable_tls_fingerprint),
        session_id_masking_enabled: true,
        max_sessions: maxSessions,
        session_idle_timeout_minutes: Math.max(1, Math.round(values.session_idle_timeout_minutes || 10)),
        base_rpm: baseRpm,
        rpm_strategy: 'tiered',
        rpm_sticky_buffer: Math.max(0, Math.round(values.rpm_sticky_buffer || 0)),
        window_cost_limit: windowCostLimit,
        window_cost_sticky_reserve: Math.max(0, Number(values.window_cost_sticky_reserve || 0))
      }
    }
  }

  return {
    priority,
    concurrency,
    load_factor: loadFactor,
    extra: {
      enable_tls_fingerprint: Boolean(values.enable_tls_fingerprint)
    }
  }
}

export function classifyAccountKind(account: Pick<AccountListItem, 'platform' | 'type'>): AccountPayloadKind {
  if (isAnthropicSubscriptionAccount(account)) return 'anthropic_sub'
  if (isBedrockAccount(account)) return 'bedrock'
  if (account.platform === 'antigravity') return 'antigravity'
  return 'standard'
}

/** Matches an account against its own provider's presets only. */
export function detectAccountTierId(
  account: AccountListItem,
  presetMap: ProviderPresetMap
): AccountTierPresetId | 'custom' {
  const provider = providerForAccount(account)
  const values = presetMap[provider]
  const effLoad = account.load_factor ?? account.concurrency
  for (const def of PROVIDER_TIER_PRESETS[provider]) {
    const v = values[def.id]
    if (v && account.concurrency === v.concurrency && effLoad === v.load_factor) {
      return def.id
    }
  }
  return 'custom'
}

export function quickPresetsForAccount(account: Pick<AccountListItem, 'platform' | 'type'>): AccountTierPresetId[] {
  const provider = providerForAccount(account)
  const ids = PROVIDER_TIER_PRESETS[provider].map((p) => p.id)
  if (provider === 'grok' && account.type === 'oauth') {
    return ids.filter((id) => id !== 'tier2_api')
  }
  if (account.type === 'oauth' || account.type === 'setup-token') {
    return ids.filter((id) => id !== 'tier2_api')
  }
  return ids
}

export function shortPresetLabel(id: AccountTierPresetId): string {
  switch (id) {
    case 'warmup':
      return 'Warmup'
    case 'pro':
      return 'Pro'
    case 'max5':
      return 'Max 5x'
    case 'max20':
      return 'Max 20x'
    case 'ultra5':
      return 'Ultra 5x'
    case 'ultra20':
      return 'Ultra 20x'
    case 'ag_pro':
      return 'AI Pro'
    case 'ag_ultra':
      return 'AI Ultra'
    case 'grok_oauth':
      return 'Grok 1x'
    case 'tier2_api':
      return 'API P2'
  }
}
