/**
 * System API endpoints for admin operations
 */

import { apiClient } from '../client'

export interface ReleaseInfo {
  name: string
  body: string
  published_at: string
  html_url: string
}

export interface ReleaseReview {
  issue: number
  version: string
  conflicts: boolean
  database: boolean
}

export interface VersionInfo {
  current_version: string
  latest_version: string
  has_update: boolean
  release_info?: ReleaseInfo
  cached: boolean
  warning?: string
  release_review?: ReleaseReview
  review_unavailable?: boolean
  no_release?: boolean
  blocked_reason?: string
  build_type: string // "source" for manual builds, "release" for CI builds
  target_version?: string
  release_channel?: string
  release_fingerprint?: string
  pending_version?: string
  backup_available?: boolean
}

/**
 * Get current version
 */
export async function getVersion(): Promise<{ version: string }> {
  const { data } = await apiClient.get<{ version: string }>('/admin/system/version')
  return data
}

/**
 * Check for updates
 * @param force - Force refresh from GitHub API
 */
export async function checkUpdates(force = false): Promise<VersionInfo> {
  const { data } = await apiClient.get<VersionInfo>('/admin/system/check-updates', {
    params: force ? { force: 'true' } : undefined
  })
  return data
}

export interface UpdateResult {
  message?: string
  already_up_to_date?: boolean
  current_version?: string
  latest_version?: string
  need_restart: boolean
  operation_id?: string
  version?: string
}

export interface RollbackVersionInfo {
  version: string
  published_at: string
  html_url: string
  fingerprint?: string
}

export interface LocalBackup {
  version: string
  backed_up_at: string
  fingerprint: string
  newer?: boolean
}

// This request never waits for GitHub. Only history expansion inspects the backup binary.
export async function getLocalBackup(): Promise<LocalBackup | null> {
  const { data } = await apiClient.get<{ backup: LocalBackup | null }>(
    '/admin/system/rollback-versions', { params: { source: 'local' } }
  )
  return data.backup
}

export type RollbackTarget =
  | { version: string; fingerprint?: string }
  | { backup_version: string; fingerprint: string }
  | { undo_version: string }

/**
 * Get versions available for rollback (up to 3 versions older than current)
 */
export async function getRollbackVersions(): Promise<{ versions: RollbackVersionInfo[] }> {
  const { data } = await apiClient.get<{ versions: RollbackVersionInfo[] }>(
    '/admin/system/rollback-versions'
  )
  return data
}

/**
 * In-place update/rollback downloads a full release binary from GitHub, which
 * can take several minutes on slow links. The global 30s axios timeout would
 * abort the request mid-download (#4504), so these calls wait as long as the
 * backend allows (15 minutes server-side).
 */
const UPDATE_REQUEST_TIMEOUT_MS = 15 * 60 * 1000

/**
 * Perform system update
 * Downloads and applies the latest version
 */
export async function performUpdate(target: string, fingerprint: string): Promise<UpdateResult> {
  const expected = { expected_version: target, fingerprint }
  const { data } = await apiClient.post<UpdateResult>('/admin/system/update', expected, {
    timeout: UPDATE_REQUEST_TIMEOUT_MS
  })
  return data
}

/**
 * Rollback to a previous version
 * Bind new requests to the displayed package, backup, or pending installation.
 * Older callers may still specify a remote version or omit the body for a local restore.
 */
export async function rollback(target?: RollbackTarget | string): Promise<UpdateResult> {
  const { data } = await apiClient.post<UpdateResult>(
    '/admin/system/rollback',
    typeof target === 'string' ? { version: target } : target,
    { timeout: UPDATE_REQUEST_TIMEOUT_MS }
  )
  return data
}

export interface RestartResult {
  message: string
  operation_id?: string
  boot_id?: string
}

/**
 * Restart the service
 */
export async function restartService(): Promise<RestartResult> {
  const { data } = await apiClient.post<RestartResult>('/admin/system/restart')
  return data
}

export const systemAPI = {
  getVersion,
  checkUpdates,
  performUpdate,
  getRollbackVersions,
  getLocalBackup,
  rollback,
  restartService
}

export default systemAPI
