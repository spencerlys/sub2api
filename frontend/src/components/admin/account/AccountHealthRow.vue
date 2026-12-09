<template>
  <li :data-testid="`account-health-row-${item.id}`" :data-condition="condition">
    <button
      type="button"
      class="flex w-full items-center gap-3 py-3 pr-4 text-left transition-colors hover:bg-gray-50 focus:outline-none focus-visible:bg-gray-50 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-500 dark:hover:bg-dark-700/40 dark:focus-visible:bg-dark-700/40 sm:pr-6"
      :class="indent ? 'pl-11 sm:pl-12' : 'pl-4 sm:pl-6'"
      :aria-expanded="open"
      :data-testid="`account-health-toggle-${item.id}`"
      @click="open = !open"
    >
      <span class="min-w-0 flex-1">
        <span class="block truncate font-medium text-gray-900 dark:text-white" :title="item.name">{{ item.name }}</span>
        <span class="mt-0.5 flex items-center gap-1.5 text-sm" :class="CONDITION_TEXT[condition]" :data-testid="`account-health-status-${item.id}`">
          <span class="h-2 w-2 flex-shrink-0 rounded-full" :class="CONDITION_DOT[condition]" aria-hidden="true" />
          {{ t(`admin.accountHealth.status.${condition}`) }}
        </span>
      </span>
      <span
        class="flex-shrink-0 tabular-nums"
        :class="usage > 0 ? 'font-medium text-gray-900 dark:text-white' : 'text-gray-400 dark:text-gray-500'"
        :data-testid="`account-health-usage-${item.id}`"
      >
        {{ formatMoney(usage) }}
      </span>
      <Icon
        :name="open ? 'chevronUp' : 'chevronDown'"
        size="sm"
        class="flex-shrink-0 text-gray-400 dark:text-gray-500"
        aria-hidden="true"
      />
    </button>

    <div
      v-if="open"
      class="space-y-4 pb-4 pr-4 text-sm sm:pr-6"
      :class="indent ? 'pl-11 sm:pl-12' : 'pl-4 sm:pl-6'"
      :data-testid="`account-health-details-${item.id}`"
    >
      <p v-if="noteText" class="text-gray-700 dark:text-gray-200" :data-testid="`account-health-note-${item.id}`">{{ noteText }}</p>

      <dl class="grid max-w-xs grid-cols-[1fr_auto] gap-x-8 gap-y-1" :data-testid="`account-health-periods-${item.id}`">
        <template v-for="p in USAGE_PERIODS" :key="p">
          <dt :class="p === period ? 'font-medium text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400'">
            {{ t(`admin.accountHealth.period.${p}`) }}
          </dt>
          <dd
            class="text-right tabular-nums"
            :class="p === period ? 'font-medium text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300'"
            :data-testid="`account-health-period-${item.id}-${p}`"
          >
            {{ formatMoney(usageIn(item, p)) }}
          </dd>
        </template>
      </dl>

      <div
        v-if="technical"
        class="rounded-lg border border-gray-100 p-3 dark:border-dark-700"
        :data-testid="`account-health-technical-${item.id}`"
      >
        <p class="mb-2 text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.title') }}</p>
        <dl class="grid grid-cols-1 gap-x-4 gap-y-1.5 text-xs sm:grid-cols-[9rem_1fr]">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.account') }}</dt>
          <dd class="flex flex-wrap items-center gap-2 text-gray-900 dark:text-gray-100">
            <span class="tabular-nums">#{{ item.id }}</span>
            <PlatformTypeBadge :platform="item.platform as AccountPlatform" :type="item.type as AccountType" />
          </dd>

          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.status') }}</dt>
          <dd class="text-gray-900 dark:text-gray-100" :data-testid="`account-health-raw-status-${item.id}`">
            {{ item.status }}<template v-if="!item.schedulable">, {{ t('admin.accountHealth.technical.schedulingOff') }}</template>
          </dd>

          <template v-if="heldBack">
            <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.heldBackUntil') }}</dt>
            <dd class="text-gray-900 dark:text-gray-100">
              {{ formatDateTime(heldBack.until) }} ({{ t(`admin.accountHealth.technical.heldBack.${heldBack.cause}`) }})
            </dd>
          </template>

          <template v-if="item.error_message">
            <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.errorMessage') }}</dt>
            <dd class="break-words font-mono text-gray-900 dark:text-gray-100" :data-testid="`account-health-error-message-${item.id}`">
              {{ item.error_message }}
            </dd>
          </template>

          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.requests') }}</dt>
          <dd class="tabular-nums text-gray-900 dark:text-gray-100" :data-testid="`account-health-requests-${item.id}`">
            {{
              t('admin.accountHealth.technical.requestsValue', {
                ok: formatNumberLocaleString(item.requests_ok),
                failed: formatNumberLocaleString(item.errors_total),
                rate: formatPercent(item.error_rate)
              })
            }}
          </dd>

          <template v-if="failures.length">
            <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.failuresByType') }}</dt>
            <dd class="text-gray-900 dark:text-gray-100" :data-testid="`account-health-failures-${item.id}`">
              {{ failures.map((f) => `${t(`admin.accountHealth.errorCategory.${f.key}`)} ${formatNumberLocaleString(f.count)}`).join(', ') }}
            </dd>
          </template>

          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.lastSuccess') }}</dt>
          <dd class="text-gray-900 dark:text-gray-100" :title="formatDateTime(item.last_success_at)">
            {{ item.last_success_at ? formatRelativeTime(item.last_success_at) : t('admin.accountHealth.technical.none') }}
          </dd>

          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.technical.lastError') }}</dt>
          <dd class="text-gray-900 dark:text-gray-100" :title="formatDateTime(item.last_error_at)">
            <template v-if="item.last_error_at">
              {{ formatRelativeTime(item.last_error_at) }}
              <template v-if="item.last_error_category">
                ({{ t(`admin.accountHealth.errorCategory.${item.last_error_category}`)
                }}<template v-if="item.last_error_status">, HTTP {{ item.last_error_status }}</template>)
              </template>
            </template>
            <template v-else>{{ t('admin.accountHealth.technical.none') }}</template>
          </dd>
        </dl>
      </div>
    </div>
  </li>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ACCOUNT_HEALTH_ERROR_CATEGORIES, type AccountHealthItem } from '@/api/admin/accountHealth'
import PlatformTypeBadge from '@/components/common/PlatformTypeBadge.vue'
import Icon from '@/components/icons/Icon.vue'
import type { AccountPlatform, AccountType } from '@/types'
import { formatDateTime, formatNumberLocaleString, formatRelativeTime } from '@/utils/format'
import {
  USAGE_PERIODS,
  formatMoney,
  formatPercent,
  formatResumeTime,
  usageIn,
  type UsagePeriod
} from '@/views/admin/accountHealthFormat'
import { CONDITION_DOT, CONDITION_TEXT, accountCondition, accountNote } from '@/views/admin/accountHealthStatus'

// One account: status word, name and usage for the chosen period. Opening it
// shows the reason in one sentence and the usage per period; admins also get
// the technical details they need to troubleshoot it.
const props = defineProps<{
  item: AccountHealthItem
  period: UsagePeriod
  /** Admins only: show the technical details when open. */
  technical?: boolean
  /** Line up with a group header's label. */
  indent?: boolean
}>()

const { t, locale } = useI18n()
const open = ref(false)

const condition = computed(() => accountCondition(props.item))
const usage = computed(() => usageIn(props.item, props.period))

const noteText = computed(() => {
  const note = accountNote(props.item)
  switch (note.kind) {
    case 'fault':
      return t(`admin.accountHealth.note.${note.fault}`)
    case 'paused':
      return t('admin.accountHealth.note.paused')
    case 'resting': {
      const time = formatResumeTime(note.until, String(locale?.value || 'en'))
      return time ? t(`admin.accountHealth.note.${note.cause}At`, { time }) : t(`admin.accountHealth.note.${note.cause}Soon`)
    }
    default:
      return ''
  }
})

// Shown to admins whatever the condition: a faulty account can be rate-limited too.
const heldBack = computed(() => {
  const i = props.item
  if (i.rate_limited && i.rate_limit_reset_at) return { cause: 'limit', until: i.rate_limit_reset_at }
  if (i.overloaded && i.overload_until) return { cause: 'busy', until: i.overload_until }
  if (i.temp_unschedulable && i.temp_unschedulable_until) return { cause: 'break', until: i.temp_unschedulable_until }
  return null
})

const failures = computed(() =>
  ACCOUNT_HEALTH_ERROR_CATEGORIES.map((key) => ({ key, count: props.item.errors?.[key] ?? 0 })).filter((f) => f.count > 0)
)
</script>
