-- A display label is not a billing identity. Existing probes stay unbound until explicitly assigned.
ALTER TABLE channel_monitors
    ADD COLUMN IF NOT EXISTS group_id bigint REFERENCES groups(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_channel_monitors_group_id ON channel_monitors (group_id) WHERE group_id IS NOT NULL;
