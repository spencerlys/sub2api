<template>
  <BaseDialog :show="show" :title="t('admin.accountHealth.internalUsers.title')" width="normal" @close="emit('close')">
    <div class="space-y-4" data-testid="account-health-internal-users-dialog">
      <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('admin.accountHealth.internalUsers.description') }}</p>
      <div>
        <label for="account-health-internal-ids" class="input-label">{{ t('admin.accountHealth.internalUsers.label') }}</label>
        <input
          id="account-health-internal-ids"
          v-model="draft"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          class="input"
          :class="invalid ? 'input-error' : ''"
          :placeholder="t('admin.accountHealth.internalUsers.placeholder')"
          data-testid="account-health-internal-ids"
        />
        <p v-if="invalid" class="input-error-text">{{ t('admin.accountHealth.internalUsers.invalid') }}</p>
        <p v-else class="input-hint">{{ t('admin.accountHealth.internalUsers.hint', { max: current?.max ?? 100 }) }}</p>
      </div>
      <div>
        <p class="mb-1 text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.internalUsers.current') }}</p>
        <ul v-if="current?.users.length" class="space-y-1 text-sm" data-testid="account-health-internal-list">
          <li v-for="u in current.users" :key="u.id" class="flex items-baseline gap-2">
            <span class="tabular-nums text-gray-500 dark:text-gray-400">#{{ u.id }}</span>
            <span class="break-all text-gray-900 dark:text-gray-100">{{ u.email || t('admin.accountHealth.internalUsers.deletedUser') }}</span>
            <span v-if="u.username" class="text-xs text-gray-500 dark:text-gray-400">{{ u.username }}</span>
          </li>
        </ul>
        <p v-else class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.accountHealth.internalUsers.empty') }}</p>
      </div>
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button
          type="button"
          class="btn btn-primary"
          :disabled="saving || invalid"
          data-testid="account-health-internal-save"
          @click="save"
        >
          {{ t('admin.accountHealth.internalUsers.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AccountHealthInternalUsers } from '@/api/admin/accountHealth'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'

// Admin-only editor for the internal user list. Owners never reach it: the
// page does not render it for them and the endpoint rejects them.
const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved', value: AccountHealthInternalUsers): void }>()
const { t } = useI18n()
const appStore = useAppStore()

const current = ref<AccountHealthInternalUsers | null>(null)
const draft = ref('')
const saving = ref(false)

function parseIds(text: string): number[] | null {
  const parts = text.split(/[\s,，]+/).filter(Boolean)
  const ids: number[] = []
  for (const part of parts) {
    if (!/^\d+$/.test(part)) return null
    const id = Number(part)
    if (!Number.isSafeInteger(id) || id <= 0) return null
    if (!ids.includes(id)) ids.push(id)
  }
  return ids
}

const invalid = computed(() => parseIds(draft.value) === null)

async function load() {
  try {
    current.value = await adminAPI.accountHealth.getInternalUsers()
    draft.value = current.value.user_ids.join(', ')
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.accountHealth.internalUsers.loadFailed'))
  }
}

async function save() {
  const ids = parseIds(draft.value)
  if (ids === null) return
  saving.value = true
  try {
    const saved = await adminAPI.accountHealth.updateInternalUsers(ids)
    current.value = saved
    draft.value = saved.user_ids.join(', ')
    appStore.showSuccess(t('admin.accountHealth.internalUsers.saved'))
    emit('saved', saved)
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.accountHealth.internalUsers.invalid'))
  } finally {
    saving.value = false
  }
}

watch(
  () => props.show,
  (open) => {
    if (open) load()
  },
  { immediate: true }
)
</script>
