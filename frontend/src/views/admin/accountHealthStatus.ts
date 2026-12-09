import type { AccountHealthItem } from '@/api/admin/accountHealth'

/**
 * What each account counts as on the Account health page. This file is the one
 * place these rules live; the page, its per-owner summary lines and the sort
 * order all read from here.
 *
 *   faulty   status "error". The provider restricted or disabled the account,
 *            its sign-in expired or was revoked, or the site stopped it after
 *            errors. Someone has to act before it works again.
 *   paused   switched off on purpose: status "disabled", or scheduling turned
 *            off (by hand, or automatically once the account's end date passed).
 *   healthy  everything else, including an account that is only resting until a
 *            rate limit, an overload or a short cooldown ends by itself.
 *
 * Every account is exactly one of the three, so healthy + paused + faulty always
 * equals the number of accounts.
 */
export type AccountCondition = 'healthy' | 'paused' | 'faulty'

export const ACCOUNT_CONDITIONS: AccountCondition[] = ['healthy', 'paused', 'faulty']

type ConditionInput = Pick<AccountHealthItem, 'status' | 'schedulable'>

export function accountCondition(item: ConditionInput): AccountCondition {
  if (item.status === 'error') return 'faulty'
  if (item.status !== 'active' || !item.schedulable) return 'paused'
  return 'healthy'
}

export interface ConditionCounts {
  total: number
  healthy: number
  paused: number
  faulty: number
}

export function countConditions(items: ConditionInput[]): ConditionCounts {
  const counts: ConditionCounts = { total: items.length, healthy: 0, paused: 0, faulty: 0 }
  for (const item of items) counts[accountCondition(item)] += 1
  return counts
}

const CONDITION_ORDER: Record<AccountCondition, number> = { healthy: 0, paused: 1, faulty: 2 }

/**
 * Healthy first, then paused, faulty last; within each, larger usage first, then
 * by name so equal rows keep a stable order.
 */
export function sortAccounts<T extends ConditionInput & { name: string }>(items: T[], usageOf: (item: T) => number): T[] {
  return [...items].sort((a, b) => {
    const byCondition = CONDITION_ORDER[accountCondition(a)] - CONDITION_ORDER[accountCondition(b)]
    if (byCondition !== 0) return byCondition
    const byUsage = usageOf(b) - usageOf(a)
    if (byUsage !== 0) return byUsage
    return a.name.localeCompare(b.name)
  })
}

/** Why a faulty account stopped, in the terms an account owner can act on. */
export type FaultKind = 'sign_in' | 'restricted' | 'verify' | 'billing' | 'other'

// Matched against the error text the backend stores on the account. Checked in
// this order: a verification request mentions 403 too, and a deactivated
// workspace comes back as 402 like a billing problem.
const FAULT_PATTERNS: Array<[FaultKind, RegExp]> = [
  ['verify', /verif|validation required/i],
  [
    'sign_in',
    /\b401\b|unauthori[sz]ed|revoked|invalid_grant|token refresh failed|refresh_token|token rejected|authentication failed|(token|credentials?|session)\b[^.|]{0,20}\bexpired|expired\b[^.|]{0,20}\b(token|credentials?)/i
  ],
  ['restricted', /\b403\b|forbidden|suspend|disabled|deactivat|violation|banned|restricted|terms of service/i],
  ['billing', /\b402\b|credit|payment|billing|insufficient balance/i]
]

export function faultKind(errorMessage: string | null | undefined): FaultKind {
  const text = errorMessage || ''
  for (const [kind, pattern] of FAULT_PATTERNS) {
    if (pattern.test(text)) return kind
  }
  return 'other'
}

/**
 * The one sentence an account's details open with:
 *   fault    faulty, with the kind of fault
 *   resting  healthy but not taking requests until a limit ends by itself
 *   paused   switched off
 *   none     healthy and working, nothing to say
 */
export type AccountNote =
  | { kind: 'fault'; fault: FaultKind }
  | { kind: 'resting'; cause: 'limit' | 'busy' | 'break'; until: string | null }
  | { kind: 'paused' }
  | { kind: 'none' }

type NoteInput = ConditionInput &
  Pick<
    AccountHealthItem,
    | 'error_message'
    | 'rate_limited'
    | 'overloaded'
    | 'temp_unschedulable'
    | 'rate_limit_reset_at'
    | 'overload_until'
    | 'temp_unschedulable_until'
  >

export function accountNote(item: NoteInput): AccountNote {
  const condition = accountCondition(item)
  if (condition === 'faulty') return { kind: 'fault', fault: faultKind(item.error_message) }
  if (condition === 'paused') return { kind: 'paused' }
  if (item.rate_limited) return { kind: 'resting', cause: 'limit', until: item.rate_limit_reset_at }
  if (item.overloaded) return { kind: 'resting', cause: 'busy', until: item.overload_until }
  if (item.temp_unschedulable) return { kind: 'resting', cause: 'break', until: item.temp_unschedulable_until }
  return { kind: 'none' }
}

/** Dot and label colours per condition. */
export const CONDITION_DOT: Record<AccountCondition, string> = {
  healthy: 'bg-emerald-500',
  paused: 'bg-gray-400 dark:bg-gray-500',
  faulty: 'bg-red-500'
}

export const CONDITION_TEXT: Record<AccountCondition, string> = {
  healthy: 'text-emerald-700 dark:text-emerald-400',
  paused: 'text-gray-500 dark:text-gray-400',
  faulty: 'text-red-700 dark:text-red-400'
}
