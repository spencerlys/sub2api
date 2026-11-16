import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useAdminComplianceStore } from '../adminCompliance'

// The backend accepts the zh phrase for every zh* language and the en phrase
// otherwise (normalizeAdminComplianceLanguage). The phrase the dialog asks for
// must follow the same rule, or admins on zh-HK could never acknowledge.
const locale = vi.hoisted(() => ({ value: 'en' }))
vi.mock('@/api/admin/compliance', () => ({ default: { getStatus: vi.fn(), accept: vi.fn() } }))
vi.mock('@/i18n', () => ({ getLocale: () => locale.value }))

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('compliance phrase follows the backend language rule', () => {
  it.each([
    ['zh', '中文短语'],
    ['zh-HK', '中文短语'],
    ['en', 'english phrase'],
    ['ja', 'english phrase'],
    ['es', 'english phrase'],
    ['ru', 'english phrase'],
  ])('%s -> %s', (code, expected) => {
    locale.value = code
    const store = useAdminComplianceStore()
    store.requireAcknowledgement({ ack_phrase_zh: '中文短语', ack_phrase_en: 'english phrase' })
    expect(store.expectedPhrase).toBe(expected)
  })
})
