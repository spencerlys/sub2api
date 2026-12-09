import type { AccountHealthWindowKey, AccountHealthWindows } from '@/api/admin/accountHealth'
import { ACCOUNT_HEALTH_WINDOWS } from '@/api/admin/accountHealth'

/** The periods the page can show, in picker order. "1d" is today since midnight. */
export type UsagePeriod = AccountHealthWindowKey

export const USAGE_PERIODS: UsagePeriod[] = ACCOUNT_HEALTH_WINDOWS

export const DEFAULT_USAGE_PERIOD: UsagePeriod = '7d'

/**
 * The page's one number: usage valued at official list prices (the backend's
 * official_cost) in the chosen period. 0 when the account had no use.
 */
export function usageIn(row: { windows?: Partial<AccountHealthWindows> | null }, period: UsagePeriod): number {
  return row.windows?.[period]?.official_cost || 0
}

export function totalUsage(rows: Array<{ windows?: Partial<AccountHealthWindows> | null }>, period: UsagePeriod): number {
  return rows.reduce((sum, row) => sum + usageIn(row, period), 0)
}

/** $0, <$0.01, $12.40, $1,240. Cents below $1,000, whole dollars from there on. */
export function formatMoney(value: number): string {
  const v = value || 0
  const abs = Math.abs(v)
  const sign = v < 0 ? '-' : ''
  if (abs === 0) return '$0'
  if (abs < 0.01) return `${sign}<$0.01`
  if (abs < 1_000) return `${sign}$${abs.toFixed(2)}`
  return `${sign}$${Math.round(abs).toLocaleString('en-US')}`
}

export function formatPercent(rate: number): string {
  const pct = (rate || 0) * 100
  return `${pct >= 10 || pct === 0 ? pct.toFixed(0) : pct.toFixed(1)}%`
}

function sameLocalDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate()
}

/**
 * When a resting account takes requests again: "00:20" later today, "Dec 10, 00:20"
 * on another day. Empty when the time is unknown or already past.
 */
export function formatResumeTime(until: string | null | undefined, locale: string, now: Date = new Date()): string {
  if (!until) return ''
  const at = new Date(until)
  if (isNaN(at.getTime()) || at.getTime() <= now.getTime()) return ''
  const time: Intl.DateTimeFormatOptions = { hour: '2-digit', minute: '2-digit', hour12: false }
  const options: Intl.DateTimeFormatOptions = sameLocalDay(at, now) ? time : { month: 'short', day: 'numeric', ...time }
  return new Intl.DateTimeFormat(locale, options).format(at)
}
