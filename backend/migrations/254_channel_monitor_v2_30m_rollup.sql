-- Allow the 30-minute rollup tier (bucket_seconds = 1800) used by the 12h view.
ALTER TABLE channel_monitor_v2_metrics_rollup
    DROP CONSTRAINT IF EXISTS channel_monitor_v2_metrics_rollup_bucket_seconds_check;
ALTER TABLE channel_monitor_v2_metrics_rollup
    ADD CONSTRAINT channel_monitor_v2_metrics_rollup_bucket_seconds_check
    CHECK (bucket_seconds IN (300, 1800, 3600, 43200, 86400));

ALTER TABLE channel_monitor_v2_user_metrics_rollup
    DROP CONSTRAINT IF EXISTS channel_monitor_v2_user_metrics_rollup_bucket_seconds_check;
ALTER TABLE channel_monitor_v2_user_metrics_rollup
    ADD CONSTRAINT channel_monitor_v2_user_metrics_rollup_bucket_seconds_check
    CHECK (bucket_seconds IN (300, 1800, 3600, 43200, 86400));

ALTER TABLE channel_monitor_v2_error_metrics_rollup
    DROP CONSTRAINT IF EXISTS channel_monitor_v2_error_metrics_rollup_bucket_seconds_check;
ALTER TABLE channel_monitor_v2_error_metrics_rollup
    ADD CONSTRAINT channel_monitor_v2_error_metrics_rollup_bucket_seconds_check
    CHECK (bucket_seconds IN (300, 1800, 3600, 43200, 86400));

ALTER TABLE channel_monitor_v2_latency_histograms_rollup
    DROP CONSTRAINT IF EXISTS channel_monitor_v2_latency_histograms_roll_bucket_seconds_check;
ALTER TABLE channel_monitor_v2_latency_histograms_rollup
    ADD CONSTRAINT channel_monitor_v2_latency_histograms_roll_bucket_seconds_check
    CHECK (bucket_seconds IN (300, 1800, 3600, 43200, 86400));
