# Double-Entry Ledger and Transactional Outbox

## Ledger Discipline

- `internal/ledger` models balanced double-entry accounting across `domain`, `application`, `infrastructure`, and `ports` boundaries.
- Historical journal entries are treated as append-only records rather than silently mutated in place.

## Transactional Outbox

- `internal/outbox` pairs state changes with durable outbox entries so downstream consumers (`cmd/ledger-worker`, `cmd/reconciliation-worker`) can process events asynchronously without losing consistency across failures.
