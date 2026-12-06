export default {
  accountTiers: {
    title: '套餐档位调优',
    description: '管理员专属：一键配置或微调账号调度与防风控参数。每个服务商（Anthropic、Antigravity、OpenAI、Gemini、Grok、其他 API）都有独立的档位与保存值',
    adminOnlyBadge: '仅管理员可操作',
    presetSectionTitle: '1. 选择或微调档位模板',
    presetSectionHint: '先选择服务商，再点击档位卡片载入参数。微调与恢复默认只影响当前服务商；保存后仅存于本浏览器。',
    saveCustomTemplate: '保存当前档位模板',
    resetDefaults: '恢复推荐默认值',
    templateSaved: '已保存档位模板参数',
    templateReset: '已恢复 {provider} 的档位推荐默认值',
    applyToSelected: '应用「{preset}」到已选账号 ({count})',
    applying: '正在应用...',
    appliedSuccess: '已成功将「{preset}」应用至 {count} 个账号',
    appliedPartial: '部分完成：成功 {success} 个，失败 {failed} 个',
    applyFailed: '应用档位失败',
    loadFailed: '加载账号列表失败',
    searchPlaceholder: '搜索账号名称、ID 或备注...',
    allPlatforms: '全部平台',
    allPlatformsInProvider: '该服务商下全部平台',
    allStatuses: '全部状态',
    statusActive: '仅正常 (Active)',
    statusSchedulable: '仅可调度',
    statusError: '仅异常 (Error)',
    selectedCount: '已选 {count} 个账号',
    clearSelection: '清空选择',
    fields: {
      priority: '优先级 (Priority)',
      priorityHint: '越小越先调度：主力设为 1，小号/按量溢出设为 2–3',
      concurrency: '最大并发 (Concurrency)',
      concurrencyHint: '同时建立的上游连接槽位数',
      loadFactor: '负载因子 (Load Factor)',
      loadFactorHint: '负载率分母，用于吸收突发粘性流量',
      tlsFingerprint: 'TLS 指纹模拟',
      tlsFingerprintHint: '模拟 Claude Code（Node.js）的 TLS 握手；AWS Bedrock 与 Antigravity 不使用',
      tlsLockedOff: '始终关闭',
      tlsLockedOffHint: 'Antigravity 客户端不是 Node.js，套用 Claude Code 指纹会与其 User-Agent 不符；后端对 Antigravity 忽略此开关。',
      anthropicSection: 'Anthropic OAuth / SetupToken 专属风控与配额参数（其他平台自动忽略）',
      maxSessions: '最大活跃会话数',
      idleTimeout: '会话空闲释放 (分钟)',
      baseRpm: '基础 RPM 上限',
      stickyBuffer: '粘性会话 RPM 缓冲',
      windowCostLimit: '5h 窗口费用上限 ($)',
      windowCostLimitHint: '0 表示不限额',
      windowCostReserve: '5h 粘性预留 ($)'
    },
    presets: {
      warmup: {
        name: 'Warmup 新号预热',
        tag: '首 48h 养号',
        summary: '新注册/刚开订阅的大号前 24–48h 温和放量，避免零历史瞬间拉满触发审查'
      },
      pro: {
        name: 'Pro (1x)',
        tag: '基础个人订阅',
        summary: '适用 Claude Pro、ChatGPT Plus、Gemini AI Pro 等 1x 小号安全低并发防 429'
      },
      max5: {
        name: 'Max 5x',
        tag: '中额主力',
        summary: '适用 Claude Max 5x 及中等额度 Coding 套餐，兼顾多子代理并发与周额度续航'
      },
      max20: {
        name: 'Max 20x',
        tag: '大额主力默认',
        summary: '适用 Claude Max 20x、高配 Coding / Go 套餐，高吞吐满血稳态标准'
      },
      ultra5: {
        name: 'Ultra 5x',
        tag: '中额 Ultra',
        summary: '适用中等配额 OpenAI / Gemini OAuth 订阅池均衡分摊'
      },
      ultra20: {
        name: 'Ultra 20x',
        tag: '旗舰 Ultra 默认',
        summary: '适用 OpenAI Pro/Ultra 20x、Gemini（Google AI Ultra）OAuth 满血主力标准'
      },
      ag_pro: {
        name: 'Google AI Pro',
        tag: 'Antigravity · 轻量',
        summary: '单并发、优先级 2，适合 Google AI Pro 的 Antigravity 账号或作为溢出号'
      },
      ag_ultra: {
        name: 'Google AI Ultra',
        tag: 'Antigravity · 上限',
        summary: '最多 2 并发。Antigravity 账号是单个 Google 个人登录，用量应接近一个人在 IDE 中使用'
      },
      grok_oauth: {
        name: 'Grok OAuth',
        tag: '单路防串流',
        summary: '适用 SuperGrok / Ultra 网页 SSO 订阅，严格单并发避免 xAI 会话流冲突'
      },
      tier2_api: {
        name: 'Tier-2 商用 API',
        tag: '二层弹性溢出',
        summary: '适用全平台按量 API Key / Bedrock / Vertex，P2 自动兜底削峰吸收突发流量'
      },
      custom: {
        name: '自定义参数',
        tag: 'Custom',
        summary: '当前参数未完全匹配预设档位'
      }
    },
    providers: {
      anthropic: 'Anthropic',
      antigravity: 'Antigravity',
      openai: 'OpenAI',
      gemini: 'Gemini',
      grok: 'Grok',
      other: '其他 API'
    },
    providerHints: {
      anthropic: 'Claude Pro / Max 订阅、Setup Token、API Key 与 Bedrock。会话数、RPM、5h 费用控制仅对 OAuth / Setup Token 生效。',
      antigravity: '与 Anthropic 隔离：低并发、不使用 TLS 指纹。新 Antigravity 账号从「新号预热」起步，稳定数天后再上调。',
      openai: 'ChatGPT Plus / Pro OAuth 与 OpenAI API Key。',
      gemini: 'Gemini CLI OAuth（Google AI Pro / Ultra）、AI Studio 与 Vertex Key。',
      grok: 'SuperGrok / Ultra SSO 与 xAI API Key。',
      other: 'Kimi、智谱、DeepSeek、OpenCode 等 API Key 服务商。'
    },
    columns: {
      account: '账号',
      currentTier: '当前识别档位',
      scheduling: '优先级 / 并发 / 负载因子',
      rateControl: '会话 / RPM / 5h 限额',
      antiBan: '防风控状态',
      quickApply: '一键切换档位'
    },
    badges: {
      schedulable: '调度中',
      paused: '已停调',
      unlimited: '不限',
      sessionsUnit: '{n} 会话',
      rpmUnit: '{rpm} RPM (+{buf})',
      tlsOn: 'TLS 指纹',
      maskOn: '会话伪装',
      applyCurrent: '套用上方档位'
    },
    emptyTitle: '暂无匹配账号',
    emptyDescription: '请尝试切换平台或清空搜索筛选条件'
  }
}
