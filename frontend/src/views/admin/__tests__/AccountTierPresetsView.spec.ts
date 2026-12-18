import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { isOwnerAllowedAdminPath } from '@/router/roleHome'
import AccountTierPresetsView from '../AccountTierPresetsView.vue'
import { formatDateTimeToMinute } from '@/utils/format'
import {
  ACCOUNT_TIER_STORAGE_KEY,
  LEGACY_V2_ACCOUNT_TIER_STORAGE_KEY,
  PROVIDER_TIER_PRESETS
} from '@/constants/accountTierPresets'

const {
  authState,
  replaceMock,
  showSuccessMock,
  showErrorMock,
  listMock,
  bulkUpdateMock
} = vi.hoisted(() => ({
  authState: {
    isAdmin: true,
    isOwner: false
  },
  replaceMock: vi.fn(),
  showSuccessMock: vi.fn(),
  showErrorMock: vi.fn(),
  listMock: vi.fn(),
  bulkUpdateMock: vi.fn()
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ replace: replaceMock })
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key })
  }
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess: showSuccessMock,
    showError: showErrorMock
  })
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      list: listMock,
      bulkUpdate: bulkUpdateMock
    }
  }
}))

const sampleAccounts = [
  {
    id: 61,
    name: 'Thai01',
    platform: 'anthropic',
    type: 'oauth',
    status: 'active',
    schedulable: true,
    priority: 1,
    concurrency: 2,
    load_factor: 2,
    max_sessions: 1,
    base_rpm: 15,
    rpm_sticky_buffer: 5,
    window_cost_limit: 10,
    enable_tls_fingerprint: true,
    session_id_masking_enabled: true
  },
  {
    id: 53,
    name: 'CPH-BG-035',
    platform: 'anthropic',
    type: 'oauth',
    status: 'active',
    schedulable: true,
    priority: 2,
    concurrency: 2,
    load_factor: 3,
    max_sessions: 2,
    base_rpm: 25,
    rpm_sticky_buffer: 5,
    window_cost_limit: 10,
    enable_tls_fingerprint: true,
    session_id_masking_enabled: true
  },
  {
    // Created by the backend before the Max 20x preset got a 5h cap.
    id: 62,
    name: 'legacy-max20',
    platform: 'anthropic',
    type: 'oauth',
    status: 'active',
    schedulable: true,
    priority: 1,
    concurrency: 8,
    load_factor: 15,
    max_sessions: 8,
    base_rpm: 80,
    rpm_sticky_buffer: 15,
    enable_tls_fingerprint: true,
    session_id_masking_enabled: true
  },
  {
    id: 63,
    name: 'anthropic-key',
    platform: 'anthropic',
    type: 'apikey',
    status: 'active',
    schedulable: true,
    priority: 2,
    concurrency: 30,
    load_factor: 60,
    extra: { enable_tls_fingerprint: true }
  },
  {
    id: 80,
    name: 'grok-sso',
    platform: 'grok',
    type: 'oauth',
    status: 'active',
    schedulable: true,
    priority: 1,
    concurrency: 1,
    load_factor: null,
    extra: { enable_tls_fingerprint: false }
  },
  {
    id: 70,
    name: 'OpenAI-Ultra',
    platform: 'openai',
    type: 'oauth',
    status: 'active',
    schedulable: true,
    priority: 1,
    concurrency: 8,
    load_factor: 15,
    extra: { enable_tls_fingerprint: false }
  },
  {
    id: 72,
    name: 'antigravity-oauth',
    platform: 'antigravity',
    type: 'oauth',
    status: 'active',
    schedulable: true,
    priority: 1,
    concurrency: 8,
    load_factor: 15,
    extra: { enable_tls_fingerprint: true }
  }
]

// The accounts API returns an estimate whole or not at all.
function planEstimate(plan: 'pro' | 'max_5x' | 'max_20x') {
  return {
    plan,
    full_window_usd: 127,
    window_cost_usd: 39.21,
    utilization: 0.31,
    window_start: '2026-12-09T15:50:00Z',
    measured_at: '2026-12-09T16:23:00Z'
  }
}

async function confirmApply(wrapper: ReturnType<typeof mountView>) {
  await wrapper.get('[data-testid="confirm-apply"]').trigger('click')
  await flushPromises()
}

function mountView() {
  return mount(AccountTierPresetsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        EmptyState: true,
        PlatformTypeBadge: true,
        Icon: true,
        ConfirmDialog: {
          props: ['show', 'title', 'message', 'confirmText'],
          emits: ['confirm', 'cancel'],
          template:
            '<div v-if="show" data-testid="confirm-dialog"><slot /><button data-testid="confirm-apply" @click="$emit(\'confirm\')" /><button data-testid="cancel-apply" @click="$emit(\'cancel\')" /></div>'
        }
      }
    }
  })
}

describe('AccountTierPresetsView (Admin-only)', () => {
  beforeEach(() => {
    authState.isAdmin = true
    authState.isOwner = false
    replaceMock.mockReset()
    showSuccessMock.mockReset()
    showErrorMock.mockReset()
    listMock.mockReset().mockResolvedValue({ items: sampleAccounts, total: sampleAccounts.length })
    bulkUpdateMock.mockReset().mockResolvedValue({ success: 1, failed: 0, results: [] })
    globalThis.localStorage?.clear()
  })

  it('blocks owner role at both router helper and view mount', async () => {
    expect(isOwnerAllowedAdminPath('/admin/account-tiers')).toBe(false)

    authState.isAdmin = false
    authState.isOwner = true
    const wrapper = mountView()
    await flushPromises()

    expect(replaceMock).toHaveBeenCalledWith('/admin/accounts')
    expect(listMock).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="account-tiers-view"]').exists()).toBe(false)
  })

  it('detects Anthropic tiers inside the Anthropic tab and applies Max 20x with one click', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="detected-tier-61"]').text()).toContain('presets.warmup.name')
    expect(wrapper.get('[data-testid="detected-tier-53"]').text()).toContain('presets.pro.name')
    // Other providers are not listed in the Anthropic tab.
    expect(wrapper.find('[data-testid="tier-account-row-70"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="tier-account-row-72"]').exists()).toBe(false)

    // Same concurrency / load factor as Max 20x but no 5h cap: not reported as Max 20x.
    expect(wrapper.get('[data-testid="detected-tier-62"]').text()).toContain('presets.custom.name')
    expect(wrapper.get('[data-testid="detected-tier-63"]').text()).toContain('presets.tier2_api.name')

    await wrapper.get('[data-testid="quick-apply-61-max20"]').trigger('click')
    await flushPromises()
    // Nothing is written before the preview is confirmed.
    expect(bulkUpdateMock).not.toHaveBeenCalled()
    const preview = wrapper.get('[data-testid="apply-preview-61"]').text()
    expect(preview).toContain('diffFields.concurrency: 2 → 8')
    expect(preview).toContain('diffFields.max_sessions: 1 → 8')
    expect(preview).toContain('diffFields.window_cost_limit: 10 → 200')
    await confirmApply(wrapper)

    expect(bulkUpdateMock).toHaveBeenCalledTimes(1)
    expect(bulkUpdateMock).toHaveBeenCalledWith([61], {
      priority: 1,
      concurrency: 8,
      load_factor: 15,
      extra: {
        enable_tls_fingerprint: true,
        session_id_masking_enabled: true,
        max_sessions: 8,
        session_idle_timeout_minutes: 10,
        base_rpm: 80,
        rpm_strategy: 'tiered',
        rpm_sticky_buffer: 15,
        window_cost_limit: 200,
        window_cost_sticky_reserve: 20
      }
    })
  })

  it('offers subscription tiers only to subscription logins and skips mismatched accounts on bulk apply', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="quick-apply-63-max20"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="quick-apply-63-tier2_api"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="quick-apply-61-tier2_api"]').exists()).toBe(false)

    await wrapper.get('[data-testid="select-account-61"]').trigger('change')
    await wrapper.get('[data-testid="select-account-63"]').trigger('change')
    await wrapper.get('[data-testid="batch-apply-active-preset"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="apply-preview-61"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="apply-preview-63"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="apply-preview-skipped"]').text()).toContain('#63')

    await confirmApply(wrapper)
    expect(bulkUpdateMock).toHaveBeenCalledTimes(1)
    expect(bulkUpdateMock).toHaveBeenCalledWith([61], expect.objectContaining({ concurrency: 8 }))
    expect(showSuccessMock).toHaveBeenCalledWith('admin.accountTiers.appliedWithSkipped')
  })

  it('hints when the plan estimate is larger than the tier an account is on', async () => {
    listMock.mockResolvedValueOnce({
      items: sampleAccounts.map((acc) => {
        if (acc.id === 53) return { ...acc, plan_estimate: planEstimate('max_5x') }
        if (acc.id === 62) return { ...acc, plan_estimate: planEstimate('max_5x') }
        if (acc.id === 61) return { ...acc, plan_estimate: planEstimate('pro') }
        return acc
      }),
      total: sampleAccounts.length
    })
    const wrapper = mountView()
    await flushPromises()

    // #53 is on Pro, estimated Max 5x.
    expect(wrapper.get('[data-testid="detected-tier-53"]').text()).toBe('admin.accountTiers.presets.pro.name')
    expect(wrapper.get('[data-testid="estimate-above-tier-53"]').text()).toBe('admin.accountTiers.estimateAboveTier')
    // #62 has custom values: no tier to compare against. #61 is on Warmup, estimated Pro.
    expect(wrapper.find('[data-testid="estimate-above-tier-62"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="estimate-above-tier-61"]').exists()).toBe(true)
    // Nothing is applied from the estimate.
    expect(bulkUpdateMock).not.toHaveBeenCalled()
  })

  it('tags every account with its approximate subscription and the date it was added, newest first', async () => {
    const items = sampleAccounts.map((acc) => {
      // #61 is on Warmup limits, #62 on custom ones: both get a tag all the same.
      if (acc.id === 61) return { ...acc, plan_estimate: planEstimate('max_5x'), created_at: '2026-12-04T06:32:00Z' }
      if (acc.id === 72) return { ...acc, credentials: { plan_type: 'g1-ultra-lite-tier' } }
      return acc
    })
    listMock.mockResolvedValueOnce({ items, total: items.length })
    const wrapper = mountView()
    await flushPromises()

    expect(listMock).toHaveBeenCalledWith(1, 100, { sort_by: 'created_at', sort_order: 'desc' })
    // Rows keep the order the list came in.
    const rowIds = wrapper.findAll('[data-testid^="tier-account-row-"]').map((row) => row.attributes('data-testid'))
    expect(rowIds).toEqual(['61', '53', '62', '63'].map((id) => `tier-account-row-${id}`))

    // Estimated Claude plan, marked as an estimate.
    const estimated = wrapper.get('[data-testid="plan-tag-61"] [data-testid="account-plan-label"]')
    expect(estimated.attributes('data-plan-source')).toBe('estimate')
    expect(estimated.text()).toBe('≈ Max 5x')
    expect(wrapper.find('[data-testid="plan-unknown-61"]').exists()).toBe(false)

    // Claude subscriptions without an estimate say so instead of showing nothing.
    for (const id of [53, 62]) {
      const unknown = wrapper.get(`[data-testid="plan-unknown-${id}"]`)
      expect(unknown.text()).toBe('admin.accountTiers.planUnknown')
      expect(unknown.attributes('title')).toBe('admin.accountTiers.planUnknownHint')
    }
    // An API key has no subscription: no tag at all.
    expect(wrapper.find('[data-testid="plan-unknown-63"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="plan-tag-63"] [data-testid="account-plan-label"]').exists()).toBe(false)

    // Date and time to the minute, in the viewer's locale and time zone.
    const added = wrapper.get('[data-testid="added-at-61"]').text()
    expect(added).toBe(formatDateTimeToMinute('2026-12-04T06:32:00Z'))
    expect(added).toMatch(/2026/)
    expect(added).toMatch(/\d{2}:32/)
    expect(wrapper.get('[data-testid="added-at-53"]').text()).toBe('—')

    // Other providers show the plan they report.
    await wrapper.get('[data-testid="provider-tab-antigravity"]').trigger('click')
    const reported = wrapper.get('[data-testid="plan-tag-72"] [data-testid="account-plan-label"]')
    expect(reported.attributes('data-plan-source')).toBe('reported')
    expect(reported.text()).toBe('Ultra')
    expect(wrapper.find('[data-testid="plan-unknown-72"]').exists()).toBe(false)
  })

  it('does nothing when the preview is cancelled', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="quick-apply-53-max5"]').trigger('click')
    await wrapper.get('[data-testid="cancel-apply"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="confirm-dialog"]').exists()).toBe(false)
    expect(bulkUpdateMock).not.toHaveBeenCalled()
  })

  it('keeps Grok OAuth single-stream', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="provider-tab-grok"]').trigger('click')
    expect(wrapper.get('[data-testid="detected-tier-80"]').text()).toContain('presets.grok_oauth.name')
    expect(wrapper.find('[data-testid="preset-card-pro"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="quick-apply-80-tier2_api"]').exists()).toBe(false)
  })

  it('has internally consistent defaults', () => {
    for (const defs of Object.values(PROVIDER_TIER_PRESETS)) {
      for (const { id, defaults: v } of defs) {
        expect(v.load_factor, id).toBeGreaterThanOrEqual(v.concurrency)
        if (v.base_rpm > 0) expect(v.rpm_sticky_buffer, id).toBeLessThan(v.base_rpm)
        if (v.window_cost_limit > 0) expect(v.window_cost_sticky_reserve, id).toBeLessThanOrEqual(v.window_cost_limit)
      }
    }
    const a = Object.fromEntries(PROVIDER_TIER_PRESETS.anthropic.map((d) => [d.id, d.defaults]))
    // Pro : Max 5x : Max 20x spend caps follow the plans' 1 : 5 : 20 capacity.
    expect(a.pro!.window_cost_limit).toBeLessThan(a.max5!.window_cost_limit)
    expect(a.max5!.window_cost_limit).toBeLessThan(a.max20!.window_cost_limit)
    // Warmup is never heavier than Pro.
    expect(a.warmup!.max_sessions).toBeLessThanOrEqual(a.pro!.max_sessions)
    expect(a.warmup!.base_rpm).toBeLessThanOrEqual(a.pro!.base_rpm)
    expect(a.warmup!.window_cost_limit).toBeLessThanOrEqual(a.pro!.window_cost_limit)
    expect(a.warmup!.load_factor).toBeLessThanOrEqual(a.pro!.load_factor)
    // Anthropic-only controls are zero for every other provider, and the
    // Claude Code TLS fingerprint starts off outside Anthropic.
    for (const provider of ['antigravity', 'openai', 'gemini', 'grok', 'other'] as const) {
      for (const { id, defaults: v } of PROVIDER_TIER_PRESETS[provider]) {
        expect([v.max_sessions, v.base_rpm, v.window_cost_limit], `${provider}.${id}`).toEqual([0, 0, 0])
        expect(v.enable_tls_fingerprint, `${provider}.${id}`).toBe(false)
      }
    }
  })

  it('keeps provider values isolated: editing Anthropic Max 5x does not change OpenAI Ultra 5x', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="preset-card-max5"]').trigger('click')
    await wrapper.get('[data-testid="editor-concurrency"]').setValue('6')
    await wrapper.get('[data-testid="select-account-53"]').trigger('change')
    await wrapper.get('[data-testid="batch-apply-active-preset"]').trigger('click')
    await flushPromises()
    await confirmApply(wrapper)

    expect(bulkUpdateMock).toHaveBeenCalledTimes(1)
    expect(bulkUpdateMock).toHaveBeenCalledWith(
      [53],
      expect.objectContaining({
        priority: 1,
        concurrency: 6,
        load_factor: 8,
        extra: expect.objectContaining({ max_sessions: 5, base_rpm: 50 })
      })
    )

    await wrapper.get('[data-testid="provider-tab-openai"]').trigger('click')
    expect(wrapper.get('[data-testid="detected-tier-70"]').text()).toContain('presets.ultra20.name')
    await wrapper.get('[data-testid="preset-card-ultra5"]').trigger('click')
    expect((wrapper.get('[data-testid="editor-concurrency"]').element as HTMLInputElement).value).toBe('5')
    // The Anthropic-only quota section is hidden outside the Anthropic tab.
    expect(wrapper.find('[data-testid="editor-max-sessions"]').exists()).toBe(false)

    await wrapper.get('[data-testid="quick-apply-70-ultra5"]').trigger('click')
    await flushPromises()
    await confirmApply(wrapper)
    expect(bulkUpdateMock).toHaveBeenLastCalledWith([70], {
      priority: 1,
      concurrency: 5,
      load_factor: 8,
      extra: { enable_tls_fingerprint: false }
    })
  })

  it('gives Antigravity its own low-concurrency presets with the TLS fingerprint locked off', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="provider-tab-antigravity"]').trigger('click')
    expect(wrapper.find('[data-testid="preset-card-max20"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="preset-card-ag_ultra"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="editor-tls-fingerprint"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="editor-tls-locked"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="detected-tier-72"]').text()).toContain('presets.custom.name')

    await wrapper.get('[data-testid="quick-apply-72-warmup"]').trigger('click')
    await flushPromises()
    await confirmApply(wrapper)
    expect(bulkUpdateMock).toHaveBeenCalledWith([72], {
      priority: 1,
      concurrency: 1,
      load_factor: 1,
      extra: { enable_tls_fingerprint: false }
    })
  })

  it('applies legacy shared (v1) saved values to Anthropic only', async () => {
    globalThis.localStorage?.setItem(
      'sub2api:admin:account_tier_presets:v1',
      JSON.stringify({ warmup: { concurrency: 4, load_factor: 7 } })
    )
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="preset-card-warmup"]').trigger('click')
    expect((wrapper.get('[data-testid="editor-concurrency"]').element as HTMLInputElement).value).toBe('4')

    await wrapper.get('[data-testid="provider-tab-antigravity"]').trigger('click')
    await wrapper.get('[data-testid="preset-card-warmup"]').trigger('click')
    expect((wrapper.get('[data-testid="editor-concurrency"]').element as HTMLInputElement).value).toBe('1')
  })

  it('migrates v2 full snapshots: untouched old defaults pick up new defaults, edits are kept, saves are diff-only', async () => {
    const oldWarmup = {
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
    const oldMax20 = {
      priority: 1,
      concurrency: 8,
      load_factor: 15,
      enable_tls_fingerprint: true,
      max_sessions: 6, // edited by the admin
      session_idle_timeout_minutes: 10,
      base_rpm: 80,
      rpm_sticky_buffer: 15,
      window_cost_limit: 0,
      window_cost_sticky_reserve: 10
    }
    globalThis.localStorage?.setItem(
      LEGACY_V2_ACCOUNT_TIER_STORAGE_KEY,
      JSON.stringify({ anthropic: { warmup: oldWarmup, max20: oldMax20 } })
    )
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="preset-card-warmup"]').trigger('click')
    expect((wrapper.get('[data-testid="editor-concurrency"]').element as HTMLInputElement).value).toBe('2')
    await wrapper.get('[data-testid="preset-card-max20"]').trigger('click')
    expect((wrapper.get('[data-testid="editor-max-sessions"]').element as HTMLInputElement).value).toBe('6')
    expect((wrapper.get('[data-testid="editor-window-cost"]').element as HTMLInputElement).value).toBe('200')

    await wrapper.get('[data-testid="save-preset-template"]').trigger('click')
    expect(JSON.parse(globalThis.localStorage!.getItem(ACCOUNT_TIER_STORAGE_KEY)!)).toEqual({
      anthropic: { max20: { max_sessions: 6 } }
    })
  })

  it('warns about internally inconsistent edits', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="preset-warnings"]').exists()).toBe(false)
    await wrapper.get('[data-testid="editor-sticky-buffer"]').setValue('90')
    await wrapper.get('[data-testid="editor-load-factor"]').setValue('4')
    const text = wrapper.get('[data-testid="preset-warnings"]').text()
    expect(text).toContain('warnings.bufferNotBelowRpm')
    expect(text).toContain('warnings.loadBelowConcurrency')
  })
})
