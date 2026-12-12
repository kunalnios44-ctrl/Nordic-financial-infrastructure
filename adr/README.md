# Architecture Decision Records (ADRs)

Guidelines for recording structural and technical decisions in **Nordic Financial Infrastructure**.

## Purpose

- Capture the context, trade-offs, and consequences of key design choices across ledger, settlement, observability, security, persistence, and deployment layers.
- Preserve historical reasoning so future engineers understand why constraints exist before changing them.
- Keep architectural decisions traceable as the system evolves.

## ADR Index

| ID | Decision | Status | Date |
|---|---|---|---|
| [ADR-0001](0001-double-entry-ledger-and-outbox.md) | Double-Entry Ledger and Outbox | Accepted | 2026-12-12 |
| [ADR-0002](0002-multi-currency-and-clearing-rails.md) | Multi-Currency Representation and Clearing Rails | Accepted | 2026-12-12 |
| [ADR-0003](0003-idempotency-risk-compliance-and-auditability.md) | Idempotency, Risk, Compliance, and Auditability | Accepted | 2026-12-12 |
| [ADR-0004](0004-deterministic-verification-and-observability.md) | Deterministic Verification and Runtime Observability | Accepted | 2026-12-12 |
| [ADR-0005](0005-infrastructure-isolation-and-environment-boundaries.md) | Infrastructure Isolation and Environment Boundaries | Accepted | 2026-12-12 |
| [ADR-0006](0006-currency-conversion-and-fx-auditing.md) | Currency Conversion and FX Rate Handling | Accepted | 2026-12-12 |
| [ADR-0007](0007-reliability-targets-backup-and-recovery.md) | Reliability Targets, Backup, and Recovery Posture | Accepted | 2026-12-12 |
| [ADR-0008](0008-layered-testing-and-contract-boundaries.md) | Testing and Contract Boundaries | Accepted | 2026-12-12 |
| [ADR-0009](0009-jurisdiction-and-compliance-boundaries.md) | Jurisdiction and Compliance Boundaries | Accepted | 2026-12-12 |
| [ADR-0010](0010-worker-execution-cadence-and-backpressure.md) | Worker Execution Cadence and Shutdown | Accepted | 2026-12-12 |
| [ADR-0011](0011-database-schema-evolution-and-migration-discipline.md) | Database Schema Evolution and Migration Discipline | Accepted | 2026-12-12 |
| [ADR-0012](0012-api-contract-and-error-semantics.md) | API Contract and Error Semantics | Accepted | 2026-12-12 |
| [ADR-0013](0013-bank-connector-isolation-and-reconciliation.md) | Bank Connector Boundaries and Reconciliation | Accepted | 2026-12-12 |
| [ADR-0014](0014-observability-and-structured-audit-telemetry.md) | Observability and Structured Audit Telemetry | Accepted | 2026-12-12 |
| [ADR-0015](0015-deterministic-verification-and-release-readiness.md) | Deterministic Verification and Release Readiness | Accepted | 2026-12-12 |

## When to Create an ADR

Create an ADR when a decision materially affects:

- Financial domain boundaries, ledger invariants, or transaction processing.
- API contracts and service boundaries.
- PostgreSQL schema design, persistence, and migration strategy.
- Idempotency, outbox delivery, and background processing.
- Security, authorization, auditability, and compliance controls.
- Reliability, observability, deployment, and disaster recovery.
- Supported currencies, countries, and external banking integrations.

Routine implementation details that do not establish a lasting architectural direction generally do not need an ADR.

## Conventions

- Number ADRs sequentially using a zero-padded identifier, for example `adr-001-`.
- Use a short, descriptive filename, such as `adr-001-ledger-entry-model.md`.
- Treat each assigned number as permanent; never reuse it, even if the decision is later superseded.
- State the status clearly: `Proposed`, `Accepted`, `Deprecated`, or `Superseded`.
- Link related code, schemas, security controls, tests, issues, and operational documents whenever relevant.
- Do not silently rewrite historical decisions. Create a new ADR when an accepted decision is replaced and link the records.

## Recommended ADR Structure

Each decision record should include:

1. **Title and status** — The decision identifier, title, date, and current status.
2. **Context** — The problem, constraints, and forces behind the decision.
3. **Decision** — The selected approach and its boundaries.
4. **Alternatives considered** — Viable options and reasons for not selecting them.
5. **Consequences** — Benefits, trade-offs, risks, and operational impact.
6. **References** — Related ADRs, code, schemas, tests, or operational documentation.

## Decision Lifecycle

- **Proposed:** under evaluation; not yet an implementation requirement.
- **Accepted:** agreed and ready to guide implementation.
- **Deprecated:** no longer recommended, but retained for historical context.
- **Superseded:** replaced by a newer ADR; link to the replacement.

Preserve the original rationale when a decision's status changes. When a later decision replaces an earlier one, create a new ADR rather than erasing the historical record.

## Integrity and Scope

ADRs record engineering decisions and their rationale; an accepted ADR does not by itself prove that the described implementation is complete. Keep implementation status and verification evidence in the relevant code, tests, and project documentation. Do not describe planned integrations or controls as operational capabilities.
