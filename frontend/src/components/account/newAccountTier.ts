import {
  NEW_SUBSCRIPTION_ACCOUNT_TIER,
  findPresetDefinition,
  type AnthropicSubscriptionTierPayload
} from '@/constants/accountTierPresets'

/**
 * The create dialog's limit fields for an Anthropic OAuth / setup-token account,
 * in the dialog's own shape (switch + value). An empty value is null.
 */
export interface CreateFormLimits {
  priority: number
  concurrency: number
  loadFactor: number | null
  tlsFingerprintEnabled: boolean
  sessionIdMaskingEnabled: boolean
  sessionLimitEnabled: boolean
  maxSessions: number | null
  sessionIdleTimeout: number | null
  rpmLimitEnabled: boolean
  baseRpm: number | null
  rpmStrategy: 'tiered' | 'sticky_exempt'
  rpmStickyBuffer: number | null
  windowCostEnabled: boolean
  windowCostLimit: number | null
  windowCostStickyReserve: number | null
}

const positiveOrNull = (value: number): number | null => (value > 0 ? value : null)

/** Fills the dialog from a tier, so a saved account carries the tier's values. */
export function createFormLimitsFromTier(payload: AnthropicSubscriptionTierPayload): CreateFormLimits {
  const extra = payload.extra
  return {
    priority: payload.priority,
    concurrency: payload.concurrency,
    loadFactor: payload.load_factor,
    tlsFingerprintEnabled: extra.enable_tls_fingerprint,
    sessionIdMaskingEnabled: extra.session_id_masking_enabled,
    sessionLimitEnabled: extra.max_sessions > 0,
    maxSessions: positiveOrNull(extra.max_sessions),
    sessionIdleTimeout: extra.session_idle_timeout_minutes,
    rpmLimitEnabled: extra.base_rpm > 0,
    baseRpm: positiveOrNull(extra.base_rpm),
    rpmStrategy: extra.rpm_strategy,
    rpmStickyBuffer: positiveOrNull(extra.rpm_sticky_buffer),
    windowCostEnabled: extra.window_cost_limit > 0,
    windowCostLimit: positiveOrNull(extra.window_cost_limit),
    windowCostStickyReserve: positiveOrNull(extra.window_cost_sticky_reserve)
  }
}

export function sameCreateFormLimits(a: CreateFormLimits, b: CreateFormLimits): boolean {
  return (Object.keys(a) as Array<keyof CreateFormLimits>).every((key) => a[key] === b[key])
}

/**
 * The `extra` limit keys sent when creating an Anthropic OAuth / setup-token
 * account. A switched-off limit is sent as 0 so the backend keeps it off instead
 * of filling in its own default.
 */
export function buildAnthropicLimitsExtra(
  limits: CreateFormLimits,
  tlsFingerprintProfileId: number | null
): Record<string, unknown> {
  const extra: Record<string, unknown> = {}

  if (limits.windowCostEnabled && limits.windowCostLimit != null && limits.windowCostLimit > 0) {
    extra.window_cost_limit = limits.windowCostLimit
    extra.window_cost_sticky_reserve = limits.windowCostStickyReserve ?? 10
  } else {
    extra.window_cost_limit = 0
  }

  if (limits.sessionLimitEnabled && limits.maxSessions != null && limits.maxSessions > 0) {
    extra.max_sessions = limits.maxSessions
    extra.session_idle_timeout_minutes = limits.sessionIdleTimeout ?? 10
  } else {
    extra.max_sessions = 0
  }

  if (limits.rpmLimitEnabled) {
    // An empty field with the switch on falls back to the smallest plan's RPM.
    const fallbackRpm = findPresetDefinition('anthropic', NEW_SUBSCRIPTION_ACCOUNT_TIER)!.defaults.base_rpm
    extra.base_rpm = limits.baseRpm != null && limits.baseRpm > 0 ? limits.baseRpm : fallbackRpm
    extra.rpm_strategy = limits.rpmStrategy
    if (limits.rpmStickyBuffer != null && limits.rpmStickyBuffer > 0) {
      extra.rpm_sticky_buffer = limits.rpmStickyBuffer
    }
  } else {
    extra.base_rpm = 0
  }

  extra.enable_tls_fingerprint = limits.tlsFingerprintEnabled
  if (limits.tlsFingerprintEnabled && tlsFingerprintProfileId) {
    extra.tls_fingerprint_profile_id = tlsFingerprintProfileId
  }

  extra.session_id_masking_enabled = limits.sessionIdMaskingEnabled
  return extra
}
