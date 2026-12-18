<template>
  <article class="channel" :data-status="summary.status">
    <header class="flex items-start gap-3">
      <span class="provider-mark"><ProviderIcon :provider="row.platform" :size="21" /></span>
      <div class="min-w-0 flex-1">
        <h3 class="break-words text-base font-bold leading-snug">{{ row.group_name || groupFallback }}</h3>
        <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
          <span class="provider-name">{{ providerLabel(row.platform) }}</span>
          <span v-if="rate != null" class="rate">{{ t('channelMonitorV2.cards.rate', { rate }) }}</span>
        </div>
      </div>
      <span class="status" :class="summary.status"><i />{{ t(`channelMonitorV2.cards.status.${summary.status}`) }}</span>
    </header>
    <dl class="readings">
      <div><dt>{{ t('channelMonitorV2.cards.cache') }}</dt><dd>{{ summary.cache }}</dd></div>
      <div><dt>{{ t('channelMonitorV2.cards.availability') }}</dt><dd :class="summary.availabilityState">{{ summary.availability }}</dd></div>
      <div><dt>{{ t('channelMonitorV2.metrics.ttftAvg') }}</dt><dd :class="summary.latencyState">{{ summary.latency }}</dd></div>
    </dl>
    <div class="history" @mouseleave="active = null" @focusout="active = null" @keydown.esc="active = null">
      <div class="flex items-center justify-between text-xs">
        <span>{{ t('channelMonitorV2.cards.records', { count: slots.length }) }}</span>
        <span class="font-mono uppercase tracking-widest">{{ range }}</span>
      </div>
      <div class="track" role="group" :aria-label="t('channelMonitorV2.matrix.title')">
        <button
          v-for="(slot, index) in slots" :key="slot.start" type="button" :class="slot.status"
          :aria-label="slot.title" :tabindex="index === (active ?? slots.length - 1) ? 0 : -1"
          @mouseenter="active = index" @focus="active = index" @click="active = index"
          @keydown.left.prevent="move($event, -1)" @keydown.right.prevent="move($event, 1)"
        />
      </div>
      <div v-if="selected" class="readout" role="tooltip">
        <div class="flex justify-between font-semibold"><span>{{ selected.time }}</span><span :class="selected.status">{{ t(`channelMonitorV2.cards.status.${selected.status}`) }}</span></div>
        <div v-if="selected.values" class="mt-1 flex flex-wrap gap-x-3">
          <span>{{ t('channelMonitorV2.cards.availability') }} {{ selected.values.availability }}</span>
          <span>{{ t('channelMonitorV2.metrics.cacheRate') }} {{ selected.values.cache }}</span>
          <span>{{ t('channelMonitorV2.metrics.ttft') }} {{ selected.values.latency }}</span>
        </div>
      </div>
      <div class="flex justify-between text-xs"><span>{{ t('channelMonitorV2.cards.past') }}</span><span>{{ t('channelMonitorV2.cards.now') }}</span></div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MonitorMatrixRow, MonitorRange } from '@/api/channelMonitorV2'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { alignedMetrics, cardMetrics, type CardThresholds } from './cardMetrics'

const props = defineProps<{
  row: MonitorMatrixRow
  range: MonitorRange
  starts: string[]
  times: string[]
  thresholds: CardThresholds
  rate?: number
  bucketSeconds?: number
  dataThrough?: string
}>()
const { t, locale } = useI18n()
const { providerLabel } = useChannelMonitorFormat()
const groupFallback = computed(() => props.row.group_id ? `#${props.row.group_id}` : t('channelMonitorV2.cards.ungrouped'))
// The matrix includes configured groups even when no buckets were returned.
const summary = computed(() => props.row.buckets.length ? cardMetrics(props.row.metrics, props.thresholds) : {
  status: 'unknown', availabilityState: 'unknown', latencyState: 'unknown',
  cache: '—', availability: '—', latency: '—',
})
const active = ref<number | null>(null)
const bucketMs = computed(() => Math.max(60, props.bucketSeconds || 300) * 1000)
const dataThroughMs = computed(() => Date.parse(props.dataThrough || ''))
const updatedFormatter = computed(() => new Intl.DateTimeFormat(locale.value, {
  month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
}))
// A bucket whose end is still past data_through is the rolling in-progress bucket:
// show when it was last refreshed instead of a finalized range until it closes.
function slotTimeLabel(start: string, rangeLabel: string): string {
  if (!rangeLabel) return ''
  const startMs = Date.parse(start)
  if (Number.isFinite(dataThroughMs.value) && Number.isFinite(startMs) && startMs + bucketMs.value > dataThroughMs.value) {
    return t('channelMonitorV2.updatedTo', { time: updatedFormatter.value.format(dataThroughMs.value) })
  }
  return rangeLabel
}
// Fixed slot count: latest bucket with data sits at the right edge; missing
// slots (future / not-yet-aggregated / no traffic) are padded on the left so
// the total number of cells never shrinks.
const slots = computed(() => {
  const raw = alignedMetrics(props.starts, props.row.buckets).map((metrics, i) => {
    if (!metrics) return { metrics: null, start: props.starts[i], time: slotTimeLabel(props.starts[i], props.times[i]) }
    const values = cardMetrics(metrics, props.thresholds)
    const time = slotTimeLabel(props.starts[i], props.times[i])
    const title = [time, t(`channelMonitorV2.cards.status.${values.status}`),
      `${t('channelMonitorV2.cards.availability')} ${values.availability}`,
      `${t('channelMonitorV2.metrics.cacheRate')} ${values.cache}`,
      `${t('channelMonitorV2.metrics.ttftAvg')} ${values.latency}`,
    ].join(' · ')
    return { metrics, start: props.starts[i], time, status: values.status, title, values }
  })
  let lastWithData = -1
  for (let i = raw.length - 1; i >= 0; i -= 1) {
    if (raw[i].metrics) { lastWithData = i; break }
  }
  if (lastWithData < 0) {
    return raw.map(slot => ({
      start: slot.start,
      time: slot.time,
      status: 'unknown',
      title: slot.time ? `${slot.time} · ${t('channelMonitorV2.cards.status.unknown')}` : t('channelMonitorV2.cards.status.unknown'),
      values: null,
    }))
  }
  const pad = raw.length - 1 - lastWithData
  const padding = Array.from({ length: pad }, (_, i) => ({
    start: `pad-${i}`,
    time: '',
    status: 'unknown',
    title: t('channelMonitorV2.cards.status.unknown'),
    values: null,
  }))
  const kept = raw.slice(0, lastWithData + 1).map((slot) => {
    if (slot.metrics) return slot
    const label = slot.time
    return {
      start: slot.start,
      time: label,
      status: 'unknown',
      title: label ? `${label} · ${t('channelMonitorV2.cards.status.unknown')}` : t('channelMonitorV2.cards.status.unknown'),
      values: null,
    }
  })
  return [...padding, ...kept]
})
const selected = computed(() => active.value == null ? null : slots.value[active.value])
function move(event: KeyboardEvent, direction: number) {
  const button = event.currentTarget as HTMLButtonElement
  const next = direction > 0 ? button.nextElementSibling : button.previousElementSibling
  if (next instanceof HTMLButtonElement) next.focus()
}
</script>

<style scoped>
.channel {
  display: flex; flex-direction: column; padding: 18px; gap: 18px; min-width: 0;
  border-radius: 20px; border: 1px solid var(--line); background: var(--panel);
  box-shadow: 0 5px 18px rgb(15 23 42 / 4%); transition: border-color .2s, box-shadow .2s;
}
.channel:hover, .channel:focus-within { border-color: var(--accent); box-shadow: 0 6px 22px var(--wash); }
.provider-name { color: var(--brand); font-weight: 600; }
.rate { border-radius: 5px; padding: 2px 6px; color: var(--muted); background: var(--inset); font-variant-numeric: tabular-nums; }
.status { display: inline-flex; align-items: center; gap: 6px; padding: 4px 8px; font-size: 12px; font-weight: 600; background: color-mix(in srgb, currentColor 10%, transparent); border-radius: 20px; }
.status i { width: 6px; height: 6px; border-radius: 50%; background: currentColor; box-shadow: 0 0 8px currentColor; }
.readings { margin-top: auto; display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); padding: 14px 0; background: var(--inset); border-radius: 13px; }
.readings div { padding: 0 4px; text-align: center; }
.readings div + div { border-left: 1px solid var(--line); }
dt, .history { font-size: 12px; color: var(--muted); }
dd { @apply font-mono text-xl font-semibold tracking-tight; margin-top: 5px; }
.track { display: flex; gap: 3px; }
.track button { flex: 1; min-width: 0; height: 38px; display: flex; align-items: center; }
.track button::before { content: ''; width: 100%; height: 17px; background: currentColor; border-radius: 3px; transition: height .15s; }
.track button.unknown::before { background: var(--line); }
.track button:hover::before, .track button:focus-visible::before { height: 25px; box-shadow: 0 0 9px color-mix(in srgb, currentColor 35%, transparent); }
.history { position: relative; }
.readout { position: absolute; bottom: calc(100% - 12px); left: 0; right: 0; background: var(--panel); border: 1px solid var(--line); border-radius: 12px; box-shadow: 0 4px 18px #02061725; padding: 10px 12px; pointer-events: none; color: var(--ink); }
@media (max-width: 410px) { .channel { padding: 14px; } dd { font-size: 17px; } }
@media (prefers-reduced-motion: reduce) { .channel, .track button::before { transition: none; } }
</style>
