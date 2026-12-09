import { describe, expect, it } from 'vitest'

import type { AccountHealthWindow } from '@/api/admin/accountHealth'
import {
  emptyWindow,
  formatCount,
  formatMeasure,
  formatMoney,
  formatMoneyShort,
  isEmptyExcluded,
  measureValue,
  sumWindows,
  windowMaxima
} from '../accountHealthFormat'

function w(overrides: Partial<AccountHealthWindow> = {}): AccountHealthWindow {
  return { ...emptyWindow(), ...overrides }
}

describe('accountHealthFormat', () => {
  it('keeps counts exact below 10K and compact above with steady precision', () => {
    expect(formatCount(0)).toBe('0')
    expect(formatCount(9999)).toBe('9,999')
    expect(formatCount(10_000)).toBe('10.0K')
    expect(formatCount(99_940)).toBe('99.9K')
    expect(formatCount(120_400)).toBe('120K')
    expect(formatCount(12_400_000)).toBe('12.4M')
    expect(formatCount(2_500_000_000)).toBe('2.5B')
  })

  it('formats money with cents below $1,000 and compacts above $10K', () => {
    expect(formatMoney(0)).toBe('$0')
    expect(formatMoney(0.004)).toBe('<$0.01')
    expect(formatMoney(12.4)).toBe('$12.40')
    expect(formatMoney(1240.4)).toBe('$1,240')
    expect(formatMoney(10_900)).toBe('$10.9K')
    expect(formatMoney(-3.5)).toBe('-$3.50')
  })

  it('drops cents from $100 on in the narrow phone strip', () => {
    expect(formatMoneyShort(26.24)).toBe('$26.24')
    expect(formatMoneyShort(811.8)).toBe('$812')
    expect(formatMoneyShort(3370)).toBe('$3,370')
    expect(formatMoneyShort(25_000)).toBe('$25.0K')
    expect(formatMeasure(811.8, 'official_cost', true)).toBe('$812')
    expect(formatMeasure(811.8, 'requests', true)).toBe('812')
  })

  it('reads each measure from a window, tokens as the sum of in, out and cache', () => {
    const win = w({ requests: 3, tokens_in: 10, tokens_out: 5, tokens_cache: 100, official_cost: 1.5, earnings: 0.5 })
    expect(measureValue(win, 'requests')).toBe(3)
    expect(measureValue(win, 'tokens')).toBe(115)
    expect(measureValue(win, 'official_cost')).toBe(1.5)
    expect(measureValue(win, 'earnings')).toBe(0.5)
    expect(measureValue(undefined, 'earnings')).toBe(0)
  })

  it('sums windows across rows, admin-only fields only when present', () => {
    const totals = sumWindows([
      { windows: { '1d': w({ requests: 1, official_cost: 2 }), '24h': w(), '7d': w(), '14d': w(), '30d': w({ requests: 4 }) } },
      { windows: { '1d': w({ requests: 2, official_cost: 3, cost: 1 }), '24h': w(), '7d': w(), '14d': w(), '30d': w() } }
    ])
    expect(totals['1d'].requests).toBe(3)
    expect(totals['1d'].official_cost).toBe(5)
    expect(totals['1d'].cost).toBe(1)
    expect(totals['30d'].requests).toBe(4)
    expect(totals['30d'].cost).toBeUndefined()
  })

  it('finds the largest value per window for the share bars', () => {
    const maxima = windowMaxima(
      [{ windows: { '1d': w({ requests: 5 }), '24h': w(), '7d': w(), '14d': w(), '30d': w({ requests: 1 }) } }, { windows: undefined }],
      'requests'
    )
    expect(maxima['1d']).toBe(5)
    expect(maxima['30d']).toBe(1)
    expect(maxima['24h']).toBe(0)
  })

  it('treats an all-zero left-out total as empty', () => {
    expect(isEmptyExcluded(null)).toBe(true)
    expect(isEmptyExcluded({ '1d': w(), '30d': w() })).toBe(true)
    expect(isEmptyExcluded({ '1d': w(), '30d': w({ requests: 1 }) })).toBe(false)
  })
})
