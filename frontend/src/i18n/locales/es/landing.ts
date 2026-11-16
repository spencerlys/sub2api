export default {
  batchImageGuide: {
    title: 'Generación de imágenes por lotes',
    description: 'Envíe varios prompts en un solo trabajo y descargue las imágenes generadas al finalizar'
  },
  // Home Page
  home: {
    viewOnGithub: 'Ver en GitHub',
    viewDocs: 'Ver documentación',
    docs: 'Documentación',
    switchToLight: 'Cambiar a modo claro',
    switchToDark: 'Cambiar a modo oscuro',
    dashboard: 'Panel',
    login: 'Iniciar sesión',
    getStarted: 'Comenzar',
    goToDashboard: 'Ir al panel',
    // User-focused value proposition
    heroSubtitle: 'Una clave, todos los modelos de IA',
    heroDescription: 'Sin gestionar múltiples suscripciones. Acceda a Claude, GPT, Gemini y más con una sola clave de API',
    tags: {
      subscriptionToApi: 'De suscripción a API',
      stickySession: 'Persistencia de sesión',
      realtimeBilling: 'Pago por uso'
    },
    // Pain points section
    painPoints: {
      title: '¿Le resulta familiar?',
      items: {
        expensive: {
          title: 'Suscripciones costosas',
          desc: 'Paga varias suscripciones de IA que se acumulan cada mes'
        },
        complex: {
          title: 'Caos de cuentas',
          desc: 'Gestiona cuentas y claves de API dispersas en distintas plataformas'
        },
        unstable: {
          title: 'Interrupciones del servicio',
          desc: 'Cuentas individuales que alcanzan límites de tasa e interrumpen su trabajo'
        },
        noControl: {
          title: 'Sin control del uso',
          desc: 'No puede saber en qué se va su dinero ni limitar el uso de su equipo'
        }
      }
    },
    // Solutions section
    solutions: {
      title: 'Resolvemos estos problemas',
      subtitle: 'Tres pasos sencillos para acceder a la IA sin complicaciones'
    },
    features: {
      unifiedGateway: 'Acceso con un clic',
      unifiedGatewayDesc: 'Obtenga una sola clave de API para llamar a todos los modelos de IA conectados. Sin solicitudes por separado.',
      multiAccount: 'Siempre fiable',
      multiAccountDesc: 'Enrutamiento inteligente entre varias cuentas upstream con conmutación automática por error. Olvídese de los errores.',
      balanceQuota: 'Pague lo que use',
      balanceQuotaDesc: 'Facturación por uso con límites de cuota. Visibilidad total del consumo del equipo.'
    },
    // Comparison section
    comparison: {
      title: '¿Por qué elegirnos?',
      headers: {
        feature: 'Comparación',
        official: 'Suscripciones oficiales',
        us: 'Nuestra plataforma'
      },
      items: {
        pricing: {
          feature: 'Precio',
          official: 'Cuota mensual fija, aunque no la use',
          us: 'Pague solo por lo que use'
        },
        models: {
          feature: 'Selección de modelos',
          official: 'Un solo proveedor',
          us: 'Cambie de modelo libremente'
        },
        management: {
          feature: 'Gestión de cuentas',
          official: 'Gestione cada servicio por separado',
          us: 'Clave unificada, un solo panel'
        },
        stability: {
          feature: 'Estabilidad',
          official: 'Límites de tasa de una sola cuenta',
          us: 'Pool de varias cuentas, conmutación automática'
        },
        control: {
          feature: 'Control del uso',
          official: 'No disponible',
          us: 'Cuotas y análisis detallados'
        }
      }
    },
    providers: {
      title: 'Modelos de IA compatibles',
      description: 'Una API, múltiples opciones',
      supported: 'Compatible',
      soon: 'Próximamente',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: 'Más'
    },
    // CTA section
    cta: {
      title: '¿Listo para comenzar?',
      description: 'Regístrese ahora y obtenga créditos de prueba gratuitos para disfrutar de un acceso a la IA sin complicaciones',
      button: 'Registrarse gratis'
    },
    footer: {
      allRightsReserved: 'Todos los derechos reservados.'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'Uso de la clave de API',
    subtitle: 'Introduzca su clave de API para ver el gasto y el estado de uso en tiempo real',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: 'Consultar',
    querying: 'Consultando...',
    privacyNote: 'Su clave se procesa localmente en el navegador y no se almacena',
    dateRange: 'Rango de fechas:',
    dateRangeToday: 'Hoy',
    dateRange7d: '7 días',
    dateRange30d: '30 días',
    dateRange90d: '90 días',
    dateRangeCustom: 'Personalizado',
    apply: 'Aplicar',
    used: 'Usado',
    detailInfo: 'Información detallada',
    tokenStats: 'Estadísticas de tokens',
    dailyDetail: 'Detalle diario',
    modelStats: 'Estadísticas de uso por modelo',
    // Table headers
    date: 'Fecha',
    model: 'Modelo',
    requests: 'Solicitudes',
    inputTokens: 'Tokens de entrada',
    outputTokens: 'Tokens de salida',
    cacheCreationTokens: 'Creación de caché',
    cacheReadTokens: 'Lectura de caché',
    cacheWriteTokens: 'Escritura de caché',
    totalTokens: 'Tokens totales',
    cost: 'Costo',
    // Status
    quotaMode: 'Modo de cuota de la clave',
    walletBalance: 'Saldo de la billetera',
    // Ring card titles
    totalQuota: 'Cuota total',
    limit5h: 'Límite de 5 horas',
    limitDaily: 'Límite diario',
    limit7d: 'Límite de 7 días',
    limitWeekly: 'Límite semanal',
    limitMonthly: 'Límite mensual',
    // Detail rows
    remainingQuota: 'Cuota restante',
    expiresAt: 'Vence el',
    todayExpires: '(vence hoy)',
    daysLeft: '({days} días)',
    usedQuota: 'Cuota usada',
    resetNow: 'Se restablecerá pronto',
    subscriptionType: 'Tipo de suscripción',
    billingType: 'Tipo de facturación',
    subscriptionExpires: 'Vencimiento de la suscripción',
    // Usage stat cells
    todayRequests: 'Solicitudes de hoy',
    todayInputTokens: 'Entrada de hoy',
    todayOutputTokens: 'Salida de hoy',
    todayTokens: 'Tokens de hoy',
    todayCacheCreation: 'Creación de caché de hoy',
    todayCacheRead: 'Lectura de caché de hoy',
    todayCost: 'Costo de hoy',
    rpmTpm: 'RPM / TPM',
    totalRequests: 'Solicitudes totales',
    totalInputTokens: 'Entrada total',
    totalOutputTokens: 'Salida total',
    totalTokensLabel: 'Tokens totales',
    totalCacheCreation: 'Creación de caché total',
    totalCacheRead: 'Lectura de caché total',
    totalCost: 'Costo total',
    avgDuration: 'Duración media',
    // Messages
    enterApiKey: 'Introduzca una clave de API',
    querySuccess: 'Consulta realizada correctamente',
    queryFailed: 'Error en la consulta',
    queryFailedRetry: 'Error en la consulta; inténtelo de nuevo más tarde',
    noDailyUsage: 'No hay datos de uso diario',
  },

  // Setup Wizard
  setup: {
    title: 'Configuración de Sub2API',
    description: 'Configure su instancia de Sub2API',
    database: {
      title: 'Configuración de la base de datos',
      description: 'Conéctese a su base de datos PostgreSQL',
      host: 'Host',
      port: 'Puerto',
      username: 'Usuario',
      password: 'Contraseña',
      databaseName: 'Nombre de la base de datos',
      sslMode: 'Modo SSL',
      passwordPlaceholder: 'Contraseña',
      ssl: {
        disable: 'Desactivar',
        require: 'Requerir',
        verifyCa: 'Verificar CA',
        verifyFull: 'Verificación completa'
      }
    },
    redis: {
      title: 'Configuración de Redis',
      description: 'Conéctese a su servidor Redis',
      host: 'Host',
      port: 'Puerto',
      username: 'Usuario (opcional)',
      password: 'Contraseña (opcional)',
      database: 'Base de datos',
      usernamePlaceholder: 'Déjelo vacío para el usuario predeterminado',
      passwordPlaceholder: 'Contraseña',
      enableTls: 'Activar TLS',
      enableTlsHint: 'Usar TLS al conectarse a Redis (certificados de CA públicas)'
    },
    admin: {
      title: 'Cuenta de administrador',
      description: 'Cree su cuenta de administrador',
      email: 'Correo electrónico',
      password: 'Contraseña',
      confirmPassword: 'Confirmar contraseña',
      passwordPlaceholder: 'Mínimo 8 caracteres',
      confirmPasswordPlaceholder: 'Confirme la contraseña',
      passwordMismatch: 'Las contraseñas no coinciden'
    },
    ready: {
      title: 'Listo para instalar',
      description: 'Revise su configuración y complete la instalación',
      database: 'Base de datos',
      redis: 'Redis',
      adminEmail: 'Correo del administrador'
    },
    status: {
      testing: 'Probando...',
      success: 'Conexión correcta',
      testConnection: 'Probar conexión',
      installing: 'Instalando...',
      completeInstallation: 'Completar instalación',
      completed: '¡Instalación completada!',
      redirecting: 'Redirigiendo a la página de inicio de sesión...',
      restarting: 'El servicio se está reiniciando, espere...',
      timeout: 'El reinicio del servicio está tardando más de lo esperado. Actualice la página manualmente.'
    }
  },

  // Common
}
