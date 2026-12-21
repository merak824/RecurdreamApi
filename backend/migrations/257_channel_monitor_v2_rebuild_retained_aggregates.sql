-- Rebuild retained V2 aggregates from source usage and error logs.
-- The durable cursor can outlive recently pruned or otherwise missing metric rows;
-- moving it to NOW() makes the background worker replay the retained 90-day range
-- in bounded chunks without deleting source data or existing rollups up front.
UPDATE channel_monitor_v2_watermarks
SET backfill_cursor = date_trunc('minute', NOW()),
    updated_at = NOW()
WHERE id = 1;
