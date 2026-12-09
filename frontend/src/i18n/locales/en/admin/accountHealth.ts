export default {
  accountHealth: {
    title: 'Account Health',
    description: 'How much each account was used today and over the last 30 days, and whether it is working right now',
    headingAdmin: 'All accounts',
    headingOwner: 'Your accounts',
    accountCount: '{n} accounts',
    updatedAt: 'Updated {time}',
    refresh: 'Refresh',
    measureLabel: 'Show',
    measure: {
      official_cost: 'Usage value',
      earnings: 'Earnings',
      requests: 'Requests',
      tokens: 'Tokens'
    },
    measureHint: {
      official_cost: 'What the usage would cost at official API prices',
      earnings: 'What the account owner is owed, from the settlement ledger',
      requests: 'Successful requests',
      tokens: 'Input, output and cache tokens'
    },
    secondary: {
      requests: '{n} req',
      tokens: '{n} tokens'
    },
    window: {
      '1d': 'Today',
      '24h': '24h',
      '7d': '7 days',
      '14d': '14 days',
      '30d': '30 days'
    },
    windowShort: {
      '1d': 'Today',
      '24h': '24h',
      '7d': '7d',
      '14d': '14d',
      '30d': '30d'
    },
    windowsCaption: 'Today runs from 00:00 {timezone}. The other columns are rolling windows that end now.',
    columns: {
      account: 'Account',
      now: 'Now'
    },
    total: 'Total',
    unowned: 'No owner',
    groupCount: '{n} accounts',
    now: {
      healthy: 'Working',
      degraded: 'Some errors',
      failing: 'Failing',
      rate_limit: 'Rate-limited',
      overload: 'Overloaded',
      cooldown: 'Cooling down',
      disabled: 'Paused',
      idle: 'No traffic'
    },
    reason: {
      errorFallback: 'The provider reported an error on this account',
      inactive: 'Turned off',
      unschedulable: 'Not taking new requests',
      backIn: 'Back in {time}',
      backSoon: 'Back soon',
      errorRate: '{rate} of requests failed ({window})',
      noTraffic: 'No requests ({window})'
    },
    exclude: {
      labelAdmin: 'Leave out internal usage',
      labelOwner: "Leave out the site's own usage",
      hintAdmin:
        'Leaves out requests made by the {n} internal users you listed. Applies to every figure in the table: requests, tokens, usage value, earnings and errors. The settlement section below always counts all usage.',
      hintOwner:
        "Leaves out requests the site makes for its own testing and operations, so the figures show customer usage. Applies to every figure in the table, including earnings. Your settlement counts all usage.",
      noneAdmin: 'No internal users listed yet',
      chooseUsers: 'Choose internal users',
      editUsers: 'Edit internal users',
      excludedRowAdmin: 'Internal usage left out',
      excludedRowOwner: "Site's own usage left out",
      reconcileNote:
        'Earnings in this table leave out that usage. Settlement counts all usage: add this row to the total to match it.'
    },
    health: {
      windowLabel: 'Health details for',
      range: {
        '1h': 'Last hour',
        '1d': 'Today',
        '24h': 'Last 24h',
        '7d': 'Last 7 days'
      },
      show: 'Health details',
      hide: 'Hide details',
      requests: 'Successful requests',
      errors: 'Errors',
      errorRate: 'Error rate',
      errorsByType: 'Errors by type',
      noErrors: 'No errors',
      ttft: 'Time to first token',
      ttftValue: '{p50} typical, {p95} slowest 5%',
      duration: 'Typical request time',
      lastSuccess: 'Last success',
      lastError: 'Last error',
      never: 'None in this window',
      tokens: 'Tokens in / out / cache',
      billed: 'Billed to users',
      accountCost: 'Account cost',
      officialCost: 'Usage value',
      earnings: 'Earnings'
    },
    loading: 'Loading account usage',
    loadFailed: 'Could not load account usage',
    loadFailedHint: 'Check your connection, then try again.',
    retry: 'Try again',
    emptyOwnerTitle: 'No accounts yet',
    emptyOwnerDescription: 'Accounts you add on the Accounts page show up here with their usage.',
    emptyAdminTitle: 'No accounts here',
    emptyAdminDescription: 'Choose another owner, or add accounts on the Accounts page.',
    goToAccounts: 'Go to Accounts',
    internalUsers: {
      title: 'Internal users',
      description:
        'Requests from these users count as internal. With "Leave out internal usage" on, they are removed from this page. Account owners never see this list.',
      label: 'User IDs',
      placeholder: 'For example 12, 48',
      hint: 'Separate IDs with commas. Up to {max} users.',
      current: 'Listed now',
      empty: 'Nobody is listed. The toggle stays off until you add someone.',
      save: 'Save list',
      saved: 'Internal users saved',
      invalid: 'Enter user IDs as whole numbers separated by commas',
      loadFailed: 'Could not load the internal user list',
      deletedUser: 'Deleted user'
    },
    errorCategory: {
      rate_limit: 'Rate limit',
      overloaded: 'Overloaded',
      auth: 'Auth',
      upstream_5xx: 'Upstream 5xx',
      timeout: 'Timeout',
      other: 'Other'
    }
  }
}
