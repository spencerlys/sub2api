import type { AccountListItem } from '@/types'

export type AccountTierPresetId =
  | 'warmup'
  | 'pro'
  | 'max5'
  | 'max20'
  | 'ultra5'
  | 'ultra20'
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

export const ACCOUNT_TIER_STORAGE_KEY = 'sub2api:admin:account_tier_presets:v1'

export const DEFAULT_ACCOUNT_TIER_PRESETS: AccountTierPresetDefinition[] = [
  {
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
  },
  {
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
  },
  {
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
  },
  {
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
  },
  {
    id: 'ultra5',
    badgeTone: 'purple',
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
  },
  {
    id: 'ultra20',
    badgeTone: 'fuchsia',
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
  },
  {
    id: 'grok_oauth',
    badgeTone: 'zinc',
    defaults: {
      priority: 1,
      concurrency: 1,
      load_factor: 1,
      enable_tls_fingerprint: true,
      max_sessions: 0,
      session_idle_timeout_minutes: 10,
      base_rpm: 0,
      rpm_sticky_buffer: 0,
      window_cost_limit: 0,
      window_cost_sticky_reserve: 10
    }
  },
  {
    id: 'tier2_api',
    badgeTone: 'teal',
    defaults: {
      priority: 2,
      concurrency: 30,
      load_factor: 60,
      enable_tls_fingerprint: true,
      max_sessions: 0,
      session_idle_timeout_minutes: 10,
      base_rpm: 0,
      rpm_sticky_buffer: 0,
      window_cost_limit: 0,
      window_cost_sticky_reserve: 10
    }
  }
]

export function createDefaultPresetMap(): Record<AccountTierPresetId, AccountTierPresetValues> {
  const map = {} as Record<AccountTierPresetId, AccountTierPresetValues>
  for (const item of DEFAULT_ACCOUNT_TIER_PRESETS) {
    map[item.id] = { ...item.defaults }
  }
  return map
}

export function isAnthropicSubscriptionAccount(account: Pick<AccountListItem, 'platform' | 'type'>): boolean {
  return account.platform === 'anthropic' && (account.type === 'oauth' || account.type === 'setup-token')
}

export function isBedrockAccount(account: Pick<AccountListItem, 'platform' | 'type'>): boolean {
  return account.platform === 'anthropic' && account.type === 'bedrock'
}

export function buildBulkUpdatePayloadForKind(
  kind: 'anthropic_sub' | 'bedrock' | 'standard',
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

export function classifyAccountKind(
  account: Pick<AccountListItem, 'platform' | 'type'>
): 'anthropic_sub' | 'bedrock' | 'standard' {
  if (isAnthropicSubscriptionAccount(account)) return 'anthropic_sub'
  if (isBedrockAccount(account)) return 'bedrock'
  return 'standard'
}

export function detectAccountTierId(
  account: AccountListItem,
  presets: Record<AccountTierPresetId, AccountTierPresetValues>
): AccountTierPresetId | 'custom' {
  const effLoad = account.load_factor ?? account.concurrency
  if (account.platform === 'grok' && account.type === 'oauth' && account.concurrency === 1) {
    return 'grok_oauth'
  }
  if (account.concurrency === presets.tier2_api.concurrency && effLoad === presets.tier2_api.load_factor) {
    return 'tier2_api'
  }
  if (account.concurrency === presets.warmup.concurrency && effLoad === presets.warmup.load_factor) {
    return 'warmup'
  }
  if (account.concurrency === presets.pro.concurrency && effLoad === presets.pro.load_factor) {
    return 'pro'
  }

  const prefersUltraLabel =
    account.platform === 'openai' || account.platform === 'gemini' || account.platform === 'antigravity'

  if (account.concurrency === presets.max5.concurrency && effLoad === presets.max5.load_factor) {
    return prefersUltraLabel ? 'ultra5' : 'max5'
  }
  if (account.concurrency === presets.max20.concurrency && effLoad === presets.max20.load_factor) {
    return prefersUltraLabel ? 'ultra20' : 'max20'
  }
  return 'custom'
}

export function quickPresetsForAccount(account: Pick<AccountListItem, 'platform' | 'type'>): AccountTierPresetId[] {
  if (account.platform === 'grok' && account.type === 'oauth') {
    return ['grok_oauth', 'pro']
  }
  if (account.platform === 'anthropic' && (account.type === 'oauth' || account.type === 'setup-token')) {
    return ['warmup', 'pro', 'max5', 'max20', 'ultra20']
  }
  if (
    (account.platform === 'openai' || account.platform === 'gemini' || account.platform === 'antigravity') &&
    account.type === 'oauth'
  ) {
    return ['warmup', 'pro', 'ultra5', 'ultra20']
  }
  if (account.platform === 'kimi' || account.platform === 'zhipu' || account.platform === 'opencode_go') {
    return ['pro', 'max5', 'max20', 'tier2_api']
  }
  return ['tier2_api', 'max20', 'pro']
}
