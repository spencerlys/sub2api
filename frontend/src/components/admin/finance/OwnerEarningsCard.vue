<template>
  <section
    class="card overflow-hidden"
    data-testid="owner-earnings-card"
    aria-labelledby="owner-earnings-title"
    :aria-busy="loading"
  >
    <div class="px-4 pb-5 pt-5 sm:px-6 sm:pt-6">
      <h2 id="owner-earnings-title" class="text-base font-semibold text-gray-900 dark:text-white">
        {{ t('admin.finance.ownerEarnings.title') }}
      </h2>

      <div v-if="!data && !failed" class="mt-4 space-y-3" data-testid="owner-earnings-loading">
        <div class="h-10 w-40 rounded-md bg-gray-100 motion-safe:animate-pulse dark:bg-dark-700" />
        <div class="h-4 w-36 rounded-md bg-gray-100 motion-safe:animate-pulse dark:bg-dark-700" />
        <div class="h-4 w-full max-w-sm rounded-md bg-gray-100 motion-safe:animate-pulse dark:bg-dark-700" />
        <p class="sr-only">{{ t('admin.finance.ownerEarnings.loading') }}</p>
      </div>

      <div v-else-if="!data" class="mt-4" data-testid="owner-earnings-error">
        <p class="font-medium text-gray-900 dark:text-white">{{ t('admin.finance.ownerEarnings.loadFailed') }}</p>
        <p v-if="errorMessage" class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ errorMessage }}</p>
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.finance.ownerEarnings.loadFailedHint') }}</p>
        <button type="button" class="btn btn-secondary mt-4" data-testid="owner-earnings-retry" @click="load">
          {{ t('admin.finance.ownerEarnings.retry') }}
        </button>
      </div>

      <div v-else class="motion-safe:transition-opacity" :class="loading ? 'opacity-60' : ''">
        <div v-if="neverEarned" class="mt-4" data-testid="owner-earnings-empty">
          <p class="font-medium text-gray-900 dark:text-white">{{ t('admin.finance.ownerEarnings.emptyTitle') }}</p>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.finance.ownerEarnings.emptyDescription') }}</p>
        </div>
        <template v-else>
          <p
            class="mt-3 text-4xl font-semibold tabular-nums tracking-tight text-gray-900 dark:text-white sm:text-5xl"
            data-testid="owner-earnings-unpaid"
          >
            {{ formatCents(data.unpaid) }}
          </p>
          <p class="mt-2 text-sm text-gray-500 dark:text-gray-400" data-testid="owner-earnings-caption">
            {{ t('admin.finance.ownerEarnings.unpaid') }}
          </p>
          <p class="mt-4 text-sm text-gray-700 dark:text-gray-300" data-testid="owner-earnings-summary">{{ summary }}</p>
        </template>
        <p
          v-if="note"
          class="mt-2 text-sm text-amber-700 dark:text-amber-400"
          data-testid="owner-earnings-note"
          :data-kind="note.kind"
        >
          {{ t('admin.finance.ownerEarnings.behind') }}
        </p>
      </div>
    </div>

    <div v-if="data" class="border-t border-gray-100 dark:border-dark-700/70">
      <button
        type="button"
        class="flex w-full items-center gap-3 px-4 py-3 text-left hover:bg-gray-50 focus:outline-none focus-visible:bg-gray-50 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-500 motion-safe:transition-colors dark:hover:bg-dark-700/40 dark:focus-visible:bg-dark-700/40 sm:px-6"
        :aria-expanded="open"
        aria-controls="owner-earnings-details"
        data-testid="owner-earnings-details-toggle"
        @click="open = !open"
      >
        <span class="flex-1 text-sm font-medium text-gray-700 dark:text-gray-200">{{ t('admin.finance.ownerEarnings.details') }}</span>
        <Icon
          :name="open ? 'chevronUp' : 'chevronDown'"
          size="sm"
          class="flex-shrink-0 text-gray-400 dark:text-gray-500"
          aria-hidden="true"
        />
      </button>

      <div
        v-show="open"
        id="owner-earnings-details"
        class="space-y-4 px-4 pb-5 text-sm sm:px-6"
        data-testid="owner-earnings-details"
      >
        <div class="space-y-2">
          <FinancePeriodPicker v-model="range" />
          <FinanceWindowText class="block" :window="data" />
        </div>

        <div class="max-w-xs space-y-3 motion-safe:transition-opacity" :class="loading ? 'opacity-60' : ''">
          <dl class="grid grid-cols-[1fr_auto] gap-x-8 gap-y-1" data-testid="owner-earnings-period-list">
            <template v-for="row in periodRows" :key="row.key">
              <dt class="text-gray-500 dark:text-gray-400">{{ row.label }}</dt>
              <dd class="text-right tabular-nums text-gray-900 dark:text-white" :data-testid="`owner-earnings-${row.key}`">
                {{ row.value }}
              </dd>
            </template>
          </dl>
          <dl
            class="grid grid-cols-[1fr_auto] gap-x-8 gap-y-1 border-t border-gray-100 pt-3 dark:border-dark-700/70"
            data-testid="owner-earnings-total-list"
          >
            <template v-for="row in totalRows" :key="row.key">
              <dt class="text-gray-500 dark:text-gray-400">{{ row.label }}</dt>
              <dd class="text-right tabular-nums text-gray-900 dark:text-white" :data-testid="`owner-earnings-${row.key}`">
                {{ row.value }}
              </dd>
            </template>
          </dl>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { FinanceRange, MyOwnerSettlement } from '@/api/admin/finance'
import Icon from '@/components/icons/Icon.vue'
import { getLocale } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { formatNumber } from '@/utils/format'
import { formatPreciseUSD } from '@/utils/preciseMoney'
import FinancePeriodPicker from './FinancePeriodPicker.vue'
import FinanceWindowText from './FinanceWindowText.vue'
import { defaultFinanceRange, ledgerWarning } from './financePeriod'

// Owner-only summary, read by people who lend their accounts: one number (what
// is still owed to them), one plain sentence, and everything else behind
// "Details". Shows official-price usage and the owner's own earnings / payouts;
// never user identities, billed amounts or billing multipliers.
const { t } = useI18n()
const appStore = useAppStore()

const range = ref<FinanceRange>(defaultFinanceRange())
const data = ref<MyOwnerSettlement | null>(null)
// The period the figures on screen were loaded for; the sentence names it, so
// it never describes a period whose figures failed to load.
const shownRange = ref<FinanceRange | null>(null)
const loading = ref(false)
const failed = ref(false)
const errorMessage = ref('')
const open = ref(false)
let requestSeq = 0

// "$" in every language, as on the usage card above this one.
const MONEY_LOCALE = 'en-US'
const cents = new Intl.NumberFormat(MONEY_LOCALE, {
  style: 'currency',
  currency: 'USD',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2
})

/** At-a-glance amounts in cents: $1,240.50, <$0.01. Details show the exact figure. */
function formatCents(value: number | null | undefined): string {
  const v = typeof value === 'number' && Number.isFinite(value) ? value : 0
  if (v === 0) return cents.format(0)
  if (Math.abs(v) < 0.005) return `${v < 0 ? '-' : ''}<${cents.format(0.01)}`
  return cents.format(v)
}

const exactMoney = (value: number | null | undefined) => formatPreciseUSD(value, MONEY_LOCALE)

/** "2026-11-01" -> "Nov 1" (with the year when the range is not all in this year). */
function formatDays(start: string, end: string): { start: string; end: string } {
  const parse = (value: string) => {
    const [y, m, d] = value.split('-').map(Number)
    return new Date(y, (m || 1) - 1, d || 1)
  }
  const from = parse(start)
  const to = parse(end)
  const thisYear = new Date().getFullYear()
  const withYear = from.getFullYear() !== thisYear || to.getFullYear() !== thisYear
  const format = new Intl.DateTimeFormat(getLocale(), {
    month: 'short',
    day: 'numeric',
    ...(withYear ? { year: 'numeric' } : {})
  })
  return { start: format.format(from), end: format.format(to) }
}

// Nothing earned and nothing paid, ever: say so instead of showing $0.00 twice.
const neverEarned = computed(() => {
  const d = data.value
  return !!d && !d.unpaid && !d.paid_total && !d.earnings_all_time
})

const note = computed(() => ledgerWarning(data.value?.ledger))

const summary = computed(() => {
  const d = data.value
  const shown = shownRange.value
  if (!d || !shown) return ''
  const amount = formatCents(d.earnings)
  const earned =
    shown.range === 'custom'
      ? t('admin.finance.ownerEarnings.earnedIn.custom', { amount, ...formatDays(shown.start ?? '', shown.end ?? '') })
      : t(`admin.finance.ownerEarnings.earnedIn.${shown.range}`, { amount })
  const paid = d.paid_total
    ? t('admin.finance.ownerEarnings.paid', { amount: formatCents(d.paid_total) })
    : t('admin.finance.ownerEarnings.paidNone')
  return t('admin.finance.ownerEarnings.summary', { earned, paid })
})

const periodRows = computed(() => {
  const d = data.value
  return [
    { key: 'earnings', label: t('admin.finance.ownerEarnings.earned'), value: exactMoney(d?.earnings) },
    { key: 'requests', label: t('admin.finance.ownerEarnings.requests'), value: formatNumber(d?.requests ?? 0) },
    { key: 'official_cost', label: t('admin.finance.ownerEarnings.officialCost'), value: exactMoney(d?.official_cost) }
  ]
})

const totalRows = computed(() => {
  const d = data.value
  return [
    { key: 'paid_total', label: t('admin.finance.ownerEarnings.paidSoFar'), value: exactMoney(d?.paid_total) },
    { key: 'unpaid_exact', label: t('admin.finance.ownerEarnings.unpaid'), value: exactMoney(d?.unpaid) }
  ]
})

async function load() {
  const seq = ++requestSeq
  const requested = range.value
  loading.value = true
  if (!data.value) failed.value = false
  try {
    const res = await adminAPI.finance.getMyOwnerSettlement(requested)
    if (seq !== requestSeq) return
    data.value = res
    shownRange.value = requested
  } catch (err: any) {
    if (seq !== requestSeq) return
    if (data.value) {
      // The figures already on screen stay; a toast says the new period did not load.
      appStore.showError(err?.message || t('admin.finance.ownerEarnings.loadFailed'))
    } else {
      failed.value = true
      errorMessage.value = err?.message || ''
    }
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

watch(range, load)
onMounted(load)
</script>
