<template>
  <div class="console" :class="{ 'monitor-pending': loading && range !== displayedRange }" :aria-busy="loading">
    <header class="toolbar">
      <div>
        <h1>{{ t('nav.channelStatus') }}</h1>
        <p class="updated">{{ updateText }}<span v-if="!loading && seconds"> · {{ t('channelMonitorV2.cards.countdown', { seconds }) }}</span></p>
      </div>
      <div class="actions">
        <MonitorViewSwitch v-if="!isV1Mode" :range="range" />
        <button class="refresh" type="button" :disabled="loading" :aria-label="t('common.refresh')" :title="t('common.refresh')" @click="reload">
          <Icon name="refresh" size="sm" :class="{ 'motion-safe:animate-spin': loading }" />
          <span>{{ t('common.refresh') }}</span>
        </button>
      </div>
    </header>
    <p v-if="failed" role="alert" class="critical mb-4 text-sm">{{ t(hasResult ? 'channelMonitorV2.cards.stale' : 'channelMonitorV2.loadFailed') }}</p>
    <section v-if="health.total" class="overview" :class="health.state">
      <div class="health">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <circle cx="12" cy="12" r="10" />
          <path v-if="health.state === 'healthy'" d="m7.5 12 3 3 6-6" />
          <path v-else-if="health.state === 'unknown'" d="M12 6v6l4 2" />
          <path v-else d="M12 7v6m0 4v-.5" />
        </svg>
        <strong>{{ t(`channelMonitorV2.cards.${health.title}`) }}</strong>
      </div>
      <div class="counts">
        <span>{{ t('channelMonitorV2.cards.total', { count: health.total }) }}</span>
        <template v-for="(count, state) in health.counts" :key="state">
          <span v-if="count"><i :class="state" />{{ t(`channelMonitorV2.cards.status.${state}`) }} <b>{{ count }}</b></span>
        </template>
      </div>
    </section>
    <section v-if="!isV1Mode" class="analytics">
      <div class="controls">
        <div class="ranges" role="group" :aria-label="t('channelMonitorV2.timeRange')">
          <button v-for="item in ranges" :key="item" :aria-pressed="range === item" type="button" @click="router.replace({ query: { range: item } })">{{ item }}</button>
        </div>
        <details>
          <summary>{{ t('channelMonitorV2.cards.rules') }}</summary>
          {{ t('channelMonitorV2.cards.rule') }}
          <span v-if="limits"> · {{ t('channelMonitorV2.cards.thresholds', { count: limits.minimum_sample }) }}</span>
        </details>
      </div>
      <div v-if="hasResult" :key="result?.range" class="summary monitor-data">
        <dl>
          <div><dt>{{ t('channelMonitorV2.metrics.successRate') }}</dt><dd :class="overall?.availabilityState">{{ overall?.availability ?? '—' }}</dd></div>
          <div><dt>{{ t('channelMonitorV2.cards.cache') }}</dt><dd>{{ overall?.cache ?? '—' }}</dd></div>
          <div><dt>{{ t('channelMonitorV2.metrics.ttftP50') }}</dt><dd :class="overall?.latencyState">{{ overall?.latency ?? '—' }}</dd></div>
        </dl>
        <figure v-if="points.length" class="trend">
          <figcaption>{{ t('channelMonitorV2.cards.availabilityTrend') }} · {{ displayedRange }}</figcaption>
          <svg viewBox="0 0 360 54" preserveAspectRatio="none" aria-hidden="true">
            <path :d="line" fill="none" stroke="currentColor" stroke-width="2" vector-effect="non-scaling-stroke" />
            <circle v-for="p in points" :key="p.x" :cx="p.x" :cy="p.y" r="2.4" fill="currentColor" />
          </svg>
        </figure>
      </div>
      <p v-if="coverage?.bootstrap?.active" role="status">{{ t('channelMonitorV2.bootstrap.title') }} · {{ t('channelMonitorV2.bootstrap.progress', { percent: Math.round(coverage.bootstrap.progress_percent) }) }}</p>
      <p v-else-if="coverage && !coverage.coverage_complete">{{ t('channelMonitorV2.partialCoverage') }}</p>
    </section>
    <div v-if="loading && !hasResult" class="space-y-5 motion-safe:animate-pulse">
      <div class="h-20 rounded-2xl bg-gray-200 dark:bg-dark-700" />
      <div class="h-72 rounded-2xl bg-gray-100 dark:bg-dark-800" />
    </div>
    <EmptyState v-else-if="hasResult && !platforms.length" :title="t('channelMonitorV2.empty.title')" :description="t('channelMonitorV2.empty.description')" />
    <template v-else-if="hasResult">
      <section v-for="[platform, rows] in platforms" :key="platform" :data-platform="platform" class="platform">
        <h2 v-if="platforms.length > 1"><ProviderIcon :provider="platform" :size="18" />{{ providerLabel(platform) }}<span>{{ rows.length }}</span></h2>
        <div class="channels monitor-data monitor-sequence">
          <template v-for="row in rows" :key="'provider' in row ? row.id : `${platform}-${row.group_id}-${displayedRange}`">
            <ChannelProbeCard v-if="'provider' in row" :item="row"
              :group-name="row.group_id ? groupNames.get(row.group_id) : undefined"
              :rate="row.group_id ? rates.get(row.group_id) : undefined" />
            <ChannelPulseCard
              v-else-if="limits" :row="row" :range="displayedRange"
              :rate="row.group_id ? rates.get(row.group_id) : undefined" :starts="starts" :times="times"
              :bucket-seconds="coverage?.bucket_seconds ?? 300" :data-through="coverage?.data_through" :stale="coverage?.stale"
            />
          </template>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { list as listChannelMonitorViews, type UserMonitorView } from '@/api/channelMonitor'
import { getChannelMonitorRefreshIntervalSeconds, isChannelMonitorV1Mode } from '@/utils/featureFlags'
import { getMatrix, getSnapshot, type HealthState, type MonitorMatrixResponse, type MonitorMatrixRow, type MonitorRange, type MonitorSnapshot } from '@/api/channelMonitorV2'
import { userGroupsAPI } from '@/api/groups'
import { useAuthStore } from '@/stores/auth'
import ChannelPulseCard from '@/features/channel-monitor-v2/ChannelPulseCard.vue'
import ChannelProbeCard from '@/features/channel-monitor-v2/ChannelProbeCard.vue'
import MonitorViewSwitch from '@/features/channel-monitor-v2/MonitorViewSwitch.vue'
import { alignedBuckets, cardMetrics, probeState } from '@/features/channel-monitor-v2/cardMetrics'
import { monitorBucketStarts } from '@/features/channel-monitor-v2/monitorBuckets'

const { t, locale } = useI18n()
const isV1Mode = computed(() => isChannelMonitorV1Mode())
const v1Items = shallowRef<UserMonitorView[]>([])
const v1Loaded = ref(false)
const { providerLabel } = useChannelMonitorFormat()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const ranges: MonitorRange[] = ['90m', '12h', '24h', '7d']
const range = computed(() => ranges.find(r => r === route.query.range) ?? '90m')
// Keep labels, buckets and animation keys on the last complete response while switching.
const result = shallowRef<{ range: MonitorRange; snapshot: MonitorSnapshot; matrix: MonitorMatrixResponse }>()
const displayedRange = computed(() => result.value?.range ?? range.value)
const rates = shallowRef(new Map<number, number>())
const groupNames = shallowRef(new Map<number, string>())
const loading = ref(false)
const failed = ref(false)
const seconds = ref(0)
const coverage = computed(() => result.value?.matrix.coverage)
const limits = computed(() => result.value?.snapshot.config.health_thresholds)
const starts = computed(() => coverage.value ? monitorBucketStarts(coverage.value) : [])
const dateFormat = computed(() => new Intl.DateTimeFormat(locale.value, {
  month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
}))
const timeFormat = computed(() => new Intl.DateTimeFormat(locale.value, {
  hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
}))
const times = computed(() => {
  const step = Math.max(60, coverage.value?.bucket_seconds ?? 300) * 1000
  return starts.value.map(start => {
    const startMs = Date.parse(start)
    const endMs = startMs + step
    const sameDay = new Date(startMs).toDateString() === new Date(endMs).toDateString()
    return `${dateFormat.value.format(startMs)}–${sameDay ? timeFormat.value.format(endMs) : dateFormat.value.format(endMs)}`
  })
})
const updateText = computed(() => {
  if (loading.value) return t('channelMonitorV2.updating')
  if (failed.value && !hasResult.value) return t('channelMonitorV2.loadFailed')
  if (isV1Mode.value) {
    const latest = v1Items.value.reduce((max, item) => Math.max(max, Date.parse(item.timeline[0]?.checked_at) || 0), 0)
    return latest ? t('channelMonitorV2.cards.lastCheck', { time: dateFormat.value.format(latest) }) : t('channelMonitorV2.cards.noProbeHistory')
  }
  const through = coverage.value?.data_through
  if (coverage.value?.stale) return t('channelMonitorV2.cards.expired')
  if (!through || through.startsWith('0001')) return t('channelMonitorV2.empty.title')
  return t('channelMonitorV2.updatedTo', { time: dateFormat.value.format(Date.parse(through)) })
})
const hasResult = computed(() => isV1Mode.value ? v1Loaded.value : !!result.value)
const items = computed(() => isV1Mode.value ? v1Items.value : result.value?.matrix.items ?? [])
const health = computed(() => {
  const counts: Record<HealthState, number> = { healthy: 0, warning: 0, critical: 0, unknown: 0 }
  for (const row of items.value) {
    const state = 'provider' in row ? probeState(row.stale ? '' : row.primary_status, row.primary_latency_ms)
      : !coverage.value?.stale && row.buckets.length ? cardMetrics(row.metrics, row.health).status : 'unknown'
    counts[state]++
  }
  const state = counts.critical ? 'critical' : counts.warning ? 'warning' : counts.unknown ? 'unknown' : 'healthy'
  const title = state === 'healthy' ? 'allGood' : state === 'unknown' ? 'pending' : 'attention'
  return { counts, total: items.value.length, state, title }
})
const platforms = computed(() => {
  const groups = new Map<string, (MonitorMatrixRow | UserMonitorView)[]>()
  for (const row of items.value) {
    const platform = 'provider' in row ? row.provider : row.platform
    const rows = groups.get(platform) ?? []
    rows.push(row)
    groups.set(platform, rows)
  }
  return [...groups.entries()]
})
const overall = computed(() => {
  const snapshot = result.value?.snapshot
  return snapshot?.trend.length && !snapshot.coverage.stale ? cardMetrics(snapshot.metrics, snapshot.health) : null
})
// Keep gaps in the success-rate trace when a time interval has no traffic.
const points = computed(() => {
  const snapshot = result.value?.snapshot
  if (!snapshot) return []
  const axis = monitorBucketStarts(snapshot.coverage)
  return alignedBuckets(axis, snapshot.trend).flatMap((b, i) => b?.metrics.success_rate != null ? [{
    i, x: 4 + 352 * i / Math.max(1, axis.length - 1), y: 5 + 44 * (1 - b.metrics.success_rate),
  }] : [])
})
const line = computed(() => points.value.map(({ i, x, y }, j, all) =>
  `${j && all[j - 1].i + 1 === i ? 'L' : 'M'}${x} ${y}`).join(' '))

let pending: AbortController | undefined
let timer: number
let nextRefresh = 0
async function loadRates(signal: AbortSignal) {
  try {
    const [groups, custom] = await Promise.all([userGroupsAPI.getAvailable(), userGroupsAPI.getUserGroupRates()])
    const next = new Map<number, number>()
    const names = new Map<number, string>()
    for (const group of groups) {
      names.set(group.id, group.name)
      const rate = (custom[group.id] ?? group.rate_multiplier) * (group.current_peak_factor ?? 1)
      if (Number.isFinite(rate)) next.set(group.id, Number(rate.toFixed(8)))
    }
    if (!signal.aborted) {
      rates.value = next
      groupNames.value = names
    }
  } catch {
    // Never present a default rate or mismatched group label when lookups fail.
    if (!signal.aborted) {
      rates.value = new Map()
      groupNames.value = new Map()
    }
  }
}
async function reload() {
  pending?.abort()
  const controller = new AbortController()
  pending = controller
  void loadRates(controller.signal)
  const filter = { range: range.value, platforms: [], groupIds: [], models: [] }
  loading.value = true
  failed.value = false
  try {
    if (isV1Mode.value) {
      const monitors = await listChannelMonitorViews({ signal: controller.signal })
      if (!controller.signal.aborted) { v1Items.value = monitors.items ?? []; v1Loaded.value = true }
      return
    }
    v1Loaded.value = false
    const [snapshot, matrix] = await Promise.all([
      getSnapshot(filter, auth.isAdmin, controller.signal),
      getMatrix(filter, 'platform_group', auth.isAdmin, controller.signal),
    ])
    if (!controller.signal.aborted) result.value = { range: filter.range, snapshot, matrix }
  } catch {
    if (!controller.signal.aborted) failed.value = true
  } finally {
    if (!controller.signal.aborted) {
      loading.value = false
      seconds.value = isV1Mode.value ? getChannelMonitorRefreshIntervalSeconds()
        : (result.value?.snapshot.config.page_refresh_interval_seconds || 300)
      nextRefresh = Date.now() + seconds.value * 1000
    }
  }
}
function tick() {
  if (document.hidden || loading.value) return
  seconds.value = Math.max(0, Math.ceil((nextRefresh - Date.now()) / 1000))
  if (!seconds.value) void reload()
}
watch([range, isV1Mode], reload, { immediate: true })
onMounted(() => {
  timer = window.setInterval(tick, 1000)
  document.addEventListener('visibilitychange', tick)
})
onBeforeUnmount(() => {
  pending?.abort()
  window.clearInterval(timer)
  document.removeEventListener('visibilitychange', tick)
})
</script>

<style scoped src="@/features/channel-monitor-v2/monitorMotion.css"></style>
<style scoped>
.console {
  --panel: #fff; --ink: #172338; --muted: #57677e; --line: #dfe6ed; --inset: #f5f8fb;
  --accent: #087e79; --ok: #087755; --warn: #a25705; --bad: #bd324b;
  color: var(--ink); font-variant-numeric: tabular-nums; container-type: inline-size;
  max-width: 1480px; margin: 0 auto; padding-bottom: 32px;
}
.dark .console {
  --panel: #151f2f; --ink: #eef4ff; --muted: #a5b5cb; --line: #2c3b50; --inset: #1b293b;
  --accent: #62d9ce; --ok: #51dca8; --warn: #ffbf62; --bad: #ff8195;
}
.console :deep(.healthy) { color: var(--ok); }
.console :deep(.warning) { color: var(--warn); }
.console :deep(.critical) { color: var(--bad); }
.console :deep(.unknown) { color: var(--muted); }
.toolbar, .actions, .refresh, .overview, .health, .counts, .counts span, .controls, .summary, h2 {
  display: flex; align-items: center; gap: 10px;
}
.toolbar, .overview, .controls { justify-content: space-between; flex-wrap: wrap; }
.toolbar { margin-bottom: 22px; gap: 14px; }
h1 { font-size: 25px; line-height: 1.3; font-weight: 700; letter-spacing: -.03em; }
.updated { margin-top: 5px; color: var(--muted); font-size: 13px; }
.refresh { padding: 0 15px; height: 42px; background: var(--panel); border: 1px solid var(--line); border-radius: 11px; font-size: 14px; font-weight: 500; }
.refresh:hover { color: var(--accent); border-color: currentColor; }
.refresh:disabled { opacity: .7; }
.overview, .analytics { margin-bottom: 20px; border-radius: 16px; padding: 20px 24px; }
.overview {
  background: linear-gradient(105deg, color-mix(in srgb, currentColor 10%, var(--panel)), color-mix(in srgb, currentColor 3%, var(--panel)));
  border: 1px solid color-mix(in srgb, currentColor 23%, var(--panel));
}
.health { font-size: 17px; }
.health svg { width: 26px; height: 26px; flex: none; }
.counts { flex-wrap: wrap; gap: 8px 18px; color: var(--muted); font-size: 13px; }
.counts span { gap: 6px; }
.counts b { color: var(--ink); }
.counts i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
.analytics { border: 1px solid var(--line); background: var(--panel); font-size: 13px; color: var(--muted); }
.analytics p { margin-top: 10px; }
.ranges { display: flex; background: var(--inset); border-radius: 10px; padding: 4px; }
.ranges button { width: 50px; height: 36px; border-radius: 7px; font-weight: 600; }
.ranges button:hover, summary:hover { color: var(--accent); }
.ranges button[aria-pressed=true] { color: var(--accent); background: var(--panel); box-shadow: 0 1px 4px #1020361a; }
summary { cursor: pointer; padding-block: 9px; }
details[open] { flex-basis: 100%; line-height: 1.7; }
.summary { margin-top: 18px; border-top: 1px solid var(--line); padding-top: 18px; gap: 6%; }
dl { display: grid; grid-template-columns: repeat(3,1fr); gap: 6px; flex: 1; }
dl div { display: grid; grid-row: span 2; grid-template-rows: subgrid; }
dt { align-self: center; text-wrap: balance; }
dd { color: var(--ink); font-weight: 650; letter-spacing: -.035em; font-size: clamp(19px, 3cqw, 30px); }
.trend { width: 36%; }
.trend svg { margin-top: 5px; width: 100%; height: 40px; color: var(--accent); }
.platform + .platform { margin-top: 28px; }
h2 { font-weight: 650; margin: 0 0 12px 2px; }
h2 span { color: var(--muted); font-size: 13px; }
.channels { display: grid; gap: 20px; grid-template-columns: repeat(auto-fit,minmax(min(100%,400px),1fr)); }
@container (max-width: 700px) {
  .summary { flex-wrap: wrap; gap: 16px; }
  .trend { width: 100%; }
  .trend svg { height: 32px; }
  .analytics, .overview { padding: 16px; }
  .channels { gap: 14px; }
  .toolbar, .overview, .analytics { margin-bottom: 16px; }
  .actions:has(nav) { width: 100%; justify-content: space-between; }
  .actions .refresh { padding: 0 12px; }
  .actions .refresh span { display: none; }
  .health { font-size: 16px; }
  .counts { gap: 6px 12px; }
  .updated { font-size: 12px; }
  h1 { font-size: 22px; }
}
@container (max-width: 400px) {
  .controls { gap: 4px; }
  .ranges { width: 100%; }
  .ranges button { flex: 1; }
  .analytics { font-size: 12px; }
}
</style>
