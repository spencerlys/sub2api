import type { AccountListItem } from '@/types'

/**
 * Tier presets are defined per provider. Each provider has its own preset list,
 * its own default values and its own saved overrides, so tuning (for example)
 * Anthropic Max 20x never changes what Antigravity accounts receive.
 *
 * Backend semantics of every field (see backend/internal/service/account.go):
 * - priority: lower value is scheduled first (filterByMinPriority).
 * - concurrency: hard cap of in-flight upstream requests (slot acquisition).
 * - load_factor: denominator of the load rate, (in-flight + waiting) * 100 / load_factor.
 *   At equal priority the lowest load rate wins; an account at >= 100% is skipped.
 *   Empty falls back to concurrency.
 * - enable_tls_fingerprint (extra): Node.js / Claude Code TLS handshake; ignored for
 *   Bedrock and Antigravity.
 * The remaining fields live in `extra` and are enforced only for Anthropic OAuth /
 * setup-token accounts:
 * - max_sessions: distinct sticky sessions allowed at once, 0 = unlimited.
 * - session_idle_timeout_minutes: idle minutes before a session frees its slot (0 -> 5).
 * - base_rpm: requests per minute before new sessions are refused, 0 = unlimited.
 * - rpm_sticky_buffer: extra RPM kept for existing sessions above base_rpm
 *   (0 -> automatic: concurrency + max_sessions, at least base_rpm / 5).
 * - window_cost_limit: USD at official list price (usage_logs.total_cost, before any
 *   rate multiplier) spent in the current 5-hour window, 0 = unlimited.
 * - window_cost_sticky_reserve: extra USD for existing sessions above the limit (0 -> 10).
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

/** v3 stores only the fields that differ from the defaults, per provider. */
export const ACCOUNT_TIER_STORAGE_KEY = 'sub2api:admin:account_tier_presets:v3'
/** v2 stored a full snapshot per provider, which froze every default at save time. */
export const LEGACY_V2_ACCOUNT_TIER_STORAGE_KEY = 'sub2api:admin:account_tier_presets:v2'
/** v1 stored one shared full snapshot for every platform; it was tuned for Anthropic. */
export const LEGACY_ACCOUNT_TIER_STORAGE_KEY = 'sub2api:admin:account_tier_presets:v1'

const NO_ANTHROPIC_CONTROLS = {
  max_sessions: 0,
  session_idle_timeout_minutes: 10,
  base_rpm: 0,
  rpm_sticky_buffer: 0,
  window_cost_limit: 0,
  window_cost_sticky_reserve: 10
}

// Anthropic: one subscription should look like one person running Claude Code.
// Window caps follow the plans' 1 : 5 : 20 ratio (10 : 45 : 200 USD per 5h, official
// price). Measured against the provider-reported 5h utilisation, a full window is
// worth roughly 27 / 135 / 550 USD, so each cap sits near one third of it.
const WARMUP: AccountTierPresetDefinition = {
  id: 'warmup',
  badgeTone: 'amber',
  defaults: {
    priority: 1,
    concurrency: 2,
    load_factor: 2,
    enable_tls_fingerprint: true,
    max_sessions: 1,
    session_idle_timeout_minutes: 10,
    base_rpm: 15,
    rpm_sticky_buffer: 5,
    window_cost_limit: 10,
    window_cost_sticky_reserve: 3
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
    window_cost_limit: 200,
    window_cost_sticky_reserve: 20
  }
}

/** Non-Anthropic providers never receive the Anthropic-only controls. */
function withoutAnthropicControls(
  def: AccountTierPresetDefinition,
  id: AccountTierPresetId = def.id,
  badgeTone: AccountTierPresetDefinition['badgeTone'] = def.badgeTone
): AccountTierPresetDefinition {
  // The built-in TLS profiles copy the Claude Code client, so other providers start with it off.
  return { id, badgeTone, defaults: { ...def.defaults, ...NO_ANTHROPIC_CONTROLS, enable_tls_fingerprint: false } }
}

const ULTRA5 = withoutAnthropicControls(MAX5, 'ultra5', 'purple')
const ULTRA20 = withoutAnthropicControls(MAX20, 'ultra20', 'fuchsia')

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
  openai: [WARMUP, PRO, ULTRA5, ULTRA20, TIER2_API].map((d) => withoutAnthropicControls(d)),
  gemini: [WARMUP, PRO, ULTRA5, ULTRA20, TIER2_API].map((d) => withoutAnthropicControls(d)),
  // Grok OAuth must stay single-stream; Pro (concurrency 2) is not offered.
  grok: [GROK_OAUTH, TIER2_API].map((d) => withoutAnthropicControls(d)),
  other: [PRO, MAX5, MAX20, TIER2_API].map((d) => withoutAnthropicControls(d))
}

export const DEFAULT_ACTIVE_PRESET: Record<TierProvider, AccountTierPresetId> = {
  anthropic: 'max20',
  antigravity: 'warmup',
  openai: 'ultra20',
  gemini: 'ultra20',
  grok: 'grok_oauth',
  other: 'tier2_api'
}

/**
 * Defaults as shipped with the v1/v2 storage formats. Saved v1/v2 snapshots
 * contain every field; a field equal to these old defaults was never edited, so
 * it is dropped on load and the current default applies instead.
 */
const LEGACY_ANTHROPIC_V2: Partial<Record<AccountTierPresetId, AccountTierPresetValues>> = {
  warmup: {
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
  },
  pro: { ...PRO.defaults },
  max5: { ...MAX5.defaults },
  max20: { ...MAX20.defaults, window_cost_limit: 0, window_cost_sticky_reserve: 10 }
}

function legacyV2Defaults(provider: TierProvider, id: AccountTierPresetId): AccountTierPresetValues | undefined {
  const a = LEGACY_ANTHROPIC_V2
  switch (provider) {
    case 'anthropic':
      return id === 'tier2_api' ? TIER2_API.defaults : a[id]
    case 'antigravity':
      return findPresetDefinition('antigravity', id)?.defaults
    case 'grok':
      return id === 'grok_oauth' ? GROK_OAUTH.defaults : id === 'tier2_api' ? TIER2_API.defaults : undefined
    default: {
      const map: Partial<Record<AccountTierPresetId, AccountTierPresetValues | undefined>> = {
        warmup: a.warmup,
        pro: a.pro,
        max5: a.max5,
        max20: a.max20,
        ultra5: a.max5,
        ultra20: a.max20,
        tier2_api: TIER2_API.defaults
      }
      return map[id]
    }
  }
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

type FieldKey = keyof AccountTierPresetValues

/**
 * Applies saved overrides. Only fields of the right type are taken; when
 * `legacyBase` is given (v1/v2 full snapshots), fields equal to the old default
 * are skipped so updated defaults reach admins who never edited them.
 */
function mergeSaved(
  target: ProviderPresetValues,
  provider: TierProvider,
  saved: unknown,
  legacyBase?: (id: AccountTierPresetId) => AccountTierPresetValues | undefined
): void {
  if (!saved || typeof saved !== 'object') return
  const savedMap = saved as Partial<Record<AccountTierPresetId, Record<string, unknown>>>
  for (const def of PROVIDER_TIER_PRESETS[provider]) {
    const override = savedMap[def.id]
    const current = target[def.id]
    if (!override || typeof override !== 'object' || !current) continue
    const base = legacyBase?.(def.id)
    for (const key of Object.keys(def.defaults) as FieldKey[]) {
      const value = override[key]
      if (typeof value !== typeof def.defaults[key]) continue
      if (typeof value === 'number' && !Number.isFinite(value)) continue
      if (base && base[key] === value) continue
      const writable: Record<string, unknown> = current as unknown as Record<string, unknown>
      writable[key] = value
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
 * Builds the preset map from defaults plus saved overrides. v3 holds per-provider
 * diffs. Legacy v2 (per-provider full snapshot) and v1 (one shared snapshot,
 * applied to Anthropic only) are read when no v3 exists.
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
    const v2 = storage.getItem(LEGACY_V2_ACCOUNT_TIER_STORAGE_KEY)
    if (v2) {
      const parsed = JSON.parse(v2) as Partial<Record<TierProvider, unknown>>
      for (const provider of TIER_PROVIDERS) {
        mergeSaved(map[provider], provider, parsed?.[provider], (id) => legacyV2Defaults(provider, id))
      }
      return map
    }
    const legacy = storage.getItem(LEGACY_ACCOUNT_TIER_STORAGE_KEY)
    if (legacy) {
      mergeSaved(map.anthropic, 'anthropic', JSON.parse(legacy), (id) => legacyV2Defaults('anthropic', id))
    }
  } catch {
    // Ignore storage read errors
  }
  return map
}

/** Serializes only the fields that differ from the defaults (v3 format). */
export function serializeProviderPresetMap(map: ProviderPresetMap): string {
  const out: Partial<Record<TierProvider, Partial<Record<AccountTierPresetId, Record<string, unknown>>>>> = {}
  for (const provider of TIER_PROVIDERS) {
    for (const def of PROVIDER_TIER_PRESETS[provider]) {
      const values = map[provider]?.[def.id]
      if (!values) continue
      const diff: Record<string, unknown> = {}
      for (const key of Object.keys(def.defaults) as FieldKey[]) {
        if (provider === 'antigravity' && key === 'enable_tls_fingerprint') continue
        if (values[key] !== def.defaults[key]) {
          diff[key] = values[key]
        }
      }
      if (Object.keys(diff).length > 0) {
        out[provider] = { ...out[provider], [def.id]: diff }
      }
    }
  }
  return JSON.stringify(out)
}

export function isAnthropicSubscriptionAccount(account: Pick<AccountListItem, 'platform' | 'type'>): boolean {
  return account.platform === 'anthropic' && (account.type === 'oauth' || account.type === 'setup-token')
}

export function isBedrockAccount(account: Pick<AccountListItem, 'platform' | 'type'>): boolean {
  return account.platform === 'anthropic' && account.type === 'bedrock'
}

/**
 * Mirrors the backend's isSubscriptionTierAccount: OAuth / setup-token logins and
 * API keys in a "coding" or "go" subscription mode.
 */
export function isSubscriptionTierAccount(
  account: Pick<AccountListItem, 'type'> & { credentials?: Record<string, unknown> | null }
): boolean {
  if (account.type === 'oauth' || account.type === 'setup-token') return true
  const mode = account.credentials?.account_mode
  return mode === 'coding' || mode === 'go'
}

export type AccountPayloadKind = 'anthropic_sub' | 'bedrock' | 'antigravity' | 'standard'

/** What a tier writes to an Anthropic OAuth / setup-token account. */
export type AnthropicSubscriptionTierPayload = {
  priority: number
  concurrency: number
  load_factor: number
  extra: {
    enable_tls_fingerprint: boolean
    session_id_masking_enabled: true
    max_sessions: number
    session_idle_timeout_minutes: number
    base_rpm: number
    rpm_strategy: 'tiered'
    rpm_sticky_buffer: number
    window_cost_limit: number
    window_cost_sticky_reserve: number
  }
}

/**
 * The single builder for Anthropic OAuth / setup-token tier values: the tier page
 * applies it to existing accounts and the create dialog starts new accounts on it.
 */
export function buildAnthropicSubscriptionTierPayload(values: AccountTierPresetValues): AnthropicSubscriptionTierPayload {
  const concurrency = Math.max(1, Math.round(values.concurrency || 1))
  return {
    priority: Math.max(1, Math.round(values.priority || 1)),
    concurrency,
    load_factor: Math.max(1, Math.round(values.load_factor || concurrency)),
    extra: {
      enable_tls_fingerprint: Boolean(values.enable_tls_fingerprint),
      session_id_masking_enabled: true,
      max_sessions: Math.max(0, Math.round(values.max_sessions || 0)),
      session_idle_timeout_minutes: Math.max(1, Math.round(values.session_idle_timeout_minutes || 10)),
      base_rpm: Math.max(0, Math.round(values.base_rpm || 0)),
      rpm_strategy: 'tiered',
      rpm_sticky_buffer: Math.max(0, Math.round(values.rpm_sticky_buffer || 0)),
      window_cost_limit: Math.max(0, Number(values.window_cost_limit || 0)),
      window_cost_sticky_reserve: Math.max(0, Number(values.window_cost_sticky_reserve || 0))
    }
  }
}

export function buildBulkUpdatePayloadForKind(
  kind: AccountPayloadKind,
  values: AccountTierPresetValues
): Record<string, unknown> {
  if (kind === 'anthropic_sub') {
    return buildAnthropicSubscriptionTierPayload(values)
  }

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

/**
 * Presets that fit the account type: subscription logins get the plan tiers,
 * pay-as-you-go keys (API key, Bedrock, Vertex...) get the Tier-2 overflow preset.
 */
export function quickPresetsForAccount(account: AccountListItem): AccountTierPresetId[] {
  const ids = PROVIDER_TIER_PRESETS[providerForAccount(account)].map((p) => p.id)
  if (!ids.includes('tier2_api')) return ids
  if (isSubscriptionTierAccount(account)) return ids.filter((id) => id !== 'tier2_api')
  return ['tier2_api']
}

export function isPresetCompatible(account: AccountListItem, presetId: AccountTierPresetId): boolean {
  return quickPresetsForAccount(account).includes(presetId)
}

/**
 * New Anthropic OAuth / setup-token accounts start on the smallest plan. Nobody
 * knows an account's plan until it has served traffic, and a larger plan's limits
 * let a Pro account run past its 5-hour allowance: the cap is only checked when a
 * request picks the account, so requests already in flight carry it over 100%.
 * Creation paths that skip the create dialog get the same built-in values from the
 * backend (backend/internal/service/anthropic_new_account_defaults.go, which a Go
 * test checks against PRO above).
 */
export const NEW_SUBSCRIPTION_ACCOUNT_TIER: AccountTierPresetId = 'pro'

/** Plan tiers an admin may start a new Anthropic OAuth / setup-token account on. */
export const NEW_SUBSCRIPTION_ACCOUNT_TIER_CHOICES: AccountTierPresetId[] = PROVIDER_TIER_PRESETS.anthropic
  .map((p) => p.id)
  .filter((id) => id !== 'tier2_api')

export interface NewAccountTier {
  presetId: AccountTierPresetId
  payload: AnthropicSubscriptionTierPayload
}

/**
 * Starting tier of a new account, or null when the platform / type keeps the create
 * dialog's own defaults (everything except Anthropic OAuth / setup-token). Admins
 * get the preset as saved on the tier page and may pick another plan tier; owners
 * always get the built-in Pro values.
 */
export function newAccountTier(
  account: Pick<AccountListItem, 'platform' | 'type'>,
  options: { isOwner: boolean; presetId?: AccountTierPresetId; presetMap?: ProviderPresetMap }
): NewAccountTier | null {
  if (!isAnthropicSubscriptionAccount(account)) return null
  const requested = options.presetId ?? NEW_SUBSCRIPTION_ACCOUNT_TIER
  const presetId =
    !options.isOwner && NEW_SUBSCRIPTION_ACCOUNT_TIER_CHOICES.includes(requested)
      ? requested
      : NEW_SUBSCRIPTION_ACCOUNT_TIER
  const builtIn = findPresetDefinition('anthropic', presetId)!.defaults
  const values = options.isOwner ? builtIn : (options.presetMap?.anthropic[presetId] ?? builtIn)
  return { presetId, payload: buildAnthropicSubscriptionTierPayload(values) }
}

/** Preset values as saved on the tier page in this browser; the built-ins when storage is unavailable. */
export function loadSavedProviderPresetMap(): ProviderPresetMap {
  let storage: Storage | undefined
  try {
    storage = globalThis.localStorage ?? undefined
  } catch {
    storage = undefined
  }
  return loadProviderPresetMap(storage)
}

const ESTIMATED_PLAN_RANK: Record<string, number | undefined> = { pro: 1, max_5x: 2, max_20x: 3 }
const TIER_PLAN_RANK: Partial<Record<AccountTierPresetId, number>> = { warmup: 0, pro: 1, max5: 2, max20: 3 }

/** True when the estimated Claude plan (pro / max_5x / max_20x) is larger than the plan tier the account is on. */
export function estimatedPlanExceedsTier(
  plan: string | null | undefined,
  tierId: AccountTierPresetId | 'custom' | undefined
): boolean {
  const planRank = plan ? ESTIMATED_PLAN_RANK[plan] : undefined
  const tierRank = tierId && tierId !== 'custom' ? TIER_PLAN_RANK[tierId] : undefined
  return planRank !== undefined && tierRank !== undefined && planRank > tierRank
}

export type TierDiffField =
  | 'priority'
  | 'concurrency'
  | 'load_factor'
  | 'enable_tls_fingerprint'
  | 'max_sessions'
  | 'base_rpm'
  | 'window_cost_limit'

export interface TierFieldChange {
  field: TierDiffField
  from: number | boolean
  to: number | boolean
}

function accountTlsEnabled(account: AccountListItem): boolean {
  return Boolean(account.enable_tls_fingerprint ?? account.extra?.enable_tls_fingerprint ?? false)
}

/**
 * Compares the account's live values with what the preset would write. Used for
 * both tier detection (no changes = that tier) and the pre-apply preview.
 */
export function diffAccountAgainstPreset(
  account: AccountListItem,
  values: AccountTierPresetValues
): TierFieldChange[] {
  const kind = classifyAccountKind(account)
  const payload = buildBulkUpdatePayloadForKind(kind, values)
  const extra = (payload.extra ?? {}) as Record<string, unknown>
  const pairs: Array<[TierDiffField, number | boolean, number | boolean]> = [
    ['priority', account.priority, payload.priority as number],
    ['concurrency', account.concurrency, payload.concurrency as number],
    ['load_factor', account.load_factor || account.concurrency, payload.load_factor as number]
  ]
  if (kind === 'anthropic_sub' || kind === 'standard') {
    pairs.push(['enable_tls_fingerprint', accountTlsEnabled(account), Boolean(extra.enable_tls_fingerprint)])
  }
  if (kind === 'anthropic_sub') {
    pairs.push(
      ['max_sessions', account.max_sessions ?? 0, extra.max_sessions as number],
      ['base_rpm', account.base_rpm ?? 0, extra.base_rpm as number],
      ['window_cost_limit', account.window_cost_limit ?? 0, extra.window_cost_limit as number]
    )
  }
  return pairs.filter(([, from, to]) => from !== to).map(([field, from, to]) => ({ field, from, to }))
}

/** Matches an account against the compatible presets of its own provider. */
export function detectAccountTierId(
  account: AccountListItem,
  presetMap: ProviderPresetMap
): AccountTierPresetId | 'custom' {
  const values = presetMap[providerForAccount(account)]
  for (const id of quickPresetsForAccount(account)) {
    const v = values[id]
    if (v && diffAccountAgainstPreset(account, v).length === 0) {
      return id
    }
  }
  return 'custom'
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
