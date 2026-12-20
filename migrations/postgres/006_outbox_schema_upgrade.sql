-- Upgrade the original JSONB/event_type outbox without dropping or rewriting event identity.
-- The legacy columns remain available and are kept in sync for older readers.
ALTER TABLE outbox_events
    ADD COLUMN IF NOT EXISTS event_type TEXT,
    ADD COLUMN IF NOT EXISTS topic TEXT,
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'PENDING',
    ADD COLUMN IF NOT EXISTS attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS available_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS locked_by TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS last_error TEXT NOT NULL DEFAULT '';

-- Preserve legacy event_type values and populate the new topic field.
UPDATE outbox_events
SET topic = COALESCE(NULLIF(topic, ''), NULLIF(event_type, ''), 'legacy.unknown'),
    event_type = COALESCE(NULLIF(event_type, ''), NULLIF(topic, ''), 'legacy.unknown');

-- Normalize payload to text so both legacy JSONB and newer text payloads share
-- one stable storage contract. JSONB values are converted losslessly as JSON text.
DO $$
DECLARE payload_type TEXT;
BEGIN
    SELECT data_type INTO payload_type
    FROM information_schema.columns
    WHERE table_schema = current_schema()
      AND table_name = 'outbox_events'
      AND column_name = 'payload';

    IF payload_type = 'jsonb' THEN
        ALTER TABLE outbox_events
            ALTER COLUMN payload TYPE TEXT USING payload::text;
    END IF;
END
$$;

-- Backfill delivery state from the legacy published_at marker.
UPDATE outbox_events
SET status = CASE
    WHEN published_at IS NOT NULL THEN 'PUBLISHED'
    WHEN status IS NULL OR status = '' THEN 'PENDING'
    ELSE status
END,
locked_by = COALESCE(locked_by, ''),
attempts = GREATEST(COALESCE(attempts, 0), 0),
available_at = COALESCE(available_at, created_at, NOW());

ALTER TABLE outbox_events
    ALTER COLUMN event_type SET NOT NULL,
    ALTER COLUMN topic SET NOT NULL,
    ALTER COLUMN status SET DEFAULT 'PENDING',
    ALTER COLUMN attempts SET DEFAULT 0,
    ALTER COLUMN available_at SET DEFAULT NOW(),
    ALTER COLUMN locked_by SET DEFAULT '';

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'outbox_status_valid_check' AND conrelid = 'outbox_events'::regclass) THEN
        ALTER TABLE outbox_events ADD CONSTRAINT outbox_status_valid_check
            CHECK (status IN ('PENDING', 'PROCESSING', 'PUBLISHED'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'outbox_attempts_nonnegative_check' AND conrelid = 'outbox_events'::regclass) THEN
        ALTER TABLE outbox_events ADD CONSTRAINT outbox_attempts_nonnegative_check CHECK (attempts >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'outbox_lease_state_check' AND conrelid = 'outbox_events'::regclass) THEN
        ALTER TABLE outbox_events ADD CONSTRAINT outbox_lease_state_check
            CHECK ((status = 'PROCESSING') = (locked_until IS NOT NULL AND locked_by <> ''));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'outbox_published_state_check' AND conrelid = 'outbox_events'::regclass) THEN
        ALTER TABLE outbox_events ADD CONSTRAINT outbox_published_state_check
            CHECK ((status = 'PUBLISHED') = (published_at IS NOT NULL));
    END IF;
END
$$;

CREATE INDEX IF NOT EXISTS idx_outbox_pending_delivery
    ON outbox_events(available_at, created_at)
    WHERE status IN ('PENDING', 'PROCESSING');
