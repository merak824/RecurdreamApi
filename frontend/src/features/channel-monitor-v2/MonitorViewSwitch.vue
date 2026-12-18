<template>
  <nav class="view-switch" :aria-label="t('channelMonitorV2.cards.view')">
    <RouterLink
      v-for="view in views" :key="view.path" :to="{ path: view.path, query: { range } }"
      :view-transition="allowMotion && view.path !== $route.path"
    >
      <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
        <path v-if="view.key === 'cards'" d="M2 2h4.5v4.5H2zM9.5 2H14v4.5H9.5zM2 9.5h4.5V14H2zM9.5 9.5H14V14H9.5z" />
        <path v-else d="M2 2v12h12M5 11V7m4 4V3m4 8V5" />
      </svg>
      {{ t(`channelMonitorV2.cards.${view.key}`) }}
    </RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import type { MonitorRange } from '@/api/channelMonitorV2'

defineProps<{ range: MonitorRange }>()
const { t } = useI18n()
const allowMotion = useMediaQuery('(prefers-reduced-motion: no-preference)')
const views = [{ key: 'cards', path: '/monitor/cards' }, { key: 'details', path: '/monitor' }]
</script>

<style scoped>
.view-switch { @apply inline-flex rounded-xl bg-slate-100 p-1 text-xs font-semibold text-slate-600 dark:bg-slate-950/50 dark:text-slate-400; }
a { @apply inline-flex items-center gap-1.5 whitespace-nowrap rounded-lg px-3 py-2.5 hover:text-teal-700 dark:hover:text-teal-300; }
a.router-link-exact-active { @apply bg-white text-teal-700 shadow-sm dark:bg-teal-400/15 dark:text-teal-200; }
svg { width: 15px; height: 15px; }
@media (prefers-reduced-motion: no-preference) {
  a { transition: color 160ms, background-color 160ms, transform 160ms; }
  a:active { transform: scale(.97); }
}
</style>
