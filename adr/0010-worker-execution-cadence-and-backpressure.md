# ADR-0010: Worker Execution Cadence, Leases, and Backpressure

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Outbox processing must coordinate concurrent workers and recover work after a worker exits. Reconciliation also needs repeatable database checks without modifying ledger history.

## Decision
- Store outbox events and lease state in PostgreSQL.
- Claim bounded batches with FOR UPDATE SKIP LOCKED.
- Record worker identity, attempt count, and lease expiry on each claim.
- Reclaim processing rows after their lease expires.
- Require the current lease owner to acknowledge publication.
- Return failed events to pending state with a scheduled retry time.
- Run the reconciliation worker on a configurable interval against account and journal tables.
- Use signal-aware cancellation and bounded database operations.

## Consequences
Concurrent workers can claim disjoint rows. Expired leases allow unfinished work to be retried. The ledger worker currently parses and normalizes event JSON, logs it, then acknowledges the outbox row; it does not deliver to an external broker. Reconciliation reports account/journal differences and does not repair balances.

## Alternatives Considered
Process-local queues were rejected as the durable event source. Unbounded claims were rejected. Acknowledging without checking lease ownership was rejected. Automatically rewriting ledger balances during reconciliation was rejected.

## Implementation Evidence
internal/outbox/postgres.go, cmd/ledger-worker/main.go, cmd/reconciliation-worker/main.go, and migrations/postgres/005_idempotency_outbox.sql plus 006_outbox_schema_upgrade.sql.