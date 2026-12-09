import { describe, expect, it } from 'vitest'

import {
  DEFAULT_USAGE_PERIOD,
  USAGE_PERIODS,
  formatMoney,
  formatPercent,
  formatResumeTime,
  totalUsage,
  usageIn
} from '../accountHealthFormat'

describe('accountHealthFormat', () => {
  it('offers five periods, last 7 days by default', () => {
    expect(USAGE_PERIODS).toEqual(['1d', '24h', '7d', '14d', '30d'])
    expect(DEFAULT_USAGE_PERIOD).toBe('7d')
  })

  it('reads usage value (official list price) for a period and adds it up', () => {
    const a = { windows: { '7d': { requests: 3, tokens_in: 1, tokens_out: 1, tokens_cache: 1, official_cost: 12.5, earnings: 4 } } }
    const b = { windows: { '7d': { requests: 1, tokens_in: 1, tokens_out: 1, tokens_cache: 1, official_cost: 0.25, earnings: 0 } } }
    expect(usageIn(a, '7d')).toBe(12.5)
    expect(usageIn(a, '30d')).toBe(0)
    expect(usageIn({}, '7d')).toBe(0)
    expect(totalUsage([a, b, {}], '7d')).toBe(12.75)
  })

  it('shows cents below $1,000 and whole dollars from there, never compact', () => {
    expect(formatMoney(0)).toBe('$0')
    expect(formatMoney(0.004)).toBe('<$0.01')
    expect(formatMoney(12.4)).toBe('$12.40')
    expect(formatMoney(999.994)).toBe('$999.99')
    expect(formatMoney(1240.4)).toBe('$1,240')
    expect(formatMoney(123456.7)).toBe('$123,457')
    expect(formatMoney(-3)).toBe('-$3.00')
  })

  it('formats error rates', () => {
    expect(formatPercent(0)).toBe('0%')
    expect(formatPercent(0.012)).toBe('1.2%')
    expect(formatPercent(0.25)).toBe('25%')
  })

  it('gives a clock time for later today and adds the date otherwise', () => {
    const now = new Date(2026, 9, 30, 9, 0)
    expect(formatResumeTime(new Date(2026, 9, 30, 14, 20).toISOString(), 'en-GB', now)).toBe('14:20')
    expect(formatResumeTime(new Date(2026, 9, 31, 0, 20).toISOString(), 'en-GB', now)).toBe('31 Oct, 00:20')
    expect(formatResumeTime(new Date(2026, 9, 30, 8, 0).toISOString(), 'en-GB', now)).toBe('')
    expect(formatResumeTime(null, 'en-GB', now)).toBe('')
    expect(formatResumeTime('not a date', 'en-GB', now)).toBe('')
  })
})
