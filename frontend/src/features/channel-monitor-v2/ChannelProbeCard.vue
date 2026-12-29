<template>
  <ChannelHealthCard
    :platform="item.provider" :name="item.name"
    :detail="rate != null ? t('channelMonitorV2.cards.rate', { rate }) : t('channelMonitorV2.cards.rateUnavailable')"
    :badge="groupName || item.group_name" :status="item.stale ? 'unknown' : probeState(item.primary_status, item.primary_latency_ms)"
    :status-label="item.stale ? t('channelMonitorV2.cards.expired') : statusLabel(effectiveProbeStatus(item.primary_status, item.primary_latency_ms))"
    :readings="readings" :history="history"
    :history-label="history.length ? t('channelMonitorV2.cards.checks', { count: history.length }) : t('channelMonitorV2.cards.noProbeHistory')"
    :history-end="history.length ? history[history.length - 1].time : ''"
  >
    <MonitorQuotaView v-if="!item.stale && item.latest_quota && isChannelMonitorQuotaVisible()" :snapshot="item.latest_quota" class="mx-6 mb-4" />
  </ChannelHealthCard>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorView } from '@/api/channelMonitor'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import MonitorQuotaView from '@/components/common/MonitorQuotaView.vue'
import { isChannelMonitorQuotaVisible } from '@/utils/featureFlags'
import ChannelHealthCard from './ChannelHealthCard.vue'
import { availabilityState, effectiveProbeStatus, probeState } from './cardMetrics'
import { formatMonitorMs } from './monitorFormat'

const props = defineProps<{ item: UserMonitorView; groupName?: string; rate?: number }>()
const { t, locale } = useI18n()
const { statusLabel } = useChannelMonitorFormat()
function latency(value: number | null) {
  return value == null ? '—' : formatMonitorMs(value)
}
const readings = computed(() => {
  const item = props.item
  const hasAvailability = item.has_availability_7d ?? !!item.primary_status
  return [
    { label: t('monitorCommon.endpointPing'), value: item.stale ? '—' : latency(item.primary_ping_latency_ms) },
    {
      label: `${t('channelMonitorV2.cards.availability')} · 7d`,
      value: hasAvailability ? `${item.availability_7d.toFixed(1)}%` : '—',
      state: hasAvailability ? availabilityState(item.availability_7d) : 'unknown',
    },
    { label: t('monitorCommon.dialogLatency'), value: item.stale ? '—' : latency(item.primary_latency_ms) },
  ]
})
const history = computed(() => {
  const clock = new Intl.DateTimeFormat(locale.value, { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
  const formatter = new Intl.DateTimeFormat(locale.value, {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23',
  })
  return [...props.item.timeline].reverse().map(point => ({
    start: point.checked_at,
    tick: Number.isFinite(Date.parse(point.checked_at)) ? clock.format(Date.parse(point.checked_at)) : '—',
    time: Number.isFinite(Date.parse(point.checked_at)) ? formatter.format(Date.parse(point.checked_at)) : '—',
    status: probeState(point.status, point.latency_ms),
    label: statusLabel(effectiveProbeStatus(point.status, point.latency_ms)),
    details: [
      `${t('monitorCommon.endpointPing')} ${latency(point.ping_latency_ms)}`,
      `${t('monitorCommon.dialogLatency')} ${latency(point.latency_ms)}`,
    ],
  }))
})
</script>
