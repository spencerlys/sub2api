import { describe, expect, it } from 'vitest'
import { ANTIGRAVITY_CLAUDE_MODEL_PRESETS } from '@/utils/claudeModelSlots'
import {
  CC_SWITCH_USAGE_SCRIPT,
  GROK_CC_SWITCH_MODEL,
  OPENAI_CC_SWITCH_CODEX_MODEL,
  buildCcSwitchImportDeeplink
} from '@/utils/ccswitchImport'
import type { GroupPlatform } from '@/types'

function paramsFromDeeplink(deeplink: string): URLSearchParams {
  const query = deeplink.split('?')[1] || ''
  return new URLSearchParams(query)
}

describe('ccswitchImport utils', () => {
  it('defaults OpenAI CC Switch imports to the current Codex model', () => {
    expect(OPENAI_CC_SWITCH_CODEX_MODEL).toBe('gpt-6.1-sol')
  })

  it('defaults Grok Build imports to the current Grok model', () => {
    expect(GROK_CC_SWITCH_MODEL).toBe('grok-4.5')
  })

  const baseInput = {
    baseUrl: 'https://api.example.com',
    providerName: 'Sub2API',
    apiKey: 'sk-test',
    usageScript: 'return true'
  }

  it.each([
    ['https://api.example.com', 'https://api.example.com'],
    ['https://api.example.com/', 'https://api.example.com'],
    ['https://api.example.com/v1', 'https://api.example.com/v1'],
    ['https://api.example.com/v1/', 'https://api.example.com/v1']
  ])('keeps Codex imports on the configured endpoint for base URL %s', (baseUrl, endpoint) => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl,
        platform: 'openai',
        clientType: 'claude'
      })
    )

    expect(params.get('resource')).toBe('provider')
    expect(params.get('app')).toBe('codex')
    expect(params.get('endpoint')).toBe(endpoint)
    expect(params.get('model')).toBe(OPENAI_CC_SWITCH_CODEX_MODEL)
    expect(atob(params.get('usageScript') || '')).toBe(baseInput.usageScript)
    const payload = JSON.parse(atob(params.get('config') || '')) as { config: string }
    expect(params.get('configFormat')).toBe('json')
    expect(payload.config).toContain(`base_url = "${endpoint}"`)
    expect(payload.config).toContain(`model = "${OPENAI_CC_SWITCH_CODEX_MODEL}"`)
    expect(payload.config.split('[model_providers.')[0]).toContain('web_search = "live"')
    expect(payload.config).toContain('requires_openai_auth = false')
    expect(payload.config).not.toContain('supports_websockets')
    expect(payload.config).toContain('experimental_bearer_token = "sk-test"')
    expect(payload.config).toContain('"x-openai-actor-authorization" = "local-image-extension"')
    // Global feature choices are preserved by CC Switch, not imported per provider.
    expect(payload.config).not.toContain('[features]')
  })

  it('encodes embedded Codex configuration as UTF-8 and escapes TOML strings', () => {
    const apiKey = 'sk-"test\\key'
    const params = paramsFromDeeplink(buildCcSwitchImportDeeplink({
      ...baseInput,
      apiKey,
      baseUrl: 'https://example.com/网关',
      platform: 'openai',
      clientType: 'claude'
    }))
    const bytes = Uint8Array.from(atob(params.get('config') || ''), (char) => char.charCodeAt(0))
    const payload = JSON.parse(new TextDecoder().decode(bytes)) as { config: string }
    expect(payload.config).toContain('base_url = "https://example.com/网关"')
    expect(payload.config).toContain(`experimental_bearer_token = ${JSON.stringify(apiKey)}`)
    expect(params.get('apiKey')).toBe(apiKey)
  })

  it.each([
    'https://api.example.com',
    'https://api.example.com/',
    'https://api.example.com/v1',
    'https://api.example.com/v1/'
  ])('imports Grok Build with one /v1 suffix for base URL %s', (baseUrl) => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl,
        platform: 'grok',
        clientType: 'claude'
      })
    )

    expect(params.get('app')).toBe('grokbuild')
    expect(params.get('endpoint')).toBe('https://api.example.com/v1')
    expect(params.get('model')).toBe(GROK_CC_SWITCH_MODEL)
    expect(params.has('config')).toBe(false)
  })

  it.each([
    { platform: 'anthropic' as GroupPlatform, clientType: 'claude' as const, app: 'claude' },
    { platform: 'gemini' as GroupPlatform, clientType: 'gemini' as const, app: 'gemini' }
  ])('does not add a model parameter for $platform imports', ({ platform, clientType, app }) => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        platform,
        clientType
      })
    )

    expect(params.get('app')).toBe(app)
    expect(params.get('endpoint')).toBe(baseInput.baseUrl)
    expect(params.has('model')).toBe(false)
    expect(params.has('config')).toBe(false)
  })

  it('keeps Antigravity imports on the selected client endpoint without a model parameter', () => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        platform: 'antigravity',
        clientType: 'gemini'
      })
    )

    expect(params.get('app')).toBe('gemini')
    expect(params.get('endpoint')).toBe(`${baseInput.baseUrl}/antigravity`)
    expect(params.has('model')).toBe(false)
    expect(params.has('config')).toBe(false)
  })

  it.each([
    { preset: 'gemini4' as const, name: 'Sub2API (Gemini 4)' },
    { preset: 'claude55' as const, name: 'Sub2API (Claude 5.5)' }
  ])('fills every Claude model tier for the Antigravity $preset preset', ({ preset, name }) => {
    const slots = ANTIGRAVITY_CLAUDE_MODEL_PRESETS[preset]
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://api.example.com/v1/',
        platform: 'antigravity',
        clientType: 'claude',
        preset
      })
    )

    expect(params.get('app')).toBe('claude')
    expect(params.get('name')).toBe(name)
    expect(params.get('endpoint')).toBe('https://api.example.com/antigravity')
    expect(params.get('model')).toBe(slots.model)
    expect(params.get('opusModel')).toBe(slots.opus)
    expect(params.get('sonnetModel')).toBe(slots.sonnet)
    expect(params.get('haikuModel')).toBe(slots.haiku)
    // CC Switch has no fableModel parameter; its Claude importer keeps the
    // inline config env block and projects ANTHROPIC_* keys into settings.json.
    expect(params.has('fableModel')).toBe(false)
    expect(params.get('configFormat')).toBe('json')
    expect(JSON.parse(atob(params.get('config') || ''))).toEqual({
      env: { ANTHROPIC_DEFAULT_FABLE_MODEL: slots.fable }
    })
  })

  it('maps the Gemini 4 preset as Fable → Neon, Opus → Carbon, Sonnet/Haiku → Hydrogen', () => {
    expect(ANTIGRAVITY_CLAUDE_MODEL_PRESETS.gemini4).toEqual({
      model: 'gemini-4-neon-high',
      fable: 'gemini-4-neon-xhigh',
      opus: 'gemini-4-carbon-high',
      sonnet: 'gemini-4-hydrogen-high',
      haiku: 'gemini-4-hydrogen-low'
    })
  })

  it('imports Gemini CLI for Antigravity with the Gemini 4 default model', () => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        platform: 'antigravity',
        clientType: 'gemini',
        preset: 'gemini4'
      })
    )

    expect(params.get('app')).toBe('gemini')
    expect(params.get('name')).toBe('Sub2API (Gemini 4)')
    expect(params.get('endpoint')).toBe('https://api.example.com/antigravity')
    expect(params.get('model')).toBe(ANTIGRAVITY_CLAUDE_MODEL_PRESETS.gemini4.model)
    expect(params.has('config')).toBe(false)
  })

  it.each(['https://api.example.com/v1', 'https://api.example.com/v1/', 'https://api.example.com/'])(
    'imports Gemini groups on the gateway root for base URL %s (Gemini CLI appends /v1beta)',
    (baseUrl) => {
      const params = paramsFromDeeplink(
        buildCcSwitchImportDeeplink({ ...baseInput, baseUrl, platform: 'gemini', clientType: 'gemini' })
      )
      expect(params.get('app')).toBe('gemini')
      expect(params.get('endpoint')).toBe('https://api.example.com')
      expect(params.get('name')).toBe('Sub2API (Gemini)')
    }
  )
})

describe('CC Switch usage script', () => {
  // Mirrors CC Switch: substitute the template vars as text, evaluate, read request.url.
  function usageUrlFor(baseUrl: string): string {
    const script = CC_SWITCH_USAGE_SCRIPT.split('{{baseUrl}}').join(baseUrl).split('{{apiKey}}').join('sk-test')
    // eslint-disable-next-line no-new-func
    const config = new Function(`return ${script}`)() as { request: { url: string } }
    return config.request.url
  }

  it.each([
    'https://api.example.com',
    'https://api.example.com/',
    'https://api.example.com/v1',
    'https://api.example.com/v1/'
  ])('queries exactly one /v1/usage for base URL %s', (baseUrl) => {
    expect(usageUrlFor(baseUrl)).toBe('https://api.example.com/v1/usage')
  })

  it('works against the endpoint every platform import stores', () => {
    for (const platform of ['anthropic', 'openai', 'grok', 'gemini'] as GroupPlatform[]) {
      const endpoint = paramsFromDeeplink(
        buildCcSwitchImportDeeplink({
          baseUrl: 'https://api.example.com',
          platform,
          clientType: platform === 'gemini' ? 'gemini' : 'claude',
          providerName: 'Sub2API',
          apiKey: 'sk-test',
          usageScript: CC_SWITCH_USAGE_SCRIPT
        })
      ).get('endpoint') as string
      expect(usageUrlFor(endpoint)).toBe('https://api.example.com/v1/usage')
    }
  })

  it('queries the /antigravity/v1/usage route for Antigravity imports', () => {
    for (const clientType of ['claude', 'gemini'] as const) {
      const endpoint = paramsFromDeeplink(
        buildCcSwitchImportDeeplink({
          baseUrl: 'https://api.example.com/v1',
          platform: 'antigravity',
          clientType,
          preset: 'gemini4',
          providerName: 'Sub2API',
          apiKey: 'sk-test',
          usageScript: CC_SWITCH_USAGE_SCRIPT
        })
      ).get('endpoint') as string
      expect(usageUrlFor(endpoint)).toBe('https://api.example.com/antigravity/v1/usage')
    }
  })
})
