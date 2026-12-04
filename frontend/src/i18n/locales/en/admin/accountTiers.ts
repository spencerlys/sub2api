export default {
  accountTiers: {
    title: 'Account Tier Presets',
    description: 'Admin-only workbench to apply or fine-tune scheduling & anti-ban presets (48h Warmup / Pro / Max 5x / Max 20x / Ultra 5x / Ultra 20x / Tier-2 API Overflow) across all platforms',
    adminOnlyBadge: 'Admin Only',
    presetSectionTitle: '1. Select or Fine-Tune Tier Template',
    presetSectionHint: 'Click any preset card to load its parameters. You can also fine-tune values below and save them locally, or reset to recommended defaults anytime.',
    saveCustomTemplate: 'Save Preset Template',
    resetDefaults: 'Reset Recommended Defaults',
    templateSaved: 'Preset template saved',
    templateReset: 'All presets restored to recommended defaults',
    applyToSelected: 'Apply "{preset}" to Selected ({count})',
    applying: 'Applying...',
    appliedSuccess: 'Applied "{preset}" to {count} account(s)',
    appliedPartial: 'Partially applied: {success} succeeded, {failed} failed',
    applyFailed: 'Failed to apply tier preset',
    loadFailed: 'Failed to load accounts',
    searchPlaceholder: 'Search account name, ID, or notes...',
    allPlatforms: 'All Platforms',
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
      loadFactorHint: 'Denominator for load-rate smoothing during sticky bursts',
      tlsFingerprint: 'TLS Fingerprint Simulation',
      tlsFingerprintHint: 'Enabled across all platforms except AWS Bedrock SigV4',
      anthropicSection: 'Anthropic OAuth / SetupToken Quota & Anti-Ban Controls (ignored on other platforms)',
      maxSessions: 'Max Active Sessions',
      idleTimeout: 'Session Idle Timeout (min)',
      baseRpm: 'Base RPM Cap',
      stickyBuffer: 'Sticky Session RPM Buffer',
      windowCostLimit: '5h Window Spend Cap ($)',
      windowCostLimitHint: '0 means unlimited',
      windowCostReserve: '5h Sticky Reserve ($)'
    },
    presets: {
      warmup: {
        name: 'Warmup (First 48h)',
        tag: 'Cold-Start Ramp',
        summary: 'Gentle ramp-up for newly onboarded Max / Ultra subscriptions during their first 24–48 hours'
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
        summary: 'Balanced multi-session profile for mid-quota OpenAI / Gemini / Antigravity OAuth pools'
      },
      ultra20: {
        name: 'Ultra 20x',
        tag: 'Flagship Default',
        summary: 'Full steady-state standard for OpenAI Pro/Ultra 20x, Google AI Ultra, and Antigravity Ultra'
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
    columns: {
      account: 'Account',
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
