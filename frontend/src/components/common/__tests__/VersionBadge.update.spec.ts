import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import VersionBadge from '../VersionBadge.vue'

const { store, performUpdate } = vi.hoisted(() => ({
  store: {
    currentVersion: '0.2.32-rd.1', latestVersion: '0.2.33-rd.1', hasUpdate: true,
    releaseChannel: 'rd', releaseFingerprint: 'asset', buildType: 'source',
    fetchVersion: vi.fn(), versionWarning: '', updateBlockedReason: ''
  },
  performUpdate: vi.fn()
}))
vi.mock('@/api/admin/system', () => ({ performUpdate }))
vi.mock('@/stores', () => ({ useAppStore: () => store, useAuthStore: () => ({ isAdmin: true }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it.each(['source', 'container'])('allows checks only in a %s build', async (mode) => {
  store.buildType = mode === 'source' ? 'source' : 'release'
  store.updateBlockedReason = mode === 'container' ? 'read-only' : ''
  const wrapper = mount(VersionBadge)
  await wrapper.get('button').trigger('click')
  expect(wrapper.text()).toContain(store.latestVersion)
  expect(wrapper.text()).not.toContain('version.updateNow')
  expect(wrapper.text()).not.toContain('version.rollback')
  await wrapper.findAll('button').find(b => b.text().includes('version.checkUpdates'))!.trigger('click')
  expect(store.fetchVersion).toHaveBeenCalledWith(true)
  expect(performUpdate).not.toHaveBeenCalled()
  wrapper.unmount()
})
