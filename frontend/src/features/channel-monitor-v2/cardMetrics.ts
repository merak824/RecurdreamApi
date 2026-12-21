import type { HealthState, MonitorHealth, MonitorMatrixBucket, MonitorMetric } from '@/api/channelMonitorV2'
import { formatMonitorMs } from './monitorFormat'

export function probeState(status: string): HealthState {
  if (status === 'operational') return 'healthy'
  if (status === 'degraded') return 'warning'
  if (status === 'failed' || status === 'error') return 'critical'
  return 'unknown'
}

export function availabilityState(percent: number): HealthState {
  return percent >= 70 ? 'healthy' : percent >= 30 ? 'warning' : 'critical'
}

// Counts are redacted for ordinary users. Ignored errors affect the server's
// health score but never increase success_rate.
export function cardMetrics(metrics: MonitorMetric, health: MonitorHealth) {
  const active = metrics.has_requests !== false
  const ttft = metrics.ttft.p50_ms
  const unknown: HealthState = 'unknown'
  return {
    status: active ? health.overall : unknown,
    availabilityState: active ? health.error_rate : unknown,
    latencyState: active ? health.ttft : unknown,
    availability: active && metrics.success_rate != null ? (metrics.success_rate * 100).toFixed(1) + '%' : '—',
    cache: active && metrics.cache_rate_available ? (metrics.cache_rate * 100).toFixed(1) + '%' : '—',
    latency: !active || ttft == null ? '—' : formatMonitorMs(ttft),
  }
}

export function alignedBuckets(starts: string[], buckets: MonitorMatrixBucket[]) {
  const byStart = new Map(buckets.filter(b => b.metrics.has_requests !== false).map(b => [Date.parse(b.bucket_start), b]))
  return starts.map(start => byStart.get(Date.parse(start)))
}
