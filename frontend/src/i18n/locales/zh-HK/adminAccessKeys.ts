// GENERATED from ../zh by frontend/i18n-tools/gen-zh-hk-locale.py (OpenCC s2hk). Do not edit.
export default {
  "title": "管理員訪問密鑰",
  "authorizationHint": "按操作和資源範圍授權；未勾選操作不生效。",
  "sharedAccountWarning": "共享賬户操作會影響所有關聯分組；全站權限不受分組限制。",
  "secretWarning": "完整密鑰僅展示本次，請立即複製保存。關閉後無法再次查看。",
  "copySecret": "複製密鑰",
  "dismissSecret": "已保存，關閉展示",
  "create": "創建管理密鑰",
  "refresh": "刷新列表",
  "loading": "正在加載密鑰及權限目錄…",
  "noDescription": "無備註",
  "never": "永不過期",
  "neverUsed": "尚未使用",
  "summaryLabel": "授權摘要",
  "editPermissions": "編輯權限",
  "disable": "停用",
  "enable": "啓用",
  "rotate": "輪換",
  "revoke": "永久撤銷",
  "deleteRecord": "刪除記錄",
  "editTitle": "編輯密鑰",
  "createTitle": "創建密鑰",
  "name": "名稱",
  "description": "備註",
  "expiration": "有效期（本地時間，留空永不過期）",
  "allowedIps": "允許的 IP / CIDR（每行一個，留空不限制）",
  "enabled": "啓用密鑰",
  "allGroups": "所有分組（包括未來分組）",
  "groups": "分組（可多選）",
  "includeUngrouped": "包含未分組賬户",
  "accountTypes": "賬户類型（僅限制賬户操作，未選表示無賬户權限）",
  "platforms": "平台（可多選，未選表示不限平台）",
  "accountOperations": "允許的賬户操作",
  "groupOperations": "允許的分組操作（受上方分組與平台限制）",
  "modelAllowlistHint": "分組模型白名單會限制分組可調用的模型。",
  "removeRule": "刪除規則",
  "addRule": "添加資源規則",
  "globalPermissions": "全站權限（默認全部關閉）",
  "processing": "處理中…",
  "save": "保存密鑰",
  "cancel": "取消",
  "other": "其他",
  "allGroupsSummary": "所有分組（含未來分組）",
  "noGroups": "無分組",
  "ungroupedSummary": "，含未分組",
  "noAccountTypes": "未選擇類型（無賬户權限）",
  "anyPlatform": "不限平台",
  "operationFailed": "操作失敗，請重試",
  "nameRequired": "請輸入密鑰名稱",
  "expirationInvalid": "請輸入有效的到期時間",
  "saved": "密鑰已保存",
  "statusUpdated": "密鑰狀態已更新",
  "rotated": "密鑰已輪換",
  "revoked": "密鑰已永久撤銷",
  "removed": "密鑰已從列表移除，歷史操作記錄仍會繼續保留",
  "copied": "密鑰已複製",
  "copyFailed": "複製失敗，請手動複製密鑰",
  "statusRevoked": "已撤銷",
  "statusDisabled": "已停用",
  "statusExpired": "已過期",
  "statusEnabled": "已啓用",
  "summary": "全站權限：{globals} 項 · 資源規則：{rules} 條",
  "ruleLine": "規則 {index}：{summary}",
  "expires": "到期：{value}",
  "lastUsed": "最近使用：{value}",
  "ruleLegend": "賬户與分組資源規則 {index}",
  "groupFallback": "分組 #{id}",
  "ruleSummary": "{groups}；賬户類型：{types}（僅限制賬户操作）；平台：{platforms}；操作：{count} 項",
  "rotateConfirm": "輪換“{name}”將立即使原密鑰失效，是否繼續？",
  "revokeConfirm": "永久撤銷“{name}”後無法恢復，是否繼續？",
  "deleteConfirm": "確定刪除“{name}”的密鑰記錄？刪除只是從列表移除，歷史操作記錄仍會繼續保留。",
  "legacy": "舊版全權密鑰兼容區（建議遷移到受限密鑰）",
  "fullAccessLabel": "全權訪問（兼容舊版管理員 Key）",
  "fullAccessWarning": "開啓後，此密鑰可訪問全部管理資源、讀取敏感數據並修改賬户和財務配置；未來新增的管理接口也將允許訪問。分組、平台、賬户類型和操作規則不再限制此密鑰。僅限管理員登錄會話及二次驗證的接口仍遵循原要求。",
  "rulesSuspended": "資源規則已暫停，關閉全權訪問後恢復；有效期、IP 限制、限流和審計繼續生效。",
  "fullAccessConfirmTitle": "確認開啓全權訪問",
  "fullAccessPhrase": "開啓全權訪問",
  "fullAccessPhraseHint": "請輸入“{phrase}”以確認：",
  "unknownPermission": "未知權限（{id}）",
  "permissions": {
    "accounts_didentity_dread": {
      "label": "讀取賬户郵箱、套餐及創建時間（不含令牌）",
      "category": "賬户"
    },
    "accounts_dusage_dread": {
      "label": "讀取及主動刷新授權賬户額度與快照",
      "category": "賬户"
    },
    "accounts_dstats_dread": {
      "label": "讀取賬户用量與費用統計",
      "category": "賬户"
    },
    "openai_dquota_dread": {
      "label": "查詢 OpenAI 上游額度與重置次數",
      "category": "OpenAI"
    },
    "openai_dquota_dreset": {
      "label": "消耗 OpenAI 重置次數恢復額度",
      "category": "OpenAI"
    },
    "openai_dreferrals_dread": {
      "label": "查詢 OpenAI 邀請資格與次數",
      "category": "OpenAI"
    },
    "openai_dreferrals_dinvite": {
      "label": "發送 OpenAI 邀請郵件",
      "category": "OpenAI"
    },
    "accounts_doptions_dwrite": {
      "label": "寫入 OpenAI OAuth 身份與連接選項",
      "category": "賬户"
    },
    "accounts_drate_dwrite": {
      "label": "設置賬户計費倍率",
      "category": "賬户"
    },
    "groups_dlist_dread": {
      "label": "讀取所選分組基本信息（名稱、平台、狀態）",
      "category": "分組"
    },
    "groups_dcapacity_dread": {
      "label": "讀取所選分組容量（整個分組，不按賬户類型過濾）",
      "category": "分組"
    },
    "openai_dtokens_drefresh": {
      "label": "刷新調用方提供的 OpenAI 令牌（返回令牌，可使用所選代理）",
      "category": "OAuth"
    },
    "accounts_dread": {
      "label": "查看賬户（脱敏）",
      "category": "賬户"
    },
    "accounts_dcreate": {
      "label": "創建賬户",
      "category": "賬户"
    },
    "accounts_dupdate": {
      "label": "編輯名稱與備註",
      "category": "賬户"
    },
    "accounts_dcredentials": {
      "label": "寫入憑證（不包含讀取）",
      "category": "賬户"
    },
    "accounts_dmodels_dwrite": {
      "label": "編輯賬户白名單模型 ID 與映射",
      "category": "賬户"
    },
    "accounts_dnetwork": {
      "label": "修改接入地址、代理與連接選項",
      "category": "賬户"
    },
    "accounts_dstatus": {
      "label": "啓用、停用與調度開關",
      "category": "賬户"
    },
    "accounts_dschedule": {
      "label": "修改併發、優先級與有效期",
      "category": "賬户"
    },
    "accounts_drefresh": {
      "label": "刷新 OAuth 憑證",
      "category": "賬户"
    },
    "accounts_drecover": {
      "label": "清除賬户錯誤與限流狀態",
      "category": "賬户"
    },
    "accounts_ddelete": {
      "label": "刪除賬户（影響共享分組）",
      "category": "賬户"
    },
    "accounts_dgroups": {
      "label": "調整授權分組關聯",
      "category": "賬户"
    },
    "groups_dmodels_dread": {
      "label": "讀取所選分組模型白名單與候選 ID",
      "category": "分組模型"
    },
    "groups_dmodels_dwrite": {
      "label": "編輯所選分組模型白名單（影響整個分組）",
      "category": "分組模型"
    },
    "proxies_dread": {
      "label": "讀取代理 IP 候選（分頁，不含認證憑證）",
      "category": "代理"
    },
    "models_ddefaults_dread": {
      "label": "讀取默認白名單模型 ID（含默認映射）",
      "category": "模型"
    },
    "dashboard_dread": {
      "label": "讀取全站經營報表",
      "category": "報表"
    },
    "users_dread": {
      "label": "讀取全站用户資料（含聯繫方式）",
      "category": "用户"
    },
    "users_dbalance_dread": {
      "label": "讀取全站用户餘額及流水",
      "category": "財務"
    },
    "users_dbalance_dwrite": {
      "label": "增減任意用户餘額",
      "category": "財務"
    },
    "users_dquotas_dread": {
      "label": "讀取全站用户平台額度",
      "category": "用户"
    },
    "users_dquotas_dwrite": {
      "label": "修改與重置全站用户平台額度",
      "category": "用户"
    },
    "groups_dread": {
      "label": "讀取所有分組配置",
      "category": "分組"
    },
    "usage_dread": {
      "label": "讀取全站用量明細及用户用量",
      "category": "報表"
    },
    "payment_dread": {
      "label": "讀取全站支付訂單與報表",
      "category": "財務"
    },
    "payment_dcancel": {
      "label": "取消支付訂單",
      "category": "財務"
    },
    "payment_dfulfill": {
      "label": "重新履約支付訂單",
      "category": "財務"
    },
    "payment_drefund": {
      "label": "發起退款及確認退款結果",
      "category": "財務"
    },
    "payment_dplans_dread": {
      "label": "讀取全部支付套餐",
      "category": "財務"
    },
    "payment_dplans_dwrite": {
      "label": "創建、修改和刪除支付套餐",
      "category": "財務"
    },
    "subscriptions_dread": {
      "label": "讀取全站訂閲記錄",
      "category": "訂閲"
    },
    "subscriptions_dassign": {
      "label": "分配全站用户訂閲",
      "category": "訂閲"
    },
    "subscriptions_dextend": {
      "label": "延長訂閲有效期",
      "category": "訂閲"
    },
    "subscriptions_drevoke": {
      "label": "撤銷訂閲",
      "category": "訂閲"
    },
    "subscriptions_drestore": {
      "label": "恢復訂閲",
      "category": "訂閲"
    },
    "subscriptions_dreset": {
      "label": "重置訂閲額度",
      "category": "訂閲"
    },
    "announcements_dread": {
      "label": "讀取所有公告與閲讀記錄",
      "category": "內容"
    },
    "announcements_dwrite": {
      "label": "創建、發佈與修改公告",
      "category": "內容"
    },
    "announcements_ddelete": {
      "label": "刪除公告",
      "category": "內容"
    },
    "promo_dread": {
      "label": "讀取優惠碼及使用記錄",
      "category": "財務"
    },
    "promo_dwrite": {
      "label": "創建與修改優惠碼權益",
      "category": "財務"
    },
    "promo_ddelete": {
      "label": "刪除優惠碼",
      "category": "財務"
    },
    "ops_dread": {
      "label": "讀取全站運維指標",
      "category": "監控"
    },
    "ops_derrors_dread": {
      "label": "讀取全站請求錯誤詳情（敏感）",
      "category": "監控"
    },
    "ops_derrors_dresolve": {
      "label": "標記請求錯誤處理狀態",
      "category": "監控"
    },
    "ops_dalerts_dread": {
      "label": "讀取全站告警規則與事件",
      "category": "監控"
    },
    "ops_dalerts_dwrite": {
      "label": "修改告警規則、狀態與靜默",
      "category": "監控"
    },
    "system_dread": {
      "label": "讀取系統版本與可更新版本",
      "category": "系統"
    },
    "owner_daccounts": {
      "label": "管理自有賬户",
      "category": "所有者"
    },
    "owner_daccounts_doauth": {
      "label": "通過授權流程添加自有賬户",
      "category": "所有者"
    },
    "owner_daccounts_dstats": {
      "label": "查看自有賬户用量統計",
      "category": "所有者"
    },
    "owner_dgroups": {
      "label": "管理自有分組（不含計費字段）",
      "category": "所有者"
    },
    "owner_dproxies": {
      "label": "管理自有代理",
      "category": "所有者"
    },
    "owner_dusage": {
      "label": "查看自有賬户用量明細（不含用户身份）",
      "category": "所有者"
    },
    "owner_dcompliance": {
      "label": "確認本人的後台合規聲明",
      "category": "所有者"
    },
    "owner_dsettlement": {
      "label": "查看本人結算（不含倍率與用户身份）",
      "category": "所有者"
    }
  },
  "listSeparator": "、"
}
