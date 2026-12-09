import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import AccountsView from '../AccountsView.vue'
import AccountPlanLabel from '@/components/account/AccountPlanLabel.vue'
import PlatformTypeBadge from '@/components/common/PlatformTypeBadge.vue'

// The plan sits once, above the account name; the platform column no longer repeats it.
const { listAccounts, listWithEtag, getBatchTodayStats, getAllProxies, getAllGroups, authState } = vi.hoisted(() => ({
  listAccounts: vi.fn(),
  listWithEtag: vi.fn(),
  getBatchTodayStats: vi.fn(),
  getAllProxies: vi.fn(),
  getAllGroups: vi.fn(),
  authState: { isOwner: false }
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      list: listAccounts,
      listWithEtag,
      getBatchTodayStats,
      getUpstreamBillingProbeSettings: vi.fn().mockResolvedValue({ enabled: true, interval_minutes: 30 }),
      delete: vi.fn(),
      batchClearError: vi.fn(),
      batchRefresh: vi.fn(),
      toggleSchedulable: vi.fn()
    },
    proxies: { getAllWithCount: getAllProxies },
    groups: { getAll: getAllGroups }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn(), showInfo: vi.fn() })
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ token: 'test-token', get isOwner() { return authState.isOwner } })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key })
  }
})

const estimate = {
  plan: 'max_20x',
  full_window_usd: 540,
  window_cost_usd: 189,
  utilization: 0.35,
  window_start: '2026-12-01T10:00:00Z',
  measured_at: '2026-12-01T13:30:00Z'
}

const rows = [
  { id: 1, name: 'openai-acc', platform: 'openai', type: 'oauth', credentials: { plan_type: 'plus' } },
  { id: 2, name: 'antigravity-acc', platform: 'antigravity', type: 'oauth', credentials: { plan_type: 'Ultra' },
    extra: { load_code_assist: { paidTier: { id: 'g1-ultra-tier' } } } },
  { id: 3, name: 'antigravity-tier-only', platform: 'antigravity', type: 'oauth', credentials: {},
    extra: { load_code_assist: { currentTier: { id: 'g1-pro-tier' } } } },
  { id: 4, name: 'claude-estimated', platform: 'anthropic', type: 'oauth', credentials: {}, plan_estimate: estimate },
  { id: 5, name: 'claude-unknown', platform: 'anthropic', type: 'setup-token', credentials: {} }
]

const mountView = () =>
  mount(AccountsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
        },
        DataTable: {
          props: ['data', 'columns', 'loading'],
          template: `<div>
            <div v-for="row in (data || [])" :key="row.id" :data-row="row.id">
              <div data-cell="name"><slot name="cell-name" :row="row" :value="row.name" /></div>
              <div data-cell="platform"><slot name="cell-platform_type" :row="row" /></div>
            </div>
          </div>`
        },
        Pagination: true,
        ConfirmDialog: true,
        AccountTableActions: { template: '<div><slot name="beforeCreate" /><slot name="after" /></div>' },
        AccountTableFilters: { template: '<div></div>' },
        AccountBulkActionsBar: true,
        AccountActionMenu: true,
        ImportDataModal: true,
        ReAuthAccountModal: true,
        AccountTestModal: true,
        AccountStatsModal: true,
        ScheduledTestsPanel: true,
        SyncFromCrsModal: true,
        TempUnschedStatusModal: true,
        ErrorPassthroughRulesModal: true,
        TLSFingerprintProfilesModal: true,
        CreateAccountModal: true,
        EditAccountModal: true,
        BulkEditAccountModal: true,
        PlatformTypeBadge: true,
        AccountCapacityCell: true,
        AccountStatusIndicator: true,
        AccountTodayStatsCell: true,
        AccountGroupsCell: true,
        AccountUsageCell: true,
        Icon: true,
        teleport: true
      }
    }
  })

describe('admin AccountsView — plan label above the account name', () => {
  beforeEach(() => {
    localStorage.clear()
    for (const fn of [listAccounts, listWithEtag, getBatchTodayStats, getAllProxies, getAllGroups]) {
      fn.mockReset()
    }
    listAccounts.mockResolvedValue({ items: rows, total: rows.length, page: 1, page_size: 20, pages: 1 })
    listWithEtag.mockResolvedValue({ notModified: true, etag: null, data: null })
    getBatchTodayStats.mockResolvedValue({ stats: {} })
    getAllProxies.mockResolvedValue([])
    getAllGroups.mockResolvedValue([])
  })

  afterEach(() => {
    authState.isOwner = false
    vi.unstubAllGlobals()
  })

  for (const role of ['admin', 'owner'] as const) {
    it(`shows one plan label per platform above the name (${role})`, async () => {
      authState.isOwner = role === 'owner'
      const wrapper = mountView()
      await flushPromises()

      const nameCell = (id: number) => wrapper.find(`[data-row="${id}"] [data-cell="name"]`)
      const planText = (id: number) => nameCell(id).find('[data-testid="account-plan-label"]')

      expect(planText(1).text()).toBe('Plus')
      expect(planText(2).text()).toBe('Ultra')
      expect(planText(3).text()).toBe('Pro')
      expect(planText(4).text()).toBe('≈ Max 20x')
      expect(planText(4).attributes('data-plan-source')).toBe('estimate')
      expect(planText(5).exists()).toBe(false)

      // The label comes before the name inside the name cell.
      for (const row of rows.slice(0, 4)) {
        const html = nameCell(row.id).html()
        expect(html.indexOf('account-plan-label')).toBeLessThan(html.indexOf(row.name))
      }

      // The Claude estimate is the backend's field, passed through unchanged.
      const labels = wrapper.findAllComponents(AccountPlanLabel)
      expect(labels).toHaveLength(rows.length)
      expect(labels[3].props('estimate')).toEqual(estimate)
      expect(labels[0].props('estimate')).toBeUndefined()

      // The platform column keeps its badge (and expiry line) but not a second plan chip.
      const badges = wrapper.findAllComponents(PlatformTypeBadge)
      expect(badges).toHaveLength(rows.length)
      for (const badge of badges) {
        expect(badge.props('hidePlan')).toBe(true)
      }
      expect(badges[0].props('planType')).toBe('plus')
      for (const row of rows) {
        expect(wrapper.find(`[data-row="${row.id}"] [data-cell="platform"]`).text()).not.toMatch(/Ultra|Pro|Plus|Max/)
      }

      wrapper.unmount()
    })
  }
})
