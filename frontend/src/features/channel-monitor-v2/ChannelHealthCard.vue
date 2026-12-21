<template>
  <article class="channel" :data-status="status">
    <header class="identity">
      <span class="provider-mark"><ProviderIcon :provider="platform" :size="25" /></span>
      <div class="min-w-0 flex-1">
        <h3 class="font-semibold leading-snug">{{ name }}</h3>
        <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
          <span class="provider-name">{{ providerLabel(platform) }}</span>
          <span v-if="detail" class="detail tabular-nums">{{ detail }}</span>
          <span v-if="badge" class="rate break-all">{{ badge }}</span>
        </div>
      </div>
      <span class="status" :class="status"><i />{{ statusLabel || stateLabel(status) }}</span>
    </header>
    <dl class="readings">
      <div v-for="reading in measurements" :key="reading.label">
        <dt>{{ reading.label }}</dt>
        <dd :class="reading.state">{{ reading.number }}<small>{{ reading.unit }}</small></dd>
      </div>
    </dl>
    <slot />
    <div class="history" :class="{ empty: !history.length }" @mouseleave="active = null" @focusout="active = null" @keydown.esc="active = null">
      <div class="flex items-center justify-between text-xs">
        <span>{{ historyLabel }}</span>
        <span class="history-end">{{ historyEnd }}</span>
      </div>
      <div v-if="history.length" class="track" :class="{ dense: history.length > 48 }" role="group" :aria-label="historyLabel">
        <button
          v-for="(slot, index) in history" :key="slot.start" type="button" :class="slot.status"
          :aria-label="pointLabel(slot)" :tabindex="index === (active ?? history.length - 1) ? 0 : -1"
          @mouseenter="active = index" @focus="active = index" @click="active = index"
          @keydown.left.prevent="move($event, -1)" @keydown.right.prevent="move($event, 1)"
        />
      </div>
      <div v-if="selected" class="readout" role="tooltip">
        <div class="flex justify-between font-semibold"><span>{{ selected.time }}</span><span :class="selected.status">{{ selected.label || stateLabel(selected.status) }}</span></div>
        <div v-if="selected.details" class="mt-1 flex flex-wrap gap-x-3">
          <span v-for="detail in selected.details" :key="detail">{{ detail }}</span>
        </div>
      </div>
      <div v-if="history.length > 1" class="axis">
        <span>{{ history[0].tick || t('channelMonitorV2.cards.past') }}</span>
        <span v-if="history.length > 3 && history.length % 2 === 1 && history[0].tick">{{ history[Math.floor(history.length / 2)].tick }}</span>
        <span>{{ history[history.length - 1].tick || t('channelMonitorV2.cards.now') }}</span>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'

interface HistoryPoint {
  start: string
  tick?: string
  time: string
  status: string
  label?: string
  details?: string[]
}

const props = defineProps<{
  platform: string
  name: string
  detail?: string
  badge?: string
  status: string
  statusLabel?: string
  readings: { label: string; value: string; state?: string }[]
  historyLabel: string
  historyEnd: string
  history: HistoryPoint[]
}>()
const { t } = useI18n()
const { providerLabel } = useChannelMonitorFormat()
const stateLabel = (status: string) => t(`channelMonitorV2.cards.status.${status}`)
function pointLabel(slot: HistoryPoint) {
  return [slot.time, slot.label || stateLabel(slot.status), ...(slot.details ?? [])].filter(Boolean).join(' · ')
}
const measurements = computed(() => props.readings.map(reading => {
  const unit = reading.value.match(/(ms|s|%)$/)?.[0] ?? ''
  return { ...reading, unit, number: reading.value.slice(0, reading.value.length - unit.length) }
}))
const active = ref<number | null>(null)
const selected = computed(() => active.value == null ? null : props.history[active.value])
function move(event: KeyboardEvent, direction: number) {
  const button = event.currentTarget as HTMLButtonElement
  const next = direction > 0 ? button.nextElementSibling : button.previousElementSibling
  if (next instanceof HTMLButtonElement) next.focus()
}
</script>

<style scoped>
.channel {
  display: flex; flex-direction: column; min-width: 0; container-type: inline-size;
  background: var(--panel); border: 1px solid var(--line); border-radius: 18px;
  box-shadow: 0 3px 10px rgb(20 34 56 / 3%);
}
.identity { display: flex; gap: 14px; align-items: center; padding: 24px 26px 0; }
.provider-mark { display: grid; place-items: center; flex: none; width: 48px; height: 48px; border-radius: 14px; color: var(--ink); background: var(--inset); border: 1px solid var(--line); }
h3 { font-size: clamp(17px, 2.1cqw, 21px); overflow-wrap: anywhere; text-wrap: balance; }
.provider-name, .detail, .rate, dt, .history { color: var(--muted); }
.rate { border-radius: 5px; padding: 2px 6px; background: var(--inset); }
.status { display: flex; align-items: center; gap: 7px; background: color-mix(in srgb, currentColor 10%, transparent); padding: 6px 12px; border-radius: 24px; font-size: 13px; font-weight: 600; }
.status i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
.readings { margin: auto 26px 0; display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); padding: 28px 0; }
.readings div { display: grid; grid-row: span 2; grid-template-rows: subgrid; padding: 0 4px; text-align: center; }
.readings div + div { border-left: 1px solid var(--line); }
dt { align-self: center; font-size: 13px; text-wrap: balance; }
dd { font-size: clamp(24px, 4cqw, 36px); font-weight: 650; line-height: 1.2; letter-spacing: -.04em; margin-top: 6px; }
small { font-size: .57em; font-weight: 500; letter-spacing: 0; margin-left: 3px; }
.history { position: relative; margin: 0 26px; border-top: 1px solid var(--line); padding: 20px 0 22px; font-size: 12px; }
.history > div:first-child { font-size: 13px; }
.history.empty { min-height: 133px; }
.history.empty::after {
  content: ''; display: block; height: 20px; margin-top: 16px; border-radius: 4px;
  background: repeating-linear-gradient(-45deg, var(--inset) 0 6px, transparent 6px 10px);
}
.track { --bar-height: 24px; display: flex; gap: min(5px, .8%); margin: 4px 0; }
.track.dense { gap: min(3px, .45%); }
.track button { flex: 1; min-width: 0; height: 44px; display: flex; align-items: flex-end; padding-bottom: calc((44px - var(--bar-height)) / 2); }
.track button::before { content: ''; width: 100%; height: var(--bar-height); background: currentColor; border-radius: 4px; }
.track button.healthy::before { background: #17b581; }
.dark .track button.healthy::before { background: #32cb99; }
.track button.warning::before { height: calc(var(--bar-height) * .75); }
.track button.critical::before { height: calc(var(--bar-height) * .5); }
.track button.unknown::before { background: var(--line); }
.track button:hover::before, .track button:focus-visible::before { outline: 2px solid currentColor; outline-offset: 1px; }
.axis { display: flex; justify-content: space-between; font-variant-numeric: tabular-nums; }
.readout {
  position: absolute; bottom: calc(100% - 34px); left: 50%; transform: translateX(-50%); width: min(100%, 360px);
  background: var(--panel); border: 1px solid var(--line); border-radius: 12px;
  box-shadow: 0 5px 20px #02061725; padding: 12px 14px; pointer-events: none; color: var(--ink);
}
@container (max-width: 540px) {
  .identity { padding: 18px 18px 0; gap: 10px; align-items: flex-start; }
  .provider-mark { width: 38px; height: 38px; border-radius: 11px; }
  .status { padding: 5px 9px; font-size: 12px; }
  .readings { margin-inline: 14px; padding: 22px 0; }
  .history { margin-inline: 18px; padding: 16px 0; }
  .history.empty { min-height: 121px; }
  .track { --bar-height: 19px; }
  .track.dense button::before { border-radius: 2px; }
  dt, .history > div:first-child { font-size: 12px; }
}
@container (max-width: 365px) {
  .identity { display: grid; grid-template-columns: 1fr auto; align-items: center; }
  .identity > div { grid-column: 1 / -1; grid-row: 2; }
  .status { justify-self: end; }
  h3 { font-size: 16px; }
  dd { font-size: clamp(17px, 6.3cqw, 22px); }
  .readings { margin-inline: 8px; }
}
@media (prefers-reduced-motion: no-preference) { .track button::before { transition: height .15s; } }
</style>
