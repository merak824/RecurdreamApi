<template>
  <div class="relative">
    <!-- Admin: Full version badge with dropdown -->
    <template v-if="isAdmin">
      <button
        @click="toggleDropdown"
        class="flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs transition-colors"
        :class="[
          hasUpdate || review || appStore.reviewUnavailable
            ? 'bg-amber-100 text-amber-700 hover:bg-amber-200 dark:bg-amber-900/30 dark:text-amber-400 dark:hover:bg-amber-900/50'
            : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-800 dark:text-dark-400 dark:hover:bg-dark-700'
        ]"
        :title="versionSummary"
      >
        <span v-if="currentVersion" class="font-medium">v{{ currentVersion }}</span>
        <span
          v-else
          class="h-3 w-12 animate-pulse rounded bg-gray-200 font-medium dark:bg-dark-600"
        ></span>
        <span v-if="appStore.reviewUnavailable" class="whitespace-nowrap font-medium" role="status">
          {{ t('version.unknownBadge') }}
        </span>
        <span v-else-if="review" class="whitespace-nowrap font-medium" role="status">
          {{ review.conflicts ? t('version.conflictBadge') : t('version.reviewBadge') }}
        </span>
        <!-- Update indicator -->
        <span v-if="hasUpdate" class="relative flex h-2 w-2">
          <span
            class="absolute inline-flex h-full w-full animate-ping rounded-full bg-amber-400 opacity-75"
          ></span>
          <span class="relative inline-flex h-2 w-2 rounded-full bg-amber-500"></span>
        </span>
      </button>

      <!-- Dropdown -->
      <transition name="dropdown">
        <div
          v-if="dropdownOpen"
          ref="dropdownRef"
          class="absolute -left-14 z-50 mt-2 max-h-[75vh] w-80 max-w-[90vw] overflow-y-auto whitespace-normal rounded-xl border border-gray-200 bg-white shadow-lg transition-all duration-200 sm:left-0 dark:border-dark-700 dark:bg-dark-800"
        >
          <!-- Header with refresh button -->
          <div
            class="flex items-center justify-between border-b border-gray-100 px-4 py-3 dark:border-dark-700"
          >
            <span class="text-sm font-medium text-gray-700 dark:text-dark-300">{{
              t('version.currentVersion')
            }}</span>
            <button
              @click="refreshVersion(true)"
              class="inline-flex items-center gap-1 rounded-lg p-1.5 text-xs text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700 dark:hover:text-dark-200"
              :disabled="loading || updating || rollingBack || restarting"
              :title="t('version.checkUpdates')"
            >
              {{ t('version.checkUpdates') }}
              <Icon
                name="refresh"
                size="sm"
                :stroke-width="2"
                :class="{ 'animate-spin': loading }"
              />
            </button>
          </div>

          <div class="p-4">
            <!-- Loading state -->
            <div v-if="loading" class="flex items-center justify-center py-6">
              <svg class="h-6 w-6 animate-spin text-primary-500" fill="none" viewBox="0 0 24 24">
                <circle
                  class="opacity-25"
                  cx="12"
                  cy="12"
                  r="10"
                  stroke="currentColor"
                  stroke-width="4"
                ></circle>
                <path
                  class="opacity-75"
                  fill="currentColor"
                  d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                ></path>
              </svg>
            </div>

            <!-- Content -->
            <template v-else>
              <!-- Version display - centered and prominent -->
              <div class="mb-4 text-center">
                <div class="inline-flex items-center gap-2">
                  <span
                    v-if="currentVersion"
                    class="text-2xl font-bold text-gray-900 dark:text-white"
                    >v{{ currentVersion }}</span
                  >
                  <span v-else class="text-2xl font-bold text-gray-400 dark:text-dark-500">--</span>
                  <!-- Show check mark when up to date -->
                  <span
                    v-if="!pendingVersion && !hasUpdate && !checkWarning && !blockedReason && !review && !appStore.reviewUnavailable && !appStore.noRelease && currentVersion"
                    class="flex h-5 w-5 items-center justify-center rounded-full bg-green-100 dark:bg-green-900/30"
                  >
                    <svg
                      class="h-3 w-3 text-green-600 dark:text-green-400"
                      fill="currentColor"
                      viewBox="0 0 20 20"
                    >
                      <path
                        fill-rule="evenodd"
                        d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                        clip-rule="evenodd"
                      />
                    </svg>
                  </span>
                </div>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ versionSummary }}
                </p>
              </div>

              <div
                v-if="review || appStore.reviewUnavailable"
                role="status"
                class="mb-3 space-y-1 rounded-lg border border-amber-300 bg-amber-50 p-3 text-xs leading-5 text-amber-900 dark:border-amber-800 dark:bg-amber-900/20 dark:text-amber-200"
              >
                <template v-if="review">
                  <p class="font-semibold">{{ t(appStore.reviewUnavailable ? 'version.lastPaused' : 'version.releasePaused', { version: review.version }) }}</p>
                  <p>{{ reviewReason }}</p>
                </template>
                <p v-if="appStore.reviewUnavailable">{{ t('version.reviewUnavailable') }}</p>
                <a
                  class="inline-block font-medium underline underline-offset-2"
                  :href="reviewLink"
                  target="_blank"
                  rel="noopener noreferrer"
                >{{ t('version.reviewDetails') }}</a>
              </div>
              <div v-if="isRD && releaseInfo?.body && !pendingVersion" class="mb-3 text-xs text-gray-600 dark:text-dark-300">
                <p class="mb-1 font-medium">{{ t('version.releaseNotes') }}</p>
                <p class="max-h-28 overflow-y-auto whitespace-pre-wrap break-words">{{ releaseInfo.body.slice(0, 3000) }}</p>
              </div>
              <p v-if="checkWarning" role="alert" class="mb-2 break-words text-xs text-amber-700 dark:text-amber-400">
                {{ checkWarning }}
              </p>
              <p v-if="updating && updateMessage" class="mb-2 text-xs text-gray-500 dark:text-dark-400">
                {{ updateMessage }}
              </p>
              <p v-if="!pendingVersion && blockedReason && blockedReason !== checkWarning" class="mb-2 break-words text-xs text-amber-700 dark:text-amber-400">
                {{ blockedReason }}
              </p>
              <!-- Priority 1: Update error (must check before hasUpdate) -->
              <div v-if="updateError" class="space-y-2">
                <div
                  class="flex items-center gap-3 rounded-lg border border-red-200 bg-red-50 p-3 dark:border-red-800/50 dark:bg-red-900/20"
                >
                  <div
                    class="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-full bg-red-100 dark:bg-red-900/50"
                  >
                    <Icon
                      name="x"
                      size="sm"
                      :stroke-width="2"
                      class="text-red-600 dark:text-red-400"
                    />
                  </div>
                  <div class="min-w-0 flex-1">
                    <p class="text-sm font-medium text-red-700 dark:text-red-300">
                      {{ t('version.updateFailed') }}
                    </p>
                    <p class="break-words text-xs text-red-600/70 dark:text-red-400/70">
                      {{ updateError }}
                    </p>
                  </div>
                </div>

                <!-- Retry button -->
                <button
                  @click="refreshVersion(true)"
                  :disabled="updating || rollingBack"
                  class="flex w-full items-center justify-center gap-2 rounded-lg bg-red-500 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-red-600 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  {{ t('version.checkUpdates') }}
                </button>
              </div>

              <!-- Priority 2: Update success - need restart -->
              <div v-else-if="pendingVersion" class="space-y-2">
                <div
                  class="flex items-center gap-3 rounded-lg border border-green-200 bg-green-50 p-3 dark:border-green-800/50 dark:bg-green-900/20"
                >
                  <div
                    class="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-full bg-green-100 dark:bg-green-900/50"
                  >
                    <svg
                      class="h-4 w-4 text-green-600 dark:text-green-400"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                    </svg>
                  </div>
                  <div class="min-w-0 flex-1">
                    <p class="text-sm font-medium text-green-700 dark:text-green-300">
                      {{ t('version.installed') }}
                    </p>
                    <p class="text-xs text-green-600/70 dark:text-green-400/70">
                      {{ t('version.restartRequired') }}
                    </p>
                    <p v-if="updateMessage" class="text-xs text-green-600/70 dark:text-green-400/70">
                      {{ updateMessage }}
                    </p>
                  </div>
                </div>

                <!-- Restart button -->
                <button
                  @click="handleRestart"
                  :disabled="restarting || rollingBack"
                  class="flex w-full items-center justify-center gap-2 rounded-lg bg-green-500 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-green-600 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <svg
                    v-if="restarting"
                    class="h-4 w-4 animate-spin"
                    fill="none"
                    viewBox="0 0 24 24"
                  >
                    <circle
                      class="opacity-25"
                      cx="12"
                      cy="12"
                      r="10"
                      stroke="currentColor"
                      stroke-width="4"
                    ></circle>
                    <path
                      class="opacity-75"
                      fill="currentColor"
                      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    ></path>
                  </svg>
                  <svg
                    v-else
                    class="h-4 w-4"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
                    />
                  </svg>
                  <template v-if="restarting">
                    <span>{{ t('version.restarting') }}</span>
                  </template>
                  <span v-else>{{ t('version.restartNow') }}</span>
                </button>
              </div>

              <!-- Both source and release builds use the server preflight. -->
              <div v-else-if="canInstall && hasUpdate" class="space-y-2">
                <!-- Update button -->
                <button
                  @click="handleUpdate"
                  :disabled="updating || !canDeployUpdate"
                  class="flex w-full items-center justify-center gap-2 rounded-lg bg-primary-500 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-primary-600 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <svg v-if="updating" class="h-4 w-4 animate-spin" fill="none" viewBox="0 0 24 24">
                    <circle
                      class="opacity-25"
                      cx="12"
                      cy="12"
                      r="10"
                      stroke="currentColor"
                      stroke-width="4"
                    ></circle>
                    <path
                      class="opacity-75"
                      fill="currentColor"
                      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    ></path>
                  </svg>
                  <Icon v-else name="download" size="sm" :stroke-width="2" />
                  {{ updating ? t('version.updating') : t('version.updateNow') }}
                </button>
              </div>

              <div v-if="isReleaseBuild && appStore.backupAvailable && !updating" class="mt-2">
                <button class="w-full py-2 text-xs text-amber-700 disabled:opacity-50 dark:text-amber-400"
                  :disabled="rollingBack || restarting" @click="restoreBackup">
                  {{ t('version.restoreBackup') }}
                </button>
              </div>
              <div v-if="!updateError && !pendingVersion && !updating && canInstall" class="space-y-2">
                <!-- Version rollback entry -->
                <div class="border-t border-gray-100 pt-2 dark:border-dark-700">
                  <button
                    @click="toggleRollbackPanel"
                    class="group flex w-full items-center justify-between rounded-lg px-2 py-1.5 text-xs text-gray-400 transition-colors hover:bg-gray-50 hover:text-gray-600 dark:text-dark-500 dark:hover:bg-dark-700/50 dark:hover:text-dark-300"
                  >
                    <span class="flex items-center gap-1.5">
                      <Icon name="clock" size="xs" :stroke-width="2" />
                      {{ t('version.rollback') }}
                    </span>
                    <Icon
                      name="chevronDown"
                      size="xs"
                      :stroke-width="2"
                      class="transition-transform duration-200"
                      :class="{ 'rotate-180': rollbackPanelOpen }"
                    />
                  </button>

                  <transition name="rollback">
                    <div v-if="rollbackPanelOpen" class="mt-2 space-y-2">
                      <!-- Loading versions -->
                      <div
                        v-if="rollbackVersionsLoading"
                        class="flex items-center justify-center py-4"
                      >
                        <svg
                          class="h-5 w-5 animate-spin text-primary-500"
                          fill="none"
                          viewBox="0 0 24 24"
                        >
                          <circle
                            class="opacity-25"
                            cx="12"
                            cy="12"
                            r="10"
                            stroke="currentColor"
                            stroke-width="4"
                          ></circle>
                          <path
                            class="opacity-75"
                            fill="currentColor"
                            d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                          ></path>
                        </svg>
                      </div>

                      <!-- Load error + retry -->
                      <div v-else-if="rollbackVersionsError" class="space-y-2">
                        <p
                          class="rounded-lg border border-red-200 bg-red-50 p-2.5 text-xs text-red-600 dark:border-red-800/50 dark:bg-red-900/20 dark:text-red-400"
                        >
                          {{ rollbackVersionsError }}
                        </p>
                        <button
                          @click="loadRollbackVersions"
                          class="w-full rounded-lg border border-gray-200 py-1.5 text-xs text-gray-500 transition-colors hover:bg-gray-50 hover:text-gray-700 dark:border-dark-700 dark:text-dark-400 dark:hover:bg-dark-700/50 dark:hover:text-dark-200"
                        >
                          {{ t('version.retry') }}
                        </button>
                      </div>

                      <!-- No versions available -->
                      <p
                        v-else-if="rollbackVersions.length === 0"
                        class="py-3 text-center text-xs text-gray-400 dark:text-dark-500"
                      >
                        {{ t('version.noRollbackVersions') }}
                      </p>

                      <!-- Version list -->
                      <template v-else>
                        <p class="px-0.5 text-[11px] text-gray-400 dark:text-dark-500">
                          {{ t('version.rollbackSelectVersion') }}
                        </p>

                        <button
                          v-for="item in rollbackVersions"
                          :key="item.version"
                          @click="selectRollbackVersion(item.version)"
                          :disabled="rollingBack"
                          class="flex w-full items-center justify-between rounded-lg border px-3 py-2 text-left transition-all disabled:cursor-not-allowed disabled:opacity-60"
                          :class="
                            selectedRollbackVersion === item.version
                              ? 'border-amber-300 bg-amber-50 shadow-sm dark:border-amber-700 dark:bg-amber-900/20'
                              : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50 dark:border-dark-700 dark:hover:border-dark-600 dark:hover:bg-dark-700/40'
                          "
                        >
                          <span class="flex items-center gap-2">
                            <span
                              class="flex h-3.5 w-3.5 items-center justify-center rounded-full border transition-colors"
                              :class="
                                selectedRollbackVersion === item.version
                                  ? 'border-amber-500'
                                  : 'border-gray-300 dark:border-dark-500'
                              "
                            >
                              <span
                                v-if="selectedRollbackVersion === item.version"
                                class="h-1.5 w-1.5 rounded-full bg-amber-500"
                              ></span>
                            </span>
                            <span
                              class="text-sm font-semibold"
                              :class="
                                selectedRollbackVersion === item.version
                                  ? 'text-amber-700 dark:text-amber-300'
                                  : 'text-gray-700 dark:text-dark-200'
                              "
                              >v{{ item.version }}</span
                            >
                          </span>
                          <span class="text-[11px] tabular-nums text-gray-400 dark:text-dark-500">
                            {{ formatPublishedAt(item.published_at) }}
                          </span>
                        </button>

                        <!-- Confirm the selected rollback version -->
                        <transition name="rollback">
                          <div v-if="selectedRollbackVersion" class="space-y-2">
                            <p
                              class="flex items-start gap-1.5 px-0.5 text-[11px] leading-4 text-amber-600 dark:text-amber-400"
                            >
                              <Icon
                                name="exclamationTriangle"
                                size="xs"
                                :stroke-width="2"
                                class="mt-px flex-shrink-0"
                              />
                              {{ t('version.rdRollbackWarning') }}
                            </p>

                            <p
                              v-if="rollbackError"
                              class="rounded-lg border border-red-200 bg-red-50 p-2 text-xs text-red-600 dark:border-red-800/50 dark:bg-red-900/20 dark:text-red-400"
                            >
                              {{ rollbackError }}
                            </p>

                            <button
                              @click="handleRollback"
                              :disabled="rollingBack"
                              class="flex w-full items-center justify-center gap-2 rounded-lg bg-amber-500 px-4 py-2 text-sm font-medium text-white shadow-sm transition-colors hover:bg-amber-600 disabled:cursor-not-allowed disabled:opacity-50"
                            >
                              <svg
                                v-if="rollingBack"
                                class="h-4 w-4 animate-spin"
                                fill="none"
                                viewBox="0 0 24 24"
                              >
                                <circle
                                  class="opacity-25"
                                  cx="12"
                                  cy="12"
                                  r="10"
                                  stroke="currentColor"
                                  stroke-width="4"
                                ></circle>
                                <path
                                  class="opacity-75"
                                  fill="currentColor"
                                  d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                                ></path>
                              </svg>
                              <Icon v-else name="clock" size="sm" :stroke-width="2" />
                              <span>{{
                                rollingBack
                                  ? t('version.rollingBack')
                                  : t('version.rollbackConfirm', {
                                      version: 'v' + selectedRollbackVersion
                                    })
                              }}</span>
                            </button>
                          </div>
                        </transition>
                      </template>
                    </div>
                  </transition>
                </div>
              </div>
            </template>
          </div>
        </div>
      </transition>
    </template>

    <!-- Non-admin: Simple static version text -->
    <span v-else-if="version" class="text-xs text-gray-500 dark:text-dark-400">
      v{{ version }}
    </span>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import { buildGatewayUrl } from '@/api/url'
import {
  getVersion,
  performUpdate,
  restartService,
  getRollbackVersions,
  rollback as rollbackAPI,
  type RollbackVersionInfo
} from '@/api/admin/system'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()

const props = defineProps<{
  version?: string
}>()

const authStore = useAuthStore()
const appStore = useAppStore()

const isAdmin = computed(() => authStore.isAdmin)

const dropdownOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)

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
const buildType = computed(() => appStore.buildType)
// Update process states (local to this component)
const updating = ref(false)
const restarting = ref(false)
const updateError = ref('')
const updateMessage = ref('')

// Rollback states
const rollbackPanelOpen = ref(false)
const rollbackVersions = ref<RollbackVersionInfo[]>([])
const rollbackVersionsLoading = ref(false)
const rollbackVersionsError = ref('')
const selectedRollbackVersion = ref('')
const rollingBack = ref(false)
const rollbackError = ref('')

const isReleaseBuild = computed(() => isRD.value && buildType.value === 'release')
const canInstall = computed(() => isReleaseBuild.value && !blockedReason.value && !pendingVersion.value)
const canDeployUpdate = computed(() => canInstall.value && hasUpdate.value && !!targetVersion.value &&
  !!appStore.releaseFingerprint && !checkWarning.value && !rollingBack.value)

function toggleDropdown() {
  dropdownOpen.value = !dropdownOpen.value
}

function closeDropdown() {
  dropdownOpen.value = false
}

async function refreshVersion(force = true) {
  if (!isAdmin.value) return

  // Reset update states when refreshing
  updateError.value = ''
  updateMessage.value = ''
  resetRollbackState()

  await appStore.fetchVersion(force)
}

async function handleUpdate() {
  if (updating.value || !canDeployUpdate.value) return

  updating.value = true
  updateError.value = ''
  updateMessage.value = t('version.updateStarting')

  try {
    const result = await performUpdate(targetVersion.value, appStore.releaseFingerprint)
    if (result.already_up_to_date) {
      await appStore.fetchVersion(true)
      updateMessage.value = ''
      return
    }
    if (!result.need_restart || (result.version && result.version !== targetVersion.value)) {
      throw new Error(t('version.versionMismatch'))
    }
    markInstalled(targetVersion.value)
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } }; message?: string }
    updateError.value = err.response?.data?.message || err.message || t('version.updateFailed')
  } finally {
    updating.value = false
  }
}

function resetRollbackState() {
  rollbackPanelOpen.value = false
  rollbackVersions.value = []
  rollbackVersionsError.value = ''
  selectedRollbackVersion.value = ''
  rollbackError.value = ''
}

async function toggleRollbackPanel() {
  if (!isAdmin.value) return
  rollbackPanelOpen.value = !rollbackPanelOpen.value
  if (
    rollbackPanelOpen.value &&
    canInstall.value &&
    rollbackVersions.value.length === 0 &&
    !rollbackVersionsLoading.value
  ) {
    await loadRollbackVersions()
  }
}

async function loadRollbackVersions() {
  if (!isAdmin.value) return
  rollbackVersionsLoading.value = true
  rollbackVersionsError.value = ''
  try {
    const data = await getRollbackVersions()
    rollbackVersions.value = data.versions || []
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } }; message?: string }
    rollbackVersionsError.value =
      err.response?.data?.message || err.message || t('version.loadVersionsFailed')
  } finally {
    rollbackVersionsLoading.value = false
  }
}

function selectRollbackVersion(version: string) {
  if (rollingBack.value) return
  rollbackError.value = ''
  selectedRollbackVersion.value = selectedRollbackVersion.value === version ? '' : version
}

function formatPublishedAt(publishedAt: string): string {
  if (!publishedAt) return ''
  const date = new Date(publishedAt)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString()
}

function markInstalled(version: string) {
  appStore.pendingVersion = version
  appStore.hasUpdate = false
  appStore.backupAvailable = true
  updateMessage.value = ''
}

async function restoreBackup() {
  if (!isAdmin.value || !isReleaseBuild.value || !appStore.backupAvailable || rollingBack.value || restarting.value || updating.value || !window.confirm(t('version.restoreConfirm'))) return
  rollingBack.value = true
  updateError.value = ''
  try {
    const result = await rollbackAPI()
    resetRollbackState()
    appStore.backupAvailable = false
    appStore.pendingVersion = result.version || ''
    updateMessage.value = ''
    if (!result.need_restart) {
      appStore.showSuccess(t('version.restored'))
      await appStore.fetchVersion(true)
    }
  } catch (error) {
    updateError.value = (error as Error).message || t('version.rollbackFailed')
  } finally {
    rollingBack.value = false
  }
}

async function handleRollback() {
  if (!isAdmin.value) return
  if (!canInstall.value || rollingBack.value || updating.value || !selectedRollbackVersion.value) return

  rollingBack.value = true
  rollbackError.value = ''

  try {
    const result = await rollbackAPI(selectedRollbackVersion.value)
    rollbackPanelOpen.value = false
    markInstalled(result.version || selectedRollbackVersion.value)
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } }; message?: string }
    rollbackError.value = err.response?.data?.message || err.message || t('version.rollbackFailed')
  } finally {
    rollingBack.value = false
  }
}

let stopRestartPolling: (() => void) | undefined

async function handleRestart() {
  if (restarting.value || rollingBack.value) return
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
  const target = event.target as Node
  const button = (event.target as Element).closest('button')
  if (dropdownRef.value && !dropdownRef.value.contains(target) && !button?.contains(target)) {
    closeDropdown()
  }
}

// Show the notice once per tab and distinct problem. Keep the badge until the issue closes.
const noticeKey = 'rd-release-review'
let lastNotice = ''
let noticeId = ''
watch([isAdmin, review, () => appStore.reviewUnavailable, () => appStore.versionLoaded], ([admin, item, unavailable, loaded]) => {
  if (noticeId && (!admin || !item || unavailable)) {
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
  if (item && previous !== key) {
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
.dropdown-enter-active,
.dropdown-leave-active {
  transition: all 0.2s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.95) translateY(-4px);
}

.rollback-enter-active,
.rollback-leave-active {
  transition: all 0.2s ease;
}

.rollback-enter-from,
.rollback-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

.line-clamp-3 {
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
