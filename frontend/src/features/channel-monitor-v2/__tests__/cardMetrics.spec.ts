import { describe, expect, it } from 'vitest'
import type { MonitorCoverage, MonitorMatrixBucket, MonitorMetric } from '@/api/channelMonitorV2'
import { alignedBuckets, cardMetrics, effectiveProbeStatus, probeState } from '../cardMetrics'
import { monitorBucketStarts } from '../monitorBuckets'

const health = { overall: 'warning', ttft: 'critical', error_rate: 'healthy', minimum_sample: 50 } as const
const metric = (success_rate: number, p50_ms: number | null) => ({
  success_rate, error_rate: 0.15, has_requests: true, request_count: 0, cache_rate_available: true,
  ttft: { avg_ms: 500, p50_ms }, cache_rate: 0.756,
} as MonitorMetric)

describe('passive monitor cards', () => {
  it('uses server health and true success even with ignored errors and redacted counts', () => {
    expect(cardMetrics(metric(0.8, 1300), health)).toMatchObject({
      status: 'warning', availability: '80.0%', latency: '1.3s', latencyState: 'critical', cache: '75.6%',
    })
  })

  it('distinguishes no traffic from zero successes and respects insufficient samples', () => {
    expect(cardMetrics({ ...metric(0, null), has_requests: false }, health)).toMatchObject({
      status: 'unknown', availability: '—', latency: '—', cache: '—',
    })
    expect(cardMetrics(metric(0, null), { ...health, overall: 'unknown' })).toMatchObject({
      status: 'unknown', availability: '0.0%', latency: '—',
    })
  })

  it('keeps sparse buckets in chronological order with gaps and handles UTC offsets', () => {
    const starts = monitorBucketStarts({ requested_start: '2026-12-18T08:00:00Z',
      requested_end: '2026-12-18T09:30:00Z', bucket_seconds: 300 } as MonitorCoverage)
    const buckets = [{ bucket_start: '2026-12-18T17:25:00+08:00', metrics: metric(0, 0) },
      { bucket_start: '2026-12-18T08:00:00Z', metrics: metric(1, null) }] as MonitorMatrixBucket[]
    const aligned = alignedBuckets(starts, buckets)
    expect(aligned).toHaveLength(18)
    expect(aligned[0]).toBe(buckets[1])
    expect(aligned[1]).toBeUndefined()
    expect(aligned[17]).toBe(buckets[0])
  })
})

describe('active probe status display threshold', () => {
  it('shows successful probes below 10 seconds as operational, including legacy degraded history', () => {
    expect(effectiveProbeStatus('degraded', 6600)).toBe('operational')
    expect(probeState('degraded', 6600)).toBe('healthy')
  })

  it('shows successful probes at or above 10 seconds as degraded', () => {
    expect(effectiveProbeStatus('operational', 10_000)).toBe('degraded')
    expect(probeState('operational', 10_000)).toBe('warning')
  })

  it('preserves explicit failures and degraded statuses without latency data', () => {
    expect(effectiveProbeStatus('failed', 6600)).toBe('failed')
    expect(effectiveProbeStatus('error', 6600)).toBe('error')
    expect(effectiveProbeStatus('degraded', null)).toBe('degraded')
  })
})
