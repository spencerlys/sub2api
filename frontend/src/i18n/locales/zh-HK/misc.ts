// GENERATED from ../zh by frontend/i18n-tools/gen-zh-hk-locale.py (OpenCC s2hk). Do not edit.
export default {

  // Subscription Progress (Header component)
  subscriptionProgress: {
    title: '我的訂閲',
    viewDetails: '查看訂閲詳情',
    activeCount: '{count} 個有效訂閲',
    daily: '每日',
    weekly: '每週',
    monthly: '每月',
    daysRemaining: '剩餘 {days} 天',
    expired: '已過期',
    expiresToday: '今天到期',
    expiresTomorrow: '明天到期',
    viewAll: '查看全部訂閲',
    noSubscriptions: '暫無有效訂閲',
    unlimited: '無限制'
  },

  // Version Badge
  version: {
    currentVersion: '當前版本',
    latestVersion: '最新版本',
    upToDate: '已是最新版本',
    updateAvailable: '有新版本可用！',
    releaseNotes: '更新日誌',
    noReleaseNotes: '暫無更新日誌',
    viewUpdate: '查看更新',
    viewRelease: '查看發佈',
    viewChangelog: '查看更新日誌',
    refresh: '刷新',
    sourceMode: '源碼構建',
    sourceModeHint: '源碼構建請使用 git pull 更新',
    updateNow: '立即更新',
    updating: '正在更新...',
    updateComplete: '更新完成',
    updateFailed: '更新失敗',
    restartRequired: '請重啓服務以應用更新',
    restartNow: '立即重啓',
    restarting: '正在重啓...',
    retry: '重試',
    rollback: '版本回退',
    rollbackSelectVersion: '選擇要回退到的版本（近 3 個版本）',
    rollbackConfirm: '回退到 {version}',
    rollbackWarning: '回退將下載所選版本並替換當前程序，完成後需重啓服務',
    rollingBack: '正在回退...',
    rollbackComplete: '回退完成',
    rollbackFailed: '回退失敗',
    manualRollbackCommand: '手動回退方式',
    copyCommand: '複製',
    copied: '已複製',
    noRollbackVersions: '暫無可回退的版本',
    loadVersionsFailed: '獲取版本列表失敗',
    rollbackSourceHint: '源碼構建不支持在線回退',
    deployScript: '腳本部署',
    deployDocker: 'Docker',
    dockerEditCompose: '修改 docker-compose.yml 中的鏡像版本',
    dockerRecreate: '重新創建容器'
  },

  // Recharge / Subscription Page
  purchase: {
    title: '充值/訂閲',
    description: '通過內嵌頁面完成充值/訂閲',
    rechargeDescription: '通過內嵌頁面完成充值',
    subscriptionDescription: '通過內嵌頁面完成訂閲',
    openInNewTab: '新窗口打開',
    notEnabledTitle: '該功能未開啓',
    notEnabledDesc: '管理員暫未開啓充值/訂閲入口，請聯繫管理員。',
    notConfiguredTitle: '充值/訂閲鏈接未配置',
    notConfiguredDesc: '管理員已開啓入口，但尚未配置充值/訂閲鏈接，請聯繫管理員。'
  },

  // Custom Page (iframe embed)
  customPage: {
    title: '自定義頁面',
    openInNewTab: '新窗口打開',
    notFoundTitle: '頁面不存在',
    notFoundDesc: '該自定義頁面不存在或已被刪除。',
    notConfiguredTitle: '頁面鏈接未配置',
    notConfiguredDesc: '該自定義頁面的 URL 未正確配置。',
    tableOfContents: '目錄',
    copyCode: '複製',
    copiedCode: '已複製',
    copyCodeFailed: '失敗'
  },

  // Announcements Page
  announcements: {
    title: '公告',
    description: '查看系統公告',
    unreadOnly: '僅顯示未讀',
    markRead: '標記已讀',
    markAllRead: '全部已讀',
    viewAll: '查看全部公告',
    markedAsRead: '已標記為已讀',
    allMarkedAsRead: '所有公告已標記為已讀',
    newCount: '有 {count} 條新公告',
    readAt: '已讀時間',
    read: '已讀',
    unread: '未讀',
    startsAt: '開始時間',
    endsAt: '結束時間',
    empty: '暫無公告',
    emptyUnread: '暫無未讀公告',
    total: '條公告',
    emptyDescription: '暫時沒有任何系統公告',
    readStatus: '您已閲讀此公告',
    markReadHint: '點擊"已讀"標記此公告'
  },

  // User Subscriptions Page
  userSubscriptions: {
    title: '我的訂閲',
    description: '查看您的訂閲計劃和用量',
    noActiveSubscriptions: '暫無有效訂閲',
    noActiveSubscriptionsDesc: '您沒有任何有效訂閲。請聯繫管理員獲取訂閲。',
    failedToLoad: '加載訂閲失敗',
    status: {
      active: '有效',
      expired: '已過期',
      revoked: '已撤銷'
    },
    usage: '用量',
    expires: '到期時間',
    noExpiration: '無到期時間',
    unlimited: '無限制',
    unlimitedDesc: '該訂閲無用量限制',
    daily: '每日',
    weekly: '每週',
    monthly: '每月',
    daysRemaining: '剩餘 {days} 天',
    expiresOn: '{date} 到期',
    resetIn: '{time} 後重置',
    quotaEndsIn: '額度將在 {time} 後結束',
    windowNotActive: '等待首次使用',
    usageOf: '已用 {used} / {limit}'
  },

  // Onboarding Tour
  onboarding: {
    restartTour: '重新查看新手引導',
    dontShowAgain: '不再提示',
    dontShowAgainTitle: '永久關閉新手引導',
    confirmDontShow: '確定不再顯示新手引導嗎？\n\n您可以隨時在右上角頭像菜單中重新開啓。',
    confirmExit: '確定要退出新手引導嗎？您可以隨時在右上角菜單重新開始。',
    interactiveHint: '按 Enter 或點擊繼續',
    skipStep: '跳過',
    navigation: {
      flipPage: '翻頁',
      exit: '退出'
    },
    // Admin tour steps
    admin: {
      welcome: {
        title: '👋 歡迎使用 Sub2API',
        description:
          '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">Sub2API 是一個強大的 AI 服務中轉平台，讓您輕鬆管理和分發 AI 服務。</p><p style="margin-bottom: 12px;"><b>🎯 核心功能：</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li>📦 <b>分組管理</b> - 創建不同的服務套餐（VIP、免費試用等）</li><li>🔗 <b>賬號池</b> - 連接多個上游 AI 服務商賬號</li><li>🔑 <b>密鑰分發</b> - 為用户生成獨立的 API Key</li><li>💰 <b>計費管理</b> - 靈活的費率和配額控制</li></ul><p style="color: #10b981; font-weight: 600;">接下來，我們將用 3 分鐘帶您完成首次配置 →</p></div>',
        nextBtn: '開始配置 🚀',
        prevBtn: '跳過'
      },
      groupManage: {
        title: '📦 第一步：分組管理',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>什麼是分組？</b></p><p style="margin-bottom: 12px;">分組是 Sub2API 的核心概念，它就像一個"服務套餐"：</p><ul style="margin-left: 20px; margin-bottom: 12px; font-size: 13px;"><li>🎯 每個分組可以包含多個上游賬號</li><li>💰 每個分組有獨立的計費倍率</li><li>👥 可以設置為公開或專屬分組</li></ul><p style="margin-top: 12px; padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 示例：</b>您可以創建"VIP專線"（高倍率）和"免費試用"（低倍率）兩個分組</p><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 點擊左側的"分組管理"開始</p></div>'
      },
      createGroup: {
        title: '➕ 創建新分組',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">現在讓我們創建第一個分組。</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📝 提示：</b>建議先創建一個測試分組，熟悉流程後再創建正式分組</p><p style="color: #10b981; font-weight: 600;">👉 點擊"創建分組"按鈕</p></div>'
      },
      groupName: {
        title: '✏️ 1. 分組名稱',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">為您的分組起一個易於識別的名稱。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>💡 命名建議：</b><ul style="margin: 8px 0 0 16px;"><li>"測試分組" - 用於測試</li><li>"VIP專線" - 高質量服務</li><li>"免費試用" - 體驗版</li></ul></div><p style="font-size: 13px; color: #6b7280;">填寫完成後點擊"下一步"繼續</p></div>',
        nextBtn: '下一步'
      },
      groupPlatform: {
        title: '🤖 2. 選擇平台',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇該分組支持的 AI 平台。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 平台説明：</b><ul style="margin: 8px 0 0 16px;"><li><b>Anthropic</b> - Claude 系列模型</li><li><b>OpenAI</b> - GPT 系列模型</li><li><b>Google</b> - Gemini 系列模型</li></ul></div><p style="font-size: 13px; color: #6b7280;">一個分組只能選擇一個平台</p></div>',
        nextBtn: '下一步'
      },
      groupMultiplier: {
        title: '💰 3. 費率倍數',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">設置該分組的計費倍率，控制用户的實際扣費。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚙️ 計費規則：</b><ul style="margin: 8px 0 0 16px;"><li><b>1.0</b> - 原價計費（成本價）</li><li><b>1.5</b> - 用户消耗 $1，扣除 $1.5</li><li><b>2.0</b> - 用户消耗 $1，扣除 $2</li><li><b>0.8</b> - 補貼模式（虧本運營）</li></ul></div><p style="font-size: 13px; color: #6b7280;">建議測試分組設置為 1.0</p></div>',
        nextBtn: '下一步'
      },
      groupExclusive: {
        title: '🔒 4. 專屬分組（可選）',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">控制分組的可見性和訪問權限。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔐 權限説明：</b><ul style="margin: 8px 0 0 16px;"><li><b>關閉</b> - 公開分組，所有用户可見</li><li><b>開啓</b> - 專屬分組，僅指定用户可見</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 使用場景：</b>VIP 用户專屬、內部測試、特殊客户等</p></div>',
        nextBtn: '下一步'
      },
      groupSubmit: {
        title: '✅ 保存分組',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">確認信息無誤後，點擊創建按鈕保存分組。</p><p style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ 注意：</b>分組創建後，平台類型不可修改，其他信息可以隨時編輯</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>📌 下一步：</b>創建成功後，我們將添加上游賬號到這個分組</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 點擊"創建"按鈕</p></div>'
      },
      accountManage: {
        title: '🔗 第二步：添加賬號',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>太棒了！分組已創建成功 🎉</b></p><p style="margin-bottom: 12px;">現在需要添加上游 AI 服務商的賬號，讓分組能夠實際提供服務。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔑 賬號的作用：</b><ul style="margin: 8px 0 0 16px;"><li>連接到上游 AI 服務（Claude、GPT 等）</li><li>一個分組可以包含多個賬號（負載均衡）</li><li>支持 OAuth 和 Session Key 兩種方式</li></ul></div><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 點擊左側的"賬號管理"</p></div>'
      },
      createAccount: {
        title: '➕ 添加新賬號',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">點擊按鈕開始添加您的第一個上游賬號。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 提示：</b>建議使用 OAuth 方式，更安全且無需手動提取密鑰</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 點擊"添加賬號"按鈕</p></div>'
      },
      accountName: {
        title: '✏️ 1. 賬號名稱',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">為賬號設置一個便於識別的名稱。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 命名建議：</b>"Claude主賬號"、"GPT備用1"、"測試賬號" 等</p></div>',
        nextBtn: '下一步'
      },
      accountPlatform: {
        title: '🤖 2. 選擇平台',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇該賬號對應的服務商平台。</p><p style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px;"><b>⚠️ 重要：</b>平台必須與剛才創建的分組平台一致</p></div>',
        nextBtn: '下一步'
      },
      accountType: {
        title: '🔐 3. 授權方式',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇賬號的授權方式。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>✅ 推薦：OAuth 方式</b><ul style="margin: 8px 0 0 16px;"><li>無需手動提取密鑰</li><li>更安全，支持自動刷新</li><li>適用於 Claude Code、ChatGPT OAuth</li></ul></div><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 Session Key 方式</b><ul style="margin: 8px 0 0 16px;"><li>需要手動從瀏覽器提取</li><li>可能需要定期更新</li><li>適用於不支持 OAuth 的平台</li></ul></div></div>',
        nextBtn: '下一步'
      },
      accountPriority: {
        title: '⚖️ 4. 優先級（可選）',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">設置賬號的調用優先級。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📊 優先級規則：</b><ul style="margin: 8px 0 0 16px;"><li>數字越小，優先級越高</li><li>系統優先使用低數值賬號</li><li>相同優先級則隨機選擇</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 使用場景：</b>主賬號設置低數值，備用賬號設置高數值</p></div>',
        nextBtn: '下一步'
      },
      accountGroups: {
        title: '🎯 5. 分配分組',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>關鍵步驟！</b>將賬號分配到剛才創建的分組。</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ 重要提醒：</b><ul style="margin: 8px 0 0 16px;"><li>必須勾選至少一個分組</li><li>未分配分組的賬號無法使用</li><li>一個賬號可以分配給多個分組</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 提示：</b>請勾選剛才創建的測試分組</p></div>',
        nextBtn: '下一步'
      },
      accountSubmit: {
        title: '✅ 保存賬號',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">確認信息無誤後，點擊保存按鈕。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 OAuth 授權流程：</b><ul style="margin: 8px 0 0 16px;"><li>點擊保存後會跳轉到服務商頁面</li><li>在服務商頁面完成登錄授權</li><li>授權成功後自動返回</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>📌 下一步：</b>賬號添加成功後，我們將創建 API 密鑰</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 點擊"保存"按鈕</p></div>'
      },
      keyManage: {
        title: '🔑 第三步：生成密鑰',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>恭喜！賬號配置完成 🎉</b></p><p style="margin-bottom: 12px;">最後一步，生成 API Key 來測試服務是否正常工作。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔑 API Key 的作用：</b><ul style="margin: 8px 0 0 16px;"><li>用於調用 AI 服務的憑證</li><li>每個 Key 綁定一個分組</li><li>可以設置配額和有效期</li><li>支持獨立的使用統計</li></ul></div><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 點擊左側的"API 密鑰"</p></div>'
      },
      createKey: {
        title: '➕ 創建密鑰',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">點擊按鈕創建您的第一個 API Key。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 提示：</b>創建後請立即複製保存，密鑰只顯示一次</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 點擊"創建密鑰"按鈕</p></div>'
      },
      keyName: {
        title: '✏️ 1. 密鑰名稱',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">為密鑰設置一個便於管理的名稱。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 命名建議：</b>"測試密鑰"、"生產環境"、"移動端" 等</p></div>',
        nextBtn: '下一步'
      },
      keyGroup: {
        title: '🎯 2. 選擇分組',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇剛才配置好的分組。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 分組決定：</b><ul style="margin: 8px 0 0 16px;"><li>該密鑰可以使用哪些賬號</li><li>計費倍率是多少</li><li>是否為專屬密鑰</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 提示：</b>選擇剛才創建的測試分組</p></div>',
        nextBtn: '下一步'
      },
      keySubmit: {
        title: '🎉 生成並複製',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">點擊創建後，系統會生成完整的 API Key。</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ 重要提醒：</b><ul style="margin: 8px 0 0 16px;"><li>密鑰只顯示一次，請立即複製</li><li>丟失後需要重新生成</li><li>妥善保管，不要泄露給他人</li></ul></div><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🚀 下一步：</b><ul style="margin: 8px 0 0 16px;"><li>複製生成的 sk-xxx 密鑰</li><li>在支持 OpenAI 接口的客户端中使用</li><li>開始體驗 AI 服務！</li></ul></div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 點擊"創建"按鈕</p></div>'
      }
    },
    // AI account owner tour steps
    owner: {
      welcome: {
        title: '歡迎，AI 賬號所有者',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">作為賬號所有者，您可以把自己的 Claude 賬號接入本網關並自行管理。</p><p style="margin-bottom: 12px;"><b>您可以：</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li><b>代理</b> - 為每個賬號配置獨立代理</li><li><b>分組</b> - 把賬號放進自己的分組</li><li><b>賬號</b> - 添加並授權您的 Claude 賬號</li><li><b>用量</b> - 查看每個賬號的用量與計費</li></ul><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>可見範圍：</b> 您只能看到自己的賬號、代理、分組及其用量；看不到其他用户及其 API 密鑰，也看不到其他所有者的資源。</div><p style="color: #10b981; font-weight: 600;">接下來按 代理 → 分組 → 賬號 的順序完成配置 →</p></div>',
        nextBtn: '開始'
      },
      proxyManage: {
        title: '第一步：代理',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">每個賬號都應通過自己的代理訪問上游，所以先為第一個賬號添加代理。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>建議：</b> 一個賬號一個代理，賬號之間互不影響。</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊左側菜單的「IP管理」</p></div>'
      },
      createProxy: {
        title: '添加代理',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">添加第一個賬號要使用的代理。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊「添加代理」按鈕</p></div>'
      },
      proxyName: {
        title: '1. 代理名稱',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">起一個能看出對應哪個賬號的名稱。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>示例：</b> 「claude-main-proxy」</div><p style="font-size: 13px; color: #6b7280;">填寫完成後點擊「下一步」</p></div>',
        nextBtn: '下一步'
      },
      proxyProtocol: {
        title: '2. 協議',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇代理支持的協議。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推薦：</b><ul style="margin: 8px 0 0 16px;"><li><b>SOCKS5H (遠程 DNS)</b> - 域名在代理端解析</li><li><b>HTTP</b> - 兼容性最好</li></ul></div></div>',
        nextBtn: '下一步'
      },
      proxyAddress: {
        title: '3. 主機與端口',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">填寫代理服務器的地址和端口。如代理需要認證，請在下方填寫「用户名（可選）」和「密碼（可選）」。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>必須是公網地址：</b> 內網、迴環、鏈路本地或無法解析的主機會被拒絕。</div></div>',
        nextBtn: '下一步'
      },
      proxyFallback: {
        title: '4. 到期回退',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇代理超過「有效期」後，使用它的賬號如何處理。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推薦：</b><ul style="margin: 8px 0 0 16px;"><li><b>不回退</b> - 賬號繼續使用該代理，請及時續期</li><li><b>指定備用代理</b> - 賬號切換到您的另一個代理</li></ul></div><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>不要選擇「回退直連」：</b> 那樣賬號會不經代理直接訪問上游。您的賬號應始終通過代理訪問。</div></div>',
        nextBtn: '下一步'
      },
      proxySubmit: {
        title: '保存代理',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">確認信息後創建代理。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>下一步：</b> 代理創建後，我們來創建分組。</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊「創建」按鈕</p></div>'
      },
      groupManage: {
        title: '第二步：分組',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>代理已創建。</b>接下來創建一個分組來放置您的賬號。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>關於所有者分組：</b><ul style="margin: 8px 0 0 16px;"><li>發往該分組的請求由組內賬號處理</li><li>您的分組始終是專屬分組</li><li>哪些用户可以使用您的分組由管理員分配</li></ul></div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊左側菜單的「分組管理」</p></div>'
      },
      createGroup: {
        title: '創建分組',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">創建您的賬號所屬的分組。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊「創建分組」按鈕</p></div>'
      },
      groupName: {
        title: '1. 分組名稱',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">為分組起一個易於識別的名稱。</p><p style="font-size: 13px; color: #6b7280;">填寫完成後點擊「下一步」</p></div>',
        nextBtn: '下一步'
      },
      groupPlatform: {
        title: '2. 平台',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Claude 賬號請選擇 <b>Anthropic</b>。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>注意：</b> 分組創建後平台不可修改。</div></div>',
        nextBtn: '下一步'
      },
      groupSubmit: {
        title: '保存分組',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">創建分組。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>專屬分組：</b> 只有管理員分配的用户可以使用。賬號準備好後，請聯繫管理員分配用户。</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊「創建」按鈕</p></div>'
      },
      accountManage: {
        title: '第三步：賬號',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>分組已創建。</b>現在添加您的 Claude 賬號，並使用剛才創建的代理和分組。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊左側菜單的「賬號管理」</p></div>'
      },
      createAccount: {
        title: '添加賬號',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">開始添加第一個 Claude 賬號。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊「添加賬號」按鈕</p></div>'
      },
      accountName: {
        title: '1. 賬號名稱',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">設置一個易於識別的名稱，例如與代理名稱對應。</p><p style="font-size: 13px; color: #6b7280;">填寫完成後點擊「下一步」</p></div>',
        nextBtn: '下一步'
      },
      accountPlatform: {
        title: '2. 平台',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇 <b>Anthropic</b>。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>注意：</b> 平台需要與您的分組一致。</div></div>',
        nextBtn: '下一步'
      },
      accountType: {
        title: '3. 賬號類型',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Claude 訂閲賬號請選擇 <b>Claude Code</b>（OAuth / Setup Token）。</p></div>',
        nextBtn: '下一步'
      },
      accountAddMethod: {
        title: '4. 添加方式',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">保持選擇 <b>OAuth</b>。授權將在對話框的下一步完成。</p></div>',
        nextBtn: '下一步'
      },
      accountWarmup: {
        title: '5. 攔截預熱請求',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">標題生成等預熱請求將返回 mock 響應，不消耗上游額度。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推薦：</b> 開啓。</div></div>',
        nextBtn: '下一步'
      },
      accountTlsFingerprint: {
        title: '6. TLS 指紋模擬',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">讓到上游的連接呈現與客户端一致的 TLS 指紋。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推薦：</b> 開啓，並保持默認配置。</div></div>',
        nextBtn: '下一步'
      },
      accountCustomBaseUrl: {
        title: '7. 自定義轉發地址',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">把該賬號的請求轉發到其他中轉地址，而不是官方上游。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>保持關閉：</b> 請求應通過您的代理直達官方上游。</div></div>',
        nextBtn: '下一步'
      },
      accountProxy: {
        title: '8. 代理（必選）',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇為該賬號創建的代理。</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>重要：</b> 不要保持「無代理」。每個賬號都應通過自己的代理訪問。</div></div>',
        nextBtn: '下一步'
      },
      accountConcurrency: {
        title: '9. 併發數',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">該賬號同時處理的最大請求數。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推薦：</b> 每個賬號 3-5。</div></div>',
        nextBtn: '下一步'
      },
      accountPriority: {
        title: '10. 優先級',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">優先級越小的賬號優先使用。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>建議：</b> 同一賬號池內的所有賬號設置相同的值，負載會在它們之間均勻分配。</div></div>',
        nextBtn: '下一步'
      },
      accountGroups: {
        title: '11. 分組',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇<b>您的分組</b>，賬號才能處理請求。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>注意：</b> 不在任何分組中的賬號不會被使用。</div></div>',
        nextBtn: '下一步'
      },
      accountSubmit: {
        title: '進入授權',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">確認設置後進入授權步驟。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊「下一步」按鈕</p></div>'
      },
      accountAuthorize: {
        title: '授權賬號',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 10px;">在對話框中：「生成授權 URL」→ 登錄 → 粘貼授權碼 →「完成授權」。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 10px;">請在<b>使用與該賬號相同代理</b>的瀏覽器中打開授權 URL，讓賬號登錄和處理請求都來自同一地址。</div><p style="font-size: 13px; color: #6b7280;">賬號創建成功後引導將繼續。</p></div>'
      },
      accountTest: {
        title: '測試連接',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">賬號已出現在列表中。投入使用前先確認它能正常工作。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>操作：</b> 在賬號所在行點擊「更多」，選擇「測試連接」。同一菜單中的「查看統計」可查看該賬號的用量。</div><p style="font-size: 13px; color: #6b7280;">後續每個賬號都按 代理 → 賬號 重複即可。</p></div>',
        nextBtn: '下一步'
      },
      usageManage: {
        title: '第四步：用量',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">查看您的賬號的使用與計費情況。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 點擊左側菜單的「使用記錄」</p></div>'
      },
      usageOverview: {
        title: '用量概覽',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">所選時間範圍內<b>僅您的賬號</b>的彙總：請求數、Token、費用和平均耗時。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>費用：</b> 「總消費」是向用户收取的費用；橙色的「成本」是計入您賬號的費用。</div></div>',
        nextBtn: '下一步'
      },
      usageBilling: {
        title: '逐條計費',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">每一行是您的某個賬號處理的一次請求。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>將鼠標懸停在費用列的信息圖標上：</b><ul style="margin: 8px 0 0 16px;"><li><b>用户扣費</b> - 向用户收取的費用</li><li><b>賬號計費</b> - 計入您賬號的費用（賬號倍率由管理員設置）</li></ul></div><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>按賬號查看：</b> 在此按賬號篩選，或在賬號管理頁使用「更多」→「查看統計」。</div></div>',
        nextBtn: '下一步'
      },
      finish: {
        title: '配置完成',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">您已完成代理、分組和賬號的配置。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>在這個用户菜單中：</b><ul style="margin: 8px 0 0 16px;"><li><b>重新查看新手引導</b> - 再次運行本引導</li><li><b>賬號所有者指南</b> - 詳細的所有者指南（如果管理員已提供）</li></ul></div></div>',
        nextBtn: '完成'
      }
    },
    // User tour steps
    user: {
      welcome: {
        title: '👋 歡迎使用 Sub2API',
        description:
          '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">您好！歡迎來到 Sub2API AI 服務平台。</p><p style="margin-bottom: 12px;"><b>🎯 快速開始：</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li>🔑 創建 API 密鑰</li><li>📋 複製密鑰到您的應用</li><li>🚀 開始使用 AI 服務</li></ul><p style="color: #10b981; font-weight: 600;">只需 1 分鐘，讓我們開始吧 →</p></div>',
        nextBtn: '開始 🚀',
        prevBtn: '跳過'
      },
      keyManage: {
        title: '🔑 API 密鑰管理',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">在這裏管理您的所有 API 訪問密鑰。</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 什麼是 API 密鑰？</b><br/>API 密鑰是您訪問 AI 服務的憑證，就像一把鑰匙，讓您的應用能夠調用 AI 能力。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 點擊進入密鑰頁面</p></div>'
      },
      createKey: {
        title: '➕ 創建新密鑰',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">點擊按鈕創建您的第一個 API 密鑰。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 提示：</b>創建後密鑰只顯示一次，請務必複製保存</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 點擊"創建密鑰"</p></div>'
      },
      keyName: {
        title: '✏️ 密鑰名稱',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">為密鑰起一個便於識別的名稱。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 示例：</b>"我的第一個密鑰"、"測試用" 等</p></div>',
        nextBtn: '下一步'
      },
      keyGroup: {
        title: '🎯 選擇分組',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選擇管理員為您分配的服務分組。</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 分組説明：</b><br/>不同分組可能有不同的服務質量和計費標準，請根據需要選擇。</p></div>',
        nextBtn: '下一步'
      },
      keySubmit: {
        title: '🎉 完成創建',
        description:
          '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">點擊確認創建您的 API 密鑰。</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ 重要：</b><ul style="margin: 8px 0 0 16px;"><li>創建後請立即複製密鑰（sk-xxx）</li><li>密鑰只顯示一次，丟失需重新生成</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>🚀 如何使用：</b><br/>將密鑰配置到支持 OpenAI 接口的任何客户端（如 ChatBox、OpenCat 等），即可開始使用！</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 點擊"創建"按鈕</p></div>'
      }
    }
  },

  // Payment System
  payment: {
    title: '充值/訂閲',
    amountLabel: '充值金額',
    paymentAmount: '支付金額',
    creditedBalance: '到賬餘額',
    rechargeBonus: {
      creditedShort: '到賬 {amount}',
      payShort: '實付 {amount}',
      amountLabel: '贈送額度',
      amountLabelWithPercent: '贈送額度 (+{percent}%)',
      discountLabelWithPercent: '優惠 ({percent}% OFF)',
    },
    quickAmounts: '快捷金額',
    customAmount: '自定義金額',
    enterAmount: '輸入金額',
    paymentMethod: '支付方式',
    fee: '手續費',
    actualPay: '實付金額',
    createOrder: '確認支付',
    methods: {
      easypay: '易支付',
      alipay: '支付寶',
      wxpay: '微信支付',
      stripe: 'Stripe',
      airwallex: 'Airwallex',
      shop01: '支付寶（商户網關）',
      card: '銀行卡',
      link: 'Link',
      alipay_direct: '支付寶（直連）',
      wxpay_direct: '微信支付（直連）',
    },
    status: {
      pending: '待支付',
      paid: '已支付',
      recharging: '充值中',
      completed: '已完成',
      expired: '已過期',
      cancelled: '已取消',
      failed: '失敗',
      refund_requested: '退款申請中',
      refunding: '退款中',
      refund_pending: '退款處理中',
      refunded: '已退款',
      partially_refunded: '部分退款',
      refund_failed: '退款失敗',
    },
    qr: {
      scanToPay: '請掃碼支付',
      scanAlipay: '支付寶掃碼支付',
      scanWxpay: '微信掃碼支付',
      scanAlipayHint: '請使用手機打開支付寶，掃描二維碼完成支付',
      scanWxpayHint: '請使用手機打開微信，掃描二維碼完成支付',
      payInNewWindow: '請在新窗口中完成支付',
      payInNewWindowHint: '支付頁面已在新窗口打開，請在新窗口中完成支付後返回此頁面',
      openPayWindow: '重新打開支付頁面',
      openCashier: '打開收銀台',
      exactAmountLabel: '請支付',
      exactAmountNote: '請支付精確金額（含小數），否則無法自動到賬',
      copyAmount: '複製金額',
      amountCopied: '金額已複製',
      qrImageAlt: '支付二維碼',
      qrImageSaveHint: '長按保存二維碼，在支付寶中掃一掃 → 相冊識別；請支付精確金額',
      expiresIn: '剩餘支付時間',
      expired: '訂單已過期',
      expiredDesc: '訂單已超時，請重新創建訂單',
      cancelled: '訂單已取消',
      cancelledDesc: '您已取消本次支付',
      waitingPayment: '等待支付...',
      cancelOrder: '取消訂單',
      alipayOpening: '正在打開支付寶',
      alipayContinueInApp: '請在支付寶中完成支付',
      alipayWaitingHint: '支付結果將由服務端確認，本頁面會自動更新',
      alipayFallbackTitle: '打開支付寶未成功',
      alipayFallbackHint: '可重新打開支付寶，或保存下方二維碼後從支付寶相冊識別',
      reopenAlipay: '重新打開支付寶',
      saveQRCode: '保存二維碼',
      alipaySaveAndScanHint: '保存二維碼後，打開支付寶掃一掃，從相冊選擇二維碼',
    },
    orders: {
      title: '我的訂單',
      empty: '暫無訂單',
      orderId: '訂單 ID',
      orderNo: '訂單編號',
      amount: '金額',
      payAmount: '實付',
      creditedAmount: '到賬金額',
      bonusAmount: '贈送額度',
      bonusIncluded: '含贈送 {amount}',
      fee: '手續費',
      baseAmount: '充值金額',
      includedInPayAmount: '已含在實付金額中',
      status: '狀態',
      paymentMethod: '支付方式',
      createdAt: '創建時間',
      cancel: '取消訂單',
      userId: '用户 ID',
      orderType: '訂單類型',
      actions: '操作',
      requestRefund: '申請退款',
    },
    result: {
      success: '支付成功',
      subscriptionSuccess: '訂閲成功',
      processing: '支付處理中',
      processingHint: '支付結果仍在確認中，頁面會自動刷新。',
      failed: '支付失敗',
      backToRecharge: '返回充值',
      viewOrders: '查看訂單',
    },
    currentBalance: '當前餘額',
    groupFallback: '分組 #{id}',
    rechargeAccount: '充值賬户',
    activeSubscription: '當前訂閲',
    noActiveSubscription: '暫無有效訂閲',
    tabTopUp: '充值',
    tabSubscribe: '訂閲',
    noPlans: '暫無可用訂閲套餐',
    notAvailable: '充值功能暫未開放',
    billingUnavailable: '充值與訂閲均暫未開放，請聯繫管理員。',
    confirmSubscription: '確認訂閲',
    confirmCancel: '確定要取消此訂單嗎？',
    amountTooLow: '最低金額為 {min}',
    amountTooHigh: '最高金額為 {max}',
    amountNoMethod: '該金額沒有可用的支付方式',
    rechargeRatePreview: '當前倍率：1 {currency} = {usd} USD',
    refundReason: '退款原因',
    refundReasonPlaceholder: '請描述您的退款原因',
    stripeLoadFailed: '支付組件加載失敗，請刷新頁面重試',
    stripeMissingParams: '缺少訂單ID或支付密鑰',
    stripeNotConfigured: 'Stripe 未配置',
    airwallexLoadFailed: 'Airwallex 支付組件加載失敗，請刷新頁面重試',
    airwallexMissingParams: '缺少 Airwallex 支付參數',
    errors: {
      tooManyPending: '待支付訂單過多（最多 {max} 個），請先完成或取消現有訂單',
      cancelRateLimited: '取消訂單過於頻繁，請稍後再試',
      wechatH5NotAuthorized: '當前商户未開通微信 H5 支付，請在微信中打開當前頁面繼續支付。',
      wechatPaymentMpNotConfigured: '當前站點未完成公眾號/JSAPI 支付配置，暫時無法在微信內直接拉起支付。',
      wechatJsapiUnavailable: '當前環境未能拉起微信支付，請確認正在微信內打開本頁後重試。',
      wechatJsapiFailed: '微信支付未完成，請重新拉起支付或改用掃碼支付。',
      wechatUnavailable: '當前微信支付暫不可用，請稍後重試。',
      wechatOpenInWeChatHint: '請複製當前頁面鏈接到微信內打開，或直接改用電腦端微信掃碼支付。',
      wechatScanOnDesktopHint: '電腦端請直接使用微信掃一掃完成支付；移動端請在微信內打開當前頁面。',
      wechatSwitchBrowserHint: '請改用電腦端微信掃碼，或在外部瀏覽器重新打開本頁後再試。',
      mobilePaymentFallbackToQr: '當前商户未開通移動支付，已自動切換為掃碼支付。',
      alipayDesktopUnavailable: '當前支付寶桌面支付未成功生成二維碼。',
      alipayDesktopQrHint: '電腦端支付寶應展示掃碼單，請刷新後重試，或確認瀏覽器未攔截當前支付頁。',
      alipayMobileUnavailable: '當前頁面未成功跳轉到支付寶。',
      alipayMobileOpenHint: '請允許當前頁面打開支付寶 App，或改用系統瀏覽器重新發起支付。',
      // Structured error codes (reason strings from backend ApplicationError)
      PAYMENT_DISABLED: '支付系統已關閉',
      USER_INACTIVE: '賬號已被禁用',
      BALANCE_PAYMENT_DISABLED: '餘額充值功能已關閉',
      INVALID_AMOUNT: '金額無效',
      INVALID_INPUT: '參數有誤',
      PLAN_NOT_AVAILABLE: '套餐不存在或已下架',
      GROUP_NOT_FOUND: '訂閲分組不可用',
      GROUP_TYPE_MISMATCH: '分組類型不是訂閲類型',
      TOO_MANY_PENDING: '待支付訂單過多（最多 {max} 個），請先完成或取消現有訂單',
      DAILY_LIMIT_EXCEEDED: '今日充值已達上限，剩餘額度 {remaining}',
      PAYMENT_GATEWAY_ERROR: '支付方式不可用',
      NO_AVAILABLE_INSTANCE: '暫無可用的支付通道',
      PAYMENT_PROVIDER_MISCONFIGURED: '支付通道配置錯誤，請聯繫管理員',
      WXPAY_CONFIG_MISSING_KEY: '微信支付配置缺少必填項：{key}',
      WXPAY_CONFIG_INVALID_KEY_LENGTH: '微信支付 {key} 長度錯誤，應為 {expected} 字節（實際 {actual}）',
      WXPAY_CONFIG_INVALID_KEY: '微信支付 {key} 格式錯誤，請確認複製了完整的 PEM 內容',
      PENDING_ORDERS: '該服務商有未完成的訂單，請等待訂單完成後再操作',
      PAYMENT_PROVIDER_CONFLICT: '該支付方式已有其他啓用中的服務商實例，請先停用後再繼續。',
      CANCEL_RATE_LIMITED: '取消訂單過於頻繁，請稍後再試',
      NOT_FOUND: '訂單不存在',
      FORBIDDEN: '無權限操作此訂單',
      CONFLICT: '訂單狀態已變更，請刷新',
      INVALID_ORDER_TYPE: '僅餘額訂單可申請退款',
      INVALID_STATUS: '當前訂單狀態不允許此操作',
      BALANCE_NOT_ENOUGH: '退款金額超過餘額',
      REFUND_AMOUNT_EXCEEDED: '退款金額超過充值金額',
      REFUND_FAILED: '退款失敗',
    },
    airwallexPay: 'Airwallex 支付',
    stripePay: '立即支付',
    stripeSuccessProcessing: '支付成功，正在處理訂單...',
    stripePopup: {
      redirecting: '正在跳轉到支付頁面...',
      loadingQr: '正在獲取微信支付二維碼...',
      timeout: '等待支付憑證超時，請重試',
      qrFailed: '未能獲取微信支付二維碼',
    },
    subscribeNow: '立即開通',
    renewNow: '續費',
    selectPlan: '選擇套餐',
    planFeatures: '功能特性',
    planCard: {
      rate: '倍率',
      peakRate: '高峯倍率',
      dailyLimit: '日限額',
      weeklyLimit: '周限額',
      monthlyLimit: '月限額',
      quota: '配額',
      unlimited: '無限制',
      models: '模型',
    },
    days: '天',
    weeks: '周',
    months: '個月',
    years: '年',
    oneMonth: '1 個月',
    oneYear: '1 年',
    perMonth: '月',
    perYear: '年',
    admin: {
      tabs: {
        overview: '概覽',
        orders: '訂單管理',
        channels: '支付渠道',
        plans: '訂閲套餐',
      },
      todayRevenue: '今日收入',
      totalRevenue: '總收入',
      todayOrders: '今日訂單',
      orderCount: '訂單數',
      avgAmount: '平均金額',
      revenue: '收入',
      dailyRevenue: '每日收入',
      paymentDistribution: '支付方式分佈',
      colUser: '用户',
      topUsers: '消費排行',
      noData: '暫無數據',
      days: '天',
      weeks: '周',
      months: '月',
      searchOrders: '搜索訂單...',
      allStatuses: '全部狀態',
      allPaymentTypes: '全部支付方式',
      allOrderTypes: '全部訂單類型',
      orderDetail: '訂單詳情',
      orderType: '訂單類型',
      orders: '訂單',
      balanceOrder: '餘額充值',
      subscriptionOrder: '訂閲',
      paidAt: '支付時間',
      completedAt: '完成時間',
      expiresAt: '過期時間',
      feeRate: '手續費率',
      refund: '退款',
      refundOrder: '退款訂單',
      refundAmount: '退款金額',
      maxRefundable: '最大可退金額',
      refundReason: '退款原因',
      refundReasonPlaceholder: '請輸入退款原因',
      confirmRefund: '確認退款',
      refundSuccess: '退款成功',
      refundPending: '退款處理中，待網關確認',
      queryRefundStatus: '查詢退款狀態',
      refundInfo: '退款信息',
      refundEnabled: '允許退款',
      allowUserRefund: '允許用户退款',
      alreadyRefunded: '已退款',
      deductBalance: '扣除餘額',
      deductBalanceHint: '從用户餘額中扣回充值金額',
      userBalance: '用户餘額',
      orderAmount: '訂單金額',
      insufficientBalance: '餘額不足，將扣至 $0',
      noDeduction: '將不扣除用户餘額',
      forceRefund: '強制退款（忽略餘額檢查）',
      orderCancelled: '訂單已取消',
      retry: '重試',
      retrySuccess: '重試成功',
      approveRefund: '批准退款',
      retryRefund: '重試退款',
      refundRequestInfo: '退款申請信息',
      refundRequestedAt: '申請時間',
      refundRequestedBy: '申請人',
      refundRequestReason: '申請原因',
      auditLogs: '操作日誌',
      operator: '操作人',
      channelName: '渠道名稱',
      channelDescription: '渠道描述',
      createChannel: '創建渠道',
      editChannel: '編輯渠道',
      deleteChannel: '刪除渠道',
      deleteChannelConfirm: '確定要刪除此渠道嗎？',
      planName: '套餐名稱',
      planDescription: '套餐描述',
      createPlan: '創建套餐',
      editPlan: '編輯套餐',
      deletePlan: '刪除套餐',
      deletePlanConfirm: '確定要刪除此套餐嗎？',
      originalPrice: '原價',
      price: '價格',
      currency: '幣種標註',
      currencyPlaceholder: '如 USD / NZD / CNY',
      currencyHint: '僅用於價格展示的 ISO 三字母幣種碼，留空不展示，不影響實際扣款',
      subscriptionCnyPayPreview: 'CNY 通道實扣預覽：{amount}',
      subscriptionCnyPayPreviewWithFee: '（含 {feeRate}% 手續費：{total}）',
      validity: '有效期',
      validityUnit: '有效期單位',
      sortOrder: '排序',
      forSale: '上架狀態',
      onSale: '上架',
      offSale: '下架',
      group: '分組',
      groupId: '分組 ID',
      features: '功能特性',
      featuresHint: '每行一個特性',
      featuresPlaceholder: '輸入套餐特性...',
      providerManagement: '服務商管理',
      providerManagementDesc: '管理支付服務商實例',
      createProvider: '創建服務商',
      editProvider: '編輯服務商',
      deleteProvider: '刪除服務商',
      deleteProviderConfirm: '確定要刪除此服務商嗎？',
      providerName: '服務商名稱',
      providerKey: '服務商標識',
      selectProviderKey: '選擇服務商標識',
      providerConfig: '服務商配置',
      noProviders: '暫無服務商',
      noProvidersHint: '創建一個服務商實例以開始接受支付',
      supportedTypes: '支持的支付方式',
      supportedTypesHint: '選擇此服務商支持的支付方式',
      rateMultiplier: '費率倍數',
      dashboardTitle: '支付概覽',
      dashboardDesc: '充值訂單統計與分析',
      daySuffix: '天',
      paymentConfigTitle: '支付配置',
      paymentConfigDesc: '管理支付服務商與相關設置',
      plansPageTitle: '訂閲套餐管理',
      plansPageDesc: '管理訂閲套餐配置',
      tabPlanConfig: '套餐配置',
      tabUserSubs: '用户訂閲',
      selectGroup: '請選擇分組',
      groupRequired: '請選擇訂閲分組',
      priceRequired: '價格必須大於 0',
      validityRequired: '有效期必須大於 0',
      groupMissing: '缺失',
      groupInfo: '分組信息',
      platform: '平台',
      rateMultiplierLabel: '倍率',
      dailyLimit: '日限額',
      weeklyLimit: '周限額',
      monthlyLimit: '月限額',
      unlimited: '無限制',
      searchUserSubs: '搜索用户訂閲...',
      daily: '日',
      weekly: '周',
      monthly: '月',
      subsStatus: {
        active: '生效中',
        expired: '已過期',
        revoked: '已撤銷',
      },
    },
  },

}
