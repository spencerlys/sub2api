export default {
  accountHealth: {
    title: '账号健康',
    description: '你的账号用了多少，以及是否正常工作',
    refresh: '刷新',
    periodLabel: '时间段',
    period: {
      '1d': '今天',
      '24h': '最近 24 小时',
      '7d': '最近 7 天',
      '14d': '最近 14 天',
      '30d': '最近 30 天'
    },
    periodShort: {
      '1d': '今天',
      '24h': '24 小时',
      '7d': '7 天',
      '14d': '14 天',
      '30d': '30 天'
    },
    periodPhrase: {
      '1d': '今天',
      '24h': '最近 24 小时',
      '7d': '最近 7 天',
      '14d': '最近 14 天',
      '30d': '最近 30 天'
    },
    totalCaption: '{period}的用量，按官方标价计算',
    facts: {
      accounts: '{n}\u00a0个账号',
      summary: '{accounts}：{healthy}\u00a0个正常 / {faulty}\u00a0个故障',
      summaryPaused: '{accounts}：{healthy}\u00a0个正常 / {faulty}\u00a0个故障 / {paused}\u00a0个已暂停',
      wrap: '（{summary}）'
    },
    yourAccounts: '我的账号',
    siteAccounts: '站点账号',
    ownerNumber: '所有者 #{id}',
    status: {
      healthy: '正常',
      paused: '已暂停',
      faulty: '故障'
    },
    note: {
      sign_in: '登录已过期，需要重新登录。',
      restricted: '服务商限制了这个账号。',
      verify: '服务商要求重新验证这个账号。',
      billing: '余额不足或付款出了问题。',
      other: '出错后已停止使用，需要检查。',
      limitAt: '额度暂时用完，{time} 恢复。',
      limitSoon: '额度暂时用完，很快恢复。',
      busyAt: '服务商繁忙，{time} 恢复。',
      busySoon: '服务商繁忙，很快恢复。',
      breakAt: '短暂休息中，{time} 恢复。',
      breakSoon: '短暂休息中，很快恢复。',
      paused: '已关闭，暂不接收请求。'
    },
    leftOut: '已排除的内部用量：{amount}',
    exclude: {
      label: '排除内部用量',
      hint: '不计入你所列的 {n} 个内部用户发出的请求。账号所有者始终看不到内部用量。',
      none: '尚未设置内部用户。账号所有者始终看不到内部用量。',
      chooseUsers: '设置内部用户',
      editUsers: '编辑内部用户'
    },
    technical: {
      title: '技术详情（最近 24 小时）',
      account: '账号',
      status: '状态',
      schedulingOff: '调度已关闭',
      heldBackUntil: '暂停调度至',
      heldBack: {
        limit: '限流',
        busy: '过载',
        break: '临时不可调度'
      },
      errorMessage: '错误信息',
      requests: '请求',
      requestsValue: '成功 {ok}，失败 {failed}（{rate}）',
      failuresByType: '失败类型',
      lastSuccess: '最近成功',
      lastError: '最近错误',
      none: '无'
    },
    errorCategory: {
      rate_limit: '限流',
      overloaded: '过载',
      auth: '鉴权',
      upstream_5xx: '上游 5xx',
      timeout: '超时',
      other: '其他'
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
      description: '这些用户发出的请求视为内部用量。账号所有者的数字始终不含这部分；开启“排除内部用量”时，你看到的数字也不含。',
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
    }
  }
}
