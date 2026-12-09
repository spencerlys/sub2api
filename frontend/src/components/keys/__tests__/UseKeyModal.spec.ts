import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { nextTick, type Plugin } from 'vue'

const { copyToClipboardMock, saveAsMock, i18nMode } = vi.hoisted(() => ({
  copyToClipboardMock: vi.fn().mockResolvedValue(true),
  saveAsMock: vi.fn(),
  i18nMode: { real: false }
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: (...args: Parameters<typeof actual.useI18n>) =>
      i18nMode.real ? actual.useI18n(...args) : { t: (key: string) => key }
  }
})

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard: copyToClipboardMock
  })
}))

vi.mock('file-saver', () => ({
  saveAs: saveAsMock
}))

import UseKeyModal from '../UseKeyModal.vue'

function readBlobAsText(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.addEventListener('load', () => resolve(String(reader.result || '')))
    reader.addEventListener('error', () => reject(reader.error))
    reader.readAsText(blob)
  })
}

describe('UseKeyModal', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    saveAsMock.mockClear()
  })

  it('shows only Claude Code for Claude Code-only groups', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-anthropic-test',
        baseUrl: 'https://example.com/v1',
        platform: 'anthropic'
      },
      global: {
        stubs: {
          BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
          Icon: { template: '<span />' }
        }
      }
    })

    const clientTabs = () => wrapper.find('nav[aria-label="Client"]').text()
    expect(clientTabs()).toContain('keys.useKeyModal.cliTabs.codexCli')
    expect(clientTabs()).toContain('keys.useKeyModal.cliTabs.opencode')

    const codexTab = wrapper.find('nav[aria-label="Client"]').findAll('button').find(
      (button) => button.text().includes('keys.useKeyModal.cliTabs.codexCli')
    )
    await codexTab!.trigger('click')
    await wrapper.setProps({ claudeCodeOnly: true })

    expect(clientTabs()).toContain('keys.useKeyModal.cliTabs.claudeCode')
    expect(clientTabs()).not.toContain('keys.useKeyModal.cliTabs.codexCli')
    expect(clientTabs()).not.toContain('keys.useKeyModal.cliTabs.opencode')
    expect(clientTabs()).not.toContain('keys.useKeyModal.cliTabs.claudeDesktop')
    expect(clientTabs()).not.toContain('keys.useKeyModal.cliTabs.mobile')
    expect(wrapper.findAll('pre code').map((code) => code.text()).join('\n')).toContain('CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC')

    await wrapper.setProps({ platform: 'openai' })
    expect(clientTabs()).toContain('keys.useKeyModal.cliTabs.claudeCode')
    expect(clientTabs()).not.toContain('keys.useKeyModal.cliTabs.codexCli')
    expect(clientTabs()).not.toContain('keys.useKeyModal.cliTabs.opencode')
    expect(wrapper.find('pre code').text()).toContain('ANTHROPIC_BASE_URL')
  })

  it('omits the attribution override from every standard Claude Code setup form', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-anthropic-test',
        baseUrl: 'https://example.com/v1',
        platform: 'anthropic'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    for (const [shell, trafficSetting] of [
      ['macOS / Linux', 'export CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1'],
      ['Windows CMD', 'set CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1'],
      ['PowerShell', '$env:CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1']
    ]) {
      if (shell !== 'macOS / Linux') {
        const shellTab = wrapper.findAll('button').find(
          (button) => button.text().trim() === shell
        )
        expect(shellTab).toBeDefined()
        await shellTab!.trigger('click')
        await nextTick()
      }

      const codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
      const allCode = codeBlocks.join('\n')
      const settings = JSON.parse(codeBlocks.find((content) => content.includes('"$schema"'))!)

      expect(allCode).not.toContain('CLAUDE_CODE_ATTRIBUTION_HEADER')
      expect(allCode).toContain(trafficSetting)
      expect(settings.env.CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC).toBe('1')
      expect(settings.env).not.toHaveProperty('CLAUDE_CODE_ATTRIBUTION_HEADER')
    }
  })

  it('renders Grok Build and OpenCode setup for Grok groups', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-grok-test',
        baseUrl: 'https://example.com/v1',
        platform: 'grok'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const grokTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.grokCli')
    )
    expect(grokTab).toBeDefined()

    const allCode = wrapper.findAll('pre code').map((code) => code.text()).join('\n')
    expect(allCode).toContain('GROK_MODELS_BASE_URL')
    expect(allCode).toContain('XAI_API_KEY')
    expect(allCode).toContain('[model."grok-4.5"]')
    expect(allCode).toContain('[model."grok-build-0.1"]')
    expect(allCode).toContain('[model."grok-4.20-multi-agent-0309"]')
    expect(allCode).toContain('[model."grok-4.3"]')
    expect(allCode).toContain('default = "grok-4.5"')
    expect(allCode).toContain('models_base_url = "https://example.com/v1"')
    expect(allCode).toContain('models_list_url = "https://example.com/v1/models"')
    expect(allCode).toContain('xai_api_base_url = "https://example.com/v1"')
    expect(allCode).toContain('cli_chat_proxy_base_url = "https://example.com/v1"')
    expect(allCode).toContain('preferred_method = "api_key"')
    expect(allCode).toContain('image_description = "grok-4.5"')
    expect(allCode).toContain('auto_compact_threshold_percent = 80')
    expect(allCode).toContain('image_gen = true')
    expect(allCode).toContain('video_gen = true')
    expect(allCode).toContain('image_gen_model_override = "grok-imagine-image-quality"')
    expect(allCode).toContain('image_edit_model_override = "grok-imagine-edit"')
    expect(allCode).toContain('env_key = "XAI_API_KEY"')
    expect(allCode).toContain('Keep api_backend = "responses" on every model entry.')
    expect(allCode).toContain('grok-imagine-image')
    expect(allCode).toContain('grok-imagine-edit')
    expect(allCode).toMatch(/\[model\."grok-4\.5"\][\s\S]*?context_window = 500000/)
    expect(allCode).toMatch(/\[model\."grok-build-0\.1"\][\s\S]*?context_window = 256000/)
    // Prefer env_key; hardcode api_key only as commented alternative
    expect(allCode).not.toMatch(/^api_key = "sk-grok-test"$/m)

    const modelBlocks = allCode
      .split(/(?=^\[model\.)/m)
      .filter((block) => block.startsWith('[model."'))
    expect(modelBlocks.length).toBeGreaterThanOrEqual(4)
    for (const block of modelBlocks) {
      if (block.includes('# [model.')) continue
      expect(block).toContain('api_backend = "responses"')
    }

    const windowsTab = wrapper.findAll('button').find(
      (button) => button.text().trim() === 'Windows'
    )
    expect(windowsTab).toBeDefined()
    await windowsTab!.trigger('click')
    await nextTick()
    expect(wrapper.text().toLowerCase()).toContain('%userprofile%\\.grok\\config.toml')

    const opencodeTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.opencode')
    )
    expect(opencodeTab).toBeDefined()
    await opencodeTab!.trigger('click')
    await nextTick()

    const parsed = JSON.parse(wrapper.find('pre code').text())
    expect(parsed.provider.grok.npm).toBe('@ai-sdk/openai-compatible')
    expect(parsed.provider.grok.name).toBe('Grok via Sub2API')
    expect(parsed.provider.grok.options).toEqual({
      baseURL: 'https://example.com/v1',
      apiKey: 'sk-grok-test'
    })
    expect(parsed.provider.grok.models['grok-4.5']).toBeDefined()
    expect(parsed.provider.grok.models['grok-4.5'].limit.context).toBe(500000)
    expect(parsed.provider.grok.models['grok-build-0.1']).toBeDefined()
    expect(parsed.provider.grok.models['grok-4.20-multi-agent-0309']).toBeDefined()
    expect(parsed.provider.grok.models['grok-composer-2.5-fast']).toBeDefined()
    expect(parsed.provider.grok.models['gpt-5.6']).toBeUndefined()
  })

  it('renders copyable Claude Code setup through the Grok Messages gateway', async () => {
    copyToClipboardMock.mockClear()
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-grok-claude-test',
        baseUrl: 'https://example.com/v1',
        platform: 'grok'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const claudeTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.claudeCode')
    )
    expect(claudeTab).toBeDefined()
    await claudeTab!.trigger('click')
    await nextTick()

    let codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    expect(codeBlocks.join('\n')).toContain('ANTHROPIC_BASE_URL="https://example.com"')
    expect(codeBlocks.join('\n')).toContain('ANTHROPIC_AUTH_TOKEN="sk-grok-claude-test"')
    const unixConfig = codeBlocks.find((content) => content.startsWith('export ANTHROPIC_BASE_URL'))
    expect(unixConfig).toBeDefined()
    for (const name of [
      'ANTHROPIC_MODEL',
      'ANTHROPIC_DEFAULT_OPUS_MODEL',
      'ANTHROPIC_DEFAULT_SONNET_MODEL',
      'ANTHROPIC_DEFAULT_HAIKU_MODEL',
      'ANTHROPIC_DEFAULT_FABLE_MODEL',
      'CLAUDE_CODE_SUBAGENT_MODEL'
    ]) {
      expect(unixConfig).toContain(`export ${name}="grok-4.5"`)
    }
    const settingsConfig = codeBlocks.find((content) => content.includes('"$schema"'))
    expect(settingsConfig).toBeDefined()
    const parsedSettings = JSON.parse(settingsConfig!)
    expect(parsedSettings.$schema).toBe('https://json.schemastore.org/claude-code-settings.json')
    expect(parsedSettings.env.ANTHROPIC_MODEL).toBe('grok-4.5')
    expect(codeBlocks.join('\n')).not.toContain('CLAUDE_CODE_ATTRIBUTION_HEADER')
    expect(codeBlocks.join('\n')).toContain('CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC')
    expect(parsedSettings.env.CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC).toBe('1')
    expect(parsedSettings.env).not.toHaveProperty('CLAUDE_CODE_ATTRIBUTION_HEADER')
    expect(wrapper.text()).toContain('keys.useKeyModal.claudeSettingsHint')
    expect(wrapper.text()).toContain('keys.useKeyModal.grok.claudeNote')
    expect(wrapper.find('nav[aria-label="Client"]').classes()).toContain('min-w-max')
    expect(wrapper.find('nav[aria-label="Client"]').element.parentElement?.classList.contains('overflow-x-auto')).toBe(true)

    const cmdTab = wrapper.findAll('button').find(
      (button) => button.text().trim() === 'Windows CMD'
    )
    expect(cmdTab).toBeDefined()
    await cmdTab!.trigger('click')
    await nextTick()

    codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    expect(codeBlocks.join('\n')).toContain('set ANTHROPIC_MODEL=grok-4.5')
    expect(codeBlocks.join('\n')).toContain('set ANTHROPIC_DEFAULT_FABLE_MODEL=grok-4.5')
    expect(codeBlocks.join('\n')).toContain('set CLAUDE_CODE_SUBAGENT_MODEL=grok-4.5')
    expect(codeBlocks.join('\n')).toContain('set CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1')
    expect(codeBlocks.join('\n')).not.toContain('CLAUDE_CODE_ATTRIBUTION_HEADER')
    const cmdSettings = JSON.parse(codeBlocks.find((content) => content.includes('"$schema"'))!)
    expect(cmdSettings.env.CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC).toBe('1')
    expect(cmdSettings.env).not.toHaveProperty('CLAUDE_CODE_ATTRIBUTION_HEADER')

    const powershellTab = wrapper.findAll('button').find(
      (button) => button.text().trim() === 'PowerShell'
    )
    expect(powershellTab).toBeDefined()
    await powershellTab!.trigger('click')
    await nextTick()

    codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    expect(codeBlocks.join('\n')).toContain('$env:ANTHROPIC_BASE_URL="https://example.com"')
    expect(codeBlocks.join('\n')).toContain('$env:ANTHROPIC_MODEL="grok-4.5"')
    expect(codeBlocks.join('\n')).toContain('$env:ANTHROPIC_DEFAULT_FABLE_MODEL="grok-4.5"')
    expect(codeBlocks.join('\n')).toContain('$env:CLAUDE_CODE_SUBAGENT_MODEL="grok-4.5"')
    expect(codeBlocks.join('\n')).toContain('$env:CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC="1"')
    expect(codeBlocks.join('\n')).not.toContain('CLAUDE_CODE_ATTRIBUTION_HEADER')
    const powershellSettings = JSON.parse(codeBlocks.find((content) => content.includes('"$schema"'))!)
    expect(powershellSettings.env.CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC).toBe('1')
    expect(powershellSettings.env).not.toHaveProperty('CLAUDE_CODE_ATTRIBUTION_HEADER')
    expect(wrapper.text()).toContain('%USERPROFILE%\\.claude\\settings.json')

    const copyButton = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.copy')
    )
    expect(copyButton).toBeDefined()
    await copyButton!.trigger('click')
    expect(copyToClipboardMock).toHaveBeenCalledWith(
      expect.stringContaining('ANTHROPIC_AUTH_TOKEN="sk-grok-claude-test"'),
      'keys.copied'
    )
  })

  it('renders Codex custom provider setup through the Grok Responses gateway', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-grok-codex-test',
        baseUrl: 'https://example.com/v1',
        platform: 'grok'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const codexTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.codexCli')
    )
    expect(codexTab).toBeDefined()
    await codexTab!.trigger('click')
    await nextTick()

    let codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    const configToml = codeBlocks.find((content) => content.includes('[model_providers.sub2api]'))
    expect(configToml).toBeDefined()
    expect(configToml).toContain('model_provider = "sub2api"')
    expect(configToml).toContain('model = "grok-4.5"')
    expect(configToml).toContain('base_url = "https://example.com/v1"')
    expect(configToml).toContain('env_key = "SUB2API_API_KEY"')
    expect(configToml).toContain('wire_api = "responses"')
    // API-key provider: Codex must not require a ChatGPT OAuth login.
    expect(configToml).toContain('requires_openai_auth = false')
    expect(configToml).toContain('supports_websockets = false')
    expect(configToml).toContain('grok-4.20-multi-agent-0309 (text / web_search)')
    expect(configToml).toContain('grok-imagine-image')
    expect(configToml).toContain('grok-imagine-video')
    // Hardcoded bearer is only a commented fallback when env cannot be set.
    expect(configToml).toMatch(/# experimental_bearer_token = "sk-grok-codex-test"/)
    expect(configToml).not.toContain('supports_websockets = true')
    expect(configToml).not.toContain('responses_websockets_v2')
    expect(wrapper.text()).not.toContain('auth.json')
    expect(codeBlocks.join('\n')).toContain('SUB2API_API_KEY')

    const windowsTab = wrapper.findAll('button').find(
      (button) => button.text().trim() === 'Windows'
    )
    expect(windowsTab).toBeDefined()
    await windowsTab!.trigger('click')
    await nextTick()

    codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    expect(wrapper.text().toLowerCase()).toContain('%userprofile%\\.codex\\config.toml'.toLowerCase())
    expect(codeBlocks.join('\n')).toContain('experimental_bearer_token = "sk-grok-codex-test"')
  })

  it('keeps legacy OpenAI Codex config available when selected', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    await wrapper.get('[data-testid="codex-auth-mode-legacy"]').trigger('click')
    await nextTick()

    const codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    const configToml = codeBlocks.find((content) => content.includes('model_provider = "OpenAI"'))

    expect(configToml).toBeDefined()
    expect(configToml).toContain('model = "gpt-6.1-sol"')
    expect(configToml).toContain('review_model = "gpt-6.1-sol"')
    expect(configToml).not.toContain('model = "gpt-5.4"')
    expect(configToml).not.toContain('model_context_window')
    expect(configToml).not.toContain('model_auto_compact_token_limit')
    expect(configToml?.split('[model_providers.')[0]).toContain('web_search = "live"')
    expect(configToml).toContain('requires_openai_auth = true')
    expect(configToml).not.toContain('experimental_bearer_token')
    expect(configToml).not.toContain('x-openai-actor-authorization')
    expect(configToml).not.toContain('env_key')
    expect(configToml).not.toContain('image_generation')
    expect(configToml).not.toContain('supports_websockets')
    expect(configToml).not.toContain('responses_websockets_v2')
    const features = configToml?.split('[features]\n')[1]?.split('\n[')[0]
    expect(features).toContain('goals = true')
    expect(configToml).not.toContain('model_reasoning_effort = "xhigh"')
    expect(codeBlocks).toContain('{\n  "OPENAI_API_KEY": "sk-test"\n}')
    expect(wrapper.text()).toContain('auth.json')
    expect(wrapper.find('[data-testid="codex-api-key-restart-notice"]').exists()).toBe(false)
  })

  it('normalizes OpenAI Codex and Claude base URLs independently', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com',
        platform: 'openai',
        allowMessagesDispatch: true
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const codexConfig = wrapper.findAll('pre code')
      .map((code) => code.text())
      .find((content) => content.includes('model_provider = "OpenAI"'))
    expect(codexConfig).toContain('base_url = "https://example.com/v1"')

    const claudeTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.claudeCode')
    )
    expect(claudeTab).toBeDefined()
    await claudeTab!.trigger('click')
    await nextTick()

    const claudeConfig = wrapper.findAll('pre code')
      .map((code) => code.text())
      .find((content) => content.startsWith('export ANTHROPIC_BASE_URL'))
    expect(claudeConfig).toContain('ANTHROPIC_BASE_URL="https://example.com"')
  })

  it('defaults to API Key Mode with native image generation in OpenAI Codex config', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const apiKeyMode = wrapper.get('[data-testid="codex-auth-mode-api-key"]')
    await nextTick()

    const codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    const configToml = codeBlocks.find((content) => content.includes('model_provider = "OpenAI"'))

    expect(apiKeyMode.attributes('aria-checked')).toBe('true')
    expect(configToml).toBeDefined()
    expect(configToml).toContain('requires_openai_auth = false')
    expect(configToml?.split('[model_providers.')[0]).toContain('web_search = "live"')
    expect(configToml).toContain('experimental_bearer_token = "sk-test"')
    expect(configToml).toContain('http_headers = { "x-openai-actor-authorization" = "local-image-extension" }')
    expect(configToml).toContain('model_catalog_url = "https://example.com/v1/models"')
    expect(configToml).not.toContain('model_catalog_json')
    expect(configToml).not.toContain('env_key')
    expect(configToml?.split('[features]\n')[1]).toContain('image_generation = true')
    expect(codeBlocks).not.toContain('{\n  "OPENAI_API_KEY": "sk-test"\n}')
    expect(wrapper.text()).not.toContain('auth.json')

    const restartNotice = wrapper.get('[data-testid="codex-api-key-restart-notice"]')
    expect(restartNotice.text()).toContain(
      'keys.useKeyModal.openai.authModeApiKeyRestartNotice'
    )

    await wrapper.get('[data-testid="codex-auth-mode-legacy"]').trigger('click')
    await nextTick()

    expect(wrapper.find('[data-testid="codex-api-key-restart-notice"]').exists()).toBe(false)
    expect(wrapper.findAll('pre code').map((code) => code.text()).join('\n')).not.toContain(
      'x-openai-actor-authorization'
    )
  })

  it('keeps legacy OpenAI Codex WebSocket config available when selected', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    await wrapper.get('[data-testid="codex-auth-mode-legacy"]').trigger('click')

    const wsTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.codexCliWs')
    )

    expect(wsTab).toBeDefined()
    await wsTab!.trigger('click')
    await nextTick()

    const codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    const configToml = codeBlocks.find((content) => content.includes('supports_websockets = true'))

    expect(configToml).toBeDefined()
    expect(configToml).toContain('model = "gpt-6.1-sol"')
    expect(configToml).toContain('review_model = "gpt-6.1-sol"')
    expect(configToml).not.toContain('model = "gpt-5.4"')
    expect(configToml).not.toContain('model_context_window')
    expect(configToml).not.toContain('model_auto_compact_token_limit')
    expect(configToml?.split('[model_providers.')[0]).toContain('web_search = "live"')
    expect(configToml).toContain('requires_openai_auth = true')
    expect(configToml).not.toContain('experimental_bearer_token')
    expect(configToml).not.toContain('x-openai-actor-authorization')
    expect(configToml).not.toContain('env_key')
    expect(configToml).not.toContain('image_generation')
    expect(configToml).toContain('supports_websockets = true')
    const features = configToml?.split('[features]\n')[1]?.split('\n[')[0]
    expect(features).toContain('responses_websockets_v2 = true')
    expect(features).toContain('goals = true')
    expect(codeBlocks).toContain('{\n  "OPENAI_API_KEY": "sk-test"\n}')
    expect(wrapper.text()).toContain('auth.json')
  })

  it('preserves API Key Mode when switching to OpenAI Codex WebSocket config', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const apiKeyMode = wrapper.get('[data-testid="codex-auth-mode-api-key"]')
    await apiKeyMode.trigger('click')

    const wsTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.codexCliWs')
    )
    expect(wsTab).toBeDefined()
    await wsTab!.trigger('click')
    await nextTick()

    const codeBlocks = wrapper.findAll('pre code').map((code) => code.text())
    const configToml = codeBlocks.find((content) => content.includes('supports_websockets = true'))
    expect(configToml).toContain('model_catalog_url = "https://example.com/v1/models"')
    expect(configToml).not.toContain('model_catalog_json')

    expect(wrapper.get('[data-testid="codex-auth-mode-api-key"]').attributes('aria-checked')).toBe('true')
    expect(configToml).toBeDefined()
    expect(configToml).toContain('requires_openai_auth = false')
    expect(configToml?.split('[model_providers.')[0]).toContain('web_search = "live"')
    expect(configToml).toContain('experimental_bearer_token = "sk-test"')
    expect(configToml).toContain('http_headers = { "x-openai-actor-authorization" = "local-image-extension" }')
    expect(configToml).not.toContain('env_key')
    expect(configToml?.split('[features]\n')[1]).toContain('image_generation = true')
    expect(configToml).toContain('supports_websockets = true')
    const features = configToml?.split('[features]\n')[1]?.split('\n[')[0]
    expect(features).toContain('responses_websockets_v2 = true')
    expect(features).toContain('goals = true')
    expect(codeBlocks).not.toContain('{\n  "OPENAI_API_KEY": "sk-test"\n}')
    expect(wrapper.text()).not.toContain('auth.json')
  })

  it('resets Codex authentication mode when the modal reopens or platform changes', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    await wrapper.get('[data-testid="codex-auth-mode-legacy"]').trigger('click')
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    await nextTick()

    expect(wrapper.get('[data-testid="codex-auth-mode-api-key"]').attributes('aria-checked')).toBe('true')
    expect(wrapper.findAll('pre code').map((code) => code.text()).join('\n')).toContain('requires_openai_auth = false')

    await wrapper.get('[data-testid="codex-auth-mode-legacy"]').trigger('click')
    await wrapper.setProps({ platform: 'gemini' })
    await wrapper.setProps({ platform: 'openai' })
    await nextTick()

    expect(wrapper.get('[data-testid="codex-auth-mode-api-key"]').attributes('aria-checked')).toBe('true')
    expect(wrapper.findAll('pre code').map((code) => code.text()).join('\n')).toContain('x-openai-actor-authorization')
  })

  it('renders GPT-5.4 mini entry in OpenCode config', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const opencodeTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.opencode')
    )

    expect(opencodeTab).toBeDefined()
    await opencodeTab!.trigger('click')
    await nextTick()

    const codeBlock = wrapper.find('pre code')
    expect(codeBlock.exists()).toBe(true)
    expect(codeBlock.text()).toContain('"name": "GPT-5.4 Mini"')
    expect(codeBlock.text()).not.toContain('"name": "GPT-5.4 Nano"')
  })

  it('renders GPT-5.6 and GPT-6 Astra capabilities in OpenCode config', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const opencodeTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.opencode')
    )
    expect(opencodeTab).toBeDefined()
    await opencodeTab!.trigger('click')
    await nextTick()

    const parsed = JSON.parse(wrapper.find('pre code').text())
    const models = parsed.provider.openai.models
    for (const model of ['gpt-5.6', 'gpt-5.6-sol', 'gpt-5.6-terra', 'gpt-5.6-luna', 'gpt-6.2-sol', 'gpt-6.2-astra', 'gpt-6.1-sol', 'gpt-6-sol', 'gpt-6-luna']) {
      expect(models[model]).toBeDefined()
      expect(models[model].variants).toHaveProperty('max')
      expect(models[model].variants).toHaveProperty('xhigh')
    }
    expect(models['gpt-5.6'].name).toBe('GPT-5.6 (Sol)')
    for (const model of ['gpt-6.2-sol', 'gpt-6.2-astra']) {
      expect(models[model].variants).not.toHaveProperty('none')
      expect(models[model].variants).not.toHaveProperty('minimal')
      expect(models[model].limit).toEqual({ context: 1050000, output: 128000 })
    }
    expect(models['gpt-6.1-sol'].variants).not.toHaveProperty('none')
    expect(models['gpt-6.1-terra']).toEqual({
      name: 'GPT-6.1 Terra',
      limit: { context: 1050000, output: 128000 },
      options: { store: false },
      variants: { none: {}, low: {}, medium: {}, high: {}, xhigh: {}, max: {} }
    })
    expect(models['gpt-6-sol'].variants).toHaveProperty('none')
    expect(models['gpt-6-luna'].limit).toEqual({ context: 1050000, output: 128000 })
    expect(models['gpt-6']).toEqual({
      name: 'GPT-6 (Astra)',
      limit: { context: 1050000, output: 128000 },
      options: { store: false },
      variants: { low: {}, medium: {}, high: {}, xhigh: {}, max: {} }
    })
    expect(models['gpt-6-astra']).toEqual({
      name: 'GPT-6 Astra',
      limit: { context: 1050000, output: 128000 },
      options: { store: false },
      variants: { low: {}, medium: {}, high: {}, xhigh: {}, max: {} }
    })
  })

  it('exports Claude 5.5 models on the Anthropic provider with adaptive defaults', async () => {
    const wrapper = mount(UseKeyModal, {
      props: { show: true, apiKey: 'sk-test', baseUrl: 'https://example.com/v1', platform: 'anthropic' },
      global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' }, Icon: { template: '<span />' } } }
    })
    const tab = wrapper.findAll('button').find(button => button.text().includes('keys.useKeyModal.cliTabs.opencode'))
    expect(tab).toBeDefined()
    await tab!.trigger('click')
    await nextTick()
    const models = JSON.parse(wrapper.find('pre code').text()).provider.anthropic.models
    expect(models['claude-opus-5-5'].limit).toEqual({ context: 1000000, output: 128000 })
    expect(models['claude-opus-5-5'].options).toEqual({ thinking: { type: 'adaptive' }, effort: 'medium' })
    expect(models['claude-opus-5-5'].variants.xhigh.effort).toBe('xhigh')
    expect(models['claude-opus-5-5'].variants).not.toHaveProperty('none')
    expect(models['claude-sonnet-5-5'].limit).toEqual({ context: 1000000, output: 128000 })
    expect(models['claude-sonnet-5-5'].options).toEqual({ thinking: { type: 'adaptive' }, effort: 'high' })
    expect(models['claude-sonnet-5-5'].variants.xhigh.effort).toBe('xhigh')
    expect(models['claude-sonnet-5-5'].variants).not.toHaveProperty('none')
  })

  it.each([
    ['claude-fable-5-2', 'Claude Fable 5.2'],
    ['claude-mythos-5-2', 'Claude Mythos 5.2']
  ])('exports %s on Anthropic with adaptive thinking and all supported effort levels', async (model, name) => {
    const wrapper = mount(UseKeyModal, {
      props: { show: true, apiKey: 'sk-test', baseUrl: 'https://example.com/v1', platform: 'anthropic' },
      global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' }, Icon: { template: '<span />' } } }
    })
    const tab = wrapper.findAll('button').find(button => button.text().includes('keys.useKeyModal.cliTabs.opencode'))
    expect(tab).toBeDefined()
    await tab!.trigger('click')
    await nextTick()
    const config = JSON.parse(wrapper.find('pre code').text()).provider.anthropic.models[model]
    expect(config.name).toBe(name)
    expect(config.limit).toEqual({ context: 1000000, output: 128000 })
    expect(config.modalities).toEqual({ input: ['text', 'image', 'pdf'], output: ['text'] })
    expect(config.options).toEqual({ thinking: { type: 'adaptive' }, effort: 'high' })
    expect(config.variants).toEqual({
      low: { effort: 'low' },
      medium: { effort: 'medium' },
      high: { effort: 'high' },
      xhigh: { effort: 'xhigh' },
      max: { effort: 'max' }
    })
  })

  it('renders Claude Fable 5 OpenCode config with adaptive thinking', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'antigravity'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const opencodeTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.opencode')
    )

    expect(opencodeTab).toBeDefined()
    await opencodeTab!.trigger('click')
    await nextTick()

    const claudeConfig = wrapper.findAll('pre code')
      .map((code) => code.text())
      .find((content) => content.includes('"antigravity-claude"'))

    expect(claudeConfig).toBeDefined()
    const parsed = JSON.parse(claudeConfig!)
    expect(parsed.provider['antigravity-claude'].models).not.toHaveProperty('claude-fable-5-2')
    expect(parsed.provider['antigravity-claude'].models).not.toHaveProperty('claude-mythos-5-2')
    const fable51 = parsed.provider['antigravity-claude'].models['claude-fable-5-1']
    const fable = parsed.provider['antigravity-claude'].models['claude-fable-5']

    expect(fable51.name).toBe('Claude Fable 5.1')
    expect(fable51.limit).toEqual({ context: 1048576, output: 128000 })
    expect(fable51.options.thinking).toEqual({ type: 'adaptive' })
    expect(fable51.options.thinking).not.toHaveProperty('budgetTokens')
    expect(fable.name).toBe('Claude Fable 5')
    expect(fable.limit).toEqual({ context: 1048576, output: 128000 })
    expect(fable.options.thinking).toEqual({ type: 'adaptive' })
    expect(fable.options.thinking).not.toHaveProperty('budgetTokens')
  })

  // Scenario: API Key users can load a routed catalog remotely or download it for older clients.
  it('offers remote and downloadable Codex catalogs for Composite API keys', async () => {
    const manifest = {
      models: [
        {
          slug: 'claude-opus-4-8',
          default_reasoning_level: 'medium',
          supported_reasoning_levels: [{ effort: 'max', description: 'Maximum reasoning depth' }],
          input_modalities: ['text'],
          model_messages: { instructions_template: 'Use the routed model.' }
        },
        {
          slug: 'grok-4.6',
          default_reasoning_level: 'high',
          supported_reasoning_levels: [{ effort: 'xhigh', description: 'Extra-high reasoning depth' }],
          input_modalities: ['text'],
          model_messages: { instructions_template: 'Use the routed model.' }
        }
      ]
    }
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      text: async () => JSON.stringify(manifest)
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-composite-test',
        baseUrl: 'https://example.com/v1',
        platform: 'composite'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const codexTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.codexCli')
    )
    expect(codexTab).toBeDefined()
    await codexTab!.trigger('click')
    await nextTick()

    const unixConfig = wrapper.findAll('pre code')
      .map((code) => code.text())
      .find((content) => content.includes('[model_providers.sub2api]'))
    expect(unixConfig).toContain('[model_providers.sub2api]\nname = "Sub2API Composite"\nbase_url = "https://example.com/v1"\nmodel_catalog_url = "https://example.com/v1/models"')
    expect(unixConfig).not.toContain('model_catalog_json')
    expect(unixConfig).toContain('env_key = "SUB2API_API_KEY"')
    expect(fetchMock).not.toHaveBeenCalled()

    await wrapper.get('[data-testid="codex-model-catalog-mode"]').setValue('file')

    await wrapper.get('[data-testid="codex-model-catalog-fetch"]').trigger('click')
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledWith(
      'https://example.com/v1/models?format=codex',
      expect.objectContaining({
        headers: expect.objectContaining({ Authorization: 'Bearer sk-composite-test' })
      })
    )
    expect(wrapper.get('[data-testid="codex-model-catalog"]').text())
      .toContain('keys.useKeyModal.codexModelCatalog.download')

    const loadedUnixConfig = wrapper.findAll('pre code')
      .map((code) => code.text())
      .find((content) => content.includes('[model_providers.sub2api]'))
    expect(loadedUnixConfig).toContain('model = "claude-opus-4-8"')
    expect(loadedUnixConfig).toContain('review_model = "claude-opus-4-8"')
    expect(loadedUnixConfig).not.toContain('model = "gpt-5.5"')
    expect(loadedUnixConfig).toContain('model_catalog_json = "~/.codex/codex-models.json"')
    expect(loadedUnixConfig).not.toContain('model_catalog_url')

    const downloadButton = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.codexModelCatalog.download')
    )
    expect(downloadButton).toBeDefined()
    await downloadButton!.trigger('click')
    expect(saveAsMock).toHaveBeenCalledWith(expect.any(Blob), 'codex-models.json')
    const downloadedBlob = saveAsMock.mock.calls[0]?.[0] as Blob
    expect(JSON.parse(await readBlobAsText(downloadedBlob))).toEqual(manifest)

    const windowsTab = wrapper.findAll('button').find((button) => button.text().trim() === 'Windows')
    expect(windowsTab).toBeDefined()
    await windowsTab!.trigger('click')
    await nextTick()

    const windowsConfig = wrapper.findAll('pre code')
      .map((code) => code.text())
      .find((content) => content.includes('[model_providers.sub2api]'))
    // Codex does not expand %userprofile% in config.toml; it only expands ~/.
    expect(windowsConfig).toContain('model_catalog_json = "~/.codex/codex-models.json"')
    expect(windowsConfig).not.toContain('%userprofile%')
    expect(wrapper.get('[data-testid="codex-model-catalog"]').text())
      .toContain('%userprofile%\\.codex\\codex-models.json')
  })

  it.each(['anthropic', 'gemini', 'antigravity', 'grok', 'kimi', 'zhipu', 'deepseek', 'minimax', 'opencode_go'] as const)(
    'offers Codex catalog configuration for the %s routed group',
    async (platform) => {
      const wrapper = mount(UseKeyModal, {
        props: {
          show: true,
          apiKey: `sk-${platform}-test`,
          baseUrl: 'https://example.com/v1',
          platform
        },
        global: {
          stubs: {
            BaseDialog: {
              template: '<div><slot /><slot name="footer" /></div>'
            },
            Icon: {
              template: '<span />'
            }
          }
        }
      })

      const codexTab = wrapper.findAll('button').find((button) =>
        button.text().includes('keys.useKeyModal.cliTabs.codexCli')
      )
      expect(codexTab).toBeDefined()
      await codexTab!.trigger('click')
      await nextTick()

      expect(wrapper.find('[data-testid="codex-model-catalog"]').exists()).toBe(true)
      const config = wrapper.findAll('pre code')
        .map((code) => code.text())
        .find((content) => content.includes('[model_providers.sub2api]'))
      expect(config).toContain('model_catalog_url = "https://example.com/v1/models"')
      expect(config).not.toContain('model_catalog_json')
      expect(config).toContain('base_url = "https://example.com/v1"')
      expect(config).toContain('wire_api = "responses"')
    }
  )

  // Scenario: the platform-preferred model remains selected when the downloaded catalog contains it.
  it('keeps the preferred Composite default when it exists in the catalog', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      text: async () => JSON.stringify({
        models: [
          { slug: 'claude-opus-4-8' },
          { slug: 'gpt-6.1-sol' }
        ]
      })
    }))

    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-composite-test',
        baseUrl: 'https://example.com/v1',
        platform: 'composite'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    const codexTab = wrapper.findAll('button').find((button) =>
      button.text().includes('keys.useKeyModal.cliTabs.codexCli')
    )
    expect(codexTab).toBeDefined()
    await codexTab!.trigger('click')
    await wrapper.get('[data-testid="codex-model-catalog-fetch"]').trigger('click')
    await flushPromises()

    const config = wrapper.findAll('pre code')
      .map((code) => code.text())
      .find((content) => content.includes('[model_providers.sub2api]'))
    expect(config).toContain('model = "gpt-6.1-sol"')
    expect(config).toContain('review_model = "gpt-6.1-sol"')
  })

  it('offers remote and optional file catalogs for OpenAI in both transport modes and on both platforms', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-openai-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: {
            template: '<div><slot /><slot name="footer" /></div>'
          },
          Icon: {
            template: '<span />'
          }
        }
      }
    })

    for (const transport of ['keys.useKeyModal.cliTabs.codexCli', 'keys.useKeyModal.cliTabs.codexCliWs']) {
      await wrapper.findAll('button').find((button) => button.text().trim() === transport)!.trigger('click')
      for (const os of ['macOS / Linux', 'Windows']) {
        await wrapper.findAll('button').find((button) => button.text().trim() === os)!.trigger('click')
        const configToml = wrapper.findAll('pre code')
          .map((code) => code.text())
          .find((content) => content.includes('model_provider = "OpenAI"'))
        expect(configToml).toContain('model = "gpt-6.1-sol"')
        expect(configToml).toContain('[model_providers.OpenAI]\nname = "OpenAI"\nbase_url = "https://example.com/v1"\nmodel_catalog_url = "https://example.com/v1/models"')
        expect(configToml).not.toContain('model_catalog_json')
        expect(configToml).toContain('requires_openai_auth = false')
        expect(configToml).not.toContain('client_version')
        expect(wrapper.find('[data-testid="codex-model-catalog"]').exists()).toBe(true)

        await wrapper.get('[data-testid="codex-model-catalog-mode"]').setValue('file')
        const fileConfig = wrapper.findAll('pre code')
          .map((code) => code.text())
          .find((content) => content.includes('model_provider = "OpenAI"'))!
        expect(fileConfig).toContain('model_catalog_json = "~/.codex/codex-models.json"')
        expect(fileConfig).not.toContain('model_catalog_url')
        expect(fileConfig.indexOf('model_catalog_json')).toBeLessThan(fileConfig.indexOf('[model_providers.OpenAI]'))
        await wrapper.get('[data-testid="codex-model-catalog-mode"]').setValue('remote')
      }
    }
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it.each([1024 * 1024 - 1, 1024 * 1024, 1024 * 1024 + 1])(
    'uses file mode only when the manifest exceeds the remote byte limit (%s bytes)',
    async (responseBytes) => {
      const manifest = { models: [{ slug: 'gpt-5.5', description: '' }] }
      manifest.models[0]!.description = 'x'.repeat(responseBytes - JSON.stringify(manifest).length)
      const responseText = JSON.stringify(manifest)
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
        ok: true,
        status: 200,
        text: async () => responseText
      }))
      const wrapper = mount(UseKeyModal, {
        props: {
          show: true,
          apiKey: 'sk-test',
          baseUrl: 'https://example.com/v1',
          platform: 'openai'
        },
        global: {
          stubs: {
            BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
            Icon: { template: '<span />' }
          }
        }
      })

      await wrapper.get('[data-testid="codex-model-catalog-fetch"]').trigger('click')
      await flushPromises()

      const oversized = responseBytes > 1024 * 1024
      const mode = wrapper.get('[data-testid="codex-model-catalog-mode"]')
      expect((mode.element as HTMLSelectElement).value).toBe(oversized ? 'file' : 'remote')
      expect((mode.get('option[value="remote"]').element as HTMLOptionElement).disabled).toBe(oversized)
      const config = wrapper.findAll('pre code').map((code) => code.text())
        .find((content) => content.includes('model_provider = "OpenAI"'))!
      if (oversized) {
        expect(config).toContain('model_catalog_json = "~/.codex/codex-models.json"')
        expect(config).not.toContain('model_catalog_url')
        expect(wrapper.text()).toContain('keys.useKeyModal.codexModelCatalog.oversized')
        await wrapper.findAll('button').find((button) =>
          button.text().includes('keys.useKeyModal.codexModelCatalog.download')
        )!.trigger('click')
        const downloaded = saveAsMock.mock.calls[0]?.[0] as Blob
        expect(JSON.parse(await readBlobAsText(downloaded))).toEqual(manifest)

        await wrapper.setProps({ apiKey: 'sk-new-group' })
        expect((mode.get('option[value="remote"]').element as HTMLOptionElement).disabled).toBe(false)
        expect(wrapper.text()).not.toContain('keys.useKeyModal.codexModelCatalog.oversized')
      } else {
        expect(config).toContain('model_catalog_url = "https://example.com/v1/models"')
        expect(config).not.toContain('model_catalog_json')
      }
    }
  )

  // Codex rejects these removed top-level keys, and network_access now only
  // exists as a boolean under [sandbox_workspace_write].
  it('generates only config keys supported by current Codex clients', async () => {
    const wrapper = mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-test',
        baseUrl: 'https://example.com/v1',
        platform: 'openai'
      },
      global: {
        stubs: {
          BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
          Icon: { template: '<span />' }
        }
      }
    })

    for (const transport of ['keys.useKeyModal.cliTabs.codexCli', 'keys.useKeyModal.cliTabs.codexCliWs']) {
      const transportTab = wrapper.findAll('button').find(
        (button) => button.text().trim() === transport
      )
      expect(transportTab).toBeDefined()
      await transportTab!.trigger('click')
      await nextTick()

      const configToml = wrapper.findAll('pre code')
        .map((code) => code.text())
        .find((content) => content.includes('model_provider = "OpenAI"'))!
      expect(configToml).not.toContain('disable_response_storage')
      expect(configToml).not.toContain('windows_wsl_setup_acknowledged')
      expect(configToml).not.toMatch(/^network_access = "enabled"$/m)
      expect(configToml).toContain('[sandbox_workspace_write]\nnetwork_access = true')
    }

    await wrapper.setProps({ platform: 'deepseek' })
    await nextTick()
    const codexTab = wrapper.findAll('button').find(
      (button) => button.text().includes('keys.useKeyModal.cliTabs.codexCli')
    )
    expect(codexTab).toBeDefined()
    await codexTab!.trigger('click')
    await nextTick()

    const routedConfig = wrapper.findAll('pre code')
      .map((code) => code.text())
      .find((content) => content.includes('[model_providers.sub2api]'))!
    expect(routedConfig).not.toContain('disable_response_storage')
    expect(routedConfig).not.toContain('windows_wsl_setup_acknowledged')
    expect(routedConfig).not.toMatch(/^network_access = "enabled"$/m)
  })
})

describe('UseKeyModal Claude clients guide', () => {
  const stubs = {
    BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
    Icon: { template: '<span />' }
  }

  function mountAnthropic(extraProps: Record<string, unknown> = {}, plugins: Plugin[] = []) {
    return mount(UseKeyModal, {
      props: {
        show: true,
        apiKey: 'sk-guide-test',
        baseUrl: 'https://gateway.example.test/v1',
        platform: 'anthropic' as const,
        ...extraProps
      },
      global: { stubs, plugins }
    })
  }

  type Wrapper = ReturnType<typeof mountAnthropic>
  const codeBlocks = (wrapper: Wrapper) => wrapper.findAll('pre code').map((code) => code.text())
  const allCode = (wrapper: Wrapper) => codeBlocks(wrapper).join('\n')
  const hrefs = (wrapper: Wrapper) => wrapper.findAll('a').map((link) => link.attributes('href'))
  const findButton = (wrapper: Wrapper, text: string) =>
    wrapper.findAll('button').find((button) => button.text().trim() === text)

  it('offers a CC Switch OS tab for Claude Code with the releases link and base URL', async () => {
    for (const claudeCodeOnly of [false, true]) {
      const wrapper = mountAnthropic({ claudeCodeOnly })
      const osTabs = wrapper.find('nav[aria-label="Tabs"]').text()
      expect(osTabs).toContain('macOS / Linux')
      expect(osTabs).toContain('Windows CMD')
      expect(osTabs).toContain('PowerShell')
      expect(osTabs).toContain('keys.useKeyModal.cliTabs.ccSwitch')

      await findButton(wrapper, 'keys.useKeyModal.cliTabs.ccSwitch')!.trigger('click')
      await nextTick()

      expect(hrefs(wrapper)).toContain('https://github.com/farion1231/cc-switch/releases')
      const code = allCode(wrapper)
      expect(codeBlocks(wrapper)).toContain('https://gateway.example.test')
      expect(code).not.toContain('https://gateway.example.test/v1')
      expect(codeBlocks(wrapper)).toContain('sk-guide-test')
      expect(code).toContain('brew install --cask cc-switch')
      expect(code).not.toContain('export ANTHROPIC_BASE_URL')
      expect(wrapper.text()).toContain('keys.useKeyModal.ccSwitch.steps.installClaude')
      expect(wrapper.text()).toContain('keys.useKeyModal.ccSwitch.steps.addProvider')
      expect(wrapper.text()).toContain('keys.useKeyModal.ccSwitch.steps.desktop')
    }
  })

  it('prepends the official Claude Code install command to every terminal tab', async () => {
    const wrapper = mountAnthropic()
    for (const [shell, install, envLine] of [
      ['macOS / Linux', 'curl -fsSL https://claude.ai/install.sh | bash', 'export ANTHROPIC_AUTH_TOKEN="sk-guide-test"'],
      ['Windows CMD', 'curl -fsSL https://claude.ai/install.cmd -o install.cmd && install.cmd && del install.cmd', 'set ANTHROPIC_AUTH_TOKEN=sk-guide-test'],
      ['PowerShell', 'irm https://claude.ai/install.ps1 | iex', '$env:ANTHROPIC_AUTH_TOKEN="sk-guide-test"']
    ]) {
      if (shell !== 'macOS / Linux') {
        await findButton(wrapper, shell)!.trigger('click')
        await nextTick()
      }
      const blocks = codeBlocks(wrapper)
      expect(blocks[0]).toContain(install)
      expect(blocks[0]).toContain('npm install -g @anthropic-ai/claude-code')
      // Alternatives are commented out so copying the block runs a single installer.
      expect(blocks[0]).not.toMatch(/^npm install/m)
      const code = blocks.join('\n')
      expect(code).toContain('ANTHROPIC_BASE_URL')
      expect(code).toContain('ANTHROPIC_AUTH_TOKEN')
      expect(code).toContain(envLine)
      expect(code).toContain('"$schema": "https://json.schemastore.org/claude-code-settings.json"')
      expect(hrefs(wrapper)).toContain('https://code.claude.com/docs/en/setup')
      expect(wrapper.text()).toContain('keys.useKeyModal.claudeInstall.steps.verify')
    }
    await findButton(wrapper, 'macOS / Linux')!.trigger('click')
    await nextTick()
    expect(codeBlocks(wrapper)[0]).toContain('brew install --cask claude-code')
  })

  it('shows a Claude Desktop gateway tab for the anthropic platform unless Claude Code-only', async () => {
    const wrapper = mountAnthropic()
    const clientNav = () => wrapper.find('nav[aria-label="Client"]').text()
    expect(clientNav()).toContain('keys.useKeyModal.cliTabs.claudeDesktop')

    await findButton(wrapper, 'keys.useKeyModal.cliTabs.claudeDesktop')!.trigger('click')
    await nextTick()
    expect(wrapper.find('nav[aria-label="Tabs"]').exists()).toBe(false)
    expect(hrefs(wrapper)).toContain('https://claude.com/download')
    expect(hrefs(wrapper)).toContain('https://claude.com/docs/third-party/claude-desktop/gateway')
    expect(codeBlocks(wrapper)).toContain('https://gateway.example.test')
    expect(codeBlocks(wrapper)).toContain('sk-guide-test')
    expect(allCode(wrapper)).not.toContain('/v1')
    expect(wrapper.text()).toContain('keys.useKeyModal.claudeDesktop.steps.developerMode')
    expect(wrapper.text()).toContain('keys.useKeyModal.claudeDesktop.steps.ccSwitch')

    await wrapper.setProps({ claudeCodeOnly: true })
    expect(clientNav()).not.toContain('keys.useKeyModal.cliTabs.claudeDesktop')
    expect(clientNav()).not.toContain('keys.useKeyModal.cliTabs.mobile')

    const openai = mountAnthropic({ platform: 'openai', allowMessagesDispatch: true })
    expect(openai.find('nav[aria-label="Client"]').text()).not.toContain('keys.useKeyModal.cliTabs.claudeDesktop')
  })

  it('guides mobile users to Chatbox with the chat completions path', async () => {
    const wrapper = mountAnthropic()
    await findButton(wrapper, 'keys.useKeyModal.cliTabs.mobile')!.trigger('click')
    await nextTick()

    expect(wrapper.find('nav[aria-label="Tabs"]').exists()).toBe(false)
    expect(hrefs(wrapper)).toEqual(expect.arrayContaining([
      'https://apps.apple.com/app/chatbox-ai/id6471368056',
      'https://play.google.com/store/apps/details?id=xyz.chatboxapp.chatbox',
      'https://chatboxai.app'
    ]))
    const blocks = codeBlocks(wrapper)
    expect(blocks).toContain('/v1/chat/completions')
    expect(blocks).toContain('https://gateway.example.test')
    expect(blocks).toContain('claude-sonnet-5-5')
    expect(blocks).toContain('sk-guide-test')
    expect(wrapper.text()).toContain('keys.useKeyModal.mobile.steps.unsupported')
  })

  it('provides Antigravity CLI, CC Switch, Claude Code install, Claude Desktop, Gemini CLI (/v1beta split), Antigravity IDE workaround, and Chatbox guides for antigravity keys', async () => {
    const wrapper = mountAnthropic({ platform: 'antigravity' })

    // Default tab is the official Antigravity CLI (agy) with a custom Gemini endpoint
    expect(wrapper.text()).toContain('keys.useKeyModal.antigravity.cli.steps.settings')
    expect(wrapper.text()).toContain('keys.useKeyModal.antigravity.cli.steps.geminiOnly')
    expect(allCode(wrapper)).toContain('"modelProvider": "gemini"')
    expect(allCode(wrapper)).toContain('export GOOGLE_GEMINI_BASE_URL="https://gateway.example.test/antigravity"')
    expect(allCode(wrapper)).toContain('export GEMINI_API_KEY="sk-guide-test"')
    expect(allCode(wrapper)).toContain('agy --model gemini-4-neon-high')
    expect(allCode(wrapper)).toContain('curl -fsSL https://antigravity.google/cli/install.sh | bash')
    expect(allCode(wrapper)).not.toContain('https://gateway.example.test/antigravity/v1beta')
    const cliInstallLink = wrapper.find('a[href="https://antigravity.google/docs/getting-started?tab=cli"]')
    expect(cliInstallLink.exists()).toBe(true)

    await findButton(wrapper, 'keys.useKeyModal.cliTabs.claudeCode')!.trigger('click')
    await nextTick()

    // Claude Code tab: install block + /antigravity base URL + every model tier
    // from the selected preset, in the shell and in settings.json.
    expect(allCode(wrapper)).toContain('curl -fsSL https://claude.ai/install.sh | bash')
    expect(allCode(wrapper)).toContain('export ANTHROPIC_BASE_URL="https://gateway.example.test/antigravity"')
    expect(allCode(wrapper)).not.toContain('https://gateway.example.test/v1/antigravity')
    expect(wrapper.find('[data-testid="antigravity-model-slots"]').text()).toContain('gemini-4-neon-xhigh')
    for (const [name, value] of [
      ['ANTHROPIC_MODEL', 'gemini-4-neon-high'],
      ['ANTHROPIC_DEFAULT_FABLE_MODEL', 'gemini-4-neon-xhigh'],
      ['ANTHROPIC_DEFAULT_OPUS_MODEL', 'gemini-4-carbon-high'],
      ['ANTHROPIC_DEFAULT_SONNET_MODEL', 'gemini-4-hydrogen-high'],
      ['ANTHROPIC_DEFAULT_HAIKU_MODEL', 'gemini-4-hydrogen-low']
    ]) {
      expect(allCode(wrapper)).toContain(`export ${name}="${value}"`)
      expect(allCode(wrapper)).toContain(`"${name}": "${value}"`)
    }
    await findButton(wrapper, 'Windows CMD')!.trigger('click')
    await nextTick()
    expect(allCode(wrapper)).toContain('set ANTHROPIC_DEFAULT_FABLE_MODEL=gemini-4-neon-xhigh')
    await findButton(wrapper, 'PowerShell')!.trigger('click')
    await nextTick()
    expect(allCode(wrapper)).toContain('$env:ANTHROPIC_DEFAULT_FABLE_MODEL="gemini-4-neon-xhigh"')
    await wrapper.find('[data-testid="antigravity-preset-claude55"]').trigger('click')
    await nextTick()
    expect(allCode(wrapper)).toContain('$env:ANTHROPIC_DEFAULT_FABLE_MODEL="claude-fable-5-1"')
    expect(allCode(wrapper)).toContain('$env:ANTHROPIC_DEFAULT_HAIKU_MODEL="claude-sonnet-5-5-low"')
    expect(allCode(wrapper)).not.toContain('gemini-4-')

    // CC Switch OS tab points to /antigravity and renders one-click Gemini 4 + Claude 5.5 deep links
    await findButton(wrapper, 'keys.useKeyModal.cliTabs.ccSwitch')!.trigger('click')
    await nextTick()
    expect(codeBlocks(wrapper)).toContain('https://gateway.example.test/antigravity')
    expect(codeBlocks(wrapper)).toContain('"ANTHROPIC_DEFAULT_FABLE_MODEL": "gemini-4-neon-xhigh"')
    expect(wrapper.find('[data-testid^="antigravity-preset-"]').exists()).toBe(false)
    const gemini4Link = wrapper.find('[data-testid="ccswitch-import-gemini4"]')
    expect(gemini4Link.exists()).toBe(true)
    const gemini4Params = new URL(gemini4Link.attributes('href')!).searchParams
    expect(gemini4Link.attributes('href')).toContain('ccswitch://v1/import?')
    expect(gemini4Params.get('model')).toBe('gemini-4-neon-high')
    expect(gemini4Params.get('opusModel')).toBe('gemini-4-carbon-high')
    expect(JSON.parse(atob(gemini4Params.get('config')!)).env.ANTHROPIC_DEFAULT_FABLE_MODEL).toBe('gemini-4-neon-xhigh')

    // Claude Desktop tab points to /antigravity and offers a Gemini 4 config file
    await findButton(wrapper, 'keys.useKeyModal.cliTabs.claudeDesktop')!.trigger('click')
    await nextTick()
    expect(codeBlocks(wrapper)).toContain('https://gateway.example.test/antigravity')
    const desktopConfig = JSON.parse(codeBlocks(wrapper).find((block) => block.includes('inferenceModels'))!)
    expect(desktopConfig.inferenceProvider).toBe('gateway')
    expect(desktopConfig.inferenceGatewayBaseUrl).toBe('https://gateway.example.test/antigravity')
    expect(desktopConfig.inferenceModels[0].name).toBe('gemini-4-neon-high')
    expect(desktopConfig.inferenceModels).toEqual(expect.arrayContaining([
      expect.objectContaining({ name: 'gemini-4-neon-xhigh', anthropicFamilyTier: 'fable' }),
      expect.objectContaining({ name: 'gemini-4-carbon-high', anthropicFamilyTier: 'opus' }),
      expect.objectContaining({ name: 'gemini-4-hydrogen-high', anthropicFamilyTier: 'sonnet' }),
      expect.objectContaining({ name: 'gemini-4-hydrogen-low', anthropicFamilyTier: 'haiku' })
    ]))
    expect(wrapper.text()).toContain('keys.useKeyModal.antigravity.desktopGemini4.step')

    // Gemini CLI tab explains no-/v1beta (for CLI) vs /antigravity/v1beta (for SDK/REST) and uses gemini-4-neon-high
    await findButton(wrapper, 'keys.useKeyModal.cliTabs.geminiCli')!.trigger('click')
    await nextTick()
    expect(wrapper.text()).toContain('keys.useKeyModal.antigravity.geminiSteps.cliNoV1beta')
    expect(wrapper.text()).toContain('keys.useKeyModal.antigravity.geminiSteps.sdkWithV1beta')
    expect(allCode(wrapper)).toContain('GEMINI_MODEL="gemini-4-neon-high"')
    expect(codeBlocks(wrapper)).toContain('https://gateway.example.test/antigravity/v1beta')
    expect(allCode(wrapper)).not.toContain('https://gateway.example.test/v1/antigravity')

    // Antigravity IDE / Cursor tab explains native BYOK limitation + Cline / Roo Code / Continue workaround
    await findButton(wrapper, 'keys.useKeyModal.cliTabs.antigravityIde')!.trigger('click')
    await nextTick()
    expect(wrapper.find('nav[aria-label="Tabs"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('keys.useKeyModal.antigravity.ideWorkaround.steps.unsupported')
    expect(wrapper.text()).toContain('keys.useKeyModal.antigravity.ideWorkaround.steps.workaround')
    expect(codeBlocks(wrapper)).toContain('https://gateway.example.test/v1')
    expect(codeBlocks(wrapper)).toContain('https://gateway.example.test/antigravity')
    expect(codeBlocks(wrapper)).toContain('sk-guide-test')

    // Mobile Chatbox tab points to gateway root + /v1/chat/completions
    await findButton(wrapper, 'keys.useKeyModal.cliTabs.mobile')!.trigger('click')
    await nextTick()
    expect(codeBlocks(wrapper)).toContain('https://gateway.example.test')
    expect(codeBlocks(wrapper)).toContain('/v1/chat/completions')
  })

  it.each(['en', 'zh'] as const)('renders every Claude client guide in %s without missing keys', async (locale) => {
    const [{ createI18n }, { default: en }, { default: zh }] = await Promise.all([
      vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
      import('@/i18n/locales/en'),
      import('@/i18n/locales/zh')
    ])
    const { baseCompile } = await import('@intlify/message-compiler')
    const missing: string[] = []
    const compileErrors: string[] = []
    // The test build of vue-i18n is runtime-only, so supply a minimal compiler
    // that validates the message syntax and interpolates named placeholders.
    const messageCompiler = (message: unknown, { key }: { key: string }) => {
      if (typeof message !== 'string') return () => key
      baseCompile(message, { onError: (err) => compileErrors.push(`${key}: ${err.message}`) })
      return (ctx: { named: (name: string) => unknown }) =>
        message.replace(/\{(\w+)\}/g, (_, name: string) => String(ctx.named(name) ?? ''))
    }
    const i18n = createI18n({
      legacy: false,
      locale,
      messages: { en, zh },
      missingWarn: false,
      fallbackWarn: false,
      messageCompiler: messageCompiler as never,
      missing: (_locale: string, key: string) => {
        missing.push(key)
        return key
      }
    })
    i18nMode.real = true
    try {
      const wrapper = mountAnthropic({}, [i18n])
      const rendered: string[] = []
      const clientLabels = wrapper.find('nav[aria-label="Client"]').findAll('button').map((b) => b.text().trim())
      for (const clientLabel of clientLabels) {
        await findButton(wrapper, clientLabel)!.trigger('click')
        await nextTick()
        const osNav = wrapper.find('nav[aria-label="Tabs"]')
        const osLabels = osNav.exists() ? osNav.findAll('button').map((b) => b.text().trim()) : ['']
        for (const osLabel of osLabels) {
          if (osLabel) {
            await findButton(wrapper, osLabel)!.trigger('click')
            await nextTick()
          }
          rendered.push(wrapper.text())
        }
      }
      const text = rendered.join('\n')
      expect(missing).toEqual([])
      expect(compileErrors).toEqual([])
      expect(text).not.toMatch(/keys\.useKeyModal\./)
      expect(text).toContain('CC Switch')
      expect(text).toContain('Claude Desktop')
      expect(text).toContain('Chatbox')
    } finally {
      i18nMode.real = false
    }
  })
})
