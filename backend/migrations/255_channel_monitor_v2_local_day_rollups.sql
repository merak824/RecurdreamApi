-- Align 12h / 1d rollup buckets to the local natural day.
-- These tiers were previously bound to UTC midnight (local 08:00 / 20:00 in
-- Asia/Shanghai). Drop the misaligned rows and move the historical backfill
-- cursor to NOW() so it walks backward again and rebuilds the 7d UI window on
-- local 00:00 / 12:00 boundaries.
DELETE FROM channel_monitor_v2_metrics_rollup WHERE bucket_seconds IN (43200, 86400);
DELETE FROM channel_monitor_v2_user_metrics_rollup WHERE bucket_seconds IN (43200, 86400);
DELETE FROM channel_monitor_v2_error_metrics_rollup WHERE bucket_seconds IN (43200, 86400);
DELETE FROM channel_monitor_v2_latency_histograms_rollup WHERE bucket_seconds IN (43200, 86400);

UPDATE channel_monitor_v2_watermarks
SET backfill_cursor = date_trunc('minute', NOW()),
    updated_at = NOW()
WHERE id = 1;
