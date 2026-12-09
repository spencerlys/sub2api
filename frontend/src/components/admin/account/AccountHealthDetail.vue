<template>
  <div class="text-sm" :data-testid="`account-health-detail-${item.id}`">
    <p class="mb-3 text-xs text-gray-500 dark:text-gray-400">{{ rangeLabel }}</p>
    <dl class="grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-3 xl:grid-cols-6">
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.requests') }}</dt>
        <dd class="tabular-nums text-gray-900 dark:text-gray-100">{{ formatNumberLocaleString(item.requests_ok) }}</dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.errorRate') }}</dt>
        <dd class="tabular-nums" :class="errorRateClass" :data-testid="`account-health-error-rate-${item.id}`">
          {{ formatPercent(item.error_rate) }}
          <span class="text-xs text-gray-500 dark:text-gray-400">
            {{ formatNumberLocaleString(item.errors_total) }} {{ t('admin.accountHealth.health.errors').toLowerCase() }}
          </span>
        </dd>
      </div>
      <div class="col-span-2 sm:col-span-1 xl:col-span-2">
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.errorsByType') }}</dt>
        <dd v-if="categories.length" class="mt-1" :data-testid="`account-health-breakdown-${item.id}`">
          <div class="flex h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700" aria-hidden="true">
            <span v-for="c in categories" :key="c.key" :class="CATEGORY_BAR[c.key]" :style="{ width: `${c.share * 100}%` }" />
          </div>
          <ul class="mt-1.5 flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-gray-600 dark:text-gray-300">
            <li v-for="c in categories" :key="c.key" class="flex items-center gap-1">
              <span class="h-1.5 w-1.5 rounded-full" :class="CATEGORY_BAR[c.key]" aria-hidden="true" />
              {{ t(`admin.accountHealth.errorCategory.${c.key}`) }}
              <span class="tabular-nums text-gray-900 dark:text-gray-100">{{ formatNumberLocaleString(c.count) }}</span>
            </li>
          </ul>
        </dd>
        <dd v-else class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.noErrors') }}</dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.ttft') }}</dt>
        <dd class="tabular-nums text-gray-900 dark:text-gray-100">
          {{ item.ttft_p50_ms === null ? '-' : t('admin.accountHealth.health.ttftValue', { p50: formatMs(item.ttft_p50_ms), p95: formatMs(item.ttft_p95_ms) }) }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.duration') }}</dt>
        <dd class="tabular-nums text-gray-900 dark:text-gray-100">{{ formatMs(item.duration_p50_ms) }}</dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.lastSuccess') }}</dt>
        <dd class="text-gray-900 dark:text-gray-100" :title="formatDateTime(item.last_success_at)">
          {{ item.last_success_at ? formatRelativeTime(item.last_success_at) : t('admin.accountHealth.health.never') }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.lastError') }}</dt>
        <dd v-if="item.last_error_at" class="text-gray-900 dark:text-gray-100" :title="formatDateTime(item.last_error_at)">
          {{ formatRelativeTime(item.last_error_at) }}
          <span v-if="item.last_error_category" class="text-xs text-gray-500 dark:text-gray-400">
            {{ t(`admin.accountHealth.errorCategory.${item.last_error_category}`) }}<template v-if="item.last_error_status">, {{ item.last_error_status }}</template>
          </span>
        </dd>
        <dd v-else class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.never') }}</dd>
      </div>
      <div class="col-span-2 sm:col-span-1 xl:col-span-2">
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.tokens') }}</dt>
        <dd class="tabular-nums text-gray-900 dark:text-gray-100">
          {{ formatCount(item.tokens_in) }} / {{ formatCount(item.tokens_out) }} / {{ formatCount(item.tokens_cache) }}
        </dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.officialCost') }}</dt>
        <dd class="tabular-nums text-gray-900 dark:text-gray-100" :data-testid="`account-health-official-${item.id}`">{{ money(item.official_cost) }}</dd>
      </div>
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.earnings') }}</dt>
        <dd class="tabular-nums text-gray-900 dark:text-gray-100" :data-testid="`account-health-earnings-${item.id}`">{{ money(item.earnings) }}</dd>
      </div>
      <template v-if="!isOwner">
        <div>
          <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.billed') }}</dt>
          <dd class="tabular-nums text-gray-900 dark:text-gray-100" :data-testid="`account-health-billed-${item.id}`">{{ money(item.cost) }}</dd>
        </div>
        <div>
          <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.health.accountCost') }}</dt>
          <dd class="tabular-nums text-gray-900 dark:text-gray-100">{{ money(item.account_cost) }}</dd>
        </div>
      </template>
    </dl>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ACCOUNT_HEALTH_ERROR_CATEGORIES,
  type AccountHealthErrorCategory,
  type AccountHealthItem
} from '@/api/admin/accountHealth'
import { formatDateTime, formatNumberLocaleString, formatRelativeTime } from '@/utils/format'
import { formatPreciseUSD } from '@/utils/preciseMoney'
import { ACCOUNT_HEALTH_THRESHOLDS } from '@/views/admin/accountHealthStatus'
import { formatCount, formatMs, formatPercent } from '@/views/admin/accountHealthFormat'

// Health for the selected detail window. Secondary to the usage matrix, so it
// only opens on request. Owners never get billed amounts or account cost.
const props = defineProps<{ item: AccountHealthItem; rangeLabel: string; isOwner: boolean }>()
const { t } = useI18n()

// Cents, like the matrix and settlement; sub-cent amounts keep their precision.
function money(value: number | null | undefined): string {
  const v = value ?? 0
  if (v !== 0 && Math.abs(v) < 0.01) return formatPreciseUSD(v)
  return `${v < 0 ? '-' : ''}$${Math.abs(v).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

const CATEGORY_BAR: Record<AccountHealthErrorCategory, string> = {
  rate_limit: 'bg-amber-500',
  overloaded: 'bg-orange-500',
  auth: 'bg-red-500',
  upstream_5xx: 'bg-rose-400',
  timeout: 'bg-sky-500',
  other: 'bg-gray-400'
}

const categories = computed(() => {
  const total = props.item.errors_total || 0
  return ACCOUNT_HEALTH_ERROR_CATEGORIES.map((key) => ({ key, count: props.item.errors?.[key] ?? 0 }))
    .filter((c) => c.count > 0)
    .map((c) => ({ ...c, share: total > 0 ? c.count / total : 0 }))
})

const errorRateClass = computed(() => {
  const row = props.item
  const sample = row.requests_ok + row.errors_total
  if (sample < ACCOUNT_HEALTH_THRESHOLDS.MIN_SAMPLE) return 'text-gray-900 dark:text-gray-100'
  if (row.error_rate >= ACCOUNT_HEALTH_THRESHOLDS.FAILING_ERROR_RATE) return 'font-medium text-red-600 dark:text-red-400'
  if (row.error_rate >= ACCOUNT_HEALTH_THRESHOLDS.DEGRADED_ERROR_RATE) return 'font-medium text-amber-600 dark:text-amber-400'
  return 'text-gray-900 dark:text-gray-100'
})
</script>
