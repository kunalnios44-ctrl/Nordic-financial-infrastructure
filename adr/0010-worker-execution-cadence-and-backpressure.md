# 0010: Worker Execution Cadence, Retries, and Backpressure

- **Status**: Accepted

## Context

Background workers (`cmd/ledger-worker`, `cmd/reconciliation-worker`) process outbox events, settlement updates, and reconciliation batches under variable load, transient upstream delays, and shutdown signals across `SE`, `DK`, `FI`, and `CH`.

## Decision

- Run worker loops with explicit tick intervals, bounded batch handling, and context cancellation (`SIGTERM`/`SIGINT`) for clean shutdown.
- Keep outbox delivery (`internal/outbox`) and mutating handlers (`internal/idempotency`) idempotent so retries and partial batches do not corrupt balances.

## Consequences

- Workers remain predictable under bursty traffic without unbounded memory or queue growth.
- Operational runbooks and observability metrics can track worker lag and retry behavior cleanly.
