<template>
  <ChannelHealthCard
    :platform="row.platform" :name="row.group_name || groupFallback" :status="stale ? 'unknown' : summary.status"
    :status-label="stale ? t('channelMonitorV2.cards.expired') : hasTraffic && summary.status === 'unknown' ? t('channelMonitorV2.cards.insufficient') : undefined"
    :badge="rate != null ? t('channelMonitorV2.cards.rate', { rate }) : t('channelMonitorV2.cards.rateUnavailable')"
    :readings="readings" :history="history"
    :history-label="t('channelMonitorV2.cards.records', { count: starts.length })" :history-end="range"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MonitorMatrixRow, MonitorRange } from '@/api/channelMonitorV2'
import ChannelHealthCard from './ChannelHealthCard.vue'
import { alignedBuckets, cardMetrics } from './cardMetrics'

const props = defineProps<{
  row: MonitorMatrixRow
  range: MonitorRange
  starts: string[]
  times: string[]
  stale?: boolean
  rate?: number
  bucketSeconds?: number
  dataThrough?: string
}>()
const { t, locale } = useI18n()
const groupFallback = computed(() => props.row.group_id ? `#${props.row.group_id}` : t('channelMonitorV2.cards.ungrouped'))
// The matrix includes configured groups even when no buckets were returned.
const hasTraffic = computed(() => props.row.buckets.length > 0 && props.row.metrics.has_requests !== false)
const summary = computed(() => hasTraffic.value && !props.stale ? cardMetrics(props.row.metrics, props.row.health) : {
  status: 'unknown', availabilityState: 'unknown', latencyState: 'unknown',
  cache: '—', availability: '—', latency: '—',
})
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
  if (startMs <= dataThroughMs.value && startMs + bucketMs.value > dataThroughMs.value) {
    return t('channelMonitorV2.updatedTo', { time: updatedFormatter.value.format(dataThroughMs.value) })
  }
  return rangeLabel
}
const readings = computed(() => [
  { label: t('channelMonitorV2.cards.cache'), value: summary.value.cache },
  { label: t('channelMonitorV2.metrics.successRate'), value: summary.value.availability, state: summary.value.availabilityState },
  { label: t('channelMonitorV2.metrics.ttftP50'), value: summary.value.latency, state: summary.value.latencyState },
])
const history = computed(() => {
  const aligned = alignedBuckets(props.starts, props.row.buckets)
  return aligned.map((bucket, i) => {
    const start = props.starts[i]
    const time = slotTimeLabel(start, props.times[i])
    if (!bucket) return { start, time, status: 'unknown' }
    const values = cardMetrics(bucket.metrics, bucket.health)
    return { start, time, status: values.status, label: values.status === 'unknown' ? t('channelMonitorV2.cards.insufficient') : undefined, details: [
      t('channelMonitorV2.metrics.successRate') + ' ' + values.availability,
      t('channelMonitorV2.metrics.cacheRate') + ' ' + values.cache,
      t('channelMonitorV2.metrics.ttftP50') + ' ' + values.latency,
    ] }
  })
})
</script>
