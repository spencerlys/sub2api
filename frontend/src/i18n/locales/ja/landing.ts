export default {
  batchImageGuide: {
    title: '画像の一括生成',
    description: '複数のプロンプトを1つのジョブで送信し、完了後に生成された画像をダウンロードできます'
  },
  // Home Page
  home: {
    viewOnGithub: 'GitHub で見る',
    viewDocs: 'ドキュメントを見る',
    docs: 'ドキュメント',
    switchToLight: 'ライトモードに切り替え',
    switchToDark: 'ダークモードに切り替え',
    dashboard: 'ダッシュボード',
    login: 'ログイン',
    getStarted: '今すぐ始める',
    goToDashboard: 'ダッシュボードへ',
    // User-focused value proposition
    heroSubtitle: '1つのキーで、すべての AI モデルを',
    heroDescription: '複数のサブスクリプションを管理する必要はありません。1つの APIキーで Claude、GPT、Gemini などにアクセスできます',
    tags: {
      subscriptionToApi: 'サブスクリプションを API に',
      stickySession: 'セッション維持',
      realtimeBilling: '従量課金'
    },
    // Pain points section
    painPoints: {
      title: 'こんなお悩みはありませんか？',
      items: {
        expensive: {
          title: '高額なサブスクリプション費用',
          desc: '複数の AI サブスクリプションの費用が毎月かさんでいく'
        },
        complex: {
          title: 'アカウントの乱立',
          desc: '複数のプラットフォームに散らばったアカウントと APIキーの管理が大変'
        },
        unstable: {
          title: 'サービスの中断',
          desc: '単一アカウントがレート制限に達し、作業が止まってしまう'
        },
        noControl: {
          title: '使用量を管理できない',
          desc: "費用の内訳が把握できず、チームメンバーの使用量も制限できない"
        }
      }
    },
    // Solutions section
    solutions: {
      title: 'これらの課題を解決します',
      subtitle: 'シンプルな3ステップで、ストレスのない AI 利用を'
    },
    features: {
      unifiedGateway: 'ワンクリックでアクセス',
      unifiedGatewayDesc: '1つの APIキーで接続済みのすべての AI モデルを呼び出せます。個別の申し込みは不要です。',
      multiAccount: '常に安定',
      multiAccountDesc: '複数の上流アカウント間でのスマートルーティングと自動フェイルオーバーで、エラーとは無縁です。',
      balanceQuota: '使った分だけお支払い',
      balanceQuotaDesc: 'クォータ制限付きの従量課金。チームの消費状況をすべて可視化します。'
    },
    // Comparison section
    comparison: {
      title: '選ばれる理由',
      headers: {
        feature: '比較項目',
        official: '公式サブスクリプション',
        us: '当プラットフォーム'
      },
      items: {
        pricing: {
          feature: '料金',
          official: '月額固定、使わなくても支払いが発生',
          us: '使った分だけお支払い'
        },
        models: {
          feature: 'モデルの選択',
          official: '単一プロバイダーのみ',
          us: 'モデルを自由に切り替え'
        },
        management: {
          feature: 'アカウント管理',
          official: 'サービスごとに個別管理',
          us: '統一キー、1つのダッシュボード'
        },
        stability: {
          feature: '安定性',
          official: '単一アカウントのレート制限',
          us: 'マルチアカウントプール、自動フェイルオーバー'
        },
        control: {
          feature: '使用量の管理',
          official: '非対応',
          us: 'クォータと詳細な分析'
        }
      }
    },
    providers: {
      title: '対応 AI モデル',
      description: '1つの API で、多彩な選択肢',
      supported: '対応済み',
      soon: '近日対応',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: 'その他'
    },
    // CTA section
    cta: {
      title: 'さっそく始めませんか？',
      description: '今すぐ新規登録して無料トライアルクレジットを受け取り、シームレスな AI アクセスをお試しください',
      button: '無料で新規登録'
    },
    footer: {
      allRightsReserved: 'All rights reserved.'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'APIキーの使用量',
    subtitle: 'APIキーを入力すると、リアルタイムの利用額と使用状況を確認できます',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: '照会',
    querying: '照会中...',
    privacyNote: 'キーはブラウザ内でローカルに処理され、保存されることはありません',
    dateRange: '期間：',
    dateRangeToday: '今日',
    dateRange7d: '7日間',
    dateRange30d: '30日間',
    dateRange90d: '90日間',
    dateRangeCustom: 'カスタム',
    apply: '適用',
    used: '使用済み',
    detailInfo: '詳細情報',
    tokenStats: 'トークン統計',
    dailyDetail: '日別の詳細',
    modelStats: 'モデル別使用統計',
    // Table headers
    date: '日付',
    model: 'モデル',
    requests: 'リクエスト数',
    inputTokens: '入力トークン',
    outputTokens: '出力トークン',
    cacheCreationTokens: 'キャッシュ作成',
    cacheReadTokens: 'キャッシュ読み取り',
    cacheWriteTokens: 'キャッシュ書き込み',
    totalTokens: '合計トークン',
    cost: '費用',
    // Status
    quotaMode: 'キークォータモード',
    walletBalance: 'ウォレット残高',
    // Ring card titles
    totalQuota: '合計クォータ',
    limit5h: '5時間制限',
    limitDaily: '日次制限',
    limit7d: '7日間制限',
    limitWeekly: '週次制限',
    limitMonthly: '月次制限',
    // Detail rows
    remainingQuota: '残りクォータ',
    expiresAt: '有効期限',
    todayExpires: '（本日期限切れ）',
    daysLeft: '（残り {days} 日）',
    usedQuota: '使用済みクォータ',
    resetNow: 'まもなくリセット',
    subscriptionType: 'サブスクリプション種別',
    billingType: '課金タイプ',
    subscriptionExpires: 'サブスクリプション有効期限',
    // Usage stat cells
    todayRequests: '本日のリクエスト',
    todayInputTokens: '本日の入力',
    todayOutputTokens: '本日の出力',
    todayTokens: '本日のトークン',
    todayCacheCreation: '本日のキャッシュ作成',
    todayCacheRead: '本日のキャッシュ読み取り',
    todayCost: '本日の費用',
    rpmTpm: 'RPM / TPM',
    totalRequests: '合計リクエスト',
    totalInputTokens: '合計入力',
    totalOutputTokens: '合計出力',
    totalTokensLabel: '合計トークン',
    totalCacheCreation: '合計キャッシュ作成',
    totalCacheRead: '合計キャッシュ読み取り',
    totalCost: '合計費用',
    avgDuration: '平均所要時間',
    // Messages
    enterApiKey: 'APIキーを入力してください',
    querySuccess: '照会に成功しました',
    queryFailed: '照会に失敗しました',
    queryFailedRetry: '照会に失敗しました。しばらくしてから再度お試しください',
    noDailyUsage: '日別の使用量データがありません',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API セットアップ',
    description: 'Sub2API インスタンスを設定します',
    database: {
      title: 'データベース設定',
      description: 'PostgreSQL データベースに接続します',
      host: 'ホスト',
      port: 'ポート',
      username: 'ユーザー名',
      password: 'パスワード',
      databaseName: 'データベース名',
      sslMode: 'SSL モード',
      passwordPlaceholder: 'パスワード',
      ssl: {
        disable: '無効',
        require: '必須',
        verifyCa: 'CA を検証',
        verifyFull: '完全検証'
      }
    },
    redis: {
      title: 'Redis 設定',
      description: 'Redis サーバーに接続します',
      host: 'ホスト',
      port: 'ポート',
      username: 'ユーザー名（任意）',
      password: 'パスワード（任意）',
      database: 'データベース',
      usernamePlaceholder: '空欄の場合はデフォルトユーザー',
      passwordPlaceholder: 'パスワード',
      enableTls: 'TLS を有効化',
      enableTlsHint: 'Redis への接続に TLS を使用します（公開 CA 証明書）'
    },
    admin: {
      title: '管理者アカウント',
      description: '管理者アカウントを作成します',
      email: 'メールアドレス',
      password: 'パスワード',
      confirmPassword: 'パスワード（確認）',
      passwordPlaceholder: '8文字以上',
      confirmPasswordPlaceholder: 'パスワードを再入力',
      passwordMismatch: 'パスワードが一致しません'
    },
    ready: {
      title: 'インストールの準備完了',
      description: '設定内容を確認してセットアップを完了してください',
      database: 'データベース',
      redis: 'Redis',
      adminEmail: '管理者メールアドレス'
    },
    status: {
      testing: 'テスト中...',
      success: '接続に成功しました',
      testConnection: '接続テスト',
      installing: 'インストール中...',
      completeInstallation: 'インストールを完了',
      completed: 'インストールが完了しました！',
      redirecting: 'ログインページへ移動しています...',
      restarting: 'サービスを再起動しています。しばらくお待ちください...',
      timeout: 'サービスの再起動に想定より時間がかかっています。ページを手動で再読み込みしてください。'
    }
  },

  // Common
}
