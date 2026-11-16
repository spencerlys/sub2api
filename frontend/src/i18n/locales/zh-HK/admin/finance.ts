// GENERATED from ../zh by frontend/i18n-tools/gen-zh-hk-locale.py (OpenCC s2hk). Do not edit.
export default {
  finance: {
    title: '財務對賬',
    description: '按來源統計入賬、用量消耗、號主結算與號主打款',
    loadFailed: '加載財務數據失敗',
    period: {
      label: '統計週期',
      presets: {
        today: '今天',
        yesterday: '昨天',
        this_month: '本月',
        last_month: '上月',
        last_7d: '近 7 天',
        last_30d: '近 30 天',
        all: '全部',
        custom: '自定義'
      },
      start: '開始日期',
      end: '結束日期',
      apply: '應用',
      invalidRange: '開始日期不能晚於結束日期',
      allTime: '全部時間'
    },
    ownerSelect: {
      label: '號主',
      all: '全部號主',
      loadFailed: '加載號主列表失敗'
    },
    balanceSource: {
      label: '來源',
      gift: '贈送',
      offline: '線下收款',
      correction: '更正',
      help: {
        gift: '免費贈送給用户的額度，計入贈送，不計入收入。',
        offline: '用户通過線上支付以外方式（如轉賬）實際付的錢，計入收入。',
        correction: '修正之前的錯誤操作，既不計入收入也不計入贈送。'
      },
      updated: '來源已更新',
      updateFailed: '更新來源失敗'
    },
    moneyIn: {
      title: '入賬來源',
      online: '線上支付',
      onlineOrders: '{count} 筆訂單',
      credited: '到賬',
      bonus: '贈送',
      noPayments: '暫無支付',
      offline: '線下收款',
      offlineCount: '{count} 筆',
      gift: '贈送',
      giftAdmin: '管理員贈送',
      giftPaymentBonus: '充值贈送',
      giftPromo: '優惠碼',
      giftRedeem: '兑換碼',
      giftAffiliate: '邀請返利',
      corrections: '更正（淨額）',
      correctionsCount: '{count} 筆',
      deductions: '扣減',
      deductionsCount: '{count} 筆'
    },
    consumption: {
      title: '用量消耗',
      requests: '請求數',
      userBilled: '用户應收',
      userBilledHint: '本期用量向用户計費的總額（付費調用 + 內部調用）',
      paidCost: '付費調用',
      paidCostHint: '應收中由用户真實充值的餘額支付的部分（付費調用）',
      giftCost: '內部調用',
      giftCostHint: '應收中由贈送額度支付的部分（內部調用）'
    },
    ledger: {
      title: '結算賬本',
      description: '後台任務，將每個請求精確拆分為付費調用與內部調用',
      processedUntil: '已處理至',
      lag: '延遲',
      lastRebuild: '上次重建',
      lastError: '最近錯誤',
      noError: '無',
      neverRanShort: '尚未運行',
      warning: {
        lag: '結算賬本延遲 {minutes} 分鐘，數字可能偏低',
        rebuild: '結算賬本重建中，數字可能暫時偏低',
        error: '結算賬本運行異常，數字可能偏低'
      },
      lagUnits: {
        seconds: '{n} 秒',
        minutes: '{n} 分鐘',
        hours: '{n} 小時',
        days: '{n} 天'
      },
      rebuild: '重建賬本',
      rebuildTitle: '重建結算賬本',
      rebuildConfirm: '確定從頭重新計算全部用量的付費調用 / 內部調用拆分嗎？任務在後台運行，通常一分鐘內完成，完成後數據可能變化。',
      rebuildStarted: '已安排重建賬本',
      rebuildFailed: '安排重建賬本失敗',
      rebuildPending: '重建中'
    },
    settlement: {
      title: '號主結算',
      owner: '號主',
      activeAccounts: '可用賬號',
      requests: '請求數',
      officialCost: '官方價',
      userBilled: '用户應收',
      paidCost: '付費調用',
      giftCost: '內部調用',
      accountCost: '賬號成本',
      payoutBase: '分成基數',
      earnings: '本期應付',
      giftAccountCost: '內部調用成本',
      earningsAllTime: '累計應付',
      paidTotal: '已打款',
      unpaid: '未打款',
      actions: '操作',
      totals: '合計',
      empty: '本期沒有號主數據',
      recordPayout: '記錄打款',
      details: '明細',
      hints: {
        activeAccounts: '當前處於啓用且可調度狀態的賬號',
        officialCost: '按官方價計算的用量',
        userBilled: '這些用量向用户計費的金額',
        paidCost: '應收中由充值餘額支付的部分（付費調用）',
        giftCost: '應收中由贈送額度支付的部分（內部調用）',
        accountCost: '官方價 × 賬號倍率',
        payoutBase: '官方價 × 號主分成倍率（按請求時的分組倍率）',
        earnings: '應付號主：付費調用對應的賬號成本 × 分組號主分成倍率（按請求時的倍率）',
        giftAccountCost: '內部調用對應的賬號成本 × 分組號主分成倍率',
        unpaid: '累計應付減去已打款'
      }
    },
    payout: {
      title: '記錄打款',
      owner: '號主',
      amount: '金額（美元）',
      paidAt: '打款日期',
      notes: '備註',
      amountRequired: '請輸入大於 0 的金額',
      success: '打款已記錄',
      failed: '記錄打款失敗',
      historyTitle: '打款記錄',
      empty: '本期沒有打款記錄',
      delete: '刪除',
      deleteTitle: '刪除打款記錄',
      deleteConfirm: '確定刪除給 {owner} 的 {amount} 打款記錄嗎？此操作不可撤銷。',
      deleted: '打款記錄已刪除',
      deleteFailed: '刪除打款記錄失敗',
      columns: {
        owner: '號主',
        amount: '金額',
        paidAt: '打款日期',
        notes: '備註',
        createdAt: '記錄時間',
        actions: '操作'
      }
    },
    ownerEarnings: {
      title: '我的收益',
      requests: '請求數',
      officialCost: '總成本（官方價）',
      earnings: '本期收益',
      paidTotal: '已打款（累計）',
      unpaid: '未打款（累計）',
      loadFailed: '加載收益失敗'
    }
  }
}
