# 06 — Transactional Outbox and Worker

## Why an outbox exists

A service often needs to update business data and record that an event should be processed. Writing the business state to PostgreSQL and publishing directly to an external system creates a dual-write problem: one side may succeed while the other fails.

The transactional outbox stores event intent in the same database transaction as the business change. A separate worker processes the durable row later.

## Write path in this repository

During a payment transfer, `internal/paymentflow/postgres.go` inserts an `outbox_events` row before committing the same transaction that writes the payment, transaction, journal, and account balances.

If that transaction rolls back, the outbox row rolls back too. If it commits, the event intent remains available for a worker.

## Claim and lease behavior

`internal/outbox/postgres.go` implements batch claiming:

- Selects available `PENDING` rows or `PROCESSING` rows whose lease has expired.
- Orders candidates by creation time and ID.
- Uses `FOR UPDATE SKIP LOCKED` so concurrent workers can claim disjoint batches without waiting on rows already locked by another worker.
- Marks claimed rows `PROCESSING`, increments attempts, and records worker/lease information.
- Allows the worker holding the active lease to mark a row published.
- Allows a failed event to be returned to `PENDING` with a future availability time.

The lease is important because a worker can crash after claiming a row. Once the lease expires, another worker can claim it.

## Current worker behavior — read carefully

The current `cmd/ledger-worker`:

1. Claims a batch.
2. Parses the event payload as JSON.
3. Re-encodes the JSON and logs it.
4. Marks the event `PUBLISHED` if that processing succeeds.
5. Schedules a retry if payload processing or acknowledgement fails.

It does **not** publish to Kafka, NATS, a webhook, a bank, or an external consumer. The current `PUBLISHED` status means the worker's implemented processing completed; it is not proof of external delivery.

## Delivery semantics and future work

Leases and retries support recoverable processing attempts, but they do not alone guarantee exactly-once side effects in an external system. If an external publisher is added, design for at-least-once delivery and make the consumer or publisher operation idempotent. Persist delivery/acknowledgement semantics that match the real downstream system.

Potential future steps, not current capabilities:

- Add a publisher interface and a real adapter (for example, Kafka or an HTTP webhook).
- Define retry/backoff limits and dead-letter handling.
- Add metrics for queue age, attempts, lease expiry, and failures.
- Add integration tests for two workers claiming concurrently and for lease expiry after a worker crash.

## Evidence locations

- `internal/paymentflow/postgres.go`
- `internal/outbox/postgres.go`
- `cmd/ledger-worker/main.go`
- `migrations/postgres/`
