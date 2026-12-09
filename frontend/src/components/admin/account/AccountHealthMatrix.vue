<template>
  <div :class="loading ? 'opacity-60 transition-opacity' : ''" data-testid="account-health-matrix">
    <!-- Wide screens: one ledger table. Accounts down, windows across, Today first. -->
    <div class="hidden overflow-x-auto md:block">
      <table class="w-full min-w-[920px] border-collapse text-sm">
        <thead>
          <tr class="border-b border-gray-200 text-xs text-gray-500 dark:border-dark-700 dark:text-gray-400">
            <th scope="col" class="px-4 py-2.5 text-left font-medium">{{ t('admin.accountHealth.columns.account') }}</th>
            <th scope="col" class="px-3 py-2.5 text-left font-medium">{{ t('admin.accountHealth.columns.now') }}</th>
            <th
              v-for="w in ACCOUNT_HEALTH_WINDOWS"
              :key="w"
              scope="col"
              class="w-[7.5rem] px-3 py-2.5 text-right font-medium"
              :class="w === TODAY ? 'bg-primary-50 text-primary-800 dark:bg-primary-900/25 dark:text-primary-200' : ''"
              :title="windowTitle(w)"
              :data-testid="`account-health-col-${w}`"
            >
              {{ t(`admin.accountHealth.window.${w}`) }}
            </th>
            <th scope="col" class="w-10 px-2"><span class="sr-only">{{ t('admin.accountHealth.health.show') }}</span></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-if="items.length > 1"
            class="border-b border-gray-200 bg-gray-50/80 dark:border-dark-700 dark:bg-dark-800/60"
            data-testid="account-health-total-row"
          >
            <th scope="row" colspan="2" class="px-4 py-2.5 text-left font-semibold text-gray-900 dark:text-white">
              {{ t('admin.accountHealth.total') }}
              <span class="ml-1 font-normal text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.accountCount', { n: items.length }) }}</span>
            </th>
            <td
              v-for="w in ACCOUNT_HEALTH_WINDOWS"
              :key="w"
              class="px-3 py-2.5 text-right tabular-nums"
              :class="w === TODAY ? 'bg-primary-50 dark:bg-primary-900/25' : ''"
              :data-testid="`account-health-total-${w}`"
            >
              <span :class="w === TODAY ? 'text-[15px] font-semibold text-gray-900 dark:text-white' : 'font-semibold text-gray-800 dark:text-gray-100'">
                {{ fmt(measureValue(totals[w], measure)) }}
              </span>
            </td>
            <td />
          </tr>

          <template v-for="group in groups" :key="group.key">
            <tr
              v-if="groupByOwner"
              class="border-b border-gray-100 dark:border-dark-700/70"
              :data-testid="`account-health-group-${group.key}`"
            >
              <th scope="rowgroup" colspan="2" class="px-4 pb-1.5 pt-5 text-left font-semibold text-gray-900 dark:text-white">
                <span class="break-all">{{ group.label }}</span>
                <span class="ml-1.5 text-xs font-normal text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.groupCount', { n: group.items.length }) }}</span>
              </th>
              <td
                v-for="w in ACCOUNT_HEALTH_WINDOWS"
                :key="w"
                class="px-3 pb-1.5 pt-5 text-right font-semibold tabular-nums text-gray-800 dark:text-gray-100"
                :class="w === TODAY ? 'bg-primary-50 dark:bg-primary-900/25' : ''"
                :data-testid="`account-health-group-${group.key}-${w}`"
              >
                {{ fmt(measureValue(group.windows[w], measure)) }}
              </td>
              <td />
            </tr>

            <template v-for="item in group.items" :key="item.id">
              <tr
                class="border-b border-gray-100 align-top dark:border-dark-700/70"
                :class="expanded.has(item.id) ? 'bg-gray-50/60 dark:bg-dark-800/40' : ''"
                :data-testid="`account-health-row-${item.id}`"
              >
                <td class="max-w-[15rem] px-4 py-3">
                  <router-link
                    to="/admin/accounts"
                    class="block truncate font-medium text-gray-900 hover:text-primary-600 dark:text-white dark:hover:text-primary-400"
                    :title="item.name"
                  >
                    {{ item.name }}
                  </router-link>
                  <div class="mt-1 flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
                    <PlatformTypeBadge :platform="item.platform as AccountPlatform" :type="item.type as AccountType" />
                    <span
                      v-if="showOwnerLabel"
                      class="truncate text-xs text-gray-500 dark:text-gray-400"
                      :title="ownerLabel(item)"
                      :data-testid="`account-health-owner-${item.id}`"
                    >{{ ownerLabel(item) }}</span>
                  </div>
                </td>
                <td class="max-w-[15rem] px-3 py-3">
                  <AccountHealthNow :item="item" :range="range" />
                </td>
                <td
                  v-for="w in ACCOUNT_HEALTH_WINDOWS"
                  :key="w"
                  class="px-3 py-3 text-right tabular-nums"
                  :class="w === TODAY ? 'bg-primary-50 dark:bg-primary-900/25' : ''"
                  :title="cellTitle(item.windows?.[w])"
                  :data-testid="`account-health-cell-${item.id}-${w}`"
                >
                  <div :class="valueClass(w, measureValue(item.windows?.[w], measure))">
                    {{ fmt(measureValue(item.windows?.[w], measure)) }}
                  </div>
                  <div class="text-[11px] leading-4 text-gray-500 dark:text-gray-400">{{ secondary(item.windows?.[w]) }}</div>
                  <div class="ml-auto mt-1 flex h-[3px] w-16 justify-end" aria-hidden="true">
                    <span class="h-full rounded-full bg-primary-500/60 dark:bg-primary-400/60" :style="{ width: share(item, w) }" />
                  </div>
                </td>
                <td class="px-2 py-3 text-right">
                  <button
                    type="button"
                    class="rounded-md p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:hover:bg-dark-700 dark:hover:text-gray-200"
                    :aria-expanded="expanded.has(item.id)"
                    :aria-label="expanded.has(item.id) ? t('admin.accountHealth.health.hide') : t('admin.accountHealth.health.show')"
                    :title="expanded.has(item.id) ? t('admin.accountHealth.health.hide') : t('admin.accountHealth.health.show')"
                    :data-testid="`account-health-expand-${item.id}`"
                    @click="toggle(item.id)"
                  >
                    <Icon :name="expanded.has(item.id) ? 'chevronUp' : 'chevronDown'" size="sm" />
                  </button>
                </td>
              </tr>
              <tr v-if="expanded.has(item.id)" class="border-b border-gray-100 bg-gray-50/60 dark:border-dark-700/70 dark:bg-dark-800/40">
                <td colspan="8" class="px-4 pb-4 pt-1">
                  <AccountHealthDetail :item="item" :range-label="rangeLabel" :is-owner="isOwner" />
                </td>
              </tr>
            </template>
          </template>

          <tr v-if="excluded" class="border-t border-gray-200 text-gray-500 dark:border-dark-700 dark:text-gray-400" data-testid="account-health-excluded-row">
            <th scope="row" colspan="2" class="px-4 py-2.5 text-left text-xs font-normal">{{ excludedLabel }}</th>
            <td
              v-for="w in ACCOUNT_HEALTH_WINDOWS"
              :key="w"
              class="px-3 py-2.5 text-right text-xs tabular-nums"
              :data-testid="`account-health-excluded-${w}`"
            >
              +{{ fmt(measureValue(excluded[w], measure)) }}
            </td>
            <td />
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Phones: one block per account, the five windows kept side by side as a strip. -->
    <div class="md:hidden">
      <div
        v-if="items.length > 1"
        class="border-b border-gray-200 bg-gray-50/80 px-4 py-3 dark:border-dark-700 dark:bg-dark-800/60"
        data-testid="account-health-total-card"
      >
        <p class="text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('admin.accountHealth.total') }}
          <span class="ml-1 font-normal text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.accountCount', { n: items.length }) }}</span>
        </p>
        <WindowStrip class="mt-2" :windows="totals" strong />
      </div>
      <template v-for="group in groups" :key="group.key">
        <p
          v-if="groupByOwner"
          class="flex items-baseline justify-between gap-3 border-b border-gray-100 px-4 pb-1.5 pt-4 text-sm font-medium text-gray-700 dark:border-dark-700/70 dark:text-gray-200"
        >
          <span class="min-w-0 break-words">{{ group.label }}</span>
          <span class="flex-shrink-0 text-xs font-normal text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.groupCount', { n: group.items.length }) }}</span>
        </p>
        <article
          v-for="item in group.items"
          :key="item.id"
          class="border-b border-gray-100 px-4 py-3 dark:border-dark-700/70"
          :data-testid="`account-health-card-${item.id}`"
        >
          <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
            <router-link to="/admin/accounts" class="min-w-0 break-all font-medium text-gray-900 dark:text-white">{{ item.name }}</router-link>
            <PlatformTypeBadge class="flex-shrink-0" :platform="item.platform as AccountPlatform" :type="item.type as AccountType" />
          </div>
          <p v-if="showOwnerLabel" class="mt-0.5 truncate text-xs text-gray-500 dark:text-gray-400">{{ ownerLabel(item) }}</p>
          <AccountHealthNow class="mt-1.5" :item="item" :range="range" />
          <WindowStrip class="mt-2.5" :windows="item.windows" />
          <button
            type="button"
            class="mt-2 flex items-center gap-1 text-xs font-medium text-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-primary-300"
            :aria-expanded="expanded.has(item.id)"
            :data-testid="`account-health-card-expand-${item.id}`"
            @click="toggle(item.id)"
          >
            {{ expanded.has(item.id) ? t('admin.accountHealth.health.hide') : t('admin.accountHealth.health.show') }}
            <Icon :name="expanded.has(item.id) ? 'chevronUp' : 'chevronDown'" size="xs" />
          </button>
          <AccountHealthDetail v-if="expanded.has(item.id)" class="mt-3" :item="item" :range-label="rangeLabel" :is-owner="isOwner" />
        </article>
      </template>
      <div v-if="excluded" class="px-4 py-3" data-testid="account-health-excluded-card">
        <p class="text-xs text-gray-500 dark:text-gray-400">{{ excludedLabel }}</p>
        <WindowStrip class="mt-1.5" :windows="excluded" muted />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, ref, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ACCOUNT_HEALTH_WINDOWS,
  type AccountHealthItem,
  type AccountHealthRange,
  type AccountHealthWindow,
  type AccountHealthWindowKey,
  type AccountHealthWindows,
  type AccountHealthWindowSpan
} from '@/api/admin/accountHealth'
import PlatformTypeBadge from '@/components/common/PlatformTypeBadge.vue'
import type { AccountPlatform, AccountType } from '@/types'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'
import {
  type AccountHealthMeasure,
  formatCount,
  formatMeasure,
  measureValue,
  sumWindows,
  totalTokens,
  windowMaxima
} from '@/views/admin/accountHealthFormat'
import AccountHealthDetail from './AccountHealthDetail.vue'
import AccountHealthNow from './AccountHealthNow.vue'

const props = defineProps<{
  items: AccountHealthItem[]
  measure: AccountHealthMeasure
  range: AccountHealthRange
  rangeLabel: string
  isOwner: boolean
  /** Admin view of every owner: rows grouped per owner with subtotals. */
  groupByOwner: boolean
  /** Show each row's owner under the account name. */
  showOwnerLabel: boolean
  spans?: AccountHealthWindowSpan[]
  /** Internal usage left out, per window (only when the exclusion is on). */
  excluded?: Partial<AccountHealthWindows> | null
  excludedLabel?: string
  loading?: boolean
}>()

const { t } = useI18n()
const TODAY: AccountHealthWindowKey = '1d'
const expanded = ref(new Set<number>())

function toggle(id: number) {
  const next = new Set(expanded.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  expanded.value = next
}

function fmt(value: number, short = false): string {
  return formatMeasure(value, props.measure, short)
}

// Busiest accounts first, by 30-day usage value. The order does not depend on
// the selected measure, so rows stay put while switching it.
function byUsage(a: AccountHealthItem, b: AccountHealthItem): number {
  const diff = (b.windows?.['30d']?.official_cost ?? 0) - (a.windows?.['30d']?.official_cost ?? 0)
  return diff !== 0 ? diff : a.name.localeCompare(b.name)
}

function ownerLabel(row: AccountHealthItem): string {
  if (row.owner_user_id === null || row.owner_user_id === undefined) return t('admin.accountHealth.unowned')
  const email = row.owner_email || `#${row.owner_user_id}`
  return row.owner_username ? `${email} (${row.owner_username})` : email
}

const totals = computed(() => sumWindows(props.items))
const maxima = computed(() => windowMaxima(props.items, props.measure))

const groups = computed(() => {
  if (!props.groupByOwner) {
    return [{ key: 'all', label: '', items: [...props.items].sort(byUsage), windows: totals.value }]
  }
  const byOwner = new Map<string, AccountHealthItem[]>()
  for (const item of props.items) {
    const key = item.owner_user_id === null || item.owner_user_id === undefined ? 'none' : String(item.owner_user_id)
    if (!byOwner.has(key)) byOwner.set(key, [])
    byOwner.get(key)!.push(item)
  }
  return [...byOwner.entries()]
    .map(([key, rows]) => ({
      key,
      label: key === 'none' ? t('admin.accountHealth.unowned') : ownerLabel(rows[0]),
      items: rows.sort(byUsage),
      windows: sumWindows(rows)
    }))
    .sort((a, b) => {
      if (a.key === 'none' || b.key === 'none') return a.key === 'none' ? 1 : -1
      return (b.windows['30d'].official_cost || 0) - (a.windows['30d'].official_cost || 0)
    })
})

function share(item: AccountHealthItem, w: AccountHealthWindowKey): string {
  const max = maxima.value[w]
  const value = measureValue(item.windows?.[w], props.measure)
  if (!max || value <= 0) return '0%'
  return `${Math.max(4, Math.round((value / max) * 100))}%`
}

function valueClass(w: AccountHealthWindowKey, value: number): string {
  if (value <= 0) return w === TODAY ? 'text-[15px] text-gray-300 dark:text-dark-500' : 'text-gray-300 dark:text-dark-500'
  return w === TODAY ? 'text-[15px] font-semibold text-gray-900 dark:text-white' : 'font-medium text-gray-700 dark:text-gray-200'
}

// The muted second line: requests under money and tokens, tokens under requests.
function secondary(w: AccountHealthWindow | undefined): string {
  if (!w || (w.requests || 0) === 0) return ''
  if (props.measure === 'requests') return t('admin.accountHealth.secondary.tokens', { n: formatCount(totalTokens(w)) })
  return t('admin.accountHealth.secondary.requests', { n: formatCount(w.requests) })
}

function cellTitle(w: AccountHealthWindow | undefined): string {
  if (!w || !w.requests) return ''
  return [
    `${t('admin.accountHealth.measure.requests')}: ${formatCount(w.requests)}`,
    `${t('admin.accountHealth.health.tokens')}: ${formatCount(w.tokens_in)} / ${formatCount(w.tokens_out)} / ${formatCount(w.tokens_cache)}`,
    `${t('admin.accountHealth.measure.official_cost')}: ${formatMeasure(w.official_cost, 'official_cost')}`,
    `${t('admin.accountHealth.measure.earnings')}: ${formatMeasure(w.earnings, 'earnings')}`
  ].join('\n')
}

function windowTitle(w: AccountHealthWindowKey): string {
  const span = props.spans?.find((s) => s.key === w)
  return span ? `${formatDateTime(span.start_time)} - ${formatDateTime(span.end_time)}` : ''
}

// Phone strip: the same five windows as five equal columns, Today tinted.
const WindowStrip = defineComponent({
  props: {
    windows: { type: Object as PropType<Partial<AccountHealthWindows> | undefined>, default: undefined },
    strong: Boolean,
    muted: Boolean
  },
  setup(stripProps) {
    return () =>
      h(
        'dl',
        { class: 'grid grid-cols-5 overflow-hidden rounded-lg border border-gray-100 dark:border-dark-700' },
        ACCOUNT_HEALTH_WINDOWS.map((w) => {
          const value = measureValue(stripProps.windows?.[w], props.measure)
          const today = w === TODAY
          const valueTone = stripProps.muted
            ? 'text-gray-500 dark:text-gray-400'
            : value <= 0
              ? 'text-gray-300 dark:text-dark-500'
              : today || stripProps.strong
                ? 'font-semibold text-gray-900 dark:text-white'
                : 'font-medium text-gray-700 dark:text-gray-200'
          return h(
            'div',
            {
              class: [
                'min-w-0 px-1 py-1.5 text-center',
                today ? 'bg-primary-50 dark:bg-primary-900/25' : 'border-l border-gray-100 dark:border-dark-700'
              ],
              'data-testid': `account-health-strip-${w}`
            },
            [
              h('dt', { class: today ? 'text-[11px] text-primary-800 dark:text-primary-200' : 'text-[11px] text-gray-500 dark:text-gray-400' }, t(`admin.accountHealth.windowShort.${w}`)),
              h('dd', { class: ['truncate text-[13px] tabular-nums', valueTone] }, fmt(value, true))
            ]
          )
        })
      )
  }
})
</script>
