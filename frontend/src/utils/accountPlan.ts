/**
 * Subscription plan labels for AI accounts, shared by PlatformTypeBadge and the
 * plan label above the account name so both read the same.
 */
import type { ClaudePlanEstimate } from '@/types'
import { normalizePlanType, openAIPlanTypeLabel } from '@/utils/planType'

/** Platform-tinted chip colours (the type half of PlatformTypeBadge). */
export function platformTypeChipClass(platform: string): string {
  switch (platform) {
    case 'anthropic':
      return 'bg-orange-100 text-orange-600 dark:bg-orange-900/30 dark:text-orange-400'
    case 'openai':
      return 'bg-emerald-100 text-emerald-600 dark:bg-emerald-900/30 dark:text-emerald-400'
    case 'antigravity':
      return 'bg-purple-100 text-purple-600 dark:bg-purple-900/30 dark:text-purple-400'
    case 'grok':
      return 'bg-zinc-100 text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300'
    case 'kimi':
      return 'bg-pink-100 text-pink-600 dark:bg-pink-900/30 dark:text-pink-400'
    case 'zhipu':
      return 'bg-indigo-100 text-indigo-600 dark:bg-indigo-900/30 dark:text-indigo-400'
    case 'deepseek':
      return 'bg-teal-100 text-teal-600 dark:bg-teal-900/30 dark:text-teal-400'
    case 'minimax':
      return 'bg-rose-100 text-rose-600 dark:bg-rose-900/30 dark:text-rose-400'
    default:
      return 'bg-blue-100 text-blue-600 dark:bg-blue-900/30 dark:text-blue-400'
  }
}

const FREE_KEYS = new Set(['free', 'basic', 'xbasic'])

/** True for free tiers, which carry no expiry and stay muted gray. */
export function isFreePlanType(planType?: string | null): boolean {
  return FREE_KEYS.has(normalizePlanType(planType))
}

/**
 * Label of a provider-reported plan (credentials.plan_type and friends), or ''
 * when there is none. `abnormalLabel` is the translated text for an abnormal
 * subscription.
 */
export function reportedPlanLabel(platform: string, planType: string | null | undefined, abnormalLabel: string): string {
  const key = normalizePlanType(planType)
  if (!key) return ''
  // ChatGPT SKU names (Pro 100 / Pro 200 / Pro 500, Business / Business Premium)
  // apply to OpenAI only; Antigravity and Grok pro/team keep the generic labels.
  if (platform === 'openai') {
    const label = openAIPlanTypeLabel(planType)
    if (label) return label
  }
  switch (key) {
    case 'plus':
      return 'Plus'
    case 'team':
      return 'Team'
    case 'chatgptpro':
    case 'pro':
      return 'Pro'
    case 'free':
    case 'basic':
      return platform === 'grok' ? 'Grok Free' : 'Free'
    case 'supergrok':
      return 'SuperGrok'
    case 'supergroklite':
      return 'SuperGrok Lite'
    case 'supergrokplus':
      return 'SuperGrok Plus'
    case 'supergrokheavy':
      return 'SuperGrok Heavy'
    case 'heavy':
      return 'Heavy'
    case 'xbasic':
      return 'X Basic'
    case 'abnormal':
      return abnormalLabel
    default:
      return String(planType).trim()
  }
}

const OPENAI_BUSINESS_KEYS = new Set([
  'selfservebusinessusagebased', 'business', 'enterprise', 'ent26',
  'enterprisecbpautomation', 'enterprisecbpusagebased', 'edu', 'eduplus', 'edupro'
])

/** Chip colours of a provider-reported plan; falls back to the platform tint. */
export function reportedPlanChipClass(platform: string, planType: string | null | undefined): string {
  const key = normalizePlanType(planType)
  if (key === 'abnormal') {
    return 'bg-red-100 text-red-600 dark:bg-red-900/30 dark:text-red-400'
  }
  // Free stays muted gray; paid tiers get distinct colours.
  if (FREE_KEYS.has(key)) {
    return 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-300'
  }
  if (platform === 'grok' && key) {
    if (key.includes('heavy')) {
      return 'bg-purple-100 text-purple-600 dark:bg-purple-900/30 dark:text-purple-300'
    }
    if (key.includes('supergrok')) {
      return 'bg-cyan-100 text-cyan-700 dark:bg-cyan-900/30 dark:text-cyan-300'
    }
    // Any other non-free Grok plan (future tiers) stands out in amber.
    return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  }
  if (key === 'plus') {
    return 'bg-sky-100 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300'
  }
  if (key === 'team' || key === 'selfservebusinessprolite' || (platform === 'openai' && OPENAI_BUSINESS_KEYS.has(key))) {
    return 'bg-indigo-100 text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300'
  }
  if (key === 'pro' || key === 'chatgptpro' || key === 'prolite' || (platform === 'openai' && key === 'promax')) {
    return 'bg-violet-100 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300'
  }
  return platformTypeChipClass(platform)
}

/** Icon beside a Grok plan: the free mark, the bolt for Heavy / SuperGrok tiers, or none. */
export function reportedPlanIcon(platform: string, planType: string | null | undefined): 'grok-free' | 'bolt' | null {
  if (platform !== 'grok') return null
  const key = normalizePlanType(planType)
  if (FREE_KEYS.has(key)) return 'grok-free'
  if (key === 'supergrok' || key.includes('heavy')) return 'bolt'
  return null
}

/**
 * Plan name of an Antigravity tier id from load_code_assist, mirroring the
 * backend's TierIDToPlanType: g1-ultra-*-tier / g1-pro-*-tier fold into Ultra / Pro.
 */
export function antigravityTierPlanType(tierId: string | null | undefined): string {
  const id = (tierId || '').trim().toLowerCase()
  if (!id) return ''
  if (id === 'free-tier') return 'Free'
  if (id === 'g1-pro-tier' || (id.startsWith('g1-pro-') && id.endsWith('-tier'))) return 'Pro'
  if (id === 'g1-ultra-tier' || (id.startsWith('g1-ultra-') && id.endsWith('-tier'))) return 'Ultra'
  return ''
}

const CLAUDE_PLAN_LABELS: Record<ClaudePlanEstimate['plan'], string> = {
  pro: 'Pro',
  max_5x: 'Max 5x',
  max_20x: 'Max 20x'
}

/** Product name of an estimated Claude plan, '' for an unknown value. */
export function claudePlanLabel(plan: string | null | undefined): string {
  return CLAUDE_PLAN_LABELS[plan as ClaudePlanEstimate['plan']] ?? ''
}

/** Chip colours of an estimated Claude plan, reusing the paid-tier palette above. */
export function claudePlanChipClass(plan: string | null | undefined): string {
  switch (plan) {
    case 'pro':
      return 'bg-violet-100 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300'
    case 'max_5x':
      return 'bg-indigo-100 text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300'
    case 'max_20x':
      return 'bg-purple-100 text-purple-600 dark:bg-purple-900/30 dark:text-purple-300'
    default:
      return platformTypeChipClass('anthropic')
  }
}
