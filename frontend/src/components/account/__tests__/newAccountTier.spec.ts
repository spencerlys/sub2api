import { describe, expect, it } from 'vitest'
import {
  ACCOUNT_TIER_STORAGE_KEY,
  NEW_SUBSCRIPTION_ACCOUNT_TIER,
  NEW_SUBSCRIPTION_ACCOUNT_TIER_CHOICES,
  buildBulkUpdatePayloadForKind,
  estimatedPlanExceedsTier,
  findPresetDefinition,
  loadProviderPresetMap,
  newAccountTier
} from '@/constants/accountTierPresets'
import type { AccountPlatform, AccountType } from '@/types'
import { buildAnthropicLimitsExtra, createFormLimitsFromTier } from '../newAccountTier'

function storageWith(saved: unknown): Pick<Storage, 'getItem'> {
  return { getItem: (key: string) => (key === ACCOUNT_TIER_STORAGE_KEY ? JSON.stringify(saved) : null) }
}

const customisedPro = loadProviderPresetMap(
  storageWith({ anthropic: { pro: { concurrency: 3, window_cost_limit: 12 } } })
)

const builtInPro = {
  priority: 2,
  concurrency: 2,
  load_factor: 3,
  extra: {
    enable_tls_fingerprint: true,
    session_id_masking_enabled: true,
    max_sessions: 2,
    session_idle_timeout_minutes: 10,
    base_rpm: 25,
    rpm_strategy: 'tiered',
    rpm_sticky_buffer: 5,
    window_cost_limit: 10,
    window_cost_sticky_reserve: 3
  }
}

describe('newAccountTier', () => {
  it('starts Anthropic OAuth and setup-token accounts on the built-in Pro tier', () => {
    expect(NEW_SUBSCRIPTION_ACCOUNT_TIER).toBe('pro')
    for (const type of ['oauth', 'setup-token'] as AccountType[]) {
      const tier = newAccountTier({ platform: 'anthropic', type }, { isOwner: false })
      expect(tier?.presetId).toBe('pro')
      expect(tier?.payload).toEqual(builtInPro)
    }
  })

  it('writes exactly what the tier page would apply for the same preset', () => {
    const map = loadProviderPresetMap(undefined)
    for (const id of NEW_SUBSCRIPTION_ACCOUNT_TIER_CHOICES) {
      const tier = newAccountTier({ platform: 'anthropic', type: 'oauth' }, { isOwner: false, presetId: id, presetMap: map })
      expect(tier?.payload).toEqual(buildBulkUpdatePayloadForKind('anthropic_sub', map.anthropic[id]!))
    }
    const saved = newAccountTier({ platform: 'anthropic', type: 'oauth' }, { isOwner: false, presetMap: customisedPro })
    expect(saved?.payload).toEqual(buildBulkUpdatePayloadForKind('anthropic_sub', customisedPro.anthropic.pro!))
  })

  it('uses the admin saved override of the Pro preset', () => {
    const tier = newAccountTier({ platform: 'anthropic', type: 'setup-token' }, { isOwner: false, presetMap: customisedPro })
    expect(tier?.payload.concurrency).toBe(3)
    expect(tier?.payload.extra.window_cost_limit).toBe(12)
    // Fields the admin left alone stay on the built-in values.
    expect(tier?.payload.extra.max_sessions).toBe(2)
    expect(tier?.payload.extra.base_rpm).toBe(25)
  })

  it('lets admins pick another plan tier but never a non-plan preset', () => {
    const max5 = newAccountTier({ platform: 'anthropic', type: 'oauth' }, { isOwner: false, presetId: 'max5' })
    expect(max5?.presetId).toBe('max5')
    expect(max5?.payload).toMatchObject({ priority: 1, concurrency: 5, load_factor: 8 })
    expect(max5?.payload.extra).toMatchObject({ max_sessions: 5, base_rpm: 50, window_cost_limit: 45 })

    const tier2 = newAccountTier({ platform: 'anthropic', type: 'oauth' }, { isOwner: false, presetId: 'tier2_api' })
    expect(tier2?.presetId).toBe('pro')
    expect(NEW_SUBSCRIPTION_ACCOUNT_TIER_CHOICES).toEqual(['warmup', 'pro', 'max5', 'max20'])
  })

  it('gives owners the built-in Pro values with no choice and no saved overrides', () => {
    const tier = newAccountTier(
      { platform: 'anthropic', type: 'oauth' },
      { isOwner: true, presetId: 'max20', presetMap: customisedPro }
    )
    expect(tier?.presetId).toBe('pro')
    expect(tier?.payload).toEqual(builtInPro)
  })

  it('leaves every other platform and account type to its existing defaults', () => {
    const others: Array<[AccountPlatform, AccountType]> = [
      ['anthropic', 'apikey'],
      ['anthropic', 'bedrock'],
      ['anthropic', 'service_account'],
      ['openai', 'oauth'],
      ['openai', 'apikey'],
      ['gemini', 'oauth'],
      ['antigravity', 'oauth'],
      ['grok', 'oauth']
    ]
    for (const [platform, type] of others) {
      expect(newAccountTier({ platform, type }, { isOwner: false })).toBeNull()
      expect(newAccountTier({ platform, type }, { isOwner: true })).toBeNull()
    }
  })
})

describe('create dialog limits', () => {
  it('round-trips every plan tier into the extra the account is created with', () => {
    for (const id of NEW_SUBSCRIPTION_ACCOUNT_TIER_CHOICES) {
      const payload = newAccountTier({ platform: 'anthropic', type: 'oauth' }, { isOwner: false, presetId: id })!.payload
      const limits = createFormLimitsFromTier(payload)
      expect(limits).toMatchObject({
        priority: payload.priority,
        concurrency: payload.concurrency,
        loadFactor: payload.load_factor
      })
      expect(buildAnthropicLimitsExtra(limits, null)).toEqual(payload.extra)
    }
  })

  it('sends switched-off limits as 0 so the backend does not fill in its own', () => {
    const limits = {
      ...createFormLimitsFromTier(newAccountTier({ platform: 'anthropic', type: 'oauth' }, { isOwner: false })!.payload),
      windowCostEnabled: false,
      sessionLimitEnabled: false,
      rpmLimitEnabled: false,
      tlsFingerprintEnabled: false
    }
    expect(buildAnthropicLimitsExtra(limits, 7)).toEqual({
      window_cost_limit: 0,
      max_sessions: 0,
      base_rpm: 0,
      enable_tls_fingerprint: false,
      session_id_masking_enabled: true
    })
  })

  it('falls back to the Pro RPM when the RPM switch is on but the field is empty', () => {
    const limits = {
      ...createFormLimitsFromTier(newAccountTier({ platform: 'anthropic', type: 'oauth' }, { isOwner: false, presetId: 'max20' })!.payload),
      baseRpm: null
    }
    expect(buildAnthropicLimitsExtra(limits, 4)).toMatchObject({
      base_rpm: findPresetDefinition('anthropic', 'pro')!.defaults.base_rpm,
      tls_fingerprint_profile_id: 4
    })
  })
})

describe('estimatedPlanExceedsTier', () => {
  it('flags an estimate above the plan tier the account is on', () => {
    expect(estimatedPlanExceedsTier('max_5x', 'pro')).toBe(true)
    expect(estimatedPlanExceedsTier('max_20x', 'max5')).toBe(true)
    expect(estimatedPlanExceedsTier('pro', 'warmup')).toBe(true)
  })

  it('stays quiet when the tier is large enough or cannot be compared', () => {
    expect(estimatedPlanExceedsTier('pro', 'pro')).toBe(false)
    expect(estimatedPlanExceedsTier('max_5x', 'max20')).toBe(false)
    expect(estimatedPlanExceedsTier('max_20x', 'custom')).toBe(false)
    expect(estimatedPlanExceedsTier('max_20x', 'tier2_api')).toBe(false)
    expect(estimatedPlanExceedsTier(undefined, 'pro')).toBe(false)
    expect(estimatedPlanExceedsTier('team', 'pro')).toBe(false)
  })
})
