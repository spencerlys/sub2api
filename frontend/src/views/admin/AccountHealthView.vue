<template>
  <AppLayout>
    <div class="space-y-4 md:space-y-6">
      <div class="flex flex-wrap items-center gap-x-5 gap-y-3" data-testid="account-health-controls">
        <div
          class="tabs grid w-full grid-cols-5 sm:inline-flex sm:w-auto"
          role="radiogroup"
          :aria-label="t('admin.accountHealth.periodLabel')"
        >
          <button
            v-for="p in USAGE_PERIODS"
            :key="p"
            type="button"
            role="radio"
            class="tab whitespace-nowrap px-1 text-center text-[13px] sm:px-3 sm:text-sm"
            :class="period === p ? 'tab-active' : ''"
            :aria-checked="period === p"
            :aria-label="t(`admin.accountHealth.period.${p}`)"
            :data-testid="`account-health-period-${p}`"
            @click="period = p"
          >
            <span class="sm:hidden">{{ t(`admin.accountHealth.periodShort.${p}`) }}</span>
            <span class="hidden sm:inline">{{ t(`admin.accountHealth.period.${p}`) }}</span>
          </button>
        </div>

        <OwnerSelect v-if="!isOwner" v-model="ownerUserId" />

        <div v-if="!isOwner" class="flex items-center gap-2">
          <Toggle
            :model-value="excludeInternal && internalAvailable"
            :class="!internalAvailable ? 'pointer-events-none opacity-50' : ''"
            :aria-disabled="!internalAvailable"
            :aria-label="t('admin.accountHealth.exclude.label')"
            data-testid="account-health-exclude-toggle"
            @update:model-value="setExclude"
          />
          <span class="text-sm text-gray-700 dark:text-gray-200">{{ t('admin.accountHealth.exclude.label') }}</span>
          <HelpTooltip :content="excludeHint" width-class="w-72" />
          <button
            type="button"
            class="text-sm font-medium text-primary-700 hover:text-primary-800 focus:outline-none focus-visible:underline dark:text-primary-300"
            data-testid="account-health-edit-internal"
            @click="internalDialogOpen = true"
          >
            {{ internalAvailable ? t('admin.accountHealth.exclude.editUsers') : t('admin.accountHealth.exclude.chooseUsers') }}
          </button>
        </div>
      </div>

      <section class="card overflow-hidden" data-testid="account-health-card">
        <div
          v-if="loading && !loaded"
          class="space-y-3 px-4 py-6 sm:px-6"
          data-testid="account-health-loading"
          :aria-label="t('admin.accountHealth.loading')"
        >
          <div class="h-10 w-40 animate-pulse rounded-md bg-gray-100 dark:bg-dark-700" />
          <div v-for="n in 3" :key="n" class="h-10 animate-pulse rounded-md bg-gray-100 dark:bg-dark-700" />
          <p class="sr-only">{{ t('admin.accountHealth.loading') }}</p>
        </div>

        <div v-else-if="loadError && !items.length" class="px-4 py-10 text-center" data-testid="account-health-error">
          <p class="font-medium text-gray-900 dark:text-white">{{ t('admin.accountHealth.loadFailed') }}</p>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ loadError }}</p>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.loadFailedHint') }}</p>
          <button type="button" class="btn btn-secondary mt-4" @click="load">{{ t('admin.accountHealth.retry') }}</button>
        </div>

        <EmptyState
          v-else-if="!items.length"
          :title="isOwner ? t('admin.accountHealth.emptyOwnerTitle') : t('admin.accountHealth.emptyAdminTitle')"
          :description="isOwner ? t('admin.accountHealth.emptyOwnerDescription') : t('admin.accountHealth.emptyAdminDescription')"
          :action-text="t('admin.accountHealth.goToAccounts')"
          action-to="/admin/accounts"
          :action-icon="false"
        />

        <div v-else :class="loading ? 'opacity-60 transition-opacity' : ''">
          <div class="px-4 pb-5 pt-6 sm:px-6">
            <div class="flex items-start justify-between gap-4">
              <p
                class="text-4xl font-semibold tabular-nums tracking-tight text-gray-900 dark:text-white sm:text-5xl"
                data-testid="account-health-total"
              >
                {{ formatMoney(total) }}
              </p>
              <button
                type="button"
                class="-mr-2 flex-shrink-0 rounded-lg p-2 text-gray-400 hover:bg-gray-100 hover:text-gray-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 disabled:opacity-50 dark:text-gray-500 dark:hover:bg-dark-700 dark:hover:text-gray-200"
                :disabled="loading"
                :title="t('admin.accountHealth.refresh')"
                :aria-label="t('admin.accountHealth.refresh')"
                data-testid="account-health-refresh"
                @click="load"
              >
                <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
              </button>
            </div>
            <p class="mt-2 text-sm text-gray-500 dark:text-gray-400" data-testid="account-health-caption">
              {{ t('admin.accountHealth.totalCaption', { period: t(`admin.accountHealth.periodPhrase.${period}`) }) }}
            </p>
            <p v-if="isOwner" class="mt-4 text-sm" data-testid="account-health-owner-facts">
              <span class="block break-all font-medium text-gray-900 dark:text-white sm:inline">{{ ownerLabel }}</span>
              <span class="text-gray-500 dark:text-gray-400">{{ factsText(items) }}</span>
            </p>
            <p v-else-if="leftOut > 0" class="mt-1 text-sm text-gray-500 dark:text-gray-400" data-testid="account-health-left-out">
              {{ t('admin.accountHealth.leftOut', { amount: formatMoney(leftOut) }) }}
            </p>
          </div>

          <ul
            v-if="isOwner"
            class="divide-y divide-gray-100 border-t border-gray-100 dark:divide-dark-700/70 dark:border-dark-700/70"
            data-testid="account-health-list"
          >
            <AccountHealthRow v-for="item in ownerRows" :key="item.id" :item="item" :period="period" />
          </ul>

          <div
            v-else
            class="divide-y divide-gray-100 border-t border-gray-100 dark:divide-dark-700/70 dark:border-dark-700/70"
            data-testid="account-health-groups"
          >
            <AccountHealthGroup
              v-for="group in groups"
              :key="group.key"
              :group-key="group.key"
              :label="group.label"
              :facts="factsText(group.items)"
              :total="group.total"
              :items="group.items"
              :period="period"
              :open="isGroupOpen(group.key)"
              technical
              @toggle="toggleGroup(group.key)"
            />
          </div>
        </div>
      </section>

      <OwnerEarningsCard v-if="isOwner" />
      <OwnerSettlementPanel v-else :owner-user-id="ownerUserId" />
    </div>

    <AccountHealthInternalUsersDialog
      v-if="!isOwner"
      :show="internalDialogOpen"
      @close="internalDialogOpen = false"
      @saved="onInternalSaved"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { adminAPI } from '@/api/admin'
import type {
  AccountHealthInternalUsers,
  AccountHealthItem,
  AccountHealthRange,
  AccountHealthWindows
} from '@/api/admin/accountHealth'
import AppLayout from '@/components/layout/AppLayout.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import AccountHealthGroup from '@/components/admin/account/AccountHealthGroup.vue'
import AccountHealthRow from '@/components/admin/account/AccountHealthRow.vue'
import AccountHealthInternalUsersDialog from '@/components/admin/account/AccountHealthInternalUsersDialog.vue'
import OwnerEarningsCard from '@/components/admin/finance/OwnerEarningsCard.vue'
import OwnerSettlementPanel from '@/components/admin/finance/OwnerSettlementPanel.vue'
import OwnerSelect from '@/components/admin/finance/OwnerSelect.vue'
import {
  DEFAULT_USAGE_PERIOD,
  USAGE_PERIODS,
  formatMoney,
  totalUsage,
  usageIn,
  type UsagePeriod
} from './accountHealthFormat'
import { countConditions, sortAccounts } from './accountHealthStatus'

// Technical details (admins only) cover the last 24 hours; the usage periods
// all come with the same request, so switching period never refetches.
const TECHNICAL_RANGE: AccountHealthRange = '24h'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
// Owners see only their own accounts and never internal usage; the backend enforces both.
const isOwner = computed(() => authStore.isOwner)

const period = ref<UsagePeriod>(DEFAULT_USAGE_PERIOD)
const ownerUserId = ref<number | null>(null)
// Admins: internal usage is left out by default (the backend ignores it while no list is set).
const excludeInternal = ref(true)
const internalAvailable = ref(false)
const internalCount = ref(0)
const internalDialogOpen = ref(false)

const items = ref<AccountHealthItem[]>([])
const excluded = ref<Partial<AccountHealthWindows> | null>(null)
const loading = ref(false)
const loaded = ref(false)
const loadError = ref('')
const openGroups = ref(new Set<string>())
// Ignore responses from superseded requests when filters change quickly.
let requestSeq = 0

const byUsage = (item: AccountHealthItem) => usageIn(item, period.value)
const total = computed(() => totalUsage(items.value, period.value))
const leftOut = computed(() => (excluded.value ? (excluded.value[period.value]?.official_cost ?? 0) : 0))
const ownerRows = computed(() => sortAccounts(items.value, byUsage))
const ownerLabel = computed(() => authStore.user?.email || authStore.user?.username || t('admin.accountHealth.yourAccounts'))

const excludeHint = computed(() =>
  internalAvailable.value
    ? t('admin.accountHealth.exclude.hint', { n: internalCount.value })
    : t('admin.accountHealth.exclude.none')
)

function factsText(rows: AccountHealthItem[]): string {
  const c = countConditions(rows)
  const accounts = t('admin.accountHealth.facts.accounts', { n: c.total }, c.total)
  const summary = c.paused
    ? t('admin.accountHealth.facts.summaryPaused', { accounts, healthy: c.healthy, faulty: c.faulty, paused: c.paused })
    : t('admin.accountHealth.facts.summary', { accounts, healthy: c.healthy, faulty: c.faulty })
  return t('admin.accountHealth.facts.wrap', { summary })
}

function groupLabel(row: AccountHealthItem): string {
  if (row.owner_user_id === null || row.owner_user_id === undefined) return t('admin.accountHealth.siteAccounts')
  return row.owner_email || row.owner_username || t('admin.accountHealth.ownerNumber', { id: row.owner_user_id })
}

// One group per owner, largest usage in the chosen period first, the site's own
// accounts last: the admin reads it as who lends the most, then the house pool.
const groups = computed(() => {
  const byOwner = new Map<string, AccountHealthItem[]>()
  for (const item of items.value) {
    const key = item.owner_user_id === null || item.owner_user_id === undefined ? 'site' : String(item.owner_user_id)
    if (!byOwner.has(key)) byOwner.set(key, [])
    byOwner.get(key)!.push(item)
  }
  return [...byOwner.entries()]
    .map(([key, rows]) => ({
      key,
      label: groupLabel(rows[0]),
      items: sortAccounts(rows, byUsage),
      total: totalUsage(rows, period.value)
    }))
    .sort((a, b) => {
      if (a.key === 'site' || b.key === 'site') return a.key === 'site' ? 1 : -1
      return b.total - a.total || a.label.localeCompare(b.label)
    })
})

// With several groups the page reads as a short list of facts; a single group opens by itself.
function isGroupOpen(key: string): boolean {
  return groups.value.length === 1 || openGroups.value.has(key)
}

function toggleGroup(key: string) {
  const next = new Set(openGroups.value)
  if (isGroupOpen(key)) next.delete(key)
  else next.add(key)
  openGroups.value = next
}

async function load() {
  const seq = ++requestSeq
  loading.value = true
  try {
    const res = await adminAPI.accountHealth.getAccountHealth({
      range: TECHNICAL_RANGE,
      ownerUserId: isOwner.value ? null : ownerUserId.value,
      excludeInternal: isOwner.value || excludeInternal.value,
      windows: true
    })
    if (seq !== requestSeq) return
    items.value = res?.items ?? []
    excluded.value = res?.internal_usage?.excluded ? (res.excluded ?? null) : null
    if (!isOwner.value) internalAvailable.value = !!res?.internal_usage?.available
    loadError.value = ''
    loaded.value = true
  } catch (err: any) {
    if (seq !== requestSeq) return
    loadError.value = err?.message || ''
    loaded.value = true
    // The inline error explains a failed first load; a toast covers a failed refresh.
    if (items.value.length) appStore.showError(err?.message || t('admin.accountHealth.loadFailed'))
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

function setExclude(value: boolean) {
  if (!internalAvailable.value) return
  excludeInternal.value = value
}

async function loadInternalCount() {
  if (isOwner.value) return
  try {
    const res = await adminAPI.accountHealth.getInternalUsers()
    internalCount.value = res?.user_ids?.length ?? 0
    // Keeps the switch right even when the usage request failed.
    if (internalCount.value > 0) internalAvailable.value = true
  } catch {
    // The count only fills in the tooltip; the switch still works without it.
  }
}

function onInternalSaved(saved: AccountHealthInternalUsers) {
  internalCount.value = saved.user_ids.length
  internalDialogOpen.value = false
  load()
}

watch([ownerUserId, excludeInternal], load)

onMounted(() => {
  load()
  loadInternalCount()
})
</script>
