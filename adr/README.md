# Architecture Decision Records (ADRs)

This directory contains the Architecture Decision Records for **Nordic Financial Infrastructure**.

ADRs document significant technical and architectural decisions, the context behind them, the options considered, and the consequences of the chosen approach. They provide a durable record of why the system is designed the way it is.

## When to Create an ADR

Create an ADR when a decision materially affects one or more of the following:

- Financial domain boundaries, ledger invariants, or transaction processing.
- API contracts and service boundaries.
- Persistence, PostgreSQL schema design, and migration strategy.
- Idempotency, outbox delivery, and background processing.
- Security, authorization, auditability, and compliance controls.
- Reliability, observability, deployment, and disaster recovery.
- Supported currencies, countries, and external banking integrations.

Small implementation details that do not establish a lasting architectural direction generally do not need an ADR.

## Naming and Numbering

Use a sequential, zero-padded identifier and a short, descriptive title:

`adr-001-short-decision-title.md`

Once assigned, an ADR number is permanent. Do not reuse numbers, even if a decision is later superseded.

## Recommended ADR Structure

Each decision record should include:

1. **Title and status** — Proposed, Accepted, Deprecated, or Superseded.
2. **Context** — The problem, constraints, and forces behind the decision.
3. **Decision** — The selected approach, stated clearly.
4. **Alternatives considered** — Viable options and reasons for not selecting them.
5. **Consequences** — Benefits, trade-offs, risks, and operational impact.
6. **References** — Relevant code, issues, specifications, or other ADRs.

## Decision Lifecycle

- Propose a record while a significant decision is being evaluated.
- Mark it **Accepted** only after the decision is agreed and ready to guide implementation.
- Update the record when its status changes; preserve the original reasoning.
- Create a new ADR when a later decision replaces an earlier one, and link the two records.

## Integrity and Scope

ADRs describe decisions, not proof that a feature has been implemented. Keep implementation status and verification evidence in the relevant code, tests, and project documentation. Do not describe planned integrations or controls as operational capabilities.
