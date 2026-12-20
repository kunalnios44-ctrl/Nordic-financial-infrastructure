-- Compatibility bridge: this file sorts immediately before 005 so the
-- original outbox table has the columns required by 005's delivery index.
-- The final constraints and payload normalization are applied in migration 006.
ALTER TABLE outbox_events
    ADD COLUMN IF NOT EXISTS topic TEXT,
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'PENDING',
    ADD COLUMN IF NOT EXISTS attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS available_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS locked_by TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS last_error TEXT NOT NULL DEFAULT '';

UPDATE outbox_events
SET topic = COALESCE(NULLIF(topic, ''), event_type, 'legacy.unknown');
