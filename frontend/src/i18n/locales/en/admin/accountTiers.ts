export default {
  accountTiers: {
    title: 'Account Tier Presets',
    description: 'Admin-only workbench to apply or fine-tune scheduling & anti-ban presets. Each provider (Anthropic, Antigravity, OpenAI, Gemini, Grok, other APIs) has its own presets and saved values',
    adminOnlyBadge: 'Admin Only',
    presetSectionTitle: '1. Select or Fine-Tune Tier Template',
    presetSectionHint: 'Pick a provider, then click a preset card to load its parameters. Edits and resets only affect the selected provider; save to keep them in this browser (only values that differ from the defaults are stored).',
    saveCustomTemplate: 'Save Preset Template',
    resetDefaults: 'Reset Recommended Defaults',
    templateSaved: 'Preset template saved',
    templateReset: '{provider} presets restored to recommended defaults',
    applyToSelected: 'Apply "{preset}" to Selected ({count})',
    applying: 'Applying...',
    appliedSuccess: 'Applied "{preset}" to {count} account(s)',
    appliedWithSkipped: 'Applied "{preset}" to {count} account(s); skipped {skipped} whose type does not fit this preset',
    noCompatibleAccounts: 'None of the selected accounts fit this preset (subscription tiers are for OAuth / setup-token logins, Tier-2 is for API keys and Bedrock)',
    confirmTitle: 'Apply "{preset}"?',
    confirmMessage: '{count} account(s) will be updated. Groups, proxy, model mapping, credentials and other extra settings are kept.',
    confirmButton: 'Apply',
    noChanges: 'already matches',
    alsoWrites: 'Anthropic OAuth / setup-token accounts also get: session idle timeout, RPM sticky buffer, 5h sticky reserve, session-ID masking on, RPM strategy "tiered".',
    skippedIncompatible: '{count} account(s) skipped because their type does not fit this preset:',
    appliedPartial: 'Partially applied: {success} succeeded, {failed} failed',
    applyFailed: 'Failed to apply tier preset',
    loadFailed: 'Failed to load accounts',
    searchPlaceholder: 'Search account name, ID, or notes...',
    allPlatforms: 'All Platforms',
    allPlatformsInProvider: 'All platforms in this provider',
    allStatuses: 'All Statuses',
    statusActive: 'Active Only',
    statusSchedulable: 'Schedulable Only',
    statusError: 'Error Only',
    selectedCount: '{count} selected',
    clearSelection: 'Clear selection',
    fields: {
      priority: 'Priority',
      priorityHint: 'Lower runs first: 1 for primary pool, 2–3 for Pro or pay-as-you-go overflow',
      concurrency: 'Max Concurrency',
      concurrencyHint: 'Simultaneous upstream request slots',
      loadFactor: 'Load Factor',
      loadFactorHint: 'Scheduling weight: load rate = in-flight ÷ load factor, and the lowest load rate wins within a priority. An account is skipped once in-flight reaches it, so keep it ≥ concurrency',
      tlsFingerprint: 'TLS Fingerprint Simulation',
      tlsFingerprintHint: 'Simulates the Claude Code (Node.js) TLS handshake. Not used for AWS Bedrock or Antigravity',
      tlsLockedOff: 'Always off',
      tlsLockedOffHint: 'The Antigravity client is not Node.js, so the Claude Code fingerprint would not match its User-Agent. The backend ignores this flag for Antigravity.',
      anthropicSection: 'Anthropic OAuth / SetupToken Quota & Anti-Ban Controls (ignored on other platforms)',
      maxSessions: 'Max Active Sessions',
      idleTimeout: 'Session Idle Timeout (min)',
      baseRpm: 'Base RPM Cap',
      stickyBuffer: 'Sticky Session RPM Buffer',
      windowCostLimit: '5h Window Spend Cap ($)',
      windowCostLimitHint: 'USD at official API list price (before rate multipliers) used in the current 5-hour window. Above it only existing sessions continue. 0 = unlimited',
      maxSessionsHint: 'Distinct client sessions at once; new sessions go to other accounts. 0 = unlimited',
      idleTimeoutHint: 'A session frees its slot after this many idle minutes',
      baseRpmHint: 'Requests per minute before new sessions are refused. 0 = unlimited',
      stickyBufferHint: 'Extra RPM for existing sessions above the base. Keep it below the base RPM. 0 = automatic (concurrency + sessions)',
      windowCostReserveHint: 'Extra USD for existing sessions above the cap. 0 = backend default $10',
      windowCostReserve: '5h Sticky Reserve ($)'
    },
    warnings: {
      bufferNotBelowRpm: 'The sticky RPM buffer should be smaller than the base RPM',
      reserveAboveLimit: 'The 5h sticky reserve is larger than the 5h cap (0 counts as $10)',
      loadBelowConcurrency: 'Load factor below concurrency: the extra concurrency is never used for new requests'
    },
    diffFields: {
      priority: 'P',
      concurrency: 'C',
      load_factor: 'LF',
      enable_tls_fingerprint: 'TLS',
      max_sessions: 'sessions',
      base_rpm: 'RPM',
      window_cost_limit: '5h $'
    },
    presets: {
      warmup: {
        name: 'Warmup (First 48h)',
        tag: 'Cold-Start Ramp',
        summary: 'One session at a time and a Pro-sized 5h cap for any new subscription during its first days, whatever its plan'
      },
      pro: {
        name: 'Pro (1x)',
        tag: 'Personal Base',
        summary: 'Safe low-concurrency cap for Claude Pro, ChatGPT Plus, and Gemini AI Pro 1x plans'
      },
      max5: {
        name: 'Max 5x',
        tag: 'Mid Tier',
        summary: 'Balanced concurrency and 5h spend guard for Claude Max 5x and mid-tier Coding plans'
      },
      max20: {
        name: 'Max 20x',
        tag: 'Primary Default',
        summary: 'Full steady-state throughput for Claude Max 20x and high-tier Coding / Go plans'
      },
      ultra5: {
        name: 'Ultra 5x',
        tag: 'Mid Ultra',
        summary: 'Balanced multi-session profile for mid-quota OpenAI / Gemini OAuth pools'
      },
      ultra20: {
        name: 'Ultra 20x',
        tag: 'Flagship Default',
        summary: 'Full steady-state standard for OpenAI Pro/Ultra 20x and Gemini (Google AI Ultra) OAuth'
      },
      ag_pro: {
        name: 'Google AI Pro',
        tag: 'Antigravity · Light',
        summary: 'One request at a time, priority 2. For Antigravity accounts on Google AI Pro or used as overflow'
      },
      ag_ultra: {
        name: 'Google AI Ultra',
        tag: 'Antigravity · Max',
        summary: 'At most 2 parallel requests. An Antigravity account is one personal Google login, so stay close to one-person IDE usage'
      },
      grok_oauth: {
        name: 'Grok OAuth',
        tag: 'Single Stream',
        summary: 'Strict concurrency 1 for SuperGrok / Ultra SSO accounts to prevent xAI web stream collisions'
      },
      tier2_api: {
        name: 'Tier-2 Commercial API',
        tag: 'Elastic Overflow',
        summary: 'Priority-2 elastic burst overflow for pay-as-you-go API keys, AWS Bedrock, and Vertex AI'
      },
      custom: {
        name: 'Custom',
        tag: 'Custom',
        summary: 'Account uses custom scheduling parameters'
      }
    },
    providers: {
      anthropic: 'Anthropic',
      antigravity: 'Antigravity',
      openai: 'OpenAI',
      gemini: 'Gemini',
      grok: 'Grok',
      other: 'Other APIs'
    },
    providerHints: {
      anthropic: 'Claude Pro / Max subscriptions, setup tokens, API keys and Bedrock. Session, RPM and 5h spend controls apply to OAuth / setup-token accounts. New OAuth / setup-token accounts start on the Pro values (as saved here); move an account up once its plan is known.',
      antigravity: 'Separate from Anthropic: low concurrency, no TLS fingerprint. New Antigravity accounts start on Warmup; raise them only after a few clean days.',
      openai: 'ChatGPT Plus / Pro OAuth and OpenAI API keys.',
      gemini: 'Gemini CLI OAuth (Google AI Pro / Ultra), AI Studio and Vertex keys.',
      grok: 'SuperGrok / Ultra SSO and xAI API keys.',
      other: 'Kimi, Zhipu, DeepSeek, OpenCode and other API-key providers.'
    },
    estimateAboveTier: 'Estimated {plan} — still on {tier} limits',
    planUnknown: 'Plan not known yet',
    planUnknownHint: 'Anthropic does not report the plan. An estimate appears here after the account has served enough of one 5-hour window through this gateway.',
    columns: {
      account: 'Account',
      addedAt: 'Added',
      currentTier: 'Detected Tier',
      scheduling: 'Priority / Concurrency / Load',
      rateControl: 'Sessions / RPM / 5h Cap',
      antiBan: 'Anti-Ban',
      quickApply: 'One-Click Switch'
    },
    badges: {
      schedulable: 'Schedulable',
      paused: 'Paused',
      unlimited: 'Unlimited',
      sessionsUnit: '{n} sess',
      rpmUnit: '{rpm} RPM (+{buf})',
      tlsOn: 'TLS FP',
      maskOn: 'Session Mask',
      applyCurrent: 'Apply Active Preset'
    },
    emptyTitle: 'No matching accounts',
    emptyDescription: 'Try switching platform filters or clearing your search query'
  }
}
