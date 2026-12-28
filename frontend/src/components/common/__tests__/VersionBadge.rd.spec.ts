import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { ReleaseReview } from '@/api/admin/system'
import VersionBadge from '../VersionBadge.vue'

const api = vi.hoisted(() => ({
  getVersion: vi.fn(), restartService: vi.fn(), performUpdate: vi.fn(),
  rollback: vi.fn(), getRollbackVersions: vi.fn()
}))
vi.mock('@/api/admin/system', () => api)
vi.mock('@/stores', () => ({ useAppStore: () => store, useAuthStore: () => auth }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: false, copyToClipboard: vi.fn() }) }))
enableAutoUnmount(afterEach)

const target = '0.2.33-rd.1'
const auth = reactive({ isAdmin: true })
const review = { issue: 1, version: '0.2.33', conflicts: true, database: true }
const store = reactive({
  releaseReview: null as ReleaseReview | null, versionLoaded: true, noRelease: false,
  reviewUnavailable: false, showWarning: vi.fn(), hideToast: vi.fn(),
  currentVersion: '0.2.32-rd.2', latestVersion: target, releaseChannel: 'rd',
  releaseFingerprint: 'assets', pendingVersion: '', hasUpdate: true, buildType: 'release',
  backupAvailable: false, fetchVersion: vi.fn(), showSuccess: vi.fn(),
  releaseInfo: { body: '同步上游 v0.2.33 <b>plain text</b>' }
})
const reload = vi.fn()
const health = vi.fn()

async function open() {
  const wrapper = mount(VersionBadge)
  await wrapper.get('button').trigger('click')
  const click = async (key: string) => {
    const button = wrapper.findAll('button').find(b => b.text().includes('version.' + key))
    expect(button).toBeDefined()
    await button!.trigger('click')
    await vi.advanceTimersByTimeAsync(0)
  }
  return { wrapper, click }
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.resetAllMocks()
  store.showWarning.mockReturnValue('review-notice')
  auth.isAdmin = true
  sessionStorage.clear()
  Object.assign(store, { pendingVersion: '', hasUpdate: true, backupAvailable: false,
    releaseReview: null, reviewUnavailable: false, latestVersion: target, noRelease: false })
  vi.stubGlobal('fetch', health.mockImplementation(() => new Response('{"status":"ok"}', {
    headers: { 'X-Sub2API-Boot-ID': 'new' }
  })))
  vi.stubGlobal('window', Object.create(window, {
    location: { value: { origin: window.location.origin, reload } }
  }))
  api.restartService.mockResolvedValue({ boot_id: 'old' })
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

it('notifies before opening the menu, links to the issue and clears on resolution', async () => {
  Object.assign(store, { hasUpdate: false, latestVersion: '', noRelease: true })
  const wrapper = mount(VersionBadge)
  store.releaseReview = { ...review }
  await nextTick()
  expect(store.showWarning).toHaveBeenCalledOnce()
  expect(wrapper.get('button').text()).toContain('version.conflictBadge')
  await wrapper.get('button').trigger('click')
  expect(wrapper.text()).toContain('version.noPackage')
  expect(wrapper.text()).toContain('version.bothReasons')
  expect(wrapper.text()).not.toContain('version.checkIncomplete')
  expect(wrapper.text()).not.toContain('version.updateNow')
  expect(wrapper.get('a').attributes('href')).toBe('https://github.com/merak824/RecurdreamApi/issues/1')
  store.releaseReview = { ...review }
  await nextTick()
  expect(store.showWarning).toHaveBeenCalledOnce()
  store.releaseReview = null
  await nextTick()
  expect(store.hideToast).toHaveBeenCalledWith('review-notice')
  expect(wrapper.text()).not.toContain('version.conflictBadge')
  expect(wrapper.find('a').exists()).toBe(false)
  store.releaseReview = { ...review, conflicts: false }
  await nextTick()
  expect(store.showWarning).toHaveBeenCalledTimes(2)
  expect(wrapper.text()).toContain('version.reviewBadge')
  expect(wrapper.text()).toContain('version.databaseReason')
  expect(wrapper.text()).not.toContain('version.conflictReason')
})

it('deduplicates across remounts and notifies again after resolution', async () => {
  store.releaseReview = { ...review, database: false }
  const { wrapper } = await open()
  expect(wrapper.text()).toContain('version.conflictReason')
  wrapper.unmount()
  mount(VersionBadge)
  expect(store.showWarning).toHaveBeenCalledOnce()
  store.releaseReview = null
  await nextTick()
  store.releaseReview = { ...review, database: false }
  await nextTick()
  expect(store.showWarning).toHaveBeenCalledTimes(2)
})

it('keeps verified packages usable if issue status is unavailable', async () => {
  Object.assign(store, { releaseReview: { ...review, version: '0.2.34' }, reviewUnavailable: true })
  const { wrapper } = await open()
  expect(wrapper.text()).toContain('version.reviewUnavailable')
  expect(wrapper.text()).toContain('version.unknownBadge')
  expect(wrapper.text()).toContain('version.lastPaused')
  expect(wrapper.text()).not.toContain('version.conflictBadge')
  expect(wrapper.text()).toContain('version.updateNow')
  expect(store.showWarning).not.toHaveBeenCalled()
})

it('links to Issues if the first status check failed without a prior review', async () => {
  store.reviewUnavailable = true
  const { wrapper } = await open()
  expect(wrapper.get('a').attributes('href')).toBe('https://github.com/merak824/RecurdreamApi/issues')
  expect(wrapper.text()).not.toContain('version.releasePaused')
  expect(store.showWarning).not.toHaveBeenCalled()
})

it('starts checks on admin login and hides the reminder on logout', async () => {
  auth.isAdmin = false
  store.releaseReview = review
  const wrapper = mount(VersionBadge)
  auth.isAdmin = true
  await nextTick()
  expect(store.fetchVersion).toHaveBeenCalledOnce()
  expect(store.showWarning).toHaveBeenCalledWith('version.reviewToast', 8000)
  await wrapper.get('button').trigger('click')
  auth.isAdmin = false
  await nextTick()
  expect(store.hideToast).toHaveBeenCalledWith('review-notice')
  expect(wrapper.find('a').exists()).toBe(false)
  await vi.advanceTimersByTimeAsync(15 * 60_000)
  expect(store.fetchVersion).toHaveBeenCalledOnce()
})

it('never checks for or reveals review details to a non-admin', async () => {
  auth.isAdmin = false
  store.releaseReview = review
  const wrapper = mount(VersionBadge, { props: { version: '0.2.32-rd.1' } })
  await vi.advanceTimersByTimeAsync(15 * 60_000)
  expect(wrapper.text()).toBe('v0.2.32-rd.1')
  expect(store.fetchVersion).not.toHaveBeenCalled()
  expect(store.showWarning).not.toHaveBeenCalled()
})

it('periodically checks only visible administrator tabs and stops on unmount', async () => {
  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  const wrapper = mount(VersionBadge)
  expect(store.fetchVersion).toHaveBeenCalledOnce()
  hidden.mockReturnValue(true)
  await vi.advanceTimersByTimeAsync(15 * 60_000)
  expect(store.fetchVersion).toHaveBeenCalledOnce()
  hidden.mockReturnValue(false)
  document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(15 * 60_000)
  expect(store.fetchVersion).toHaveBeenCalledTimes(3)
  wrapper.unmount()
  await vi.advanceTimersByTimeAsync(15 * 60_000)
  expect(store.fetchVersion).toHaveBeenCalledTimes(3)
  hidden.mockRestore()
})

it('installs the displayed release, then requires both health and the actual target version', async () => {
  api.performUpdate.mockResolvedValue({ version: target, need_restart: true })
  api.getVersion.mockResolvedValueOnce({ version: store.currentVersion }).mockResolvedValueOnce({ version: target })
  const { wrapper, click } = await open()
  expect(wrapper.text()).toContain('同步上游')
  expect(wrapper.find('b').exists()).toBe(false)
  expect(wrapper.text()).not.toContain('version.pipelineStatus')
  await click('updateNow')
  expect(api.performUpdate).toHaveBeenCalledWith(target, 'assets')
  expect(wrapper.text()).toContain('version.pending')
  expect(wrapper.text()).toContain(store.currentVersion)
  expect(wrapper.text()).not.toContain('version.updateNow')
  expect(api.restartService).not.toHaveBeenCalled()
  await click('restartNow')
  await vi.advanceTimersByTimeAsync(600)
  expect(reload).not.toHaveBeenCalled()
  await vi.advanceTimersByTimeAsync(500)
  expect(reload).toHaveBeenCalledOnce()
})

it('restores a pending update after refresh and never reports a mismatched restart as successful', async () => {
  store.pendingVersion = target
  store.hasUpdate = false
  api.getVersion.mockResolvedValue({ version: store.currentVersion })
  const { wrapper, click } = await open()
  await click('restartNow')
  await vi.advanceTimersByTimeAsync(31000)
  expect(reload).not.toHaveBeenCalled()
  expect(wrapper.text()).toContain('version.restartUnconfirmed')
})

it('can undo an installation before restart with a confirmed local restore', async () => {
  store.backupAvailable = true
  store.pendingVersion = target
  store.hasUpdate = false
  vi.spyOn(window, 'confirm').mockReturnValueOnce(false).mockReturnValueOnce(true)
  api.rollback.mockResolvedValue({ need_restart: false })
  const { wrapper, click } = await open()
  await click('restoreBackup')
  expect(api.rollback).not.toHaveBeenCalled()
  await click('restoreBackup')
  expect(api.rollback).toHaveBeenCalledWith()
  expect(wrapper.text()).not.toContain('version.restartNow')
  expect(store.fetchVersion).toHaveBeenCalledWith(true)
})

it('keeps history accessible alongside a newer release without upstream install commands', async () => {
  api.getRollbackVersions.mockResolvedValue({ versions: [{ version: '0.2.32-rd.1' }] })
  const { wrapper, click } = await open()
  await click('rollback')
  const row = wrapper.findAll('button').find(b => b.text().includes('0.2.32-rd.1'))!
  await row.trigger('click')
  expect(wrapper.text()).not.toContain('install.sh')
  api.rollback.mockResolvedValue({ version: '0.2.32-rd.1', need_restart: true })
  await click('rollbackConfirm')
  expect(api.rollback).toHaveBeenCalledWith('0.2.32-rd.1')
  expect(wrapper.text()).toContain('version.restartNow')
})
