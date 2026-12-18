import type { MonitorCoverage } from '@/api/channelMonitorV2'

export function monitorBucketStarts(coverage: MonitorCoverage): string[] {
  // X-axis always spans the UI-selected range [requested_start, requested_end).
  // Backend already aligns requested_start/end to local-timezone bucket
  // boundaries (local natural day for 12h/1d buckets), so never re-floor to an
  // epoch multiple here — that would shift non-UTC-aligned buckets.
  const step = Math.max(60, coverage.bucket_seconds) * 1000
  const requestedStart = new Date(coverage.requested_start).getTime()
  const requestedEndRaw = coverage.requested_end
    ? new Date(coverage.requested_end).getTime()
    : NaN
  // Fallback for older payloads without requested_end.
  const dataThrough = new Date(coverage.data_through).getTime()
  const end = Number.isFinite(requestedEndRaw) && requestedEndRaw > requestedStart
    ? requestedEndRaw
    : dataThrough
  if (![requestedStart, end].every(Number.isFinite) || requestedStart >= end) return []
  const starts: string[] = []
  for (let cursor = requestedStart; cursor < end; cursor += step) {
    starts.push(new Date(cursor).toISOString())
  }
  return starts
}
