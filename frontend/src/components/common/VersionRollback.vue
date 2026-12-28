<template>
  <section class="history border-t border-gray-200 dark:border-dark-700" @keydown.esc="escape">
    <button
      type="button"
      class="flex min-h-14 w-full items-center gap-2 px-5 text-sm font-semibold hover:bg-gray-50 dark:hover:bg-dark-700/40"
      :aria-expanded="open"
      :aria-controls="listId"
      :disabled="busy"
      @click="toggle"
    >
      <Icon name="clock" size="sm" :stroke-width="2" aria-hidden="true" />
      {{ t('version.rollback') }}
      <span class="ml-auto min-w-0 text-right text-xs font-normal">
        <span v-if="!open && (local || (!loaded && hasBackup))" class="text-primary-700 dark:text-primary-300">
          {{ t('version.backupHint') }}
        </span>
        <span v-else-if="loaded && !loading && choices.length" class="text-gray-600 dark:text-dark-300">
          {{ t('version.historyCount', { count: choices.length }) }}
        </span>
      </span>
      <Icon name="chevronDown" size="sm" aria-hidden="true"
        class="shrink-0 motion-safe:transition-transform" :class="{ 'rotate-180': open }" />
    </button>
    <div v-show="open" :id="listId" class="space-y-2 px-4 pb-4 text-xs leading-5">
      <div v-if="selected" class="space-y-3 rounded-xl border border-amber-300 bg-amber-50 p-3 text-amber-950 dark:border-amber-400/30 dark:bg-amber-400/10 dark:text-amber-100">
        <div class="flex flex-wrap items-center gap-x-2 font-medium">
          <Icon name="exclamationTriangle" size="sm" aria-hidden="true" />
          {{ t(selected.local ? 'version.localBackup' : 'version.remoteRelease') }}
          <span class="font-mono text-sm font-semibold">v{{ selected.version }}</span>
        </div>
        <p :id="warningId">
          {{ t('version.rdRollbackWarning') }}
          <span v-if="selected.local">{{ t('version.backupConsumed') }}</span>
          <span v-else-if="local || hasBackup">{{ t('version.backupReplaced') }}</span>
        </p>
        <div class="flex flex-wrap gap-2">
          <button ref="cancelButton" type="button" class="rounded-lg border border-amber-700/40 px-3 dark:border-amber-300/40"
            :disabled="busy" @click="cancel">
            {{ t('common.cancel') }}
          </button>
          <button type="button" class="confirm-button flex-1 rounded-lg bg-amber-800 px-3 font-semibold text-white hover:bg-amber-900 dark:bg-amber-300 dark:text-amber-950 dark:hover:bg-amber-200"
            :disabled="busy || disabled" :aria-describedby="warningId" @click="confirm">
            {{ busy ? t('version.rollingBack') : t(selected.newer ? 'version.restoreVersion' : 'version.rollbackConfirm', { version: 'v' + selected.version }) }}
          </button>
        </div>
      </div>
      <div v-show="!selected" class="space-y-2">
        <ul v-if="choices.length" class="divide-y divide-gray-200 overflow-hidden rounded-xl border border-gray-200 dark:divide-dark-700 dark:border-dark-700">
          <li v-for="item in choices" :key="item.version">
            <button
              type="button" :disabled="busy || disabled"
              class="history-row group flex w-full items-center gap-3 px-3 py-2.5 text-left hover:bg-primary-50 dark:hover:bg-primary-400/5"
              @click="select(item, $event)"
            >
              <span class="source-icon flex h-9 w-9 shrink-0 items-center justify-center rounded-lg"
                :class="item.local ? 'bg-primary-50 text-primary-700 dark:bg-primary-400/10 dark:text-primary-300' : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-200'">
                <Icon :name="item.local ? 'server' : 'cloud'" aria-hidden="true" />
              </span>
              <span class="version-info min-w-0 flex-1">
                <span class="block font-mono text-sm font-semibold">v{{ item.version }}</span>
                <span class="version-meta mt-0.5 flex flex-wrap items-center gap-x-1.5 text-gray-600 dark:text-dark-300">
                  <span>{{ t(item.local ? 'version.localBackup' : 'version.remoteRelease') }}</span>
                  <time v-if="item.time" :datetime="item.time" class="tabular-nums">
                    {{ formatTime(item.time) }}
                  </time>
                </span>
              </span>
              <span class="row-action shrink-0 rounded-lg border border-gray-300 px-2.5 py-1 font-medium text-gray-700 group-hover:border-primary-600 group-hover:text-primary-800 dark:border-dark-600 dark:text-dark-200 dark:group-hover:border-primary-400 dark:group-hover:text-primary-300">
                {{ t(item.newer ? 'version.restoreAction' : 'version.rollbackAction') }}
              </span>
            </button>
          </li>
        </ul>
        <p v-if="loading" role="status" class="flex items-center gap-2 px-1 py-2 text-gray-600 dark:text-dark-300">
          <Icon name="refresh" size="sm" class="motion-safe:animate-spin" aria-hidden="true" />
          {{ t(localLoading ? 'version.backupChecking' : 'version.historyChecking') }}
        </p>
        <div v-if="localFailed || remoteFailed" class="flex items-center gap-2 rounded-lg bg-amber-50 pl-3 text-amber-900 dark:bg-amber-400/10 dark:text-amber-200">
          <div role="alert" class="flex-1 py-2">
            <p v-if="localFailed">{{ t('version.backupUnavailable') }}</p>
            <p v-if="remoteFailed">{{ t('version.historyUnavailable') }}</p>
          </div>
          <button type="button" class="px-3 font-semibold underline underline-offset-4"
            :disabled="busy || loading" @click="loadHistory">{{ t('version.retry') }}</button>
        </div>
        <p v-else-if="loaded && !loading && !choices.length" role="status" class="pb-2 text-center text-gray-600 dark:text-dark-300">
          {{ t('version.noRollbackVersions') }}
        </p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { getLocalBackup, getRollbackVersions, type RollbackTarget } from '@/api/admin/system'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ hasBackup: boolean; disabled: boolean; busy: boolean }>()
const emit = defineEmits<{ confirm: [target: RollbackTarget] }>()
const { t } = useI18n()
const listId = useId()
const warningId = useId()
const open = ref(false)
const loaded = ref(false)
const cancelButton = ref<HTMLButtonElement>()
let lastRow: HTMLButtonElement | null = null

interface Choice {
  version: string
  time: string
  local: boolean
  newer?: boolean
  target: RollbackTarget
}

const local = ref<Choice | null>(null)
const remote = ref<Choice[]>([])
const selected = ref<Choice | null>(null)
const localLoading = ref(false)
const remoteLoading = ref(false)
const localFailed = ref(false)
const remoteFailed = ref(false)
const loading = computed(() => localLoading.value || remoteLoading.value)
const choices = computed(() => {
  // Don't offer a download until we know whether the same version is already local.
  if (localLoading.value) return []
  const backup = local.value
  return backup ? [backup, ...remote.value.filter(item => item.version !== backup.version)] : remote.value
})

async function loadLocal() {
  localLoading.value = true
  localFailed.value = false
  local.value = null
  try {
    const backup = await getLocalBackup()
    if (backup) {
      local.value = {
        version: backup.version, time: backup.backed_up_at, local: true, newer: backup.newer,
        target: { backup_version: backup.version, fingerprint: backup.fingerprint }
      }
    }
  } catch {
    localFailed.value = true
  } finally {
    localLoading.value = false
  }
}

async function loadRemote() {
  remoteLoading.value = true
  remoteFailed.value = false
  remote.value = []
  try {
    const { versions } = await getRollbackVersions()
    remote.value = versions.map(({ version, published_at, fingerprint }) => ({
      version, time: published_at, local: false, target: { version, fingerprint }
    }))
  } catch {
    remoteFailed.value = true
  } finally {
    remoteLoading.value = false
  }
}

function loadHistory() {
  if (loading.value || props.busy) return
  if (!loaded.value || localFailed.value) void loadLocal()
  if (!loaded.value || remoteFailed.value) void loadRemote()
  loaded.value = true
}

function toggle() {
  open.value = !open.value
  selected.value = null
  if (open.value && !loaded.value) loadHistory()
}

function select(item: Choice, event: MouseEvent) {
  lastRow = event.currentTarget as HTMLButtonElement
  selected.value = item
  void nextTick(() => cancelButton.value?.focus())
}

function cancel() {
  selected.value = null
  void nextTick(() => lastRow?.focus())
}

function escape(event: KeyboardEvent) {
  if (!selected.value || props.busy) return
  event.stopPropagation()
  cancel()
}

function confirm() {
  if (selected.value && !props.busy && !props.disabled) emit('confirm', selected.value.target)
}

function formatTime(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleString(undefined, {
    year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false
  })
}
</script>

<style scoped>
.history {
  container-type: inline-size;
}

.history .confirm-button:focus-visible {
  @apply outline-white dark:outline-dark-950;
}

/* Give enlarged text the full second line on narrow screens. */
@container (max-width: 18rem) {
  .history-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 0.25rem 0.5rem;
  }

  .source-icon {
    display: none;
  }

  .version-info {
    display: contents;
  }

  .version-meta {
    grid-column: 1 / -1;
    margin: 0;
  }

  .row-action {
    grid-column: 2;
    grid-row: 1;
  }
}
</style>
