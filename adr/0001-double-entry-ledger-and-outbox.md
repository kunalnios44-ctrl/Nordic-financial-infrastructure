# ADR-0001: Double-Entry Ledger and Transactional Outbox

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Financial transfers must update account balances, journal records, payment state, and event intent consistently. Process-local maps cannot provide durable financial state or restart recovery.

## Decision
- Use PostgreSQL 16 for account, payment, transaction, journal, and outbox records.
- Store monetary amounts as integer minor units with an explicit currency.
- Validate balanced debit/credit postings before persistence.
- Execute each payment transfer in one PostgreSQL transaction.
- Lock affected account rows in stable ID order with FOR UPDATE.
- Insert the outbox event in the same transaction as the payment and ledger writes.
- Use database primary keys and unique constraints as durable duplicate boundaries.

## Consequences
Committed financial records survive application restarts. A failed transfer rolls back its related writes. Account locks serialize conflicting balance updates. Outbox persistence is durable, while downstream delivery remains a separate worker concern.

## Alternatives Considered
In-memory-only ledger state was rejected because it is not durable. Publishing before database commit was rejected because it can expose events for rolled-back transfers. Updating balances outside a transaction was rejected because partial financial writes are unsafe.

## Implementation Evidence
internal/ledger/postgres.go, internal/paymentflow/postgres.go, internal/outbox/postgres.go, migrations/postgres/, and docker-compose.yml (PostgreSQL 16).