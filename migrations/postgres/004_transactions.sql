-- Durable transaction records and guarded lifecycle transitions.
CREATE TABLE IF NOT EXISTS transactions (
    id TEXT PRIMARY KEY,
    from_account TEXT NOT NULL CHECK (from_account <> ''),
    to_account TEXT NOT NULL CHECK (to_account <> ''),
    amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
    currency TEXT NOT NULL CHECK (currency IN ('SEK', 'DKK', 'NOK', 'EUR')),
    created_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'COMPLETED', 'FAILED')),
    CONSTRAINT transactions_distinct_accounts_check
        CHECK (from_account <> to_account)
);

CREATE INDEX IF NOT EXISTS idx_transactions_created_at
    ON transactions(created_at);
CREATE INDEX IF NOT EXISTS idx_transactions_status_created_at
    ON transactions(status, created_at);
