-- Durable request idempotency and transactional outbox delivery.
CREATE TABLE IF NOT EXISTS idempotency_records (
    idempotency_key TEXT PRIMARY KEY CHECK (btrim(idempotency_key) <> ''),
    request_key TEXT NOT NULL,
    response TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT 'IN_PROGRESS'
        CHECK (state IN ('IN_PROGRESS', 'COMPLETED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT idempotency_completion_check
        CHECK ((state = 'COMPLETED') = (response <> ''))
);

CREATE INDEX IF NOT EXISTS idx_idempotency_updated_at
    ON idempotency_records(updated_at);

CREATE TABLE IF NOT EXISTS outbox_events (
    id TEXT PRIMARY KEY CHECK (btrim(id) <> ''),
    topic TEXT NOT NULL CHECK (btrim(topic) <> ''),
    payload TEXT NOT NULL CHECK (btrim(payload) <> ''),
    status TEXT NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'PROCESSING', 'PUBLISHED')),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    available_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    locked_until TIMESTAMPTZ,
    locked_by TEXT NOT NULL DEFAULT '',
    published_at TIMESTAMPTZ,
    last_error TEXT NOT NULL DEFAULT '',
    CONSTRAINT outbox_lease_state_check
        CHECK ((status = 'PROCESSING') = (locked_until IS NOT NULL AND locked_by <> '')),
    CONSTRAINT outbox_published_state_check
        CHECK ((status = 'PUBLISHED') = (published_at IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS idx_outbox_pending_delivery
    ON outbox_events(available_at, created_at)
    WHERE status IN ('PENDING', 'PROCESSING');
