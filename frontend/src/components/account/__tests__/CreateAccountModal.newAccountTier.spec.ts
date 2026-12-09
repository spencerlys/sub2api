import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ACCOUNT_TIER_STORAGE_KEY } from '@/constants/accountTierPresets'

const { createAccountMock, exchangeCodeMock } = vi.hoisted(() => ({
  createAccountMock: vi.fn(),
  exchangeCodeMock: vi.fn()
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn(), showWarning: vi.fn() })
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ isSimpleMode: true })
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      create: createAccountMock,
      exchangeCode: exchangeCodeMock,
      checkMixedChannelRisk: vi.fn().mockResolvedValue({ has_risk: false })
    },
    settings: {
      getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false, providers: [] }),
      getSettings: vi.fn().mockResolvedValue({})
    },
    tlsFingerprintProfiles: {
      list: vi.fn().mockResolvedValue([])
    }
  }
}))

vi.mock('@/api/admin/accounts', () => ({
  getAntigravityDefaultModelMapping: vi.fn().mockResolvedValue([])
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

import CreateAccountModal from '../CreateAccountModal.vue'

const BaseDialogStub = defineComponent({
  name: 'BaseDialog',
  props: { show: { type: Boolean, default: false } },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>'
})

const OAuthAuthorizationFlowStub = defineComponent({
  name: 'OAuthAuthorizationFlow',
  data: () => ({ inputMethod: 'cookie' }),
  emits: ['cookie-auth'],
  methods: { reset() {} },
  template: '<div data-testid="oauth-flow" />'
})

let pinia: Pinia

function mountModal() {
  return mount(CreateAccountModal, {
    props: { show: true, proxies: [], groups: [] },
    global: {
      plugins: [pinia],
      stubs: {
        BaseDialog: BaseDialogStub,
        OAuthAuthorizationFlow: OAuthAuthorizationFlowStub,
        ConfirmDialog: true,
        Select: true,
        Icon: true,
        PlatformIcon: true,
        ProxySelector: true,
        ProxyAdBanner: true,
        GroupSelector: true,
        ModelWhitelistSelector: true,
        QuotaLimitCard: true
      }
    }
  })
}

type Wrapper = ReturnType<typeof mountModal>

const concurrencyValue = (wrapper: Wrapper) =>
  Number(wrapper.get<HTMLInputElement>('[data-tour="account-form-concurrency"] input').element.value)
const priorityValue = (wrapper: Wrapper) =>
  Number(wrapper.get<HTMLInputElement>('[data-tour="account-form-priority"]').element.value)

// Goes through the session-key path, which creates the account straight from the
// dialog's fields, and returns the create request.
async function createClaudeAccount(wrapper: Wrapper) {
  await wrapper.get('form#create-account-form input[type="text"]').setValue('claude-account')
  await wrapper.get('form#create-account-form').trigger('submit.prevent')
  await flushPromises()
  wrapper.getComponent(OAuthAuthorizationFlowStub).vm.$emit('cookie-auth', 'session-key-example')
  await flushPromises()
  expect(createAccountMock).toHaveBeenCalledTimes(1)
  return createAccountMock.mock.calls[0]![0]
}

const PRO_EXTRA = {
  enable_tls_fingerprint: true,
  session_id_masking_enabled: true,
  max_sessions: 2,
  session_idle_timeout_minutes: 10,
  base_rpm: 25,
  rpm_strategy: 'tiered',
  rpm_sticky_buffer: 5,
  window_cost_limit: 10,
  window_cost_sticky_reserve: 3
}

function setRole(role: 'admin' | 'owner') {
  pinia = createPinia()
  setActivePinia(pinia)
  pinia.state.value.auth = { user: { role } }
}

describe('CreateAccountModal starting tier for new Claude accounts', () => {
  beforeEach(() => {
    localStorage.clear()
    createAccountMock.mockReset().mockResolvedValue({ id: 1, platform: 'anthropic', type: 'oauth' })
    exchangeCodeMock.mockReset().mockResolvedValue({ access_token: 'example-token', email_address: 'user@example.com' })
  })

  afterEach(() => {
    localStorage.clear()
    setActivePinia(undefined)
  })

  it('starts an admin-created account on the Pro tier and saves its values', async () => {
    setRole('admin')
    const wrapper = mountModal()

    expect(concurrencyValue(wrapper)).toBe(2)
    expect(priorityValue(wrapper)).toBe(2)
    expect(wrapper.get('[data-testid="new-account-tier-pro"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-testid="new-account-tier-custom"]').exists()).toBe(false)

    const payload = await createClaudeAccount(wrapper)
    expect(payload).toMatchObject({ platform: 'anthropic', type: 'oauth', concurrency: 2, load_factor: 3, priority: 2 })
    expect(payload.extra).toMatchObject(PRO_EXTRA)
    wrapper.unmount()
  })

  it('applies another tier the admin picks before saving', async () => {
    setRole('admin')
    const wrapper = mountModal()

    await wrapper.get('[data-testid="new-account-tier-max5"]').trigger('click')
    expect(wrapper.get('[data-testid="new-account-tier-max5"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.get('[data-testid="new-account-tier-pro"]').attributes('aria-pressed')).toBe('false')
    expect(concurrencyValue(wrapper)).toBe(5)

    const payload = await createClaudeAccount(wrapper)
    expect(payload).toMatchObject({ concurrency: 5, load_factor: 8, priority: 1 })
    expect(payload.extra).toMatchObject({
      max_sessions: 5,
      base_rpm: 50,
      rpm_sticky_buffer: 10,
      window_cost_limit: 45,
      window_cost_sticky_reserve: 10
    })
    wrapper.unmount()
  })

  it('uses the Pro values the admin saved on the tier page', async () => {
    setRole('admin')
    localStorage.setItem(
      ACCOUNT_TIER_STORAGE_KEY,
      JSON.stringify({ anthropic: { pro: { concurrency: 3, window_cost_limit: 12 } } })
    )
    const wrapper = mountModal()

    expect(concurrencyValue(wrapper)).toBe(3)
    const payload = await createClaudeAccount(wrapper)
    expect(payload.concurrency).toBe(3)
    expect(payload.extra).toMatchObject({ ...PRO_EXTRA, window_cost_limit: 12 })
    wrapper.unmount()
  })

  it('shows Custom once a limit is edited by hand and keeps the edited value', async () => {
    setRole('admin')
    const wrapper = mountModal()

    await wrapper.get('[data-tour="account-form-concurrency"] input').setValue('4')
    expect(wrapper.find('[data-testid="new-account-tier-custom"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="new-account-tier-pro"]').attributes('aria-pressed')).toBe('false')

    const payload = await createClaudeAccount(wrapper)
    expect(payload.concurrency).toBe(4)
    expect(payload.extra).toMatchObject({ max_sessions: 2, window_cost_limit: 10 })
    wrapper.unmount()
  })

  it('gives owners the built-in Pro values with no tier choice', async () => {
    setRole('owner')
    localStorage.setItem(
      ACCOUNT_TIER_STORAGE_KEY,
      JSON.stringify({ anthropic: { pro: { concurrency: 3, window_cost_limit: 12 } } })
    )
    const wrapper = mountModal()

    expect(wrapper.find('[data-testid="new-account-tier"]').exists()).toBe(false)
    expect(concurrencyValue(wrapper)).toBe(2)

    const payload = await createClaudeAccount(wrapper)
    expect(payload).toMatchObject({ concurrency: 2, load_factor: 3, priority: 2 })
    expect(payload.extra).toMatchObject(PRO_EXTRA)
    wrapper.unmount()
  })

  it('keeps the existing defaults for other platforms and goes back to Pro for Claude', async () => {
    setRole('admin')
    const wrapper = mountModal()
    const selectPlatform = async (label: string) => {
      const button = wrapper.findAll('button').find((candidate) => candidate.text().includes(label))
      expect(button).toBeDefined()
      await button!.trigger('click')
    }

    await selectPlatform('OpenAI')
    expect(concurrencyValue(wrapper)).toBe(8)
    expect(priorityValue(wrapper)).toBe(1)
    expect(wrapper.find('[data-testid="new-account-tier"]').exists()).toBe(false)

    await selectPlatform('Anthropic')
    expect(concurrencyValue(wrapper)).toBe(2)
    expect(priorityValue(wrapper)).toBe(2)
    expect(wrapper.get('[data-testid="new-account-tier-pro"]').attributes('aria-pressed')).toBe('true')
    wrapper.unmount()
  })
})
