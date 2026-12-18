import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import ProxySelector from '../ProxySelector.vue'
import type { Proxy } from '@/types'

vi.mock('@/api/admin', () => ({ adminAPI: { proxies: { testProxy: vi.fn() } } }))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string, n?: unknown) => (n === undefined ? key : `${key}:${JSON.stringify(n)}`) })
}))
enableAutoUnmount(afterEach)
beforeEach(() => { vi.clearAllMocks() })

const QuickCreateStub = defineComponent({
  name: 'ProxyQuickCreate',
  emits: ['created', 'ready', 'deleted', 'status', 'close'],
  template: '<div data-test="quick-create-stub" />'
})

const proxies = [
  { id: 1, name: 'Fresh', host: 'a.example', port: 1080, protocol: 'socks5', account_count: 0 },
  { id: 2, name: 'Busy', host: 'b.example', port: 1080, protocol: 'socks5', account_count: 3 },
  { id: 3, name: 'Mine', host: 'c.example', port: 1080, protocol: 'socks5', account_count: 1 }
] as Proxy[]

function mountSelector(props: Record<string, unknown> = {}) {
  return mount(ProxySelector, {
    props: { modelValue: null, proxies, ...props },
    global: { stubs: { Icon: true, ProxyQuickCreate: QuickCreateStub } }
  })
}

describe('ProxySelector allowCreate', () => {
  it('hides the new-proxy item by default', async () => {
    const wrapper = mountSelector()
    await wrapper.get('.select-trigger').trigger('click')
    expect(wrapper.find('[data-test="proxy-create-new"]').exists()).toBe(false)
  })

  it('shows the new-proxy item when allowed and opens the inline panel', async () => {
    const wrapper = mountSelector({ allowCreate: true })
    await wrapper.get('.select-trigger').trigger('click')
    const item = wrapper.get('[data-test="proxy-create-new"]')
    expect(item.element.tagName).toBe('BUTTON')
    expect(item.text()).toBe('admin.proxies.quickCreate.newProxy')
    // The create item is not counted as a proxy option.
    expect(wrapper.findAll('.select-option')).toHaveLength(4)

    await item.trigger('click')
    expect(wrapper.find('[data-test="quick-create-stub"]').exists()).toBe(true)
    expect(wrapper.emitted('pending-change')?.at(-1)).toEqual([true])
  })

  it('relays panel events: ready adds and selects, pending clears; delete and close propagate', async () => {
    const wrapper = mountSelector({ allowCreate: true })
    await wrapper.get('.select-trigger').trigger('click')
    await wrapper.get('[data-test="proxy-create-new"]').trigger('click')
    const panel = wrapper.getComponent(QuickCreateStub)
    const created = { id: 9, name: 'New', host: 'n.example', port: 1080, protocol: 'socks5' } as Proxy

    panel.vm.$emit('created', created)
    expect(wrapper.emitted('proxy-created')?.[0]).toEqual([created])
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()

    panel.vm.$emit('status', 'passed')
    panel.vm.$emit('ready', created, { success: true, message: 'ok' })
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('proxy-added')?.[0]?.[0]).toMatchObject({ id: 9, account_count: 0 })
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([9])
    expect(wrapper.emitted('pending-change')?.at(-1)).toEqual([false])

    panel.vm.$emit('deleted', 9)
    expect(wrapper.emitted('proxy-deleted')?.[0]).toEqual([9])

    panel.vm.$emit('close')
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-test="quick-create-stub"]').exists()).toBe(false)
  })

  it('closing an untested panel clears the pending state', async () => {
    const wrapper = mountSelector({ allowCreate: true })
    await wrapper.get('.select-trigger').trigger('click')
    await wrapper.get('[data-test="proxy-create-new"]').trigger('click')
    wrapper.getComponent(QuickCreateStub).vm.$emit('close')
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('pending-change')?.map(([v]) => v)).toEqual([true, false])
  })
})

describe('ProxySelector shared-proxy warning', () => {
  it('warns when the selected proxy already has accounts', () => {
    const wrapper = mountSelector({ warnShared: true, modelValue: 2 })
    expect(wrapper.get('[data-test="proxy-shared-warning"]').text()).toBe('admin.proxies.quickCreate.sharedWarning:3')
  })

  it('does not warn for an unused proxy, no proxy, or when not enabled', async () => {
    expect(mountSelector({ warnShared: true, modelValue: 1 }).find('[data-test="proxy-shared-warning"]').exists()).toBe(false)
    expect(mountSelector({ warnShared: true, modelValue: null }).find('[data-test="proxy-shared-warning"]').exists()).toBe(false)
    expect(mountSelector({ modelValue: 2 }).find('[data-test="proxy-shared-warning"]').exists()).toBe(false)
  })

  it("does not count the edited account itself on its current proxy", () => {
    expect(mountSelector({ warnShared: true, modelValue: 3, currentAccountProxyId: 3 })
      .find('[data-test="proxy-shared-warning"]').exists()).toBe(false)
    expect(mountSelector({ warnShared: true, modelValue: 2, currentAccountProxyId: 2 })
      .get('[data-test="proxy-shared-warning"]').text()).toBe('admin.proxies.quickCreate.sharedWarning:2')
  })
})
