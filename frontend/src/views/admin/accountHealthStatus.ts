import type { AccountHealthItem } from '@/api/admin/accountHealth'

/**
 * Account health thresholds — the single source of truth for the Account Health page.
 *
 * Evaluated in this order (first match wins):
 *   1. failing       account status is "error" (upstream marked it broken, e.g. revoked token)
 *   2. disabled      status is not "active", or the account is not schedulable (paused by hand)
 *   3. rate_limited  currently rate-limited, overloaded or temporarily unschedulable
 *                    (a live cooldown is more actionable than the historical error rate)
 *   4. failing       error rate >= FAILING_ERROR_RATE with at least MIN_SAMPLE requests
 *   5. degraded      error rate >= DEGRADED_ERROR_RATE with at least MIN_SAMPLE requests
 *   6. idle          no traffic at all in the selected range
 *   7. healthy       otherwise
 *
 * MIN_SAMPLE keeps one stray error on a barely used account from flagging it.
 */
export const ACCOUNT_HEALTH_THRESHOLDS = {
  /** Minimum requests (ok + errors) before the error rate is trusted. */
  MIN_SAMPLE: 5,
  /** Error rate (0..1) at or above which the account is failing. */
  FAILING_ERROR_RATE: 0.2,
  /** Error rate (0..1) at or above which the account is degraded. */
  DEGRADED_ERROR_RATE: 0.05
} as const

export type AccountHealthStatus = 'healthy' | 'degraded' | 'failing' | 'rate_limited' | 'disabled' | 'idle'

type HealthInput = Pick<
  AccountHealthItem,
  | 'status'
  | 'schedulable'
  | 'rate_limited'
  | 'overloaded'
  | 'temp_unschedulable'
  | 'requests_ok'
  | 'errors_total'
  | 'error_rate'
>

export function deriveAccountHealth(item: HealthInput): AccountHealthStatus {
  const { MIN_SAMPLE, FAILING_ERROR_RATE, DEGRADED_ERROR_RATE } = ACCOUNT_HEALTH_THRESHOLDS

  if (item.status === 'error') return 'failing'
  if (item.status !== 'active' || !item.schedulable) return 'disabled'
  if (item.rate_limited || item.overloaded || item.temp_unschedulable) return 'rate_limited'

  const sample = (item.requests_ok || 0) + (item.errors_total || 0)
  const errorRate = item.error_rate || 0
  if (sample >= MIN_SAMPLE) {
    if (errorRate >= FAILING_ERROR_RATE) return 'failing'
    if (errorRate >= DEGRADED_ERROR_RATE) return 'degraded'
  }
  if (sample === 0) return 'idle'
  return 'healthy'
}

/** Colour family of a status, shared by the dot and the label. */
export type AccountHealthTone = 'ok' | 'warn' | 'bad' | 'muted'

export const ACCOUNT_HEALTH_TONE: Record<AccountHealthStatus, AccountHealthTone> = {
  healthy: 'ok',
  degraded: 'warn',
  failing: 'bad',
  rate_limited: 'warn',
  disabled: 'muted',
  idle: 'muted'
}

export const ACCOUNT_HEALTH_TONE_DOT: Record<AccountHealthTone, string> = {
  ok: 'bg-emerald-500',
  warn: 'bg-amber-500',
  bad: 'bg-red-500',
  muted: 'bg-gray-400 dark:bg-gray-500'
}

export const ACCOUNT_HEALTH_TONE_TEXT: Record<AccountHealthTone, string> = {
  ok: 'text-emerald-700 dark:text-emerald-400',
  warn: 'text-amber-700 dark:text-amber-400',
  bad: 'text-red-700 dark:text-red-400',
  muted: 'text-gray-500 dark:text-gray-400'
}

/**
 * Why an account is in its current state, most specific first:
 *   error      the account carries an upstream error (status "error")
 *   paused     status is not active / scheduling is off
 *   rate_limit / overload / cooldown  a live cooldown, with the time it ends
 *   error_rate high error rate in the detail window
 *   no_traffic nothing in the detail window
 *   none       healthy, nothing to explain
 */
export type AccountHealthReason =
  | { kind: 'error'; message: string }
  | { kind: 'paused'; inactive: boolean }
  | { kind: 'rate_limit' | 'overload' | 'cooldown'; until: string | null }
  | { kind: 'error_rate'; rate: number }
  | { kind: 'no_traffic' }
  | { kind: 'none' }

type ReasonInput = HealthInput &
  Pick<AccountHealthItem, 'error_message' | 'rate_limit_reset_at' | 'overload_until' | 'temp_unschedulable_until'>

export function deriveAccountHealthReason(item: ReasonInput): AccountHealthReason {
  const health = deriveAccountHealth(item)
  if (item.status === 'error') return { kind: 'error', message: item.error_message || '' }
  if (health === 'disabled') return { kind: 'paused', inactive: item.status !== 'active' }
  if (health === 'rate_limited') {
    if (item.rate_limited) return { kind: 'rate_limit', until: item.rate_limit_reset_at }
    if (item.overloaded) return { kind: 'overload', until: item.overload_until }
    return { kind: 'cooldown', until: item.temp_unschedulable_until }
  }
  if (health === 'failing' || health === 'degraded') return { kind: 'error_rate', rate: item.error_rate || 0 }
  if (health === 'idle') return { kind: 'no_traffic' }
  return { kind: 'none' }
}
