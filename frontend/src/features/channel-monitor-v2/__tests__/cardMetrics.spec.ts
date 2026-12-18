import { describe, expect, it } from 'vitest'
import type { MonitorCoverage, MonitorMatrixBucket, MonitorMetric } from '@/api/channelMonitorV2'
import { alignedMetrics, cardMetrics } from '../cardMetrics'
import { monitorBucketStarts } from '../monitorBuckets'

const thresholds = { warning_ttft_ms: 3000, critical_ttft_ms: 10000 }
const metric = (error_rate: number, avg_ms: number | null) => ({
  error_rate, request_count: 0, cache_rate_numerator: 756, cache_rate_denominator: 1000, cache_rate_available: true, ttft: { avg_ms, p50_ms: 1234, sample_count: avg_ms == null ? 0 : 1 }, cache_rate: 0.756,
} as MonitorMetric)

describe('passive monitor cards', () => {
  it.each([
    [0.3, 2999, 'healthy'], [0.7, 100, 'warning'], [0.701, 50, 'critical'],
    [0.02, 3000, 'warning'], [0.5, 10000, 'critical'], [1, null, 'critical'],
  ] as const)('uses the worse band for error rate %s and average TTFT %s', (error, latency, status) => {
    expect(cardMetrics(metric(error, latency), thresholds).status).toBe(status)
  })

  it('preserves rates when counts are redacted and does not invent an average TTFT', () => {
    expect(cardMetrics(metric(0.037, null), thresholds)).toMatchObject({
      availability: '96.3%', latency: '—', cache: '75.6%', latencyState: 'unknown',
    })
  })

  it('keeps sparse buckets in chronological order with gaps and handles UTC offsets', () => {
    const starts = monitorBucketStarts({ requested_start: '2026-12-18T08:00:00Z',
      requested_end: '2026-12-18T09:30:00Z', bucket_seconds: 300 } as MonitorCoverage)
    const buckets = [{ bucket_start: '2026-12-18T17:25:00+08:00', metrics: metric(0, 0) },
      { bucket_start: '2026-12-18T08:00:00Z', metrics: metric(1, null) }] as MonitorMatrixBucket[]
    const aligned = alignedMetrics(starts, buckets)
    expect(aligned).toHaveLength(18)
    expect(aligned[0]).toBe(buckets[1].metrics)
    expect(aligned[1]).toBeUndefined()
    expect(aligned[17]).toBe(buckets[0].metrics)
  })
})
