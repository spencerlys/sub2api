export default {
  accountHealth: {
    title: 'Account Health',
    description: 'How much your accounts were used, and whether they are working',
    refresh: 'Refresh',
    periodLabel: 'Period',
    period: {
      '1d': 'Today',
      '24h': 'Last 24 hours',
      '7d': 'Last 7 days',
      '14d': 'Last 14 days',
      '30d': 'Last 30 days'
    },
    periodShort: {
      '1d': 'Today',
      '24h': '24 hours',
      '7d': '7 days',
      '14d': '14 days',
      '30d': '30 days'
    },
    periodPhrase: {
      '1d': 'today',
      '24h': 'in the last 24 hours',
      '7d': 'in the last 7 days',
      '14d': 'in the last 14 days',
      '30d': 'in the last 30 days'
    },
    totalCaption: 'Usage {period}, valued at official list prices',
    facts: {
      // Non-breaking spaces keep each count with its word when the line wraps on a phone.
      accounts: '{n}\u00a0account | {n}\u00a0accounts',
      summary: '{accounts} — {healthy}\u00a0healthy / {faulty}\u00a0faulty',
      summaryPaused: '{accounts} — {healthy}\u00a0healthy / {faulty}\u00a0faulty / {paused}\u00a0paused',
      wrap: ' ({summary})'
    },
    yourAccounts: 'Your accounts',
    siteAccounts: 'Site accounts',
    ownerNumber: 'Owner #{id}',
    status: {
      healthy: 'Healthy',
      paused: 'Paused',
      faulty: 'Faulty'
    },
    note: {
      sign_in: 'Sign-in has expired — it needs to be signed in again.',
      restricted: 'The provider has restricted this account.',
      verify: 'The provider is asking for this account to be verified.',
      billing: 'It has run out of credit or has a billing problem.',
      other: 'It stopped working after an error and needs to be checked.',
      limitAt: 'Used up for now — it resumes at {time}.',
      limitSoon: 'Used up for now — it resumes soon.',
      busyAt: 'The provider is busy — it resumes at {time}.',
      busySoon: 'The provider is busy — it resumes soon.',
      breakAt: 'Taking a short break — it resumes at {time}.',
      breakSoon: 'Taking a short break — it resumes soon.',
      paused: 'Switched off — it is not taking any requests.'
    },
    leftOut: 'Internal usage left out: {amount}',
    exclude: {
      label: 'Leave out internal usage',
      hint: 'Leaves out requests from the {n} internal users you listed. Account owners never see internal usage.',
      none: 'No internal users listed yet. Account owners never see internal usage.',
      chooseUsers: 'Choose internal users',
      editUsers: 'Edit internal users'
    },
    technical: {
      title: 'Technical details, last 24 hours',
      account: 'Account',
      status: 'Status',
      schedulingOff: 'scheduling off',
      heldBackUntil: 'Held back until',
      heldBack: {
        limit: 'rate limit',
        busy: 'overloaded',
        break: 'temporarily unschedulable'
      },
      errorMessage: 'Error message',
      requests: 'Requests',
      requestsValue: '{ok} succeeded, {failed} failed ({rate})',
      failuresByType: 'Failures by type',
      lastSuccess: 'Last success',
      lastError: 'Last error',
      none: 'None'
    },
    errorCategory: {
      rate_limit: 'Rate limit',
      overloaded: 'Overloaded',
      auth: 'Auth',
      upstream_5xx: 'Upstream 5xx',
      timeout: 'Timeout',
      other: 'Other'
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
        'Requests from these users count as internal. They never show in account owners’ figures, and are left out of yours while "Leave out internal usage" is on.',
      label: 'User IDs',
      placeholder: 'For example 12, 48',
      hint: 'Separate IDs with commas. Up to {max} users.',
      current: 'Listed now',
      empty: 'Nobody is listed. The switch stays off until you add someone.',
      save: 'Save list',
      saved: 'Internal users saved',
      invalid: 'Enter user IDs as whole numbers separated by commas',
      loadFailed: 'Could not load the internal user list',
      deletedUser: 'Deleted user'
    }
  }
}
