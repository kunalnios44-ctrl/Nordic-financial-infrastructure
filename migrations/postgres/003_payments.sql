-- Durable payment records and guarded lifecycle transitions.
CREATE TABLE IF NOT EXISTS payments (
    id TEXT PRIMARY KEY,
    transaction_id TEXT NOT NULL,
    amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
    currency TEXT NOT NULL CHECK (currency <> ''),
    created_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'INITIATED'
        CHECK (status IN ('INITIATED', 'SETTLED', 'REJECTED')),
    reject_reason TEXT NOT NULL DEFAULT '',
    settled_at TIMESTAMPTZ,
    CONSTRAINT payments_settled_timestamp_check
        CHECK ((status = 'SETTLED') = (settled_at IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS idx_payments_transaction_id
    ON payments(transaction_id);
CREATE INDEX IF NOT EXISTS idx_payments_created_at
    ON payments(created_at);
