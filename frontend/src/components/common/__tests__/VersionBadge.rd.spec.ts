import { enableAutoUnmount, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import VersionBadge from '../VersionBadge.vue'

const api = vi.hoisted(() => ({
  getVersion: vi.fn(), restartService: vi.fn(), performUpdate: vi.fn(),
  rollback: vi.fn(), getRollbackVersions: vi.fn()
}))
vi.mock('@/api/admin/system', () => api)
vi.mock('@/stores', () => ({ useAppStore: () => store, useAuthStore: () => ({ isAdmin: true }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: false, copyToClipboard: vi.fn() }) }))
enableAutoUnmount(afterEach)

const target = '0.2.33-rd.1'
const store = reactive({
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
  Object.assign(store, { pendingVersion: '', hasUpdate: true, backupAvailable: false })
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
