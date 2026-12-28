<template>
  <div ref="root" class="relative" @keydown.esc="dismiss">
    <template v-if="isAdmin">
      <button
        ref="trigger"
        type="button"
        class="version-trigger relative inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-600 dark:focus-visible:outline-primary-300"
        :class="hasUpdate || pendingVersion || review || appStore.reviewUnavailable
          ? 'bg-amber-100 text-amber-900 hover:bg-amber-200 dark:bg-amber-400/10 dark:text-amber-300 dark:hover:bg-amber-400/20'
          : 'bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-dark-800 dark:text-dark-200 dark:hover:bg-dark-700'"
        :title="versionSummary"
        :aria-expanded="dropdownOpen"
        :aria-controls="dropdownOpen ? panelId : undefined"
        @click="toggleDropdown"
      >
        <span v-if="currentVersion">v{{ currentVersion }}</span>
        <span v-else>{{ t('version.checking') }}</span>
        <span v-if="appStore.reviewUnavailable" role="status">{{ t('version.unknownBadge') }}</span>
        <span v-else-if="review" role="status">
          {{ review.conflicts ? t('version.conflictBadge') : t('version.reviewBadge') }}
        </span>
        <span v-else-if="pendingVersion" role="status">{{ t('version.pending') }}</span>
        <span v-if="hasUpdate && !pendingVersion" class="h-2 w-2 rounded-full bg-amber-600 dark:bg-amber-300" :aria-label="t('version.updateAvailable')" />
        <Icon name="chevronDown" size="xs" aria-hidden="true" :class="{ 'rotate-180': dropdownOpen }" />
      </button>

      <transition name="dropdown">
        <section
          v-if="dropdownOpen" :id="panelId" ref="panel" tabindex="-1"
          :aria-label="t('version.currentVersion')"
          class="version-panel absolute z-50 mt-2 overflow-y-auto overscroll-contain whitespace-normal rounded-2xl border border-gray-200 bg-white text-left text-gray-900 shadow-xl shadow-gray-900/15 dark:border-dark-600 dark:bg-dark-800 dark:text-dark-50 dark:shadow-black/40"
        >
          <div class="bg-gradient-to-b from-primary-50 to-white px-5 pb-5 pt-2 dark:from-primary-400/10 dark:to-dark-800">
            <div class="flex flex-wrap items-center justify-between gap-x-2">
              <span class="inline-flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-dark-200">
                <Icon name="cube" class="text-primary-700 dark:text-primary-300" aria-hidden="true" />
                {{ t('version.currentVersion') }}
              </span>
              <button type="button" class="group -mr-2 rounded-lg text-xs font-semibold text-primary-800 dark:text-primary-300"
                :disabled="busy || loading" @click="refreshVersion">
                <span class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1.5 group-hover:bg-primary-100 dark:group-hover:bg-primary-400/10">
                  <Icon name="refresh" size="sm" :stroke-width="2" :class="{ 'motion-safe:animate-spin': loading }" aria-hidden="true" />
                  {{ loading ? t('version.checking') : t('version.checkUpdates') }}
                </span>
              </button>
            </div>
            <div class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-2" role="status">
              <strong class="text-2xl font-bold tracking-tight tabular-nums">{{ currentVersion ? 'v' + currentVersion : '—' }}</strong>
              <span v-if="pendingVersion" class="version-status bg-amber-100 text-amber-900 dark:bg-amber-400/15 dark:text-amber-200">
                <Icon name="clock" size="sm" aria-hidden="true" />{{ t('version.pending') }}
              </span>
              <span v-else-if="!loading && hasUpdate && !checkWarning" class="version-status bg-primary-100 text-primary-800 dark:bg-primary-400/15 dark:text-primary-200">
                <Icon name="arrowUp" size="sm" aria-hidden="true" />{{ t('version.updateAvailable') }}
              </span>
              <span v-else-if="upToDate" class="version-status bg-emerald-100 text-emerald-800 dark:bg-emerald-400/10 dark:text-emerald-300">
                <Icon name="checkCircle" size="sm" :stroke-width="2" aria-hidden="true" />{{ t('version.upToDate') }}
              </span>
            </div>
            <p v-if="pendingVersion || (latestVersion && currentVersion !== latestVersion && !checkWarning)"
              class="mt-2 flex flex-wrap items-center gap-x-2 text-sm text-gray-600 dark:text-dark-300">
              {{ pendingVersion ? t('version.installed') : t('version.latestVersion') }}
              <span class="font-mono font-semibold text-primary-800 dark:text-primary-200">v{{ pendingVersion || latestVersion }}</span>
            </p>
          </div>

          <div class="version-details space-y-3 px-5 text-sm leading-6">
            <div v-if="review || appStore.reviewUnavailable" role="status"
              class="rounded-xl border border-amber-300 bg-amber-50 px-3 pt-3 text-amber-950 dark:border-amber-400/30 dark:bg-amber-400/10 dark:text-amber-100">
              <template v-if="review">
                <p class="font-semibold">{{ t(appStore.reviewUnavailable ? 'version.lastPaused' : 'version.releasePaused', { version: review.version }) }}</p>
                <p>{{ reviewReason }}</p>
              </template>
              <p v-if="appStore.reviewUnavailable">{{ t('version.reviewUnavailable') }}</p>
              <a class="inline-flex min-h-11 items-center gap-1 font-medium underline underline-offset-4"
                :href="reviewLink" target="_blank" rel="noopener noreferrer">
                {{ t('version.reviewDetails') }}<Icon name="externalLink" size="sm" aria-hidden="true" />
              </a>
            </div>
            <p v-if="checkWarning" role="alert" class="text-amber-900 dark:text-amber-200">{{ checkWarning }}</p>
            <p v-else-if="appStore.noRelease" class="text-gray-600 dark:text-dark-300">{{ t('version.noPackage') }}</p>
            <p v-if="!pendingVersion && blockedReason && blockedReason !== checkWarning" class="text-gray-600 dark:text-dark-300">{{ blockedReason }}</p>

            <div v-if="notes.length">
              <div class="mb-1.5 flex flex-wrap items-center justify-between gap-x-2">
                <h3 class="font-semibold">{{ t('version.releaseNotes') }}</h3>
                <time v-if="releaseDate" class="text-xs tabular-nums text-gray-600 dark:text-dark-300" :datetime="releaseInfo?.published_at">
                  {{ releaseDate }}
                </time>
              </div>
              <ul class="max-h-32 space-y-1 overflow-y-auto text-gray-700 dark:text-dark-200">
                <li v-for="line in notes" :key="line.id" class="flex items-start gap-2.5">
                  <span class="mt-2.5 h-1.5 w-1.5 shrink-0 rounded-full bg-primary-600 dark:bg-primary-400" aria-hidden="true" />
                  <span>{{ line.text }} <code v-if="line.commit" class="rounded bg-gray-100 px-1.5 py-0.5 text-xs text-gray-600 dark:bg-dark-700 dark:text-dark-200">{{ line.commit }}</code></span>
                </li>
              </ul>
            </div>

            <p v-if="updateError" role="alert" class="rounded-lg bg-red-50 p-3 text-red-800 dark:bg-red-400/10 dark:text-red-200">{{ updateError }}</p>
            <div v-if="pendingVersion && isReleaseBuild" class="space-y-2">
              <template v-if="confirmUndo">
                <p class="text-amber-900 dark:text-amber-200">{{ t('version.restoreConfirm', { version: pendingVersion }) }}</p>
                <div class="flex flex-wrap gap-2">
                  <button ref="undoCancel" type="button" class="secondary-button" :disabled="busy" @click="confirmUndo = false">{{ t('common.cancel') }}</button>
                  <button type="button" class="primary-button" :disabled="busy || loading" @click="handleRollback({ undo_version: pendingVersion })">
                    {{ rollingBack ? t('version.rollingBack') : t('version.undoConfirm') }}
                  </button>
                </div>
              </template>
              <div v-else class="flex flex-wrap gap-2">
                <button v-if="appStore.backupAvailable" ref="undoTrigger" type="button" class="secondary-button" :disabled="busy || loading" @click="confirmUndo = true">
                  {{ t('version.restoreBackup') }}
                </button>
                <button type="button" class="primary-button" :disabled="busy || loading" @click="handleRestart">
                  <Icon name="refresh" size="sm" aria-hidden="true" :class="{ 'motion-safe:animate-spin': restarting }" />
                  {{ restarting ? t('version.restarting') : t('version.restartNow') }}
                </button>
              </div>
            </div>
            <div v-else-if="canInstall && hasUpdate && !checkWarning" class="space-y-2">
              <p v-if="appStore.backupAvailable" class="text-xs text-gray-600 dark:text-dark-300">{{ t('version.backupReplaced') }}</p>
              <button type="button" class="primary-button w-full" :disabled="!canDeployUpdate" @click="handleUpdate">
                <Icon :name="updating ? 'refresh' : 'download'" size="sm" aria-hidden="true" :class="{ 'motion-safe:animate-spin': updating }" />
                {{ updating ? t('version.updating') : t('version.updateNow') }}
              </button>
            </div>
          </div>
          <VersionRollback v-if="canInstall && !updating" :key="historyKey"
            :has-backup="!!appStore.backupAvailable" :disabled="!!loading" :busy="rollingBack"
            @confirm="handleRollback" />
        </section>
      </transition>
    </template>

    <span v-else-if="version" class="text-xs text-gray-500 dark:text-dark-400">v{{ version }}</span>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import { buildGatewayUrl } from '@/api/url'
import {
  getVersion,
  performUpdate,
  restartService,
  rollback as rollbackAPI,
  type RollbackTarget
} from '@/api/admin/system'
import Icon from '@/components/icons/Icon.vue'
import VersionRollback from './VersionRollback.vue'

const { t } = useI18n()

const props = defineProps<{
  version?: string
}>()

const authStore = useAuthStore()
const appStore = useAppStore()

const isAdmin = computed(() => authStore.isAdmin)

const dropdownOpen = ref(false)
const panel = ref<HTMLElement>()
const root = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
const panelId = useId()

// Use store's cached version state
const loading = computed(() => appStore.versionLoading)
const currentVersion = computed(() => appStore.currentVersion || props.version || '')
const latestVersion = computed(() => appStore.latestVersion)
const targetVersion = computed(() => appStore.targetVersion || latestVersion.value)
const checkWarning = computed(() => appStore.versionWarning)
const blockedReason = computed(() => appStore.updateBlockedReason)
const isRD = computed(() => appStore.releaseChannel === 'rd')
const pendingVersion = computed(() => appStore.pendingVersion || '')
const review = computed(() => isAdmin.value ? appStore.releaseReview : null)
const reviewLink = computed(() => {
  const url = 'https://github.com/merak824/RecurdreamApi/issues'
  const id = review.value?.issue
  return id && Number.isSafeInteger(id) && id > 0 ? url + '/' + id : url
})
const reviewReason = computed(() => {
  if (review.value?.conflicts && review.value.database) return t('version.bothReasons')
  if (review.value?.conflicts) return t('version.conflictReason')
  if (review.value?.database) return t('version.databaseReason')
  return t('version.reviewReason')
})
const versionSummary = computed(() => {
  if (pendingVersion.value) return t('version.pending') + ' v' + pendingVersion.value
  if (checkWarning.value || !currentVersion.value) return t('version.checkIncomplete')
  if (appStore.noRelease) return t('version.noPackage')
  if (isRD.value && latestVersion.value) return t('version.latestVersion') + ' v' + latestVersion.value
  if (blockedReason.value) return t('version.checkOnly')
  return t('version.upToDate')
})
const hasUpdate = computed(() => appStore.hasUpdate)
const releaseInfo = computed(() => appStore.releaseInfo)
const isReleaseBuild = computed(() => isRD.value && appStore.buildType === 'release')
const canInstall = computed(() => isReleaseBuild.value && !blockedReason.value && !pendingVersion.value)
const upToDate = computed(() => !loading.value && !checkWarning.value && !review.value &&
  !appStore.reviewUnavailable && !appStore.noRelease && !blockedReason.value &&
  !!currentVersion.value && latestVersion.value === currentVersion.value)

const releaseDate = computed(() => {
  const date = new Date(releaseInfo.value?.published_at || '')
  return Number.isNaN(date.getTime()) ? '' : date.toLocaleDateString(undefined, {
    year: 'numeric', month: '2-digit', day: '2-digit'
  })
})
const notes = computed(() => {
  if (!isRD.value || pendingVersion.value || checkWarning.value || !releaseInfo.value?.body) return []
  return releaseInfo.value.body.slice(0, 3000).split(/\r?\n/).map((line, id) => {
    const clean = line.trim().replace(/^(?:[·•]|[-*]\s)\s*/, '')
    const commit = clean.match(/\s([0-9a-f]{7,40})$/)?.[1]
    return { id, text: commit ? clean.slice(0, -commit.length).trim() : clean, commit }
  }).filter(line => line.text)
})

const updating = ref(false)
const restarting = ref(false)
const rollingBack = ref(false)
const busy = computed(() => updating.value || restarting.value || rollingBack.value)
const updateError = ref('')
const confirmUndo = ref(false)
const undoTrigger = ref<HTMLButtonElement>()
const undoCancel = ref<HTMLButtonElement>()
const historyKey = ref(0)
const canDeployUpdate = computed(() => canInstall.value && hasUpdate.value && !!targetVersion.value &&
  !!appStore.releaseFingerprint && !checkWarning.value && !busy.value && !loading.value)

function toggleDropdown() {
  if (dropdownOpen.value) closeDropdown()
  else dropdownOpen.value = true
}

function closeDropdown() {
  dropdownOpen.value = false
  confirmUndo.value = false
}

function dismiss() {
  if (confirmUndo.value) {
    confirmUndo.value = false
    return
  }
  closeDropdown()
  trigger.value?.focus()
}

async function refreshVersion() {
  if (!isAdmin.value || busy.value || loading.value) return
  updateError.value = ''
  confirmUndo.value = false
  historyKey.value++
  await appStore.fetchVersion(true)
}

function markInstalled(version: string, hasBackup: boolean) {
  appStore.pendingVersion = version
  appStore.hasUpdate = false
  appStore.backupAvailable = hasBackup
}

async function handleUpdate() {
  if (!isAdmin.value || !canDeployUpdate.value) return
  const target = targetVersion.value
  updating.value = true
  updateError.value = ''
  try {
    const result = await performUpdate(target, appStore.releaseFingerprint)
    if (result.already_up_to_date) {
      await appStore.fetchVersion(true)
      return
    }
    if (!result.need_restart || (result.version && result.version !== target)) {
      throw new Error(t('version.versionMismatch'))
    }
    markInstalled(target, true)
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } }; message?: string }
    updateError.value = err.response?.data?.message || err.message || t('version.updateFailed')
  } finally {
    updating.value = false
  }
}

async function handleRollback(target: RollbackTarget) {
  if (!isAdmin.value || !isReleaseBuild.value || busy.value || loading.value) return
  if ('undo_version' in target) {
    if (!confirmUndo.value || !appStore.backupAvailable || !pendingVersion.value || target.undo_version !== pendingVersion.value) return
  } else if (!canInstall.value) return

  rollingBack.value = true
  updateError.value = ''
  try {
    const result = await rollbackAPI(target)
    if ('undo_version' in target) {
      if (result.need_restart) throw new Error(t('version.versionMismatch'))
      confirmUndo.value = false
      markInstalled('', false)
      appStore.updateBlockedReason = ''
      appStore.showSuccess(t('version.restored'))
      await appStore.fetchVersion(true)
      return
    }
    const version = 'version' in target ? target.version : target.backup_version
    if (!result.need_restart || result.version !== version) throw new Error(t('version.versionMismatch'))
    markInstalled(version, 'version' in target)
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } }; message?: string }
    updateError.value = err.response?.data?.message || err.message || t('version.rollbackFailed')
    historyKey.value++
  } finally {
    rollingBack.value = false
  }
}

watch([currentVersion, pendingVersion, () => appStore.backupAvailable], () => {
  confirmUndo.value = false
  historyKey.value++
})

// Keep keyboard control inside the popover when the focused action is replaced.
watch(confirmUndo, (confirming) => {
  if (dropdownOpen.value) (confirming ? undoCancel : undoTrigger).value?.focus()
}, { flush: 'post' })

watch([busy, loading], ([acting, checking]) => {
  if (dropdownOpen.value && !acting && !checking && document.activeElement === document.body) {
    panel.value?.focus()
  }
}, { flush: 'post' })

let stopRestartPolling: (() => void) | undefined

async function handleRestart() {
  if (!isAdmin.value || busy.value || loading.value) return
  updateError.value = ''
  const expected = pendingVersion.value
  if (!isReleaseBuild.value || !expected) return

  restarting.value = true
  let previousBootId: string | undefined

  try {
    const res = await restartService()
    previousBootId = res?.boot_id
  } catch {
    // Expected if unsupervised process exits immediately
    console.log('Service restarting...')
  }

  // The component may have unmounted while the restart request was in flight.
  if (!restarting.value) return

  // The retiring worker can still serve /health during a rolling restart.
  const initialDelay = 600
  const interval = 500
  const healthUrl = buildGatewayUrl('/health')
  let nextProbe: ReturnType<typeof setTimeout>
  let probe: AbortController | undefined

  function reload() {
    if (!restarting.value) return
    stopRestartPolling?.()
    window.location.reload()
  }

  // A timeout never proves the target worker is serving.
  const deadline = setTimeout(() => {
    stopRestartPolling?.()
    updateError.value = t('version.restartUnconfirmed')
  }, initialDelay + 30000)
  stopRestartPolling = () => {
    restarting.value = false
    clearTimeout(nextProbe)
    clearTimeout(deadline)
    probe?.abort()
    stopRestartPolling = undefined
  }

  async function poll() {
    const controller = new AbortController()
    probe = controller
    const timeout = setTimeout(() => controller.abort(), 2500)
    try {
      const response = await fetch(healthUrl, { cache: 'no-store', signal: controller.signal })
      const bootId = response.headers.get('x-sub2api-boot-id')
      // A proxy fallback or the draining worker cannot prove a successful restart.
      if (
        response.ok &&
        (!previousBootId || (!!bootId && bootId !== previousBootId)) &&
        (await response.json())?.status === 'ok' &&
        (await getVersion()).version === expected
      ) {
        reload()
        return
      }
    } catch {
      // Disconnects, probe timeouts and non-JSON proxy responses are transient.
    } finally {
      clearTimeout(timeout)
    }
    if (restarting.value) nextProbe = setTimeout(poll, interval)
  }

  nextProbe = setTimeout(poll, initialDelay)
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownOpen.value && root.value && !event.composedPath().includes(root.value)) closeDropdown()
}

// Show the notice once per tab and distinct problem. Keep the badge until the issue closes.
const noticeKey = 'rd-release-review'
let lastNotice = ''
let noticeId = ''
watch([isAdmin, review, () => appStore.reviewUnavailable, () => appStore.versionLoaded,
  () => appStore.mobileOpen], ([admin, item, unavailable, loaded, mobileOpen]) => {
  // On phones the sidebar badge already presents the warning. Keep the menu reachable.
  if (noticeId && (!admin || !item || unavailable || mobileOpen)) {
    appStore.hideToast(noticeId)
    noticeId = ''
  }
  if (!admin || unavailable || !loaded) return
  const key = item ? [item.issue, item.version, item.conflicts, item.database].join('/') : ''
  let previous = lastNotice
  try {
    previous = sessionStorage.getItem(noticeKey) || ''
    if (key) sessionStorage.setItem(noticeKey, key)
    else sessionStorage.removeItem(noticeKey)
  } catch { /* Keep in-memory deduplication when storage is disabled. */ }
  lastNotice = key
  if (item && previous !== key && !mobileOpen) {
    if (noticeId) appStore.hideToast(noticeId)
    noticeId = appStore.showWarning(t('version.reviewToast', { version: item.version, reason: reviewReason.value }), 8000)
  }
}, { immediate: true })

function checkWhileVisible() {
  if (!isAdmin.value || document.hidden || updating.value || rollingBack.value || restarting.value) return
  void appStore.fetchVersion(false)
}

onMounted(() => {
  watch(isAdmin, (admin, _, onCleanup) => {
    if (!admin) {
      closeDropdown()
      return
    }
    checkWhileVisible()
    const versionTimer = setInterval(checkWhileVisible, 15 * 60_000)
    document.addEventListener('visibilitychange', checkWhileVisible)
    onCleanup(() => {
      clearInterval(versionTimer)
      document.removeEventListener('visibilitychange', checkWhileVisible)
    })
  }, { immediate: true })
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  if (noticeId) appStore.hideToast(noticeId)
  restarting.value = false
  stopRestartPolling?.()
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.version-trigger::after {
  content: '';
  position: absolute;
  inset: 0 0 auto;
  height: 44px;
}

.version-panel {
  /* The trigger starts 4.5rem from the viewport edge. Keep a 0.75rem gutter. */
  left: clamp(-3.75rem, 100vw - 29.25rem, 0rem);
  width: min(24rem, calc(100vw - 1.5rem));
  max-height: calc(100dvh - 5rem - env(safe-area-inset-bottom));
  overflow-wrap: anywhere;
  scrollbar-width: thin;
  transform-origin: top left;
}

.version-panel:focus-visible {
  @apply outline outline-2 -outline-offset-2 outline-primary-700 dark:outline-primary-300;
}

.version-details:not(:empty) {
  @apply pb-5;
}

.version-panel :deep(button),
.version-panel :deep(a) {
  @apply min-h-11 cursor-pointer transition-colors duration-150;
  @apply focus-visible:outline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary-700 dark:focus-visible:outline-primary-300;
  @apply disabled:cursor-not-allowed disabled:opacity-60;
}

.version-panel :deep(button:active:not(:disabled)) {
  @apply opacity-75;
}

.version-status {
  @apply inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-xs font-semibold;
}

.primary-button {
  @apply inline-flex flex-1 items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2 font-semibold text-white hover:bg-primary-800;
  @apply dark:bg-primary-300 dark:text-dark-950 dark:hover:bg-primary-200;
}

.version-panel .primary-button:focus-visible {
  @apply outline-white dark:outline-dark-950;
}

.secondary-button {
  @apply rounded-lg border border-gray-300 px-3 py-2 font-medium hover:bg-gray-100 dark:border-dark-600 dark:hover:bg-dark-700;
}

@media (prefers-reduced-motion: no-preference) {
  .dropdown-enter-active,
  .dropdown-leave-active {
    transition: opacity 160ms ease, transform 160ms ease;
  }

  .dropdown-enter-from,
  .dropdown-leave-to {
    opacity: 0;
    transform: translateY(-4px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .version-trigger,
  .version-panel :deep(*) {
    transition: none;
  }
}
</style>
