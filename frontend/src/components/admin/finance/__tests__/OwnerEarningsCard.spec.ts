import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { i18n, loadLocaleMessages } from '@/i18n'

const { getMyOwnerSettlement, showError } = vi.hoisted(() => ({
  getMyOwnerSettlement: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({ adminAPI: { finance: { getMyOwnerSettlement } } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))

import OwnerEarningsCard from '../OwnerEarningsCard.vue'

enableAutoUnmount(afterEach)

const ledger = {
  processed_until: '2026-10-30T03:59:00Z',
  last_run_at: '2026-10-30T04:00:00Z',
  lag_seconds: 150,
  last_error: '',
  rebuild_pending: false,
  last_rebuild_at: null
}

function settlement(overrides: Record<string, unknown> = {}) {
  return {
    range: 'this_month',
    timezone: 'Asia/Shanghai',
    start_time: '2026-11-30T16:00:00Z',
    end_time: '2026-12-31T16:00:00Z',
    requests: 1840,
    official_cost: 1412.6,
    earnings: 211.9,
    pending_requests: 0,
    earnings_all_time: 980.4,
    paid_total: 760,
    unpaid: 220.4,
    ledger,
    ...overrides
  }
}

function mountCard() {
  // Attached so visibility checks see v-show's inline style.
  return mount(OwnerEarningsCard, { global: { plugins: [i18n] }, attachTo: document.body })
}

const text = (wrapper: VueWrapper, testid: string) => wrapper.get(`[data-testid="${testid}"]`).text()

async function openDetails(wrapper: VueWrapper) {
  await wrapper.get('[data-testid="owner-earnings-details-toggle"]').trigger('click')
}

describe('OwnerEarningsCard', () => {
  beforeAll(async () => {
    await loadLocaleMessages('en')
    await loadLocaleMessages('zh')
  })

  beforeEach(() => {
    vi.clearAllMocks()
    i18n.global.locale.value = 'en'
  })

  afterEach(() => {
    i18n.global.locale.value = 'en'
  })

  it('leads with what is not yet paid, then one plain sentence for this month', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement())
    const wrapper = mountCard()
    await flushPromises()

    expect(getMyOwnerSettlement).toHaveBeenCalledTimes(1)
    expect(getMyOwnerSettlement).toHaveBeenCalledWith({ range: 'this_month' })
    expect(text(wrapper, 'owner-earnings-unpaid')).toBe('$220.40')
    expect(text(wrapper, 'owner-earnings-caption')).toBe('Not yet paid to you')
    expect(text(wrapper, 'owner-earnings-summary')).toBe(
      'You earned $211.90 this month. $760.00 has been paid to you so far.'
    )
    // Routine lag and unsplit requests are never surfaced, nor billed amounts.
    expect(wrapper.find('[data-testid="owner-earnings-note"]').exists()).toBe(false)
    expect(wrapper.text()).not.toMatch(/pending|multiplier|user_billed|userBilled|account_cost|accountCost|paid_cost|gift_cost/i)
  })

  it('keeps details, the period picker and the date range collapsed by default', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement())
    const wrapper = mountCard()
    await flushPromises()

    const toggle = wrapper.get('[data-testid="owner-earnings-details-toggle"]')
    expect(toggle.element.tagName).toBe('BUTTON')
    expect(toggle.attributes('type')).toBe('button')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.attributes('aria-controls')).toBe('owner-earnings-details')
    expect(toggle.text()).toBe('Details')

    const details = wrapper.get('#owner-earnings-details')
    expect(details.isVisible()).toBe(false)
    expect(wrapper.get('[data-testid="finance-period-today"]').isVisible()).toBe(false)
    expect(wrapper.get('[data-testid="finance-window"]').isVisible()).toBe(false)
  })

  it('opens details to a short list of exact figures and the date range', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement())
    const wrapper = mountCard()
    await flushPromises()
    await openDetails(wrapper)

    expect(wrapper.get('[data-testid="owner-earnings-details-toggle"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('#owner-earnings-details').isVisible()).toBe(true)
    expect(wrapper.get('[data-testid="finance-period-this_month"]').attributes('aria-selected')).toBe('true')
    expect(text(wrapper, 'finance-window')).toBe('2026-12-01 - 2026-12-31 (Asia/Shanghai)')

    const rows = (testid: string) =>
      wrapper
        .get(`[data-testid="${testid}"]`)
        .findAll('dt')
        .map((dt) => `${dt.text()}: ${(dt.element.nextElementSibling as HTMLElement).textContent?.trim()}`)
    expect(rows('owner-earnings-period-list')).toEqual([
      'Earned: $211.90',
      'Requests: 1,840',
      'Usage at official list prices: $1,412.60'
    ])
    expect(rows('owner-earnings-total-list')).toEqual(['Paid to you so far: $760.00', 'Not yet paid to you: $220.40'])

    await openDetails(wrapper)
    expect(wrapper.get('#owner-earnings-details').isVisible()).toBe(false)
  })

  it('rounds the headline to cents and keeps the exact amount in details', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement({ unpaid: 50.004567, earnings: 0.001234, paid_total: 1200.5 }))
    const wrapper = mountCard()
    await flushPromises()

    expect(text(wrapper, 'owner-earnings-unpaid')).toBe('$50.00')
    expect(text(wrapper, 'owner-earnings-summary')).toBe(
      'You earned <$0.01 this month. $1,200.50 has been paid to you so far.'
    )
    await openDetails(wrapper)
    expect(text(wrapper, 'owner-earnings-unpaid_exact')).toBe('$50.0046')
    expect(text(wrapper, 'owner-earnings-earnings')).toBe('$0.001234')
  })

  it.each([
    ['today', 'You earned $3.20 today.'],
    ['yesterday', 'You earned $3.20 yesterday.'],
    ['last_month', 'You earned $3.20 last month.'],
    ['last_7d', 'You earned $3.20 in the last 7 days.'],
    ['last_30d', 'You earned $3.20 in the last 30 days.'],
    ['all', 'You have earned $3.20 in total.']
  ])('the picker in details requests %s and the sentence follows it', async (range, sentence) => {
    getMyOwnerSettlement.mockResolvedValue(settlement())
    const wrapper = mountCard()
    await flushPromises()
    await openDetails(wrapper)

    getMyOwnerSettlement.mockResolvedValue(settlement({ range, earnings: 3.2 }))
    await wrapper.get(`[data-testid="finance-period-${range}"]`).trigger('click')
    await flushPromises()

    expect(getMyOwnerSettlement).toHaveBeenCalledTimes(2)
    expect(getMyOwnerSettlement).toHaveBeenLastCalledWith({ range })
    expect(text(wrapper, 'owner-earnings-summary')).toBe(`${sentence} $760.00 has been paid to you so far.`)
    // The headline is what is owed overall, whatever the period.
    expect(text(wrapper, 'owner-earnings-unpaid')).toBe('$220.40')
    expect(text(wrapper, 'owner-earnings-earnings')).toBe('$3.2000')
  })

  it('keeps the custom range working and names its dates in the sentence', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement())
    const wrapper = mountCard()
    await flushPromises()
    await openDetails(wrapper)

    await wrapper.get('[data-testid="finance-period-custom"]').trigger('click')
    expect(getMyOwnerSettlement).toHaveBeenCalledTimes(1)
    await wrapper.get('[data-testid="finance-period-start"]').setValue('2025-03-01')
    await wrapper.get('[data-testid="finance-period-end"]').setValue('2025-03-15')
    getMyOwnerSettlement.mockResolvedValue(
      settlement({ range: 'custom', start_time: '2025-02-28T16:00:00Z', end_time: '2025-03-15T16:00:00Z', earnings: 12 })
    )
    await wrapper.get('[data-testid="finance-period-apply"]').trigger('click')
    await flushPromises()

    expect(getMyOwnerSettlement).toHaveBeenLastCalledWith({ range: 'custom', start: '2025-03-01', end: '2025-03-15' })
    expect(text(wrapper, 'owner-earnings-summary')).toBe(
      'You earned $12.00 from Mar 1, 2025 to Mar 15, 2025. $760.00 has been paid to you so far.'
    )
    expect(text(wrapper, 'finance-window')).toBe('2025-03-01 - 2025-03-15 (Asia/Shanghai)')
  })

  it('says plainly when nothing has been paid yet', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement({ paid_total: 0, unpaid: 980.4 }))
    const wrapper = mountCard()
    await flushPromises()

    expect(text(wrapper, 'owner-earnings-unpaid')).toBe('$980.40')
    expect(text(wrapper, 'owner-earnings-summary')).toBe('You earned $211.90 this month. Nothing has been paid to you yet.')
  })

  it('reads naturally in Chinese', async () => {
    i18n.global.locale.value = 'zh'
    getMyOwnerSettlement.mockResolvedValue(settlement())
    const wrapper = mountCard()
    await flushPromises()

    expect(text(wrapper, 'owner-earnings-unpaid')).toBe('$220.40')
    expect(text(wrapper, 'owner-earnings-caption')).toBe('还没付给你')
    expect(text(wrapper, 'owner-earnings-summary')).toBe('本月你赚了 $211.90。目前已付给你 $760.00。')
    expect(text(wrapper, 'owner-earnings-details-toggle')).toBe('详情')

    getMyOwnerSettlement.mockResolvedValue(settlement({ range: 'all', paid_total: 0 }))
    await openDetails(wrapper)
    await wrapper.get('[data-testid="finance-period-all"]').trigger('click')
    await flushPromises()
    expect(text(wrapper, 'owner-earnings-summary')).toBe('你一共赚了 $211.90。目前还没有付款给你。')
  })

  it('shows a plain empty state when nothing was ever earned or paid', async () => {
    getMyOwnerSettlement.mockResolvedValue(
      settlement({ requests: 0, official_cost: 0, earnings: 0, earnings_all_time: 0, paid_total: 0, unpaid: 0 })
    )
    const wrapper = mountCard()
    await flushPromises()

    expect(text(wrapper, 'owner-earnings-empty')).toContain('No earnings yet')
    expect(text(wrapper, 'owner-earnings-empty')).toContain('When people use your accounts, what you earn shows up here.')
    expect(wrapper.find('[data-testid="owner-earnings-unpaid"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="owner-earnings-summary"]').exists()).toBe(false)
    // The picker stays reachable.
    expect(wrapper.find('[data-testid="owner-earnings-details-toggle"]').exists()).toBe(true)
  })

  it('shows a loading placeholder until the first figures arrive', async () => {
    let resolve!: (value: unknown) => void
    getMyOwnerSettlement.mockReturnValue(new Promise((r) => (resolve = r)))
    const wrapper = mountCard()
    await flushPromises()

    expect(text(wrapper, 'owner-earnings-loading')).toBe('Loading your earnings')
    expect(wrapper.get('[data-testid="owner-earnings-card"]').attributes('aria-busy')).toBe('true')
    expect(wrapper.find('[data-testid="owner-earnings-details-toggle"]').exists()).toBe(false)

    resolve(settlement())
    await flushPromises()
    expect(wrapper.find('[data-testid="owner-earnings-loading"]').exists()).toBe(false)
    expect(text(wrapper, 'owner-earnings-unpaid')).toBe('$220.40')
  })

  it('explains a failed first load in the card and tries again on request', async () => {
    getMyOwnerSettlement.mockRejectedValueOnce(new Error('Network Error'))
    const wrapper = mountCard()
    await flushPromises()

    const error = text(wrapper, 'owner-earnings-error')
    expect(error).toContain('Could not load your earnings')
    expect(error).toContain('Network Error')
    expect(error).toContain('Check your connection, then try again.')
    expect(showError).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="owner-earnings-details-toggle"]').exists()).toBe(false)

    getMyOwnerSettlement.mockResolvedValue(settlement())
    await wrapper.get('[data-testid="owner-earnings-retry"]').trigger('click')
    await flushPromises()
    expect(getMyOwnerSettlement).toHaveBeenCalledTimes(2)
    expect(getMyOwnerSettlement).toHaveBeenLastCalledWith({ range: 'this_month' })
    expect(wrapper.find('[data-testid="owner-earnings-error"]').exists()).toBe(false)
    expect(text(wrapper, 'owner-earnings-unpaid')).toBe('$220.40')
  })

  it('keeps the figures on screen and their period in the sentence when a later load fails', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement())
    const wrapper = mountCard()
    await flushPromises()
    await openDetails(wrapper)

    getMyOwnerSettlement.mockRejectedValue(new Error('nope'))
    await wrapper.get('[data-testid="finance-period-today"]').trigger('click')
    await flushPromises()

    expect(showError).toHaveBeenCalledWith('nope')
    expect(text(wrapper, 'owner-earnings-summary')).toBe(
      'You earned $211.90 this month. $760.00 has been paid to you so far.'
    )
  })

  it('ignores a slower response for a period that is no longer selected', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement())
    const wrapper = mountCard()
    await flushPromises()
    await openDetails(wrapper)

    let resolveSlow!: (value: unknown) => void
    getMyOwnerSettlement.mockReturnValueOnce(new Promise((r) => (resolveSlow = r)))
    await wrapper.get('[data-testid="finance-period-today"]').trigger('click')
    getMyOwnerSettlement.mockResolvedValueOnce(settlement({ range: 'yesterday', earnings: 5 }))
    await wrapper.get('[data-testid="finance-period-yesterday"]').trigger('click')
    await flushPromises()
    resolveSlow(settlement({ range: 'today', earnings: 1 }))
    await flushPromises()

    expect(text(wrapper, 'owner-earnings-summary')).toBe('You earned $5.00 yesterday. $760.00 has been paid to you so far.')
  })

  it('warns once, in plain words, when recent use is not counted yet', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement({ pending_requests: 17, ledger: { ...ledger, lag_seconds: 900 } }))
    const wrapper = mountCard()
    await flushPromises()

    const notes = wrapper.findAll('[data-testid="owner-earnings-note"]')
    expect(notes).toHaveLength(1)
    expect(notes[0].attributes('data-kind')).toBe('lag')
    expect(notes[0].text()).toBe('Some recent use is not counted yet, so these amounts may be a little low for now.')
    expect(wrapper.text()).not.toContain('17')
    expect(wrapper.text()).not.toMatch(/ledger/i)
  })

  it('never shows the ledger error text', async () => {
    getMyOwnerSettlement.mockResolvedValue(settlement({ ledger: { ...ledger, last_error: 'secret db error' } }))
    const wrapper = mountCard()
    await flushPromises()

    expect(wrapper.get('[data-testid="owner-earnings-note"]').attributes('data-kind')).toBe('error')
    expect(wrapper.text()).not.toContain('secret db error')
  })
})
