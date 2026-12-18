import type { HealthState, MonitorConfig, MonitorMatrixBucket, MonitorMetric } from '@/api/channelMonitorV2'
import { formatMonitorMs } from './monitorFormat'

export type CardThresholds = Pick<MonitorConfig['health_thresholds'], 'warning_ttft_ms' | 'critical_ttft_ms'>

// V2 redacts request counts for non-admins. Only a missing time slot denotes no traffic.
export function cardMetrics(metrics: MonitorMetric, thresholds: CardThresholds) {
  const error = metrics.error_rate
  const ttft = metrics.ttft.avg_ms
  const availabilityState = error <= 0.3 ? 'healthy' : error <= 0.7 ? 'warning' : 'critical'
  const latencyState = ttft == null ? 'unknown' : ttft >= thresholds.critical_ttft_ms ? 'critical'
    : ttft >= thresholds.warning_ttft_ms ? 'warning' : 'healthy'
  const states: HealthState[] = [availabilityState, latencyState]
  const status = states.includes('critical') ? 'critical' : states.includes('warning') ? 'warning' : 'healthy'
  return {
    status, availabilityState, latencyState,
    availability: `${((1 - error) * 100).toFixed(1)}%`,
    cache: metrics.cache_rate_available ? `${(metrics.cache_rate * 100).toFixed(1)}%` : '—',
    latency: ttft == null ? '—' : formatMonitorMs(ttft),
  }
}

export function alignedMetrics(starts: string[], buckets: MonitorMatrixBucket[]) {
  const byStart = new Map(buckets.map(b => [Date.parse(b.bucket_start), b.metrics]))
  return starts.map(start => byStart.get(Date.parse(start)))
}
