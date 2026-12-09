import { describe, expect, it } from 'vitest'

import {
  ACCOUNT_CONDITIONS,
  accountCondition,
  accountNote,
  countConditions,
  faultKind,
  sortAccounts
} from '../accountHealthStatus'

type Input = Parameters<typeof accountNote>[0] & { name: string; usage?: number }

function item(overrides: Partial<Input> = {}): Input {
  return {
    name: 'a',
    status: 'active',
    schedulable: true,
    error_message: '',
    rate_limited: false,
    overloaded: false,
    temp_unschedulable: false,
    rate_limit_reset_at: null,
    overload_until: null,
    temp_unschedulable_until: null,
    ...overrides
  }
}

describe('accountCondition', () => {
  it('is faulty only when the account is in an error state', () => {
    expect(accountCondition(item({ status: 'error' }))).toBe('faulty')
    expect(accountCondition(item({ status: 'error', schedulable: false }))).toBe('faulty')
  })

  it('is paused when switched off, never faulty', () => {
    expect(accountCondition(item({ status: 'disabled' }))).toBe('paused')
    expect(accountCondition(item({ schedulable: false }))).toBe('paused')
  })

  it('stays healthy while resting until a limit ends by itself', () => {
    expect(accountCondition(item())).toBe('healthy')
    expect(accountCondition(item({ rate_limited: true }))).toBe('healthy')
    expect(accountCondition(item({ overloaded: true }))).toBe('healthy')
    expect(accountCondition(item({ temp_unschedulable: true }))).toBe('healthy')
  })
})

describe('countConditions', () => {
  it('always adds up to the number of accounts', () => {
    const rows = [
      item(),
      item({ rate_limited: true }),
      item({ status: 'error' }),
      item({ status: 'disabled' }),
      item({ schedulable: false }),
      item({ status: 'something-new' })
    ]
    const c = countConditions(rows)
    expect(c).toEqual({ total: 6, healthy: 2, paused: 3, faulty: 1 })
    expect(ACCOUNT_CONDITIONS.reduce((sum, k) => sum + c[k], 0)).toBe(c.total)
    expect(countConditions([])).toEqual({ total: 0, healthy: 0, paused: 0, faulty: 0 })
  })
})

describe('sortAccounts', () => {
  it('puts healthy first and faulty last, larger usage first within each', () => {
    const rows = [
      item({ name: 'broken-big', status: 'error', usage: 900 }),
      item({ name: 'ok-small', usage: 1 }),
      item({ name: 'off', schedulable: false, usage: 50 }),
      item({ name: 'ok-big', usage: 40 }),
      item({ name: 'resting', rate_limited: true, usage: 40 }),
      item({ name: 'broken-small', status: 'error', usage: 2 })
    ]
    const sorted = sortAccounts(rows, (r) => r.usage ?? 0).map((r) => r.name)
    expect(sorted).toEqual(['ok-big', 'resting', 'ok-small', 'off', 'broken-big', 'broken-small'])
    // The input is left alone.
    expect(rows[0].name).toBe('broken-big')
  })
})

describe('faultKind', () => {
  it('reads the error text the backend stores into one plain kind', () => {
    const cases: Array<[string, ReturnType<typeof faultKind>]> = [
      ['Token revoked (401): account authentication permanently revoked', 'sign_in'],
      ['Authentication failed (401): invalid or expired credentials', 'sign_in'],
      ['OAuth 401: invalid token', 'sign_in'],
      ['Token refresh failed (non-retryable): invalid_grant', 'sign_in'],
      ['openai access_token expired and refresh_token is missing', 'sign_in'],
      ['Service account token rejected (400): bad key', 'sign_in'],
      ['Access forbidden (403): account may be suspended or lack permissions', 'restricted'],
      ['Account violation (403): terms of service violation', 'restricted'],
      ['Organization disabled (400): this organization has been disabled', 'restricted'],
      ['Workspace deactivated (402): workspace has been deactivated', 'restricted'],
      ['Validation required (403): account needs Google verification', 'verify'],
      ['Identity verification required (400): please verify', 'verify'],
      ['Credit balance exhausted (400): your credit balance is too low', 'billing'],
      ['Payment required (402): insufficient balance or billing issue', 'billing'],
      ['Stream data interval timeout (repeated failures) for model: x', 'other'],
      ['Custom error code 500: boom', 'other'],
      ['', 'other']
    ]
    for (const [text, kind] of cases) expect(faultKind(text), text).toBe(kind)
    expect(faultKind(undefined)).toBe('other')
  })
})

describe('accountNote', () => {
  it('explains a faulty account by its kind of fault', () => {
    expect(accountNote(item({ status: 'error', error_message: 'Token revoked (401)' }))).toEqual({ kind: 'fault', fault: 'sign_in' })
  })

  it('says when a resting account resumes', () => {
    expect(accountNote(item({ rate_limited: true, rate_limit_reset_at: '2099-01-01T00:20:00Z' }))).toEqual({
      kind: 'resting',
      cause: 'limit',
      until: '2099-01-01T00:20:00Z'
    })
    expect(accountNote(item({ overloaded: true, overload_until: null }))).toEqual({ kind: 'resting', cause: 'busy', until: null })
    expect(accountNote(item({ temp_unschedulable: true, temp_unschedulable_until: 'x' }))).toEqual({
      kind: 'resting',
      cause: 'break',
      until: 'x'
    })
  })

  it('says a paused account is switched off, and nothing for a working one', () => {
    expect(accountNote(item({ schedulable: false, rate_limited: true }))).toEqual({ kind: 'paused' })
    expect(accountNote(item())).toEqual({ kind: 'none' })
  })
})
