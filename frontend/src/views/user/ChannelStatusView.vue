<template>
  <ChannelStatusV1View v-if="isV1" />
  <ChannelStatusCardsView v-else-if="cards" />
  <ChannelStatusV2View v-else />
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent } from 'vue'
import { isChannelMonitorV1Mode } from '@/utils/featureFlags'
import ChannelStatusV1View from './ChannelStatusV1View.vue'
import ChannelStatusV2View from './ChannelStatusV2View.vue'

defineProps<{ cards?: boolean }>()
const ChannelStatusCardsView = defineAsyncComponent(() => import('./ChannelStatusCardsView.vue'))
const isV1 = computed(() => isChannelMonitorV1Mode())
</script>
