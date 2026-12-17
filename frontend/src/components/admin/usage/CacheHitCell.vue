<template>
  <span v-if="!hit" class="text-gray-400">—</span>
  <span
    v-else
    class="inline-flex items-center gap-1 whitespace-nowrap text-left align-middle"
    :class="cacheThemes[hit.tier].text"
    data-testid="cache-tier-badge"
  >
    <button
      v-if="hit.rate > 0"
      type="button"
      class="cursor-help rounded-md focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2"
      :aria-expanded="expanded"
      :aria-label="`${t('usage.cacheHitRate')} ${hit.percent}, ${t('usage.cacheTierLabel', { tier: t(`usage.cacheTier.${hit.tier}`) })}`"
      data-testid="cache-flame-trigger"
      @mouseenter="emit('show', $event)"
      @mouseleave="emit('hide')"
      @focus="emit('show', $event)"
      @blur="emit('hide')"
      @keydown.esc="emit('hide')"
    >
      <CacheFlame :rate="hit.rate" />
    </button>
    <CacheFlame v-else :rate="0" />
    <span class="flex flex-col" data-testid="cache-hit-rate">
      <span class="text-sm font-bold leading-5 tabular-nums" data-testid="cache-hit-percent">{{ hit.percent }}</span>
      <span class="text-xs font-medium leading-4">{{ t(`usage.cacheTier.${hit.tier}`) }}</span>
    </span>
  </span>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import CacheFlame from './CacheFlame.vue'
import { cacheThemes, type CacheTier } from './cacheTier'

defineProps<{
  hit: { rate: number; percent: string; tier: CacheTier } | null
  expanded: boolean
}>()
const emit = defineEmits<{
  show: [event: MouseEvent | FocusEvent]
  hide: []
}>()
const { t } = useI18n()
</script>
