export default {

  // Subscription Progress (Header component)
  subscriptionProgress: {
    title: 'マイサブスクリプション',
    viewDetails: 'サブスクリプションの詳細を見る',
    activeCount: '有効なサブスクリプション {count} 件',
    daily: '日次',
    weekly: '週次',
    monthly: '月次',
    daysRemaining: '残り {days} 日',
    expired: '期限切れ',
    expiresToday: '本日期限切れ',
    expiresTomorrow: '明日期限切れ',
    viewAll: 'すべてのサブスクリプションを見る',
    noSubscriptions: '有効なサブスクリプションはありません',
    unlimited: '無制限'
  },

  // Version Badge
  version: {
    currentVersion: '現在のバージョン',
    latestVersion: '最新バージョン',
    upToDate: "最新バージョンを使用しています。",
    updateAvailable: '新しいバージョンがあります！',
    releaseNotes: 'リリースノート',
    noReleaseNotes: 'リリースノートはありません',
    viewUpdate: '更新内容を見る',
    viewRelease: 'リリースを見る',
    viewChangelog: '変更履歴を見る',
    refresh: '更新',
    sourceMode: 'ソースビルド',
    sourceModeHint: 'ソースビルドです。更新には git pull を使用してください',
    updateNow: '今すぐ更新',
    updating: '更新中...',
    updateComplete: '更新が完了しました',
    updateFailed: '更新に失敗しました',
    restartRequired: '更新を適用するにはサービスを再起動してください',
    restartNow: '今すぐ再起動',
    restarting: '再起動中...',
    retry: '再試行',
    rollback: 'バージョンのロールバック',
    rollbackSelectVersion: 'ロールバック先のバージョンを選択してください（直近3バージョン）',
    rollbackConfirm: '{version} にロールバック',
    rollbackWarning:
      'ロールバックすると、選択したバージョンをダウンロードして現在のバイナリを置き換えます。その後、サービスの再起動が必要です。',
    rollingBack: 'ロールバック中...',
    rollbackComplete: 'ロールバックが完了しました',
    rollbackFailed: 'ロールバックに失敗しました',
    manualRollbackCommand: '手動ロールバック',
    copyCommand: 'コピー',
    copied: 'コピーしました',
    noRollbackVersions: 'ロールバック可能なバージョンはありません',
    loadVersionsFailed: 'バージョンの読み込みに失敗しました',
    rollbackSourceHint: 'ソースビルドではオンラインロールバックを利用できません',
    deployScript: 'スクリプト',
    deployDocker: 'Docker',
    dockerEditCompose: 'docker-compose.yml のイメージタグを編集します',
    dockerRecreate: 'コンテナを再作成します'
  },

  // Recharge / Subscription Page
  purchase: {
    title: 'チャージ / サブスクリプション',
    description: '埋め込みページから残高のチャージやサブスクリプションの購入ができます',
    rechargeDescription: '埋め込みページから残高をチャージできます',
    subscriptionDescription: '埋め込みページからサブスクリプションを購入できます',
    openInNewTab: '新しいタブで開く',
    notEnabledTitle: '機能が有効になっていません',
    notEnabledDesc: '管理者がチャージ/サブスクリプションの入口を有効にしていません。管理者にお問い合わせください。',
    notConfiguredTitle: 'チャージ / サブスクリプションの URL が設定されていません',
    notConfiguredDesc:
      '管理者は入口を有効にしていますが、チャージ/サブスクリプションの URL を設定していません。管理者にお問い合わせください。'
  },

  // Custom Page (iframe embed)
  customPage: {
    title: 'カスタムページ',
    openInNewTab: '新しいタブで開く',
    notFoundTitle: 'ページが見つかりません',
    notFoundDesc: 'このカスタムページは存在しないか、削除されました。',
    notConfiguredTitle: 'ページの URL が設定されていません',
    notConfiguredDesc: 'このカスタムページの URL が正しく設定されていません。',
    tableOfContents: '目次',
    copyCode: 'コピー',
    copiedCode: 'コピーしました',
    copyCodeFailed: '失敗しました'
  },

  // Announcements Page
  announcements: {
    title: 'お知らせ',
    description: 'システムからのお知らせを確認します',
    unreadOnly: '未読のみ表示',
    markRead: '既読にする',
    markAllRead: 'すべて既読にする',
    viewAll: 'すべてのお知らせを見る',
    markedAsRead: '既読にしました',
    allMarkedAsRead: 'すべてのお知らせを既読にしました',
    newCount: '新しいお知らせ {count} 件 | 新しいお知らせ {count} 件',
    readAt: '既読日時',
    read: '既読',
    unread: '未読',
    startsAt: '開始日時',
    endsAt: '終了日時',
    empty: 'お知らせはありません',
    emptyUnread: '未読のお知らせはありません',
    total: '件のお知らせ',
    emptyDescription: '現在、システムからのお知らせはありません',
    readStatus: 'このお知らせは既読です',
    markReadHint: '「既読にする」をクリックすると、このお知らせを既読にできます'
  },

  // User Subscriptions Page
  userSubscriptions: {
    title: 'マイサブスクリプション',
    description: 'サブスクリプションプランと使用量を確認します',
    noActiveSubscriptions: '有効なサブスクリプションはありません',
    noActiveSubscriptionsDesc:
      "有効なサブスクリプションがありません。ご利用には管理者にお問い合わせください。",
    failedToLoad: 'サブスクリプションの読み込みに失敗しました',
    status: {
      active: '有効',
      expired: '期限切れ',
      revoked: '取り消し済み'
    },
    usage: '使用量',
    expires: '有効期限',
    noExpiration: '無期限',
    unlimited: '無制限',
    unlimitedDesc: 'このサブスクリプションには使用量の制限がありません',
    daily: '日次',
    weekly: '週次',
    monthly: '月次',
    daysRemaining: '残り {days} 日',
    expiresOn: '{date} に期限切れ',
    resetIn: '{time} 後にリセット',
    quotaEndsIn: '{time} 後にクォータ終了',
    windowNotActive: '初回使用待ち',
    usageOf: '{used} / {limit}'
  },

  // Onboarding Tour
  onboarding: {
    restartTour: 'オンボーディングツアーを再開',
    dontShowAgain: "今後表示しない",
    dontShowAgainTitle: 'オンボーディングガイドを完全に閉じる',
    confirmDontShow: "今後オンボーディングガイドを表示しないようにしてもよろしいですか？\n\n右上のユーザーメニューからいつでも再開できます。",
    confirmExit: 'オンボーディングガイドを終了してもよろしいですか？右上のメニューからいつでも再開できます。',
    interactiveHint: 'Enter キーを押すかクリックして続行',
    skipStep: 'スキップ',
    navigation: {
      flipPage: 'ページ送り',
      exit: '終了'
    },
    // Admin tour steps
    admin: {
      welcome: {
        title: '👋 Sub2API へようこそ',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">Sub2API は、AI サービスを簡単に管理・配布できる強力な AI サービスゲートウェイプラットフォームです。</p><p style="margin-bottom: 12px;"><b>🎯 主な機能：</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li>📦 <b>グループ管理</b> - サービスのティア（VIP、無料トライアルなど）を作成</li><li>🔗 <b>アカウントプール</b> - 複数の上流 AI サービスアカウントを接続</li><li>🔑 <b>キーの配布</b> - ユーザーごとに独立した APIキーを生成</li><li>💰 <b>課金管理</b> - 柔軟な倍率とクォータの管理</li></ul><p style="color: #10b981; font-weight: 600;">3分で初期設定を完了しましょう →</p></div>',
        nextBtn: '設定を開始 🚀',
        prevBtn: 'スキップ'
      },
      groupManage: {
        title: '📦 ステップ 1：グループ管理',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>グループとは？</b></p><p style="margin-bottom: 12px;">グループは Sub2API の中核となる概念で、「サービスパッケージ」のようなものです：</p><ul style="margin-left: 20px; margin-bottom: 12px; font-size: 13px;"><li>🎯 各グループには複数の上流アカウントを含められます</li><li>💰 各グループに独立した課金倍率があります</li><li>👥 公開または専用に設定できます</li></ul><p style="margin-top: 12px; padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 例：</b>「VIP プレミアム」（高倍率）と「無料トライアル」（低倍率）のグループを作成できます</p><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 左サイドバーの「グループ管理」をクリック</p></div>'
      },
      createGroup: {
        title: '➕ 新しいグループを作成',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">最初のグループを作成しましょう。</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📝 ヒント：</b>まずはテスト用のグループを作成して、流れに慣れることをおすすめします</p><p style="color: #10b981; font-weight: 600;">👉「グループを作成」ボタンをクリック</p></div>'
      },
      groupName: {
        title: '✏️ 1. グループ名',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">グループにわかりやすい名前を付けてください。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>💡 名前の例：</b><ul style="margin: 8px 0 0 16px;"><li>「テストグループ」- テスト用</li><li>「VIP プレミアム」- 高品質なサービス</li><li>「無料トライアル」- お試し版</li></ul></div><p style="font-size: 13px; color: #6b7280;">入力したら「次へ」をクリック</p></div>',
        nextBtn: '次へ'
      },
      groupPlatform: {
        title: '🤖 2. プラットフォームを選択',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">このグループが対応する AI プラットフォームを選択してください。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 プラットフォームの説明：</b><ul style="margin: 8px 0 0 16px;"><li><b>Anthropic</b> - Claude モデル</li><li><b>OpenAI</b> - GPT モデル</li><li><b>Google</b> - Gemini モデル</li></ul></div><p style="font-size: 13px; color: #6b7280;">1つのグループに設定できるプラットフォームは1つだけです</p></div>',
        nextBtn: '次へ'
      },
      groupMultiplier: {
        title: '💰 3. 料金倍率',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">課金倍率を設定して、ユーザーへの請求額を調整します。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚙️ 課金ルール：</b><ul style="margin: 8px 0 0 16px;"><li><b>1.0</b> - 元の価格（原価）</li><li><b>1.5</b> - ユーザーが $1 消費すると $1.5 を請求</li><li><b>2.0</b> - ユーザーが $1 消費すると $2 を請求</li><li><b>0.8</b> - 補助モード（赤字）</li></ul></div><p style="font-size: 13px; color: #6b7280;">テストグループは 1.0 に設定することをおすすめします</p></div>',
        nextBtn: '次へ'
      },
      groupExclusive: {
        title: '🔒 4. 専用グループ（任意）',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">グループの表示範囲とアクセス権限を設定します。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔐 権限の説明：</b><ul style="margin: 8px 0 0 16px;"><li><b>オフ</b> - 公開グループ。すべてのユーザーに表示されます</li><li><b>オン</b> - 専用グループ。指定したユーザーのみ利用できます</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 活用例：</b>VIP 専用、社内テスト、特別な顧客向け</p></div>',
        nextBtn: '次へ'
      },
      groupSubmit: {
        title: '✅ グループを保存',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">内容を確認し、作成をクリックしてグループを保存してください。</p><p style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ 注意：</b>プラットフォームの種類は作成後に変更できませんが、その他の設定はいつでも編集できます</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>📌 次のステップ：</b>作成後、このグループに上流アカウントを追加します</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉「作成」ボタンをクリック</p></div>'
      },
      accountManage: {
        title: '🔗 ステップ 2：アカウントを追加',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>グループを作成しました 🎉</b></p><p style="margin-bottom: 12px;">次に、上流の AI サービスアカウントを追加して、実際にサービスを提供できるようにします。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔑 アカウントの役割：</b><ul style="margin: 8px 0 0 16px;"><li>上流の AI サービス（Claude、GPT など）に接続します</li><li>1つのグループに複数のアカウントを含められます（負荷分散）</li><li>OAuth と Session Key の両方の方式に対応しています</li></ul></div><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 左サイドバーの「アカウント管理」をクリック</p></div>'
      },
      createAccount: {
        title: '➕ 新しいアカウントを追加',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">ボタンをクリックして、最初の上流アカウントの追加を始めましょう。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 ヒント：</b>OAuth 方式をおすすめします。より安全で、キーを手動で取り出す必要もありません</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉「アカウントを追加」ボタンをクリック</p></div>'
      },
      accountName: {
        title: '✏️ 1. アカウント名',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">アカウントにわかりやすい名前を設定してください。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 名前の例：</b>「Claude メイン」「GPT 予備 1」「テストアカウント」など</p></div>',
        nextBtn: '次へ'
      },
      accountPlatform: {
        title: '🤖 2. プラットフォームを選択',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">このアカウントのサービス提供元プラットフォームを選択してください。</p><p style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px;"><b>⚠️ 重要：</b>プラットフォームは先ほど作成したグループと一致させる必要があります</p></div>',
        nextBtn: '次へ'
      },
      accountType: {
        title: '🔐 3. 認可方式',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">アカウントの認可方式を選択してください。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>✅ 推奨：OAuth 方式</b><ul style="margin: 8px 0 0 16px;"><li>キーを手動で取り出す必要がありません</li><li>より安全で、自動更新に対応しています</li><li>Claude Code、ChatGPT OAuth で使用できます</li></ul></div><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 Session Key 方式</b><ul style="margin: 8px 0 0 16px;"><li>ブラウザから手動で取り出す必要があります</li><li>定期的な更新が必要な場合があります</li><li>OAuth に対応していないプラットフォーム向けです</li></ul></div></div>',
        nextBtn: '次へ'
      },
      accountPriority: {
        title: '⚖️ 4. 優先度（任意）',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">アカウントの呼び出し優先度を設定します。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📊 優先度のルール：</b><ul style="margin: 8px 0 0 16px;"><li>数値が小さいほど優先度が高くなります</li><li>システムは値の小さいアカウントから使用します</li><li>同じ優先度の場合はランダムに選択されます</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 活用例：</b>メインアカウントは小さい値、予備アカウントは大きい値に設定します</p></div>',
        nextBtn: '次へ'
      },
      accountGroups: {
        title: '🎯 5. グループを割り当て',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>重要なステップです！</b>先ほど作成したグループにアカウントを割り当てます。</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ 重要な注意事項：</b><ul style="margin: 8px 0 0 16px;"><li>少なくとも1つのグループを選択する必要があります</li><li>グループ未割り当てのアカウントは使用できません</li><li>1つのアカウントを複数のグループに割り当てられます</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 ヒント：</b>先ほど作成したテストグループを選択してください</p></div>',
        nextBtn: '次へ'
      },
      accountSubmit: {
        title: '✅ アカウントを保存',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">内容を確認して保存をクリックしてください。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 OAuth の流れ：</b><ul style="margin: 8px 0 0 16px;"><li>保存をクリックすると、サービス提供元のページに移動します</li><li>提供元のページでログインと認可を完了します</li><li>認可に成功すると自動的に戻ります</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>📌 次のステップ：</b>アカウントを追加したら、APIキーを作成します</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉「保存」ボタンをクリック</p></div>'
      },
      keyManage: {
        title: '🔑 ステップ 3：キーを生成',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>おめでとうございます！アカウントの設定が完了しました 🎉</b></p><p style="margin-bottom: 12px;">最後のステップ：APIキーを生成して、サービスが正しく動作するかテストします。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔑 APIキーの役割：</b><ul style="margin: 8px 0 0 16px;"><li>AI サービスを呼び出すための認証情報です</li><li>各キーは1つのグループに紐づきます</li><li>クォータと有効期限を設定できます</li><li>キーごとに使用統計を確認できます</li></ul></div><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 左サイドバーの「APIキー」をクリック</p></div>'
      },
      createKey: {
        title: '➕ キーを作成',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">ボタンをクリックして、最初の APIキーを作成しましょう。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 ヒント：</b>キーは一度しか表示されないため、作成後すぐにコピーして保管してください</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉「キーを作成」ボタンをクリック</p></div>'
      },
      keyName: {
        title: '✏️ 1. キー名',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">管理しやすい名前をキーに設定してください。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 名前の例：</b>「テストキー」「本番用」「モバイル」など</p></div>',
        nextBtn: '次へ'
      },
      keyGroup: {
        title: '🎯 2. グループを選択',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">先ほど設定したグループを選択してください。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 グループで決まること：</b><ul style="margin: 8px 0 0 16px;"><li>このキーが使用できるアカウント</li><li>適用される課金倍率</li><li>専用キーかどうか</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 ヒント：</b>先ほど作成したテストグループを選択してください</p></div>',
        nextBtn: '次へ'
      },
      keySubmit: {
        title: '🎉 生成してコピー',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">作成をクリックすると、システムが完全な APIキーを生成します。</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ 重要な注意事項：</b><ul style="margin: 8px 0 0 16px;"><li>キーは一度しか表示されません。すぐにコピーしてください</li><li>紛失した場合は再生成が必要です</li><li>安全に保管し、他人と共有しないでください</li></ul></div><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🚀 次のステップ：</b><ul style="margin: 8px 0 0 16px;"><li>生成された sk-xxx キーをコピーします</li><li>OpenAI 互換の任意のクライアントで使用します</li><li>AI サービスを体験しましょう！</li></ul></div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉「作成」ボタンをクリック</p></div>'
      }
    },
    // AI account owner tour steps
    owner: {
      welcome: {
        title: 'ようこそ、AI アカウント所有者の方',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">アカウント所有者として、ご自身の Claude アカウントをこのゲートウェイに持ち込み、自分で管理できます。</p><p style="margin-bottom: 12px;"><b>できること：</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li><b>プロキシ</b> - 各アカウントに専用のプロキシを割り当て</li><li><b>グループ</b> - 自分のグループでアカウントを整理</li><li><b>アカウント</b> - Claude アカウントを追加して認可</li><li><b>使用量</b> - アカウントごとの使用量と課金を確認</li></ul><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>表示範囲：</b>表示されるのはご自身のアカウント、プロキシ、グループとその使用量のみです。他のユーザー、その APIキー、他の所有者のリソースは表示されません。</div><p style="color: #10b981; font-weight: 600;">プロキシ、グループ、アカウントの順に設定しましょう →</p></div>',
        nextBtn: '開始'
      },
      proxyManage: {
        title: 'ステップ 1：プロキシ',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">各アカウントはそれぞれ専用のプロキシ経由で上流に接続する必要があります。まずは最初のアカウント用のプロキシを追加しましょう。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>ヒント：</b>アカウントごとに1つのプロキシを使うことで、アカウント同士を分離できます。</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 左サイドバーの「プロキシ」をクリック</p></div>'
      },
      createProxy: {
        title: 'プロキシを作成',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">最初のアカウントで使用するプロキシを追加します。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→「プロキシを作成」をクリック</p></div>'
      },
      proxyName: {
        title: '1. プロキシ名',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">どのアカウント用のプロキシかがわかる名前を付けてください。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>例：</b>「claude-main-proxy」</div><p style="font-size: 13px; color: #6b7280;">入力したら「次へ」をクリック</p></div>',
        nextBtn: '次へ'
      },
      proxyProtocol: {
        title: '2. プロトコル',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">プロキシが使用するプロトコルを選択してください。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推奨：</b><ul style="margin: 8px 0 0 16px;"><li><b>SOCKS5H（リモート DNS）</b> - ドメイン名をプロキシ側で解決します</li><li><b>HTTP</b> - 幅広く対応しています</li></ul></div></div>',
        nextBtn: '次へ'
      },
      proxyAddress: {
        title: '3. ホストとポート',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">プロキシサーバーのアドレスとポートを入力してください。プロキシに認証が必要な場合は、下の「ユーザー名（任意）」と「パスワード（任意）」を入力してください。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>パブリックアドレスのみ：</b>プライベート、ループバック、リンクローカル、または名前解決できないホストは拒否されます。</div></div>',
        nextBtn: '次へ'
      },
      proxyFallback: {
        title: '4. 期限切れ時のフォールバック',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">このプロキシが「有効期限」を過ぎた後、このプロキシを使うアカウントをどうするかを選択します。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推奨：</b><ul style="margin: 8px 0 0 16px;"><li><b>フォールバックなし</b> - アカウントはこのプロキシのまま。期限内に更新してください</li><li><b>予備プロキシ</b> - アカウントはご自身の別のプロキシに切り替わります</li></ul></div><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>「直接接続」は使用しないでください：</b>アカウントがプロキシを介さずに上流に接続することになります。アカウントは常にプロキシを経由する必要があります。</div></div>',
        nextBtn: '次へ'
      },
      proxySubmit: {
        title: 'プロキシを保存',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">内容を確認してプロキシを作成してください。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>次へ：</b>プロキシを作成したら、グループを作成します。</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→「作成」をクリック</p></div>'
      },
      groupManage: {
        title: 'ステップ 2：グループ',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>プロキシを作成しました。</b>次に、アカウントをまとめるグループを作成します。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>所有者グループについて：</b><ul style="margin: 8px 0 0 16px;"><li>グループに送信されたリクエストは、そのグループ内のアカウントで処理されます</li><li>ご自身のグループは常に専用グループです</li><li>どのユーザーがグループを使用できるかは管理者が決定します</li></ul></div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 左サイドバーの「グループ」をクリック</p></div>'
      },
      createGroup: {
        title: 'グループを作成',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">アカウントが所属するグループを作成します。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→「グループを作成」をクリック</p></div>'
      },
      groupName: {
        title: '1. グループ名',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">グループにわかりやすい名前を付けてください。</p><p style="font-size: 13px; color: #6b7280;">入力したら「次へ」をクリック</p></div>',
        nextBtn: '次へ'
      },
      groupPlatform: {
        title: '2. プラットフォーム',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Claude アカウントの場合は <b>Anthropic</b> を選択してください。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>注意：</b>グループ作成後はプラットフォームを変更できません。</div></div>',
        nextBtn: '次へ'
      },
      groupSubmit: {
        title: 'グループを保存',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">グループを作成します。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>専用グループ：</b>管理者が割り当てたユーザーのみが使用できます。アカウントの準備ができたら、管理者にユーザーの割り当てを依頼してください。</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→「作成」をクリック</p></div>'
      },
      accountManage: {
        title: 'ステップ 3：アカウント',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>グループを作成しました。</b>次に、先ほど作成したプロキシとグループを使って Claude アカウントを追加します。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 左サイドバーの「アカウント」をクリック</p></div>'
      },
      createAccount: {
        title: 'アカウントを追加',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">最初の Claude アカウントの追加を始めましょう。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→「アカウントを作成」をクリック</p></div>'
      },
      accountName: {
        title: '1. アカウント名',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">わかりやすい名前を設定してください（例：プロキシ名に合わせる）。</p><p style="font-size: 13px; color: #6b7280;">入力したら「次へ」をクリック</p></div>',
        nextBtn: '次へ'
      },
      accountPlatform: {
        title: '2. プラットフォーム',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Anthropic</b> を選択してください。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>注意：</b>プラットフォームはグループと一致させる必要があります。</div></div>',
        nextBtn: '次へ'
      },
      accountType: {
        title: '3. アカウントの種類',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Claude のサブスクリプションアカウントの場合は <b>Claude Code</b>（OAuth / Setup Token）を選択してください。</p></div>',
        nextBtn: '次へ'
      },
      accountAddMethod: {
        title: '4. 追加方法',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>OAuth</b> を選択したままにしてください。ダイアログの次のステップでアカウントを認可します。</p></div>',
        nextBtn: '次へ'
      },
      accountWarmup: {
        title: '5. ウォームアップリクエストの遮断',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">タイトル生成などのウォームアップリクエストには、上流のクォータを使わずに模擬レスポンスを返します。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推奨：</b>オンにしてください。</div></div>',
        nextBtn: '次へ'
      },
      accountTlsFingerprint: {
        title: '6. TLS フィンガープリントの模倣',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">上流への接続で、クライアントと同様の TLS フィンガープリントを提示します。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推奨：</b>オンにして、デフォルトのプロファイルのままにしてください。</div></div>',
        nextBtn: '次へ'
      },
      accountCustomBaseUrl: {
        title: '7. カスタムリレー URL',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">このアカウントのリクエストを、公式の上流ではなく別のリレーに送信します。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>オフのままにしてください：</b>リクエストはプロキシ経由で公式の上流に送信する必要があります。</div></div>',
        nextBtn: '次へ'
      },
      accountProxy: {
        title: '8. プロキシ（必須）',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">このアカウント用に作成したプロキシを選択してください。</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>重要：</b>「プロキシなし」のままにしないでください。すべてのアカウントは専用のプロキシを経由する必要があります。</div></div>',
        nextBtn: '次へ'
      },
      accountConcurrency: {
        title: '9. 同時実行数',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">このアカウントが同時に処理できるリクエストの最大数です。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>推奨：</b>アカウントあたり 3〜5。</div></div>',
        nextBtn: '次へ'
      },
      accountPriority: {
        title: '10. 優先度',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">値の小さいアカウントから優先的に使用されます。</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>ヒント：</b>同じプール内のアカウントをすべて同じ値にすると、負荷が均等に分散されます。</div></div>',
        nextBtn: '次へ'
      },
      accountGroups: {
        title: '11. グループ',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">アカウントがリクエストを処理できるよう、<b>ご自身のグループ</b>を選択してください。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>注意：</b>どのグループにも属していないアカウントは使用されません。</div></div>',
        nextBtn: '次へ'
      },
      accountSubmit: {
        title: '認可に進む',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">設定を確認して認可に進んでください。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→「次へ」をクリック</p></div>'
      },
      accountAuthorize: {
        title: 'アカウントを認可',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 10px;">ダイアログで「認可 URL を生成」→ ログイン → コードを貼り付け →「認可を完了」の順に操作します。</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 10px;">このアカウントと<b>同じプロキシ</b>を使うブラウザで認可 URL を開いてください。ログインとリクエスト処理が同じアドレスから行われるようになります。</div><p style="font-size: 13px; color: #6b7280;">アカウントが作成されるとツアーが続行します。</p></div>'
      },
      accountTest: {
        title: '接続をテスト',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">アカウントが一覧に追加されました。トラフィックを処理する前に、正しく動作するか確認しましょう。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>方法：</b>アカウントの行で「その他」をクリックし、「接続テスト」を選択します。同じメニューの「統計を見る」で、このアカウントの使用量を確認できます。</div><p style="font-size: 13px; color: #6b7280;">追加のアカウントごとに、プロキシ → アカウントの手順を繰り返してください。</p></div>',
        nextBtn: '次へ'
      },
      usageManage: {
        title: 'ステップ 4：使用量',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">アカウントの使用状況と課金を確認します。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ 左サイドバーの「使用量」をクリック</p></div>'
      },
      usageOverview: {
        title: '使用量の概要',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">選択した期間における<b>ご自身のアカウントのみ</b>の合計です：リクエスト数、トークン、費用、平均所要時間。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>費用：</b>「合計費用」はユーザーへの請求額で、オレンジ色の「費用」はご自身のアカウントに課金される額です。</div></div>',
        nextBtn: '次へ'
      },
      usageBilling: {
        title: 'リクエストごとの課金',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">各行は、ご自身のいずれかのアカウントで処理された1件のリクエストです。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>費用列の情報アイコンにカーソルを合わせると：</b><ul style="margin: 8px 0 0 16px;"><li><b>ユーザー課金額</b> - ユーザーに請求された額</li><li><b>アカウント課金額</b> - ご自身のアカウントに課金される額（アカウント倍率は管理者が設定）</li></ul></div><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>アカウント別：</b>ここでアカウントで絞り込むか、アカウントページで「その他」→「統計を見る」を使用してください。</div></div>',
        nextBtn: '次へ'
      },
      finish: {
        title: '設定完了',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">プロキシ、グループ、アカウントの設定が完了しました。</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>このユーザーメニューでは：</b><ul style="margin: 8px 0 0 16px;"><li><b>オンボーディングツアーを再開</b> - このツアーをもう一度実行</li><li><b>運営者ガイド</b> - 管理者が用意している場合は、詳細な所有者向けガイド</li></ul></div></div>',
        nextBtn: '完了'
      }
    },
    // User tour steps
    user: {
      welcome: {
        title: '👋 Sub2API へようこそ',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">こんにちは！Sub2API AI サービスプラットフォームへようこそ。</p><p style="margin-bottom: 12px;"><b>🎯 クイックスタート：</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li>🔑 APIキーを作成</li><li>📋 キーをアプリケーションにコピー</li><li>🚀 AI サービスの利用を開始</li></ul><p style="color: #10b981; font-weight: 600;">わずか1分です。さっそく始めましょう →</p></div>',
        nextBtn: '開始 🚀',
        prevBtn: 'スキップ'
      },
      keyManage: {
        title: '🔑 APIキーの管理',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">ここですべての API アクセスキーを管理します。</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 APIキーとは？</b><br/>APIキーは AI サービスにアクセスするための認証情報です。アプリケーションが AI の機能を呼び出せるようにする「鍵」のようなものです。</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 クリックしてキーのページへ移動</p></div>'
      },
      createKey: {
        title: '➕ 新しいキーを作成',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">ボタンをクリックして、最初の APIキーを作成しましょう。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 ヒント：</b>キーは作成後に一度しか表示されません。必ずコピーして保管してください</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉「キーを作成」をクリック</p></div>'
      },
      keyName: {
        title: '✏️ キー名',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">キーにわかりやすい名前を付けてください。</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 例：</b>「最初のキー」「テスト用」など</p></div>',
        nextBtn: '次へ'
      },
      keyGroup: {
        title: '🎯 グループを選択',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">管理者から割り当てられたサービスグループを選択してください。</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 グループについて：</b><br/>グループによってサービス品質や課金倍率が異なる場合があります。用途に応じて選択してください。</p></div>',
        nextBtn: '次へ'
      },
      keySubmit: {
        title: '🎉 作成を完了',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">クリックして確定し、APIキーを作成します。</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ 重要：</b><ul style="margin: 8px 0 0 16px;"><li>作成後すぐにキー（sk-xxx）をコピーしてください</li><li>キーは一度しか表示されません。紛失した場合は再生成が必要です</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>🚀 使い方：</b><br/>OpenAI 互換の任意のクライアント（ChatBox、OpenCat など）にキーを設定すれば、すぐに使い始められます！</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉「作成」ボタンをクリック</p></div>'
      }
    }
  },

  // Payment System
  payment: {
    title: 'チャージ / サブスクリプション',
    amountLabel: '金額',
    paymentAmount: '支払い金額',
    creditedBalance: '反映される残高',
    rechargeBonus: {
      creditedShort: '{amount} を獲得',
      payShort: '{amount} を支払い',
      amountLabel: 'ボーナス',
      amountLabelWithPercent: 'ボーナス（+{percent}%）',
      discountLabelWithPercent: '割引（{percent}% OFF）',
    },
    quickAmounts: 'クイック金額',
    customAmount: 'カスタム金額',
    enterAmount: '金額を入力',
    paymentMethod: '支払い方法',
    fee: '手数料',
    actualPay: '実際の支払い額',
    createOrder: '支払いを確定',
    methods: {
      easypay: 'EasyPay',
      alipay: 'Alipay',
      wxpay: 'WeChat Pay',
      stripe: 'Stripe',
      airwallex: 'Airwallex',
      shop01: 'Alipay（加盟店ゲートウェイ）',
      card: 'カード',
      link: 'Link',
      alipay_direct: 'Alipay（直接）',
      wxpay_direct: 'WeChat Pay（直接）',
    },
    status: {
      pending: '支払い待ち',
      paid: '支払い済み',
      recharging: 'チャージ中',
      completed: '完了',
      expired: '期限切れ',
      cancelled: 'キャンセル済み',
      failed: '失敗',
      refund_requested: '返金申請中',
      refunding: '返金処理中',
      refund_pending: '返金保留中',
      refunded: '返金済み',
      partially_refunded: '一部返金済み',
      refund_failed: '返金失敗',
    },
    qr: {
      scanToPay: 'スキャンして支払う',
      scanAlipay: 'Alipay QR 決済',
      scanWxpay: 'WeChat QR 決済',
      scanAlipayHint: 'スマートフォンで Alipay を開き、QR コードをスキャンして支払ってください',
      scanWxpayHint: 'スマートフォンで WeChat を開き、QR コードをスキャンして支払ってください',
      payInNewWindow: '新しいウィンドウで支払いを完了してください',
      payInNewWindowHint: '支払いページが新しいウィンドウで開きました。そちらで支払いを完了してから、このページに戻ってください。',
      openPayWindow: '支払いページを再度開く',
      openCashier: 'チェックアウトページを開く',
      exactAmountLabel: 'お支払い金額',
      exactAmountNote: '小数点以下を含めて正確な金額をお支払いください。金額が異なると自動で反映されません',
      copyAmount: '金額をコピー',
      amountCopied: '金額をコピーしました',
      qrImageAlt: '支払い用 QR コード',
      qrImageSaveHint: 'QR コードを長押しして保存し、Alipay のスキャン → アルバムから選択してください。正確な金額をお支払いください',
      expiresIn: '有効期限まで',
      expired: '注文の有効期限切れ',
      expiredDesc: 'この注文は有効期限が切れました。新しい注文を作成してください。',
      cancelled: '注文はキャンセルされました',
      cancelledDesc: 'この支払いはキャンセルされました。',
      waitingPayment: '支払いを待っています...',
      cancelOrder: '注文をキャンセル',
      alipayOpening: 'Alipay を開いています',
      alipayContinueInApp: 'Alipay で支払いを完了してください',
      alipayWaitingHint: 'サーバーが支払いを確認すると、このページは自動的に更新されます',
      alipayFallbackTitle: 'Alipay が開きませんでした',
      alipayFallbackHint: 'もう一度 Alipay を開くか、QR コードを保存して Alipay のアルバムからスキャンしてください',
      reopenAlipay: 'Alipay をもう一度開く',
      saveQRCode: 'QR コードを保存',
      alipaySaveAndScanHint: 'QR コードを保存し、Alipay のスキャンを開いてアルバムから選択してください',
    },
    orders: {
      title: '注文履歴',
      empty: '注文はまだありません',
      orderId: '注文 ID',
      orderNo: '注文番号',
      amount: '金額',
      payAmount: '支払い額',
      creditedAmount: '反映額',
      bonusAmount: 'ボーナス',
      bonusIncluded: 'ボーナス {amount} を含む',
      fee: '手数料',
      baseAmount: '基本金額',
      includedInPayAmount: '支払い額に含まれます',
      status: 'ステータス',
      paymentMethod: '支払い方法',
      createdAt: '作成日時',
      cancel: '注文をキャンセル',
      userId: 'ユーザー ID',
      orderType: '注文の種類',
      actions: '操作',
      requestRefund: '返金を申請',
    },
    result: {
      success: '支払いが完了しました',
      subscriptionSuccess: 'サブスクリプションの登録が完了しました',
      processing: '支払い処理中',
      processingHint: '支払いの確認を待っています。このページは自動的に更新されます。',
      failed: '支払いに失敗しました',
      backToRecharge: 'チャージに戻る',
      viewOrders: '注文を見る',
    },
    currentBalance: '現在の残高',
    groupFallback: 'グループ #{id}',
    rechargeAccount: 'チャージ先アカウント',
    activeSubscription: '有効なサブスクリプション',
    noActiveSubscription: '有効なサブスクリプションはありません',
    tabTopUp: 'チャージ',
    tabSubscribe: 'サブスクリプション',
    noPlans: '利用可能なサブスクリプションプランはありません',
    notAvailable: '現在チャージはご利用いただけません',
    billingUnavailable: '現在、チャージもサブスクリプションもご利用いただけません。管理者にお問い合わせください。',
    confirmSubscription: 'サブスクリプションを確定',
    confirmCancel: 'この注文をキャンセルしてもよろしいですか？',
    amountTooLow: '最低金額は {min} です',
    amountTooHigh: '最高金額は {max} です',
    amountNoMethod: 'この金額で利用できる支払い方法はありません',
    rechargeRatePreview: '現在のレート：1 {currency} = {usd} USD',
    refundReason: '返金理由',
    refundReasonPlaceholder: '返金理由をご記入ください',
    stripeLoadFailed: '決済コンポーネントの読み込みに失敗しました。ページを再読み込みして再度お試しください。',
    stripeMissingParams: '注文 ID またはクライアントシークレットがありません',
    stripeNotConfigured: 'Stripe が設定されていません',
    airwallexLoadFailed: 'Airwallex 決済コンポーネントの読み込みに失敗しました。ページを再読み込みして再度お試しください。',
    airwallexMissingParams: 'Airwallex の決済パラメータがありません',
    errors: {
      tooManyPending: '未払いの注文が多すぎます（上限 {max} 件）。先に既存の注文を完了するかキャンセルしてください。',
      cancelRateLimited: 'キャンセル回数が多すぎます。しばらくしてから再度お試しください。',
      wechatH5NotAuthorized: 'この加盟店は WeChat H5 決済を有効にしていません。続行するには WeChat でこのページを開いてください。',
      wechatPaymentMpNotConfigured: 'このサイトは WeChat MP/JSAPI 決済の設定を完了していないため、現在 WeChat アプリ内決済はご利用いただけません。',
      wechatJsapiUnavailable: '現在の環境では WeChat 決済を呼び出せませんでした。WeChat 内でこのページを開き直して再度お試しください。',
      wechatJsapiFailed: 'WeChat 決済が完了しませんでした。もう一度呼び出すか、QR 決済に切り替えてください。',
      wechatUnavailable: 'WeChat 決済は一時的に利用できません。しばらくしてから再度お試しください。',
      wechatOpenInWeChatHint: 'WeChat 内で現在のページを開くか、デスクトップの WeChat QR 決済に切り替えてください。',
      wechatScanOnDesktopHint: 'デスクトップでは WeChat のスキャンで支払ってください。モバイルでは WeChat 内で現在のページを開き直してください。',
      wechatSwitchBrowserHint: 'デスクトップの WeChat QR 決済に切り替えるか、外部ブラウザでこのページを開き直して再度お試しください。',
      mobilePaymentFallbackToQr: 'この加盟店はモバイル決済を有効にしていません。QR 決済に自動的に切り替えました。',
      alipayDesktopUnavailable: 'デスクトップの Alipay フローで QR コードを生成できませんでした。',
      alipayDesktopQrHint: 'デスクトップの Alipay では QR コードが表示されるはずです。再読み込みして再度お試しいただくか、支払いページがブロックされていないか確認してください。',
      alipayMobileUnavailable: 'このページから Alipay に切り替えられませんでした。',
      alipayMobileOpenHint: '現在のページが Alipay アプリを開けるよう許可するか、システムブラウザから再度お試しください。',
      // Structured error codes (reason strings from backend ApplicationError)
      PAYMENT_DISABLED: '決済システムは無効になっています。',
      USER_INACTIVE: 'お使いのアカウントは無効化されています。',
      BALANCE_PAYMENT_DISABLED: '残高のチャージは無効になっています。',
      INVALID_AMOUNT: '金額が無効です。',
      INVALID_INPUT: 'リクエストが無効です。',
      PLAN_NOT_AVAILABLE: 'プランが見つからないか、現在は利用できません。',
      GROUP_NOT_FOUND: 'サブスクリプショングループは現在利用できません。',
      GROUP_TYPE_MISMATCH: 'このグループはサブスクリプションタイプではありません。',
      TOO_MANY_PENDING: '未払いの注文が多すぎます（上限 {max} 件）。先に既存の注文を完了するかキャンセルしてください。',
      DAILY_LIMIT_EXCEEDED: '1日のチャージ上限に達しました。残り：{remaining}。',
      PAYMENT_GATEWAY_ERROR: 'この支払い方法は利用できません。',
      NO_AVAILABLE_INSTANCE: '現在利用できる決済チャネルはありません。',
      PAYMENT_PROVIDER_MISCONFIGURED: '決済プロバイダーの設定に誤りがあります。管理者にお問い合わせください。',
      WXPAY_CONFIG_MISSING_KEY: 'WeChat Pay の設定に必須キーがありません：{key}。',
      WXPAY_CONFIG_INVALID_KEY_LENGTH: 'WeChat Pay の {key} の長さが無効です（想定 {expected} バイト、実際 {actual}）。',
      WXPAY_CONFIG_INVALID_KEY: 'WeChat Pay の {key} の形式が正しくありません。PEM の内容をすべてコピーしたか確認してください。',
      PENDING_ORDERS: 'このプロバイダーには未完了の注文があります。変更する前に完了するまでお待ちください。',
      PAYMENT_PROVIDER_CONFLICT: '有効な別のプロバイダーインスタンスがすでにこの支払い方法を処理しています。続行する前に無効にしてください。',
      CANCEL_RATE_LIMITED: 'キャンセル回数が多すぎます。しばらくしてから再度お試しください。',
      NOT_FOUND: '注文が見つかりません。',
      FORBIDDEN: 'この注文に対する権限がありません。',
      CONFLICT: '注文のステータスが変更されました。ページを再読み込みしてください。',
      INVALID_ORDER_TYPE: '返金を申請できるのは残高チャージの注文のみです。',
      INVALID_STATUS: '現在の注文ステータスではこの操作を実行できません。',
      BALANCE_NOT_ENOUGH: '返金額が残高を超えています。',
      REFUND_AMOUNT_EXCEEDED: '返金額がチャージ額を超えています。',
      REFUND_FAILED: '返金に失敗しました。',
    },
    airwallexPay: 'Airwallex 決済',
    stripePay: '今すぐ支払う',
    stripeSuccessProcessing: '支払いが完了しました。注文を処理しています...',
    stripePopup: {
      redirecting: '支払いページへ移動しています...',
      loadingQr: 'WeChat Pay の QR コードを読み込んでいます...',
      timeout: '支払い情報の待機中にタイムアウトしました。再度お試しください',
      qrFailed: 'WeChat Pay の QR コードの取得に失敗しました',
    },
    subscribeNow: '今すぐ登録',
    renewNow: '更新',
    selectPlan: 'プランを選択',
    planFeatures: '特長',
    planCard: {
      rate: '倍率',
      peakRate: 'ピーク時倍率',
      dailyLimit: '日次',
      weeklyLimit: '週次',
      monthlyLimit: '月次',
      quota: 'クォータ',
      unlimited: '無制限',
      models: 'モデル',
    },
    days: '日',
    weeks: '週',
    months: 'か月',
    years: '年',
    oneMonth: '1か月',
    oneYear: '1年',
    perMonth: '月',
    perYear: '年',
    admin: {
      tabs: {
        overview: '概要',
        orders: '注文',
        channels: 'チャネル',
        plans: 'プラン',
      },
      todayRevenue: '本日の売上',
      totalRevenue: '総売上',
      todayOrders: '本日の注文',
      orderCount: '注文数',
      avgAmount: '平均金額',
      revenue: '売上',
      dailyRevenue: '日別売上',
      paymentDistribution: '支払い方法の分布',
      colUser: 'ユーザー',
      topUsers: '上位ユーザー',
      noData: 'データがありません',
      days: '日',
      weeks: '週',
      months: 'か月',
      searchOrders: '注文を検索...',
      allStatuses: 'すべてのステータス',
      allPaymentTypes: 'すべての支払い方法',
      allOrderTypes: 'すべての注文の種類',
      orderDetail: '注文の詳細',
      orderType: '注文の種類',
      orders: '注文',
      balanceOrder: '残高チャージ',
      subscriptionOrder: 'サブスクリプション',
      paidAt: '支払い日時',
      completedAt: '完了日時',
      expiresAt: '有効期限',
      feeRate: '手数料率',
      refund: '返金',
      refundOrder: '注文を返金',
      refundAmount: '返金額',
      maxRefundable: '最大返金可能額',
      refundReason: '返金理由',
      refundReasonPlaceholder: '返金理由を入力してください',
      confirmRefund: '返金を確定',
      refundSuccess: '返金しました',
      refundPending: '返金はゲートウェイの確認待ちです',
      queryRefundStatus: '返金状況を照会',
      refundInfo: '返金情報',
      refundEnabled: '返金を有効化',
      allowUserRefund: 'ユーザーによる返金を許可',
      alreadyRefunded: '返金済み',
      deductBalance: '残高から差し引く',
      deductBalanceHint: 'チャージ額をユーザーの残高から差し引きます',
      userBalance: 'ユーザー残高',
      orderAmount: '注文金額',
      insufficientBalance: '残高不足 — $0 まで差し引かれます',
      noDeduction: 'ユーザーの残高は差し引かれません',
      forceRefund: '強制返金（残高チェックを無視）',
      orderCancelled: '注文はキャンセルされました',
      retry: '再試行',
      retrySuccess: '再試行に成功しました',
      approveRefund: '返金を承認',
      retryRefund: '返金を再試行',
      refundRequestInfo: '返金申請の情報',
      refundRequestedAt: '申請日時',
      refundRequestedBy: '申請者',
      refundRequestReason: '申請理由',
      auditLogs: '監査ログ',
      operator: '操作者',
      channelName: 'チャネル名',
      channelDescription: 'チャネルの説明',
      createChannel: 'チャネルを作成',
      editChannel: 'チャネルを編集',
      deleteChannel: 'チャネルを削除',
      deleteChannelConfirm: 'このチャネルを削除してもよろしいですか？',
      planName: 'プラン名',
      planDescription: 'プランの説明',
      createPlan: 'プランを作成',
      editPlan: 'プランを編集',
      deletePlan: 'プランを削除',
      deletePlanConfirm: 'このプランを削除してもよろしいですか？',
      originalPrice: '通常価格',
      price: '価格',
      currency: '通貨ラベル',
      currencyPlaceholder: '例：USD / NZD / CNY',
      currencyHint: '価格の横に表示する3文字の ISO 通貨コード（表示のみ）です。空欄にすると非表示になります。課金には影響しません',
      subscriptionCnyPayPreview: 'CNY チャネルの請求額プレビュー：{amount}',
      subscriptionCnyPayPreviewWithFee: '（手数料 {feeRate}% 込み：{total}）',
      validity: '有効期間',
      validityUnit: '有効期間の単位',
      sortOrder: '表示順',
      forSale: '販売対象',
      onSale: '販売中',
      offSale: '販売停止',
      group: 'グループ',
      groupId: 'グループ ID',
      features: '特長',
      featuresHint: '1行に1つの特長を入力',
      featuresPlaceholder: 'プランの特長を入力...',
      providerManagement: 'プロバイダー管理',
      providerManagementDesc: '決済プロバイダーのインスタンスを管理します',
      createProvider: 'プロバイダーを作成',
      editProvider: 'プロバイダーを編集',
      deleteProvider: 'プロバイダーを削除',
      deleteProviderConfirm: 'このプロバイダーを削除してもよろしいですか？',
      providerName: 'プロバイダー名',
      providerKey: 'プロバイダーキー',
      selectProviderKey: 'プロバイダーキーを選択',
      providerConfig: 'プロバイダー設定',
      noProviders: 'プロバイダーが設定されていません',
      noProvidersHint: 'プロバイダーインスタンスを作成すると、決済の受け付けを開始できます',
      supportedTypes: '対応する支払い方法',
      supportedTypesHint: 'このプロバイダーが対応する支払い方法を選択してください',
      rateMultiplier: '料金倍率',
      dashboardTitle: '決済ダッシュボード',
      dashboardDesc: 'チャージ注文の分析とインサイト',
      daySuffix: '日',
      paymentConfigTitle: '決済設定',
      paymentConfigDesc: '決済プロバイダーと設定を構成します',
      plansPageTitle: 'サブスクリプションプラン',
      plansPageDesc: 'サブスクリプションプランの設定を管理します',
      tabPlanConfig: 'プラン設定',
      tabUserSubs: 'ユーザーのサブスクリプション',
      selectGroup: 'グループを選択',
      groupRequired: 'サブスクリプショングループを選択してください',
      priceRequired: '価格は 0 より大きくする必要があります',
      validityRequired: '有効期間は 0 より大きくする必要があります',
      groupMissing: '存在しません',
      groupInfo: 'グループ情報',
      platform: 'プラットフォーム',
      rateMultiplierLabel: '倍率',
      dailyLimit: '日次上限',
      weeklyLimit: '週次上限',
      monthlyLimit: '月次上限',
      unlimited: '無制限',
      searchUserSubs: 'ユーザーのサブスクリプションを検索...',
      daily: '日',
      weekly: '週',
      monthly: '月',
      subsStatus: {
        active: '有効',
        expired: '期限切れ',
        revoked: '取り消し済み',
      },
    },
  },

}
