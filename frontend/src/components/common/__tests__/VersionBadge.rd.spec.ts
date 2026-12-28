import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { ReleaseReview } from '@/api/admin/system'
import VersionBadge from '../VersionBadge.vue'

const api = vi.hoisted(() => ({
  getVersion: vi.fn(), restartService: vi.fn(), performUpdate: vi.fn(),
  rollback: vi.fn(), getRollbackVersions: vi.fn(), getLocalBackup: vi.fn()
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
  mobileOpen: false, reviewUnavailable: false, showWarning: vi.fn(), hideToast: vi.fn(),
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
  api.getLocalBackup.mockResolvedValue(null)
  api.getRollbackVersions.mockResolvedValue({ versions: [] })
  store.showWarning.mockReturnValue('review-notice')
  auth.isAdmin = true
  sessionStorage.clear()
  Object.assign(store, { mobileOpen: false, pendingVersion: '', hasUpdate: true, backupAvailable: false,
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

it('keeps the mobile review badge and link accessible without a toast over the open sidebar', async () => {
  store.releaseReview = review
  const wrapper = mount(VersionBadge)
  expect(store.showWarning).toHaveBeenCalledOnce()
  store.mobileOpen = true
  await nextTick()
  expect(store.hideToast).toHaveBeenCalledWith('review-notice')
  store.releaseReview = { ...review, issue: 2 }
  await nextTick()
  await wrapper.get('button').trigger('click')
  expect(wrapper.get('button').text()).toContain('version.conflictBadge')
  expect(wrapper.get('a').attributes('href')).toBe('https://github.com/merak824/RecurdreamApi/issues/2')
  expect(store.showWarning).toHaveBeenCalledOnce()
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
  api.rollback.mockResolvedValue({ need_restart: false })
  const { wrapper, click } = await open()
  expect(wrapper.text()).not.toContain('version.rollback')
  await click('restoreBackup')
  expect(api.rollback).not.toHaveBeenCalled()
  await wrapper.get('button').trigger('keydown.esc')
  expect(wrapper.text()).not.toContain('version.undoConfirm')
  await click('restoreBackup')
  await click('undoConfirm')
  expect(api.rollback).toHaveBeenCalledWith({ undo_version: target })
  expect(wrapper.text()).not.toContain('version.restartNow')
  expect(store.fetchVersion).toHaveBeenCalledWith(true)
})

it('keeps history accessible alongside a newer release without upstream install commands', async () => {
  api.getRollbackVersions.mockResolvedValue({ versions: [{ version: '0.2.32-rd.1', fingerprint: 'package' }] })
  const { wrapper, click } = await open()
  await click('rollback')
  const row = wrapper.findAll('button').find(b => b.text().includes('0.2.32-rd.1'))!
  await row.trigger('click')
  expect(wrapper.text()).not.toContain('install.sh')
  api.rollback.mockResolvedValue({ version: '0.2.32-rd.1', need_restart: true })
  await click('rollbackConfirm')
  expect(api.rollback).toHaveBeenCalledWith({ version: '0.2.32-rd.1', fingerprint: 'package' })
  expect(wrapper.text()).toContain('version.restartNow')
})

const backup = { version: '0.2.32-rd.1', fingerprint: 'sha256', backed_up_at: '2026-12-28T02:10:00Z' }

it('unifies local and remote versions with the local copy first and no duplicate downloads', async () => {
  store.backupAvailable = true
  api.getLocalBackup.mockResolvedValue(backup)
  api.getRollbackVersions.mockResolvedValue({ versions: [
    { version: backup.version, fingerprint: 'remote' },
    { version: '0.2.31-rd.3', published_at: '2026-12-27T13:00:00Z' }
  ] })
  const { wrapper, click } = await open()
  expect(api.getLocalBackup).not.toHaveBeenCalled()
  expect(wrapper.text()).not.toContain('version.restoreBackup')
  expect(wrapper.text()).toContain('version.backupHint')
  await click('rollback')
  const rows = wrapper.findAll('li button')
  expect(rows).toHaveLength(2)
  expect(rows[0].text()).toContain('version.localBackup')
  expect(rows[0].get('time').attributes('datetime')).toBe(backup.backed_up_at)
  expect(rows[1].text()).toContain('version.remoteRelease')
  store.hasUpdate = false
  await rows[1].trigger('click')
  expect(wrapper.text()).toContain('version.backupReplaced')
  expect(wrapper.text()).not.toContain('version.backupConsumed')
  await wrapper.findAll('button').find(b => b.text() === 'common.cancel')!.trigger('click')
  await rows[0].trigger('click')
  expect(wrapper.text()).not.toContain('version.backupReplaced')
  expect(wrapper.text()).toContain('version.rdRollbackWarning')
  expect(wrapper.text()).toContain('version.backupConsumed')
  expect(api.rollback).not.toHaveBeenCalled()
  await wrapper.findAll('button').find(b => b.text() === 'common.cancel')!.trigger('click')
  expect(wrapper.text()).not.toContain('version.rollbackConfirm')
  await rows[0].trigger('click')
  api.rollback.mockResolvedValue({ version: backup.version, need_restart: true })
  await click('rollbackConfirm')
  expect(api.rollback).toHaveBeenCalledWith({ backup_version: backup.version, fingerprint: backup.fingerprint })
  expect(wrapper.text()).toContain('version.restartNow')
  expect(wrapper.text()).not.toContain('version.restoreBackup')
  expect(store.backupAvailable).toBe(false)
  expect(store.pendingVersion).toBe(backup.version)
  expect(api.restartService).not.toHaveBeenCalled()
})

it('keeps a verified backup usable while GitHub is still loading and after it fails', async () => {
  store.backupAvailable = true
  api.getLocalBackup.mockResolvedValue(backup)
  let fail!: () => void
  api.getRollbackVersions.mockReturnValueOnce(new Promise((_, reject) => { fail = () => reject(new Error('offline')) }))
  const { wrapper, click } = await open()
  await click('rollback')
  expect(wrapper.text()).toContain('version.historyChecking')
  expect(wrapper.text()).toContain(backup.version)
  await wrapper.get('li button').trigger('click')
  expect(wrapper.text()).toContain('version.rollbackConfirm')
  await wrapper.get('li button').trigger('keydown.esc')
  fail()
  await vi.advanceTimersByTimeAsync(0)
  expect(wrapper.text()).toContain('version.historyUnavailable')
  expect(wrapper.text()).not.toContain('version.noRollbackVersions')
  await click('retry')
  expect(api.getLocalBackup).toHaveBeenCalledOnce()
  expect(wrapper.text()).not.toContain('version.historyUnavailable')
  expect(wrapper.text()).toContain(backup.version)
})

it('offers the online copy on backup failure and rejects a mismatched result', async () => {
  api.getLocalBackup.mockRejectedValue(new Error('bad digest'))
  api.getRollbackVersions.mockResolvedValue({ versions: [{ version: backup.version, fingerprint: 'remote' }] })
  api.rollback.mockResolvedValue({ version: 'wrong', need_restart: true })
  const { wrapper, click } = await open()
  await click('rollback')
  expect(wrapper.text()).toContain('version.backupUnavailable')
  await wrapper.get('li button').trigger('click')
  await click('rollbackConfirm')
  expect(api.rollback).toHaveBeenCalledWith({ version: backup.version, fingerprint: 'remote' })
  expect(wrapper.text()).toContain('version.versionMismatch')
  expect(wrapper.text()).not.toContain('version.restartNow')
})

it('shows the empty state only after both lookups and clears history on a forced check', async () => {
  const { wrapper, click } = await open()
  await click('rollback')
  expect(wrapper.text()).toContain('version.noRollbackVersions')
  api.getLocalBackup.mockResolvedValue({ ...backup, newer: true, version: target })
  await click('checkUpdates')
  await click('rollback')
  expect(wrapper.text()).not.toContain('version.noRollbackVersions')
  expect(wrapper.text()).toContain('version.restoreAction')
  expect(api.getLocalBackup).toHaveBeenCalledTimes(2)
})

it('does not switch an online selection to a local restore when the response order changes', async () => {
  let finish!: () => void
  api.getLocalBackup.mockReturnValueOnce(new Promise(resolve => { finish = () => resolve(backup) }))
  api.getRollbackVersions.mockResolvedValue({ versions: [{ version: backup.version }] })
  const { wrapper, click } = await open()
  await click('rollback')
  expect(wrapper.find('li button').exists()).toBe(false)
  expect(wrapper.text()).toContain('version.backupChecking')
  finish()
  await vi.advanceTimersByTimeAsync(0)
  expect(wrapper.findAll('li button')).toHaveLength(1)
  expect(wrapper.get('li button').text()).toContain('version.localBackup')
})
