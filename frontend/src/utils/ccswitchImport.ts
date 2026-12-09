import type { GroupPlatform } from '@/types'
import { buildCodexApiKeyAuthConfig } from '@/utils/codexAuthConfig'
import {
  ANTIGRAVITY_CLAUDE_MODEL_PRESETS,
  ANTIGRAVITY_CLAUDE_PRESET_LABELS,
  type AntigravityClaudePreset
} from '@/utils/claudeModelSlots'

export const OPENAI_CC_SWITCH_CODEX_MODEL = 'gpt-6.1-sol'
export const GROK_CC_SWITCH_MODEL = 'grok-4.5'

export type CcSwitchClientType = 'claude' | 'gemini' | 'codex-http' | 'codex-websocket'
export type CcSwitchAntigravityPreset = AntigravityClaudePreset

export interface CcSwitchImportConfig {
  app: string
  endpoint: string
  model?: string
  haikuModel?: string
  sonnetModel?: string
  opusModel?: string
  /**
   * CC Switch's deeplink has no Fable parameter. Its Claude importer copies an
   * inline `config` env block into the provider and writes every ANTHROPIC_*
   * key into ~/.claude/settings.json, so the Fable slot travels there.
   */
  fableModel?: string
  nameSuffix?: string
}

export interface CcSwitchImportDeeplinkInput {
  baseUrl: string
  platform?: GroupPlatform | null
  clientType: CcSwitchClientType
  preset?: CcSwitchAntigravityPreset
  providerName: string
  apiKey: string
  usageScript: string
}

/**
 * Balance query CC Switch runs against the imported provider. CC Switch fills
 * `{{baseUrl}}` with the provider's base URL as stored — Codex and Grok imports
 * carry a trailing `/v1` (see `withV1Endpoint`), Claude ones do not, and users
 * may edit it either way afterwards — then evaluates the script, so the URL
 * strips an existing `/v1` instead of blindly appending one (`/v1/v1/usage`
 * is a 404 and CC Switch shows "query failed"). Antigravity imports store
 * `<root>/antigravity`, which resolves to `/antigravity/v1/usage`, a route the
 * gateway registers alongside `/antigravity/v1/messages`.
 */
export const CC_SWITCH_USAGE_SCRIPT = `({
    request: {
      url: "{{baseUrl}}".replace(/\\/+$/, "").replace(/\\/v1$/, "") + "/v1/usage",
      method: "GET",
      headers: { "Authorization": "Bearer {{apiKey}}" }
    },
    extractor: function(response) {
      const remaining = response?.remaining ?? response?.quota?.remaining ?? response?.balance;
      const unit = response?.unit ?? response?.quota?.unit ?? "USD";
      return {
        isValid: response?.is_active ?? response?.isValid ?? true,
        remaining,
        unit
      };
    }
  })`

function withV1Endpoint(baseUrl: string): string {
  const normalizedBaseUrl = baseUrl.replace(/\/+$/, '')
  return normalizedBaseUrl.endsWith('/v1') ? normalizedBaseUrl : `${normalizedBaseUrl}/v1`
}

function withoutTrailingSlashes(baseUrl: string): string {
  return baseUrl.replace(/\/+$/, '')
}

// Gateway root without a trailing /v1: Claude Code appends /v1/messages and
// Gemini CLI appends /v1beta/models/... themselves.
function gatewayRoot(baseUrl: string): string {
  return withoutTrailingSlashes(baseUrl).replace(/\/v1$/, '')
}

function antigravityClaudePresetConfig(preset: AntigravityClaudePreset) {
  const slots = ANTIGRAVITY_CLAUDE_MODEL_PRESETS[preset]
  return {
    model: slots.model,
    opusModel: slots.opus,
    sonnetModel: slots.sonnet,
    haikuModel: slots.haiku,
    fableModel: slots.fable,
    nameSuffix: ANTIGRAVITY_CLAUDE_PRESET_LABELS[preset]
  }
}

export function resolveCcSwitchImportConfig(
  platform: GroupPlatform | undefined | null,
  clientType: CcSwitchClientType,
  baseUrl: string,
  preset?: CcSwitchAntigravityPreset
): CcSwitchImportConfig {
  switch (platform || 'anthropic') {
    case 'antigravity': {
      const endpoint = `${gatewayRoot(baseUrl)}/antigravity`
      if (clientType === 'gemini') {
        return {
          app: 'gemini',
          endpoint,
          ...(preset === 'gemini4'
            ? { model: ANTIGRAVITY_CLAUDE_MODEL_PRESETS.gemini4.model, nameSuffix: ANTIGRAVITY_CLAUDE_PRESET_LABELS.gemini4 }
            : {})
        }
      }
      return {
        app: 'claude',
        endpoint,
        ...(preset ? antigravityClaudePresetConfig(preset) : {})
      }
    }
    case 'openai':
      return {
        app: 'codex',
        // CC Switch's Codex provider appends the OpenAI-compatible path itself.
        // Passing /v1 here can make the client request /v1/v1/....
        endpoint: withoutTrailingSlashes(baseUrl),
        model: OPENAI_CC_SWITCH_CODEX_MODEL
      }
    case 'gemini':
      return {
        app: 'gemini',
        // Gemini CLI appends /v1beta itself; a trailing /v1 would become /v1/v1beta.
        endpoint: gatewayRoot(baseUrl),
        nameSuffix: 'Gemini'
      }
    case 'grok':
      return {
        app: 'grokbuild',
        endpoint: withV1Endpoint(baseUrl),
        model: GROK_CC_SWITCH_MODEL
      }
    default:
      return {
        app: 'claude',
        endpoint: baseUrl
      }
  }
}

function utf8Base64(value: string): string {
  const bytes = new TextEncoder().encode(value)
  return btoa(Array.from(bytes, (byte) => String.fromCharCode(byte)).join(''))
}

export function buildCcSwitchImportDeeplink(input: CcSwitchImportDeeplinkInput): string {
  const config = resolveCcSwitchImportConfig(input.platform, input.clientType, input.baseUrl, input.preset)
  const displayProviderName = config.nameSuffix
    ? `${input.providerName} (${config.nameSuffix})`
    : input.providerName
  const entries: [string, string][] = [
    ['resource', 'provider'],
    ['app', config.app],
    ['name', displayProviderName],
    ['homepage', input.baseUrl],
    ['endpoint', config.endpoint],
    ['apiKey', input.apiKey],
    ['configFormat', 'json'],
    ['usageEnabled', 'true'],
    ['usageScript', btoa(input.usageScript)],
    ['usageAutoInterval', '30']
  ]

  if (config.model) {
    entries.splice(2, 0, ['model', config.model])
  }
  if (config.haikuModel) {
    entries.push(['haikuModel', config.haikuModel])
  }
  if (config.sonnetModel) {
    entries.push(['sonnetModel', config.sonnetModel])
  }
  if (config.opusModel) {
    entries.push(['opusModel', config.opusModel])
  }
  if (config.app === 'claude' && config.fableModel) {
    // URL params still win for the standard fields; the inline env only adds
    // the Fable slot that has no URL parameter of its own.
    entries.push(['config', utf8Base64(JSON.stringify({ env: { ANTHROPIC_DEFAULT_FABLE_MODEL: config.fableModel } }))])
  }

  if (config.app === 'codex') {
    // CC Switch's embedded-config import preserves provider auth and headers.
    // It deliberately leaves global [features] settings to the user.
    const transport = input.clientType === 'codex-http' || input.clientType === 'codex-websocket'
      ? `supports_websockets = ${input.clientType === 'codex-websocket'}\n`
      : ''
    const codexConfig = `model_provider = "sub2api"
model = ${JSON.stringify(config.model)}
web_search = "live"

[model_providers.sub2api]
name = "Sub2API"
base_url = ${JSON.stringify(config.endpoint)}
wire_api = "responses"
${transport}${buildCodexApiKeyAuthConfig(input.apiKey)}
`
    entries.push(['config', utf8Base64(JSON.stringify({ config: codexConfig }))])
  }

  return `ccswitch://v1/import?${new URLSearchParams(entries).toString()}`
}
