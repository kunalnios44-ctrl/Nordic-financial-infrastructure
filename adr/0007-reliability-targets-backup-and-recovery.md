# ADR-0007: Reliability Targets, Backup, and Recovery Posture

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Financial records require durable persistence and a defined recovery strategy. PostgreSQL protects committed records from ordinary process restarts, while backup and disaster recovery require separate operational controls.

## Decision
- Persist accounts, payments, transactions, journal records, and outbox events in PostgreSQL.
- Use database transactions for related financial writes.
- Keep schema migration history and checksums for controlled schema evolution.
- Treat backup retention, restore drills, and measured RPO/RTO as separate operational requirements.
- Validate restored data with database integrity checks and ledger reconciliation.
- Publish no recovery objective or restore guarantee without measured evidence.

## Consequences
Committed PostgreSQL data survives application process restarts. Database availability, storage protection, backups, and restore testing remain infrastructure responsibilities. A persistent database alone does not protect against storage loss, corruption, or operator error.

## Alternatives Considered
In-memory-only financial persistence was rejected. Treating schema migrations as a backup strategy was rejected. Publishing unmeasured RPO/RTO targets was rejected.

## Implementation Evidence
internal/ledger/postgres.go, internal/paymentflow/postgres.go, internal/outbox/postgres.go, migrations/postgres/runner.go, and cmd/reconciliation-worker/main.go. No backup/restore automation is claimed by this decision.