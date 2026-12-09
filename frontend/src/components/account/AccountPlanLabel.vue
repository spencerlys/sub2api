<template>
  <span
    v-if="reportedLabel"
    :class="[chipClass, reportedClass]"
    data-testid="account-plan-label"
    data-plan-source="reported"
  >
    <GrokFreeIcon v-if="reportedIcon === 'grok-free'" />
    <Icon v-else-if="reportedIcon === 'bolt'" name="bolt" size="xs" aria-hidden="true" />
    <span>{{ reportedLabel }}</span>
  </span>
  <HelpTooltip
    v-else-if="estimateLabel && estimate"
    class="!ml-0 w-fit"
    width-class="w-72"
    data-testid="account-plan-estimate"
  >
    <template #trigger>
      <span
        :class="[chipClass, estimateClass, 'cursor-help']"
        :aria-label="t('admin.accounts.planEstimate.ariaLabel', { plan: estimateLabel })"
        data-testid="account-plan-label"
        data-plan-source="estimate"
      >
        ≈ {{ estimateLabel }}
      </span>
    </template>
    <div class="space-y-1" data-testid="account-plan-estimate-detail">
      <p class="font-medium">{{ t('admin.accounts.planEstimate.title') }}</p>
      <p>
        {{
          t('admin.accounts.planEstimate.evidence', {
            start: formatDateTime(estimate.window_start),
            cost: formatUSD(estimate.window_cost_usd),
            utilization: formatPercent(estimate.utilization),
            full: formatUSD(estimate.full_window_usd)
          })
        }}
      </p>
      <p>{{ t('admin.accounts.planEstimate.measuredAt', { time: formatDateTime(estimate.measured_at) }) }}</p>
      <p>{{ t('admin.accounts.planEstimate.reference') }}</p>
      <p class="text-gray-300">{{ t('admin.accounts.planEstimate.caveat') }}</p>
    </div>
  </HelpTooltip>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ClaudePlanEstimate } from '@/types'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import GrokFreeIcon from '@/components/common/GrokFreeIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  claudePlanChipClass,
  claudePlanLabel,
  reportedPlanChipClass,
  reportedPlanIcon,
  reportedPlanLabel
} from '@/utils/accountPlan'
import { formatDateTime } from '@/utils/format'

// One label per account, above its name: the plan the provider reports, or for
// Claude subscriptions the backend's estimate, marked "≈" with its evidence.
const props = defineProps<{
  platform: string
  /** Provider-reported plan (credentials.plan_type, Grok billing, Antigravity tier). */
  planType?: string | null
  /** Claude estimate from the accounts API; ignored when a reported plan exists. */
  estimate?: ClaudePlanEstimate | null
}>()

const { t } = useI18n()

const chipClass = 'inline-flex w-fit items-center gap-1 rounded px-1.5 py-0.5 text-[10px] font-medium leading-4'

const reportedLabel = computed(() =>
  reportedPlanLabel(props.platform, props.planType, t('admin.accounts.subscriptionAbnormal'))
)
const reportedClass = computed(() => reportedPlanChipClass(props.platform, props.planType))
const reportedIcon = computed(() => reportedPlanIcon(props.platform, props.planType))

const estimateLabel = computed(() =>
  props.platform === 'anthropic' ? claudePlanLabel(props.estimate?.plan) : ''
)
const estimateClass = computed(() => claudePlanChipClass(props.estimate?.plan))

function formatUSD(value: number): string {
  return `$${value.toFixed(2)}`
}

function formatPercent(value: number): string {
  return `${Math.round(value * 100)}%`
}
</script>
