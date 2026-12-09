/**
 * Account health API.
 *
 * Per-account usage over five windows (today, 24h, 7d, 14d, 30d) plus health
 * detail (errors, latency, last success / error) for one detail window, and the
 * current rate-limit / overload state. AI account owners only receive their own
 * accounts and never internal usage; the backend enforces both, so owners never
 * send owner_user_id and their exclude_internal is ignored.
 */

import { apiClient } from '../client'

/** Detail window for errors / latency. `1d` = today since midnight in the site timezone. */
export type AccountHealthRange = '1h' | '1d' | '24h' | '7d'

/** Usage matrix windows, in display order. */
export type AccountHealthWindowKey = '1d' | '24h' | '7d' | '14d' | '30d'

export const ACCOUNT_HEALTH_WINDOWS: AccountHealthWindowKey[] = ['1d', '24h', '7d', '14d', '30d']

export type AccountHealthErrorCategory =
  | 'rate_limit'
  | 'overloaded'
  | 'auth'
  | 'upstream_5xx'
  | 'timeout'
  | 'other'

export const ACCOUNT_HEALTH_ERROR_CATEGORIES: AccountHealthErrorCategory[] = [
  'rate_limit',
  'overloaded',
  'auth',
  'upstream_5xx',
  'timeout',
  'other'
]

export type AccountHealthErrorCounts = Record<AccountHealthErrorCategory, number>

/** Usage of one account (or a total) in one window. */
export interface AccountHealthWindow {
  requests: number
  tokens_in: number
  tokens_out: number
  /** Cache creation + cache read tokens. */
  tokens_cache: number
  /** USD at official list price. */
  official_cost: number
  /** USD owed to the account owner (exact ledger), filtered the same way as the usage. */
  earnings: number
  /** Admins only: USD billed to users. */
  cost?: number
  /** Admins only: USD, official price × account multiplier. */
  account_cost?: number
}

export type AccountHealthWindows = Record<AccountHealthWindowKey, AccountHealthWindow>

export interface AccountHealthItem {
  id: number
  name: string
  platform: string
  type: string
  status: string
  schedulable: boolean
  rate_limit_reset_at: string | null
  overload_until: string | null
  temp_unschedulable_until: string | null
  rate_limited: boolean
  overloaded: boolean
  temp_unschedulable: boolean
  error_message: string
  requests_ok: number
  errors_total: number
  errors: AccountHealthErrorCounts
  /** 0..1 = errors_total / (requests_ok + errors_total); 0 when there is no traffic. */
  error_rate: number
  ttft_p50_ms: number | null
  ttft_p95_ms: number | null
  duration_p50_ms: number | null
  tokens_in: number
  tokens_out: number
  /** Cache creation + cache read tokens. */
  tokens_cache: number
  /** Admins only (absent for owners): USD billed to users, sum of actual_cost. */
  cost?: number
  /** USD at official list price. */
  official_cost: number
  /** USD owner payable for the window (exact settlement ledger). */
  earnings: number
  /** Requests the ledger has not split yet; excluded from earnings. */
  pending_requests: number
  /** Admins only: USD, official price × account multiplier. */
  account_cost?: number
  /** The account's owner (null = unowned). */
  owner_user_id?: number | null
  /** Admins only. */
  owner_email?: string
  owner_username?: string
  last_success_at: string | null
  last_error_at: string | null
  last_error_category: AccountHealthErrorCategory | ''
  last_error_status: number | null
  /** Present when requested with `windows`. */
  windows?: AccountHealthWindows
}

export interface AccountHealthWindowSpan {
  key: AccountHealthWindowKey
  start_time: string
  end_time: string
}

export interface AccountHealthInternalUsage {
  /** Admins only: an internal user list is configured, so the switch can be used. Always false for owners. */
  available: boolean
  /** This response leaves internal usage out (usage, money and errors alike). */
  excluded: boolean
}

export interface AccountHealthResponse {
  range: AccountHealthRange
  start_time: string
  end_time: string
  items: AccountHealthItem[]
  /** Site timezone used for "today". */
  timezone?: string
  internal_usage?: AccountHealthInternalUsage
  windows?: AccountHealthWindowSpan[]
  /** Internal usage left out on the listed accounts (only when excluded). */
  excluded?: Partial<AccountHealthWindows>
}

export interface AccountHealthQuery {
  range?: AccountHealthRange
  /** Admins only: restrict to one owner's accounts. */
  ownerUserId?: number | null
  /** Admins only: leave out usage and errors of the configured internal users. Owners always have them left out. */
  excludeInternal?: boolean
  /** Include the five-window usage matrix. */
  windows?: boolean
}

/**
 * Get per-account health.
 *
 * Without options this keeps the original contract (24h detail, nothing
 * excluded, no matrix).
 */
export async function getAccountHealth(query: AccountHealthQuery = {}): Promise<AccountHealthResponse> {
  const params: Record<string, string | number | boolean> = { range: query.range ?? '24h' }
  if (query.ownerUserId !== undefined && query.ownerUserId !== null) params.owner_user_id = query.ownerUserId
  if (query.excludeInternal) params.exclude_internal = true
  if (query.windows) params.windows = true
  const { data } = await apiClient.get<AccountHealthResponse>('/admin/accounts/health', { params })
  return data
}

export interface AccountHealthUserLabel {
  id: number
  email: string
  username: string
}

/** Admins only: users whose traffic counts as internal. */
export interface AccountHealthInternalUsers {
  user_ids: number[]
  users: AccountHealthUserLabel[]
  max: number
}

export async function getInternalUsers(): Promise<AccountHealthInternalUsers> {
  const { data } = await apiClient.get<AccountHealthInternalUsers>('/admin/settings/account-health-internal-users')
  return data
}

export async function updateInternalUsers(userIds: number[]): Promise<AccountHealthInternalUsers> {
  const { data } = await apiClient.put<AccountHealthInternalUsers>('/admin/settings/account-health-internal-users', {
    user_ids: userIds
  })
  return data
}

export const accountHealthAPI = {
  getAccountHealth,
  getInternalUsers,
  updateInternalUsers
}

export default accountHealthAPI
