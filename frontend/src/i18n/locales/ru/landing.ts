export default {
  batchImageGuide: {
    title: 'Пакетная генерация изображений',
    description: 'Отправьте несколько промптов в одном задании и скачайте сгенерированные изображения после завершения'
  },
  // Home Page
  home: {
    viewOnGithub: 'Открыть на GitHub',
    viewDocs: 'Открыть документацию',
    docs: 'Документация',
    switchToLight: 'Светлая тема',
    switchToDark: 'Тёмная тема',
    dashboard: 'Панель управления',
    login: 'Войти',
    getStarted: 'Начать',
    goToDashboard: 'Перейти в панель',
    // User-focused value proposition
    heroSubtitle: 'Один ключ — все модели ИИ',
    heroDescription: 'Не нужно управлять множеством подписок. Доступ к Claude, GPT, Gemini и другим моделям с одним API-ключом',
    tags: {
      subscriptionToApi: 'Подписка в API',
      stickySession: 'Сохранение сессии',
      realtimeBilling: 'Оплата по факту'
    },
    // Pain points section
    painPoints: {
      title: 'Знакомо?',
      items: {
        expensive: {
          title: 'Дорогие подписки',
          desc: 'Оплата множества подписок на ИИ, которые каждый месяц складываются в крупную сумму'
        },
        complex: {
          title: 'Хаос с аккаунтами',
          desc: 'Разрозненные аккаунты и API-ключи на разных платформах'
        },
        unstable: {
          title: 'Перебои в работе',
          desc: 'Один аккаунт упирается в лимиты запросов и срывает рабочий процесс'
        },
        noControl: {
          title: 'Нет контроля использования',
          desc: "Непонятно, куда уходят деньги, и нельзя ограничить использование для членов команды"
        }
      }
    },
    // Solutions section
    solutions: {
      title: 'Мы решаем эти проблемы',
      subtitle: 'Три простых шага к беспроблемному доступу к ИИ'
    },
    features: {
      unifiedGateway: 'Доступ в один клик',
      unifiedGatewayDesc: 'Один API-ключ для вызова всех подключённых моделей ИИ. Никаких отдельных заявок.',
      multiAccount: 'Всегда надёжно',
      multiAccountDesc: 'Умная маршрутизация между несколькими вышестоящими аккаунтами с автоматическим переключением при сбоях. Забудьте об ошибках.',
      balanceQuota: 'Платите за использование',
      balanceQuotaDesc: 'Тарификация по использованию с лимитами квот. Полная прозрачность расходов команды.'
    },
    // Comparison section
    comparison: {
      title: 'Почему мы?',
      headers: {
        feature: 'Сравнение',
        official: 'Официальные подписки',
        us: 'Наша платформа'
      },
      items: {
        pricing: {
          feature: 'Цены',
          official: 'Фиксированная ежемесячная плата, даже если не пользуетесь',
          us: 'Платите только за использование'
        },
        models: {
          feature: 'Выбор моделей',
          official: 'Только один провайдер',
          us: 'Свободное переключение между моделями'
        },
        management: {
          feature: 'Управление аккаунтами',
          official: 'Каждый сервис управляется отдельно',
          us: 'Единый ключ, одна панель'
        },
        stability: {
          feature: 'Стабильность',
          official: 'Лимиты запросов одного аккаунта',
          us: 'Пул аккаунтов, автоматическое переключение'
        },
        control: {
          feature: 'Контроль использования',
          official: 'Недоступно',
          us: 'Квоты и подробная аналитика'
        }
      }
    },
    providers: {
      title: 'Поддерживаемые модели ИИ',
      description: 'Один API — множество вариантов',
      supported: 'Поддерживается',
      soon: 'Скоро',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: 'Ещё'
    },
    // CTA section
    cta: {
      title: 'Готовы начать?',
      description: 'Зарегистрируйтесь сейчас и получите бесплатные пробные кредиты, чтобы оценить удобный доступ к ИИ',
      button: 'Бесплатная регистрация'
    },
    footer: {
      allRightsReserved: 'Все права защищены.'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'Использование API-ключа',
    subtitle: 'Введите API-ключ, чтобы увидеть расходы и использование в реальном времени',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: 'Проверить',
    querying: 'Проверка...',
    privacyNote: 'Ключ обрабатывается локально в браузере и не сохраняется',
    dateRange: 'Период:',
    dateRangeToday: 'Сегодня',
    dateRange7d: '7 дней',
    dateRange30d: '30 дней',
    dateRange90d: '90 дней',
    dateRangeCustom: 'Произвольный',
    apply: 'Применить',
    used: 'Использовано',
    detailInfo: 'Подробная информация',
    tokenStats: 'Статистика токенов',
    dailyDetail: 'По дням',
    modelStats: 'Статистика по моделям',
    // Table headers
    date: 'Дата',
    model: 'Модель',
    requests: 'Запросы',
    inputTokens: 'Входные токены',
    outputTokens: 'Выходные токены',
    cacheCreationTokens: 'Создание кэша',
    cacheReadTokens: 'Чтение кэша',
    cacheWriteTokens: 'Запись кэша',
    totalTokens: 'Всего токенов',
    cost: 'Стоимость',
    // Status
    quotaMode: 'Режим квоты ключа',
    walletBalance: 'Баланс кошелька',
    // Ring card titles
    totalQuota: 'Общая квота',
    limit5h: 'Лимит за 5 часов',
    limitDaily: 'Дневной лимит',
    limit7d: 'Лимит за 7 дней',
    limitWeekly: 'Недельный лимит',
    limitMonthly: 'Месячный лимит',
    // Detail rows
    remainingQuota: 'Остаток квоты',
    expiresAt: 'Истекает',
    todayExpires: '(истекает сегодня)',
    daysLeft: '(дней: {days})',
    usedQuota: 'Использовано квоты',
    resetNow: 'Скоро сброс',
    subscriptionType: 'Тип подписки',
    billingType: 'Тип тарификации',
    subscriptionExpires: 'Подписка истекает',
    // Usage stat cells
    todayRequests: 'Запросов сегодня',
    todayInputTokens: 'Вход сегодня',
    todayOutputTokens: 'Выход сегодня',
    todayTokens: 'Токенов сегодня',
    todayCacheCreation: 'Создание кэша сегодня',
    todayCacheRead: 'Чтение кэша сегодня',
    todayCost: 'Стоимость сегодня',
    rpmTpm: 'RPM / TPM',
    totalRequests: 'Всего запросов',
    totalInputTokens: 'Всего на входе',
    totalOutputTokens: 'Всего на выходе',
    totalTokensLabel: 'Всего токенов',
    totalCacheCreation: 'Всего создано кэша',
    totalCacheRead: 'Всего прочитано кэша',
    totalCost: 'Общая стоимость',
    avgDuration: 'Ср. длительность',
    // Messages
    enterApiKey: 'Введите API-ключ',
    querySuccess: 'Запрос выполнен',
    queryFailed: 'Ошибка запроса',
    queryFailedRetry: 'Ошибка запроса, повторите попытку позже',
    noDailyUsage: 'Нет данных об использовании по дням',
  },

  // Setup Wizard
  setup: {
    title: 'Установка Sub2API',
    description: 'Настройте ваш экземпляр Sub2API',
    database: {
      title: 'Настройка базы данных',
      description: 'Подключение к базе данных PostgreSQL',
      host: 'Хост',
      port: 'Порт',
      username: 'Имя пользователя',
      password: 'Пароль',
      databaseName: 'Имя базы данных',
      sslMode: 'Режим SSL',
      passwordPlaceholder: 'Пароль',
      ssl: {
        disable: 'Отключить',
        require: 'Требовать',
        verifyCa: 'Проверять CA',
        verifyFull: 'Полная проверка'
      }
    },
    redis: {
      title: 'Настройка Redis',
      description: 'Подключение к серверу Redis',
      host: 'Хост',
      port: 'Порт',
      username: 'Имя пользователя (необязательно)',
      password: 'Пароль (необязательно)',
      database: 'База данных',
      usernamePlaceholder: 'Оставьте пустым для пользователя по умолчанию',
      passwordPlaceholder: 'Пароль',
      enableTls: 'Включить TLS',
      enableTlsHint: 'Использовать TLS при подключении к Redis (публичные сертификаты CA)'
    },
    admin: {
      title: 'Аккаунт администратора',
      description: 'Создайте аккаунт администратора',
      email: 'Email',
      password: 'Пароль',
      confirmPassword: 'Подтвердите пароль',
      passwordPlaceholder: 'Минимум 8 символов',
      confirmPasswordPlaceholder: 'Подтвердите пароль',
      passwordMismatch: 'Пароли не совпадают'
    },
    ready: {
      title: 'Готово к установке',
      description: 'Проверьте конфигурацию и завершите установку',
      database: 'База данных',
      redis: 'Redis',
      adminEmail: 'Email администратора'
    },
    status: {
      testing: 'Проверка...',
      success: 'Подключение успешно',
      testConnection: 'Проверить подключение',
      installing: 'Установка...',
      completeInstallation: 'Завершить установку',
      completed: 'Установка завершена!',
      redirecting: 'Переход на страницу входа...',
      restarting: 'Сервис перезапускается, подождите...',
      timeout: 'Перезапуск сервиса занимает больше времени, чем ожидалось. Обновите страницу вручную.'
    }
  },

  // Common
}
