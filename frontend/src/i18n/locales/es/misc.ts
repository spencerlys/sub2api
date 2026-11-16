export default {

  // Subscription Progress (Header component)
  subscriptionProgress: {
    title: 'Mis suscripciones',
    viewDetails: 'Ver detalles de la suscripción',
    activeCount: '{count} suscripción(es) activa(s)',
    daily: 'Diaria',
    weekly: 'Semanal',
    monthly: 'Mensual',
    daysRemaining: 'Quedan {days} días',
    expired: 'Vencida',
    expiresToday: 'Vence hoy',
    expiresTomorrow: 'Vence mañana',
    viewAll: 'Ver todas las suscripciones',
    noSubscriptions: 'No hay suscripciones activas',
    unlimited: 'Ilimitada'
  },

  // Version Badge
  version: {
    currentVersion: 'Versión actual',
    latestVersion: 'Última versión',
    upToDate: 'Está usando la última versión.',
    updateAvailable: '¡Hay una nueva versión disponible!',
    releaseNotes: 'Notas de la versión',
    noReleaseNotes: 'Sin notas de la versión',
    viewUpdate: 'Ver actualización',
    viewRelease: 'Ver versión',
    viewChangelog: 'Ver registro de cambios',
    refresh: 'Actualizar',
    sourceMode: 'Compilación desde el código fuente',
    sourceModeHint: 'Compilación desde el código fuente; use git pull para actualizar',
    updateNow: 'Actualizar ahora',
    updating: 'Actualizando...',
    updateComplete: 'Actualización completada',
    updateFailed: 'Error en la actualización',
    restartRequired: 'Reinicie el servicio para aplicar la actualización',
    restartNow: 'Reiniciar ahora',
    restarting: 'Reiniciando...',
    retry: 'Reintentar',
    rollback: 'Revertir versión',
    rollbackSelectVersion: 'Seleccione la versión a la que desea volver (últimas 3 versiones)',
    rollbackConfirm: 'Volver a {version}',
    rollbackWarning:
      'La reversión descarga la versión seleccionada y reemplaza el binario actual. Después es necesario reiniciar el servicio.',
    rollingBack: 'Revirtiendo...',
    rollbackComplete: 'Reversión completada',
    rollbackFailed: 'Error en la reversión',
    manualRollbackCommand: 'Reversión manual',
    copyCommand: 'Copiar',
    copied: 'Copiado',
    noRollbackVersions: 'No hay versiones disponibles para revertir',
    loadVersionsFailed: 'No se pudieron cargar las versiones',
    rollbackSourceHint: 'La reversión en línea no está disponible para compilaciones desde el código fuente',
    deployScript: 'Script',
    deployDocker: 'Docker',
    dockerEditCompose: 'Edite la etiqueta de la imagen en docker-compose.yml',
    dockerRecreate: 'Vuelva a crear el contenedor'
  },

  // Recharge / Subscription Page
  purchase: {
    title: 'Recargar / Suscripción',
    description: 'Recargue saldo o compre una suscripción desde la página integrada',
    rechargeDescription: 'Recargue saldo desde la página integrada',
    subscriptionDescription: 'Compre una suscripción desde la página integrada',
    openInNewTab: 'Abrir en una pestaña nueva',
    notEnabledTitle: 'Función no habilitada',
    notEnabledDesc: 'El administrador no ha habilitado el acceso a recarga/suscripción. Póngase en contacto con el administrador.',
    notConfiguredTitle: 'URL de recarga / suscripción no configurada',
    notConfiguredDesc:
      'El administrador habilitó el acceso pero no ha configurado una URL de recarga/suscripción. Póngase en contacto con el administrador.'
  },

  // Custom Page (iframe embed)
  customPage: {
    title: 'Página personalizada',
    openInNewTab: 'Abrir en una pestaña nueva',
    notFoundTitle: 'Página no encontrada',
    notFoundDesc: 'Esta página personalizada no existe o ha sido eliminada.',
    notConfiguredTitle: 'URL de la página no configurada',
    notConfiguredDesc: 'La URL de esta página personalizada no se ha configurado correctamente.',
    tableOfContents: 'Contenido',
    copyCode: 'Copiar',
    copiedCode: 'Copiado',
    copyCodeFailed: 'Error'
  },

  // Announcements Page
  announcements: {
    title: 'Anuncios',
    description: 'Ver los anuncios del sistema',
    unreadOnly: 'Mostrar solo no leídos',
    markRead: 'Marcar como leído',
    markAllRead: 'Marcar todos como leídos',
    viewAll: 'Ver todos los anuncios',
    markedAsRead: 'Marcado como leído',
    allMarkedAsRead: 'Todos los anuncios se han marcado como leídos',
    newCount: '{count} anuncio nuevo | {count} anuncios nuevos',
    readAt: 'Leído el',
    read: 'Leído',
    unread: 'No leído',
    startsAt: 'Comienza el',
    endsAt: 'Termina el',
    empty: 'No hay anuncios',
    emptyUnread: 'No hay anuncios sin leer',
    total: 'anuncios',
    emptyDescription: 'No hay anuncios del sistema en este momento',
    readStatus: 'Ha leído este anuncio',
    markReadHint: 'Haga clic en "Marcar como leído" para marcar este anuncio'
  },

  // User Subscriptions Page
  userSubscriptions: {
    title: 'Mis suscripciones',
    description: 'Consulte sus planes de suscripción y su uso',
    noActiveSubscriptions: 'No hay suscripciones activas',
    noActiveSubscriptionsDesc:
      'No tiene ninguna suscripción activa. Póngase en contacto con el administrador para obtener una.',
    failedToLoad: 'No se pudieron cargar las suscripciones',
    status: {
      active: 'Activa',
      expired: 'Vencida',
      revoked: 'Revocada'
    },
    usage: 'Uso',
    expires: 'Vence',
    noExpiration: 'Sin vencimiento',
    unlimited: 'Ilimitada',
    unlimitedDesc: 'Esta suscripción no tiene límites de uso',
    daily: 'Diaria',
    weekly: 'Semanal',
    monthly: 'Mensual',
    daysRemaining: 'Quedan {days} días',
    expiresOn: 'Vence el {date}',
    resetIn: 'Se restablece en {time}',
    quotaEndsIn: 'La cuota termina en {time}',
    windowNotActive: 'En espera del primer uso',
    usageOf: '{used} de {limit}'
  },

  // Onboarding Tour
  onboarding: {
    restartTour: 'Reiniciar la guía de introducción',
    dontShowAgain: 'No volver a mostrar',
    dontShowAgainTitle: 'Cerrar permanentemente la guía de introducción',
    confirmDontShow: '¿Seguro que no desea volver a ver la guía de introducción?\n\nPuede reiniciarla en cualquier momento desde el menú de usuario de la esquina superior derecha.',
    confirmExit: '¿Seguro que desea salir de la guía de introducción? Puede reiniciarla en cualquier momento desde el menú superior derecho.',
    interactiveHint: 'Pulse Intro o haga clic para continuar',
    skipStep: 'Omitir',
    navigation: {
      flipPage: 'Pasar página',
      exit: 'Salir'
    },
    // Admin tour steps
    admin: {
      welcome: {
        title: '👋 Bienvenido a Sub2API',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">Sub2API es una potente plataforma de gateway de servicios de IA que le ayuda a gestionar y distribuir servicios de IA fácilmente.</p><p style="margin-bottom: 12px;"><b>🎯 Funciones principales:</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li>📦 <b>Gestión de grupos</b> - Cree niveles de servicio (VIP, prueba gratuita, etc.)</li><li>🔗 <b>Pool de cuentas</b> - Conecte varias cuentas de servicios de IA upstream</li><li>🔑 <b>Distribución de claves</b> - Genere claves de API independientes para los usuarios</li><li>💰 <b>Control de facturación</b> - Gestión flexible de tarifas y cuotas</li></ul><p style="color: #10b981; font-weight: 600;">Completemos la configuración inicial en 3 minutos →</p></div>',
        nextBtn: 'Iniciar configuración 🚀',
        prevBtn: 'Omitir'
      },
      groupManage: {
        title: '📦 Paso 1: Gestión de grupos',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>¿Qué es un grupo?</b></p><p style="margin-bottom: 12px;">Los grupos son el concepto central de Sub2API, como un "paquete de servicio":</p><ul style="margin-left: 20px; margin-bottom: 12px; font-size: 13px;"><li>🎯 Cada grupo puede contener varias cuentas upstream</li><li>💰 Cada grupo tiene su propio multiplicador de facturación</li><li>👥 Puede configurarse como público o exclusivo</li></ul><p style="margin-top: 12px; padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Ejemplo:</b> Puede crear los grupos "VIP Premium" (tarifa alta) y "Prueba gratuita" (tarifa baja)</p><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 Haga clic en "Gestión de grupos" en la barra lateral izquierda</p></div>'
      },
      createGroup: {
        title: '➕ Crear un grupo nuevo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Creemos su primer grupo.</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📝 Consejo:</b> Se recomienda crear primero un grupo de prueba para familiarizarse con el proceso</p><p style="color: #10b981; font-weight: 600;">👉 Haga clic en el botón "Crear grupo"</p></div>'
      },
      groupName: {
        title: '✏️ 1. Nombre del grupo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Dé a su grupo un nombre fácil de identificar.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>💡 Sugerencias de nombre:</b><ul style="margin: 8px 0 0 16px;"><li>"Grupo de prueba" - Para pruebas</li><li>"VIP Premium" - Servicio de alta calidad</li><li>"Prueba gratuita" - Versión de prueba</li></ul></div><p style="font-size: 13px; color: #6b7280;">Haga clic en "Siguiente" cuando termine</p></div>',
        nextBtn: 'Siguiente'
      },
      groupPlatform: {
        title: '🤖 2. Seleccionar plataforma',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Elija la plataforma de IA que admite este grupo.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 Guía de plataformas:</b><ul style="margin: 8px 0 0 16px;"><li><b>Anthropic</b> - Modelos Claude</li><li><b>OpenAI</b> - Modelos GPT</li><li><b>Google</b> - Modelos Gemini</li></ul></div><p style="font-size: 13px; color: #6b7280;">Un grupo solo puede tener una plataforma</p></div>',
        nextBtn: 'Siguiente'
      },
      groupMultiplier: {
        title: '💰 3. Multiplicador de tarifa',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Establezca el multiplicador de facturación para controlar lo que se cobra a los usuarios.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚙️ Reglas de facturación:</b><ul style="margin: 8px 0 0 16px;"><li><b>1.0</b> - Precio original (precio de costo)</li><li><b>1.5</b> - El usuario consume $1 y se le cobra $1.5</li><li><b>2.0</b> - El usuario consume $1 y se le cobra $2</li><li><b>0.8</b> - Modo subvencionado (con pérdidas)</li></ul></div><p style="font-size: 13px; color: #6b7280;">Se recomienda establecer el grupo de prueba en 1.0</p></div>',
        nextBtn: 'Siguiente'
      },
      groupExclusive: {
        title: '🔒 4. Grupo exclusivo (opcional)',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Controle la visibilidad del grupo y los permisos de acceso.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔐 Guía de permisos:</b><ul style="margin: 8px 0 0 16px;"><li><b>Desactivado</b> - Grupo público, visible para todos los usuarios</li><li><b>Activado</b> - Grupo exclusivo, solo para usuarios específicos</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Casos de uso:</b> exclusivo para VIP, pruebas internas, clientes especiales</p></div>',
        nextBtn: 'Siguiente'
      },
      groupSubmit: {
        title: '✅ Guardar grupo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Confirme la información y haga clic en crear para guardar el grupo.</p><p style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ Nota:</b> El tipo de plataforma no se puede cambiar después de crearlo, pero el resto de la configuración se puede editar en cualquier momento</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>📌 Siguiente paso:</b> Después de crearlo, añadiremos cuentas upstream a este grupo</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Haga clic en el botón "Crear"</p></div>'
      },
      accountManage: {
        title: '🔗 Paso 2: Añadir cuenta',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>¡Perfecto! Grupo creado correctamente 🎉</b></p><p style="margin-bottom: 12px;">Ahora añada cuentas de servicios de IA upstream para poder prestar el servicio.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔑 Para qué sirven las cuentas:</b><ul style="margin: 8px 0 0 16px;"><li>Conectarse a servicios de IA upstream (Claude, GPT, etc.)</li><li>Un grupo puede contener varias cuentas (balanceo de carga)</li><li>Admiten los métodos OAuth y Session Key</li></ul></div><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 Haga clic en "Gestión de cuentas" en la barra lateral izquierda</p></div>'
      },
      createAccount: {
        title: '➕ Añadir una cuenta nueva',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Haga clic en el botón para empezar a añadir su primera cuenta upstream.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Consejo:</b> Se recomienda usar el método OAuth: es más seguro y no requiere extraer claves manualmente</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Haga clic en el botón "Añadir cuenta"</p></div>'
      },
      accountName: {
        title: '✏️ 1. Nombre de la cuenta',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Establezca un nombre fácil de identificar para la cuenta.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Sugerencias de nombre:</b> "Claude principal", "GPT respaldo 1", "Cuenta de prueba", etc.</p></div>',
        nextBtn: 'Siguiente'
      },
      accountPlatform: {
        title: '🤖 2. Seleccionar plataforma',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Elija la plataforma del proveedor de servicios para esta cuenta.</p><p style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px;"><b>⚠️ Importante:</b> La plataforma debe coincidir con la del grupo que acaba de crear</p></div>',
        nextBtn: 'Siguiente'
      },
      accountType: {
        title: '🔐 3. Método de autorización',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Elija el método de autorización de la cuenta.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>✅ Recomendado: método OAuth</b><ul style="margin: 8px 0 0 16px;"><li>No requiere extraer claves manualmente</li><li>Más seguro, con actualización automática</li><li>Funciona con Claude Code y ChatGPT OAuth</li></ul></div><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 Método Session Key</b><ul style="margin: 8px 0 0 16px;"><li>Requiere extraerla manualmente del navegador</li><li>Puede necesitar actualizaciones periódicas</li><li>Para plataformas sin compatibilidad con OAuth</li></ul></div></div>',
        nextBtn: 'Siguiente'
      },
      accountPriority: {
        title: '⚖️ 4. Prioridad (opcional)',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Establezca la prioridad de uso de la cuenta.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📊 Reglas de prioridad:</b><ul style="margin: 8px 0 0 16px;"><li>Número más bajo = prioridad más alta</li><li>El sistema usa primero las cuentas con valor bajo</li><li>Misma prioridad = selección aleatoria</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Caso de uso:</b> Asigne un valor bajo a la cuenta principal y valores más altos a las cuentas de respaldo</p></div>',
        nextBtn: 'Siguiente'
      },
      accountGroups: {
        title: '🎯 5. Asignar grupos',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>¡Paso clave!</b> Asigne la cuenta al grupo que acaba de crear.</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ Recordatorio importante:</b><ul style="margin: 8px 0 0 16px;"><li>Debe seleccionar al menos un grupo</li><li>Las cuentas sin asignar no se pueden usar</li><li>Una cuenta puede asignarse a varios grupos</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Consejo:</b> Seleccione el grupo de prueba que acaba de crear</p></div>',
        nextBtn: 'Siguiente'
      },
      accountSubmit: {
        title: '✅ Guardar cuenta',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Confirme la información y haga clic en guardar.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 Flujo OAuth:</b><ul style="margin: 8px 0 0 16px;"><li>Al hacer clic en guardar, se le redirigirá a la página del proveedor de servicios</li><li>Complete el inicio de sesión y la autorización en la página del proveedor</li><li>Volverá automáticamente tras autorizar correctamente</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>📌 Siguiente paso:</b> Después de añadir la cuenta, crearemos una clave de API</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Haga clic en el botón "Guardar"</p></div>'
      },
      keyManage: {
        title: '🔑 Paso 3: Generar clave',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>¡Enhorabuena! Configuración de la cuenta completada 🎉</b></p><p style="margin-bottom: 12px;">Último paso: genere una clave de API para comprobar que el servicio funciona correctamente.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🔑 Para qué sirve la clave de API:</b><ul style="margin: 8px 0 0 16px;"><li>Credencial para llamar a los servicios de IA</li><li>Cada clave está vinculada a un grupo</li><li>Permite establecer cuota y vencimiento</li><li>Admite estadísticas de uso independientes</li></ul></div><p style="margin-top: 16px; color: #10b981; font-weight: 600;">👉 Haga clic en "Claves de API" en la barra lateral izquierda</p></div>'
      },
      createKey: {
        title: '➕ Crear clave',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Haga clic en el botón para crear su primera clave de API.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Consejo:</b> Cópiela y guárdela inmediatamente después de crearla: la clave solo se muestra una vez</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Haga clic en el botón "Crear clave"</p></div>'
      },
      keyName: {
        title: '✏️ 1. Nombre de la clave',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Establezca un nombre fácil de gestionar para la clave.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Sugerencias de nombre:</b> "Clave de prueba", "Producción", "Móvil", etc.</p></div>',
        nextBtn: 'Siguiente'
      },
      keyGroup: {
        title: '🎯 2. Seleccionar grupo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Seleccione el grupo que acaba de configurar.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>📌 El grupo determina:</b><ul style="margin: 8px 0 0 16px;"><li>Qué cuentas puede usar esta clave</li><li>Qué multiplicador de facturación se aplica</li><li>Si es una clave exclusiva</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Consejo:</b> Seleccione el grupo de prueba que acaba de crear</p></div>',
        nextBtn: 'Siguiente'
      },
      keySubmit: {
        title: '🎉 Generar y copiar',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Al hacer clic en crear, el sistema generará una clave de API completa.</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ Recordatorio importante:</b><ul style="margin: 8px 0 0 16px;"><li>La clave solo se muestra una vez; cópiela de inmediato</li><li>Si la pierde, tendrá que generarla de nuevo</li><li>Guárdela de forma segura y no la comparta con nadie</li></ul></div><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>🚀 Siguientes pasos:</b><ul style="margin: 8px 0 0 16px;"><li>Copie la clave sk-xxx generada</li><li>Úsela en cualquier cliente compatible con OpenAI</li><li>¡Empiece a disfrutar de los servicios de IA!</li></ul></div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Haga clic en el botón "Crear"</p></div>'
      }
    },
    // AI account owner tour steps
    owner: {
      welcome: {
        title: 'Bienvenido, propietario de cuentas de IA',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">Como propietario de cuentas, usted aporta sus propias cuentas de Claude a este gateway y las gestiona por su cuenta.</p><p style="margin-bottom: 12px;"><b>Qué puede hacer:</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li><b>Proxies</b> - asigne a cada cuenta su propio proxy</li><li><b>Grupos</b> - organice sus cuentas en su propio grupo</li><li><b>Cuentas</b> - añada y autorice sus cuentas de Claude</li><li><b>Uso</b> - consulte el uso y la facturación por cuenta</li></ul><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Alcance:</b> solo ve sus propias cuentas, proxies, grupos y su uso. No puede ver a otros usuarios, sus claves de API ni los recursos de otros propietarios.</div><p style="color: #10b981; font-weight: 600;">Configuremos el proxy, el grupo y la cuenta en ese orden →</p></div>',
        nextBtn: 'Comenzar'
      },
      proxyManage: {
        title: 'Paso 1: Proxies',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Cada cuenta debe llegar al upstream a través de su propio proxy, así que empiece añadiendo el proxy de su primera cuenta.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Consejo:</b> un proxy por cuenta mantiene las cuentas aisladas entre sí.</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Proxies" en la barra lateral izquierda</p></div>'
      },
      createProxy: {
        title: 'Crear un proxy',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Añada el proxy que usará su primera cuenta.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Crear proxy"</p></div>'
      },
      proxyName: {
        title: '1. Nombre del proxy',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Use un nombre que indique a qué cuenta pertenece el proxy.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Ejemplo:</b> "claude-main-proxy"</div><p style="font-size: 13px; color: #6b7280;">Haga clic en "Siguiente" cuando termine</p></div>',
        nextBtn: 'Siguiente'
      },
      proxyProtocol: {
        title: '2. Protocolo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Seleccione el protocolo que usa su proxy.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Recomendado:</b><ul style="margin: 8px 0 0 16px;"><li><b>SOCKS5H (DNS remoto)</b> - los nombres de dominio se resuelven en el lado del proxy</li><li><b>HTTP</b> - ampliamente compatible</li></ul></div></div>',
        nextBtn: 'Siguiente'
      },
      proxyAddress: {
        title: '3. Host y puerto',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Introduzca la dirección y el puerto del servidor proxy. Si el proxy requiere autenticación, complete "Usuario (opcional)" y "Contraseña (opcional)" más abajo.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Solo direcciones públicas:</b> se rechazan los hosts privados, de loopback, de enlace local o que no se puedan resolver.</div></div>',
        nextBtn: 'Siguiente'
      },
      proxyFallback: {
        title: '4. Alternativa al vencer',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Elija qué ocurre con las cuentas de este proxy cuando se supere su fecha de "Validez".</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Recomendado:</b><ul style="margin: 8px 0 0 16px;"><li><b>Sin alternativa</b> - las cuentas permanecen en este proxy; renuévelo a tiempo</li><li><b>Proxy de respaldo</b> - las cuentas pasan a otro de sus proxies</li></ul></div><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>No use "Conexión directa":</b> las cuentas llegarían al upstream sin ningún proxy. Sus cuentas deben pasar siempre por un proxy.</div></div>',
        nextBtn: 'Siguiente'
      },
      proxySubmit: {
        title: 'Guardar proxy',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Revise los datos y cree el proxy.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Siguiente:</b> después de crear el proxy, crearemos su grupo.</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Crear"</p></div>'
      },
      groupManage: {
        title: 'Paso 2: Grupos',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Proxy creado.</b> Ahora cree un grupo que contenga sus cuentas.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Acerca de los grupos de propietario:</b><ul style="margin: 8px 0 0 16px;"><li>Las solicitudes enviadas a un grupo las atienden las cuentas que contiene</li><li>Sus grupos son siempre exclusivos</li><li>El administrador decide qué usuarios pueden usar su grupo</li></ul></div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Grupos" en la barra lateral izquierda</p></div>'
      },
      createGroup: {
        title: 'Crear un grupo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Cree el grupo al que pertenecerán sus cuentas.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Crear grupo"</p></div>'
      },
      groupName: {
        title: '1. Nombre del grupo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Dé al grupo un nombre fácil de identificar.</p><p style="font-size: 13px; color: #6b7280;">Haga clic en "Siguiente" cuando termine</p></div>',
        nextBtn: 'Siguiente'
      },
      groupPlatform: {
        title: '2. Plataforma',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Elija <b>Anthropic</b> para cuentas de Claude.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Nota:</b> la plataforma no se puede cambiar después de crear el grupo.</div></div>',
        nextBtn: 'Siguiente'
      },
      groupSubmit: {
        title: 'Guardar grupo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Cree el grupo.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Grupo exclusivo:</b> solo pueden usarlo los usuarios que asigne el administrador. Pida a su administrador que asigne usuarios cuando sus cuentas estén listas.</div><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Crear"</p></div>'
      },
      accountManage: {
        title: 'Paso 3: Cuentas',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;"><b>Grupo creado.</b> Ahora añada su cuenta de Claude usando el proxy y el grupo que acaba de crear.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Cuentas" en la barra lateral izquierda</p></div>'
      },
      createAccount: {
        title: 'Añadir una cuenta',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Empiece a añadir su primera cuenta de Claude.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Crear cuenta"</p></div>'
      },
      accountName: {
        title: '1. Nombre de la cuenta',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Establezca un nombre fácil de identificar, por ejemplo, que coincida con el nombre del proxy.</p><p style="font-size: 13px; color: #6b7280;">Haga clic en "Siguiente" cuando termine</p></div>',
        nextBtn: 'Siguiente'
      },
      accountPlatform: {
        title: '2. Plataforma',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Seleccione <b>Anthropic</b>.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Nota:</b> la plataforma debe coincidir con la de su grupo.</div></div>',
        nextBtn: 'Siguiente'
      },
      accountType: {
        title: '3. Tipo de cuenta',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Seleccione <b>Claude Code</b> (OAuth / Setup Token) para una cuenta con suscripción de Claude.</p></div>',
        nextBtn: 'Siguiente'
      },
      accountAddMethod: {
        title: '4. Método de alta',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Mantenga seleccionado <b>OAuth</b>. Autorizará la cuenta en el siguiente paso del diálogo.</p></div>',
        nextBtn: 'Siguiente'
      },
      accountWarmup: {
        title: '5. Interceptar solicitudes de calentamiento',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Las solicitudes de calentamiento, como la generación de títulos, reciben una respuesta simulada en lugar de consumir cuota del upstream.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Recomendado:</b> actívelo.</div></div>',
        nextBtn: 'Siguiente'
      },
      accountTlsFingerprint: {
        title: '6. Simulación de huella TLS',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Hace que las conexiones upstream presenten una huella TLS similar a la de un cliente.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Recomendado:</b> actívelo y mantenga el perfil predeterminado.</div></div>',
        nextBtn: 'Siguiente'
      },
      accountCustomBaseUrl: {
        title: '7. URL de relay personalizada',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Envía las solicitudes de esta cuenta a otro relay en lugar del upstream oficial.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Manténgalo desactivado:</b> las solicitudes deben ir al upstream oficial a través de su proxy.</div></div>',
        nextBtn: 'Siguiente'
      },
      accountProxy: {
        title: '8. Proxy (obligatorio)',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Seleccione el proxy que creó para esta cuenta.</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Importante:</b> no lo deje en "Sin proxy". Cada cuenta debe pasar por su propio proxy.</div></div>',
        nextBtn: 'Siguiente'
      },
      accountConcurrency: {
        title: '9. Concurrencia',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">El número máximo de solicitudes que esta cuenta atiende a la vez.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Recomendado:</b> 3-5 por cuenta.</div></div>',
        nextBtn: 'Siguiente'
      },
      accountPriority: {
        title: '10. Prioridad',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Las cuentas con valor más bajo se usan primero.</p><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Consejo:</b> asigne el mismo valor a todas las cuentas de un pool para que la carga se reparta de forma uniforme entre ellas.</div></div>',
        nextBtn: 'Siguiente'
      },
      accountGroups: {
        title: '11. Grupos',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Seleccione <b>su grupo</b> para que la cuenta pueda atender solicitudes.</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Nota:</b> una cuenta que no pertenece a ningún grupo nunca se usa.</div></div>',
        nextBtn: 'Siguiente'
      },
      accountSubmit: {
        title: 'Continuar con la autorización',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Revise la configuración y continúe con la autorización.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Siguiente"</p></div>'
      },
      accountAuthorize: {
        title: 'Autorizar la cuenta',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 10px;">En el diálogo: "Generar URL de autorización" → inicie sesión → pegue el código → "Completar autorización".</p><div style="padding: 8px 12px; background: #fef3c7; border-left: 3px solid #f59e0b; border-radius: 4px; font-size: 13px; margin-bottom: 10px;">Abra la URL de autorización en un navegador que use <b>el mismo proxy</b> que esta cuenta, para que inicie sesión y atienda solicitudes desde la misma dirección.</div><p style="font-size: 13px; color: #6b7280;">La guía continúa una vez creada la cuenta.</p></div>'
      },
      accountTest: {
        title: 'Probar la conexión',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Su cuenta ya aparece en la lista. Compruebe que funciona antes de que atienda tráfico.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Cómo:</b> en la fila de la cuenta haga clic en "Más" y elija "Probar conexión". "Ver estadísticas" en el mismo menú muestra el uso de esta cuenta.</div><p style="font-size: 13px; color: #6b7280;">Repita proxy → cuenta para cada cuenta adicional.</p></div>',
        nextBtn: 'Siguiente'
      },
      usageManage: {
        title: 'Paso 4: Uso',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Vea cómo se usan y facturan sus cuentas.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">→ Haga clic en "Uso" en la barra lateral izquierda</p></div>'
      },
      usageOverview: {
        title: 'Resumen de uso',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Totales de <b>solo sus cuentas</b> en el rango de tiempo seleccionado: solicitudes, tokens, costo y duración media.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Costo:</b> "Costo total" es lo que se cobró a los usuarios; el "Costo" en naranja se factura a sus cuentas.</div></div>',
        nextBtn: 'Siguiente'
      },
      usageBilling: {
        title: 'Facturación por solicitud',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Cada fila es una solicitud atendida por una de sus cuentas.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Pase el cursor sobre el icono de información de la columna de costo:</b><ul style="margin: 8px 0 0 16px;"><li><b>Facturado al usuario</b> - lo que se cobró al usuario</li><li><b>Facturado a la cuenta</b> - lo que se factura a su cuenta (tarifa de cuenta establecida por el administrador)</li></ul></div><div style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>Por cuenta:</b> filtre por cuenta aquí o use "Más" → "Ver estadísticas" en la página Cuentas.</div></div>',
        nextBtn: 'Siguiente'
      },
      finish: {
        title: 'Todo listo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Ha configurado un proxy, un grupo y una cuenta.</p><div style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>En este menú de usuario:</b><ul style="margin: 8px 0 0 16px;"><li><b>Reiniciar la guía de introducción</b> - vuelva a ejecutar esta guía</li><li><b>Guía del propietario</b> - la guía detallada para propietarios, si su administrador la ha proporcionado</li></ul></div></div>',
        nextBtn: 'Hecho'
      }
    },
    // User tour steps
    user: {
      welcome: {
        title: '👋 Bienvenido a Sub2API',
        description: '<div style="line-height: 1.8;"><p style="margin-bottom: 16px;">¡Hola! Bienvenido a la plataforma de servicios de IA Sub2API.</p><p style="margin-bottom: 12px;"><b>🎯 Inicio rápido:</b></p><ul style="margin-left: 20px; margin-bottom: 16px;"><li>🔑 Cree una clave de API</li><li>📋 Copie la clave en su aplicación</li><li>🚀 Empiece a usar los servicios de IA</li></ul><p style="color: #10b981; font-weight: 600;">Solo 1 minuto, empecemos →</p></div>',
        nextBtn: 'Comenzar 🚀',
        prevBtn: 'Omitir'
      },
      keyManage: {
        title: '🔑 Gestión de claves de API',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Gestione aquí todas sus claves de acceso a la API.</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 ¿Qué es una clave de API?</b><br/>Una clave de API es su credencial para acceder a los servicios de IA, como una llave que permite a su aplicación usar las capacidades de IA.</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Haga clic para entrar en la página de claves</p></div>'
      },
      createKey: {
        title: '➕ Crear una clave nueva',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Haga clic en el botón para crear su primera clave de API.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Consejo:</b> La clave solo se muestra una vez tras crearla; asegúrese de copiarla y guardarla</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Haga clic en "Crear clave"</p></div>'
      },
      keyName: {
        title: '✏️ Nombre de la clave',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Dé a su clave un nombre fácil de identificar.</p><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>💡 Ejemplos:</b> "Mi primera clave", "Para pruebas", etc.</p></div>',
        nextBtn: 'Siguiente'
      },
      keyGroup: {
        title: '🎯 Seleccionar grupo',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Seleccione el grupo de servicio que le asignó el administrador.</p><p style="padding: 8px 12px; background: #eff6ff; border-left: 3px solid #3b82f6; border-radius: 4px; font-size: 13px;"><b>📌 Información del grupo:</b><br/>Cada grupo puede tener distinta calidad de servicio y distintas tarifas de facturación; elija según sus necesidades.</p></div>',
        nextBtn: 'Siguiente'
      },
      keySubmit: {
        title: '🎉 Completar la creación',
        description: '<div style="line-height: 1.7;"><p style="margin-bottom: 12px;">Haga clic para confirmar y crear su clave de API.</p><div style="padding: 8px 12px; background: #fee2e2; border-left: 3px solid #ef4444; border-radius: 4px; font-size: 13px; margin-bottom: 12px;"><b>⚠️ Importante:</b><ul style="margin: 8px 0 0 16px;"><li>Copie la clave (sk-xxx) inmediatamente después de crearla</li><li>La clave solo se muestra una vez; si la pierde, tendrá que generarla de nuevo</li></ul></div><p style="padding: 8px 12px; background: #f0fdf4; border-left: 3px solid #10b981; border-radius: 4px; font-size: 13px;"><b>🚀 Cómo usarla:</b><br/>Configure la clave en cualquier cliente compatible con OpenAI (como ChatBox, OpenCat, etc.) ¡y empiece a usarla!</p><p style="margin-top: 12px; color: #10b981; font-weight: 600;">👉 Haga clic en el botón "Crear"</p></div>'
      }
    }
  },

  // Payment System
  payment: {
    title: 'Recargar / Suscripción',
    amountLabel: 'Importe',
    paymentAmount: 'Importe del pago',
    creditedBalance: 'Saldo acreditado',
    rechargeBonus: {
      creditedShort: 'Recibe {amount}',
      payShort: 'Paga {amount}',
      amountLabel: 'Bonificación',
      amountLabelWithPercent: 'Bonificación (+{percent}%)',
      discountLabelWithPercent: 'Descuento ({percent}% DTO.)',
    },
    quickAmounts: 'Importes rápidos',
    customAmount: 'Importe personalizado',
    enterAmount: 'Introduzca un importe',
    paymentMethod: 'Método de pago',
    fee: 'Comisión',
    actualPay: 'Pago real',
    createOrder: 'Confirmar pago',
    methods: {
      easypay: 'EasyPay',
      alipay: 'Alipay',
      wxpay: 'WeChat Pay',
      stripe: 'Stripe',
      airwallex: 'Airwallex',
      shop01: 'Alipay (pasarela de comercio)',
      card: 'Tarjeta',
      link: 'Link',
      alipay_direct: 'Alipay (directo)',
      wxpay_direct: 'WeChat Pay (directo)',
    },
    status: {
      pending: 'Pendiente',
      paid: 'Pagado',
      recharging: 'Recargando',
      completed: 'Completado',
      expired: 'Vencido',
      cancelled: 'Cancelado',
      failed: 'Fallido',
      refund_requested: 'Reembolso solicitado',
      refunding: 'Reembolsando',
      refund_pending: 'Reembolso pendiente',
      refunded: 'Reembolsado',
      partially_refunded: 'Reembolsado parcialmente',
      refund_failed: 'Reembolso fallido',
    },
    qr: {
      scanToPay: 'Escanee para pagar',
      scanAlipay: 'Pago QR con Alipay',
      scanWxpay: 'Pago QR con WeChat',
      scanAlipayHint: 'Abra Alipay en su teléfono y escanee el código QR para pagar',
      scanWxpayHint: 'Abra WeChat en su teléfono y escanee el código QR para pagar',
      payInNewWindow: 'Complete el pago en la nueva ventana',
      payInNewWindowHint: 'La página de pago se ha abierto en una nueva ventana. Complete allí el pago y vuelva a esta página.',
      openPayWindow: 'Volver a abrir la página de pago',
      openCashier: 'Abrir la página de pago',
      exactAmountLabel: 'Pague',
      exactAmountNote: 'Pague el importe exacto (incluidos los decimales); de lo contrario, el pago no podrá acreditarse automáticamente',
      copyAmount: 'Copiar importe',
      amountCopied: 'Importe copiado',
      qrImageAlt: 'Código QR de pago',
      qrImageSaveHint: 'Mantenga pulsado para guardar el código QR y, en Alipay, abra Escanear → selecciónelo del álbum; pague el importe exacto',
      expiresIn: 'Vence en',
      expired: 'Pedido vencido',
      expiredDesc: 'Este pedido ha vencido. Cree uno nuevo.',
      cancelled: 'Pedido cancelado',
      cancelledDesc: 'Ha cancelado este pago.',
      waitingPayment: 'Esperando el pago...',
      cancelOrder: 'Cancelar pedido',
      alipayOpening: 'Abriendo Alipay',
      alipayContinueInApp: 'Complete el pago en Alipay',
      alipayWaitingHint: 'El servidor confirmará el pago y actualizará esta página automáticamente',
      alipayFallbackTitle: 'Alipay no se abrió',
      alipayFallbackHint: 'Intente abrir Alipay de nuevo, o guarde el código QR y escanéelo desde el álbum de fotos en Alipay',
      reopenAlipay: 'Abrir Alipay de nuevo',
      saveQRCode: 'Guardar código QR',
      alipaySaveAndScanHint: 'Guarde el código QR, abra Escanear en Alipay y selecciónelo de su álbum de fotos',
    },
    orders: {
      title: 'Mis pedidos',
      empty: 'Aún no hay pedidos',
      orderId: 'ID del pedido',
      orderNo: 'N.º de pedido',
      amount: 'Importe',
      payAmount: 'Pagado',
      creditedAmount: 'Importe acreditado',
      bonusAmount: 'Bonificación',
      bonusIncluded: 'incl. bonificación de {amount}',
      fee: 'Comisión',
      baseAmount: 'Importe base',
      includedInPayAmount: 'incluido en el importe pagado',
      status: 'Estado',
      paymentMethod: 'Método de pago',
      createdAt: 'Creado',
      cancel: 'Cancelar pedido',
      userId: 'ID de usuario',
      orderType: 'Tipo de pedido',
      actions: 'Acciones',
      requestRefund: 'Solicitar reembolso',
    },
    result: {
      success: 'Pago realizado correctamente',
      subscriptionSuccess: 'Suscripción realizada correctamente',
      processing: 'Procesando el pago',
      processingHint: 'La confirmación del pago sigue pendiente. Esta página se actualizará automáticamente.',
      failed: 'Error en el pago',
      backToRecharge: 'Volver a recargar',
      viewOrders: 'Ver pedidos',
    },
    currentBalance: 'Saldo actual',
    groupFallback: 'Grupo #{id}',
    rechargeAccount: 'Cuenta a recargar',
    activeSubscription: 'Suscripción activa',
    noActiveSubscription: 'No hay suscripción activa',
    tabTopUp: 'Recargar',
    tabSubscribe: 'Suscribirse',
    noPlans: 'No hay planes de suscripción disponibles',
    notAvailable: 'La recarga no está disponible actualmente',
    billingUnavailable: 'Actualmente no están disponibles ni la recarga ni las suscripciones. Póngase en contacto con el administrador.',
    confirmSubscription: 'Confirmar suscripción',
    confirmCancel: '¿Seguro que desea cancelar este pedido?',
    amountTooLow: 'El importe mínimo es {min}',
    amountTooHigh: 'El importe máximo es {max}',
    amountNoMethod: 'No hay ningún método de pago disponible para este importe',
    rechargeRatePreview: 'Tasa actual: 1 {currency} = {usd} USD',
    refundReason: 'Motivo del reembolso',
    refundReasonPlaceholder: 'Describa el motivo del reembolso',
    stripeLoadFailed: 'No se pudo cargar el componente de pago. Actualice la página e inténtelo de nuevo.',
    stripeMissingParams: 'Falta el ID del pedido o el client secret',
    stripeNotConfigured: 'Stripe no está configurado',
    airwallexLoadFailed: 'No se pudo cargar el componente de pago de Airwallex. Actualice la página e inténtelo de nuevo.',
    airwallexMissingParams: 'Faltan parámetros de pago de Airwallex',
    errors: {
      tooManyPending: 'Demasiados pedidos pendientes (máx. {max}). Complete o cancele primero los pedidos existentes.',
      cancelRateLimited: 'Demasiadas cancelaciones. Inténtelo de nuevo más tarde.',
      wechatH5NotAuthorized: 'Este comercio no ha habilitado el pago H5 de WeChat. Abra esta página en WeChat para continuar.',
      wechatPaymentMpNotConfigured: 'Este sitio no ha completado la configuración de pago MP/JSAPI de WeChat, por lo que el pago dentro de WeChat no está disponible ahora mismo.',
      wechatJsapiUnavailable: 'No se pudo invocar el pago de WeChat en el entorno actual. Vuelva a abrir esta página dentro de WeChat e inténtelo de nuevo.',
      wechatJsapiFailed: 'El pago de WeChat no se completó. Intente invocarlo de nuevo o cambie al pago con QR.',
      wechatUnavailable: 'El pago de WeChat no está disponible temporalmente. Inténtelo de nuevo más tarde.',
      wechatOpenInWeChatHint: 'Abra la página actual dentro de WeChat o cambie al pago con QR de WeChat en el escritorio.',
      wechatScanOnDesktopHint: 'En el escritorio, use Escanear de WeChat para pagar; en el móvil, vuelva a abrir la página actual dentro de WeChat.',
      wechatSwitchBrowserHint: 'Cambie al pago con QR de WeChat en el escritorio o vuelva a abrir esta página en un navegador externo e inténtelo de nuevo.',
      mobilePaymentFallbackToQr: 'Este comercio no ha habilitado el pago móvil. El flujo se ha cambiado automáticamente al pago con QR.',
      alipayDesktopUnavailable: 'El flujo de Alipay para escritorio no pudo generar un código QR.',
      alipayDesktopQrHint: 'Alipay para escritorio debería mostrar un código QR. Actualice e inténtelo de nuevo, o asegúrese de que la página de pago no se haya bloqueado.',
      alipayMobileUnavailable: 'Esta página no pudo transferir el pago a Alipay.',
      alipayMobileOpenHint: 'Permita que la página actual abra la aplicación de Alipay o inténtelo de nuevo desde el navegador del sistema.',
      // Structured error codes (reason strings from backend ApplicationError)
      PAYMENT_DISABLED: 'El sistema de pagos está desactivado.',
      USER_INACTIVE: 'Su cuenta está desactivada.',
      BALANCE_PAYMENT_DISABLED: 'La recarga de saldo se ha desactivado.',
      INVALID_AMOUNT: 'Importe no válido.',
      INVALID_INPUT: 'Solicitud no válida.',
      PLAN_NOT_AVAILABLE: 'El plan no existe o ya no está disponible.',
      GROUP_NOT_FOUND: 'El grupo de suscripción ya no está disponible.',
      GROUP_TYPE_MISMATCH: 'El grupo no es de tipo suscripción.',
      TOO_MANY_PENDING: 'Demasiados pedidos pendientes (máx. {max}). Complete o cancele primero los pedidos existentes.',
      DAILY_LIMIT_EXCEEDED: 'Se alcanzó el límite diario de recarga. Restante: {remaining}.',
      PAYMENT_GATEWAY_ERROR: 'El método de pago no está disponible.',
      NO_AVAILABLE_INSTANCE: 'No hay ningún canal de pago disponible en este momento.',
      PAYMENT_PROVIDER_MISCONFIGURED: 'El proveedor de pago está mal configurado. Póngase en contacto con un administrador.',
      WXPAY_CONFIG_MISSING_KEY: 'Falta una clave obligatoria en la configuración de WeChat Pay: {key}.',
      WXPAY_CONFIG_INVALID_KEY_LENGTH: 'La longitud de {key} de WeChat Pay no es válida (se esperaban {expected} bytes, se obtuvieron {actual}).',
      WXPAY_CONFIG_INVALID_KEY: '{key} de WeChat Pay tiene un formato incorrecto. Asegúrese de haber copiado el contenido PEM completo.',
      PENDING_ORDERS: 'Este proveedor tiene pedidos pendientes. Espere a que se completen antes de hacer cambios.',
      PAYMENT_PROVIDER_CONFLICT: 'Otra instancia de proveedor activada ya atiende este método de pago. Desactívela antes de continuar.',
      CANCEL_RATE_LIMITED: 'Demasiadas cancelaciones. Inténtelo de nuevo más tarde.',
      NOT_FOUND: 'Pedido no encontrado.',
      FORBIDDEN: 'No tiene permiso para este pedido.',
      CONFLICT: 'El estado del pedido ha cambiado. Actualice la página.',
      INVALID_ORDER_TYPE: 'Solo los pedidos de saldo pueden solicitar un reembolso.',
      INVALID_STATUS: 'El estado actual del pedido no permite esta operación.',
      BALANCE_NOT_ENOUGH: 'El importe del reembolso supera el saldo.',
      REFUND_AMOUNT_EXCEEDED: 'El importe del reembolso supera el importe de la recarga.',
      REFUND_FAILED: 'Error en el reembolso.',
    },
    airwallexPay: 'Pago con Airwallex',
    stripePay: 'Pagar ahora',
    stripeSuccessProcessing: 'Pago realizado correctamente; procesando su pedido...',
    stripePopup: {
      redirecting: 'Redirigiendo a la página de pago...',
      loadingQr: 'Cargando el código QR de WeChat Pay...',
      timeout: 'Se agotó el tiempo de espera de las credenciales de pago; inténtelo de nuevo',
      qrFailed: 'No se pudo obtener el código QR de WeChat Pay',
    },
    subscribeNow: 'Suscribirse ahora',
    renewNow: 'Renovar',
    selectPlan: 'Seleccionar plan',
    planFeatures: 'Características',
    planCard: {
      rate: 'Tarifa',
      peakRate: 'Tarifa en hora punta',
      dailyLimit: 'Diario',
      weeklyLimit: 'Semanal',
      monthlyLimit: 'Mensual',
      quota: 'Cuota',
      unlimited: 'Ilimitado',
      models: 'Modelos',
    },
    days: 'días',
    weeks: 'semanas',
    months: 'meses',
    years: 'años',
    oneMonth: '1 mes',
    oneYear: '1 año',
    perMonth: 'mes',
    perYear: 'año',
    admin: {
      tabs: {
        overview: 'Resumen',
        orders: 'Pedidos',
        channels: 'Canales',
        plans: 'Planes',
      },
      todayRevenue: 'Ingresos de hoy',
      totalRevenue: 'Ingresos totales',
      todayOrders: 'Pedidos de hoy',
      orderCount: 'Número de pedidos',
      avgAmount: 'Importe medio',
      revenue: 'Ingresos',
      dailyRevenue: 'Ingresos diarios',
      paymentDistribution: 'Distribución de pagos',
      colUser: 'Usuario',
      topUsers: 'Usuarios principales',
      noData: 'Sin datos',
      days: 'días',
      weeks: 'semanas',
      months: 'meses',
      searchOrders: 'Buscar pedidos...',
      allStatuses: 'Todos los estados',
      allPaymentTypes: 'Todos los tipos de pago',
      allOrderTypes: 'Todos los tipos de pedido',
      orderDetail: 'Detalle del pedido',
      orderType: 'Tipo de pedido',
      orders: 'Pedidos',
      balanceOrder: 'Recarga de saldo',
      subscriptionOrder: 'Suscripción',
      paidAt: 'Pagado el',
      completedAt: 'Completado el',
      expiresAt: 'Vence el',
      feeRate: 'Tasa de comisión',
      refund: 'Reembolso',
      refundOrder: 'Reembolsar pedido',
      refundAmount: 'Importe del reembolso',
      maxRefundable: 'Máximo reembolsable',
      refundReason: 'Motivo del reembolso',
      refundReasonPlaceholder: 'Introduzca el motivo del reembolso',
      confirmRefund: 'Confirmar reembolso',
      refundSuccess: 'Reembolso realizado correctamente',
      refundPending: 'Reembolso pendiente de confirmación de la pasarela',
      queryRefundStatus: 'Consultar estado del reembolso',
      refundInfo: 'Información del reembolso',
      refundEnabled: 'Reembolso habilitado',
      allowUserRefund: 'Permitir reembolso al usuario',
      alreadyRefunded: 'Ya reembolsado',
      deductBalance: 'Descontar saldo',
      deductBalanceHint: 'Restar el importe recargado del saldo del usuario',
      userBalance: 'Saldo del usuario',
      orderAmount: 'Importe del pedido',
      insufficientBalance: 'Saldo insuficiente: se descontará hasta $0',
      noDeduction: 'NO se descontará el saldo del usuario',
      forceRefund: 'Forzar reembolso (ignorar la comprobación de saldo)',
      orderCancelled: 'Pedido cancelado',
      retry: 'Reintentar',
      retrySuccess: 'Reintento correcto',
      approveRefund: 'Aprobar reembolso',
      retryRefund: 'Reintentar reembolso',
      refundRequestInfo: 'Información de la solicitud de reembolso',
      refundRequestedAt: 'Solicitado el',
      refundRequestedBy: 'Solicitado por',
      refundRequestReason: 'Motivo de la solicitud',
      auditLogs: 'Registros de auditoría',
      operator: 'Operador',
      channelName: 'Nombre del canal',
      channelDescription: 'Descripción del canal',
      createChannel: 'Crear canal',
      editChannel: 'Editar canal',
      deleteChannel: 'Eliminar canal',
      deleteChannelConfirm: '¿Seguro que desea eliminar este canal?',
      planName: 'Nombre del plan',
      planDescription: 'Descripción del plan',
      createPlan: 'Crear plan',
      editPlan: 'Editar plan',
      deletePlan: 'Eliminar plan',
      deletePlanConfirm: '¿Seguro que desea eliminar este plan?',
      originalPrice: 'Precio original',
      price: 'Precio',
      currency: 'Etiqueta de moneda',
      currencyPlaceholder: 'p. ej., USD / NZD / CNY',
      currencyHint: 'Código de moneda ISO de 3 letras que se muestra junto al precio, solo informativo; déjelo vacío para ocultarlo; no afecta a la facturación',
      subscriptionCnyPayPreview: 'Vista previa del cargo en el canal CNY: {amount}',
      subscriptionCnyPayPreviewWithFee: '(con comisión del {feeRate}% incluida: {total})',
      validity: 'Validez',
      validityUnit: 'Unidad de validez',
      sortOrder: 'Orden',
      forSale: 'A la venta',
      onSale: 'A la venta',
      offSale: 'Retirado',
      group: 'Grupo',
      groupId: 'ID del grupo',
      features: 'Características',
      featuresHint: 'Una característica por línea',
      featuresPlaceholder: 'Introduzca las características del plan...',
      providerManagement: 'Gestión de proveedores',
      providerManagementDesc: 'Gestione las instancias de proveedores de pago',
      createProvider: 'Crear proveedor',
      editProvider: 'Editar proveedor',
      deleteProvider: 'Eliminar proveedor',
      deleteProviderConfirm: '¿Seguro que desea eliminar este proveedor?',
      providerName: 'Nombre del proveedor',
      providerKey: 'Clave del proveedor',
      selectProviderKey: 'Seleccionar clave del proveedor',
      providerConfig: 'Configuración del proveedor',
      noProviders: 'No hay proveedores configurados',
      noProvidersHint: 'Cree una instancia de proveedor para empezar a aceptar pagos',
      supportedTypes: 'Tipos de pago compatibles',
      supportedTypesHint: 'Seleccione los tipos de pago que admite este proveedor',
      rateMultiplier: 'Multiplicador de tarifa',
      dashboardTitle: 'Panel de pagos',
      dashboardDesc: 'Análisis y estadísticas de pedidos de recarga',
      daySuffix: 'd',
      paymentConfigTitle: 'Configuración de pagos',
      paymentConfigDesc: 'Configure los proveedores de pago y sus ajustes',
      plansPageTitle: 'Planes de suscripción',
      plansPageDesc: 'Gestione la configuración de los planes de suscripción',
      tabPlanConfig: 'Configuración de planes',
      tabUserSubs: 'Suscripciones de usuarios',
      selectGroup: 'Seleccione un grupo',
      groupRequired: 'Seleccione un grupo de suscripción',
      priceRequired: 'El precio debe ser mayor que 0',
      validityRequired: 'La validez debe ser mayor que 0',
      groupMissing: 'No encontrado',
      groupInfo: 'Información del grupo',
      platform: 'Plataforma',
      rateMultiplierLabel: 'Tarifa',
      dailyLimit: 'Límite diario',
      weeklyLimit: 'Límite semanal',
      monthlyLimit: 'Límite mensual',
      unlimited: 'Ilimitado',
      searchUserSubs: 'Buscar suscripciones de usuarios...',
      daily: 'D',
      weekly: 'S',
      monthly: 'M',
      subsStatus: {
        active: 'Activa',
        expired: 'Vencida',
        revoked: 'Revocada',
      },
    },
  },

}
