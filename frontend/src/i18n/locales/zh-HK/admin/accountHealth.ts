// GENERATED from ../zh by frontend/i18n-tools/gen-zh-hk-locale.py (OpenCC s2hk). Do not edit.
export default {
  accountHealth: {
    title: '賬號健康',
    description: '按賬號查看近期請求、錯誤、延遲與費用，及時發現失敗、限流或變慢的賬號',
    rangeLabel: '時間範圍',
    loadFailed: '加載賬號健康數據失敗',
    emptyTitle: '暫無賬號',
    emptyDescription: '當前沒有可統計的賬號',
    columns: {
      account: '賬號',
      health: '健康狀態',
      requests: '成功請求',
      errorRate: '錯誤率',
      ttft: '首字 p50 / p95',
      duration: '耗時 p50',
      tokens: '輸入 / 輸出 Token',
      billed: '用户計費',
      officialCost: '官方價',
      earnings: '應付',
      lastSuccess: '最近成功',
      lastError: '最近錯誤'
    },
    status: {
      healthy: '健康',
      degraded: '降級',
      failing: '失敗',
      rate_limited: '限流中',
      disabled: '已停用',
      idle: '空閒'
    },
    statusHint: {
      healthy: '錯誤率低於 5%',
      degraded: '錯誤率不低於 5%（至少 5 次請求）',
      failing: '賬號處於錯誤狀態，或錯誤率不低於 20%（至少 5 次請求）',
      rate_limited: '當前處於限流、過載或臨時不可調度狀態',
      disabled: '賬號未啓用或已關閉調度',
      idle: '該時間範圍內沒有請求'
    },
    rateLimitedUntil: '限流至 {time}',
    overloadedUntil: '過載至 {time}',
    tempUnschedulableUntil: '臨時不可調度至 {time}',
    accountError: '賬號錯誤',
    errorBreakdown: '{total} 次請求中 {errors} 次錯誤',
    tokensTitle: '輸入 {input} / 輸出 {output} / 緩存 {cache}',
    totals: {
      title: '合計（當前顯示賬號）',
      requests: '請求數',
      errors: '錯誤數',
      tokensIn: '輸入 Token',
      tokensOut: '輸出 Token',
      tokensCache: '緩存 Token',
      billed: '用户計費',
      officialCost: '官方價',
      earnings: '應付'
    },
    unowned: '無號主',
    errorCategory: {
      rate_limit: '限流',
      overloaded: '過載',
      auth: '認證',
      upstream_5xx: '上游 5xx',
      timeout: '超時',
      other: '其他'
    }
  }
}
