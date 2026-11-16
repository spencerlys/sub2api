export default {

  // Subscription Progress (Header component)
  subscriptionProgress: {
    title: 'Мои подписки',
    viewDetails: 'Подробности подписки',
    activeCount: 'Активных подписок: {count}',
    daily: 'День',
    weekly: 'Неделя',
    monthly: 'Месяц',
    daysRemaining: 'Осталось дней: {days}',
    expired: 'Истекла',
    expiresToday: 'Истекает сегодня',
    expiresTomorrow: 'Истекает завтра',
    viewAll: 'Все подписки',
    noSubscriptions: 'Нет активных подписок',
    unlimited: 'Без ограничений'
  },

  // Version Badge
  version: {
    currentVersion: 'Текущая версия',
    latestVersion: 'Последняя версия',
    upToDate: "У вас последняя версия.",
    updateAvailable: 'Доступна новая версия!',
    releaseNotes: 'Примечания к выпуску',
    noReleaseNotes: 'Нет примечаний к выпуску',
    viewUpdate: 'Открыть обновление',
    viewRelease: 'Открыть выпуск',
    viewChangelog: 'Список изменений',
    refresh: 'Обновить',
    sourceMode: 'Сборка из исходников',
    sourceModeHint: 'Сборка из исходников, для обновления используйте git pull',
    updateNow: 'Обновить сейчас',
    updating: 'Обновление...',
    updateComplete: 'Обновление завершено',
    updateFailed: 'Ошибка обновления',
    restartRequired: 'Перезапустите сервис, чтобы применить обновление',
    restartNow: 'Перезапустить',
    restarting: 'Перезапуск...',
    retry: 'Повторить',
    rollback: 'Откат версии',
    rollbackSelectVersion: 'Выберите версию для отката (последние 3 версии)',
    rollbackConfirm: 'Откатиться на {version}',
    rollbackWarning:
      'Откат скачивает выбранную версию и заменяет текущий исполняемый файл. После этого потребуется перезапуск сервиса.',
    rollingBack: 'Откат...',
    rollbackComplete: 'Откат завершён',
    rollbackFailed: 'Ошибка отката',
    manualRollbackCommand: 'Ручной откат',
    copyCommand: 'Копировать',
    copied: 'Скопировано',
    noRollbackVersions: 'Нет версий для отката',
    loadVersionsFailed: 'Не удалось загрузить версии',
    rollbackSourceHint: 'Онлайн-откат недоступен для сборок из исходников',
    deployScript: 'Скрипт',
    deployDocker: 'Docker',
    dockerEditCompose: 'Измените тег образа в docker-compose.yml',
    dockerRecreate: 'Пересоздайте контейнер'
  },

  // Recharge / Subscription Page
  purchase: {
    title: 'Пополнение / подписка',
    description: 'Пополните баланс или оформите подписку на встроенной странице',
    rechargeDescription: 'Пополните баланс на встроенной странице',
    subscriptionDescription: 'Оформите подписку на встроенной странице',
    openInNewTab: 'Открыть в новой вкладке',
    notEnabledTitle: 'Функция не включена',
    notEnabledDesc: 'Администратор не включил раздел пополнения/подписки. Обратитесь к администратору.',
    notConfiguredTitle: 'URL пополнения / подписки не настроен',
    notConfiguredDesc:
      'Администратор включил раздел, но не настроил URL пополнения/подписки. Обратитесь к администратору.'
  },

  // Custom Page (iframe embed)
  customPage: {
    title: 'Пользовательская страница',
    openInNewTab: 'Открыть в новой вкладке',
    notFoundTitle: 'Страница не найдена',
    notFoundDesc: 'Эта пользовательская страница не существует или была удалена.',
    notConfiguredTitle: 'URL страницы не настроен',
    notConfiguredDesc: 'URL этой пользовательской страницы настроен некорректно.',
    tableOfContents: 'Содержание',
    copyCode: 'Копировать',
    copiedCode: 'Скопировано',
    copyCodeFailed: 'Ошибка'
  },

  // Announcements Page
  announcements: {
    title: 'Объявления',
    description: 'Системные объявления',
    unreadOnly: 'Только непрочитанные',
    markRead: 'Отметить как прочитанное',
    markAllRead: 'Отметить все как прочитанные',
    viewAll: 'Все объявления',
    markedAsRead: 'Отмечено как прочитанное',
    allMarkedAsRead: 'Все объявления отмечены как прочитанные',
    newCount: '{count} новое объявление | Новых объявлений: {count}',
    readAt: 'Прочитано',
    read: 'Прочитано',
    unread: 'Не прочитано',
    startsAt: 'Начало',
    endsAt: 'Окончание',
    empty: 'Нет объявлений',
    emptyUnread: 'Нет непрочитанных объявлений',
    total: 'объявлений',
    emptyDescription: 'Сейчас системных объявлений нет',
    readStatus: 'Вы прочитали это объявление',
    markReadHint: 'Нажмите «Отметить как прочитанное», чтобы отметить это объявление'
  },

  // User Subscriptions Page
  userSubscriptions: {
    title: 'Мои подписки',
    description: 'Ваши тарифные планы подписки и их использование',
    noActiveSubscriptions: 'Нет активных подписок',
    noActiveSubscriptionsDesc:
      "У вас нет активных подписок. Чтобы получить подписку, обратитесь к администратору.",
    failedToLoad: 'Не удалось загрузить подписки',
    status: {
      active: 'Активна',
      expired: 'Истекла',
      revoked: 'Отозвана'
    },
    usage: 'Использование',
    expires: 'Истекает',
    noExpiration: 'Бессрочно',
    unlimited: 'Без ограничений',
    unlimitedDesc: 'У этой подписки нет ограничений на использование',
    daily: 'День',
    weekly: 'Неделя',
    monthly: 'Месяц',
    daysRemaining: 'Осталось дней: {days}',
    expiresOn: 'Истекает {date}',
    resetIn: 'Сброс через {time}',
    quotaEndsIn: 'Квота закончится через {time}',
    windowNotActive: 'Ожидает первого использования',
    usageOf: '{used} из {limit}'
  },

  // Onboarding Tour
  onboarding: {
    restartTour: 'Пройти обучение заново',
    dontShowAgain: "Больше не показывать",
    dontShowAgainTitle: 'Навсегда закрыть обучение',
    confirmDontShow: "Больше не показывать обучение?\n\nЕго можно запустить в любой момент из меню пользователя в правом верхнем углу.",
    confirmExit: 'Выйти из обучения? Его можно запустить заново в любой момент из меню в правом верхнем углу.',
    interactiveHint: 'Нажмите Enter или кликните, чтобы продолжить',
    skipStep: 'Пропустить',
    navigation: {
      flipPage: 'Листать',
      exit: 'Выход'
    },
    // Admin tour steps
    admin: {
      welcome: {
        title: '👋 Добро пожаловать в Sub2API',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">Sub2API — мощная платформа-шлюз для AI-сервисов, которая помогает легко управлять AI-сервисами и распределять их.</p><p style="margin-bottom: 12px;"><b>🎯 Основные возможности:</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li>📦 <b>Управление группами</b> — создавайте уровни обслуживания (VIP, бесплатный пробный и т. д.)</li><li>🔗 <b>Пул аккаунтов</b> — подключайте несколько вышестоящих аккаунтов AI-сервисов</li><li>🔑 <b>Выдача ключей</b> — генерируйте пользователям отдельные API-ключи</li><li>💰 <b>Контроль тарификации</b> — гибкое управление коэффициентами и квотами</li></ul><p style="color: #10b981; font-weight: 600;">Выполним начальную настройку за 3 минуты →</p></div>',
        nextBtn: 'Начать настройку 🚀',
        prevBtn: 'Пропустить'
      },
      groupManage: {
        title: '📦 Шаг 1. Управление группами',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Что такое группа?</b></p><p style="margin-bottom: 12px;">Группа — ключевое понятие Sub2API, что-то вроде «пакета услуг»:</p><ul style="margin-left: 20px; margin-bottom: 12px; font-size: 13px;"><li>🎯 Каждая группа может содержать несколько вышестоящих аккаунтов</li><li>💰 У каждой группы свой коэффициент тарификации</li><li>👥 Группа может быть общей или эксклюзивной</li></ul><p style="margin-top: 12px; padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Пример:</b> можно создать группы «VIP Premium» (высокий коэффициент) и «Бесплатный пробный» (низкий коэффициент)</p><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 Нажмите «Управление группами» на левой боковой панели</p></div>'
      },
      createGroup: {
        title: '➕ Создание группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Создадим вашу первую группу.</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📝 Совет:</b> сначала создайте тестовую группу, чтобы освоиться с процессом</p><p style="color: #10b981; font-weight: 600;">👉 Нажмите кнопку «Создать группу»</p></div>'
      },
      groupName: {
        title: '✏️ 1. Название группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Дайте группе понятное название.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>💡 Примеры названий:</b><ul style="margin: 8px 0 0 16px;"><li>«Тестовая группа» — для тестирования</li><li>«VIP Premium» — качественный сервис</li><li>«Бесплатный пробный» — пробная версия</li></ul></div><p style="font-size: 13px; color: #6b7280;">По завершении нажмите «Далее»</p></div>',
        nextBtn: 'Далее'
      },
      groupPlatform: {
        title: '🤖 2. Выбор платформы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите AI-платформу, которую поддерживает эта группа.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 Платформы:</b><ul style="margin: 8px 0 0 16px;"><li><b>Anthropic</b> — модели Claude</li><li><b>OpenAI</b> — модели GPT</li><li><b>Google</b> — модели Gemini</li></ul></div><p style="font-size: 13px; color: #6b7280;">У одной группы может быть только одна платформа</p></div>',
        nextBtn: 'Далее'
      },
      groupMultiplier: {
        title: '💰 3. Коэффициент тарификации',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Задайте коэффициент тарификации, чтобы управлять стоимостью для пользователей.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚙️ Правила тарификации:</b><ul style="margin: 8px 0 0 16px;"><li><b>1.0</b> — исходная цена (себестоимость)</li><li><b>1.5</b> — пользователь потребил на $1, списано $1.5</li><li><b>2.0</b> — пользователь потребил на $1, списано $2</li><li><b>0.8</b> — режим субсидирования (в убыток)</li></ul></div><p style="font-size: 13px; color: #6b7280;">Для тестовой группы рекомендуется 1.0</p></div>',
        nextBtn: 'Далее'
      },
      groupExclusive: {
        title: '🔒 4. Эксклюзивная группа (необязательно)',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Управляйте видимостью группы и правами доступа.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔐 Права доступа:</b><ul style="margin: 8px 0 0 16px;"><li><b>Выкл.</b> — общая группа, видна всем пользователям</li><li><b>Вкл.</b> — эксклюзивная группа, только для указанных пользователей</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Сценарии:</b> эксклюзив для VIP, внутреннее тестирование, особые клиенты</p></div>',
        nextBtn: 'Далее'
      },
      groupSubmit: {
        title: '✅ Сохранение группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Проверьте данные и нажмите «Создать», чтобы сохранить группу.</p><p style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ Внимание:</b> тип платформы нельзя изменить после создания, остальные настройки можно редактировать в любое время</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>📌 Следующий шаг:</b> после создания добавим в эту группу вышестоящие аккаунты</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Нажмите кнопку «Создать»</p></div>'
      },
      accountManage: {
        title: '🔗 Шаг 2. Добавление аккаунта',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Отлично! Группа создана 🎉</b></p><p style="margin-bottom: 12px;">Теперь добавьте вышестоящие аккаунты AI-сервисов, чтобы сервис мог реально обслуживать запросы.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔑 Назначение аккаунтов:</b><ul style="margin: 8px 0 0 16px;"><li>Подключение к вышестоящим AI-сервисам (Claude, GPT и т. д.)</li><li>Одна группа может содержать несколько аккаунтов (балансировка нагрузки)</li><li>Поддерживаются способы OAuth и Session Key</li></ul></div><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 Нажмите «Управление аккаунтами» на левой боковой панели</p></div>'
      },
      createAccount: {
        title: '➕ Добавление аккаунта',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Нажмите кнопку, чтобы добавить первый вышестоящий аккаунт.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Совет:</b> рекомендуем способ OAuth — он безопаснее и не требует ручного извлечения ключа</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Нажмите кнопку «Добавить аккаунт»</p></div>'
      },
      accountName: {
        title: '✏️ 1. Название аккаунта',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Задайте аккаунту понятное название.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Примеры названий:</b> «Claude основной», «GPT резервный 1», «Тестовый аккаунт» и т. д.</p></div>',
        nextBtn: 'Далее'
      },
      accountPlatform: {
        title: '🤖 2. Выбор платформы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите платформу провайдера для этого аккаунта.</p><p style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px;"><b>⚠️ Важно:</b> платформа должна совпадать с только что созданной группой</p></div>',
        nextBtn: 'Далее'
      },
      accountType: {
        title: '🔐 3. Способ авторизации',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите способ авторизации аккаунта.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>✅ Рекомендуется: OAuth</b><ul style="margin: 8px 0 0 16px;"><li>Не нужно вручную извлекать ключ</li><li>Безопаснее, поддерживается автообновление</li><li>Работает с Claude Code, ChatGPT OAuth</li></ul></div><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 Способ Session Key</b><ul style="margin: 8px 0 0 16px;"><li>Требует ручного извлечения из браузера</li><li>Может требовать периодического обновления</li><li>Для платформ без поддержки OAuth</li></ul></div></div>',
        nextBtn: 'Далее'
      },
      accountPriority: {
        title: '⚖️ 4. Приоритет (необязательно)',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Задайте приоритет вызова аккаунта.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📊 Правила приоритета:</b><ul style="margin: 8px 0 0 16px;"><li>Меньшее число = более высокий приоритет</li><li>Система сначала использует аккаунты с меньшим значением</li><li>Одинаковый приоритет = случайный выбор</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Сценарий:</b> основному аккаунту задайте меньшее значение, резервным — большее</p></div>',
        nextBtn: 'Далее'
      },
      accountGroups: {
        title: '🎯 5. Назначение групп',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Ключевой шаг!</b> Назначьте аккаунт только что созданной группе.</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ Важное напоминание:</b><ul style="margin: 8px 0 0 16px;"><li>Нужно выбрать хотя бы одну группу</li><li>Аккаунты без группы не используются</li><li>Один аккаунт можно назначить нескольким группам</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Совет:</b> выберите только что созданную тестовую группу</p></div>',
        nextBtn: 'Далее'
      },
      accountSubmit: {
        title: '✅ Сохранение аккаунта',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Проверьте данные и нажмите «Сохранить».</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 Процесс OAuth:</b><ul style="margin: 8px 0 0 16px;"><li>После нажатия «Сохранить» откроется страница провайдера</li><li>Выполните вход и авторизацию на странице провайдера</li><li>После успешной авторизации произойдёт автоматический возврат</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>📌 Следующий шаг:</b> после добавления аккаунта создадим API-ключ</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Нажмите кнопку «Сохранить»</p></div>'
      },
      keyManage: {
        title: '🔑 Шаг 3. Генерация ключа',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Поздравляем! Аккаунт настроен 🎉</b></p><p style="margin-bottom: 12px;">Последний шаг: сгенерируйте API-ключ и проверьте, что сервис работает правильно.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔑 Назначение API-ключа:</b><ul style="margin: 8px 0 0 16px;"><li>Учётные данные для вызова AI-сервисов</li><li>Каждый ключ привязан к одной группе</li><li>Можно задать квоту и срок действия</li><li>Поддерживается отдельная статистика использования</li></ul></div><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 Нажмите «API-ключи» на левой боковой панели</p></div>'
      },
      createKey: {
        title: '➕ Создание ключа',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Нажмите кнопку, чтобы создать первый API-ключ.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Совет:</b> сразу после создания скопируйте и сохраните ключ — он показывается только один раз</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Нажмите кнопку «Создать ключ»</p></div>'
      },
      keyName: {
        title: '✏️ 1. Название ключа',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Задайте ключу удобное название.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Примеры названий:</b> «Тестовый ключ», «Продакшн», «Мобильный» и т. д.</p></div>',
        nextBtn: 'Далее'
      },
      keyGroup: {
        title: '🎯 2. Выбор группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите только что настроенную группу.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 Группа определяет:</b><ul style="margin: 8px 0 0 16px;"><li>Какие аккаунты может использовать ключ</li><li>Какой коэффициент тарификации применяется</li><li>Является ли ключ эксклюзивным</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Совет:</b> выберите только что созданную тестовую группу</p></div>',
        nextBtn: 'Далее'
      },
      keySubmit: {
        title: '🎉 Генерация и копирование',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">После нажатия «Создать» система сгенерирует полный API-ключ.</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ Важное напоминание:</b><ul style="margin: 8px 0 0 16px;"><li>Ключ показывается только один раз — скопируйте его сразу</li><li>При утере ключ придётся сгенерировать заново</li><li>Храните его в безопасности и никому не передавайте</li></ul></div><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🚀 Дальнейшие шаги:</b><ul style="margin: 8px 0 0 16px;"><li>Скопируйте сгенерированный ключ sk-xxx</li><li>Используйте его в любом OpenAI-совместимом клиенте</li><li>Начните работать с AI-сервисами!</li></ul></div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Нажмите кнопку «Создать»</p></div>'
      }
    },
    // AI account owner tour steps
    owner: {
      welcome: {
        title: 'Добро пожаловать, владелец AI-аккаунтов',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">Как владелец аккаунтов вы подключаете к этому шлюзу собственные аккаунты Claude и управляете ими самостоятельно.</p><p style="margin-bottom: 12px;"><b>Что вы можете делать:</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li><b>Прокси</b> — назначить каждому аккаунту собственный прокси</li><li><b>Группы</b> — объединить свои аккаунты в собственную группу</li><li><b>Аккаунты</b> — добавить и авторизовать свои аккаунты Claude</li><li><b>Использование</b> — смотреть использование и тарификацию по каждому аккаунту</li></ul><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Область видимости:</b> вы видите только свои аккаунты, прокси, группы и их использование. Другие пользователи, их API-ключи и ресурсы других владельцев вам не видны.</div><p style="color: #10b981; font-weight: 600;">Настроим по порядку прокси, группу и аккаунт →</p></div>',
        nextBtn: 'Начать'
      },
      proxyManage: {
        title: 'Шаг 1. Прокси',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Каждый аккаунт должен обращаться к вышестоящему сервису через собственный прокси, поэтому начните с добавления прокси для первого аккаунта.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Совет:</b> один прокси на аккаунт изолирует аккаунты друг от друга.</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Прокси» на левой боковой панели</p></div>'
      },
      createProxy: {
        title: 'Создание прокси',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Добавьте прокси, который будет использовать первый аккаунт.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Создать прокси»</p></div>'
      },
      proxyName: {
        title: '1. Название прокси',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Используйте название, по которому понятно, к какому аккаунту относится прокси.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Пример:</b> «claude-main-proxy»</div><p style="font-size: 13px; color: #6b7280;">По завершении нажмите «Далее»</p></div>',
        nextBtn: 'Далее'
      },
      proxyProtocol: {
        title: '2. Протокол',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите протокол вашего прокси.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Рекомендуется:</b><ul style="margin: 8px 0 0 16px;"><li><b>SOCKS5H (удалённый DNS)</b> — доменные имена разрешаются на стороне прокси</li><li><b>HTTP</b> — широко поддерживается</li></ul></div></div>',
        nextBtn: 'Далее'
      },
      proxyAddress: {
        title: '3. Хост и порт',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Введите адрес и порт прокси-сервера. Если прокси требует аутентификации, заполните ниже поля «Имя пользователя (необязательно)» и «Пароль (необязательно)».</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Только публичный адрес:</b> частные, loopback, link-local и неразрешимые хосты отклоняются.</div></div>',
        nextBtn: 'Далее'
      },
      proxyFallback: {
        title: '4. Действие по истечении срока',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите, что происходит с аккаунтами на этом прокси после даты в поле «Срок действия».</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Рекомендуется:</b><ul style="margin: 8px 0 0 16px;"><li><b>Без замены</b> — аккаунты остаются на этом прокси; продлите его вовремя</li><li><b>Резервный прокси</b> — аккаунты переключаются на другой ваш прокси</li></ul></div><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Не используйте «Прямое подключение»:</b> тогда аккаунты будут обращаться к вышестоящему сервису без прокси. Ваши аккаунты должны всегда работать через прокси.</div></div>',
        nextBtn: 'Далее'
      },
      proxySubmit: {
        title: 'Сохранение прокси',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Проверьте данные и создайте прокси.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Далее:</b> после создания прокси создадим вашу группу.</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Создать»</p></div>'
      },
      groupManage: {
        title: 'Шаг 2. Группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Прокси создан.</b> Теперь создайте группу для своих аккаунтов.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>О группах владельца:</b><ul style="margin: 8px 0 0 16px;"><li>Запросы, отправленные в группу, обслуживаются её аккаунтами</li><li>Ваши группы всегда эксклюзивные</li><li>Администратор решает, какие пользователи могут использовать вашу группу</li></ul></div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Группы» на левой боковой панели</p></div>'
      },
      createGroup: {
        title: 'Создание группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Создайте группу, в которую войдут ваши аккаунты.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Создать группу»</p></div>'
      },
      groupName: {
        title: '1. Название группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Дайте группе понятное название.</p><p style="font-size: 13px; color: #6b7280;">По завершении нажмите «Далее»</p></div>',
        nextBtn: 'Далее'
      },
      groupPlatform: {
        title: '2. Платформа',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Для аккаунтов Claude выберите <b>Anthropic</b>.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Внимание:</b> платформу нельзя изменить после создания группы.</div></div>',
        nextBtn: 'Далее'
      },
      groupSubmit: {
        title: 'Сохранение группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Создайте группу.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Эксклюзивная группа:</b> ею могут пользоваться только пользователи, назначенные администратором. Когда аккаунты будут готовы, попросите администратора назначить пользователей.</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Создать»</p></div>'
      },
      accountManage: {
        title: 'Шаг 3. Аккаунты',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Группа создана.</b> Теперь добавьте аккаунт Claude, используя только что созданные прокси и группу.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Аккаунты» на левой боковой панели</p></div>'
      },
      createAccount: {
        title: 'Добавление аккаунта',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Начните добавлять первый аккаунт Claude.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Создать аккаунт»</p></div>'
      },
      accountName: {
        title: '1. Название аккаунта',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Задайте понятное название, например совпадающее с названием прокси.</p><p style="font-size: 13px; color: #6b7280;">По завершении нажмите «Далее»</p></div>',
        nextBtn: 'Далее'
      },
      accountPlatform: {
        title: '2. Платформа',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите <b>Anthropic</b>.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Внимание:</b> платформа должна совпадать с платформой группы.</div></div>',
        nextBtn: 'Далее'
      },
      accountType: {
        title: '3. Тип аккаунта',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Для аккаунта с подпиской Claude выберите <b>Claude Code</b> (OAuth / Setup Token).</p></div>',
        nextBtn: 'Далее'
      },
      accountAddMethod: {
        title: '4. Способ добавления',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Оставьте выбранным <b>OAuth</b>. Авторизация аккаунта выполняется на следующем шаге диалога.</p></div>',
        nextBtn: 'Далее'
      },
      accountWarmup: {
        title: '5. Перехват прогревочных запросов',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Прогревочные запросы, например генерация заголовков, получают имитированный ответ вместо расхода вышестоящей квоты.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Рекомендуется:</b> включить.</div></div>',
        nextBtn: 'Далее'
      },
      accountTlsFingerprint: {
        title: '6. Имитация TLS-отпечатка',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Вышестоящие соединения будут предъявлять TLS-отпечаток, похожий на клиентский.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Рекомендуется:</b> включить и оставить профиль по умолчанию.</div></div>',
        nextBtn: 'Далее'
      },
      accountCustomBaseUrl: {
        title: '7. Свой URL ретранслятора',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Отправляет запросы этого аккаунта на другой ретранслятор вместо официального вышестоящего сервиса.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Оставьте выключенным:</b> запросы должны идти к официальному вышестоящему сервису через ваш прокси.</div></div>',
        nextBtn: 'Далее'
      },
      accountProxy: {
        title: '8. Прокси (обязательно)',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите прокси, созданный для этого аккаунта.</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Важно:</b> не оставляйте значение «Без прокси». Каждый аккаунт должен работать через собственный прокси.</div></div>',
        nextBtn: 'Далее'
      },
      accountConcurrency: {
        title: '9. Параллельность',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Максимальное число запросов, которые этот аккаунт обслуживает одновременно.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Рекомендуется:</b> 3-5 на аккаунт.</div></div>',
        nextBtn: 'Далее'
      },
      accountPriority: {
        title: '10. Приоритет',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Аккаунты с меньшим значением используются первыми.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Совет:</b> задайте всем аккаунтам одного пула одинаковое значение, чтобы нагрузка распределялась между ними равномерно.</div></div>',
        nextBtn: 'Далее'
      },
      accountGroups: {
        title: '11. Группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите <b>свою группу</b>, чтобы аккаунт мог обслуживать запросы.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Внимание:</b> аккаунт, не входящий ни в одну группу, никогда не используется.</div></div>',
        nextBtn: 'Далее'
      },
      accountSubmit: {
        title: 'Перейти к авторизации',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Проверьте настройки и перейдите к авторизации.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Далее»</p></div>'
      },
      accountAuthorize: {
        title: 'Авторизация аккаунта',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 10px;">В диалоге: «Сгенерировать URL авторизации» → войдите → вставьте код → «Завершить авторизацию».</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 10px;">Откройте URL авторизации в браузере, который использует <b>тот же прокси</b>, что и этот аккаунт, чтобы вход и обслуживание запросов шли с одного адреса.</div><p style="font-size: 13px; color: #6b7280;">Обучение продолжится после создания аккаунта.</p></div>'
      },
      accountTest: {
        title: 'Проверка подключения',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Ваш аккаунт появился в списке. Прежде чем он начнёт обслуживать трафик, убедитесь, что он работает.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Как:</b> в строке аккаунта нажмите «Ещё» и выберите «Проверить подключение». Пункт «Статистика» в том же меню показывает использование этого аккаунта.</div><p style="font-size: 13px; color: #6b7280;">Повторите шаги прокси → аккаунт для каждого следующего аккаунта.</p></div>',
        nextBtn: 'Далее'
      },
      usageManage: {
        title: 'Шаг 4. Использование',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Смотрите, как используются и тарифицируются ваши аккаунты.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Нажмите «Использование» на левой боковой панели</p></div>'
      },
      usageOverview: {
        title: 'Обзор использования',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Итоги <b>только по вашим аккаунтам</b> за выбранный период: запросы, токены, стоимость и средняя длительность.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Стоимость:</b> «Общая стоимость» — это сумма, списанная с пользователей; оранжевая «Стоимость» начисляется вашим аккаунтам.</div></div>',
        nextBtn: 'Далее'
      },
      usageBilling: {
        title: 'Тарификация по запросам',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Каждая строка — один запрос, обслуженный одним из ваших аккаунтов.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Наведите курсор на значок информации в столбце стоимости:</b><ul style="margin: 8px 0 0 16px;"><li><b>Списано с пользователя</b> — сумма, списанная с пользователя</li><li><b>Списано с аккаунта</b> — сумма, начисленная вашему аккаунту (коэффициент аккаунта задаёт администратор)</li></ul></div><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>По аккаунтам:</b> отфильтруйте по аккаунту здесь или используйте «Ещё» → «Статистика» на странице «Аккаунты».</div></div>',
        nextBtn: 'Далее'
      },
      finish: {
        title: 'Всё готово',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Вы настроили прокси, группу и аккаунт.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>В этом меню пользователя:</b><ul style="margin: 8px 0 0 16px;"><li><b>Пройти обучение заново</b> — запустить это обучение ещё раз</li><li><b>Руководство владельца</b> — подробное руководство для владельцев, если администратор его предоставил</li></ul></div></div>',
        nextBtn: 'Готово'
      }
    },
    // User tour steps
    user: {
      welcome: {
        title: '👋 Добро пожаловать в Sub2API',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">Здравствуйте! Добро пожаловать на платформу AI-сервисов Sub2API.</p><p style="margin-bottom: 12px;"><b>🎯 Быстрый старт:</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li>🔑 Создайте API-ключ</li><li>📋 Скопируйте ключ в своё приложение</li><li>🚀 Начните пользоваться AI-сервисами</li></ul><p style="color: #10b981; font-weight: 600;">Всего 1 минута — начнём →</p></div>',
        nextBtn: 'Начать 🚀',
        prevBtn: 'Пропустить'
      },
      keyManage: {
        title: '🔑 Управление API-ключами',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Здесь вы управляете всеми своими API-ключами доступа.</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 Что такое API-ключ?</b><br/>API-ключ — это ваши учётные данные для доступа к AI-сервисам: ключ, который позволяет вашему приложению вызывать возможности ИИ.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Нажмите, чтобы перейти на страницу ключей</p></div>'
      },
      createKey: {
        title: '➕ Создание ключа',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Нажмите кнопку, чтобы создать первый API-ключ.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Совет:</b> ключ показывается только один раз после создания — обязательно скопируйте и сохраните его</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Нажмите «Создать ключ»</p></div>'
      },
      keyName: {
        title: '✏️ Название ключа',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Дайте ключу понятное название.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Примеры:</b> «Мой первый ключ», «Для тестов» и т. д.</p></div>',
        nextBtn: 'Далее'
      },
      keyGroup: {
        title: '🎯 Выбор группы',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Выберите группу сервиса, назначенную администратором.</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 О группах:</b><br/>Разные группы могут отличаться качеством сервиса и тарифами — выбирайте по своим потребностям.</p></div>',
        nextBtn: 'Далее'
      },
      keySubmit: {
        title: '🎉 Завершение создания',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Нажмите, чтобы подтвердить и создать API-ключ.</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ Важно:</b><ul style="margin: 8px 0 0 16px;"><li>Скопируйте ключ (sk-xxx) сразу после создания</li><li>Ключ показывается только один раз, при утере его придётся сгенерировать заново</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>🚀 Как пользоваться:</b><br/>Укажите ключ в любом OpenAI-совместимом клиенте (например, ChatBox, OpenCat и т. д.) и начинайте работу!</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Нажмите кнопку «Создать»</p></div>'
      }
    }
  },

  // Payment System
  payment: {
    title: 'Пополнение / подписка',
    amountLabel: 'Сумма',
    paymentAmount: 'Сумма к оплате',
    creditedBalance: 'Зачисляется на баланс',
    rechargeBonus: {
      creditedShort: 'Получите {amount}',
      payShort: 'Оплатите {amount}',
      amountLabel: 'Бонус',
      amountLabelWithPercent: 'Бонус (+{percent}%)',
      discountLabelWithPercent: 'Скидка ({percent}%)',
    },
    quickAmounts: 'Быстрый выбор суммы',
    customAmount: 'Своя сумма',
    enterAmount: 'Введите сумму',
    paymentMethod: 'Способ оплаты',
    fee: 'Комиссия',
    actualPay: 'К оплате',
    createOrder: 'Подтвердить оплату',
    methods: {
      easypay: 'EasyPay',
      alipay: 'Alipay',
      wxpay: 'WeChat Pay',
      stripe: 'Stripe',
      airwallex: 'Airwallex',
      shop01: 'Alipay (платёжный шлюз продавца)',
      card: 'Карта',
      link: 'Link',
      alipay_direct: 'Alipay (напрямую)',
      wxpay_direct: 'WeChat Pay (напрямую)',
    },
    status: {
      pending: 'Ожидает оплаты',
      paid: 'Оплачен',
      recharging: 'Зачисление',
      completed: 'Выполнен',
      expired: 'Истёк',
      cancelled: 'Отменён',
      failed: 'Ошибка',
      refund_requested: 'Запрошен возврат',
      refunding: 'Выполняется возврат',
      refund_pending: 'Возврат ожидает обработки',
      refunded: 'Возвращён',
      partially_refunded: 'Частично возвращён',
      refund_failed: 'Ошибка возврата',
    },
    qr: {
      scanToPay: 'Отсканируйте для оплаты',
      scanAlipay: 'Оплата Alipay по QR-коду',
      scanWxpay: 'Оплата WeChat по QR-коду',
      scanAlipayHint: 'Откройте Alipay на телефоне и отсканируйте QR-код для оплаты',
      scanWxpayHint: 'Откройте WeChat на телефоне и отсканируйте QR-код для оплаты',
      payInNewWindow: 'Завершите оплату в новом окне',
      payInNewWindowHint: 'Страница оплаты открыта в новом окне. Завершите оплату там и вернитесь на эту страницу.',
      openPayWindow: 'Открыть страницу оплаты снова',
      openCashier: 'Открыть страницу оплаты',
      exactAmountLabel: 'Оплатите',
      exactAmountNote: 'Оплатите точную сумму (включая копейки), иначе платёж не будет зачислен автоматически',
      copyAmount: 'Копировать сумму',
      amountCopied: 'Сумма скопирована',
      qrImageAlt: 'QR-код для оплаты',
      qrImageSaveHint: 'Нажмите и удерживайте, чтобы сохранить QR-код, затем в Alipay откройте «Сканировать» → выберите его из галереи; оплатите точную сумму',
      expiresIn: 'Истекает через',
      expired: 'Срок заказа истёк',
      expiredDesc: 'Срок действия этого заказа истёк. Создайте новый.',
      cancelled: 'Заказ отменён',
      cancelledDesc: 'Вы отменили этот платёж.',
      waitingPayment: 'Ожидание оплаты...',
      cancelOrder: 'Отменить заказ',
      alipayOpening: 'Открытие Alipay',
      alipayContinueInApp: 'Завершите оплату в Alipay',
      alipayWaitingHint: 'Сервер подтвердит платёж и автоматически обновит эту страницу',
      alipayFallbackTitle: 'Alipay не открылся',
      alipayFallbackHint: 'Попробуйте открыть Alipay снова или сохраните QR-код и отсканируйте его из галереи в Alipay',
      reopenAlipay: 'Открыть Alipay снова',
      saveQRCode: 'Сохранить QR-код',
      alipaySaveAndScanHint: 'Сохраните QR-код, откройте «Сканировать» в Alipay и выберите его из галереи',
    },
    orders: {
      title: 'Мои заказы',
      empty: 'Заказов пока нет',
      orderId: 'ID заказа',
      orderNo: '№ заказа',
      amount: 'Сумма',
      payAmount: 'Оплачено',
      creditedAmount: 'Зачислено',
      bonusAmount: 'Бонус',
      bonusIncluded: 'вкл. бонус {amount}',
      fee: 'Комиссия',
      baseAmount: 'Базовая сумма',
      includedInPayAmount: 'входит в оплаченную сумму',
      status: 'Статус',
      paymentMethod: 'Способ оплаты',
      createdAt: 'Создан',
      cancel: 'Отменить заказ',
      userId: 'ID пользователя',
      orderType: 'Тип заказа',
      actions: 'Действия',
      requestRefund: 'Запросить возврат',
    },
    result: {
      success: 'Оплата прошла успешно',
      subscriptionSuccess: 'Подписка оформлена',
      processing: 'Платёж обрабатывается',
      processingHint: 'Подтверждение платежа ещё ожидается. Страница обновится автоматически.',
      failed: 'Ошибка оплаты',
      backToRecharge: 'Назад к пополнению',
      viewOrders: 'Мои заказы',
    },
    currentBalance: 'Текущий баланс',
    groupFallback: 'Группа #{id}',
    rechargeAccount: 'Пополняемый аккаунт',
    activeSubscription: 'Активная подписка',
    noActiveSubscription: 'Нет активной подписки',
    tabTopUp: 'Пополнение',
    tabSubscribe: 'Подписка',
    noPlans: 'Нет доступных тарифных планов',
    notAvailable: 'Пополнение сейчас недоступно',
    billingUnavailable: 'Сейчас недоступны ни пополнение, ни подписки. Обратитесь к администратору.',
    confirmSubscription: 'Подтвердить подписку',
    confirmCancel: 'Отменить этот заказ?',
    amountTooLow: 'Минимальная сумма — {min}',
    amountTooHigh: 'Максимальная сумма — {max}',
    amountNoMethod: 'Для этой суммы нет доступного способа оплаты',
    rechargeRatePreview: 'Текущий курс: 1 {currency} = {usd} USD',
    refundReason: 'Причина возврата',
    refundReasonPlaceholder: 'Опишите причину возврата',
    stripeLoadFailed: 'Не удалось загрузить платёжный компонент. Обновите страницу и повторите попытку.',
    stripeMissingParams: 'Отсутствует ID заказа или client secret',
    stripeNotConfigured: 'Stripe не настроен',
    airwallexLoadFailed: 'Не удалось загрузить платёжный компонент Airwallex. Обновите страницу и повторите попытку.',
    airwallexMissingParams: 'Отсутствуют параметры платежа Airwallex',
    errors: {
      tooManyPending: 'Слишком много неоплаченных заказов (максимум {max}). Сначала оплатите или отмените существующие.',
      cancelRateLimited: 'Слишком много отмен. Повторите попытку позже.',
      wechatH5NotAuthorized: 'У этого продавца не включена оплата WeChat H5. Откройте эту страницу в WeChat, чтобы продолжить.',
      wechatPaymentMpNotConfigured: 'На этом сайте не завершена настройка оплаты WeChat MP/JSAPI, поэтому оплата внутри WeChat сейчас недоступна.',
      wechatJsapiUnavailable: 'Не удалось вызвать оплату WeChat в текущем окружении. Откройте эту страницу в WeChat и повторите попытку.',
      wechatJsapiFailed: 'Оплата WeChat не завершена. Попробуйте вызвать её снова или переключитесь на оплату по QR-коду.',
      wechatUnavailable: 'Оплата WeChat временно недоступна. Повторите попытку позже.',
      wechatOpenInWeChatHint: 'Откройте текущую страницу в WeChat или переключитесь на оплату по QR-коду WeChat на компьютере.',
      wechatScanOnDesktopHint: 'На компьютере оплатите через «Сканировать» в WeChat; на телефоне откройте текущую страницу в WeChat.',
      wechatSwitchBrowserHint: 'Переключитесь на оплату по QR-коду WeChat на компьютере или откройте эту страницу во внешнем браузере и повторите попытку.',
      mobilePaymentFallbackToQr: 'У этого продавца не включена мобильная оплата. Процесс автоматически переключён на оплату по QR-коду.',
      alipayDesktopUnavailable: 'Не удалось сгенерировать QR-код для оплаты Alipay на компьютере.',
      alipayDesktopQrHint: 'Для оплаты Alipay на компьютере должен отобразиться QR-код. Обновите страницу и повторите попытку или убедитесь, что страница оплаты не заблокирована.',
      alipayMobileUnavailable: 'Не удалось перейти с этой страницы в Alipay.',
      alipayMobileOpenHint: 'Разрешите текущей странице открыть приложение Alipay или повторите попытку из системного браузера.',
      // Structured error codes (reason strings from backend ApplicationError)
      PAYMENT_DISABLED: 'Платёжная система отключена.',
      USER_INACTIVE: 'Ваш аккаунт отключён.',
      BALANCE_PAYMENT_DISABLED: 'Пополнение баланса отключено.',
      INVALID_AMOUNT: 'Некорректная сумма.',
      INVALID_INPUT: 'Некорректный запрос.',
      PLAN_NOT_AVAILABLE: 'Тариф не найден или больше недоступен.',
      GROUP_NOT_FOUND: 'Группа подписки больше недоступна.',
      GROUP_TYPE_MISMATCH: 'Группа не является группой подписки.',
      TOO_MANY_PENDING: 'Слишком много неоплаченных заказов (максимум {max}). Сначала оплатите или отмените существующие.',
      DAILY_LIMIT_EXCEEDED: 'Достигнут дневной лимит пополнения. Осталось: {remaining}.',
      PAYMENT_GATEWAY_ERROR: 'Способ оплаты недоступен.',
      NO_AVAILABLE_INSTANCE: 'Сейчас нет доступного платёжного канала.',
      PAYMENT_PROVIDER_MISCONFIGURED: 'Платёжный провайдер настроен неправильно. Обратитесь к администратору.',
      WXPAY_CONFIG_MISSING_KEY: 'В конфигурации WeChat Pay отсутствует обязательный ключ: {key}.',
      WXPAY_CONFIG_INVALID_KEY_LENGTH: 'Недопустимая длина {key} для WeChat Pay (ожидалось {expected} байт, получено {actual}).',
      WXPAY_CONFIG_INVALID_KEY: 'Неверный формат {key} для WeChat Pay. Убедитесь, что скопировали PEM полностью.',
      PENDING_ORDERS: 'У этого провайдера есть незавершённые заказы. Дождитесь их завершения, прежде чем вносить изменения.',
      PAYMENT_PROVIDER_CONFLICT: 'Этот способ оплаты уже обслуживает другой включённый экземпляр провайдера. Отключите его, чтобы продолжить.',
      CANCEL_RATE_LIMITED: 'Слишком много отмен. Повторите попытку позже.',
      NOT_FOUND: 'Заказ не найден.',
      FORBIDDEN: 'Нет доступа к этому заказу.',
      CONFLICT: 'Статус заказа изменился. Обновите страницу.',
      INVALID_ORDER_TYPE: 'Возврат можно запросить только для заказов на пополнение баланса.',
      INVALID_STATUS: 'Текущий статус заказа не позволяет выполнить эту операцию.',
      BALANCE_NOT_ENOUGH: 'Сумма возврата превышает баланс.',
      REFUND_AMOUNT_EXCEEDED: 'Сумма возврата превышает сумму пополнения.',
      REFUND_FAILED: 'Ошибка возврата.',
    },
    airwallexPay: 'Оплата через Airwallex',
    stripePay: 'Оплатить',
    stripeSuccessProcessing: 'Оплата прошла успешно, обрабатываем заказ...',
    stripePopup: {
      redirecting: 'Переход на страницу оплаты...',
      loadingQr: 'Загрузка QR-кода WeChat Pay...',
      timeout: 'Истекло время ожидания платёжных данных, повторите попытку',
      qrFailed: 'Не удалось получить QR-код WeChat Pay',
    },
    subscribeNow: 'Оформить подписку',
    renewNow: 'Продлить',
    selectPlan: 'Выберите тариф',
    planFeatures: 'Возможности',
    planCard: {
      rate: 'Коэффициент',
      peakRate: 'Пиковый коэффициент',
      dailyLimit: 'День',
      weeklyLimit: 'Неделя',
      monthlyLimit: 'Месяц',
      quota: 'Квота',
      unlimited: 'Без ограничений',
      models: 'Модели',
    },
    days: 'дн.',
    weeks: 'нед.',
    months: 'мес.',
    years: 'г.',
    oneMonth: '1 месяц',
    oneYear: '1 год',
    perMonth: 'месяц',
    perYear: 'год',
    admin: {
      tabs: {
        overview: 'Обзор',
        orders: 'Заказы',
        channels: 'Каналы',
        plans: 'Тарифы',
      },
      todayRevenue: 'Выручка сегодня',
      totalRevenue: 'Общая выручка',
      todayOrders: 'Заказов сегодня',
      orderCount: 'Количество заказов',
      avgAmount: 'Средняя сумма',
      revenue: 'Выручка',
      dailyRevenue: 'Выручка по дням',
      paymentDistribution: 'Распределение платежей',
      colUser: 'Пользователь',
      topUsers: 'Топ пользователей',
      noData: 'Нет данных',
      days: 'дн.',
      weeks: 'нед.',
      months: 'мес.',
      searchOrders: 'Поиск заказов...',
      allStatuses: 'Все статусы',
      allPaymentTypes: 'Все способы оплаты',
      allOrderTypes: 'Все типы заказов',
      orderDetail: 'Подробности заказа',
      orderType: 'Тип заказа',
      orders: 'Заказы',
      balanceOrder: 'Пополнение баланса',
      subscriptionOrder: 'Подписка',
      paidAt: 'Оплачен',
      completedAt: 'Выполнен',
      expiresAt: 'Истекает',
      feeRate: 'Ставка комиссии',
      refund: 'Возврат',
      refundOrder: 'Возврат по заказу',
      refundAmount: 'Сумма возврата',
      maxRefundable: 'Макс. к возврату',
      refundReason: 'Причина возврата',
      refundReasonPlaceholder: 'Укажите причину возврата',
      confirmRefund: 'Подтвердить возврат',
      refundSuccess: 'Возврат выполнен',
      refundPending: 'Возврат ожидает подтверждения шлюза',
      queryRefundStatus: 'Проверить статус возврата',
      refundInfo: 'Сведения о возврате',
      refundEnabled: 'Возврат включён',
      allowUserRefund: 'Разрешить возврат пользователем',
      alreadyRefunded: 'Уже возвращено',
      deductBalance: 'Списать с баланса',
      deductBalanceHint: 'Вычесть пополненную сумму из баланса пользователя',
      userBalance: 'Баланс пользователя',
      orderAmount: 'Сумма заказа',
      insufficientBalance: 'Недостаточно средств — баланс будет списан до $0',
      noDeduction: 'Баланс пользователя НЕ будет списан',
      forceRefund: 'Принудительный возврат (без проверки баланса)',
      orderCancelled: 'Заказ отменён',
      retry: 'Повторить',
      retrySuccess: 'Повтор выполнен',
      approveRefund: 'Одобрить возврат',
      retryRefund: 'Повторить возврат',
      refundRequestInfo: 'Сведения о запросе возврата',
      refundRequestedAt: 'Дата запроса',
      refundRequestedBy: 'Кем запрошен',
      refundRequestReason: 'Причина запроса',
      auditLogs: 'Журнал аудита',
      operator: 'Оператор',
      channelName: 'Название канала',
      channelDescription: 'Описание канала',
      createChannel: 'Создать канал',
      editChannel: 'Изменить канал',
      deleteChannel: 'Удалить канал',
      deleteChannelConfirm: 'Удалить этот канал?',
      planName: 'Название тарифа',
      planDescription: 'Описание тарифа',
      createPlan: 'Создать тариф',
      editPlan: 'Изменить тариф',
      deletePlan: 'Удалить тариф',
      deletePlanConfirm: 'Удалить этот тариф?',
      originalPrice: 'Исходная цена',
      price: 'Цена',
      currency: 'Обозначение валюты',
      currencyPlaceholder: 'например, USD / NZD / CNY',
      currencyHint: 'Трёхбуквенный код валюты ISO, отображаемый рядом с ценой только для информации; оставьте пустым, чтобы скрыть. На тарификацию не влияет',
      subscriptionCnyPayPreview: 'Предварительная сумма списания по каналу CNY: {amount}',
      subscriptionCnyPayPreviewWithFee: '(с комиссией {feeRate}%: {total})',
      validity: 'Срок действия',
      validityUnit: 'Единица срока',
      sortOrder: 'Порядок сортировки',
      forSale: 'В продаже',
      onSale: 'В продаже',
      offSale: 'Снят с продажи',
      group: 'Группа',
      groupId: 'ID группы',
      features: 'Возможности',
      featuresHint: 'По одной возможности на строку',
      featuresPlaceholder: 'Введите возможности тарифа...',
      providerManagement: 'Управление провайдерами',
      providerManagementDesc: 'Управление экземплярами платёжных провайдеров',
      createProvider: 'Создать провайдера',
      editProvider: 'Изменить провайдера',
      deleteProvider: 'Удалить провайдера',
      deleteProviderConfirm: 'Удалить этого провайдера?',
      providerName: 'Название провайдера',
      providerKey: 'Ключ провайдера',
      selectProviderKey: 'Выберите ключ провайдера',
      providerConfig: 'Конфигурация провайдера',
      noProviders: 'Провайдеры не настроены',
      noProvidersHint: 'Создайте экземпляр провайдера, чтобы начать принимать платежи',
      supportedTypes: 'Поддерживаемые способы оплаты',
      supportedTypesHint: 'Выберите способы оплаты, которые поддерживает этот провайдер',
      rateMultiplier: 'Коэффициент',
      dashboardTitle: 'Панель платежей',
      dashboardDesc: 'Аналитика заказов на пополнение',
      daySuffix: 'д',
      paymentConfigTitle: 'Настройки платежей',
      paymentConfigDesc: 'Настройка платёжных провайдеров и параметров',
      plansPageTitle: 'Тарифные планы',
      plansPageDesc: 'Управление тарифными планами подписки',
      tabPlanConfig: 'Настройка тарифов',
      tabUserSubs: 'Подписки пользователей',
      selectGroup: 'Выберите группу',
      groupRequired: 'Выберите группу подписки',
      priceRequired: 'Цена должна быть больше 0',
      validityRequired: 'Срок действия должен быть больше 0',
      groupMissing: 'Отсутствует',
      groupInfo: 'Сведения о группе',
      platform: 'Платформа',
      rateMultiplierLabel: 'Коэффициент',
      dailyLimit: 'Дневной лимит',
      weeklyLimit: 'Недельный лимит',
      monthlyLimit: 'Месячный лимит',
      unlimited: 'Без ограничений',
      searchUserSubs: 'Поиск подписок пользователей...',
      daily: 'Д',
      weekly: 'Н',
      monthly: 'М',
      subsStatus: {
        active: 'Активна',
        expired: 'Истекла',
        revoked: 'Отозвана',
      },
    },
  },

}
