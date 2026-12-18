-- Allow operators to configure a custom aggregation refresh interval (seconds).
-- Previously only the factory presets 60 / 300 were permitted; keep a sane
-- lower bound (30s) to protect the database from overly frequent recomputes and
-- an upper bound of one hour so the monitor never goes fully stale.
ALTER TABLE channel_monitor_v2_config
    DROP CONSTRAINT IF EXISTS channel_monitor_v2_config_refresh_interval_seconds_check;

ALTER TABLE channel_monitor_v2_config
    ADD CONSTRAINT channel_monitor_v2_config_refresh_interval_seconds_check
    CHECK (refresh_interval_seconds BETWEEN 30 AND 3600);
