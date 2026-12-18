import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import ProxyQuickCreate from '../ProxyQuickCreate.vue'

const api = vi.hoisted(() => ({
  create: vi.fn(),
  update: vi.fn(),
  testProxy: vi.fn(),
  delete: vi.fn()
}))
vi.mock('@/api/admin', () => ({ adminAPI: { proxies: api } }))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string, params?: unknown) => (params && typeof params === 'object' ? `${key}:${JSON.stringify(params)}` : key) })
}))
enableAutoUnmount(afterEach)

const proxy = (id: number, extra: Record<string, unknown> = {}) => ({
  id, name: 'h.example:1080', protocol: 'socks5', host: 'h.example', port: 1080,
  username: 'u', status: 'active', expires_at: null, ...extra
})

beforeEach(() => {
  vi.clearAllMocks()
  api.create.mockResolvedValue(proxy(7))
  api.update.mockImplementation((id: number, payload: Record<string, unknown>) => Promise.resolve(proxy(id, payload)))
  api.delete.mockResolvedValue({ message: 'ok' })
})

function mountPanel() {
  return mount(ProxyQuickCreate, { global: { stubs: { Icon: true } } })
}

async function paste(wrapper: ReturnType<typeof mountPanel>, value = 'socks5://u:p@h.example:1080') {
  await wrapper.get('[data-test="quick-create-paste"]').setValue(value)
}

describe('ProxyQuickCreate', () => {
  it('fills every field from a pasted URL, including IPv6 and the auto name', async () => {
    const wrapper = mountPanel()
    await paste(wrapper, 'socks5h://alice:s3cret@[2001:db8::1]:1080')
    expect((wrapper.get('[data-test="quick-create-protocol"]').element as HTMLSelectElement).value).toBe('socks5h')
    expect((wrapper.get('[data-test="quick-create-host"]').element as HTMLInputElement).value).toBe('2001:db8::1')
    expect((wrapper.get('[data-test="quick-create-port"]').element as HTMLInputElement).value).toBe('1080')
    expect((wrapper.get('[data-test="quick-create-username"]').element as HTMLInputElement).value).toBe('alice')
    const password = wrapper.get('[data-test="quick-create-password"]')
    expect((password.element as HTMLInputElement).value).toBe('s3cret')
    expect(password.attributes('type')).toBe('password')
    expect((wrapper.get('[data-test="quick-create-name"]').element as HTMLInputElement).value).toBe('[2001:db8::1]:1080')
  })

  it('flags an unreadable paste without touching the fields', async () => {
    const wrapper = mountPanel()
    await paste(wrapper, 'ftp://nope:21')
    expect(wrapper.find('[data-test="quick-create-paste-invalid"]').exists()).toBe(true)
    expect((wrapper.get('[data-test="quick-create-host"]').element as HTMLInputElement).value).toBe('')
  })

  it('does not overwrite a name the user typed', async () => {
    const wrapper = mountPanel()
    await wrapper.get('[data-test="quick-create-name"]').setValue('my tokyo proxy')
    await paste(wrapper)
    expect((wrapper.get('[data-test="quick-create-name"]').element as HTMLInputElement).value).toBe('my tokyo proxy')
  })

  it('save creates with an idempotency key, tests, and reports the proxy as ready', async () => {
    api.testProxy.mockResolvedValue({ success: true, message: 'ok', ip_address: '203.0.113.9', country: 'Japan', country_code: 'JP' })
    const wrapper = mountPanel()
    await paste(wrapper)
    await wrapper.get('[data-test="quick-create-save"]').trigger('click')
    await flushPromises()

    expect(api.create).toHaveBeenCalledTimes(1)
    const [payload, options] = api.create.mock.calls[0]
    expect(payload).toEqual({ name: 'h.example:1080', protocol: 'socks5', host: 'h.example', port: 1080, username: 'u', password: 'p' })
    expect(options.idempotencyKey).toMatch(/^proxy-quick-create-/)
    expect(api.testProxy).toHaveBeenCalledWith(7)
    expect(wrapper.emitted('created')?.[0]?.[0]).toMatchObject({ id: 7 })
    expect(wrapper.emitted('ready')?.[0]?.[0]).toMatchObject({ id: 7 })
    expect(wrapper.get('[data-test="quick-create-exit"]').text()).toContain('203.0.113.9')
    expect(wrapper.get('[data-test="quick-create-exit"]').text()).toContain('Japan (JP)')
    expect(wrapper.find('[data-test="quick-create-country-warning"]').exists()).toBe(false)
    expect(wrapper.emitted('status')?.at(-1)).toEqual(['passed'])
  })

  it.each(['CN', 'HK', 'MO', 'RU', 'KP', 'IR', 'SY', 'CU', 'BY'])('warns (without blocking) for exit country %s', async (code) => {
    api.testProxy.mockResolvedValue({ success: true, message: 'ok', ip_address: '198.51.100.1', country: 'X', country_code: code })
    const wrapper = mountPanel()
    await paste(wrapper)
    await wrapper.get('[data-test="quick-create-save"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="quick-create-country-warning"]').exists()).toBe(true)
    expect(wrapper.emitted('ready')).toHaveLength(1)
  })

  it('a double click creates only one proxy', async () => {
    api.testProxy.mockResolvedValue({ success: true, message: 'ok' })
    const wrapper = mountPanel()
    await paste(wrapper)
    const save = wrapper.get('[data-test="quick-create-save"]')
    await Promise.all([save.trigger('click'), save.trigger('click')])
    await flushPromises()
    expect(api.create).toHaveBeenCalledTimes(1)
  })

  it('on test failure shows the error, does not select, and retry updates the same proxy', async () => {
    api.testProxy
      .mockResolvedValueOnce({ success: false, message: 'proxy connect: connection refused' })
      .mockResolvedValueOnce({ success: true, message: 'ok', ip_address: '203.0.113.10', country_code: 'US' })
    const wrapper = mountPanel()
    await paste(wrapper)
    await wrapper.get('[data-test="quick-create-save"]').trigger('click')
    await flushPromises()

    expect(wrapper.emitted('ready')).toBeUndefined()
    expect(wrapper.get('[data-test="quick-create-error"]').text()).toContain('connection refused')
    expect(wrapper.get('[data-test="quick-create-save"]').text()).toBe('admin.proxies.quickCreate.retry')
    expect(wrapper.find('[data-test="quick-create-delete"]').exists()).toBe(true)

    await wrapper.get('[data-test="quick-create-port"]').setValue('1081')
    await wrapper.get('[data-test="quick-create-save"]').trigger('click')
    await flushPromises()

    expect(api.create).toHaveBeenCalledTimes(1)
    expect(api.update).toHaveBeenCalledTimes(1)
    expect(api.update.mock.calls[0][0]).toBe(7)
    expect(api.update.mock.calls[0][1]).toMatchObject({ port: 1081 })
    expect(wrapper.emitted('ready')).toHaveLength(1)
  })

  it('treats a thrown test request as a failure', async () => {
    api.testProxy.mockRejectedValue({ message: 'timeout' })
    const wrapper = mountPanel()
    await paste(wrapper)
    await wrapper.get('[data-test="quick-create-save"]').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('ready')).toBeUndefined()
    expect(wrapper.get('[data-test="quick-create-error"]').text()).toContain('timeout')
  })

  it('deletes the failed proxy and the next save creates a new one', async () => {
    api.testProxy.mockResolvedValue({ success: false, message: 'refused' })
    const wrapper = mountPanel()
    await paste(wrapper)
    await wrapper.get('[data-test="quick-create-save"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-test="quick-create-delete"]').trigger('click')
    await flushPromises()

    expect(api.delete).toHaveBeenCalledWith(7)
    expect(wrapper.emitted('deleted')?.[0]).toEqual([7])
    expect(wrapper.find('[data-test="quick-create-delete"]').exists()).toBe(false)
    expect(wrapper.get('[data-test="quick-create-save"]').text()).toBe('admin.proxies.quickCreate.saveAndTest')
  })

  it('validates host and port before calling the API', async () => {
    const wrapper = mountPanel()
    await wrapper.get('[data-test="quick-create-save"]').trigger('click')
    await flushPromises()
    expect(api.create).not.toHaveBeenCalled()
    expect(wrapper.get('[data-test="quick-create-validation"]').text()).toBe('admin.proxies.hostRequired')
  })

  it('shows a create error and does not test', async () => {
    api.create.mockRejectedValue({ message: 'proxy already exists' })
    const wrapper = mountPanel()
    await paste(wrapper)
    await wrapper.get('[data-test="quick-create-save"]').trigger('click')
    await flushPromises()
    expect(api.testProxy).not.toHaveBeenCalled()
    expect(wrapper.get('[data-test="quick-create-error"]').text()).toContain('proxy already exists')
    expect(wrapper.find('[data-test="quick-create-delete"]').exists()).toBe(false)
  })
})
