# ADR-0007: Reliability Targets, Backup, and Recovery Posture

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

Financial software needs explicit recovery objectives, backup procedures and operational targets. The repository includes runbook guidance and infrastructure/observability documentation, but the inspected tree does not contain an implemented backup/restore automation suite, defined SLO/error-budget policy or chaos/fault-injection harness. Core ledger, idempotency, audit and outbox stores are currently in memory.

## Decision

- Treat reliability, backup and recovery statements as operational requirements and guidance until executable automation and tested procedures exist.
- Do not assign RPO/RTO values or claim verified restore capability without documented targets and successful restore evidence.
- Preserve the current limitation that in-memory application state is not recovered by restarting a process.
- Require future persistence work to define backup consistency, restore validation, migration compatibility and reconciliation checks before production use.

## Consequences

The ADR makes the gap visible rather than implying operational resilience that has not been demonstrated. The SQL migration is a schema starting point, not a backup strategy. Runbook guidance can help organize future operations but is not proof of a tested disaster-recovery process.

## Alternatives considered

- Publishing arbitrary RPO/RTO targets without measurement was rejected.
- Treating a database schema file as a backup/restore implementation was rejected.
- Claiming in-memory state survives restart was rejected.

## Evidence and revisit

Implementation and guidance: `migrations/postgres/001_init_ledger.sql`, `runbooks/README.md`, `infrastructure/terraform/`, and the in-memory stores under `internal/ledger`, `internal/outbox`, `internal/idempotency`, and `internal/audit`. Revisit when durable storage, automated backups, restore drills and measurable reliability objectives are implemented.
