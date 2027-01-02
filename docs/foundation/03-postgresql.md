# 03 — PostgreSQL and Persistence

## Why PostgreSQL is central

The repository uses PostgreSQL 16 as durable storage for account balances, payments, transactions, journal entries/lines, idempotency records, and outbox events. Financial state must survive process restarts and related writes must not be left partially committed.

## Data model at a glance

The main concepts visible in the code and migrations are:

- `accounts`: currency, status, current balance, and opening balance.
- `payments`: payment identity, transaction reference, amount, currency, and lifecycle status.
- `transactions`: source/destination accounts and transfer details.
- `journal_entries` and `journal_lines`: the accounting record of postings.
- `idempotency_records`: request fingerprint, cached response, and request state.
- `outbox_events`: durable event intent, payload, status, lease, retry timing, and error information.

Use the SQL migrations as the authoritative schema. This guide intentionally does not reproduce every column or constraint because migrations can evolve.

## Transaction boundary

`internal/paymentflow/postgres.go` performs the payment transfer in one SQL transaction. The flow includes:

1. Insert payment and transaction records.
2. Lock the source and destination account rows.
3. Validate currency and debit/credit operations.
4. Insert journal entry and journal lines.
5. Update both account balances.
6. Settle the payment and complete the transaction.
7. Insert the outbox event.
8. Commit.

If a statement fails before commit, the deferred rollback prevents the partial transaction from being committed. The outbox event is inserted in the same transaction as the business writes.

## Row locking and concurrency

The transfer sorts the two account IDs and locks rows in that stable order using `SELECT ... FOR UPDATE`. This serializes concurrent balance changes to those account rows and reduces deadlock risk for opposite-direction transfers.

The transfer uses PostgreSQL Read Committed isolation and retries the full transaction for serialization failures (`40001`) and deadlocks (`40P01`), with bounded attempts and backoff. Do not claim that every possible concurrency anomaly is impossible; explain the specific locking and retry strategy.

## Money storage

Amounts are stored as integer minor units with an explicit currency. This avoids floating-point representation errors in financial amounts. Currency matching is checked before transfer. Formatting a value for display is separate from storing it.

## Migrations

The migration runner embeds SQL migrations, uses a PostgreSQL advisory transaction lock, and checks historical migration checksums. Schema changes should be additive and reviewed; do not edit an already-applied migration casually. Inspect `migrations/postgres/` for the current migration sequence and constraints.

## Verification ideas

With PostgreSQL available:

```bash
docker compose up -d postgres
make test
make race
make verify
```

These commands are procedures, not evidence that they were run in this documentation change. For a real database demonstration, inspect rows before and after a transfer and verify that all expected writes commit together.

## Review checklist

- Which writes belong to one business transaction?
- Which rows are locked, and in what order?
- Which database constraints provide durable uniqueness?
- What happens if a statement fails before commit?
- How are schema changes versioned?
- Are monetary amounts represented without floating point?

## Evidence locations

- `internal/paymentflow/postgres.go`
- `internal/ledger/postgres.go`
- `migrations/postgres/`
- `migrations/postgres/runner.go`
- `docker-compose.yml`
