import type {
  AccountHealthItem,
  AccountHealthWindow,
  AccountHealthWindowKey,
  AccountHealthWindows
} from '@/api/admin/accountHealth'
import { ACCOUNT_HEALTH_WINDOWS } from '@/api/admin/accountHealth'

/** What each matrix cell shows. One measure at a time keeps five columns scannable. */
export type AccountHealthMeasure = 'official_cost' | 'earnings' | 'requests' | 'tokens'

export const ACCOUNT_HEALTH_MEASURES: AccountHealthMeasure[] = ['official_cost', 'earnings', 'requests', 'tokens']

export function emptyWindow(): AccountHealthWindow {
  return { requests: 0, tokens_in: 0, tokens_out: 0, tokens_cache: 0, official_cost: 0, earnings: 0 }
}

export function totalTokens(w: AccountHealthWindow | undefined): number {
  if (!w) return 0
  return (w.tokens_in || 0) + (w.tokens_out || 0) + (w.tokens_cache || 0)
}

export function measureValue(w: AccountHealthWindow | undefined, measure: AccountHealthMeasure): number {
  if (!w) return 0
  if (measure === 'tokens') return totalTokens(w)
  return w[measure] || 0
}

export function isMoneyMeasure(measure: AccountHealthMeasure): boolean {
  return measure === 'official_cost' || measure === 'earnings'
}

/** 0 → 0, 1234 → 1.2K, 12_400_000 → 12.4M; whole numbers under 10K stay exact. */
export function formatCount(value: number): string {
  const n = Math.round(value || 0)
  const abs = Math.abs(n)
  if (abs < 10_000) return n.toLocaleString('en-US')
  if (abs < 1_000_000) return `${(n / 1_000).toFixed(abs < 100_000 ? 1 : 0)}K`
  if (abs < 1_000_000_000) return `${(n / 1_000_000).toFixed(abs < 100_000_000 ? 1 : 0)}M`
  return `${(n / 1_000_000_000).toFixed(1)}B`
}

/** $0, <$0.01, $12.40, $1,240, $12.4K. Cents below $1,000; compact above $10K. */
export function formatMoney(value: number): string {
  const v = value || 0
  const abs = Math.abs(v)
  const sign = v < 0 ? '-' : ''
  if (abs === 0) return '$0'
  if (abs < 0.01) return `${sign}<$0.01`
  if (abs < 1_000) return `${sign}$${abs.toFixed(2)}`
  if (abs < 10_000) return `${sign}$${Math.round(abs).toLocaleString('en-US')}`
  return `${sign}$${formatCount(abs)}`
}

/**
 * Narrow money for the phone strip (about 60px per window): cents only below
 * $100, whole dollars to $9,999, compact above. "$811" instead of "$811.40".
 */
export function formatMoneyShort(value: number): string {
  const v = value || 0
  const abs = Math.abs(v)
  if (abs < 100) return formatMoney(v)
  const sign = v < 0 ? '-' : ''
  if (abs < 10_000) return `${sign}$${Math.round(abs).toLocaleString('en-US')}`
  return `${sign}$${formatCount(abs)}`
}

export function formatMeasure(value: number, measure: AccountHealthMeasure, short = false): string {
  if (!isMoneyMeasure(measure)) return formatCount(value)
  return short ? formatMoneyShort(value) : formatMoney(value)
}

/** True when nothing was left out in any window (then the reconcile row is noise). */
export function isEmptyExcluded(excluded: Partial<AccountHealthWindows> | null | undefined): boolean {
  if (!excluded) return true
  return ACCOUNT_HEALTH_WINDOWS.every((k) => {
    const w = excluded[k]
    return !w || ((w.requests || 0) === 0 && (w.official_cost || 0) === 0 && (w.earnings || 0) === 0)
  })
}

/** Sum windows across rows (totals, per-owner subtotals). Admin-only money fields add up when present. */
export function sumWindows(rows: Array<{ windows?: AccountHealthWindows } | AccountHealthItem>): AccountHealthWindows {
  const out = {} as AccountHealthWindows
  for (const key of ACCOUNT_HEALTH_WINDOWS) out[key] = emptyWindow()
  for (const row of rows) {
    for (const key of ACCOUNT_HEALTH_WINDOWS) {
      const w = row.windows?.[key]
      if (!w) continue
      const acc = out[key]
      acc.requests += w.requests || 0
      acc.tokens_in += w.tokens_in || 0
      acc.tokens_out += w.tokens_out || 0
      acc.tokens_cache += w.tokens_cache || 0
      acc.official_cost += w.official_cost || 0
      acc.earnings += w.earnings || 0
      if (w.cost !== undefined) acc.cost = (acc.cost ?? 0) + w.cost
      if (w.account_cost !== undefined) acc.account_cost = (acc.account_cost ?? 0) + w.account_cost
    }
  }
  return out
}

/** Largest value per window, used to scale the share bars. */
export function windowMaxima(
  rows: Array<{ windows?: AccountHealthWindows }>,
  measure: AccountHealthMeasure
): Record<AccountHealthWindowKey, number> {
  const out = {} as Record<AccountHealthWindowKey, number>
  for (const key of ACCOUNT_HEALTH_WINDOWS) {
    out[key] = rows.reduce((max, row) => Math.max(max, measureValue(row.windows?.[key], measure)), 0)
  }
  return out
}

export function formatPercent(rate: number): string {
  const pct = (rate || 0) * 100
  return `${pct >= 10 || pct === 0 ? pct.toFixed(0) : pct.toFixed(1)}%`
}

export function formatMs(ms: number | null | undefined): string {
  if (ms === null || ms === undefined) return '-'
  if (ms >= 1000) return `${(ms / 1000).toFixed(ms >= 10000 ? 0 : 1)}s`
  return `${Math.round(ms)}ms`
}
