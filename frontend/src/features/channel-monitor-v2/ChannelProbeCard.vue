<template>
  <article class="channel" :data-status="state">
    <header class="flex items-start gap-3">
      <span class="provider-mark"><ProviderIcon :provider="item.provider" :size="21" /></span>
      <div class="min-w-0 flex-1">
        <h3 class="break-words text-base font-bold leading-snug">{{ item.name }}</h3>
        <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
          <span class="provider-name">{{ providerLabel(item.provider) }}</span>
          <span class="text-gray-500">{{ formatMonitorModel(item.primary_model) }}</span>
          <span v-if="item.group_name" class="rate">{{ item.group_name }}</span>
        </div>
      </div>
      <span class="status" :class="state"><i />{{ statusLabel(item.primary_status) }}</span>
    </header>
    <dl class="readings">
      <div><dt>{{ t('monitorCommon.dialogLatency') }}</dt><dd>{{ formatLatency(item.primary_latency_ms) }}</dd></div>
      <div><dt>{{ t('monitorCommon.endpointPing') }}</dt><dd>{{ formatLatency(item.primary_ping_latency_ms) }}</dd></div>
      <div><dt>{{ t('channelMonitorV2.cards.availability') }} · 7d</dt><dd :class="item.availability_7d > 0 ? 'healthy' : 'unknown'">{{ item.primary_status ? formatPercent(item.availability_7d) : '—' }}</dd></div>
    </dl>
    <div class="history">
      <div class="flex items-center justify-between text-xs">
        <span>{{ t('channelMonitorV2.cards.probeHistory', { count: timeline.length }) }}</span>
        <span>{{ timeline.length ? formatRelativeTime(timeline[timeline.length - 1].checked_at) : '—' }}</span>
      </div>
      <div class="track mt-2" role="img" :aria-label="t('channelMonitorV2.cards.probeHistory', { count: timeline.length })">
        <span v-for="(point, index) in timeline" :key="point.checked_at + index" class="probe-point" :class="statusClass(point.status)" :title="formatRelativeTime(point.checked_at)" />
        <span v-if="!timeline.length" class="probe-empty">{{ t('channelMonitorV2.cards.noProbeHistory') }}</span>
      </div>
      <div class="mt-1 flex justify-between text-xs"><span>{{ t('channelMonitorV2.cards.past') }}</span><span>{{ t('channelMonitorV2.cards.now') }}</span></div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorView } from '@/api/channelMonitor'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'

const props = defineProps<{ item: UserMonitorView }>()
const { t } = useI18n()
const { providerLabel, statusLabel, formatLatency, formatMonitorModel, formatPercent, formatRelativeTime } = useChannelMonitorFormat()
const timeline = computed(() => [...props.item.timeline].reverse())
function statusClass(status: string) {
  if (status === 'operational') return 'healthy'
  if (status === 'degraded') return 'warning'
  if (status === 'failed' || status === 'error') return 'critical'
  return 'unknown'
}
const state = computed(() => statusClass(props.item.primary_status))
</script>

<style scoped>
.channel { display:flex; flex-direction:column; padding:18px; gap:18px; min-width:0; border-radius:20px; border:1px solid var(--line); background:var(--panel); box-shadow:0 5px 18px rgb(15 23 42 / 4%); transition:border-color .2s,box-shadow .2s; }
.channel:hover,.channel:focus-within { border-color:var(--accent); box-shadow:0 6px 22px var(--wash); }
.provider-name { color:var(--brand); font-weight:600; }
.rate { border-radius:5px; padding:2px 6px; color:var(--muted); background:var(--inset); }
.status { display:inline-flex; align-items:center; gap:6px; padding:4px 8px; font-size:12px; font-weight:600; background:color-mix(in srgb,currentColor 10%,transparent); border-radius:20px; white-space:nowrap; }
.status i { width:6px; height:6px; border-radius:50%; background:currentColor; box-shadow:0 0 8px currentColor; }
.readings { margin-top:auto; display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); padding:14px 0; background:var(--inset); border-radius:13px; }
.readings div { padding:0 4px; text-align:center; }
.readings div+div { border-left:1px solid var(--line); }
dt,.history { font-size:12px; color:var(--muted); }
dd { font-family:ui-monospace,SFMono-Regular,Menlo,monospace; font-size:clamp(17px,2vw,21px); font-weight:600; margin-top:5px; }
.track { display:flex; align-items:center; gap:3px; min-height:24px; }
.probe-point { flex:1; min-width:0; height:13px; border-radius:3px; background:currentColor; }
.probe-empty { font-size:12px; color:var(--muted); }
@media (max-width:410px) { .channel { padding:14px; } dd { font-size:16px; } }
@media (prefers-reduced-motion:reduce) { .channel { transition:none; } }
</style>
