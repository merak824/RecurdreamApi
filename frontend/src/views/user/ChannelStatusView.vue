<template>
  <AppLayout>
    <div v-if="failed && !ready" role="alert" class="card flex items-center gap-4 p-6">
      {{ $t('channelMonitorV2.loadFailed') }}
      <button type="button" class="btn btn-secondary" @click="loadSettings">{{ $t('common.refresh') }}</button>
    </div>
    <ChannelStatusSkeleton v-else-if="!ready" />
    <ChannelStatusCardsView v-else-if="isV1 || cards" :key="isV1 ? 'probe' : 'matrix'" />
    <ChannelStatusV2View v-else />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { isChannelMonitorV1Mode } from '@/utils/featureFlags'
import { useAppStore } from '@/stores/app'
import ChannelStatusCardsView from './ChannelStatusCardsView.vue'
import ChannelStatusSkeleton from './ChannelStatusSkeleton.vue'

const ChannelStatusV2View = defineAsyncComponent({
  loader: () => import('./ChannelStatusV2View.vue'),
  loadingComponent: ChannelStatusSkeleton,
  delay: 0,
})
defineProps<{ cards?: boolean }>()
const appStore = useAppStore()
const ready = computed(() => appStore.publicSettingsLoaded)
const failed = ref(false)
const isV1 = computed(() => isChannelMonitorV1Mode())

// Revalidate a cached mode in the background. A cold start can use injected settings.
async function loadSettings() {
  failed.value = false
  await appStore.fetchPublicSettings(ready.value)
  failed.value = !ready.value
}
onMounted(loadSettings)
</script>
