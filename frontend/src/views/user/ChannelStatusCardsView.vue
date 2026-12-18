<template>
  <AppLayout>
    <div class="console" :class="{ 'monitor-pending': loading && range !== displayedRange }" :aria-busy="loading">
      <section class="overview monitor-enter">
        <header class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <span class="signal" aria-hidden="true">
              <svg viewBox="0 0 32 32" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linejoin="round" stroke-linecap="round"><path d="M2 17h7l4-12 6 22 4-13 2 3h5" /></svg>
            </span>
            <div>
              <h1 class="text-xl font-bold">{{ t('nav.channelStatus') }}</h1>
              <p class="updated"><i :class="failed ? 'critical' : loading || !result ? 'unknown' : 'healthy'" />{{ updateText }}</p>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <MonitorViewSwitch v-if="!isV1Mode" :range="range" />
            <button class="refresh" type="button" :disabled="loading" :aria-label="t('common.refresh')" :title="t('common.refresh')" @click="reload">
              <Icon name="refresh" size="sm" :class="{ 'motion-safe:animate-spin': loading }" />
            </button>
          </div>
        </header>
        <div v-if="!isV1Mode" :key="result?.range" class="summary monitor-data">
          <dl class="monitor-sequence">
            <div><dt>{{ t('channelMonitorV2.cards.availability') }}</dt><dd :class="overall?.availabilityState">{{ overall?.availability ?? '—' }}</dd></div>
            <div><dt>{{ t('channelMonitorV2.cards.cache') }}</dt><dd>{{ overall?.cache ?? '—' }}</dd></div>
            <div><dt>{{ t('channelMonitorV2.metrics.ttftAvg') }}</dt><dd :class="overall?.latencyState">{{ overall?.latency ?? '—' }}</dd></div>
          </dl>
          <figure v-if="points.length" class="trend">
            <figcaption>{{ t('channelMonitorV2.matrix.title') }} · {{ displayedRange }}</figcaption>
            <svg viewBox="0 0 360 54" preserveAspectRatio="none" aria-hidden="true">
              <path :d="line" fill="none" stroke="currentColor" stroke-width="2" vector-effect="non-scaling-stroke" />
              <circle v-for="p in points" :key="p.x" :cx="p.x" :cy="p.y" r="2.4" fill="currentColor" />
            </svg>
          </figure>
        </div>
        <footer v-if="!isV1Mode">
          <div class="ranges" :style="{ '--selected': ranges.indexOf(range) }" role="group" :aria-label="t('channelMonitorV2.timeRange')">
            <button v-for="item in ranges" :key="item" :aria-pressed="range === item" type="button" @click="router.replace({ query: { range: item } })">{{ item }}</button>
          </div>
          <div class="rule">{{ t('channelMonitorV2.cards.rule') }} · {{ t('channelMonitorV2.cards.thresholds') }}
            <span v-if="limits"> · {{ t('channelMonitorV2.cards.latency', { warning: formatMonitorMs(limits.warning_ttft_ms), critical: formatMonitorMs(limits.critical_ttft_ms) }) }}</span>
          </div>
          <span class="timer">{{ loading ? t('channelMonitorV2.updating') : t('channelMonitorV2.cards.countdown', { seconds }) }}</span>
        </footer>
      </section>
      <p v-if="failed" role="alert" class="mt-4 text-sm critical">{{ t(result ? 'channelMonitorV2.cards.stale' : 'channelMonitorV2.loadFailed') }}</p>
      <p v-if="!isV1Mode && coverage?.bootstrap?.active" role="status" class="mt-4 text-sm">{{ t('channelMonitorV2.bootstrap.title') }} · {{ t('channelMonitorV2.bootstrap.progress', { percent: Math.round(coverage.bootstrap.progress_percent) }) }}</p>
      <p v-else-if="!isV1Mode && coverage && !coverage.coverage_complete" class="mt-4 text-sm">{{ t('channelMonitorV2.partialCoverage') }}</p>
      <div v-if="loading && (isV1Mode ? !v1Loaded : !result)" class="channels mt-6">
        <div v-for="i in 4" :key="i" class="h-60 rounded-2xl bg-slate-200 motion-safe:animate-pulse dark:bg-slate-800" />
      </div>
      <EmptyState v-else-if="isV1Mode && v1Loaded && !v1Items.length" :title="t('channelMonitorV2.empty.title')" :description="t('channelMonitorV2.empty.description')" />
      <EmptyState v-else-if="!isV1Mode && result && !platforms.length" :title="t('channelMonitorV2.empty.title')" :description="t('channelMonitorV2.empty.description')" />
      <section v-else-if="isV1Mode && v1Loaded" class="platform" data-platform="probe">
        <h2><span>{{ t('channelMonitorV2.admin.modeV1') }}</span><span>{{ v1Items.length }}</span></h2>
        <div class="channels monitor-data monitor-sequence">
          <ChannelProbeCard v-for="item in v1Items" :key="item.id" :item="item" />
        </div>
      </section>
      <template v-else-if="!isV1Mode && result && limits">
        <section v-for="[platform, rows] in platforms" :key="platform" :data-platform="platform" class="platform">
          <h2><ProviderIcon :provider="platform" :size="22" />{{ providerLabel(platform) }}<span>{{ rows.length }}</span></h2>
          <div class="channels monitor-data monitor-sequence">
            <ChannelPulseCard
              v-for="row in rows" :key="`${platform}-${row.group_id}-${displayedRange}`" :row="row" :range="displayedRange"
              :rate="row.group_id ? rates.get(row.group_id) : undefined" :thresholds="limits" :starts="starts" :times="times"
              :bucket-seconds="coverage?.bucket_seconds ?? 300" :data-through="coverage?.data_through"
            />
          </div>
        </section>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { list as listChannelMonitorViews, type UserMonitorView } from '@/api/channelMonitor'
import { isChannelMonitorV1Mode } from '@/utils/featureFlags'
import { getMatrix, getSnapshot, type MonitorMatrixResponse, type MonitorMatrixRow, type MonitorRange, type MonitorSnapshot } from '@/api/channelMonitorV2'
import { userGroupsAPI } from '@/api/groups'
import { useAuthStore } from '@/stores/auth'
import ChannelPulseCard from '@/features/channel-monitor-v2/ChannelPulseCard.vue'
import ChannelProbeCard from '@/features/channel-monitor-v2/ChannelProbeCard.vue'
import MonitorViewSwitch from '@/features/channel-monitor-v2/MonitorViewSwitch.vue'
import { alignedMetrics, cardMetrics } from '@/features/channel-monitor-v2/cardMetrics'
import { monitorBucketStarts } from '@/features/channel-monitor-v2/monitorBuckets'
import { formatMonitorMs } from '@/features/channel-monitor-v2/monitorFormat'

const { t, locale } = useI18n()
const isV1Mode = computed(() => isChannelMonitorV1Mode())
const v1Items = shallowRef<UserMonitorView[]>([])
const v1Loaded = ref(false)
const { providerLabel, formatRelativeTime } = useChannelMonitorFormat()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const ranges: MonitorRange[] = ['90m', '12h', '24h', '7d']
const range = computed(() => ranges.find(r => r === route.query.range) ?? '90m')
// Keep labels, buckets and animation keys on the last complete response while switching.
const result = shallowRef<{ range: MonitorRange; snapshot: MonitorSnapshot; matrix: MonitorMatrixResponse }>()
const displayedRange = computed(() => result.value?.range ?? range.value)
const rates = shallowRef(new Map<number, number>())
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
  if (isV1Mode.value) {
    const checkedAt = v1Items.value[0]?.timeline[0]?.checked_at
    return checkedAt ? t('channelMonitorV2.updatedTo', { time: formatRelativeTime(checkedAt) }) : t(v1Loaded.value ? 'channelMonitorV2.empty.title' : 'channelMonitorV2.loadFailed')
  }
  const through = coverage.value?.data_through
  if (!through || through.startsWith('0001')) return t(failed.value ? 'channelMonitorV2.loadFailed' : 'channelMonitorV2.empty.title')
  return t('channelMonitorV2.updatedTo', { time: dateFormat.value.format(Date.parse(through)) })
})
const platforms = computed(() => {
  const groups = new Map<string, MonitorMatrixRow[]>()
  for (const row of result.value?.matrix.items ?? []) {
    const rows = groups.get(row.platform) ?? []
    rows.push(row)
    groups.set(row.platform, rows)
  }
  return [...groups.entries()]
})
const overall = computed(() => {
  const snapshot = result.value?.snapshot
  return snapshot?.trend.length && limits.value ? cardMetrics(snapshot.metrics, limits.value) : null
})
// Keep gaps in the availability trace when a time interval has no traffic.
const points = computed(() => {
  const snapshot = result.value?.snapshot
  if (!snapshot) return []
  const axis = monitorBucketStarts(snapshot.coverage)
  return alignedMetrics(axis, snapshot.trend).flatMap((m, i) => m ? [{
    i, x: 4 + 352 * i / Math.max(1, axis.length - 1), y: 5 + 44 * m.error_rate,
  }] : [])
})
const line = computed(() => points.value.map(({ i, x, y }, j, all) =>
  `${j && all[j - 1].i + 1 === i ? 'L' : 'M'}${x} ${y}`).join(' '))

let pending: AbortController | undefined
let timer: number
let nextRefresh = 0
async function loadRates() {
  try {
    const [groups, custom] = await Promise.all([userGroupsAPI.getAvailable(), userGroupsAPI.getUserGroupRates()])
    rates.value = new Map(groups.map(g => [g.id, custom[g.id] ?? g.rate_multiplier]))
  } catch {
    // Never present a default price as the user's rate when overrides are unavailable.
    rates.value = new Map()
  }
}
async function reload() {
  pending?.abort()
  const controller = new AbortController()
  pending = controller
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
      seconds.value = coverage.value?.bootstrap?.active ? 10 : (result.value?.snapshot.config.refresh_interval_seconds || 300)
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
  void loadRates()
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
  --panel: #fff; --ink: #132239; --muted: #50647c; --line: #dce5ef; --inset: #f3f7fb;
  --accent: #087b87; --wash: #06b6d411; --ok: #04785b; --warn: #a35704; --bad: #c6284a;
  color: var(--ink); font-variant-numeric: tabular-nums; container-type: inline-size;
}
.dark .console {
  --panel: #111e32; --ink: #ecf5ff; --muted: #a0b2c9; --line: #273b54; --inset: #0b1628;
  --accent: #54dfef; --wash: #22d3ee11; --ok: #35e3b0; --warn: #ffbf54; --bad: #ff778a;
}
.console :deep(.healthy) { color: var(--ok); }
.console :deep(.warning) { color: var(--warn); }
.console :deep(.critical) { color: var(--bad); }
.console :deep(.unknown) { color: var(--muted); }
.overview {
  border: 1px solid var(--line); border-radius: 22px; overflow: hidden;
  background: radial-gradient(ellipse at 90% 15%, var(--wash), transparent 70%),
    linear-gradient(110deg, var(--panel) 40%, transparent 90%),
    linear-gradient(var(--wash) 1px, transparent 1px) 0 0 / 28px 28px,
    linear-gradient(90deg,var(--wash) 1px, transparent 1px) 0 0 / 28px 28px, var(--panel);
  box-shadow: 0 6px 26px rgb(15 23 42 / 5%);
}
.overview header { padding: 20px 24px 0; }
.signal, .refresh, .platform :deep(.provider-mark) { display: grid; place-items: center; width: 42px; height: 42px; flex-shrink: 0; border-radius: 13px; }
.signal { background: var(--wash); color: var(--accent); border: 1px solid color-mix(in srgb,var(--accent) 35%,transparent); }
.signal svg { width: 26px; filter: drop-shadow(0 0 5px var(--accent)); }
.refresh { background: var(--panel); border: 1px solid var(--line); color: var(--muted); }
.refresh:hover { color: var(--accent); border-color: currentColor; }
.updated, footer, dt, figcaption { font-size: 12px; color: var(--muted); }
.updated { display: flex; align-items: center; gap: 8px; margin-top: 3px; }
.updated i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; box-shadow: 0 0 8px currentColor; }
.summary { display: flex; align-items: center; gap: 6%; padding: 20px 24px; }
dl { display: flex; flex: 1; justify-content: space-between; gap: 8px; max-width: 660px; }
dd { @apply font-mono font-semibold tracking-tight; font-size: clamp(22px, 3.2cqw, 34px); }
.trend { margin-left: auto; width: 36%; max-width: 520px; }
.trend svg { width: 100%; height: 46px; color: var(--accent); filter: drop-shadow(0 2px 5px color-mix(in srgb,currentColor 40%, transparent)); }
.trend figcaption { margin-bottom: 5px; }
footer { display: flex; gap: 10px 20px; align-items: center; flex-wrap: wrap; border-top: 1px solid var(--line); padding: 10px 24px; background: var(--panel); }
.ranges { --size: 46px; position: relative; display: flex; gap: 4px; }
.ranges::before {
  content: ''; position: absolute; inset: 0 auto 0 0; width: var(--size); border-radius: 9px;
  background: color-mix(in srgb, var(--accent) 13%, transparent); pointer-events: none;
  transform: translateX(calc(var(--selected) * (100% + 4px)));
}
.ranges button { position: relative; width: var(--size); height: 36px; font-weight: 600; border-radius: 9px; }
.ranges button:hover, .ranges button[aria-pressed=true] { color: var(--accent); }
@media (prefers-reduced-motion: no-preference) {
  .ranges::before { transition: transform 240ms cubic-bezier(.2,.75,.25,1); }
  .ranges button { transition: color 160ms; }
  .trend svg { animation: trace-in 300ms ease-out; }
  @keyframes trace-in { from { opacity: .35; clip-path: inset(0 85% 0 0); } to { clip-path: inset(0 -5%); } }
}
.rule { flex: 1; line-height: 1.7; }
.timer { margin-left: auto; }
.platform { --brand: var(--accent); margin-top: 26px; }
.platform[data-platform=openai] { --brand: var(--ok); }
.platform[data-platform=anthropic] { --brand: #b44e21; }
.dark .platform[data-platform=anthropic] { --brand: #ffae83; }
.platform h2 { display: flex; align-items: center; gap: 10px; margin: 0 0 12px 4px; font-weight: 700; font-size: 18px; }
.platform h2 :deep(svg) { color: var(--brand); }
.platform h2 span { border-radius: 9px; color: var(--muted); font: 600 12px monospace; padding: 3px 8px; background: var(--inset); border: 1px solid var(--line); }
.platform :deep(.provider-mark) { color: var(--brand); background: color-mix(in srgb, var(--brand) 12%, transparent); }
.channels { display: grid; gap: 16px; grid-template-columns: repeat(4,minmax(0,1fr)); }
@container (max-width: 1360px) { .channels { grid-template-columns: repeat(3,minmax(0,1fr)); } }
@container (max-width: 1010px) { .channels { grid-template-columns: repeat(2,minmax(0,1fr)); } }
@container (max-width: 730px) {
  .rule { order: 1; flex-basis: 100%; }
  .summary { flex-wrap: wrap; padding: 16px; }
  .overview header { padding: 16px 16px 0; }
  .trend { width: 100%; max-width: none; margin-top: 10px; }
  .trend svg { height: 34px; }
  footer { padding: 8px 12px 12px; gap: 6px; }
  .ranges { --size: 40px; }
  .ranges button { height: 44px; }
  dl { flex-basis: 100%; }
}
@container (max-width: 670px) { .channels { grid-template-columns: minmax(0,1fr); } }
</style>
