<template>
  <div class="min-w-0" :data-testid="`account-health-now-${item.id}`" :data-health="health" :data-reason="reason.kind">
    <p class="flex items-center gap-1.5 text-sm font-medium" :class="ACCOUNT_HEALTH_TONE_TEXT[tone]">
      <span class="h-2 w-2 flex-shrink-0 rounded-full" :class="ACCOUNT_HEALTH_TONE_DOT[tone]" aria-hidden="true" />
      <span class="truncate">{{ label }}</span>
    </p>
    <p
      v-if="reasonText"
      class="mt-0.5 text-xs leading-snug text-gray-500 dark:text-gray-400"
      :class="reason.kind === 'error' ? 'line-clamp-2 break-words' : 'truncate'"
      :title="reasonTitle"
    >
      {{ reasonText }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AccountHealthItem, AccountHealthRange } from '@/api/admin/accountHealth'
import { formatCountdown, formatDateTime } from '@/utils/format'
import {
  ACCOUNT_HEALTH_TONE,
  ACCOUNT_HEALTH_TONE_DOT,
  ACCOUNT_HEALTH_TONE_TEXT,
  deriveAccountHealth,
  deriveAccountHealthReason
} from '@/views/admin/accountHealthStatus'
import { formatPercent } from '@/views/admin/accountHealthFormat'

// The account's state right now, with the one reason that explains it.
const props = defineProps<{ item: AccountHealthItem; range: AccountHealthRange }>()
const { t } = useI18n()

const health = computed(() => deriveAccountHealth(props.item))
const reason = computed(() => deriveAccountHealthReason(props.item))
const tone = computed(() => ACCOUNT_HEALTH_TONE[health.value])

const label = computed(() => {
  const r = reason.value
  if (r.kind === 'rate_limit' || r.kind === 'overload' || r.kind === 'cooldown') return t(`admin.accountHealth.now.${r.kind}`)
  return t(`admin.accountHealth.now.${health.value}`)
})

const windowLabel = computed(() => t(`admin.accountHealth.health.range.${props.range}`))

const reasonText = computed(() => {
  const r = reason.value
  switch (r.kind) {
    case 'error':
      return r.message || t('admin.accountHealth.reason.errorFallback')
    case 'paused':
      return r.inactive ? t('admin.accountHealth.reason.inactive') : t('admin.accountHealth.reason.unschedulable')
    case 'rate_limit':
    case 'overload':
    case 'cooldown': {
      const left = formatCountdown(r.until)
      return left ? t('admin.accountHealth.reason.backIn', { time: left }) : t('admin.accountHealth.reason.backSoon')
    }
    case 'error_rate':
      return t('admin.accountHealth.reason.errorRate', { rate: formatPercent(r.rate), window: windowLabel.value })
    case 'no_traffic':
      return t('admin.accountHealth.reason.noTraffic', { window: windowLabel.value })
    default:
      return ''
  }
})

const reasonTitle = computed(() => {
  const r = reason.value
  if ((r.kind === 'rate_limit' || r.kind === 'overload' || r.kind === 'cooldown') && r.until) return formatDateTime(r.until)
  return reasonText.value
})
</script>
