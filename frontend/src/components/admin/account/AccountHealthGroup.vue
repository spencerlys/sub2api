<template>
  <section :data-testid="`account-health-group-${groupKey}`">
    <button
      type="button"
      class="flex w-full items-start gap-3 px-4 py-3 text-left transition-colors hover:bg-gray-50 focus:outline-none focus-visible:bg-gray-50 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-500 dark:hover:bg-dark-700/40 dark:focus-visible:bg-dark-700/40 sm:items-center sm:px-6"
      :aria-expanded="open"
      :data-testid="`account-health-group-toggle-${groupKey}`"
      @click="emit('toggle')"
    >
      <Icon
        :name="open ? 'chevronDown' : 'chevronRight'"
        size="sm"
        class="mt-0.5 flex-shrink-0 text-gray-400 dark:text-gray-500 sm:mt-0"
        aria-hidden="true"
      />
      <span class="min-w-0 flex-1 text-sm" :data-testid="`account-health-group-facts-${groupKey}`">
        <span class="break-all font-medium text-gray-900 dark:text-white">{{ label }}</span>
        <span class="text-gray-500 dark:text-gray-400">{{ facts }}</span>
      </span>
      <span class="flex-shrink-0 font-semibold tabular-nums text-gray-900 dark:text-white" :data-testid="`account-health-group-total-${groupKey}`">
        {{ formatMoney(total) }}
      </span>
    </button>
    <ul
      v-if="open"
      class="divide-y divide-gray-100 border-t border-gray-100 bg-gray-50/50 dark:divide-dark-700/70 dark:border-dark-700/70 dark:bg-dark-900/20"
    >
      <AccountHealthRow v-for="item in items" :key="item.id" :item="item" :period="period" :technical="technical" indent />
    </ul>
  </section>
</template>

<script setup lang="ts">
import type { AccountHealthItem } from '@/api/admin/accountHealth'
import Icon from '@/components/icons/Icon.vue'
import { formatMoney, type UsagePeriod } from '@/views/admin/accountHealthFormat'
import AccountHealthRow from './AccountHealthRow.vue'

// One owner's accounts behind a single line of facts: who, how many accounts and
// how many are healthy or faulty, and their usage in the chosen period.
defineProps<{
  groupKey: string
  label: string
  /** " (15 accounts — 10 healthy / 5 faulty)", spacing included per locale */
  facts: string
  total: number
  /** Already sorted: healthy first, faulty last. */
  items: AccountHealthItem[]
  period: UsagePeriod
  open: boolean
  technical?: boolean
}>()

const emit = defineEmits<{ (e: 'toggle'): void }>()
</script>
