<template>
  <AppLayout>
    <div v-if="isAdmin" class="space-y-6" data-testid="account-tiers-view">
      <!-- 1. Preset Cards + Fine-Tuning Workbench -->
      <section class="card p-5 space-y-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.accountTiers.presetSectionTitle') }}
              </h2>
              <span
                class="inline-flex items-center rounded-full bg-primary-50 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
              >
                {{ t('admin.accountTiers.adminOnlyBadge') }}
              </span>
            </div>
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
              {{ t('admin.accountTiers.presetSectionHint') }}
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="btn btn-secondary text-xs"
              data-testid="reset-preset-defaults"
              @click="resetAllPresets"
            >
              {{ t('admin.accountTiers.resetDefaults') }}
            </button>
            <button
              type="button"
              class="btn btn-secondary text-xs"
              data-testid="save-preset-template"
              @click="savePresetsToStorage"
            >
              {{ t('admin.accountTiers.saveCustomTemplate') }}
            </button>
          </div>
        </div>

        <!-- Provider tabs: every provider has its own preset set and saved values -->
        <div class="flex flex-wrap items-center gap-2" role="tablist" data-testid="provider-tabs">
          <button
            v-for="provider in TIER_PROVIDERS"
            :key="provider"
            type="button"
            role="tab"
            :aria-selected="activeProvider === provider"
            :data-testid="`provider-tab-${provider}`"
            class="inline-flex items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors"
            :class="
              activeProvider === provider
                ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
            "
            @click="selectProvider(provider)"
          >
            {{ t(`admin.accountTiers.providers.${provider}`) }}
            <span class="rounded bg-gray-100 px-1.5 text-[11px] text-gray-500 dark:bg-dark-700 dark:text-gray-400">
              {{ providerAccountCounts[provider] }}
            </span>
          </button>
        </div>
        <p class="text-xs text-gray-500 dark:text-gray-400" data-testid="provider-hint">
          {{ t(`admin.accountTiers.providerHints.${activeProvider}`) }}
        </p>

        <!-- Preset cards for the active provider -->
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <button
            v-for="preset in activeDefinitions"
            :key="preset.id"
            type="button"
            :data-testid="`preset-card-${preset.id}`"
            class="flex flex-col justify-between rounded-xl border p-3.5 text-left transition-all"
            :class="
              activePresetId === preset.id
                ? 'border-primary-500 bg-primary-50/60 ring-2 ring-primary-500/20 dark:border-primary-400 dark:bg-primary-900/20'
                : 'border-gray-200 bg-white hover:border-gray-300 dark:border-dark-600 dark:bg-dark-800 dark:hover:border-dark-500'
            "
            @click="selectPreset(preset.id)"
          >
            <div>
              <div class="flex items-center justify-between gap-2">
                <span class="font-semibold text-sm text-gray-900 dark:text-white">
                  {{ t(`admin.accountTiers.presets.${preset.id}.name`) }}
                </span>
                <span
                  class="inline-flex items-center rounded-md px-2 py-0.5 text-[11px] font-medium"
                  :class="badgeToneClass(preset.badgeTone)"
                >
                  {{ t(`admin.accountTiers.presets.${preset.id}.tag`) }}
                </span>
              </div>
              <p class="mt-1.5 text-xs leading-relaxed text-gray-500 dark:text-gray-400">
                {{ t(`admin.accountTiers.presets.${preset.id}.summary`) }}
              </p>
            </div>

            <div class="mt-3 flex flex-wrap items-center gap-1.5 pt-2 border-t border-gray-100 dark:border-dark-700 text-[11px] font-mono text-gray-600 dark:text-gray-300">
              <span class="rounded bg-gray-100 px-1.5 py-0.5 dark:bg-dark-700">
                P{{ activeValues[preset.id]!.priority }}
              </span>
              <span class="rounded bg-gray-100 px-1.5 py-0.5 dark:bg-dark-700">
                C:{{ activeValues[preset.id]!.concurrency }} / LF:{{ activeValues[preset.id]!.load_factor }}
              </span>
              <span
                v-if="activeProvider === 'anthropic' && activeValues[preset.id]!.base_rpm > 0"
                class="rounded bg-gray-100 px-1.5 py-0.5 dark:bg-dark-700"
              >
                {{ activeValues[preset.id]!.base_rpm }}RPM
              </span>
              <span
                v-if="activeProvider === 'anthropic' && activeValues[preset.id]!.window_cost_limit > 0"
                class="rounded bg-amber-50 px-1.5 py-0.5 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
              >
                ${{ activeValues[preset.id]!.window_cost_limit }}/5h
              </span>
            </div>
          </button>
        </div>

        <!-- Editable Fine-Tuning Fields for Active Preset -->
        <div class="rounded-xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-600 dark:bg-dark-800/60 space-y-4">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <div>
              <label class="input-label">{{ t('admin.accountTiers.fields.priority') }}</label>
              <input
                v-model.number="activePreset.priority"
                type="number"
                min="1"
                max="999"
                class="input"
                data-testid="editor-priority"
              />
              <p class="input-hint">{{ t('admin.accountTiers.fields.priorityHint') }}</p>
            </div>

            <div>
              <label class="input-label">{{ t('admin.accountTiers.fields.concurrency') }}</label>
              <input
                v-model.number="activePreset.concurrency"
                type="number"
                min="1"
                max="1000"
                class="input"
                data-testid="editor-concurrency"
              />
              <p class="input-hint">{{ t('admin.accountTiers.fields.concurrencyHint') }}</p>
            </div>

            <div>
              <label class="input-label">{{ t('admin.accountTiers.fields.loadFactor') }}</label>
              <input
                v-model.number="activePreset.load_factor"
                type="number"
                min="1"
                max="10000"
                class="input"
                data-testid="editor-load-factor"
              />
              <p class="input-hint">{{ t('admin.accountTiers.fields.loadFactorHint') }}</p>
            </div>

            <div v-if="activeProvider === 'antigravity'" class="flex flex-col justify-center" data-testid="editor-tls-locked">
              <span class="text-sm font-medium text-gray-800 dark:text-gray-200">
                {{ t('admin.accountTiers.fields.tlsFingerprint') }}: {{ t('admin.accountTiers.fields.tlsLockedOff') }}
              </span>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.accountTiers.fields.tlsLockedOffHint') }}
              </p>
            </div>
            <div v-else class="flex flex-col justify-center">
              <label class="inline-flex items-center gap-2 cursor-pointer">
                <input
                  v-model="activePreset.enable_tls_fingerprint"
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  data-testid="editor-tls-fingerprint"
                />
                <span class="text-sm font-medium text-gray-800 dark:text-gray-200">
                  {{ t('admin.accountTiers.fields.tlsFingerprint') }}
                </span>
              </label>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.accountTiers.fields.tlsFingerprintHint') }}
              </p>
            </div>
          </div>

          <div v-if="activeProvider === 'anthropic'" class="border-t border-gray-200 pt-3 dark:border-dark-600">
            <p class="mb-3 text-xs font-medium text-gray-600 dark:text-gray-300">
              {{ t('admin.accountTiers.fields.anthropicSection') }}
            </p>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
              <div>
                <label class="input-label text-xs">{{ t('admin.accountTiers.fields.maxSessions') }}</label>
                <input
                  v-model.number="activePreset.max_sessions"
                  type="number"
                  min="0"
                  max="500"
                  class="input"
                  data-testid="editor-max-sessions"
                />
                <p class="input-hint">{{ t('admin.accountTiers.fields.maxSessionsHint') }}</p>
              </div>
              <div>
                <label class="input-label text-xs">{{ t('admin.accountTiers.fields.idleTimeout') }}</label>
                <input
                  v-model.number="activePreset.session_idle_timeout_minutes"
                  type="number"
                  min="1"
                  max="1440"
                  class="input"
                  data-testid="editor-idle-timeout"
                />
                <p class="input-hint">{{ t('admin.accountTiers.fields.idleTimeoutHint') }}</p>
              </div>
              <div>
                <label class="input-label text-xs">{{ t('admin.accountTiers.fields.baseRpm') }}</label>
                <input
                  v-model.number="activePreset.base_rpm"
                  type="number"
                  min="0"
                  max="10000"
                  class="input"
                  data-testid="editor-base-rpm"
                />
                <p class="input-hint">{{ t('admin.accountTiers.fields.baseRpmHint') }}</p>
              </div>
              <div>
                <label class="input-label text-xs">{{ t('admin.accountTiers.fields.stickyBuffer') }}</label>
                <input
                  v-model.number="activePreset.rpm_sticky_buffer"
                  type="number"
                  min="0"
                  max="1000"
                  class="input"
                  data-testid="editor-sticky-buffer"
                />
                <p class="input-hint">{{ t('admin.accountTiers.fields.stickyBufferHint') }}</p>
              </div>
              <div>
                <label class="input-label text-xs">{{ t('admin.accountTiers.fields.windowCostLimit') }}</label>
                <input
                  v-model.number="activePreset.window_cost_limit"
                  type="number"
                  min="0"
                  step="1"
                  class="input"
                  data-testid="editor-window-cost"
                />
                <p class="input-hint">{{ t('admin.accountTiers.fields.windowCostLimitHint') }}</p>
              </div>
              <div>
                <label class="input-label text-xs">{{ t('admin.accountTiers.fields.windowCostReserve') }}</label>
                <input
                  v-model.number="activePreset.window_cost_sticky_reserve"
                  type="number"
                  min="0"
                  step="1"
                  class="input"
                  data-testid="editor-window-reserve"
                />
                <p class="input-hint">{{ t('admin.accountTiers.fields.windowCostReserveHint') }}</p>
              </div>
            </div>
          </div>
          <ul
            v-if="activePresetWarnings.length > 0"
            class="list-disc space-y-0.5 pl-5 text-xs text-amber-700 dark:text-amber-300"
            data-testid="preset-warnings"
          >
            <li v-for="w in activePresetWarnings" :key="w">{{ t(`admin.accountTiers.warnings.${w}`) }}</li>
          </ul>
        </div>
      </section>

      <!-- 2. Account Filter & Batch Apply Table -->
      <section class="card p-5 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <select
              v-model="platformFilter"
              class="input w-auto min-w-[140px] py-1.5 text-sm"
              data-testid="filter-platform"
            >
              <option value="">{{ t('admin.accountTiers.allPlatformsInProvider') }}</option>
              <option v-for="plat in availablePlatforms" :key="plat" :value="plat">
                {{ plat }}
              </option>
            </select>

            <select
              v-model="statusFilter"
              class="input w-auto min-w-[140px] py-1.5 text-sm"
              data-testid="filter-status"
            >
              <option value="all">{{ t('admin.accountTiers.allStatuses') }}</option>
              <option value="schedulable">{{ t('admin.accountTiers.statusSchedulable') }}</option>
              <option value="active">{{ t('admin.accountTiers.statusActive') }}</option>
              <option value="error">{{ t('admin.accountTiers.statusError') }}</option>
            </select>

            <input
              v-model="searchQuery"
              type="text"
              class="input w-60 py-1.5 text-sm"
              :placeholder="t('admin.accountTiers.searchPlaceholder')"
              data-testid="filter-search"
            />
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <template v-if="selectedIds.length > 0">
              <span class="text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('admin.accountTiers.selectedCount', { count: selectedIds.length }) }}
              </span>
              <button
                type="button"
                class="btn btn-secondary text-xs"
                @click="selectedIds = []"
              >
                {{ t('admin.accountTiers.clearSelection') }}
              </button>
            </template>

            <button
              type="button"
              class="btn btn-primary text-xs"
              :disabled="applying || selectedIds.length === 0"
              data-testid="batch-apply-active-preset"
              @click="requestApply(selectedAccounts, activePresetId)"
            >
              {{
                applying
                  ? t('admin.accountTiers.applying')
                  : t('admin.accountTiers.applyToSelected', {
                      preset: t(`admin.accountTiers.presets.${activePresetId}.name`),
                      count: selectedIds.length
                    })
              }}
            </button>

            <button
              type="button"
              class="btn btn-secondary"
              :disabled="loading"
              :title="t('common.refresh')"
              data-testid="refresh-accounts"
              @click="loadAccounts"
            >
              <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
            </button>
          </div>
        </div>

        <!-- Account Table -->
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-dark-700 text-sm">
            <thead>
              <tr class="text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-gray-400">
                <th class="w-10 py-3 px-3">
                  <input
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                    :checked="isAllFilteredSelected"
                    data-testid="select-all-accounts"
                    @change="toggleSelectAllFiltered"
                  />
                </th>
                <th class="py-3 px-3">{{ t('admin.accountTiers.columns.account') }}</th>
                <th class="py-3 px-3">{{ t('admin.accountTiers.columns.addedAt') }}</th>
                <th class="py-3 px-3">{{ t('admin.accountTiers.columns.currentTier') }}</th>
                <th class="py-3 px-3">{{ t('admin.accountTiers.columns.scheduling') }}</th>
                <th class="py-3 px-3">{{ t('admin.accountTiers.columns.rateControl') }}</th>
                <th class="py-3 px-3">{{ t('admin.accountTiers.columns.antiBan') }}</th>
                <th class="py-3 px-3">{{ t('admin.accountTiers.columns.quickApply') }}</th>
              </tr>
            </thead>
            <tbody v-if="filteredAccounts.length > 0" class="divide-y divide-gray-100 dark:divide-dark-700/60">
              <tr
                v-for="row in filteredAccounts"
                :key="row.id"
                :data-testid="`tier-account-row-${row.id}`"
                class="hover:bg-gray-50/70 dark:hover:bg-dark-800/50"
              >
                <td class="py-3 px-3">
                  <input
                    type="checkbox"
                    class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                    :checked="selectedSet.has(row.id)"
                    :data-testid="`select-account-${row.id}`"
                    @change="toggleSelectOne(row.id)"
                  />
                </td>

                <!-- Account Name + Platform + Status -->
                <td class="py-3 px-3">
                  <div class="flex flex-col gap-1">
                    <div class="flex items-center gap-2">
                      <span class="font-mono text-xs text-gray-400">#{{ row.id }}</span>
                      <span class="font-medium text-gray-900 dark:text-white">{{ row.name }}</span>
                      <span
                        class="inline-flex items-center rounded px-1.5 py-0.5 text-[11px] font-medium"
                        :class="
                          row.status === 'active' && row.schedulable
                            ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                            : row.status === 'error'
                              ? 'bg-rose-50 text-rose-700 dark:bg-rose-900/30 dark:text-rose-300'
                              : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
                        "
                      >
                        {{
                          row.status === 'active' && row.schedulable
                            ? t('admin.accountTiers.badges.schedulable')
                            : row.status === 'error'
                              ? 'error'
                              : t('admin.accountTiers.badges.paused')
                        }}
                      </span>
                    </div>
                    <div class="flex flex-wrap items-center gap-1.5" :data-testid="`plan-tag-${row.id}`">
                      <PlatformTypeBadge :platform="row.platform" :type="row.type" />
                      <!-- Approximate subscription: the plan the provider reports, or the Claude estimate. -->
                      <span
                        v-if="planNotKnownYet(row)"
                        class="inline-flex w-fit cursor-help items-center rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium leading-4 text-gray-500 dark:bg-dark-700 dark:text-gray-400"
                        :title="t('admin.accountTiers.planUnknownHint')"
                        :data-testid="`plan-unknown-${row.id}`"
                      >
                        {{ t('admin.accountTiers.planUnknown') }}
                      </span>
                      <AccountPlanLabel
                        v-else
                        :platform="row.platform"
                        :plan-type="accountPlanLabelType(row)"
                        :estimate="row.plan_estimate"
                      />
                    </div>
                  </div>
                </td>

                <!-- Date and time the account was added -->
                <td
                  class="whitespace-nowrap py-3 px-3 text-xs text-gray-600 dark:text-gray-300"
                  :data-testid="`added-at-${row.id}`"
                >
                  {{ (row.created_at && formatDateTimeToMinute(row.created_at)) || '—' }}
                </td>

                <!-- Detected Tier -->
                <td class="py-3 px-3">
                  <span
                    class="inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium"
                    :class="detectedTierClass(row)"
                    :data-testid="`detected-tier-${row.id}`"
                  >
                    {{ t(`admin.accountTiers.presets.${detectedTiers.get(row.id) ?? 'custom'}.name`) }}
                  </span>
                  <p
                    v-if="estimateAboveTierHint(row)"
                    class="mt-1 text-[11px] text-amber-700 dark:text-amber-300"
                    :data-testid="`estimate-above-tier-${row.id}`"
                  >
                    {{ estimateAboveTierHint(row) }}
                  </p>
                </td>

                <!-- Priority / Concurrency / Load Factor -->
                <td class="py-3 px-3 font-mono text-xs text-gray-800 dark:text-gray-200">
                  P{{ row.priority }} · C:{{ row.concurrency }} / LF:{{ row.load_factor ?? row.concurrency }}
                </td>

                <!-- Sessions / RPM / 5h Window Spend -->
                <td class="py-3 px-3 text-xs text-gray-700 dark:text-gray-300">
                  <template v-if="isAnthropicSubscriptionAccount(row)">
                    <div>
                      {{
                        row.max_sessions
                          ? t('admin.accountTiers.badges.sessionsUnit', { n: row.max_sessions })
                          : t('admin.accountTiers.badges.unlimited')
                      }}
                      ·
                      {{
                        row.base_rpm
                          ? t('admin.accountTiers.badges.rpmUnit', {
                              rpm: row.base_rpm,
                              buf: row.rpm_sticky_buffer ?? 0
                            })
                          : t('admin.accountTiers.badges.unlimited')
                      }}
                    </div>
                    <div class="mt-0.5 text-[11px] text-gray-500 dark:text-gray-400">
                      5h:
                      {{
                        row.window_cost_limit && row.window_cost_limit > 0
                          ? `$${row.window_cost_limit}`
                          : t('admin.accountTiers.badges.unlimited')
                      }}
                    </div>
                  </template>
                  <span v-else class="text-gray-400">—</span>
                </td>

                <!-- Anti-ban flags -->
                <td class="py-3 px-3">
                  <div class="flex flex-wrap gap-1 text-[11px]">
                    <span
                      v-if="row.platform !== 'antigravity' && (row.enable_tls_fingerprint || row.extra?.enable_tls_fingerprint)"
                      class="rounded bg-emerald-50 px-1.5 py-0.5 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
                    >
                      {{ t('admin.accountTiers.badges.tlsOn') }}
                    </span>
                    <span
                      v-if="row.session_id_masking_enabled || row.extra?.session_id_masking_enabled"
                      class="rounded bg-sky-50 px-1.5 py-0.5 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300"
                    >
                      {{ t('admin.accountTiers.badges.maskOn') }}
                    </span>
                  </div>
                </td>

                <!-- Quick 1-click preset pills -->
                <td class="py-3 px-3">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <button
                      v-for="pid in quickPresetsForAccount(row)"
                      :key="pid"
                      type="button"
                      :disabled="applying"
                      :data-testid="`quick-apply-${row.id}-${pid}`"
                      class="rounded-md border px-2 py-1 text-xs font-medium transition-colors"
                      :class="
                        detectedTiers.get(row.id) === pid
                          ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                          : 'border-gray-200 bg-white text-gray-700 hover:border-primary-400 hover:text-primary-600 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200'
                      "
                      @click="requestApply([row], pid)"
                    >
                      {{ shortPresetLabel(pid) }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <EmptyState
            v-if="!loading && filteredAccounts.length === 0"
            :title="t('admin.accountTiers.emptyTitle')"
            :description="t('admin.accountTiers.emptyDescription')"
          />
        </div>
      </section>

      <ConfirmDialog
        :show="pendingApply !== null"
        :title="pendingApply ? t('admin.accountTiers.confirmTitle', { preset: t(`admin.accountTiers.presets.${pendingApply.presetId}.name`) }) : ''"
        :message="pendingApply ? t('admin.accountTiers.confirmMessage', { count: pendingApply.plans.length }) : ''"
        :confirm-text="t('admin.accountTiers.confirmButton')"
        @confirm="confirmApply"
        @cancel="pendingApply = null"
      >
        <div v-if="pendingApply" class="space-y-3 text-xs" data-testid="apply-preview">
          <ul class="max-h-72 space-y-1.5 overflow-y-auto">
            <li
              v-for="plan in pendingApply.plans"
              :key="plan.account.id"
              :data-testid="`apply-preview-${plan.account.id}`"
              class="rounded-md bg-gray-50 px-2 py-1.5 dark:bg-dark-700/60"
            >
              <span class="font-mono text-gray-400">#{{ plan.account.id }}</span>
              <span class="ml-1 font-medium text-gray-800 dark:text-gray-100">{{ plan.account.name }}</span>
              <span v-if="plan.changes.length === 0" class="ml-2 text-gray-500 dark:text-gray-400">
                {{ t('admin.accountTiers.noChanges') }}
              </span>
              <div v-else class="mt-0.5 flex flex-wrap gap-x-3 gap-y-0.5 font-mono text-gray-600 dark:text-gray-300">
                <span v-for="c in plan.changes" :key="c.field">
                  {{ t(`admin.accountTiers.diffFields.${c.field}`) }}: {{ formatDiffValue(c.from) }} → {{ formatDiffValue(c.to) }}
                </span>
              </div>
            </li>
          </ul>
          <p v-if="pendingApply.hasAnthropicSub" class="text-gray-500 dark:text-gray-400">
            {{ t('admin.accountTiers.alsoWrites') }}
          </p>
          <p
            v-if="pendingApply.skipped.length > 0"
            class="text-amber-700 dark:text-amber-300"
            data-testid="apply-preview-skipped"
          >
            {{ t('admin.accountTiers.skippedIncompatible', { count: pendingApply.skipped.length }) }}
            {{ pendingApply.skipped.map((a) => `#${a.id}`).join(', ') }}
          </p>
        </div>
      </ConfirmDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { adminAPI } from '@/api/admin'
import type { AccountListItem } from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import PlatformTypeBadge from '@/components/common/PlatformTypeBadge.vue'
import Icon from '@/components/icons/Icon.vue'
import AccountPlanLabel from '@/components/account/AccountPlanLabel.vue'
import {
  ACCOUNT_TIER_STORAGE_KEY,
  DEFAULT_ACTIVE_PRESET,
  TIER_PROVIDERS,
  buildBulkUpdatePayloadForKind,
  classifyAccountKind,
  createDefaultProviderValues,
  detectAccountTierId,
  diffAccountAgainstPreset,
  estimatedPlanExceedsTier,
  findPresetDefinition,
  isAnthropicSubscriptionAccount,
  isPresetCompatible,
  loadProviderPresetMap,
  presetDefinitionsFor,
  providerForAccount,
  quickPresetsForAccount,
  serializeProviderPresetMap,
  shortPresetLabel,
  type AccountPayloadKind,
  type AccountTierPresetDefinition,
  type AccountTierPresetId,
  type AccountTierPresetValues,
  type ProviderPresetMap,
  type TierFieldChange,
  type TierProvider
} from '@/constants/accountTierPresets'
import { accountPlanLabelType, claudePlanLabel } from '@/utils/accountPlan'
import { formatDateTimeToMinute } from '@/utils/format'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()

const isAdmin = computed(() => authStore.isAdmin && !authStore.isOwner)

const activeProvider = ref<TierProvider>('anthropic')
const activePresetByProvider = reactive<Record<TierProvider, AccountTierPresetId>>({ ...DEFAULT_ACTIVE_PRESET })
const presetMap = reactive<ProviderPresetMap>(loadProviderPresetMap(safeStorage()))
const activeDefinitions = computed(() => presetDefinitionsFor(activeProvider.value))
const activeValues = computed(() => presetMap[activeProvider.value])
const activePresetId = computed(() => activePresetByProvider[activeProvider.value])
const activePreset = computed(() => presetMap[activeProvider.value][activePresetId.value] as AccountTierPresetValues)

const accounts = ref<AccountListItem[]>([])
const loading = ref(false)
const applying = ref(false)
const platformFilter = ref('')
const statusFilter = ref<'all' | 'schedulable' | 'active' | 'error'>('all')
const searchQuery = ref('')
const selectedIds = ref<number[]>([])

function safeStorage(): Storage | undefined {
  try {
    return globalThis.localStorage ?? undefined
  } catch {
    return undefined
  }
}

function savePresetsToStorage(): void {
  try {
    for (const def of presetDefinitionsFor('antigravity')) {
      const v = presetMap.antigravity[def.id]
      if (v) v.enable_tls_fingerprint = false
    }
    globalThis.localStorage?.setItem(ACCOUNT_TIER_STORAGE_KEY, serializeProviderPresetMap(presetMap))
    appStore.showSuccess(t('admin.accountTiers.templateSaved'))
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.accountTiers.applyFailed'))
  }
}

// Resets only the active provider; other providers keep their saved values.
function resetAllPresets(): void {
  const provider = activeProvider.value
  const defaults = createDefaultProviderValues(provider)
  for (const def of presetDefinitionsFor(provider)) {
    Object.assign(presetMap[provider][def.id] as AccountTierPresetValues, defaults[def.id])
  }
  try {
    globalThis.localStorage?.setItem(ACCOUNT_TIER_STORAGE_KEY, serializeProviderPresetMap(presetMap))
  } catch {
    // Ignore storage write errors
  }
  appStore.showSuccess(
    t('admin.accountTiers.templateReset', { provider: t(`admin.accountTiers.providers.${provider}`) })
  )
}

function selectPreset(id: AccountTierPresetId): void {
  activePresetByProvider[activeProvider.value] = id
}

function selectProvider(provider: TierProvider): void {
  if (activeProvider.value === provider) return
  activeProvider.value = provider
  platformFilter.value = ''
  selectedIds.value = []
}

function badgeToneClass(tone: AccountTierPresetDefinition['badgeTone']): string {
  switch (tone) {
    case 'amber':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'
    case 'sky':
      return 'bg-sky-100 text-sky-800 dark:bg-sky-900/40 dark:text-sky-300'
    case 'indigo':
      return 'bg-indigo-100 text-indigo-800 dark:bg-indigo-900/40 dark:text-indigo-300'
    case 'emerald':
      return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'purple':
      return 'bg-purple-100 text-purple-800 dark:bg-purple-900/40 dark:text-purple-300'
    case 'fuchsia':
      return 'bg-fuchsia-100 text-fuchsia-800 dark:bg-fuchsia-900/40 dark:text-fuchsia-300'
    case 'teal':
      return 'bg-teal-100 text-teal-800 dark:bg-teal-900/40 dark:text-teal-300'
    default:
      return 'bg-zinc-100 text-zinc-800 dark:bg-zinc-700 dark:text-zinc-200'
  }
}

function detectedTierClass(row: AccountListItem): string {
  const tierId = detectedTiers.value.get(row.id) ?? 'custom'
  const found = findPresetDefinition(providerForAccount(row), tierId)
  if (!found) {
    return 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-300'
  }
  return badgeToneClass(found.badgeTone)
}

const providerAccountCounts = computed(() => {
  const counts = Object.fromEntries(TIER_PROVIDERS.map((p) => [p, 0])) as Record<TierProvider, number>
  for (const acc of accounts.value) counts[providerForAccount(acc)] += 1
  return counts
})

const providerAccounts = computed(() =>
  accounts.value.filter((acc) => providerForAccount(acc) === activeProvider.value)
)

const availablePlatforms = computed(() => {
  const set = new Set<string>()
  for (const acc of providerAccounts.value) {
    if (acc.platform) set.add(acc.platform)
  }
  return Array.from(set).sort()
})

const filteredAccounts = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return providerAccounts.value.filter((acc) => {
    if (platformFilter.value && acc.platform !== platformFilter.value) return false
    if (statusFilter.value === 'schedulable' && !(acc.status === 'active' && acc.schedulable)) return false
    if (statusFilter.value === 'active' && acc.status !== 'active') return false
    if (statusFilter.value === 'error' && acc.status !== 'error') return false
    if (q) {
      const hay = `${acc.id} ${acc.name} ${acc.notes ?? ''} ${acc.platform}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

const selectedSet = computed(() => new Set(selectedIds.value))

const selectedAccounts = computed(() =>
  accounts.value.filter((acc) => selectedSet.value.has(acc.id))
)

const isAllFilteredSelected = computed(
  () =>
    filteredAccounts.value.length > 0 &&
    filteredAccounts.value.every((acc) => selectedSet.value.has(acc.id))
)

function toggleSelectOne(id: number): void {
  if (selectedSet.value.has(id)) {
    selectedIds.value = selectedIds.value.filter((item) => item !== id)
  } else {
    selectedIds.value = [...selectedIds.value, id]
  }
}

function toggleSelectAllFiltered(): void {
  if (isAllFilteredSelected.value) {
    const removeSet = new Set(filteredAccounts.value.map((a) => a.id))
    selectedIds.value = selectedIds.value.filter((id) => !removeSet.has(id))
  } else {
    const merged = new Set(selectedIds.value)
    for (const acc of filteredAccounts.value) merged.add(acc.id)
    selectedIds.value = Array.from(merged)
  }
}

async function loadAccounts(): Promise<void> {
  if (!isAdmin.value) return
  loading.value = true
  try {
    const collected: AccountListItem[] = []
    let page = 1
    const pageSize = 100
    while (page <= 20) {
      // Newest first: the order accounts were added in, kept through every filter.
      const res = await adminAPI.accounts.list(page, pageSize, { sort_by: 'created_at', sort_order: 'desc' })
      const batch = res?.items ?? []
      collected.push(...batch)
      if (collected.length >= (res?.total ?? batch.length) || batch.length < pageSize) {
        break
      }
      page += 1
    }
    accounts.value = collected
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.accountTiers.loadFailed'))
  } finally {
    loading.value = false
  }
}

interface ApplyPlan {
  account: AccountListItem
  changes: TierFieldChange[]
}

interface PendingApply {
  presetId: AccountTierPresetId
  plans: ApplyPlan[]
  skipped: AccountListItem[]
  hasAnthropicSub: boolean
}

const pendingApply = ref<PendingApply | null>(null)

const detectedTiers = computed(() => {
  const out = new Map<number, AccountTierPresetId | 'custom'>()
  for (const acc of providerAccounts.value) out.set(acc.id, detectAccountTierId(acc, presetMap))
  return out
})

// Points at accounts whose plan estimate is larger than the tier they are on. Limits
// are never changed from the estimate; the admin decides.
function estimateAboveTierHint(row: AccountListItem): string {
  const tierId = detectedTiers.value.get(row.id)
  const plan = row.plan_estimate?.plan
  if (!isAnthropicSubscriptionAccount(row) || !tierId || tierId === 'custom' || !estimatedPlanExceedsTier(plan, tierId)) {
    return ''
  }
  return t('admin.accountTiers.estimateAboveTier', { plan: claudePlanLabel(plan), tier: shortPresetLabel(tierId) })
}

// A Claude subscription whose plan the gateway cannot estimate yet: Anthropic does
// not report the plan, and the estimate needs one 5-hour window with enough use.
function planNotKnownYet(row: AccountListItem): boolean {
  return isAnthropicSubscriptionAccount(row) && !claudePlanLabel(row.plan_estimate?.plan)
}

type PresetWarning = 'bufferNotBelowRpm' | 'reserveAboveLimit' | 'loadBelowConcurrency'

const activePresetWarnings = computed<PresetWarning[]>(() => {
  const v = activePreset.value
  const out: PresetWarning[] = []
  if (!v) return out
  if (activeProvider.value === 'anthropic') {
    if (v.base_rpm > 0 && v.rpm_sticky_buffer >= v.base_rpm) out.push('bufferNotBelowRpm')
    if (v.window_cost_limit > 0 && (v.window_cost_sticky_reserve || 10) > v.window_cost_limit) out.push('reserveAboveLimit')
  }
  if (v.load_factor > 0 && v.load_factor < v.concurrency) out.push('loadBelowConcurrency')
  return out
})

function formatDiffValue(value: number | boolean): string {
  if (typeof value === 'boolean') return value ? 'on' : 'off'
  return value === 0 ? '∞' : String(value)
}

// Builds a preview: which accounts change and how. Accounts whose type does not
// fit the preset (e.g. an API key and a subscription tier) are skipped.
function requestApply(targets: AccountListItem[], presetId: AccountTierPresetId): void {
  if (!isAdmin.value || targets.length === 0 || applying.value) return
  const plans: ApplyPlan[] = []
  const skipped: AccountListItem[] = []
  for (const acc of targets) {
    const values = presetMap[providerForAccount(acc)][presetId]
    if (!values || !isPresetCompatible(acc, presetId)) {
      skipped.push(acc)
      continue
    }
    plans.push({ account: acc, changes: diffAccountAgainstPreset(acc, values) })
  }
  if (plans.length === 0) {
    appStore.showError(t('admin.accountTiers.noCompatibleAccounts'))
    return
  }
  pendingApply.value = {
    presetId,
    plans,
    skipped,
    hasAnthropicSub: plans.some((p) => classifyAccountKind(p.account) === 'anthropic_sub')
  }
}

async function confirmApply(): Promise<void> {
  const pending = pendingApply.value
  pendingApply.value = null
  if (!pending) return
  await applyPresetToAccounts(
    pending.plans.map((p) => p.account),
    pending.presetId,
    pending.skipped.length
  )
}

async function applyPresetToAccounts(
  targets: AccountListItem[],
  presetId: AccountTierPresetId,
  skipped: number
): Promise<void> {
  if (!isAdmin.value || targets.length === 0 || applying.value) return
  applying.value = true
  try {
    // Each account only receives a preset from its own provider's set.
    const buckets = new Map<string, { provider: TierProvider; kind: AccountPayloadKind; ids: number[] }>()
    for (const acc of targets) {
      const provider = providerForAccount(acc)
      const kind = classifyAccountKind(acc)
      const key = `${provider}:${kind}`
      if (!buckets.has(key)) buckets.set(key, { provider, kind, ids: [] })
      buckets.get(key)!.ids.push(acc.id)
    }

    let totalSuccess = 0
    let totalFailed = 0
    for (const { provider, kind, ids } of buckets.values()) {
      const values = presetMap[provider][presetId] as AccountTierPresetValues
      const payload = buildBulkUpdatePayloadForKind(kind, values)
      const res = await adminAPI.accounts.bulkUpdate(ids, payload)
      totalSuccess += res?.success ?? 0
      totalFailed += res?.failed ?? 0
    }

    if (totalFailed === 0) {
      appStore.showSuccess(
        t(skipped > 0 ? 'admin.accountTiers.appliedWithSkipped' : 'admin.accountTiers.appliedSuccess', {
          preset: t(`admin.accountTiers.presets.${presetId}.name`),
          count: totalSuccess,
          skipped
        })
      )
    } else {
      appStore.showError(
        t('admin.accountTiers.appliedPartial', {
          success: totalSuccess,
          failed: totalFailed
        })
      )
    }
    await loadAccounts()
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.accountTiers.applyFailed'))
  } finally {
    applying.value = false
  }
}

onMounted(() => {
  if (!isAdmin.value) {
    router.replace('/admin/accounts')
    return
  }
  loadAccounts()
})
</script>
