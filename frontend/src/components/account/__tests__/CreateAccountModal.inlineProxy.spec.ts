import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { createAccountMock, deleteProxyMock, showErrorMock } = vi.hoisted(() => ({
  createAccountMock: vi.fn(),
  deleteProxyMock: vi.fn(),
  showErrorMock: vi.fn(),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: showErrorMock, showSuccess: vi.fn(), showWarning: vi.fn() }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ isSimpleMode: true }),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      create: createAccountMock,
      probeUpstreamBilling: vi.fn().mockResolvedValue({}),
      previewUpstreamGroup: vi.fn(),
      syncUpstreamModels: vi.fn().mockResolvedValue({ models: [], metadata: {} }),
      checkMixedChannelRisk: vi.fn().mockResolvedValue({ has_risk: false }),
    },
    proxies: { delete: deleteProxyMock },
    settings: {
      getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false, providers: [] }),
      getSettings: vi.fn().mockResolvedValue({}),
    },
    tlsFingerprintProfiles: { list: vi.fn().mockResolvedValue([]) },
  },
}))

vi.mock('@/api/admin/accounts', () => ({
  getAntigravityDefaultModelMapping: vi.fn().mockResolvedValue([]),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

import CreateAccountModal from '../CreateAccountModal.vue'

const BaseDialogStub = defineComponent({
  name: 'BaseDialog',
  props: { show: { type: Boolean, default: false } },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
})

const ConfirmDialogStub = defineComponent({
  name: 'ConfirmDialog',
  props: { show: Boolean, title: String, confirmText: String, cancelText: String },
  emits: ['confirm', 'cancel'],
  template: `<div v-if="show" data-test="confirm" :data-title="title">
    <button type="button" data-test="confirm-yes" @click="$emit('confirm')">{{ confirmText }}</button>
    <button type="button" data-test="confirm-no" @click="$emit('cancel')">{{ cancelText }}</button>
  </div>`,
})

const ProxySelectorStub = defineComponent({
  name: 'ProxySelector',
  props: { modelValue: { type: Number, default: null }, proxies: Array, allowCreate: Boolean, warnShared: Boolean },
  emits: ['update:modelValue', 'proxy-created', 'proxy-added', 'proxy-deleted', 'pending-change'],
  template: '<div data-test="proxy-selector" />',
})

function mountModal() {
  return mount(CreateAccountModal, {
    props: { show: true, proxies: [], groups: [] },
    global: {
      stubs: {
        BaseDialog: BaseDialogStub,
        ConfirmDialog: ConfirmDialogStub,
        ProxySelector: ProxySelectorStub,
        OAuthAuthorizationFlow: true,
        Select: true,
        Icon: true,
        PlatformIcon: true,
        ProxyAdBanner: true,
        GroupSelector: true,
        ModelWhitelistSelector: true,
        QuotaLimitCard: true,
      },
    },
  })
}

const proxy = { id: 5, name: 'inline', protocol: 'socks5', host: 'h.example', port: 1080, account_count: 0 }

function selector(wrapper: ReturnType<typeof mountModal>) {
  return wrapper.getComponent(ProxySelectorStub)
}

function cleanupPrompt(wrapper: ReturnType<typeof mountModal>) {
  return wrapper.find('[data-test="confirm"][data-title="admin.proxies.quickCreate.cleanupTitle"]')
}

async function fillApiKeyAccount(wrapper: ReturnType<typeof mountModal>) {
  const consoleButton = wrapper.findAll('button').find((b) => b.text().includes('admin.accounts.claudeConsole'))
  await consoleButton!.trigger('click')
  await wrapper.get('form#create-account-form input[type="text"]').setValue('inline proxy account')
  await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
}

describe('CreateAccountModal inline proxy', () => {
  beforeEach(() => {
    createAccountMock.mockReset().mockResolvedValue({ id: 42, platform: 'anthropic', type: 'apikey' })
    deleteProxyMock.mockReset().mockResolvedValue({ message: 'ok' })
    showErrorMock.mockReset()
  })

  it('enables inline create and the shared warning on the selector', () => {
    const wrapper = mountModal()
    expect(selector(wrapper).props('allowCreate')).toBe(true)
    expect(selector(wrapper).props('warnShared')).toBe(true)
    expect(wrapper.find('[data-tour="account-form-proxy"] [data-test="proxy-selector"]').exists()).toBe(true)
  })

  it('disables Next/Create with a reason while an inline proxy is untested', async () => {
    const wrapper = mountModal()
    const submit = () => wrapper.get('button[form="create-account-form"]')
    expect(submit().attributes('disabled')).toBeUndefined()

    selector(wrapper).vm.$emit('pending-change', true)
    await flushPromises()
    expect(submit().attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-test="inline-proxy-pending-reason"]').exists()).toBe(true)

    // Enter in a field still submits the form: the handler must refuse too.
    await fillApiKeyAccount(wrapper)
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock).not.toHaveBeenCalled()

    selector(wrapper).vm.$emit('pending-change', false)
    await flushPromises()
    expect(submit().attributes('disabled')).toBeUndefined()
    expect(wrapper.find('[data-test="inline-proxy-pending-reason"]').exists()).toBe(false)
  })

  it('adds a tested inline proxy to the list it passes the selector', async () => {
    const wrapper = mountModal()
    selector(wrapper).vm.$emit('proxy-created', proxy)
    selector(wrapper).vm.$emit('proxy-added', proxy)
    await flushPromises()
    expect(selector(wrapper).props('proxies')).toEqual([proxy])
    expect(wrapper.emitted('proxy-added')?.[0]).toEqual([proxy])
  })

  it('asks to delete an unused inline proxy on cancel, and deletes it on confirm', async () => {
    const wrapper = mountModal()
    selector(wrapper).vm.$emit('proxy-created', proxy)
    await flushPromises()

    await wrapper.findAll('button').find((b) => b.text() === 'common.cancel')!.trigger('click')
    expect(wrapper.emitted('close')).toBeUndefined()
    expect(cleanupPrompt(wrapper).exists()).toBe(true)

    await wrapper.get('[data-test="confirm-yes"]').trigger('click')
    await flushPromises()
    expect(deleteProxyMock).toHaveBeenCalledWith(5)
    expect(wrapper.emitted('proxy-deleted')?.[0]).toEqual([5])
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('keeps the proxy when the user chooses Keep', async () => {
    const wrapper = mountModal()
    selector(wrapper).vm.$emit('proxy-created', proxy)
    await flushPromises()
    await wrapper.findAll('button').find((b) => b.text() === 'common.cancel')!.trigger('click')
    await wrapper.get('[data-test="confirm-no"]').trigger('click')
    await flushPromises()
    expect(deleteProxyMock).not.toHaveBeenCalled()
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('does not prompt when the account was created with the inline proxy', async () => {
    const wrapper = mountModal()
    selector(wrapper).vm.$emit('proxy-created', proxy)
    selector(wrapper).vm.$emit('proxy-added', proxy)
    selector(wrapper).vm.$emit('update:modelValue', 5)
    await flushPromises()
    await fillApiKeyAccount(wrapper)
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0][0]).toMatchObject({ proxy_id: 5 })
    expect(wrapper.emitted('created')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
    expect(cleanupPrompt(wrapper).exists()).toBe(false)
    expect(deleteProxyMock).not.toHaveBeenCalled()
  })
})
