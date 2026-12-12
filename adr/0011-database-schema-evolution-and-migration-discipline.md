# ADR-0011: Database Schema Evolution and Migration Discipline

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

A PostgreSQL schema file defines journal entries, journal lines and outbox events. The inspected repository contains a single initial SQL migration. The current Go ledger and outbox implementations use in-memory maps and are not wired to a PostgreSQL driver or migration runner in the reviewed code.

## Decision

- Keep schema changes as reviewed SQL files under `migrations/postgres/`.
- Preserve relational constraints that are actually present, including journal-line foreign keys, debit/credit side checks, positive minor-unit amounts and the partial index for unpublished outbox events.
- Treat the existing migration as a schema definition only; do not claim ordered migration execution, rollback support, migration locking or application/database transaction integration until implemented.
- Require future migrations to be forward-compatible with deployed application versions and to include validation of data and constraints.

## Consequences

The initial schema documents a plausible persistence shape for journal and outbox data. It does not currently make the in-memory Go services durable. Deployment procedures must not assume a migration runner exists. Rollback and recovery behavior need explicit design before production database use.

## Alternatives considered

- Manual production schema edits were rejected because they are difficult to review and reproduce.
- Claiming database persistence from DDL alone was rejected.
- Designing destructive schema changes without compatibility planning was rejected.

## Evidence and revisit

Schema: `migrations/postgres/001_init_ledger.sql`. Current in-memory implementations: `internal/ledger/service.go` and `internal/outbox/store.go`. Revisit when a database adapter, migration tool, CI migration checks and integration tests against PostgreSQL are added.
