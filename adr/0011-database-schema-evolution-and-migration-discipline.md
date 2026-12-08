# 0011: Database Schema Evolution and Migration Discipline

- **Status**: Accepted

## Context

Ledger entries, outbox events, settlement records, and account states across `SE`, `DK`, `FI`, and `CH` rely on relational persistence (`migrations/postgres`) where ad-hoc schema edits or destructive changes can break historical consistency and running workers.

## Decision

- Evolve database schema strictly through ordered, versioned migrations (`migrations/postgres`) rather than manual live edits.
- Preserve append-only ledger and audit semantics so past financial records are not silently mutated or deleted.
- Verify migration ordering and application behavior before rolling out dependent services and workers.

## Consequences

- Schema history stays traceable and reproducible across clean and existing environments.
- Backward-compatible rollout sequencing reduces downtime and data mismatch risk.
