<template>
  <section
    class="quick-create"
    role="group"
    :aria-labelledby="`${uid}-title`"
    data-test="proxy-quick-create"
  >
    <div class="mb-3 flex items-center justify-between gap-2">
      <h4 :id="`${uid}-title`" class="text-sm font-semibold text-gray-900 dark:text-white">
        {{ t('admin.proxies.quickCreate.title') }}
      </h4>
      <button
        type="button"
        class="rounded p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300"
        :aria-label="t('common.close')"
        :disabled="busy"
        data-test="quick-create-close"
        @click="emit('close')"
      >
        <Icon name="x" size="sm" />
      </button>
    </div>

    <fieldset :disabled="locked" class="space-y-3">
      <div>
        <label :for="`${uid}-paste`" class="input-label">
          {{ t('admin.proxies.quickCreate.pasteLabel') }}
        </label>
        <textarea
          :id="`${uid}-paste`"
          ref="pasteRef"
          v-model="pasteText"
          rows="2"
          class="input font-mono text-xs"
          autocomplete="off"
          spellcheck="false"
          :placeholder="t('admin.proxies.quickCreate.pastePlaceholder')"
          data-test="quick-create-paste"
          @input="applyPaste"
        />
        <p v-if="pasteInvalid" class="input-error-text" data-test="quick-create-paste-invalid">
          {{ t('admin.proxies.quickCreate.pasteInvalid') }}
        </p>
        <p v-else class="input-hint">{{ t('admin.proxies.quickCreate.pasteHint') }}</p>
      </div>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <div>
          <label :for="`${uid}-protocol`" class="input-label">{{ t('admin.proxies.protocol') }}</label>
          <select :id="`${uid}-protocol`" v-model="fields.protocol" class="input" data-test="quick-create-protocol">
            <option v-for="p in PROTOCOLS" :key="p" :value="p">{{ t(`admin.proxies.protocols.${p}`) }}</option>
          </select>
        </div>
        <div>
          <label :for="`${uid}-host`" class="input-label">{{ t('admin.proxies.host') }}</label>
          <input
            :id="`${uid}-host`"
            v-model="fields.host"
            type="text"
            class="input"
            autocomplete="off"
            :placeholder="t('admin.proxies.form.hostPlaceholder')"
            data-test="quick-create-host"
            @keydown.enter.prevent="primaryAction"
          />
        </div>
        <div>
          <label :for="`${uid}-port`" class="input-label">{{ t('admin.proxies.port') }}</label>
          <input
            :id="`${uid}-port`"
            v-model.number="fields.port"
            type="number"
            min="1"
            max="65535"
            class="input"
            :placeholder="t('admin.proxies.form.portPlaceholder')"
            data-test="quick-create-port"
            @keydown.enter.prevent="primaryAction"
          />
        </div>
      </div>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <div>
          <label :for="`${uid}-username`" class="input-label">{{ t('admin.proxies.username') }}</label>
          <input
            :id="`${uid}-username`"
            v-model="fields.username"
            type="text"
            class="input"
            autocomplete="off"
            :placeholder="t('admin.proxies.optionalAuth')"
            data-test="quick-create-username"
            @keydown.enter.prevent="primaryAction"
          />
        </div>
        <div>
          <label :for="`${uid}-password`" class="input-label">{{ t('admin.proxies.password') }}</label>
          <div class="relative">
            <input
              :id="`${uid}-password`"
              v-model="fields.password"
              :type="passwordVisible ? 'text' : 'password'"
              class="input pr-10"
              autocomplete="new-password"
              :placeholder="t('admin.proxies.optionalAuth')"
              data-test="quick-create-password"
              @keydown.enter.prevent="primaryAction"
            />
            <button
              type="button"
              class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300"
              :aria-label="passwordVisible ? t('admin.proxies.quickCreate.hidePassword') : t('admin.proxies.quickCreate.showPassword')"
              :aria-pressed="passwordVisible"
              @click="passwordVisible = !passwordVisible"
            >
              <Icon :name="passwordVisible ? 'eyeOff' : 'eye'" size="md" />
            </button>
          </div>
        </div>
      </div>

      <div>
        <label :for="`${uid}-name`" class="input-label">{{ t('admin.proxies.name') }}</label>
        <input
          :id="`${uid}-name`"
          v-model="fields.name"
          type="text"
          class="input"
          autocomplete="off"
          :placeholder="t('admin.proxies.enterProxyName')"
          data-test="quick-create-name"
          @input="nameTouched = true"
          @keydown.enter.prevent="primaryAction"
        />
      </div>
    </fieldset>

    <p v-if="validationError" class="input-error-text mt-2" role="alert" data-test="quick-create-validation">
      {{ validationError }}
    </p>

    <!-- Failure -->
    <div
      v-if="status === 'failed'"
      class="mt-3 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-800/50 dark:bg-red-900/20 dark:text-red-300"
      role="alert"
      data-test="quick-create-error"
    >
      <p class="font-medium">
        {{ createdProxy ? t('admin.proxies.quickCreate.testFailed') : t('admin.proxies.quickCreate.createFailed') }}
      </p>
      <p class="mt-1 break-words">{{ errorMessage }}</p>
    </div>

    <!-- Success -->
    <div
      v-if="status === 'passed' && testResult"
      class="mt-3 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-800 dark:border-emerald-800/50 dark:bg-emerald-900/20 dark:text-emerald-300"
      role="status"
      data-test="quick-create-success"
    >
      <p class="flex items-center gap-1.5 font-medium">
        <Icon name="checkCircle" size="sm" />
        {{ t('admin.proxies.quickCreate.testPassed') }}
      </p>
      <p class="mt-1 break-words" data-test="quick-create-exit">
        {{ t('admin.proxies.quickCreate.exitIp') }}: {{ testResult.ip_address || '-' }}
        <span class="mx-1" aria-hidden="true">·</span>
        {{ t('admin.proxies.quickCreate.country') }}: {{ countryLabel }}
      </p>
    </div>
    <div
      v-if="status === 'passed' && unsupportedCountry"
      class="mt-2 flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-800/50 dark:bg-amber-900/20 dark:text-amber-300"
      role="alert"
      data-test="quick-create-country-warning"
    >
      <Icon name="exclamationTriangle" size="sm" class="mt-0.5 flex-shrink-0" />
      <span>{{ t('admin.proxies.quickCreate.unsupportedCountry', { country: countryLabel }) }}</span>
    </div>

    <!-- Actions -->
    <div class="mt-3 flex flex-wrap justify-end gap-2">
      <template v-if="status === 'passed'">
        <button type="button" class="btn btn-primary btn-sm" data-test="quick-create-done" @click="emit('close')">
          {{ t('admin.proxies.quickCreate.done') }}
        </button>
      </template>
      <template v-else>
        <button
          v-if="createdProxy"
          type="button"
          class="btn btn-danger btn-sm"
          :disabled="busy"
          data-test="quick-create-delete"
          @click="handleDelete"
        >
          {{ status === 'deleting' ? t('admin.proxies.quickCreate.deleting') : t('admin.proxies.quickCreate.deleteProxy') }}
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="busy"
          data-test="quick-create-cancel"
          @click="emit('close')"
        >
          {{ t('common.cancel') }}
        </button>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          :disabled="busy"
          data-test="quick-create-save"
          @click="primaryAction"
        >
          {{ primaryLabel }}
        </button>
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import Icon from '@/components/icons/Icon.vue'
import type { Proxy, ProxyProtocol } from '@/types'
import { formatProxyHostPort, parseProxyUrl } from '@/utils/proxyUrl'
import { extractApiErrorMessage } from '@/utils/apiError'
import { isAnthropicUnsupportedCountry } from '@/constants/anthropicRegions'

export interface QuickCreateTestResult {
  success: boolean
  message: string
  latency_ms?: number
  ip_address?: string
  country?: string
  country_code?: string
}

export type QuickCreateStatus = 'editing' | 'saving' | 'testing' | 'deleting' | 'failed' | 'passed'

const PROTOCOLS: ProxyProtocol[] = ['socks5', 'socks5h', 'http', 'https']

const emit = defineEmits<{
  /** A proxy row now exists on the server (tracked by the parent for cleanup). */
  created: [proxy: Proxy]
  /** The proxy passed the connectivity test: add it to the list and select it. */
  ready: [proxy: Proxy, result: QuickCreateTestResult]
  deleted: [id: number]
  status: [status: QuickCreateStatus]
  close: []
}>()

const { t } = useI18n()
const uid = `proxy-qc-${Math.random().toString(36).slice(2, 9)}`

const pasteRef = ref<HTMLTextAreaElement | null>(null)
onMounted(() => nextTick(() => pasteRef.value?.focus()))

const pasteText = ref('')
const pasteInvalid = ref(false)
const nameTouched = ref(false)
const passwordVisible = ref(false)
const fields = reactive({
  name: '',
  protocol: 'socks5' as ProxyProtocol,
  host: '',
  port: null as number | null,
  username: '',
  password: ''
})

const status = ref<QuickCreateStatus>('editing')
const createdProxy = ref<Proxy | null>(null)
const testResult = ref<QuickCreateTestResult | null>(null)
const errorMessage = ref('')
const validationError = ref('')

const busy = computed(() => ['saving', 'testing', 'deleting'].includes(status.value))
const locked = computed(() => busy.value || status.value === 'passed')

watch(status, (s) => emit('status', s), { immediate: true })

// Name follows host:port until the user edits it.
watch(
  () => [fields.host, fields.port] as const,
  ([host, port]) => {
    if (nameTouched.value) return
    fields.name = host.trim() && port ? formatProxyHostPort(host, port) : ''
  }
)

const applyPaste = () => {
  const text = pasteText.value.trim()
  if (!text) {
    pasteInvalid.value = false
    return
  }
  const parsed = parseProxyUrl(text)
  pasteInvalid.value = !parsed
  if (!parsed) return
  fields.protocol = parsed.protocol
  fields.host = parsed.host
  fields.port = parsed.port
  fields.username = parsed.username
  fields.password = parsed.password
}

const primaryLabel = computed(() => {
  if (status.value === 'saving') return t('admin.proxies.quickCreate.saving')
  if (status.value === 'testing') return t('admin.proxies.quickCreate.testing')
  if (createdProxy.value) return t('admin.proxies.quickCreate.retry')
  return t('admin.proxies.quickCreate.saveAndTest')
})

const countryLabel = computed(() => {
  const r = testResult.value
  if (!r) return '-'
  const code = r.country_code?.trim().toUpperCase()
  if (r.country && code) return `${r.country} (${code})`
  return r.country || code || '-'
})

const unsupportedCountry = computed(() => isAnthropicUnsupportedCountry(testResult.value?.country_code))

const validate = (): string => {
  if (!fields.host.trim()) return t('admin.proxies.hostRequired')
  const port = Number(fields.port)
  if (!Number.isInteger(port) || port < 1 || port > 65535) return t('admin.proxies.portInvalid')
  if (!fields.name.trim()) return t('admin.proxies.nameRequired')
  return ''
}

const buildPayload = () => ({
  name: fields.name.trim(),
  protocol: fields.protocol,
  host: fields.host.trim().replace(/^\[|\]$/g, ''),
  port: Number(fields.port),
  username: fields.username.trim() || null,
  password: fields.password.trim() || null
})

// One Idempotency-Key per distinct payload: a repeated click (or a network retry)
// with the same content replays the first create instead of making a second proxy,
// while edited content gets a fresh key so the server does not reject it as a
// key/payload conflict.
let idempotency: { signature: string; key: string } | null = null
const idempotencyKeyFor = (payload: object): string => {
  const signature = JSON.stringify(payload)
  if (!idempotency || idempotency.signature !== signature) {
    const id = globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`
    idempotency = { signature, key: `proxy-quick-create-${id}` }
  }
  return idempotency.key
}

const runTest = async (proxy: Proxy) => {
  status.value = 'testing'
  try {
    const result = await adminAPI.proxies.testProxy(proxy.id)
    if (result.success) {
      testResult.value = result
      status.value = 'passed'
      emit('ready', proxy, result)
      return
    }
    errorMessage.value = result.message || t('admin.proxies.testFailed')
  } catch (error: unknown) {
    errorMessage.value = extractApiErrorMessage(error, t('admin.proxies.testFailed'))
  }
  testResult.value = null
  status.value = 'failed'
}

const primaryAction = async () => {
  if (locked.value) return
  validationError.value = validate()
  if (validationError.value) return
  const payload = buildPayload()
  errorMessage.value = ''
  status.value = 'saving'

  let proxy: Proxy
  try {
    if (createdProxy.value) {
      // Edit and retry: update the same proxy instead of creating another one.
      proxy = await adminAPI.proxies.update(createdProxy.value.id, payload)
      createdProxy.value = proxy
    } else {
      proxy = await adminAPI.proxies.create(payload, { idempotencyKey: idempotencyKeyFor(payload) })
      createdProxy.value = proxy
      emit('created', proxy)
    }
  } catch (error: unknown) {
    errorMessage.value = extractApiErrorMessage(error, t('admin.proxies.quickCreate.createFailed'))
    status.value = 'failed'
    return
  }
  await runTest(proxy)
}

const handleDelete = async () => {
  const proxy = createdProxy.value
  if (!proxy || busy.value) return
  status.value = 'deleting'
  try {
    await adminAPI.proxies.delete(proxy.id)
  } catch (error: unknown) {
    errorMessage.value = extractApiErrorMessage(error, t('admin.proxies.quickCreate.deleteFailed'))
    status.value = 'failed'
    return
  }
  createdProxy.value = null
  idempotency = null
  errorMessage.value = ''
  status.value = 'editing'
  emit('deleted', proxy.id)
}

defineExpose({ status, createdProxy })
</script>

<style scoped>
.quick-create {
  @apply mt-3 rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-600 dark:bg-dark-800/60;
}
</style>
