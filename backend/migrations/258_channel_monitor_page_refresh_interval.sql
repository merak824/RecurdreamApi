-- V1 previously polled at min(60, default probe interval). Copy this once.
INSERT INTO settings (key, value)
SELECT 'channel_monitor_v1_page_refresh_interval_seconds',
       COALESCE((SELECT CASE WHEN trim(value) ~ '^[0-9]{1,4}$' AND trim(value) <> '0'
                             THEN GREATEST(15, LEAST(60, trim(value)::int))::text END
                 FROM settings WHERE key = 'channel_monitor_default_interval_seconds'), '60')
ON CONFLICT (key) DO NOTHING;

-- Separate user-facing page polling from V2 background aggregation cadence.
ALTER TABLE channel_monitor_v2_config
    ADD COLUMN page_refresh_interval_seconds INTEGER;

-- Preserve the existing effective page refresh interval for installations where
-- the page previously followed refresh_interval_seconds.
UPDATE channel_monitor_v2_config
SET page_refresh_interval_seconds = refresh_interval_seconds
WHERE page_refresh_interval_seconds IS NULL;

ALTER TABLE channel_monitor_v2_config
    ALTER COLUMN page_refresh_interval_seconds SET DEFAULT 300,
    ALTER COLUMN page_refresh_interval_seconds SET NOT NULL;

ALTER TABLE channel_monitor_v2_config
    ADD CONSTRAINT channel_monitor_v2_config_page_refresh_interval_seconds_check
    CHECK (page_refresh_interval_seconds BETWEEN 30 AND 3600);