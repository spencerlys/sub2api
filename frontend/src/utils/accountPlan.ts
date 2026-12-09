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

const GROK_QUOTA_SIGNAL_MAX_AGE_MS = 24 * 60 * 60 * 1000
const GROK_QUOTA_SIGNAL_MAX_FUTURE_SKEW_MS = 5 * 60 * 1000

function firstNonBlankString(...values: unknown[]): string | undefined {
  return values.find((value): value is string => (
    typeof value === 'string' && value.trim().length > 0
  ))
}

function normalizeGrokPlanKey(value: unknown): string {
  if (typeof value !== 'string') return ''
  return value
    .trim()
    .toLowerCase()
    .replace(/[\s_-]+/g, '')
}

function grokPersistedQuotaSnapshot(extra: Record<string, any>): Record<string, any> | undefined {
  const usage = extra.grok_usage_snapshot
  if (usage && typeof usage === 'object' && !Array.isArray(usage)) {
    return usage as Record<string, any>
  }
  const legacy = extra.grok_quota_snapshot
  if (legacy && typeof legacy === 'object' && !Array.isArray(legacy)) {
    return legacy as Record<string, any>
  }
  return undefined
}

function isGrokQuotaTimestampFresh(raw: unknown): boolean {
  const value = String(raw || '').trim()
  if (!value) return false
  const observedAt = Date.parse(value)
  if (!Number.isFinite(observedAt)) return false
  const age = Date.now() - observedAt
  return age <= GROK_QUOTA_SIGNAL_MAX_AGE_MS && age >= -GROK_QUOTA_SIGNAL_MAX_FUTURE_SKEW_MS
}

function isGrok45ResponsesQuotaModel(model: unknown): boolean {
  const value = String(model || '')
    .trim()
    .toLowerCase()
    .replace(/^(x-ai|xai)\//, '')
  return value === 'grok-4.5' || value.startsWith('grok-4.5-')
}

function grokQuotaLooksHeavy(snapshot: Record<string, any> | undefined): boolean {
  const req = Number(snapshot?.requests?.limit ?? 0)
  const tok = Number(snapshot?.tokens?.limit ?? 0)
  return req >= 8300 || tok >= 53_000_000
}

function grok45ResponsesPlanIsHeavy(snapshot: Record<string, any> | undefined): boolean {
  if (!snapshot) return false
  const hint = normalizeGrokPlanKey(snapshot.plan_from_45_responses)
  if (hint === 'supergrokheavy' && isGrokQuotaTimestampFresh(snapshot.plan_from_45_responses_at)) {
    return true
  }
  const observedAt = snapshot.last_headers_seen_at || snapshot.updated_at
  return (
    isGrok45ResponsesQuotaModel(snapshot.model) &&
    isGrokQuotaTimestampFresh(observedAt) &&
    grokQuotaLooksHeavy(snapshot)
  )
}

/**
 * Plan an account's provider reports (credentials.plan_type, Grok billing and
 * quota snapshots), or undefined when it reports none.
 */
// JWT / unambiguous credentials outrank snapshots. SuperGrokPro is ambiguous
// (covers SuperGrok and Heavy). 8300/53M only upgrades when the window came
// from grok-4.5 Responses (or a carried 4.5 hint).
export function accountReportedPlanType(row: any): string | undefined {
  if (!row) return undefined
  if (row.platform === 'grok') {
    const extra = (row.extra || {}) as Record<string, any>
    const billing = extra.grok_billing_snapshot as Record<string, any> | undefined
    const usage = extra.grok_usage_snapshot as Record<string, any> | undefined
    const legacyQuota = extra.grok_quota_snapshot as Record<string, any> | undefined
    const quota = grokPersistedQuotaSnapshot(extra)
    const cred = firstNonBlankString(row.credentials?.subscription_tier)
    const credKey = normalizeGrokPlanKey(cred)
    if (credKey && credKey !== 'supergrokpro') {
      return cred
    }
    if (
      grok45ResponsesPlanIsHeavy(quota) &&
      (credKey === 'supergrokpro' ||
        normalizeGrokPlanKey(billing?.plan) === 'supergrok' ||
        normalizeGrokPlanKey(billing?.plan) === 'supergrokpro')
    ) {
      return 'SuperGrok Heavy'
    }
    if (credKey === 'supergrokpro') {
      return firstNonBlankString(billing?.plan) || 'SuperGrok'
    }
    return firstNonBlankString(
      billing?.plan,
      usage?.subscription_tier,
      legacyQuota?.subscription_tier,
      extra.subscription_tier,
      row.credentials?.plan_type,
      row.parent_plan_type
    )
  }
  return firstNonBlankString(row.credentials?.plan_type, row.parent_plan_type)
}

/** Antigravity tier id from the account's load_code_assist reply, paid tier first. */
function antigravityTierFromRow(row: any): string | null {
  if (row.platform !== 'antigravity') return null
  const extra = row.extra as Record<string, unknown> | undefined
  if (!extra) return null
  const lca = extra.load_code_assist as Record<string, unknown> | undefined
  if (!lca) return null
  const paid = lca.paidTier as Record<string, unknown> | undefined
  if (paid && typeof paid.id === 'string') return paid.id
  const current = lca.currentTier as Record<string, unknown> | undefined
  if (current && typeof current.id === 'string') return current.id
  return null
}

/**
 * Reported plan for the plan label (AccountPlanLabel's planType). Antigravity may
 * only have its load_code_assist tier, or a legacy tier id saved as plan_type.
 */
export function accountPlanLabelType(row: any): string | undefined {
  const reported = accountReportedPlanType(row)
  if (row?.platform !== 'antigravity') return reported
  return antigravityTierPlanType(reported) || reported || antigravityTierPlanType(antigravityTierFromRow(row)) || undefined
}
