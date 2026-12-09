    // The inline error explains a failed first load; a toast covers a failed refresh.
    if (items.value.length) appStore.showError(err?.message || t('admin.accountHealth.loadFailed'))<template>
  <AppLayout>
    <div class="space-y-4 md:space-y-6">
      <!-- Filters that change what is counted. The measure switch lives on the table itself. -->
      <div class="flex flex-wrap items-center gap-x-5 gap-y-3" data-testid="account-health-controls">
        <div v-if="showExcludeControl" class="flex items-center gap-2">
          <Toggle
            :model-value="excludeEffective"
            :class="!internalAvailable ? 'pointer-events-none opacity-50' : ''"
            :aria-disabled="!internalAvailable"
            :aria-label="excludeLabel"
            data-testid="account-health-exclude-toggle"
            @update:model-value="setExclude"
          />
          <span class="text-sm text-gray-700 dark:text-gray-200">{{ excludeLabel }}</span>
          <HelpTooltip :content="excludeHint" width-class="w-72" />
          <button
            v-if="!isOwner"
            type="button"
            class="text-sm font-medium text-primary-700 hover:text-primary-800 focus:outline-none focus-visible:underline dark:text-primary-300"
            data-testid="account-health-edit-internal"
            @click="internalDialogOpen = true"
          >
            {{ internalAvailable ? t('admin.accountHealth.exclude.editUsers') : t('admin.accountHealth.exclude.chooseUsers') }}
          </button>
        </div>

        <OwnerSelect v-if="!isOwner" v-model="ownerUserId" />

        <label class="flex items-center gap-2 text-sm text-gray-600 dark:text-gray-300">
          <span class="whitespace-nowrap">{{ t('admin.accountHealth.health.windowLabel') }}</span>
          <select v-model="range" class="input w-36 py-1.5" data-testid="account-health-range">
            <option v-for="option in ACCOUNT_HEALTH_RANGES" :key="option" :value="option">
              {{ t(`admin.accountHealth.health.range.${option}`) }}
            </option>
          </select>
        </label>

        <button
          type="button"
          class="btn btn-secondary ml-auto"
          :disabled="loading"
          :title="t('admin.accountHealth.refresh')"
          :aria-label="t('admin.accountHealth.refresh')"
          data-testid="account-health-refresh"
          @click="load"
        >
          <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>

      <section class="card overflow-hidden" data-testid="account-health-card">
        <header
          class="flex flex-wrap items-end justify-between gap-x-4 gap-y-3 border-b border-gray-100 px-4 py-3 dark:border-dark-700"
        >
          <div class="min-w-0">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ isOwner ? t('admin.accountHealth.headingOwner') : t('admin.accountHealth.headingAdmin') }}
            </h2>
            <p v-if="updatedText" class="text-xs text-gray-500 dark:text-gray-400">{{ updatedText }}</p>
          </div>
          <div
            class="tabs grid w-full grid-cols-4 sm:inline-flex sm:w-auto"
            role="radiogroup"
            :aria-label="t('admin.accountHealth.measureLabel')"
          >
            <button
              v-for="m in ACCOUNT_HEALTH_MEASURES"
              :key="m"
              type="button"
              role="radio"
              class="tab whitespace-nowrap px-2 text-center text-xs sm:px-3 sm:text-sm"
              :class="measure === m ? 'tab-active' : ''"
              :aria-checked="measure === m"
              :title="t(`admin.accountHealth.measureHint.${m}`)"
              :data-testid="`account-health-measure-${m}`"
              @click="measure = m"
            >
              {{ t(`admin.accountHealth.measure.${m}`) }}
            </button>
          </div>
        </header>

        <div v-if="loading && !loaded" class="space-y-3 px-4 py-6" data-testid="account-health-loading" :aria-label="t('admin.accountHealth.loading')">
          <div v-for="n in 4" :key="n" class="h-10 animate-pulse rounded-md bg-gray-100 dark:bg-dark-700" />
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

        <template v-else>
          <AccountHealthMatrix
            :items="items"
            :measure="measure"
            :range="range"
            :range-label="t(`admin.accountHealth.health.range.${range}`)"
            :is-owner="isOwner"
            :group-by-owner="groupByOwner"
            :show-owner-label="!isOwner && ownerUserId === null && !groupByOwner"
            :spans="spans"
            :excluded="excluded"
            :excluded-label="isOwner ? t('admin.accountHealth.exclude.excludedRowOwner') : t('admin.accountHealth.exclude.excludedRowAdmin')"
            :loading="loading"
          />
          <footer class="space-y-1 border-t border-gray-100 px-4 py-3 text-xs text-gray-500 dark:border-dark-700 dark:text-gray-400">
            <p>{{ t('admin.accountHealth.windowsCaption', { timezone: timezone }) }}</p>
            <p v-if="excluded" data-testid="account-health-reconcile-note">{{ t('admin.accountHealth.exclude.reconcileNote') }}</p>
          </footer>
        </template>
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
import {
  ACCOUNT_HEALTH_RANGES,
  type AccountHealthInternalUsers,
  type AccountHealthItem,
  type AccountHealthRange,
  type AccountHealthWindows,
  type AccountHealthWindowSpan
} from '@/api/admin/accountHealth'
import AppLayout from '@/components/layout/AppLayout.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import AccountHealthMatrix from '@/components/admin/account/AccountHealthMatrix.vue'
import AccountHealthInternalUsersDialog from '@/components/admin/account/AccountHealthInternalUsersDialog.vue'
import OwnerEarningsCard from '@/components/admin/finance/OwnerEarningsCard.vue'
import OwnerSettlementPanel from '@/components/admin/finance/OwnerSettlementPanel.vue'
import OwnerSelect from '@/components/admin/finance/OwnerSelect.vue'
import { formatTime } from '@/utils/format'
import { ACCOUNT_HEALTH_MEASURES, isEmptyExcluded, type AccountHealthMeasure } from './accountHealthFormat'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
// Owners see only their accounts (enforced by the backend) and their own earnings.
const isOwner = computed(() => authStore.isOwner)

const range = ref<AccountHealthRange>('24h')
const measure = ref<AccountHealthMeasure>('official_cost')
const ownerUserId = ref<number | null>(null)
// Internal usage is left out by default; the backend ignores it while no list is set.
const excludeInternal = ref(true)
const internalAvailable = ref(false)
const internalCount = ref(0)
const internalDialogOpen = ref(false)

const items = ref<AccountHealthItem[]>([])
const spans = ref<AccountHealthWindowSpan[]>([])
const excluded = ref<Partial<AccountHealthWindows> | null>(null)
const timezone = ref('')
const endTime = ref('')
const loading = ref(false)
const loaded = ref(false)
const loadError = ref('')
// Ignore responses from superseded requests when filters change quickly.
let requestSeq = 0

const groupByOwner = computed(() => !isOwner.value && ownerUserId.value === null && items.value.some((i) => i.owner_user_id))
const excludeEffective = computed(() => excludeInternal.value && internalAvailable.value)
// Owners only see the switch when it can do something; admins always see it so they can set up the list.
const showExcludeControl = computed(() => !isOwner.value || internalAvailable.value)
const excludeLabel = computed(() =>
  isOwner.value ? t('admin.accountHealth.exclude.labelOwner') : t('admin.accountHealth.exclude.labelAdmin')
)
const excludeHint = computed(() => {
  if (isOwner.value) return t('admin.accountHealth.exclude.hintOwner')
  if (!internalAvailable.value) return t('admin.accountHealth.exclude.noneAdmin')
  return t('admin.accountHealth.exclude.hintAdmin', { n: internalCount.value })
})
const updatedText = computed(() => (endTime.value ? t('admin.accountHealth.updatedAt', { time: formatTime(endTime.value) }) : ''))

async function load() {
  const seq = ++requestSeq
  loading.value = true
  try {
    const res = await adminAPI.accountHealth.getAccountHealth({
      range: range.value,
      ownerUserId: isOwner.value ? null : ownerUserId.value,
      excludeInternal: excludeInternal.value,
      windows: true
    })
    if (seq !== requestSeq) return
    items.value = res?.items ?? []
    spans.value = res?.windows ?? []
    // Nothing left out in any window: skip the "+$0" row instead of showing noise.
    excluded.value = res?.internal_usage?.excluded && !isEmptyExcluded(res.excluded) ? (res.excluded ?? null) : null
    internalAvailable.value = !!res?.internal_usage?.available
    timezone.value = res?.timezone ?? ''
    endTime.value = res?.end_time ?? ''
    loadError.value = ''
    loaded.value = true
  } catch (err: any) {
    if (seq !== requestSeq) return
    loadError.value = err?.message || ''
    loaded.value = true
    // The inline error explains a failed first load; the toast covers a failed refresh.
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
    // The count only fills in the tooltip; the toggle still works without it.
  }
}

function onInternalSaved(saved: AccountHealthInternalUsers) {
  internalCount.value = saved.user_ids.length
  internalDialogOpen.value = false
  load()
}

watch([range, ownerUserId, excludeInternal], load)

onMounted(() => {
  load()
  loadInternalCount()
})
</script>
