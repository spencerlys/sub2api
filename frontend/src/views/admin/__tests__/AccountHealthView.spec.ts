import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import type {
  AccountHealthItem,
  AccountHealthResponse,
  AccountHealthWindow,
  AccountHealthWindows
} from '@/api/admin/accountHealth'

const {
  getAccountHealth,
  getInternalUsers,
  updateInternalUsers,
  showError,
  showSuccess,
  listUsers,
  getMyOwnerSettlement,
  getOwnerSettlements,
  authState
} = vi.hoisted(() => ({
  getAccountHealth: vi.fn(),
  getInternalUsers: vi.fn(),
  updateInternalUsers: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
  listUsers: vi.fn(),
  getMyOwnerSettlement: vi.fn(),
  getOwnerSettlements: vi.fn(),
  authState: { isOwner: false, isAdmin: true }
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accountHealth: { getAccountHealth, getInternalUsers, updateInternalUsers },
    users: { list: listUsers },
    finance: { getMyOwnerSettlement, getOwnerSettlements }
  }
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError, showSuccess })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key })
  }
})

import AccountHealthView from '../AccountHealthView.vue'

function win(official: number, overrides: Partial<AccountHealthWindow> = {}): AccountHealthWindow {
  return {
    requests: Math.round(official * 10),
    tokens_in: 1000,
    tokens_out: 200,
    tokens_cache: 3000,
    official_cost: official,
    earnings: official / 2,
    cost: official * 0.6,
    account_cost: official * 0.5,
    ...overrides
  }
}

// Five windows growing with their length, so the 30d column is the largest.
function windows(perDay: number): AccountHealthWindows {
  return { '1d': win(perDay / 2), '24h': win(perDay), '7d': win(perDay * 7), '14d': win(perDay * 14), '30d': win(perDay * 30) }
}

function healthItem(overrides: Partial<AccountHealthItem> = {}): AccountHealthItem {
  return {
    id: 1,
    name: 'claude-a',
    platform: 'anthropic',
    type: 'oauth',
    status: 'active',
    schedulable: true,
    rate_limit_reset_at: null,
    overload_until: null,
    temp_unschedulable_until: null,
    rate_limited: false,
    overloaded: false,
    temp_unschedulable: false,
    error_message: '',
    requests_ok: 100,
    errors_total: 0,
    errors: { rate_limit: 0, overloaded: 0, auth: 0, upstream_5xx: 0, timeout: 0, other: 0 },
    error_rate: 0,
    ttft_p50_ms: 850,
    ttft_p95_ms: 2400,
    duration_p50_ms: 12000,
    tokens_in: 120000,
    tokens_out: 3400,
    tokens_cache: 5000,
    cost: 1.25,
    official_cost: 2.5,
    earnings: 0.75,
    pending_requests: 0,
    account_cost: 1,
    owner_user_id: 4,
    owner_email: 'owner@example.com',
    owner_username: 'own',
    last_success_at: '2026-10-30T00:00:00Z',
    last_error_at: null,
    last_error_category: '',
    last_error_status: null,
    windows: windows(10),
    ...overrides
  }
}

function response(
  items: AccountHealthItem[],
  extra: Partial<AccountHealthResponse> = {}
): AccountHealthResponse {
  return {
    range: '24h',
    start_time: '2026-10-29T00:00:00Z',
    end_time: '2026-10-30T00:00:00Z',
    timezone: 'UTC',
    internal_usage: { available: false, excluded: false },
    items,
    ...extra
  }
}

const wrappers: ReturnType<typeof mount>[] = []

function mountView() {
  const wrapper = mount(AccountHealthView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        RouterLink: { props: ['to'], template: '<a :data-to="to"><slot /></a>' },
        'router-link': { props: ['to'], template: '<a :data-to="to"><slot /></a>' },
        Teleport: true
      }
    }
  })
  wrappers.push(wrapper)
  return wrapper
}

describe('admin AccountHealthView', () => {
  beforeEach(() => {
    getAccountHealth.mockReset()
    getInternalUsers.mockReset()
    getInternalUsers.mockResolvedValue({ user_ids: [], users: [], max: 100 })
    updateInternalUsers.mockReset()
    showError.mockReset()
    showSuccess.mockReset()
    listUsers.mockReset()
    listUsers.mockResolvedValue({ items: [{ id: 4, email: 'owner@example.com', username: 'own' }], total: 1 })
    getMyOwnerSettlement.mockReset()
    getMyOwnerSettlement.mockResolvedValue({
      range: 'this_month',
      timezone: 'UTC',
      start_time: '',
      end_time: '',
      requests: 5,
      official_cost: 9,
      earnings: 3,
      pending_requests: 0,
      earnings_all_time: 6,
      paid_total: 2,
      unpaid: 4,
      ledger: null
    })
    getOwnerSettlements.mockReset()
    getOwnerSettlements.mockResolvedValue({
      range: 'this_month',
      timezone: 'UTC',
      start_time: '',
      end_time: '',
      ledger: null,
      items: [],
      totals: null
    })
    authState.isOwner = false
    authState.isAdmin = true
  })

  afterEach(() => {
    wrappers.splice(0).forEach((wrapper) => wrapper.unmount())
  })

  it('asks for every window in one call, leaving internal usage out by default', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem()]))
    mountView()
    await flushPromises()

    expect(getAccountHealth).toHaveBeenCalledTimes(1)
    expect(getAccountHealth).toHaveBeenCalledWith({ range: '24h', ownerUserId: null, excludeInternal: true, windows: true })
  })

  it('renders one cell per window with Today first and a total row', async () => {
    getAccountHealth.mockResolvedValue(
      response([healthItem({ id: 1, name: 'claude-a', windows: windows(10) }), healthItem({ id: 2, name: 'claude-b', windows: windows(30) })])
    )
    const wrapper = mountView()
    await flushPromises()

    const headers = wrapper.findAll('[data-testid^="account-health-col-"]').map((h) => h.attributes('data-testid'))
    expect(headers).toEqual([
      'account-health-col-1d',
      'account-health-col-24h',
      'account-health-col-7d',
      'account-health-col-14d',
      'account-health-col-30d'
    ])
    expect(wrapper.get('[data-testid="account-health-cell-1-24h"]').text()).toContain('$10.00')
    expect(wrapper.get('[data-testid="account-health-cell-1-1d"]').text()).toContain('$5.00')
    expect(wrapper.get('[data-testid="account-health-cell-2-30d"]').text()).toContain('$900.00')
    // 30d: 300 + 900
    expect(wrapper.get('[data-testid="account-health-total-30d"]').text()).toContain('$1,200')
    // Busiest account first.
    const rows = wrapper.findAll('[data-testid^="account-health-row-"]').map((r) => r.attributes('data-testid'))
    expect(rows).toEqual(['account-health-row-2', 'account-health-row-1'])
    expect(wrapper.find('a[data-to="/admin/accounts"]').text()).toBe('claude-b')
  })

  it('switches the measure without refetching', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem({ windows: windows(10) })]))
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="account-health-measure-requests"]').trigger('click')
    // 24h requests = 10 * 10
    expect(wrapper.get('[data-testid="account-health-cell-1-24h"]').text()).toContain('100')
    expect(wrapper.get('[data-testid="account-health-cell-1-24h"]').text()).not.toContain('$')

    await wrapper.get('[data-testid="account-health-measure-earnings"]').trigger('click')
    expect(wrapper.get('[data-testid="account-health-cell-1-24h"]').text()).toContain('$5.00')

    await wrapper.get('[data-testid="account-health-measure-tokens"]').trigger('click')
    expect(wrapper.get('[data-testid="account-health-cell-1-24h"]').text()).toContain('4,200')
    expect(getAccountHealth).toHaveBeenCalledTimes(1)
  })

  it('shows current status with its reason', async () => {
    getAccountHealth.mockResolvedValue(
      response([
        healthItem({ id: 1 }),
        healthItem({ id: 2, requests_ok: 90, errors_total: 10, error_rate: 0.1 }),
        healthItem({ id: 3, rate_limited: true, rate_limit_reset_at: '2099-10-30T01:00:00Z' }),
        healthItem({ id: 4, status: 'error', error_message: 'token revoked' }),
        healthItem({ id: 5, schedulable: false }),
        healthItem({ id: 6, requests_ok: 0, errors_total: 0, error_rate: 0 })
      ])
    )
    const wrapper = mountView()
    await flushPromises()

    const now = (id: number) => wrapper.get(`[data-testid="account-health-now-${id}"]`)
    expect(now(1).attributes('data-health')).toBe('healthy')
    expect(now(1).attributes('data-reason')).toBe('none')
    expect(now(2).attributes('data-health')).toBe('degraded')
    expect(now(2).attributes('data-reason')).toBe('error_rate')
    expect(now(3).attributes('data-reason')).toBe('rate_limit')
    expect(now(3).text()).toContain('admin.accountHealth.now.rate_limit')
    expect(now(4).attributes('data-health')).toBe('failing')
    expect(now(4).text()).toContain('token revoked')
    expect(now(5).attributes('data-reason')).toBe('paused')
    expect(now(6).attributes('data-reason')).toBe('no_traffic')
  })

  it('keeps health detail behind an expander and refetches when the detail window changes', async () => {
    getAccountHealth.mockResolvedValue(
      response([
        healthItem({
          id: 3,
          requests_ok: 70,
          errors_total: 30,
          error_rate: 0.3,
          errors: { rate_limit: 0, overloaded: 0, auth: 25, upstream_5xx: 5, timeout: 0, other: 0 }
        })
      ])
    )
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="account-health-detail-3"]').exists()).toBe(false)
    await wrapper.get('[data-testid="account-health-expand-3"]').trigger('click')
    expect(wrapper.get('[data-testid="account-health-error-rate-3"]').text()).toContain('30%')
    const breakdown = wrapper.get('[data-testid="account-health-breakdown-3"]').text()
    expect(breakdown).toContain('admin.accountHealth.errorCategory.auth')
    expect(breakdown).toContain('25')
    expect(breakdown).not.toContain('admin.accountHealth.errorCategory.timeout')

    getAccountHealth.mockResolvedValue(response([healthItem({ id: 3, name: 'only-7d' })], { range: '7d' }))
    await wrapper.get('[data-testid="account-health-range"]').setValue('7d')
    await flushPromises()
    expect(getAccountHealth).toHaveBeenLastCalledWith({ range: '7d', ownerUserId: null, excludeInternal: true, windows: true })
    expect(wrapper.text()).toContain('only-7d')

    await wrapper.get('[data-testid="account-health-refresh"]').trigger('click')
    await flushPromises()
    expect(getAccountHealth).toHaveBeenCalledTimes(3)
  })

  it('offers today as a detail window', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem()]))
    const wrapper = mountView()
    await flushPromises()
    const options = wrapper.findAll('[data-testid="account-health-range"] option').map((o) => o.attributes('value'))
    expect(options).toEqual(['1h', '1d', '24h', '7d'])
  })

  it('groups admin rows by owner with subtotals, unowned last', async () => {
    getAccountHealth.mockResolvedValue(
      response([
        healthItem({ id: 1, windows: windows(10) }),
        healthItem({ id: 2, owner_user_id: 6, owner_email: 'solo@example.com', owner_username: '', windows: windows(40) }),
        healthItem({ id: 3, owner_user_id: null, owner_email: '', owner_username: '', windows: windows(99) }),
        healthItem({ id: 4, windows: windows(5) })
      ])
    )
    const wrapper = mountView()
    await flushPromises()

    const groups = wrapper.findAll('tr[data-testid^="account-health-group-"]').map((g) => g.attributes('data-testid'))
    expect(groups).toEqual(['account-health-group-6', 'account-health-group-4', 'account-health-group-none'])
    expect(wrapper.get('[data-testid="account-health-group-4"]').text()).toContain('owner@example.com (own)')
    expect(wrapper.get('[data-testid="account-health-group-none"]').text()).toContain('admin.accountHealth.unowned')
    // Owner 4: 30d = 300 + 150
    expect(wrapper.get('[data-testid="account-health-group-4-30d"]').text()).toContain('$450.00')
    // Grouped rows do not repeat the owner on every line.
    expect(wrapper.find('[data-testid="account-health-owner-1"]').exists()).toBe(false)
  })

  it('filters by owner and then labels nothing per row', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem({ id: 1 })]))
    const wrapper = mountView()
    await flushPromises()

    expect(listUsers).toHaveBeenCalledWith(1, 1000, { role: 'owner' })
    await wrapper.get('[data-testid="owner-select"]').setValue('4')
    await flushPromises()
    expect(getAccountHealth).toHaveBeenLastCalledWith({ range: '24h', ownerUserId: 4, excludeInternal: true, windows: true })
    expect(wrapper.find('[data-testid="account-health-group-4"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-health-owner-1"]').exists()).toBe(false)
    expect(getOwnerSettlements).toHaveBeenLastCalledWith({ range: 'this_month' }, 4)
  })

  it('shows admins billed amounts and account cost in the detail', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem({ id: 1, cost: 1.25, official_cost: 2.5, earnings: 0.75, account_cost: 1 })]))
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-testid="account-health-expand-1"]').trigger('click')

    expect(wrapper.get('[data-testid="account-health-billed-1"]').text()).toBe('$1.25')
    expect(wrapper.get('[data-testid="account-health-official-1"]').text()).toBe('$2.50')
    expect(wrapper.get('[data-testid="account-health-earnings-1"]').text()).toBe('$0.75')
    expect(wrapper.find('[data-testid="owner-settlement-panel"]').exists()).toBe(true)
  })

  it('shows the internal usage left out and a reconcile note when the exclusion is on', async () => {
    getInternalUsers.mockResolvedValue({ user_ids: [11, 12], users: [], max: 100 })
    getAccountHealth.mockResolvedValue(
      response([healthItem()], {
        internal_usage: { available: true, excluded: true },
        excluded: windows(2)
      })
    )
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="account-health-excluded-row"]').text()).toContain('admin.accountHealth.exclude.excludedRowAdmin')
    expect(wrapper.get('[data-testid="account-health-excluded-24h"]').text()).toContain('+$2.00')
    expect(wrapper.find('[data-testid="account-health-reconcile-note"]').exists()).toBe(true)

    getAccountHealth.mockResolvedValue(response([healthItem()], { internal_usage: { available: true, excluded: false } }))
    await wrapper.get('[data-testid="account-health-exclude-toggle"]').trigger('click')
    await flushPromises()
    expect(getAccountHealth).toHaveBeenLastCalledWith({ range: '24h', ownerUserId: null, excludeInternal: false, windows: true })
    expect(wrapper.find('[data-testid="account-health-excluded-row"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-health-reconcile-note"]').exists()).toBe(false)
  })

  it('hides the left-out row when nothing was left out', async () => {
    getAccountHealth.mockResolvedValue(
      response([healthItem()], {
        internal_usage: { available: true, excluded: true },
        excluded: { '1d': win(0, { requests: 0, earnings: 0 }), '30d': win(0, { requests: 0, earnings: 0 }) }
      })
    )
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('[data-testid="account-health-excluded-row"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-health-reconcile-note"]').exists()).toBe(false)
  })

  it('lets admins set up the list while it is empty, without switching anything', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem()]))
    const wrapper = mountView()
    await flushPromises()

    const toggle = wrapper.get('[data-testid="account-health-exclude-toggle"]')
    expect(toggle.attributes('aria-disabled')).toBe('true')
    await toggle.trigger('click')
    await flushPromises()
    expect(getAccountHealth).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="account-health-edit-internal"]').text()).toBe('admin.accountHealth.exclude.chooseUsers')
  })

  it('saves the internal user list from the page', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem()]))
    updateInternalUsers.mockResolvedValue({ user_ids: [11, 12], users: [], max: 100 })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="account-health-edit-internal"]').trigger('click')
    await flushPromises()
    const input = wrapper.get('[data-testid="account-health-internal-ids"]')
    await input.setValue('12, 11 12')
    await wrapper.get('[data-testid="account-health-internal-save"]').trigger('click')
    await flushPromises()

    expect(updateInternalUsers).toHaveBeenCalledWith([12, 11])
    expect(showSuccess).toHaveBeenCalledWith('admin.accountHealth.internalUsers.saved')
    // Saving reloads the usage with the new list.
    expect(getAccountHealth).toHaveBeenCalledTimes(2)

    await wrapper.get('[data-testid="account-health-edit-internal"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="account-health-internal-ids"]').setValue('12, abc')
    expect(wrapper.get('[data-testid="account-health-internal-save"]').attributes('disabled')).toBeDefined()
  })

  it('gives owners their own accounts only, without admin fields or the internal list', async () => {
    authState.isOwner = true
    authState.isAdmin = false
    const ownerWindows = windows(10)
    for (const w of Object.values(ownerWindows)) {
      delete w.cost
      delete w.account_cost
    }
    const ownerRow: Partial<AccountHealthItem> = healthItem({ windows: ownerWindows })
    for (const key of ['cost', 'account_cost', 'owner_user_id', 'owner_email', 'owner_username'] as const) delete ownerRow[key]
    getAccountHealth.mockResolvedValue(
      response([ownerRow as AccountHealthItem], {
        internal_usage: { available: true, excluded: true },
        excluded: windows(1)
      })
    )
    const wrapper = mountView()
    await flushPromises()

    expect(getAccountHealth).toHaveBeenCalledWith({ range: '24h', ownerUserId: null, excludeInternal: true, windows: true })
    expect(getInternalUsers).not.toHaveBeenCalled()
    expect(listUsers).not.toHaveBeenCalled()
    expect(getOwnerSettlements).not.toHaveBeenCalled()
    expect(getMyOwnerSettlement).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="owner-earnings-card"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="owner-select"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="owner-settlement-panel"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-health-edit-internal"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-health-internal-users-dialog"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-health-owner-1"]').exists()).toBe(false)
    expect(wrapper.find('tr[data-testid^="account-health-group-"]').exists()).toBe(false)

    // Neutral wording for owners.
    expect(wrapper.text()).toContain('admin.accountHealth.exclude.labelOwner')
    expect(wrapper.text()).not.toContain('admin.accountHealth.exclude.labelAdmin')
    expect(wrapper.get('[data-testid="account-health-excluded-row"]').text()).toContain('admin.accountHealth.exclude.excludedRowOwner')

    await wrapper.get('[data-testid="account-health-expand-1"]').trigger('click')
    expect(wrapper.find('[data-testid="account-health-billed-1"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="account-health-official-1"]').text()).toBe('$2.50')
    expect(wrapper.get('[data-testid="account-health-earnings-1"]').text()).toBe('$0.75')
    expect(wrapper.text()).not.toContain('admin.accountHealth.health.billed')
    expect(wrapper.text()).not.toContain('admin.accountHealth.health.accountCost')
  })

  it('hides the switch from owners when there is nothing to leave out', async () => {
    authState.isOwner = true
    authState.isAdmin = false
    getAccountHealth.mockResolvedValue(response([healthItem()]))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('[data-testid="account-health-exclude-toggle"]').exists()).toBe(false)
  })

  it('tells owners and admins different things when there are no accounts', async () => {
    getAccountHealth.mockResolvedValue(response([]))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('admin.accountHealth.emptyAdminTitle')
    expect(wrapper.find('[data-testid="account-health-matrix"]').exists()).toBe(false)

    authState.isOwner = true
    authState.isAdmin = false
    const ownerWrapper = mountView()
    await flushPromises()
    expect(ownerWrapper.text()).toContain('admin.accountHealth.emptyOwnerTitle')
  })

  it('explains a failed first load inline with a retry', async () => {
    getAccountHealth.mockRejectedValue(new Error('boom'))
    const wrapper = mountView()
    await flushPromises()

    const error = wrapper.get('[data-testid="account-health-error"]')
    expect(error.text()).toContain('admin.accountHealth.loadFailed')
    expect(error.text()).toContain('boom')
    expect(showError).not.toHaveBeenCalled()

    getAccountHealth.mockResolvedValue(response([healthItem()]))
    await error.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="account-health-error"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-health-row-1"]').exists()).toBe(true)
  })

  it('keeps the table and raises a toast when a refresh fails', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem()]))
    const wrapper = mountView()
    await flushPromises()

    getAccountHealth.mockRejectedValue(new Error('boom'))
    await wrapper.get('[data-testid="account-health-refresh"]').trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('boom')
    expect(wrapper.find('[data-testid="account-health-row-1"]').exists()).toBe(true)
  })

  it('ignores a slower response from a superseded request', async () => {
    let resolveFirst: (v: AccountHealthResponse) => void = () => {}
    getAccountHealth.mockImplementationOnce(() => new Promise((resolve) => (resolveFirst = resolve)))
    const wrapper = mountView()
    getAccountHealth.mockResolvedValueOnce(response([healthItem({ name: 'fresh' })], { range: '7d' }))
    await wrapper.get('[data-testid="account-health-range"]').setValue('7d')
    await flushPromises()
    resolveFirst(response([healthItem({ name: 'stale' })]))
    await flushPromises()

    expect(wrapper.text()).toContain('fresh')
    expect(wrapper.text()).not.toContain('stale')
  })
})
