<template>
  <AppLayout>
    <div class="dashboard-page space-y-6">
      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <LoadingSpinner />
      </div>

      <template v-else-if="stats">
        <section class="dashboard-hero" aria-labelledby="dashboard-overview-title">
          <div class="dashboard-hero-copy">
            <div class="dashboard-eyebrow">
              <span class="dashboard-live-dot" aria-hidden="true"></span>
              {{ t('admin.dashboard.controlCenter') }}
            </div>
            <h2 id="dashboard-overview-title" class="dashboard-hero-title">
              {{ t('admin.dashboard.title') }}
            </h2>
            <p class="dashboard-hero-description">
              {{ t('admin.dashboard.description') }}
            </p>
            <div class="dashboard-hero-status-row">
              <span class="dashboard-pool-status" :class="stats.error_accounts > 0 ? 'is-degraded' : 'is-healthy'">
                <Icon :name="stats.error_accounts > 0 ? 'exclamationTriangle' : 'checkCircle'" size="sm" :stroke-width="2" />
                <span>{{ stats.error_accounts > 0 ? t('admin.dashboard.poolDegraded', { count: stats.error_accounts }) : t('admin.dashboard.poolOperational', { count: stats.normal_accounts }) }}</span>
              </span>
              <span class="dashboard-hero-meta">{{ t('admin.dashboard.todayRequests') }} <strong>{{ formatNumber(stats.today_requests) }}</strong></span>
            </div>
            <div class="dashboard-hero-actions">
              <button type="button" class="dashboard-primary-action" @click="router.push('/admin/channels/monitor')">
                <Icon name="chart" size="sm" :stroke-width="2" />
                {{ t('admin.dashboard.monitorChannels') }}
                <Icon name="arrowRight" size="sm" :stroke-width="2" />
              </button>
              <button type="button" class="dashboard-secondary-action" @click="router.push('/admin/accounts')">
                <Icon name="server" size="sm" :stroke-width="2" />
                {{ t('admin.dashboard.heroManageAccounts') }}
              </button>
            </div>
          </div>

          <GatewayVisual compact />
        </section>
        <!-- Row 1: Core Stats -->
        <div class="dashboard-metric-grid grid grid-cols-2 gap-4 lg:grid-cols-4">
          <!-- Total API Keys -->
          <div class="card p-4">
            <div class="flex items-center gap-3">
              <div class="rounded-lg bg-blue-100 p-2 dark:bg-blue-900/30">
                <Icon name="key" size="md" class="text-blue-600 dark:text-blue-400" :stroke-width="2" />
              </div>
              <div>
                <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.apiKeys') }}
                </p>
                <p class="text-xl font-bold text-gray-900 dark:text-white">
                  {{ stats.total_api_keys }}
                </p>
                <p class="text-xs text-green-600 dark:text-green-400">
                  {{ stats.active_api_keys }} {{ t('common.active') }}
                </p>
              </div>
            </div>
          </div>

          <!-- Service Accounts -->
          <div class="card p-4">
            <div class="flex items-center gap-3">
              <div class="rounded-lg bg-purple-100 p-2 dark:bg-purple-900/30">
                <Icon name="server" size="md" class="text-purple-600 dark:text-purple-400" :stroke-width="2" />
              </div>
              <div>
                <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.accounts') }}
                </p>
                <p class="text-xl font-bold text-gray-900 dark:text-white">
                  {{ stats.total_accounts }}
                </p>
                <p class="text-xs">
                  <span class="text-green-600 dark:text-green-400"
                    >{{ stats.normal_accounts }} {{ t('common.active') }}</span
                  >
                  <span v-if="stats.error_accounts > 0" class="ml-1 text-red-500"
                    >{{ stats.error_accounts }} {{ t('common.error') }}</span
                  >
                </p>
              </div>
            </div>
          </div>

          <!-- Today Requests -->
          <div class="card p-4">
            <div class="flex items-center gap-3">
              <div class="rounded-lg bg-green-100 p-2 dark:bg-green-900/30">
                <Icon name="chart" size="md" class="text-green-600 dark:text-green-400" :stroke-width="2" />
              </div>
              <div>
                <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.todayRequests') }}
                </p>
                <p class="text-xl font-bold text-gray-900 dark:text-white">
                  {{ stats.today_requests }}
                </p>
                <p class="text-xs text-gray-500 dark:text-gray-400">
                  {{ t('common.total') }}: {{ formatNumber(stats.total_requests) }}
                </p>
              </div>
            </div>
          </div>

          <!-- New Users Today -->
          <div class="card p-4">
            <div class="flex items-center gap-3">
              <div class="rounded-lg bg-emerald-100 p-2 dark:bg-emerald-900/30">
                <Icon name="userPlus" size="md" class="text-emerald-600 dark:text-emerald-400" :stroke-width="2" />
              </div>
              <div>
                <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.users') }}
                </p>
                <p class="text-xl font-bold text-emerald-600 dark:text-emerald-400">
                  +{{ stats.today_new_users }}
                </p>
                <p class="text-xs text-gray-500 dark:text-gray-400">
                  {{ t('common.total') }}: {{ formatNumber(stats.total_users) }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Row 2: Token Stats -->
        <div class="dashboard-metric-grid grid grid-cols-2 gap-4 lg:grid-cols-4">
          <!-- Today Tokens -->
          <div class="card p-4">
            <div class="flex items-center gap-3">
              <div class="rounded-lg bg-amber-100 p-2 dark:bg-amber-900/30">
                <Icon name="cube" size="md" class="text-amber-600 dark:text-amber-400" :stroke-width="2" />
              </div>
              <div>
                <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.todayTokens') }}
                </p>
                <p class="text-xl font-bold text-gray-900 dark:text-white">
                  {{ formatTokens(stats.today_tokens) }}
                </p>
                <p class="text-xs">
                  <span
                    class="text-green-600 dark:text-green-400"
                    :title="t('admin.dashboard.actual')"
                    >${{ formatCost(stats.today_actual_cost) }}</span
                  >
                  <span class="text-gray-400 dark:text-gray-500"> / </span>
                  <span
                    class="text-orange-500 dark:text-orange-400"
                    :title="t('admin.dashboard.accountCost')"
                    >${{ formatCost(stats.today_account_cost) }}</span
                  >
                  <span class="text-gray-400 dark:text-gray-500"> / </span>
                  <span
                    class="text-gray-400 dark:text-gray-500"
                    :title="t('admin.dashboard.standard')"
                    >${{ formatCost(stats.today_cost) }}</span
                  >
                </p>
              </div>
            </div>
          </div>

          <!-- Total Tokens -->
          <div class="card p-4">
            <div class="flex items-center gap-3">
              <div class="rounded-lg bg-indigo-100 p-2 dark:bg-indigo-900/30">
                <Icon name="database" size="md" class="text-indigo-600 dark:text-indigo-400" :stroke-width="2" />
              </div>
              <div>
                <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.totalTokens') }}
                </p>
                <p class="text-xl font-bold text-gray-900 dark:text-white">
                  {{ formatTokens(stats.total_tokens) }}
                </p>
                <p class="text-xs">
                  <span
                    class="text-green-600 dark:text-green-400"
                    :title="t('admin.dashboard.actual')"
                    >${{ formatCost(stats.total_actual_cost) }}</span
                  >
                  <span class="text-gray-400 dark:text-gray-500"> / </span>
                  <span
                    class="text-orange-500 dark:text-orange-400"
                    :title="t('admin.dashboard.accountCost')"
                    >${{ formatCost(stats.total_account_cost) }}</span
                  >
                  <span class="text-gray-400 dark:text-gray-500"> / </span>
                  <span
                    class="text-gray-400 dark:text-gray-500"
                    :title="t('admin.dashboard.standard')"
                    >${{ formatCost(stats.total_cost) }}</span
                  >
                </p>
              </div>
            </div>
          </div>

          <!-- Performance (RPM/TPM) -->
          <div class="card p-4">
            <div class="flex items-center gap-3">
              <div class="rounded-lg bg-violet-100 p-2 dark:bg-violet-900/30">
                <Icon name="bolt" size="md" class="text-violet-600 dark:text-violet-400" :stroke-width="2" />
              </div>
              <div class="flex-1">
                <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.performance') }}
                </p>
                <div class="flex items-baseline gap-2">
                  <p class="text-xl font-bold text-gray-900 dark:text-white">
                    {{ formatTokens(stats.rpm) }}
                  </p>
                  <span class="text-xs text-gray-500 dark:text-gray-400">RPM</span>
                </div>
                <div class="flex items-baseline gap-2">
                  <p class="text-sm font-semibold text-violet-600 dark:text-violet-400">
                    {{ formatTokens(stats.tpm) }}
                  </p>
                  <span class="text-xs text-gray-500 dark:text-gray-400">TPM</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Avg Response Time -->
          <div class="card p-4">
            <div class="flex items-center gap-3">
              <div class="rounded-lg bg-rose-100 p-2 dark:bg-rose-900/30">
                <Icon name="clock" size="md" class="text-rose-600 dark:text-rose-400" :stroke-width="2" />
              </div>
              <div>
                <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.avgResponse') }}
                </p>
                <p class="text-xl font-bold text-gray-900 dark:text-white">
                  {{ formatDuration(stats.average_duration_ms) }}
                </p>
                <p class="text-xs text-gray-500 dark:text-gray-400">
                  {{ stats.active_users }} {{ t('admin.dashboard.activeUsers') }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- 利润监控：一张卡包住「时间选择 + 指标 + 趋势 + 明细」，切换时间三者一起变 -->
        <section class="card p-4" data-testid="profit-monitor">
          <div class="flex flex-wrap items-start justify-between gap-3 border-b border-gray-200 pb-3 dark:border-dark-700">
            <div>
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.dashboard.profitMonitor') }}
              </h2>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.dashboard.profitMonitorHint') }}
              </p>
            </div>
            <div class="flex flex-col items-end gap-1.5">
              <div class="inline-flex rounded-lg bg-gray-100 p-0.5 dark:bg-dark-800">
                <button
                  v-for="option in profitRangeOptions"
                  :key="option.value"
                  type="button"
                  class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
                  :class="
                    profitRange === option.value
                      ? 'bg-white text-primary-700 shadow-sm dark:bg-dark-700 dark:text-primary-300'
                      : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200'
                  "
                  :data-testid="`profit-range-${option.value}`"
                  @click="setProfitRange(option.value)"
                >
                  {{ option.label }}
                </button>
              </div>
              <p class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
                <LoadingSpinner v-if="profitLoading" size="sm" />
                <span>{{ profitRangeCaption }}</span>
                <span v-if="profitMonitor?.last_sample_at" class="text-gray-400 dark:text-dark-500">
                  · {{ t('admin.dashboard.profitLastSample') }} {{ formatSampleTime(profitMonitor.last_sample_at) }}
                </span>
              </p>
            </div>
          </div>

          <div v-if="profitLoading && !profitMonitor" class="flex justify-center py-16">
            <LoadingSpinner />
          </div>
          <div v-else-if="!profitMonitor" class="py-16 text-center text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.dashboard.profitNoData') }}
          </div>
          <template v-else>
          <div class="mt-3 flex flex-wrap items-center gap-2 text-xs">
            <span
              class="inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-xs font-medium ring-1 ring-inset"
              :class="profitReconciliationClass(profitMonitor.summary.reconciliation_status)"
            >
              <Icon name="shield" size="xs" :stroke-width="2" />
              {{ formatProfitReconciliationStatus(profitMonitor.summary.reconciliation_status) }}
            </span>
            <span v-if="profitMonitor.summary.upstream_actual_cost !== undefined && profitMonitor.summary.upstream_actual_cost !== null" class="text-gray-500 dark:text-gray-400">
              {{ t('admin.dashboard.profitUpstreamActualCost') }}: ${{ formatCost(profitMonitor.summary.upstream_actual_cost) }}
            </span>
            <span
              v-if="profitMonitor.summary.reconciliation_difference !== undefined && profitMonitor.summary.reconciliation_difference !== null"
              :class="profitMonitor.summary.reconciliation_status === 'difference' ? 'text-red-600 dark:text-red-400' : 'text-gray-500 dark:text-gray-400'"
            >
              {{ t('admin.dashboard.profitReconciliationDifferenceAmount') }}: {{ formatSignedCost(profitMonitor.summary.reconciliation_difference) }}
            </span>
            <span v-if="profitMonitor.next_sample_at" class="text-gray-400 dark:text-dark-500">
              {{ t('admin.dashboard.profitNextSample') }} {{ formatSampleTime(profitMonitor.next_sample_at) }}
            </span>
          </div>

          <div class="mt-3 grid grid-cols-2 gap-3 lg:grid-cols-4">
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800/60">
              <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profitSales') }}</p>
              <p class="mt-1 text-xl font-bold text-gray-900 dark:text-white">${{ formatCost(profitMonitor.summary.sales) }}</p>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ formatNumber(profitMonitor.summary.requests) }} {{ t('admin.dashboard.requests') }}</p>
            </div>
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800/60">
              <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profitCost') }}</p>
              <p class="mt-1 text-xl font-bold text-amber-600 dark:text-amber-400">${{ formatCost(profitMonitor.summary.cost) }}</p>
              <p class="mt-1 text-xs text-amber-600 dark:text-amber-400">{{ formatProfitSource(profitMonitor.summary.cost_source) }}</p>
            </div>
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800/60">
              <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profit') }}</p>
              <p class="mt-1 text-xl font-bold" :class="profitMonitor.summary.profit < 0 ? 'text-red-600 dark:text-red-400' : 'text-blue-600 dark:text-blue-400'">
                ${{ formatCost(profitMonitor.summary.profit) }}
              </p>
              <p v-if="profitMonitor.summary.profit < 0" class="mt-1 text-xs text-red-600 dark:text-red-400">{{ t('admin.dashboard.profitNegative') }}</p>
              <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profitPendingCostCount') }}: {{ formatNumber(profitMonitor.summary.unknown_cost_count) }}</p>
            </div>
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800/60">
              <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profitMargin') }}</p>
              <p class="mt-1 text-xl font-bold text-violet-600 dark:text-violet-400">{{ formatMargin(profitMonitor.summary.margin_percent) }}</p>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profitPendingCostCount') }}: {{ formatNumber(profitMonitor.summary.unknown_cost_count) }}</p>
            </div>
          </div>

          <div class="mt-4">
            <div class="mb-2 flex flex-wrap items-start justify-between gap-2">
              <div>
                <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.dashboard.profitTrend') }}</h3>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profitTrendHint') }}</p>
              </div>
            </div>
            <div class="h-72">
              <Bar v-if="profitTrendChartData" :data="profitTrendChartData" :options="profitBarOptions" />
              <div v-else class="flex h-full items-center justify-center text-sm text-gray-500 dark:text-gray-400">
                {{ t('admin.dashboard.profitNoData') }}
              </div>
            </div>
          </div>

          <div class="mt-4 border-t border-gray-200 pt-3 dark:border-dark-700">
            <div class="flex flex-wrap items-center gap-2 pb-2">
              <button
                v-for="tab in profitTabs"
                :key="tab.value"
                type="button"
                class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
                :class="profitDimension === tab.value ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300' : 'text-gray-500 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-dark-800'"
                @click="profitDimension = tab.value"
              >
                {{ tab.label }}
              </button>
              <span class="ml-auto text-xs text-gray-400 dark:text-dark-500">{{ profitTableCaption }}</span>
            </div>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200 text-left text-xs dark:divide-dark-700">
                <thead class="bg-gray-50 text-gray-500 dark:bg-dark-800/50 dark:text-gray-400">
                  <tr>
                    <th class="px-4 py-2 font-medium">{{ t('admin.dashboard.profitDimension') }}</th>
                    <th class="px-4 py-2 text-right font-medium">{{ t('admin.dashboard.profitRequests') }}</th>
                    <th class="px-4 py-2 text-right font-medium">{{ t('admin.dashboard.profitTokens') }}</th>
                    <th class="px-4 py-2 text-right font-medium">{{ t('admin.dashboard.profitSales') }}</th>
                    <th class="px-4 py-2 text-right font-medium">{{ t('admin.dashboard.profitCost') }}</th>
                    <th class="px-4 py-2 text-right font-medium">{{ t('admin.dashboard.profit') }}</th>
                    <th class="px-4 py-2 text-right font-medium">{{ t('admin.dashboard.profitMargin') }}</th>
                    <th class="px-4 py-2 font-medium">{{ t('admin.dashboard.profitSource') }}</th>
                    <th v-if="profitDimension === 'accounts'" class="px-4 py-2 font-medium">{{ t('admin.dashboard.profitReconciliationStatus') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                  <tr v-for="row in profitRows" :key="`${profitDimension}-${row.id ?? row.name}`" class="text-gray-700 dark:text-gray-300">
                    <td class="max-w-[220px] truncate px-4 py-2 font-medium text-gray-900 dark:text-white" :title="row.name">{{ row.name }}</td>
                    <td class="px-4 py-2 text-right">{{ formatNumber(row.requests) }}</td>
                    <td class="px-4 py-2 text-right">{{ formatTokens(row.tokens) }}</td>
                    <td class="px-4 py-2 text-right">${{ formatCost(row.sales) }}</td>
                    <td class="px-4 py-2 text-right">${{ formatCost(row.cost) }}</td>
                    <td class="px-4 py-2 text-right font-semibold" :class="row.profit < 0 ? 'text-red-600 dark:text-red-400' : 'text-emerald-600 dark:text-emerald-400'">${{ formatCost(row.profit) }}</td>
                    <td class="px-4 py-2 text-right">{{ formatMargin(row.margin_percent) }}</td>
                    <td
                      class="whitespace-nowrap px-4 py-2"
                      :class="row.cost_source === 'upstream_probe' || row.cost_source === 'official_upstream' ? 'text-emerald-600 dark:text-emerald-400' : 'text-amber-600 dark:text-amber-400'"
                    >
                      {{ formatProfitSource(row.cost_source) }}
                    </td>
                    <td v-if="profitDimension === 'accounts'" class="min-w-[180px] px-4 py-2">
                      <span
                        class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset"
                        :class="profitReconciliationClass(row.reconciliation_status)"
                      >
                        {{ formatProfitReconciliationStatus(row.reconciliation_status) }}
                      </span>
                      <div v-if="row.upstream_actual_cost !== undefined && row.upstream_actual_cost !== null" class="mt-1 space-y-0.5 text-[11px] text-gray-500 dark:text-gray-400">
                        <p>{{ t('admin.dashboard.profitUpstreamActualCost') }} ${{ formatCost(row.upstream_actual_cost) }}</p>
                        <p
                          v-if="row.reconciliation_difference !== undefined && row.reconciliation_difference !== null"
                          :class="row.reconciliation_status === 'difference' ? 'font-medium text-red-600 dark:text-red-400' : ''"
                        >
                          {{ t('admin.dashboard.profitReconciliationDifferenceAmount') }} {{ formatSignedCost(row.reconciliation_difference) }}<template v-if="row.reconciliation_difference_percent !== undefined && row.reconciliation_difference_percent !== null"> ({{ formatSignedPercent(row.reconciliation_difference_percent) }})</template>
                        </p>
                      </div>
                      <p v-if="row.last_sample_at || row.next_sample_at" class="mt-1 whitespace-nowrap text-[11px] text-gray-500 dark:text-gray-400">
                        <span v-if="row.last_sample_at">{{ t('admin.dashboard.profitLastSample') }} {{ formatSampleTime(row.last_sample_at) }}</span>
                        <span v-if="row.last_sample_at && row.next_sample_at"> · </span>
                        <span v-if="row.next_sample_at">{{ t('admin.dashboard.profitNextSample') }} {{ formatSampleTime(row.next_sample_at) }}</span>
                      </p>
                    </td>
                  </tr>
                  <tr v-if="profitRows.length === 0">
                    <td :colspan="profitDimension === 'accounts' ? 9 : 8" class="px-4 py-8 text-center text-sm text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profitNoData') }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          </template>
        </section>

        <BaseDialog
          :show="profitCustomOpen"
          :title="t('admin.dashboard.profitCustomTitle')"
          width="narrow"
          @close="profitCustomOpen = false"
        >
          <p class="mb-3 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.dashboard.profitCustomHint') }}</p>
          <div class="flex flex-wrap items-end gap-3">
            <label class="flex-1">
              <span class="mb-1 block text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('dates.startDate') }}</span>
              <input
                v-model="profitCustomDraft.start"
                type="date"
                :max="profitCustomDraft.end || undefined"
                class="w-full rounded-lg border border-gray-200 bg-white px-3 py-2 text-sm text-gray-900 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-100"
                data-testid="profit-custom-start"
              />
            </label>
            <label class="flex-1">
              <span class="mb-1 block text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('dates.endDate') }}</span>
              <input
                v-model="profitCustomDraft.end"
                type="date"
                :min="profitCustomDraft.start || undefined"
                class="w-full rounded-lg border border-gray-200 bg-white px-3 py-2 text-sm text-gray-900 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-100"
                data-testid="profit-custom-end"
              />
            </label>
          </div>
          <template #footer>
            <button type="button" class="btn btn-secondary" @click="profitCustomOpen = false">
              {{ t('common.cancel') }}
            </button>
            <button type="button" class="btn btn-primary" data-testid="profit-custom-apply" @click="applyProfitCustom">
              {{ t('admin.dashboard.profitCustomApply') }}
            </button>
          </template>
        </BaseDialog>

        <!-- Quick Actions -->
        <div class="card p-4">
          <div class="mb-3 flex items-center justify-between">
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('admin.dashboard.quickActions') }}
            </h2>
          </div>
          <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
            <button
              v-if="canUseBatchImage"
              type="button"
              class="group flex items-center gap-3 rounded-lg bg-gray-50 p-3 text-left transition-colors hover:bg-sky-50 dark:bg-dark-800/50 dark:hover:bg-sky-900/20"
              @click="router.push('/batch-image')"
            >
              <span class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-lg bg-sky-100 text-sky-600 dark:bg-sky-900/30 dark:text-sky-400">
                <Icon name="sparkles" size="md" :stroke-width="2" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block text-sm font-medium text-gray-900 dark:text-white">
                  {{ t('admin.dashboard.batchImage') }}
                </span>
                <span class="block text-xs text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.batchImageDesc') }}
                </span>
              </span>
              <Icon name="chevronRight" size="sm" class="text-gray-400 group-hover:text-sky-500" />
            </button>
            <button
              type="button"
              class="group flex items-center gap-3 rounded-lg bg-gray-50 p-3 text-left transition-colors hover:bg-emerald-50 dark:bg-dark-800/50 dark:hover:bg-emerald-900/20"
              @click="router.push('/admin/groups')"
            >
              <span class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-lg bg-emerald-100 text-emerald-600 dark:bg-emerald-900/30 dark:text-emerald-400">
                <Icon name="grid" size="md" :stroke-width="2" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block text-sm font-medium text-gray-900 dark:text-white">
                  {{ t('admin.dashboard.groupPricing') }}
                </span>
                <span class="block text-xs text-gray-500 dark:text-gray-400">
                  {{ t('admin.dashboard.groupPricingDesc') }}
                </span>
              </span>
              <Icon name="chevronRight" size="sm" class="text-gray-400 group-hover:text-emerald-500" />
            </button>
          </div>
        </div>

        <!-- Charts Section -->
        <div class="space-y-6">
          <!-- Date Range Filter -->
          <div class="card p-4">
            <div class="flex flex-wrap items-center gap-4">
              <div class="flex items-center gap-2">
                <span class="text-sm font-medium text-gray-700 dark:text-gray-300"
                  >{{ t('admin.dashboard.timeRange') }}:</span
                >
                <DateRangePicker
                  v-model:start-date="startDate"
                  v-model:end-date="endDate"
                  @change="onDateRangeChange"
                />
              </div>
              <button @click="loadDashboardStats" :disabled="chartsLoading" class="btn btn-secondary">
                {{ t('common.refresh') }}
              </button>
              <div class="ml-auto flex items-center gap-2">
                <span class="text-sm font-medium text-gray-700 dark:text-gray-300"
                  >{{ t('admin.dashboard.granularity') }}:</span
                >
                <div class="inline-flex rounded-lg bg-gray-100 p-0.5 dark:bg-dark-800">
                  <button
                    v-for="option in granularityOptions"
                    :key="option.value"
                    type="button"
                    class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
                    :class="
                      granularity === option.value
                        ? 'bg-white text-primary-700 shadow-sm dark:bg-dark-700 dark:text-primary-300'
                        : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200'
                    "
                    :data-testid="`granularity-${option.value}`"
                    @click="setGranularity(option.value)"
                  >
                    {{ option.label }}
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Charts Grid -->
          <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <ModelDistributionChart
              :model-stats="modelStats"
              :enable-ranking-view="true"
              :ranking-items="rankingItems"
              :ranking-total-actual-cost="rankingTotalActualCost"
              :ranking-total-requests="rankingTotalRequests"
              :ranking-total-tokens="rankingTotalTokens"
              :loading="chartsLoading"
              :ranking-loading="rankingLoading"
              :ranking-error="rankingError"
              :start-date="startDate"
              :end-date="endDate"
              @ranking-click="goToUserUsage"
            />
            <TokenUsageTrend :trend-data="trendData" :loading="chartsLoading" />
          </div>

          <!-- User Usage Trend (Full Width) -->
          <div class="card p-4">
            <div class="mb-4 flex items-center justify-between gap-3">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.dashboard.recentUsage') }} (Top 12)</h3>
              <div class="flex gap-1" role="group" :aria-label="t('admin.dashboard.recentUsage')">
                <button v-for="metric in (['tokens', 'actual_cost'] as const)" :key="metric" type="button"
                  class="rounded px-2 py-1 text-xs" :class="userTrendMetric === metric ? 'bg-blue-600 text-white' : 'text-gray-600 dark:text-gray-300'"
                  :aria-pressed="userTrendMetric === metric" @click="setUserTrendMetric(metric)">
                  {{ t(metric === 'tokens' ? 'admin.dashboard.tokens' : 'admin.dashboard.actualSpending') }}
                </button>
              </div>
            </div>
            <div class="h-64">
              <div v-if="userTrendLoading" class="flex h-full items-center justify-center">
                <LoadingSpinner size="md" />
              </div>
              <Line v-else-if="userTrendChartData" :data="userTrendChartData" :options="lineOptions" />
              <div
                v-else
                class="flex h-full items-center justify-center text-sm text-gray-500 dark:text-gray-400"
              >
                {{ t('admin.dashboard.noDataAvailable') }}
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
import { adminAPI } from '@/api/admin'
import type {
  DashboardGranularity,
  ProfitMonitorDimensionStat,
  ProfitMonitorResponse
} from '@/api/admin/dashboard'
import type {
  DashboardStats,
  TrendDataPoint,
  ModelStat,
  UserUsageTrendPoint,
  UserSpendingRankingItem
} from '@/types'
import type { ChartData } from 'chart.js'
import AppLayout from '@/components/layout/AppLayout.vue'
import GatewayVisual from '@/components/common/GatewayVisual.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'

import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Tooltip,
  Legend,
  Filler
} from 'chart.js'
import { Bar, Line } from 'vue-chartjs'

// Register Chart.js components
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Tooltip,
  Legend,
  Filler
)

const appStore = useAppStore()
const router = useRouter()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

// 利润模块自带时间范围：当天 / 近 7 天 / 近一个月 / 自定义，与上方全局时间范围解耦。
type ProfitRangePreset = 'today' | 'last7' | 'month' | 'custom'

const stats = ref<DashboardStats | null>(null)
const loading = ref(false)
const chartsLoading = ref(false)
const userTrendLoading = ref(false)
const rankingLoading = ref(false)
const rankingError = ref(false)

// Chart data
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const userTrend = ref<UserUsageTrendPoint[]>([])
const userTrendMetric = ref<'tokens' | 'actual_cost'>('tokens')
const rankingItems = ref<UserSpendingRankingItem[]>([])
const rankingTotalActualCost = ref(0)
const rankingTotalRequests = ref(0)
const rankingTotalTokens = ref(0)
const profitMonitor = ref<ProfitMonitorResponse | null>(null)
const profitDimension = ref<'groups' | 'models' | 'accounts'>('groups')
const profitRange = ref<ProfitRangePreset>('today')
// 首屏即为加载态，避免挂载到首个响应之间闪一下「暂无数据」。
const profitLoading = ref(true)
const profitCustomOpen = ref(false)
const profitCustomRange = ref<{ start: string; end: string }>({ start: '', end: '' })
const profitCustomDraft = ref<{ start: string; end: string }>({ start: '', end: '' })
let chartLoadSeq = 0
let usersTrendLoadSeq = 0
let rankingLoadSeq = 0
let profitLoadSeq = 0
let profitRefreshTimer: ReturnType<typeof setTimeout> | undefined
const rankingLimit = 12

const profitTabs = computed(() => [
  { value: 'groups' as const, label: t('admin.dashboard.profitGroups') },
  { value: 'models' as const, label: t('admin.dashboard.profitModels') },
  { value: 'accounts' as const, label: t('admin.dashboard.profitAccounts') }
])

const profitRangeOptions = computed(() => [
  { value: 'today' as const, label: t('admin.dashboard.profitRangeToday') },
  { value: 'last7' as const, label: t('admin.dashboard.profitRangeLast7') },
  { value: 'month' as const, label: t('admin.dashboard.profitRangeMonth') },
  { value: 'custom' as const, label: t('admin.dashboard.profitRangeCustom') }
])

// 明细表与指标、趋势共用同一份 profit 快照，切换时间三者一起变。
const profitRows = computed<ProfitMonitorDimensionStat[]>(() => {
  if (!profitMonitor.value) return []
  return profitMonitor.value[profitDimension.value] || []
})

// Helper function to format date in local timezone
const formatLocalDate = (date: Date): string => {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

const getLast24HoursRangeDates = (): { start: string; end: string } => {
  const end = new Date()
  const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
  return {
    start: formatLocalDate(start),
    end: formatLocalDate(end)
  }
}

// Date range
const granularity = ref<DashboardGranularity>('hour')
const defaultRange = getLast24HoursRangeDates()
const startDate = ref(defaultRange.start)
const endDate = ref(defaultRange.end)

// Granularity options for Select component
const granularityOptions = computed(() => [
  { value: 'hour' as const, label: t('admin.dashboard.hour') },
  { value: 'day' as const, label: t('admin.dashboard.day') },
  { value: 'week' as const, label: t('admin.dashboard.week') },
  { value: 'month' as const, label: t('admin.dashboard.month') }
])

// 自定义区间的默认值：最近 10 天（含今天）。
const defaultProfitCustomRange = (): { start: string; end: string } => {
  const end = new Date()
  const start = new Date(end.getTime() - 9 * 24 * 60 * 60 * 1000)
  return { start: formatLocalDate(start), end: formatLocalDate(end) }
}
profitCustomRange.value = defaultProfitCustomRange()
profitCustomDraft.value = { ...profitCustomRange.value }

// 后端只接受 YYYY-MM-DD，end 会补到次日 00:00；当天用同一天表示「今天整天」，趋势再由前端裁掉未来时段。
const resolveProfitRange = (): { start: string; end: string } => {
  if (profitRange.value === 'custom') {
    return { start: profitCustomRange.value.start, end: profitCustomRange.value.end }
  }
  const now = new Date()
  const today = formatLocalDate(now)
  if (profitRange.value === 'today') return { start: today, end: today }
  const days = profitRange.value === 'last7' ? 7 : 30
  const start = new Date(now.getTime() - (days - 1) * 24 * 60 * 60 * 1000)
  return { start: formatLocalDate(start), end: today }
}

const profitSpanDays = computed(() => {
  const { start, end } = resolveProfitRange()
  const diff = new Date(`${end}T00:00:00`).getTime() - new Date(`${start}T00:00:00`).getTime()
  return Math.round(diff / (24 * 60 * 60 * 1000)) + 1
})

// 当天按小时看走势；其余按跨度选天/周/月，保证柱数既不过密也不过疏。
const profitGranularity = computed<DashboardGranularity>(() => {
  if (profitRange.value === 'today') return 'hour'
  const days = profitSpanDays.value
  if (days <= 1) return 'hour'
  if (days <= 62) return 'day'
  if (days <= 366) return 'week'
  return 'month'
})

const profitRangeCaption = computed(() => {
  const { start, end } = resolveProfitRange()
  if (profitRange.value === 'today') return t('admin.dashboard.profitRangeUntilNow', { start })
  return `${start} ~ ${end}`
})

const profitTableCaption = computed(() =>
  `${t('admin.dashboard.profitTableCaption')} · ${profitGranularity.value === 'hour' ? t('admin.dashboard.hour') : profitGranularity.value === 'day' ? t('admin.dashboard.day') : profitGranularity.value === 'week' ? t('admin.dashboard.week') : t('admin.dashboard.month')}`
)

// Dark mode detection
const isDarkMode = computed(() => {
  return document.documentElement.classList.contains('dark')
})

// Chart colors
const chartColors = computed(() => ({
  text: isDarkMode.value ? '#e5e7eb' : '#374151',
  grid: isDarkMode.value ? '#374151' : '#e5e7eb'
}))

// Line chart options (for user trend chart)
const lineOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  interaction: {
    intersect: false,
    mode: 'index' as const
  },
  plugins: {
    legend: {
      position: 'top' as const,
      labels: {
        color: chartColors.value.text,
        usePointStyle: true,
        pointStyle: 'circle',
        padding: 15,
        font: {
          size: 11
        }
      }
    },
    tooltip: {
      itemSort: (a: any, b: any) => {
        const aValue = typeof a?.raw === 'number' ? a.raw : Number(a?.parsed?.y ?? 0)
        const bValue = typeof b?.raw === 'number' ? b.raw : Number(b?.parsed?.y ?? 0)
        return bValue - aValue
      },
      callbacks: {
        label: (context: any) => {
          return `${context.dataset.label}: ${formatUserTrendValue(Number(context.raw))}`
        }
      }
    }
  },
  scales: {
    x: {
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        }
      }
    },
    y: {
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        },
        callback: (value: string | number) => formatUserTrendValue(Number(value))
      }
    }
  }
}))

// 分桶标签按粒度美化：week 是 IYYY-IW（2026-46），month 是 YYYY-MM，day/hour 取括号外的短格式。
const formatProfitTrendLabel = (date: string): string => {
  const raw = (date || '').trim()
  if (!raw) return ''
  const unit = profitGranularity.value
  if (unit === 'week') {
    const [year, week] = raw.split('-')
    const weekNumber = Number(week)
    if (year && Number.isFinite(weekNumber)) return t('admin.dashboard.profitWeekLabel', { year, week: weekNumber })
    return raw
  }
  if (unit === 'month') return raw
  if (unit === 'hour') {
    const [dayPart, timePart] = raw.split(' ')
    if (dayPart && timePart) return `${dayPart.slice(5)} ${timePart}`
    return raw
  }
  return raw.length === 10 ? raw.slice(5) : raw
}

// 「当天」后端按整天返回小时桶，未来的时段还没有数据，这里裁掉避免右侧挂一串空柱。
const profitTrendPoints = computed(() => {
  const trend = profitMonitor.value?.trend || []
  if (profitRange.value !== 'today' || profitGranularity.value !== 'hour') return trend
  const now = new Date()
  const limit = `${formatLocalDate(now)} ${String(now.getHours()).padStart(2, '0')}:00`
  return trend.filter((point) => (point.date || '').trim() <= limit)
})

const profitBarOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  interaction: {
    intersect: false,
    mode: 'index' as const
  },
  plugins: {
    legend: {
      position: 'top' as const,
      labels: {
        color: chartColors.value.text,
        usePointStyle: true,
        pointStyle: 'rectRounded',
        padding: 15,
        font: {
          size: 11
        }
      }
    },
    tooltip: {
      callbacks: {
        label: (context: any) => {
          const value = Number(context.parsed?.y ?? 0)
          if (context.dataset.yAxisID === 'margin') {
            return `${context.dataset.label}: ${formatMargin(value)}`
          }
          return `${context.dataset.label}: $${formatCost(value)}`
        },
        footer: (items: any[]) => {
          if (!items?.length) return ''
          const point = profitTrendPoints.value[items[0].dataIndex]
          if (!point) return ''
          return `${t('admin.dashboard.profit')}: $${formatCost(point.profit)}`
        }
      }
    }
  },
  scales: {
    x: {
      grid: {
        display: false
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        },
        autoSkip: true,
        maxRotation: 45
      }
    },
    y: {
      position: 'left' as const,
      beginAtZero: true,
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        },
        callback: (value: string | number) => `$${formatCost(Number(value))}`
      }
    },
    margin: {
      position: 'right' as const,
      beginAtZero: true,
      grid: {
        display: false
      },
      ticks: {
        color: '#8b5cf6',
        font: {
          size: 10
        },
        callback: (value: string | number) => `${Number(value).toFixed(0)}%`
      }
    }
  }
}))

const profitTrendChartData = computed<ChartData<'bar'> | null>(() => {
  const trend = profitTrendPoints.value
  if (!trend.length) return null
  // Chart.js 支持 dataset 级 `type: 'line'` 做柱线混排，但其内置类型把混合 dataset 排除在
  // ChartData<'bar'> 之外，这里在边界处收窄一次，运行期行为不受影响。
  const data = {
    labels: trend.map((point) => formatProfitTrendLabel(point.date)),
    datasets: [
      {
        label: t('admin.dashboard.profitSales'),
        data: trend.map((point) => point.sales),
        backgroundColor: '#3b82f6',
        borderRadius: 3,
        barPercentage: 0.85,
        categoryPercentage: 0.62,
        yAxisID: 'y'
      },
      {
        label: t('admin.dashboard.profitCost'),
        data: trend.map((point) => point.cost),
        backgroundColor: '#f59e0b',
        borderRadius: 3,
        barPercentage: 0.85,
        categoryPercentage: 0.62,
        yAxisID: 'y'
      },
      {
        type: 'line' as const,
        label: t('admin.dashboard.profitMargin'),
        data: trend.map((point) => (typeof point.margin_percent === 'number' ? point.margin_percent : 0)),
        borderColor: '#8b5cf6',
        backgroundColor: '#8b5cf6',
        borderWidth: 2,
        pointRadius: 2.5,
        pointBackgroundColor: '#8b5cf6',
        tension: 0.3,
        fill: false,
        yAxisID: 'margin'
      }
    ]
  }
  return data as unknown as ChartData<'bar'>
})

// User trend chart data
const userTrendChartData = computed(() => {
  if (!userTrend.value?.length) return null

  const getDisplayName = (point: UserUsageTrendPoint): string => {
    const username = point.username?.trim()
    if (username) {
      return username
    }

    const email = point.email?.trim()
    if (email) {
      return email
    }

    return t('admin.redeem.userPrefix', { id: point.user_id })
  }

  // Group by user_id to avoid merging different users with the same display name
  const userGroups = new Map<number, { name: string; data: Map<string, number> }>()
  const allDates = new Set<string>()

  userTrend.value.forEach((point) => {
    allDates.add(point.date)
    const key = point.user_id
    if (!userGroups.has(key)) {
      userGroups.set(key, { name: getDisplayName(point), data: new Map() })
    }
    userGroups.get(key)!.data.set(point.date, userTrendMetric.value === 'tokens' ? point.tokens : point.actual_cost)
  })

  const sortedDates = Array.from(allDates).sort()
  const colors = [
    '#3b82f6',
    '#10b981',
    '#f59e0b',
    '#ef4444',
    '#8b5cf6',
    '#ec4899',
    '#14b8a6',
    '#f97316',
    '#6366f1',
    '#84cc16',
    '#06b6d4',
    '#a855f7'
  ]

  const datasets = Array.from(userGroups.values()).map((group, idx) => ({
    label: group.name,
    data: sortedDates.map((date) => group.data.get(date) || 0),
    borderColor: colors[idx % colors.length],
    backgroundColor: `${colors[idx % colors.length]}20`,
    fill: false,
    tension: 0.3
  }))

  return {
    labels: sortedDates,
    datasets
  }
})

// Format helpers
const formatUserTrendValue = (value: number): string =>
  userTrendMetric.value === 'tokens' ? formatTokens(value) : `$${formatCost(value)}`

const formatTokens = (value: number | undefined): string => {
  if (value === undefined || value === null) return '0'
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toFixed(2)}B`
  } else if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(2)}M`
  } else if (value >= 1_000) {
    return `${(value / 1_000).toFixed(2)}K`
  }
  return value.toLocaleString()
}

const toFiniteNumber = (value: unknown): number => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : 0
}

const formatNumber = (value: number | null | undefined): string => {
  return toFiniteNumber(value).toLocaleString()
}

const formatCost = (value: number | null | undefined): string => {
  const safeValue = toFiniteNumber(value)
  if (safeValue >= 1000) {
    return (safeValue / 1000).toFixed(2) + 'K'
  } else if (safeValue >= 1) {
    return safeValue.toFixed(2)
  } else if (safeValue >= 0.01) {
    return safeValue.toFixed(3)
  }
  return safeValue.toFixed(4)
}

const formatMargin = (value: number | null | undefined): string => {
  if (value === undefined || value === null || !Number.isFinite(Number(value))) return '-'
  return `${Number(value).toFixed(1)}%`
}

const formatSampleTime = (value: string): string => {
  const sampleTime = new Date(value)
  if (Number.isNaN(sampleTime.getTime())) return '-'
  return sampleTime.toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false
  })
}

const formatProfitSource = (value: string): string => {
  switch (value) {
    case 'upstream_probe':
      return t('admin.dashboard.profitUpstreamProbe')
    case 'group_break_even_estimate':
      return t('admin.dashboard.profitGroupEstimate')
    case 'official_upstream':
      return t('admin.dashboard.profitOfficialUpstream')
    case 'unknown':
      return t('admin.dashboard.profitCostUnknown')
    case 'usage_record_upstream_rate':
      return t('admin.dashboard.profitLocalEstimate')
    case 'channel_pricing':
      return t('admin.dashboard.profitLocalEstimate')
    case 'mixed':
      return t('admin.dashboard.profitMixed')
    case 'legacy_formula':
      return t('admin.dashboard.profitLegacyFormula')
    default:
      return value || t('admin.dashboard.profitCostUnknown')
  }
}

const formatProfitReconciliationStatus = (value: string | undefined): string => {
  switch (value) {
    case 'matched':
      return t('admin.dashboard.profitReconciliationMatched')
    case 'difference':
      return t('admin.dashboard.profitReconciliationDifference')
    case 'pending':
      return t('admin.dashboard.profitReconciliationPending')
    case 'missing_start':
      return t('admin.dashboard.profitReconciliationMissingStart')
    case 'sample_unauthorized':
      return t('admin.dashboard.profitReconciliationSampleUnauthorized')
    case 'sample_failed':
      return t('admin.dashboard.profitReconciliationSampleFailed')
    case 'sample_unsupported':
      return t('admin.dashboard.profitReconciliationSampleUnsupported')
    case 'estimated':
      return t('admin.dashboard.profitReconciliationEstimated')
    case 'official_zero':
      return t('admin.dashboard.profitReconciliationOfficialZero')
    case 'unavailable':
    default:
      return t('admin.dashboard.profitReconciliationUnavailable')
  }
}

const profitReconciliationClass = (value: string | undefined): string => {
  switch (value) {
    case 'matched':
      return 'bg-emerald-50 text-emerald-700 ring-emerald-200 dark:bg-emerald-900/30 dark:text-emerald-300 dark:ring-emerald-800'
    case 'difference':
      return 'bg-red-50 text-red-700 ring-red-200 dark:bg-red-900/30 dark:text-red-300 dark:ring-red-800'
    case 'pending':
      return 'bg-amber-50 text-amber-700 ring-amber-200 dark:bg-amber-900/30 dark:text-amber-300 dark:ring-amber-800'
    case 'missing_start':
      return 'bg-amber-50 text-amber-700 ring-amber-200 dark:bg-amber-900/30 dark:text-amber-300 dark:ring-amber-800'
    case 'sample_unauthorized':
    case 'sample_failed':
      return 'bg-red-50 text-red-700 ring-red-200 dark:bg-red-900/30 dark:text-red-300 dark:ring-red-800'
    case 'sample_unsupported':
      return 'bg-gray-100 text-gray-600 ring-gray-200 dark:bg-dark-800 dark:text-gray-300 dark:ring-dark-700'
    case 'estimated':
      return 'bg-sky-50 text-sky-700 ring-sky-200 dark:bg-sky-900/30 dark:text-sky-300 dark:ring-sky-800'
    case 'official_zero':
      return 'bg-emerald-50 text-emerald-700 ring-emerald-200 dark:bg-emerald-900/30 dark:text-emerald-300 dark:ring-emerald-800'
    case 'unavailable':
    default:
      return 'bg-gray-100 text-gray-600 ring-gray-200 dark:bg-dark-800 dark:text-gray-300 dark:ring-dark-700'
  }
}

const formatSignedCost = (value: number | null | undefined): string => {
  if (value === undefined || value === null || !Number.isFinite(Number(value))) return '-'
  const numericValue = Number(value)
  const sign = numericValue >= 0 ? '+' : '-'
  return `${sign}$${formatCost(Math.abs(numericValue))}`
}

const formatSignedPercent = (value: number | null | undefined): string => {
  if (value === undefined || value === null || !Number.isFinite(Number(value))) return '-'
  const numericValue = Number(value)
  const sign = numericValue >= 0 ? '+' : '-'
  return `${sign}${Math.abs(numericValue).toFixed(1)}%`
}

const formatDuration = (ms: number): string => {
  if (ms >= 1000) {
    return `${(ms / 1000).toFixed(2)}s`
  }
  return `${Math.round(ms)}ms`
}

const goToUserUsage = (item: UserSpendingRankingItem) => {
  void router.push({
    path: '/admin/usage',
    query: {
      user_id: String(item.user_id),
      start_date: startDate.value,
      end_date: endDate.value
    }
  })
}

// Date range change handler
const setGranularity = (value: DashboardGranularity) => {
  if (granularity.value === value) return
  granularity.value = value
  void loadChartData()
}

const onDateRangeChange = (range: {
  startDate: string
  endDate: string
  preset: string | null
}) => {
  // Auto-select granularity based on date range
  const start = new Date(range.startDate)
  const end = new Date(range.endDate)
  const daysDiff = Math.ceil((end.getTime() - start.getTime()) / (1000 * 60 * 60 * 24))

  // 1 天内按小时、两个月内按天、一年内按周，更长按月，避免柱子过多或过少。
  if (daysDiff <= 1) {
    granularity.value = 'hour'
  } else if (daysDiff <= 62) {
    granularity.value = 'day'
  } else if (daysDiff <= 366) {
    granularity.value = 'week'
  } else {
    granularity.value = 'month'
  }

  loadChartData()
}

const scheduleProfitRefresh = (nextSampleAt?: string) => {
  if (profitRefreshTimer !== undefined) {
    clearTimeout(profitRefreshTimer)
    profitRefreshTimer = undefined
  }
  if (!nextSampleAt) return

  const target = new Date(nextSampleAt).getTime() + 20_000
  const delay = target - Date.now()
  if (!Number.isFinite(target) || delay <= 0) return

  profitRefreshTimer = setTimeout(() => {
    profitRefreshTimer = undefined
    void loadProfit()
  }, delay)
}

// Load data
async function loadDashboardSnapshot(includeStats: boolean) {
  const currentSeq = ++chartLoadSeq
  if (includeStats && !stats.value) {
    loading.value = true
  }
  chartsLoading.value = true
  try {
    const response = await adminAPI.dashboard.getSnapshotV2({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      include_stats: includeStats,
      include_trend: true,
      include_model_stats: true,
      include_group_stats: false,
      include_users_trend: false,
      include_profit: false
    })
    if (currentSeq !== chartLoadSeq) return
    if (includeStats && response.stats) {
      stats.value = response.stats
    }
    trendData.value = response.trend || []
    modelStats.value = response.models || []
  } catch (error) {
    if (currentSeq !== chartLoadSeq) return
    appStore.showError(t('admin.dashboard.failedToLoad'))
    console.error('Error loading dashboard snapshot:', error)
  } finally {
    if (currentSeq === chartLoadSeq) {
      loading.value = false
      chartsLoading.value = false
    }
  }
}

// 利润模块独立取数：一次拿到 summary / trend / 三个维度的明细，切换时间时整体刷新。
const loadProfit = async () => {
  const currentSeq = ++profitLoadSeq
  const range = resolveProfitRange()
  profitLoading.value = true
  try {
    const response = await adminAPI.dashboard.getSnapshotV2({
      start_date: range.start,
      end_date: range.end,
      granularity: profitGranularity.value,
      include_stats: false,
      include_trend: false,
      include_model_stats: false,
      include_group_stats: false,
      include_users_trend: false,
      include_profit: true
    })
    if (currentSeq !== profitLoadSeq) return
    profitMonitor.value = response.profit || null
    scheduleProfitRefresh(response.profit?.next_sample_at)
  } catch (error) {
    if (currentSeq !== profitLoadSeq) return
    appStore.showError(t('admin.dashboard.failedToLoad'))
    console.error('Error loading profit snapshot:', error)
  } finally {
    if (currentSeq === profitLoadSeq) {
      profitLoading.value = false
    }
  }
}

const setProfitRange = (value: ProfitRangePreset) => {
  if (value === 'custom') {
    profitCustomDraft.value = { ...profitCustomRange.value }
    profitCustomOpen.value = true
    return
  }
  if (profitRange.value === value) return
  profitRange.value = value
  void loadProfit()
}

const applyProfitCustom = () => {
  const { start, end } = profitCustomDraft.value
  if (!start || !end || start > end) {
    appStore.showError(t('admin.dashboard.profitCustomInvalid'))
    return
  }
  profitCustomRange.value = { start, end }
  profitRange.value = 'custom'
  profitCustomOpen.value = false
  void loadProfit()
}

const setUserTrendMetric = (metric: 'tokens' | 'actual_cost') => {
  if (userTrendMetric.value === metric) return
  userTrendMetric.value = metric
  userTrend.value = []
  loadUsersTrend()
}

const loadUsersTrend = async () => {
  const currentSeq = ++usersTrendLoadSeq
  userTrendLoading.value = true
  try {
    const response = await adminAPI.dashboard.getUserUsageTrend({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      limit: 12,
      metric: userTrendMetric.value
    })
    if (currentSeq !== usersTrendLoadSeq) return
    userTrend.value = response.trend || []
  } catch (error) {
    if (currentSeq !== usersTrendLoadSeq) return
    console.error('Error loading users trend:', error)
    userTrend.value = []
  } finally {
    if (currentSeq === usersTrendLoadSeq) {
      userTrendLoading.value = false
    }
  }
}

const loadUserSpendingRanking = async () => {
  const currentSeq = ++rankingLoadSeq
  rankingLoading.value = true
  rankingError.value = false
  try {
    const response = await adminAPI.dashboard.getUserSpendingRanking({
      start_date: startDate.value,
      end_date: endDate.value,
      limit: rankingLimit
    })
    if (currentSeq !== rankingLoadSeq) return
    rankingItems.value = response.ranking || []
    rankingTotalActualCost.value = response.total_actual_cost || 0
    rankingTotalRequests.value = response.total_requests || 0
    rankingTotalTokens.value = response.total_tokens || 0
  } catch (error) {
    if (currentSeq !== rankingLoadSeq) return
    console.error('Error loading user spending ranking:', error)
    rankingItems.value = []
    rankingTotalActualCost.value = 0
    rankingTotalRequests.value = 0
    rankingTotalTokens.value = 0
    rankingError.value = true
  } finally {
    if (currentSeq === rankingLoadSeq) {
      rankingLoading.value = false
    }
  }
}

const loadDashboardStats = async () => {
  await Promise.all([
    loadDashboardSnapshot(true),
    loadUsersTrend(),
    loadUserSpendingRanking(),
    loadProfit()
  ])
}

const loadChartData = async () => {
  await Promise.all([
    loadDashboardSnapshot(false),
    loadUsersTrend(),
    loadUserSpendingRanking()
  ])
}

onMounted(() => {
  void refreshBatchImageAccess()
  loadDashboardStats()
})

onUnmounted(() => {
  if (profitRefreshTimer !== undefined) {
    clearTimeout(profitRefreshTimer)
  }
})
</script>

<style scoped>
.dashboard-page {
  --dashboard-ink: #e8f3ff;
  --dashboard-muted: #9bb0c8;
  --dashboard-accent: #5ce1d4;
  --dashboard-line: rgba(148, 183, 211, 0.2);
  position: relative;
  isolation: isolate;
}

.dashboard-hero {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1.12fr) minmax(250px, 0.88fr);
  min-height: 280px;
  overflow: hidden;
  border: 1px solid rgba(95, 177, 220, 0.3);
  border-radius: 24px;
  background:
    radial-gradient(ellipse at 77% 48%, rgba(18, 120, 153, 0.25), transparent 43%),
    linear-gradient(112deg, #071522 0%, #0b1f33 54%, #102b43 100%);
  box-shadow: 0 20px 50px -30px rgba(4, 18, 33, 0.72), inset 0 1px 0 rgba(255, 255, 255, 0.05);
  color: var(--dashboard-ink);
}

.dashboard-hero::before {
  position: absolute;
  inset: 0;
  background-image: linear-gradient(rgba(133, 190, 216, 0.045) 1px, transparent 1px), linear-gradient(90deg, rgba(133, 190, 216, 0.045) 1px, transparent 1px);
  background-size: 32px 32px;
  mask-image: linear-gradient(90deg, black, transparent 94%);
  content: '';
  pointer-events: none;
}

.dashboard-hero::after {
  position: absolute;
  top: -110px;
  right: 23%;
  width: 330px;
  height: 330px;
  border: 1px solid rgba(92, 225, 212, 0.1);
  border-radius: 50%;
  box-shadow: 0 0 0 38px rgba(92, 225, 212, 0.025), 0 0 0 82px rgba(92, 225, 212, 0.02);
  content: '';
  pointer-events: none;
}

.dashboard-hero-copy {
  position: relative;
  z-index: 2;
  align-self: center;
  padding: 32px 38px;
}

.dashboard-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  color: #93b5c8;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
}

.dashboard-live-dot,
.dashboard-live-dot::after {
  display: block;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--dashboard-accent);
}

.dashboard-live-dot {
  position: relative;
  box-shadow: 0 0 12px rgba(92, 225, 212, 0.8);
}

.dashboard-live-dot::after {
  position: absolute;
  inset: 0;
  animation: dashboard-pulse 2.2s ease-out infinite;
  content: '';
}

.dashboard-hero-title {
  margin: 17px 0 0;
  color: #f4faff;
  font-size: clamp(1.75rem, 3vw, 2.4rem);
  font-weight: 700;
  letter-spacing: -0.045em;
  line-height: 1.15;
}

.dashboard-hero-description {
  max-width: 520px;
  margin: 10px 0 0;
  color: #a7bbcd;
  font-size: 14px;
  line-height: 1.7;
}

.dashboard-hero-status-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 18px;
  margin-top: 19px;
}

.dashboard-pool-status,
.dashboard-hero-meta {
  display: inline-flex;
  min-height: 30px;
  align-items: center;
  gap: 7px;
  font-size: 12px;
}

.dashboard-pool-status {
  padding: 4px 10px;
  border: 1px solid rgba(92, 225, 212, 0.25);
  border-radius: 999px;
  background: rgba(35, 190, 163, 0.1);
  color: #a4f3df;
}

.dashboard-pool-status.is-degraded {
  border-color: rgba(255, 185, 94, 0.34);
  background: rgba(245, 158, 11, 0.12);
  color: #ffd69b;
}

.dashboard-hero-meta {
  color: #9bb0c8;
}

.dashboard-hero-meta strong {
  color: #e5f4ff;
  font-variant-numeric: tabular-nums;
}

.dashboard-hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 23px;
}

.dashboard-primary-action,
.dashboard-secondary-action {
  display: inline-flex;
  min-height: 42px;
  align-items: center;
  justify-content: center;
  gap: 9px;
  padding: 0 14px;
  border: 1px solid transparent;
  border-radius: 10px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 650;
  transition: transform 180ms ease, background-color 180ms ease, border-color 180ms ease, box-shadow 180ms ease;
}

.dashboard-primary-action {
  background: linear-gradient(110deg, #69e2d2, #54c9d8);
  box-shadow: 0 8px 20px rgba(40, 195, 185, 0.18);
  color: #06212a;
}

.dashboard-secondary-action {
  border-color: rgba(151, 184, 205, 0.25);
  background: rgba(11, 34, 52, 0.64);
  color: #d5e7f4;
}

.dashboard-primary-action:hover,
.dashboard-secondary-action:hover {
  transform: translateY(-1px);
}

.dashboard-primary-action:hover {
  box-shadow: 0 11px 24px rgba(40, 195, 185, 0.28);
}

.dashboard-secondary-action:hover {
  border-color: rgba(92, 225, 212, 0.5);
  background: rgba(27, 61, 79, 0.82);
}

.dashboard-primary-action:focus-visible,
.dashboard-secondary-action:focus-visible {
  outline: 3px solid rgba(92, 225, 212, 0.72);
  outline-offset: 3px;
}


.dashboard-metric-grid > :deep(.card) {
  position: relative;
  min-height: 104px;
  overflow: hidden;
  border-color: #e5ebf2;
  border-radius: 16px;
  background: linear-gradient(145deg, rgba(255,255,255,0.98), rgba(247,250,253,0.96));
  box-shadow: 0 7px 22px -18px rgba(20, 50, 83, 0.42);
  transition: transform 180ms ease, border-color 180ms ease, box-shadow 180ms ease;
}

.dashboard-metric-grid > :deep(.card):hover {
  transform: translateY(-2px);
  border-color: #c7d9e8;
  box-shadow: 0 12px 26px -18px rgba(20, 70, 102, 0.34);
}

:global(html.dark) .dashboard-metric-grid > :deep(.card) {
  border-color: rgba(95, 123, 151, 0.24);
  background: linear-gradient(145deg, rgba(17, 29, 44, 0.96), rgba(13, 23, 37, 0.96));
  box-shadow: 0 9px 24px -18px rgba(0, 0, 0, 0.84);
}

:global(html.dark) .dashboard-metric-grid > :deep(.card):hover {
  border-color: rgba(78, 197, 198, 0.45);
  box-shadow: 0 14px 28px -18px rgba(12, 195, 183, 0.18);
}

.dashboard-page :deep(.card) {
  border-radius: 17px;
  box-shadow: 0 7px 24px -21px rgba(27, 54, 79, 0.38);
  transition: border-color 180ms ease, box-shadow 180ms ease;
}

.dashboard-page :deep([data-testid='profit-monitor']) {
  border-color: #dce8f0;
  background-image: linear-gradient(120deg, rgba(235, 251, 249, 0.58), transparent 44%);
}

:global(html.dark) .dashboard-page :deep(.card) {
  border-color: rgba(102, 128, 154, 0.22);
  background-color: rgba(15, 25, 39, 0.88);
  box-shadow: 0 10px 28px -24px rgba(0, 0, 0, 0.84);
}

:global(html.dark) .dashboard-page :deep([data-testid='profit-monitor']) {
  border-color: rgba(77, 181, 180, 0.3);
  background-image: linear-gradient(120deg, rgba(18, 97, 99, 0.11), transparent 48%);
}

@keyframes dashboard-pulse {
  0% { transform: scale(1); opacity: 0.7; }
  100% { transform: scale(3.2); opacity: 0; }
}

@media (max-width: 767px) {
  .dashboard-hero {
    grid-template-columns: minmax(0, 1fr);
    min-height: auto;
  }

  .dashboard-hero-copy {
    padding: 26px 22px 12px;
  }
}

@media (max-width: 420px) {
  .dashboard-hero-copy { padding-right: 17px; padding-left: 17px; }
  .dashboard-hero-title { font-size: 1.7rem; }
  .dashboard-hero-actions { align-items: stretch; }
  .dashboard-primary-action,
  .dashboard-secondary-action { min-height: 44px; padding: 0 10px; font-size: 11px; }
  .dashboard-metric-grid { gap: 10px; }
  .dashboard-metric-grid > :deep(.card) { min-height: 94px; padding: 12px; }
}

@media (prefers-reduced-motion: reduce) {
  .dashboard-live-dot::after,
  .dashboard-primary-action,
  .dashboard-secondary-action,
  .dashboard-metric-grid > :deep(.card) { transition: none; }
  .dashboard-primary-action:hover,
  .dashboard-secondary-action:hover,
  .dashboard-metric-grid > :deep(.card):hover { transform: none; }
}
</style>
