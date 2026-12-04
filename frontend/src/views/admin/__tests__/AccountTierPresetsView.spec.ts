import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { isOwnerAllowedAdminPath } from '@/router/roleHome'
import AccountTierPresetsView from '../AccountTierPresetsView.vue'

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
    concurrency: 3,
    load_factor: 6,
    max_sessions: 3,
    base_rpm: 35,
    rpm_sticky_buffer: 8,
    window_cost_limit: 40,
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
    priority: 1,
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
    id: 70,
    name: 'OpenAI-Ultra',
    platform: 'openai',
    type: 'oauth',
    status: 'active',
    schedulable: true,
    priority: 1,
    concurrency: 8,
    load_factor: 15,
    extra: { enable_tls_fingerprint: true }
  }
]

function mountView() {
  return mount(AccountTierPresetsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        EmptyState: true,
        PlatformTypeBadge: true,
        Icon: true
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

  it('detects Warmup, Pro, and Ultra 20x tiers and applies Ultra 20x with one click', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="detected-tier-61"]').text()).toContain('presets.warmup.name')
    expect(wrapper.get('[data-testid="detected-tier-53"]').text()).toContain('presets.pro.name')
    expect(wrapper.get('[data-testid="detected-tier-70"]').text()).toContain('presets.ultra20.name')

    // One-click switch #61 from Warmup -> Ultra 20x
    await wrapper.get('[data-testid="quick-apply-61-ultra20"]').trigger('click')
    await flushPromises()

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
        window_cost_limit: 0,
        window_cost_sticky_reserve: 10
      }
    })
  })

  it('separates Anthropic and non-Anthropic payloads during batch apply with custom edited values', async () => {
    bulkUpdateMock.mockResolvedValue({ success: 1, failed: 0, results: [] })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="preset-card-max5"]').trigger('click')
    await wrapper.get('[data-testid="editor-concurrency"]').setValue('6')

    await wrapper.get('[data-testid="select-account-53"]').trigger('change')
    await wrapper.get('[data-testid="select-account-70"]').trigger('change')
    await wrapper.get('[data-testid="batch-apply-active-preset"]').trigger('click')
    await flushPromises()

    expect(bulkUpdateMock).toHaveBeenCalledTimes(2)
    expect(bulkUpdateMock).toHaveBeenNthCalledWith(
      1,
      [53],
      expect.objectContaining({
        priority: 1,
        concurrency: 6,
        load_factor: 8,
        extra: expect.objectContaining({
          max_sessions: 5,
          base_rpm: 50
        })
      })
    )
    expect(bulkUpdateMock).toHaveBeenNthCalledWith(2, [70], {
      priority: 1,
      concurrency: 6,
      load_factor: 8,
      extra: {
        enable_tls_fingerprint: true
      }
    })
  })
})
