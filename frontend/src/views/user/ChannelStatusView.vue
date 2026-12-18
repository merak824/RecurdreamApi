<template>
  <ChannelStatusCardsView v-if="modeReady && isV1" />
  <ChannelStatusCardsView v-else-if="modeReady && cards" />
  <ChannelStatusV2View v-else-if="modeReady" />
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, ref } from 'vue'
import { isChannelMonitorV1Mode } from '@/utils/featureFlags'
import { useAppStore } from '@/stores/app'
import ChannelStatusV2View from './ChannelStatusV2View.vue'

defineProps<{ cards?: boolean }>()
const appStore = useAppStore()
const modeReady = ref(false)
onMounted(async () => {
  try {
    await appStore.fetchPublicSettings(true)
  } finally {
    modeReady.value = true
  }
})
const ChannelStatusCardsView = defineAsyncComponent(() => import('./ChannelStatusCardsView.vue'))
const isV1 = computed(() => isChannelMonitorV1Mode())
</script>
