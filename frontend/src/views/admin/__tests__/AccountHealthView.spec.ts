import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import type {
  AccountHealthItem,
  AccountHealthResponse,
  AccountHealthWindow,
  AccountHealthWindows
} from '@/api/admin/accountHealth'
import { i18n, loadLocaleMessages } from '@/i18n'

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
  authState: {
    isOwner: false,
    isAdmin: true,
    user: { email: 'admin@example.com', username: 'admin' } as { email: string; username: string } | null
  }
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

import AccountHealthView from '../AccountHealthView.vue'

function win(official: number): AccountHealthWindow {
  return { requests: 10, tokens_in: 1000, tokens_out: 200, tokens_cache: 3000, official_cost: official, earnings: official / 2 }
}

// Usage value per period, growing with the period so each one reads differently.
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
    requests_ok: 90,
    errors_total: 10,
    errors: { rate_limit: 7, overloaded: 0, auth: 0, upstream_5xx: 0, timeout: 3, other: 0 },
    error_rate: 0.1,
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
    last_error_at: '2026-10-29T23:00:00Z',
    last_error_category: 'rate_limit',
    last_error_status: 429,
    windows: windows(10),
    ...overrides
  }
}

// What an owner receives: no admin-only fields.
function ownerItem(overrides: Partial<AccountHealthItem> = {}): AccountHealthItem {
  const row: Partial<AccountHealthItem> = healthItem(overrides)
  for (const key of ['cost', 'account_cost', 'owner_email', 'owner_username'] as const) delete row[key]
  return row as AccountHealthItem
}

function response(items: AccountHealthItem[], extra: Partial<AccountHealthResponse> = {}): AccountHealthResponse {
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
      plugins: [i18n],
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

function asOwner() {
  authState.isOwner = true
  authState.isAdmin = false
  authState.user = { email: 'lender@example.com', username: 'lender' }
}

// The facts keep each count with its word using non-breaking spaces.
const facts = (wrapper: ReturnType<typeof mount>, testid: string) => wrapper.get(`[data-testid="${testid}"]`).text().replace(/\u00a0/g, ' ')

const rowIds = (wrapper: ReturnType<typeof mount>) =>
  wrapper.findAll('[data-testid^="account-health-row-"]').map((r) => r.attributes('data-testid')!.replace('account-health-row-', ''))

describe('AccountHealthView', () => {
  beforeAll(async () => {
    await loadLocaleMessages('en')
    i18n.global.locale.value = 'en'
  })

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
    authState.user = { email: 'admin@example.com', username: 'admin' }
  })

  afterEach(() => {
    wrappers.splice(0).forEach((wrapper) => wrapper.unmount())
  })

  describe('for an account owner', () => {
    it('answers "how much were my accounts used" with one total for the last 7 days', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(
        response([ownerItem({ id: 1, windows: windows(10) }), ownerItem({ id: 2, name: 'claude-b', windows: windows(30) })], {
          internal_usage: { available: false, excluded: true },
          excluded: windows(100)
        })
      )
      const wrapper = mountView()
      await flushPromises()

      // 7 days: 70 + 210. The internal usage the server left out is never shown.
      expect(wrapper.get('[data-testid="account-health-total"]').text()).toBe('$280.00')
      expect(wrapper.get('[data-testid="account-health-caption"]').text()).toBe('Usage in the last 7 days, valued at official list prices')
      expect(wrapper.get('[data-testid="account-health-period-7d"]').attributes('aria-checked')).toBe('true')
      expect(wrapper.find('[data-testid="account-health-left-out"]').exists()).toBe(false)
      expect(wrapper.text()).not.toContain('$700')
    })

    it('never offers internal usage: no switch, no list, and the request always leaves it out', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(response([ownerItem()], { internal_usage: { available: false, excluded: true } }))
      const wrapper = mountView()
      await flushPromises()

      expect(getAccountHealth).toHaveBeenCalledWith({ range: '24h', ownerUserId: null, excludeInternal: true, windows: true })
      expect(getInternalUsers).not.toHaveBeenCalled()
      expect(listUsers).not.toHaveBeenCalled()
      expect(wrapper.find('[data-testid="account-health-exclude-toggle"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="account-health-edit-internal"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="account-health-internal-users-dialog"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="owner-select"]').exists()).toBe(false)
      expect(wrapper.text()).not.toMatch(/internal/i)
    })

    it('states the facts in one line: who, how many accounts, how many healthy, faulty and paused', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(
        response([
          ownerItem({ id: 1 }),
          ownerItem({ id: 2, rate_limited: true, rate_limit_reset_at: '2099-01-01T00:20:00Z' }),
          ownerItem({ id: 3, status: 'error', error_message: 'Token revoked (401)' }),
          ownerItem({ id: 4, schedulable: false })
        ])
      )
      const wrapper = mountView()
      await flushPromises()

      expect(facts(wrapper, 'account-health-owner-facts')).toBe(
        'lender@example.com (4 accounts — 2 healthy / 1 faulty / 1 paused)'
      )
    })

    it('leaves paused out of the facts when there is none, and says "1 account"', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(response([ownerItem()]))
      const wrapper = mountView()
      await flushPromises()
      expect(facts(wrapper, 'account-health-owner-facts')).toBe('lender@example.com (1 account — 1 healthy / 0 faulty)')
    })

    it('lists each account with a status word, its name and one number, healthy first and faulty last', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(
        response([
          ownerItem({ id: 1, name: 'broken', status: 'error', error_message: 'Access forbidden (403)', windows: windows(90) }),
          ownerItem({ id: 2, name: 'small', windows: windows(1) }),
          ownerItem({ id: 3, name: 'off', schedulable: false, windows: windows(50) }),
          ownerItem({ id: 4, name: 'big', windows: windows(20) })
        ])
      )
      const wrapper = mountView()
      await flushPromises()

      expect(rowIds(wrapper)).toEqual(['4', '2', '3', '1'])
      const row = wrapper.get('[data-testid="account-health-row-4"]')
      expect(row.attributes('data-condition')).toBe('healthy')
      expect(wrapper.get('[data-testid="account-health-status-4"]').text()).toBe('Healthy')
      expect(wrapper.get('[data-testid="account-health-status-3"]').text()).toBe('Paused')
      expect(wrapper.get('[data-testid="account-health-status-1"]').text()).toBe('Faulty')
      expect(wrapper.get('[data-testid="account-health-usage-4"]').text()).toBe('$140.00')
      // Collapsed, a row holds nothing else: no reasons, no counts, no percentages.
      expect(row.text().replace(/\s+/g, '')).toBe('bigHealthy$140.00')
      expect(wrapper.find('[data-testid="account-health-details-4"]').exists()).toBe(false)
    })

    it('switches the period without refetching, and re-sorts by usage in that period', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(
        response([
          ownerItem({ id: 1, windows: { ...windows(10), '1d': win(50) } }),
          ownerItem({ id: 2, windows: windows(30) })
        ])
      )
      const wrapper = mountView()
      await flushPromises()
      expect(rowIds(wrapper)).toEqual(['2', '1'])

      await wrapper.get('[data-testid="account-health-period-1d"]').trigger('click')
      expect(wrapper.get('[data-testid="account-health-total"]').text()).toBe('$65.00')
      expect(wrapper.get('[data-testid="account-health-caption"]').text()).toBe('Usage today, valued at official list prices')
      expect(rowIds(wrapper)).toEqual(['1', '2'])

      await wrapper.get('[data-testid="account-health-period-30d"]').trigger('click')
      expect(wrapper.get('[data-testid="account-health-total"]').text()).toBe('$1,200')
      expect(getAccountHealth).toHaveBeenCalledTimes(1)
    })

    it('opens an account to show why in one sentence and the usage per period, nothing technical', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(
        response([ownerItem({ id: 3, status: 'error', error_message: 'Token revoked (401): account authentication permanently revoked' })])
      )
      const wrapper = mountView()
      await flushPromises()

      await wrapper.get('[data-testid="account-health-toggle-3"]').trigger('click')
      const details = wrapper.get('[data-testid="account-health-details-3"]')
      expect(wrapper.get('[data-testid="account-health-note-3"]').text()).toBe('Sign-in has expired — it needs to be signed in again.')
      const periods = wrapper.get('[data-testid="account-health-periods-3"]').text()
      for (const label of ['Today', 'Last 24 hours', 'Last 7 days', 'Last 14 days', 'Last 30 days']) expect(periods).toContain(label)
      expect(wrapper.get('[data-testid="account-health-period-3-30d"]').text()).toBe('$300.00')
      expect(wrapper.find('[data-testid="account-health-technical-3"]').exists()).toBe(false)
      expect(details.text()).not.toContain('Token revoked')
      expect(details.text()).not.toContain('%')
      expect(details.text()).not.toContain('429')

      await wrapper.get('[data-testid="account-health-toggle-3"]').trigger('click')
      expect(wrapper.find('[data-testid="account-health-details-3"]').exists()).toBe(false)
    })

    it('says when a resting account resumes and keeps it healthy', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(response([ownerItem({ id: 5, rate_limited: true, rate_limit_reset_at: null })]))
      const wrapper = mountView()
      await flushPromises()

      expect(wrapper.get('[data-testid="account-health-status-5"]').text()).toBe('Healthy')
      await wrapper.get('[data-testid="account-health-toggle-5"]').trigger('click')
      expect(wrapper.get('[data-testid="account-health-note-5"]').text()).toBe('Used up for now — it resumes soon.')
    })

    it('keeps the earnings card for owners', async () => {
      asOwner()
      getAccountHealth.mockResolvedValue(response([ownerItem()]))
      const wrapper = mountView()
      await flushPromises()
      expect(wrapper.find('[data-testid="owner-earnings-card"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="owner-settlement-panel"]').exists()).toBe(false)
      expect(getOwnerSettlements).not.toHaveBeenCalled()
    })
  })

  describe('for the admin', () => {
    const site = () => [
      healthItem({ id: 1, windows: windows(10) }),
      healthItem({ id: 2, status: 'error', error_message: 'Access forbidden (403): suspended', windows: windows(40) }),
      healthItem({ id: 3, owner_user_id: 6, owner_email: 'solo@example.com', owner_username: '', windows: windows(5) }),
      healthItem({ id: 4, owner_user_id: null, owner_email: '', owner_username: '', windows: windows(99) }),
      healthItem({ id: 5, owner_user_id: 8, owner_email: '', owner_username: 'nomail', windows: windows(1), schedulable: false })
    ]

    it('asks for every period in one call, leaving internal usage out by default', async () => {
      getAccountHealth.mockResolvedValue(response(site()))
      mountView()
      await flushPromises()
      expect(getAccountHealth).toHaveBeenCalledTimes(1)
      expect(getAccountHealth).toHaveBeenCalledWith({ range: '24h', ownerUserId: null, excludeInternal: true, windows: true })
    })

    it('shows the grand total and one line of facts per owner, collapsed, site accounts last', async () => {
      getAccountHealth.mockResolvedValue(response(site()))
      const wrapper = mountView()
      await flushPromises()

      // 7 days: 70 + 280 + 35 + 693 + 7
      expect(wrapper.get('[data-testid="account-health-total"]').text()).toBe('$1,085')
      const groups = wrapper.findAll('[data-testid^="account-health-group-toggle-"]').map((g) => g.attributes('data-testid'))
      expect(groups).toEqual([
        'account-health-group-toggle-4',
        'account-health-group-toggle-6',
        'account-health-group-toggle-8',
        'account-health-group-toggle-site'
      ])
      expect(facts(wrapper, 'account-health-group-facts-4')).toBe('owner@example.com (2 accounts — 1 healthy / 1 faulty)')
      expect(wrapper.get('[data-testid="account-health-group-total-4"]').text()).toBe('$350.00')
      expect(facts(wrapper, 'account-health-group-facts-8')).toBe('nomail (1 account — 0 healthy / 0 faulty / 1 paused)')
      expect(facts(wrapper, 'account-health-group-facts-site')).toBe('Site accounts (1 account — 1 healthy / 0 faulty)')
      // Collapsed: the page is a short list of facts until a group is opened.
      expect(rowIds(wrapper)).toEqual([])
      expect(wrapper.get('[data-testid="account-health-group-toggle-4"]').attributes('aria-expanded')).toBe('false')

      await wrapper.get('[data-testid="account-health-group-toggle-4"]').trigger('click')
      expect(rowIds(wrapper)).toEqual(['1', '2'])
      await wrapper.get('[data-testid="account-health-group-toggle-4"]').trigger('click')
      expect(rowIds(wrapper)).toEqual([])
    })

    it('opens an account to the technical details needed to troubleshoot it', async () => {
      getAccountHealth.mockResolvedValue(
        response([
          healthItem({
            id: 2,
            status: 'error',
            error_message: 'Access forbidden (403): suspended',
            rate_limited: true,
            rate_limit_reset_at: '2099-01-01T00:20:00Z'
          })
        ])
      )
      const wrapper = mountView()
      await flushPromises()

      // A single group opens by itself.
      await wrapper.get('[data-testid="account-health-toggle-2"]').trigger('click')
      expect(wrapper.get('[data-testid="account-health-note-2"]').text()).toBe('The provider has restricted this account.')
      const technical = wrapper.get('[data-testid="account-health-technical-2"]')
      expect(technical.text()).toContain('Technical details, last 24 hours')
      expect(technical.text()).toContain('#2')
      expect(technical.text()).toContain('rate limit')
      expect(wrapper.get('[data-testid="account-health-raw-status-2"]').text()).toBe('error')
      expect(wrapper.get('[data-testid="account-health-error-message-2"]').text()).toBe('Access forbidden (403): suspended')
      expect(wrapper.get('[data-testid="account-health-requests-2"]').text()).toBe('90 succeeded, 10 failed (10%)')
      expect(wrapper.get('[data-testid="account-health-failures-2"]').text()).toBe('Rate limit 7, Timeout 3')
      expect(technical.text()).toContain('HTTP 429')
    })

    it('filters by owner and then shows that owner open', async () => {
      getAccountHealth.mockResolvedValue(response(site()))
      const wrapper = mountView()
      await flushPromises()

      expect(listUsers).toHaveBeenCalledWith(1, 1000, { role: 'owner' })
      getAccountHealth.mockResolvedValue(response(site().slice(0, 2)))
      await wrapper.get('[data-testid="owner-select"]').setValue('4')
      await flushPromises()
      expect(getAccountHealth).toHaveBeenLastCalledWith({ range: '24h', ownerUserId: 4, excludeInternal: true, windows: true })
      expect(wrapper.get('[data-testid="account-health-group-toggle-4"]').attributes('aria-expanded')).toBe('true')
      expect(rowIds(wrapper)).toEqual(['1', '2'])
      expect(getOwnerSettlements).toHaveBeenLastCalledWith({ range: 'this_month' }, 4)
    })

    it('says how much internal usage was left out, and includes it when switched off', async () => {
      getInternalUsers.mockResolvedValue({ user_ids: [11, 12], users: [], max: 100 })
      getAccountHealth.mockResolvedValue(
        response([healthItem()], { internal_usage: { available: true, excluded: true }, excluded: windows(2) })
      )
      const wrapper = mountView()
      await flushPromises()

      expect(wrapper.get('[data-testid="account-health-left-out"]').text()).toBe('Internal usage left out: $14.00')

      getAccountHealth.mockResolvedValue(response([healthItem()], { internal_usage: { available: true, excluded: false } }))
      await wrapper.get('[data-testid="account-health-exclude-toggle"]').trigger('click')
      await flushPromises()
      expect(getAccountHealth).toHaveBeenLastCalledWith({ range: '24h', ownerUserId: null, excludeInternal: false, windows: true })
      expect(wrapper.find('[data-testid="account-health-left-out"]').exists()).toBe(false)
    })

    it('lets the admin set up the list while it is empty, without switching anything', async () => {
      getAccountHealth.mockResolvedValue(response([healthItem()]))
      const wrapper = mountView()
      await flushPromises()

      const toggle = wrapper.get('[data-testid="account-health-exclude-toggle"]')
      expect(toggle.attributes('aria-disabled')).toBe('true')
      await toggle.trigger('click')
      await flushPromises()
      expect(getAccountHealth).toHaveBeenCalledTimes(1)
      expect(wrapper.get('[data-testid="account-health-edit-internal"]').text()).toBe('Choose internal users')
    })

    it('saves the internal user list from the page', async () => {
      getAccountHealth.mockResolvedValue(response([healthItem()]))
      updateInternalUsers.mockResolvedValue({ user_ids: [11, 12], users: [], max: 100 })
      const wrapper = mountView()
      await flushPromises()

      await wrapper.get('[data-testid="account-health-edit-internal"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="account-health-internal-ids"]').setValue('12, 11 12')
      await wrapper.get('[data-testid="account-health-internal-save"]').trigger('click')
      await flushPromises()

      expect(updateInternalUsers).toHaveBeenCalledWith([12, 11])
      expect(showSuccess).toHaveBeenCalledWith('Internal users saved')
      // Saving reloads the usage with the new list.
      expect(getAccountHealth).toHaveBeenCalledTimes(2)

      await wrapper.get('[data-testid="account-health-edit-internal"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-testid="account-health-internal-ids"]').setValue('12, abc')
      expect(wrapper.get('[data-testid="account-health-internal-save"]').attributes('disabled')).toBeDefined()
    })
  })

  it('tells owners and admins different things when there are no accounts', async () => {
    getAccountHealth.mockResolvedValue(response([]))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('No accounts here')
    expect(wrapper.find('[data-testid="account-health-total"]').exists()).toBe(false)

    asOwner()
    const ownerWrapper = mountView()
    await flushPromises()
    expect(ownerWrapper.text()).toContain('No accounts yet')
  })

  it('explains a failed first load inline with a retry', async () => {
    getAccountHealth.mockRejectedValue(new Error('boom'))
    const wrapper = mountView()
    await flushPromises()

    const error = wrapper.get('[data-testid="account-health-error"]')
    expect(error.text()).toContain('Could not load account usage')
    expect(error.text()).toContain('boom')
    expect(showError).not.toHaveBeenCalled()

    getAccountHealth.mockResolvedValue(response([healthItem()]))
    await error.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="account-health-error"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-health-total"]').exists()).toBe(true)
  })

  it('keeps the figures and raises a toast when a refresh fails', async () => {
    getAccountHealth.mockResolvedValue(response([healthItem()]))
    const wrapper = mountView()
    await flushPromises()

    getAccountHealth.mockRejectedValue(new Error('boom'))
    await wrapper.get('[data-testid="account-health-refresh"]').trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('boom')
    expect(wrapper.get('[data-testid="account-health-total"]').text()).toBe('$70.00')
  })

  it('ignores a slower response from a superseded request', async () => {
    let resolveFirst: (v: AccountHealthResponse) => void = () => {}
    getAccountHealth.mockImplementationOnce(() => new Promise((resolve) => (resolveFirst = resolve)))
    const wrapper = mountView()
    await flushPromises()
    getAccountHealth.mockResolvedValueOnce(response([healthItem({ name: 'fresh', windows: windows(1) })]))
    await wrapper.get('[data-testid="owner-select"]').setValue('4')
    await flushPromises()
    resolveFirst(response([healthItem({ name: 'stale', windows: windows(1000) })]))
    await flushPromises()

    expect(wrapper.get('[data-testid="account-health-total"]').text()).toBe('$7.00')
  })
})
