import { computed, ref } from 'vue'
import { adminAPI } from '@/api/admin'
import type { Proxy } from '@/types'

/**
 * Tracks proxies created inline from an account form (ProxySelector allowCreate)
 * for the lifetime of one open dialog:
 *  - proxies that passed their test are merged into the selector list;
 *  - `pending` gates the form while an inline proxy has not passed its test;
 *  - on close, proxies created here but not used by a saved account trigger a
 *    "delete the proxy you just created?" prompt.
 */
export function useInlineProxySession(options: {
  onAdded?: (proxy: Proxy) => void
  onDeleted?: (id: number) => void
  onDeleteFailed?: (error: unknown) => void
} = {}) {
  const createdIds = ref<number[]>([])
  const usedIds = ref<number[]>([])
  const addedProxies = ref<Proxy[]>([])
  const pending = ref(false)
  const showCleanupPrompt = ref(false)
  const cleaningUp = ref(false)
  let afterPrompt: (() => void) | null = null

  const unusedIds = computed(() => createdIds.value.filter((id) => !usedIds.value.includes(id)))

  const trackCreated = (proxy: Proxy) => {
    if (!createdIds.value.includes(proxy.id)) createdIds.value.push(proxy.id)
  }

  const trackAdded = (proxy: Proxy) => {
    trackCreated(proxy)
    addedProxies.value = [proxy, ...addedProxies.value.filter((p) => p.id !== proxy.id)]
    options.onAdded?.(proxy)
  }

  const trackDeleted = (id: number) => {
    createdIds.value = createdIds.value.filter((x) => x !== id)
    addedProxies.value = addedProxies.value.filter((p) => p.id !== id)
    options.onDeleted?.(id)
  }

  /** Call when an account was saved with this proxy. */
  const markUsed = (id: number | null | undefined) => {
    if (id != null && !usedIds.value.includes(id)) usedIds.value.push(id)
  }

  const setPending = (value: boolean) => {
    pending.value = value
  }

  /** Inline proxies first (newest), then the parent's list, without duplicates. */
  const mergeProxies = (base: Proxy[]): Proxy[] => {
    if (addedProxies.value.length === 0) return base
    const baseIds = new Set(base.map((p) => p.id))
    return [...addedProxies.value.filter((p) => !baseIds.has(p.id)), ...base]
  }

  const reset = () => {
    createdIds.value = []
    usedIds.value = []
    addedProxies.value = []
    pending.value = false
    showCleanupPrompt.value = false
    cleaningUp.value = false
    afterPrompt = null
  }

  /** Close the dialog, first asking about unused inline proxies if there are any. */
  const requestClose = (close: () => void) => {
    if (unusedIds.value.length > 0) {
      afterPrompt = close
      showCleanupPrompt.value = true
      return
    }
    reset()
    close()
  }

  const finish = () => {
    const close = afterPrompt
    reset()
    close?.()
  }

  const confirmDelete = async () => {
    if (cleaningUp.value) return
    cleaningUp.value = true
    for (const id of [...unusedIds.value]) {
      try {
        await adminAPI.proxies.delete(id)
        trackDeleted(id)
      } catch (error: unknown) {
        options.onDeleteFailed?.(error)
      }
    }
    finish()
  }

  const keep = () => {
    if (cleaningUp.value) return
    finish()
  }

  return {
    pending,
    showCleanupPrompt,
    cleaningUp,
    unusedIds,
    trackCreated,
    trackAdded,
    trackDeleted,
    markUsed,
    setPending,
    mergeProxies,
    requestClose,
    confirmDelete,
    keep,
    reset
  }
}
