# ADR-0011: Database Schema Evolution and Migration Discipline

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
PostgreSQL-backed services need repeatable schema creation and protection against silently changing an already-applied migration. Multiple service instances may start at the same time.

## Decision
- Keep ordered SQL migrations under migrations/postgres/.
- Embed migration files into the Go migration runner.
- Acquire a transaction-scoped PostgreSQL advisory lock before applying migrations.
- Record each applied version, filename, SHA-256 checksum, and timestamp.
- Apply each migration and its history record within the migration transaction.
- Reject a checksum mismatch for an already-applied migration.
- Run migrations during banking-api startup after the database connection is verified.

## Consequences
Concurrent startup is serialized at the migration boundary. Migration history is durable and modified historical files are detected. The runner applies forward migrations transactionally; it does not provide automatic rollback of an already committed schema change. Operational rollback needs a separately designed migration.

## Alternatives Considered
Manual schema edits were rejected because they are difficult to reproduce. Unlocked concurrent migration execution was rejected. Silently accepting modified historical migrations was rejected.

## Implementation Evidence
migrations/postgres/runner.go, embedded migrations/postgres/*.sql, cmd/banking-api/main.go, and migrations/postgres/runner_test.go.