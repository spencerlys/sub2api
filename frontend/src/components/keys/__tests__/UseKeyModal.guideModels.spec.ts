import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { buildCcSwitchImportDeeplink, CC_SWITCH_USAGE_SCRIPT } from '@/utils/ccswitchImport'
import { ANTIGRAVITY_CLAUDE_MODEL_PRESETS, claudeModelSlotIds } from '@/utils/claudeModelSlots'
import type { GroupPlatform } from '@/types'

/*
 * Every model ID the "Use key" guide, the CC Switch presets and the import
 * dialog can hand a user, per platform, must match the checked-in fixture.
 * The backend test TestClientGuideModels_ResolveOnTheirPlatform reads the same
 * fixture and asserts each ID resolves through the Antigravity default mapping
 * (or the Gemini catalog). Changing a model on either side fails one of them.
 *
 * To refresh the fixture after an intended change:
 *   UPDATE_GUIDE_MODEL_FIXTURE=1 pnpm exec vitest run src/components/keys/__tests__/UseKeyModal.guideModels.spec.ts
 */

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: vi.fn().mockResolvedValue(true) })
}))
vi.mock('file-saver', () => ({ saveAs: vi.fn() }))

import UseKeyModal from '../UseKeyModal.vue'

const dir = dirname(fileURLToPath(import.meta.url))
const FIXTURE_PATH = resolve(dir, '../../../../../backend/internal/handler/testdata/client_guide_models.json')

interface GuideModelFixture {
  antigravity: string[]
  antigravityPresetSlots: string[]
  gemini: string[]
}

const MODEL_ID_PATTERN = /\b(?:gemini-\d[a-z0-9.-]*|claude-(?:fable|mythos|opus|sonnet|haiku)-[a-z0-9.-]*)/g

function extractModelIds(text: string): string[] {
  return Array.from(text.matchAll(MODEL_ID_PATTERN), (match) => match[0].replace(/[.-]+$/, ''))
}

function decodeBase64Utf8(value: string): string {
  const bytes = Uint8Array.from(atob(value), (char) => char.charCodeAt(0))
  return new TextDecoder().decode(bytes)
}

// Every field of a ccswitch:// deeplink, with base64 payloads decoded.
function deeplinkText(href: string): string {
  const params = new URL(href).searchParams
  const parts: string[] = []
  for (const [name, value] of params) {
    parts.push(name === 'config' || name === 'usageScript' ? decodeBase64Utf8(value) : value)
  }
  return parts.join('\n')
}

async function createRealI18n(locale: 'en' | 'zh') {
  const [{ createI18n }, { default: en }, { default: zh }, { baseCompile }] = await Promise.all([
    vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
    import('@/i18n/locales/en'),
    import('@/i18n/locales/zh'),
    import('@intlify/message-compiler')
  ])
  const messageCompiler = (message: unknown, { key }: { key: string }) => {
    if (typeof message !== 'string') return () => key
    baseCompile(message)
    return (ctx: { named: (name: string) => unknown }) =>
      message.replace(/\{(\w+)\}/g, (_, name: string) => String(ctx.named(name) ?? ''))
  }
  return createI18n({
    legacy: false,
    locale,
    messages: { en, zh },
    missingWarn: false,
    fallbackWarn: false,
    messageCompiler: messageCompiler as never
  })
}

// Click through every client tab, OS tab and model preset and collect what a
// user can read or copy: visible text, code blocks and decoded deeplinks.
async function harvestGuide(platform: GroupPlatform, locale: 'en' | 'zh'): Promise<string> {
  const i18n = await createRealI18n(locale)
  const wrapper = mount(UseKeyModal, {
    props: { show: true, apiKey: 'sk-xxx', baseUrl: 'http://localhost:8080/v1', platform },
    global: {
      plugins: [i18n],
      stubs: {
        BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
        Icon: { template: '<span />' }
      }
    }
  })
  const collected: string[] = []
  const collect = () => {
    // Text node by text node: wrapper.text() glues adjacent cells together.
    const walker = document.createTreeWalker(wrapper.element, NodeFilter.SHOW_TEXT)
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      collected.push(node.textContent || '')
    }
    for (const code of wrapper.findAll('pre code')) collected.push(code.text())
    for (const link of wrapper.findAll('a')) {
      const href = link.attributes('href') || ''
      collected.push(href.startsWith('ccswitch://') ? deeplinkText(href) : href)
    }
  }
  const clickByText = async (text: string) => {
    const button = wrapper.findAll('button').find((candidate) => candidate.text().trim() === text)
    expect(button, `button "${text}"`).toBeTruthy()
    await button!.trigger('click')
    await nextTick()
  }
  const clientLabels = wrapper.find('nav[aria-label="Client"]').findAll('button').map((b) => b.text().trim())
  for (const clientLabel of clientLabels) {
    await clickByText(clientLabel)
    const osNav = wrapper.find('nav[aria-label="Tabs"]')
    const osLabels = osNav.exists() ? osNav.findAll('button').map((b) => b.text().trim()) : ['']
    for (const osLabel of osLabels) {
      if (osLabel) await clickByText(osLabel)
      const presets = wrapper.findAll('[data-testid^="antigravity-preset-"]')
      if (presets.length === 0) {
        collect()
        continue
      }
      for (const preset of presets) {
        await preset.trigger('click')
        await nextTick()
        collect()
      }
    }
  }
  wrapper.unmount()
  return collected.join('\n')
}

// The CC Switch import dialog on the keys page: one deeplink per button.
function importDialogText(platform: GroupPlatform): string {
  const input = {
    baseUrl: 'http://localhost:8080',
    providerName: 'sub2api',
    apiKey: 'sk-xxx',
    usageScript: CC_SWITCH_USAGE_SCRIPT
  }
  const links = platform === 'antigravity'
    ? [
        buildCcSwitchImportDeeplink({ ...input, platform, clientType: 'claude', preset: 'gemini4' }),
        buildCcSwitchImportDeeplink({ ...input, platform, clientType: 'claude', preset: 'claude55' }),
        buildCcSwitchImportDeeplink({ ...input, platform, clientType: 'gemini', preset: 'gemini4' })
      ]
    : [buildCcSwitchImportDeeplink({ ...input, platform, clientType: 'gemini' })]
  return links.map(deeplinkText).join('\n')
}

async function guideModelIds(platform: GroupPlatform): Promise<string[]> {
  const texts = [importDialogText(platform)]
  for (const locale of ['en', 'zh'] as const) {
    texts.push(await harvestGuide(platform, locale))
  }
  return Array.from(new Set(extractModelIds(texts.join('\n')))).sort()
}

describe('UseKeyModal guide model IDs', () => {
  it('match the fixture the backend validates against its catalogs', async () => {
    const actual: GuideModelFixture = {
      antigravity: await guideModelIds('antigravity'),
      antigravityPresetSlots: Array.from(
        new Set(Object.values(ANTIGRAVITY_CLAUDE_MODEL_PRESETS).flatMap((slots) => claudeModelSlotIds(slots)))
      ).sort(),
      gemini: await guideModelIds('gemini')
    }

    if (process.env.UPDATE_GUIDE_MODEL_FIXTURE === '1') {
      writeFileSync(FIXTURE_PATH, `${JSON.stringify(actual, null, 2)}\n`)
    }
    const fixture = JSON.parse(readFileSync(FIXTURE_PATH, 'utf8')) as GuideModelFixture
    expect(actual, 'guide model IDs drifted from backend/internal/handler/testdata/client_guide_models.json').toEqual(fixture)
  }, 60_000)

  it('extracts model IDs without trailing punctuation or client names', () => {
    expect(extractModelIds('Use gemini-4-neon-high. Or claude-sonnet-5-5-low, not gemini-cli or claude-code-settings.json'))
      .toEqual(['gemini-4-neon-high', 'claude-sonnet-5-5-low'])
  })
})
