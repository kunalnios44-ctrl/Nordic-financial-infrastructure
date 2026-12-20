-- Durable account state for the PostgreSQL-backed ledger.
CREATE TABLE IF NOT EXISTS accounts (
    id TEXT PRIMARY KEY,
    currency TEXT NOT NULL CHECK (currency IN ('SEK', 'DKK', 'NOK', 'EUR')),
    status TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'FROZEN', 'CLOSED')),
    balance_minor BIGINT NOT NULL DEFAULT 0 CHECK (balance_minor >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Enforce account references for new journal lines while allowing an existing
-- database to be upgraded without requiring historical account backfill first.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'journal_lines_account_id_fkey'
          AND conrelid = 'journal_lines'::regclass
    ) THEN
        ALTER TABLE journal_lines
            ADD CONSTRAINT journal_lines_account_id_fkey
            FOREIGN KEY (account_id) REFERENCES accounts(id) NOT VALID;
    END IF;
END
$$;

CREATE INDEX IF NOT EXISTS idx_journal_entries_posted_at
    ON journal_entries(posted_at);
CREATE INDEX IF NOT EXISTS idx_journal_lines_account_id
    ON journal_lines(account_id);
