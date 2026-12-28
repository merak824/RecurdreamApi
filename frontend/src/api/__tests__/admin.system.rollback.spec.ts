import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
}))

vi.mock('../client', () => ({
  apiClient: {
    get,
    post,
  },
}))

import {
  getLocalBackup,
  getRollbackVersions,
  performUpdate,
  rollback,
  type RollbackVersionInfo
} from '@/api/admin/system'

describe('admin system rollback API', () => {
  beforeEach(() => {
    get.mockReset()
    post.mockReset()
  })

  it('getRollbackVersions fetches the rollback version list', async () => {
    const versions: RollbackVersionInfo[] = [
      {
        version: '0.1.146',
        published_at: '2026-07-07T00:00:00Z',
        html_url: 'https://github.com/Wei-Shaw/sub2api/releases/tag/v0.1.146'
      }
    ]
    get.mockResolvedValue({ data: { versions } })

    const result = await getRollbackVersions()

    expect(get).toHaveBeenCalledWith('/admin/system/rollback-versions')
    expect(result.versions).toEqual(versions)
  })

  it('selects local history without depending on an online version query', async () => {
    const backup = { version: '0.2.32-rd.2', fingerprint: 'binary', backed_up_at: '2026-12-28T00:00:00Z' }
    get.mockResolvedValue({ data: { backup } })
    expect(await getLocalBackup()).toEqual(backup)
    expect(get).toHaveBeenCalledWith('/admin/system/rollback-versions', { params: { source: 'local' } })
  })

  it.each([
    { version: '0.2.32-rd.2', fingerprint: 'archive' },
    { backup_version: '0.2.32-rd.2', fingerprint: 'binary' },
    { undo_version: '0.2.33-rd.1' }
  ])('preserves the selected rollback target %o', async target => {
    post.mockResolvedValue({ data: { need_restart: true } })
    await rollback(target)
    expect(post).toHaveBeenCalledWith('/admin/system/rollback', target, { timeout: 15 * 60 * 1000 })
  })

  it('rollback posts the target version in the request body', async () => {
    post.mockResolvedValue({ data: { message: 'ok', need_restart: true } })

    const result = await rollback('0.1.146')

    expect(post).toHaveBeenCalledWith(
      '/admin/system/rollback',
      { version: '0.1.146' },
      { timeout: 15 * 60 * 1000 }
    )
    expect(result.need_restart).toBe(true)
  })

  it('rollback without a version posts no body (legacy backup rollback)', async () => {
    post.mockResolvedValue({ data: { message: 'ok', need_restart: true } })

    await rollback()

    expect(post).toHaveBeenCalledWith(
      '/admin/system/rollback',
      undefined,
      { timeout: 15 * 60 * 1000 }
    )
  })

  it('binds an update to the version and package fingerprint displayed to the administrator', async () => {
    post.mockResolvedValue({ data: { need_restart: true } })
    await performUpdate('0.2.33-rd.1', 'commit')
    expect(post).toHaveBeenCalledWith('/admin/system/update',
      { expected_version: '0.2.33-rd.1', fingerprint: 'commit' },
      { timeout: 15 * 60 * 1000 })
  })
})
