import { describe, expect, it, vi } from 'vitest'

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: vi.fn()
  })
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    // Like vue-i18n, a missing key comes back unchanged. One error key "exists".
    t: (key: string, params?: Record<string, unknown>) =>
      key === 'admin.accounts.oauth.antigravity.errors.ANTIGRAVITY_REFRESH_TOKEN_REJECTED'
        ? `rejected by Google: ${params?.error}`
        : key
  })
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    antigravity: {
      generateAuthUrl: vi.fn(),
      exchangeCode: vi.fn(),
      refreshAntigravityToken: vi.fn()
    }
  }
}))

import { adminAPI } from '@/api/admin'
import { useAntigravityOAuth } from '@/composables/useAntigravityOAuth'

describe('useAntigravityOAuth.validateRefreshToken', () => {
  const refresh = vi.mocked(adminAPI.antigravity.refreshAntigravityToken)

  it("shows Google's reason when the backend says the token was rejected", async () => {
    // The API client rejects with a plain object carrying the backend's reason and metadata.
    refresh.mockRejectedValueOnce({
      status: 400,
      code: 400,
      message: 'Google rejected this refresh token (invalid_grant)',
      reason: 'ANTIGRAVITY_REFRESH_TOKEN_REJECTED',
      metadata: { error: 'invalid_grant' }
    })
    const oauth = useAntigravityOAuth()

    expect(await oauth.validateRefreshToken('some-token', 90)).toBeNull()
    expect(oauth.error.value).toBe('rejected by Google: invalid_grant')
  })

  it('keeps the general message for a failure the backend did not name', async () => {
    refresh.mockRejectedValueOnce({ status: 500, code: 500, message: 'internal error' })
    const oauth = useAntigravityOAuth()

    expect(await oauth.validateRefreshToken('some-token')).toBeNull()
    expect(oauth.error.value).toBe('admin.accounts.oauth.antigravity.failedToValidateRT')
  })
})

describe('useAntigravityOAuth.buildCredentials', () => {
  it('falls back to the submitted refresh token when the response omits it', () => {
    const oauth = useAntigravityOAuth()

    const credentials = oauth.buildCredentials(
      {
        access_token: 'access-token',
        expires_at: 1_900_000_000
      },
      'submitted-refresh-token'
    )

    expect(credentials.refresh_token).toBe('submitted-refresh-token')
  })

  it('prefers a new refresh token returned by the response', () => {
    const oauth = useAntigravityOAuth()

    const credentials = oauth.buildCredentials(
      {
        access_token: 'access-token',
        refresh_token: 'rotated-refresh-token',
        expires_at: 1_900_000_000
      },
      'submitted-refresh-token'
    )

    expect(credentials.refresh_token).toBe('rotated-refresh-token')
  })
})

// This builder is shared by OAuth creation, refresh-token import and reauthorization.
describe('Antigravity subscription metadata', () => {
  it.each(['pro', 'ultra', 'free'])('preserves the upstream %s plan when saving credentials', (plan) => {
    const oauth = useAntigravityOAuth()
    const credentials = oauth.buildCredentials({ plan_type: plan })
    expect(credentials.plan_type).toBe(plan)
  })

  it('does not invent a plan when subscription discovery is unavailable', () => {
    const credentials = useAntigravityOAuth().buildCredentials({})
    expect(credentials).not.toHaveProperty('plan_type')
  })
})
