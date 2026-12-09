export default {
  accountHealth: {
    title: '账号健康',
    description: '每个账号今天及最近 30 天的用量，以及它现在是否正常工作',
    headingAdmin: '全部账号',
    headingOwner: '我的账号',
    accountCount: '{n} 个账号',
    updatedAt: '更新于 {time}',
    refresh: '刷新',
    measureLabel: '显示',
    measure: {
      official_cost: '用量价值',
      earnings: '收益',
      requests: '请求数',
      tokens: 'Token'
    },
    measureHint: {
      official_cost: '这些用量按官方 API 价格计算的金额',
      earnings: '应付给账号所有者的金额，来自结算账本',
      requests: '成功的请求数',
      tokens: '输入、输出与缓存 Token'
    },
    secondary: {
      requests: '{n} 次请求',
      tokens: '{n} Token'
    },
    window: {
      '1d': '今天',
      '24h': '24 小时',
      '7d': '7 天',
      '14d': '14 天',
      '30d': '30 天'
    },
    windowShort: {
      '1d': '今天',
      '24h': '24h',
      '7d': '7天',
      '14d': '14天',
      '30d': '30天'
    },
    windowsCaption: '“今天”从 {timezone} 的 00:00 起算，其余各列为截至现在的滚动窗口。',
    columns: {
      account: '账号',
      now: '当前状态'
    },
    total: '合计',
    unowned: '无所有者',
    groupCount: '{n} 个账号',
    now: {
      healthy: '正常',
      degraded: '有错误',
      failing: '故障',
      rate_limit: '限流中',
      overload: '过载',
      cooldown: '冷却中',
      disabled: '已暂停',
      idle: '无流量'
    },
    reason: {
      errorFallback: '上游报告此账号出错',
      inactive: '已停用',
      unschedulable: '暂不接收新请求',
      backIn: '{time}后恢复',
      backSoon: '即将恢复',
      errorRate: '{rate} 的请求失败（{window}）',
      noTraffic: '没有请求（{window}）'
    },
    exclude: {
      labelAdmin: '排除内部用量',
      labelOwner: '排除站点自身用量',
      hintAdmin:
        '不计入你所列的 {n} 个内部用户发出的请求。作用于表格中的全部数字：请求数、Token、用量价值、收益和错误。下方结算区始终计入全部用量。',
      hintOwner:
        '不计入站点自身测试与运营发出的请求，让数字反映真实的客户用量。作用于表格中的全部数字，包括收益。你的结算始终计入全部用量。',
      noneAdmin: '尚未设置内部用户',
      chooseUsers: '设置内部用户',
      editUsers: '编辑内部用户',
      excludedRowAdmin: '已排除的内部用量',
      excludedRowOwner: '已排除的站点自身用量',
      reconcileNote: '表格中的收益不含这部分用量。结算计入全部用量：合计加上这一行即与结算一致。'
    },
    health: {
      windowLabel: '健康详情范围',
      range: {
        '1h': '最近 1 小时',
        '1d': '今天',
        '24h': '最近 24 小时',
        '7d': '最近 7 天'
      },
      show: '健康详情',
      hide: '收起详情',
      requests: '成功请求',
      errors: '错误',
      errorRate: '错误率',
      errorsByType: '错误类型',
      noErrors: '没有错误',
      ttft: '首字延迟',
      ttftValue: '通常 {p50}，最慢 5% 为 {p95}',
      duration: '通常请求耗时',
      lastSuccess: '最近成功',
      lastError: '最近错误',
      never: '此范围内没有',
      tokens: 'Token 输入 / 输出 / 缓存',
      billed: '用户计费',
      accountCost: '账户成本',
      officialCost: '用量价值',
      earnings: '收益'
    },
    loading: '正在加载账号用量',
    loadFailed: '账号用量加载失败',
    loadFailedHint: '请检查网络连接后重试。',
    retry: '重试',
    emptyOwnerTitle: '还没有账号',
    emptyOwnerDescription: '在“账号管理”页添加的账号会连同用量显示在这里。',
    emptyAdminTitle: '这里没有账号',
    emptyAdminDescription: '换一个所有者，或在“账号管理”页添加账号。',
    goToAccounts: '前往账号管理',
    internalUsers: {
      title: '内部用户',
      description: '这些用户发出的请求视为内部用量。开启“排除内部用量”后，本页不再计入它们。账号所有者看不到这份名单。',
      label: '用户 ID',
      placeholder: '例如 12, 48',
      hint: '多个 ID 用逗号分隔，最多 {max} 个。',
      current: '当前名单',
      empty: '名单为空。添加用户后才能使用排除开关。',
      save: '保存名单',
      saved: '内部用户已保存',
      invalid: '请输入以逗号分隔的整数用户 ID',
      loadFailed: '内部用户名单加载失败',
      deletedUser: '已删除的用户'
    },
    errorCategory: {
      rate_limit: '限流',
      overloaded: '过载',
      auth: '鉴权',
      upstream_5xx: '上游 5xx',
      timeout: '超时',
      other: '其他'
    }
  }
}
