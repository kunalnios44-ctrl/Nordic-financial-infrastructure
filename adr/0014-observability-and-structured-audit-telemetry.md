# ADR-0014: Observability and Structured Audit Telemetry

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Operational telemetry explains service behavior; financial records and business audit evidence have different durability and integrity requirements. PostgreSQL persistence must not be confused with persistence of every diagnostic or audit event.

## Decision
- Use structured logs for API startup, worker claims, retries, acknowledgements, and reconciliation summaries.
- Include stable payment, transaction, journal, and outbox identifiers where available.
- Persist financial account, payment, transaction, journal, and outbox data in PostgreSQL.
- Keep in-process metrics and diagnostic logging separate from durable financial records.
- Do not describe stdout logs as a centralized or tamper-proof audit sink.
- Treat Prometheus/Grafana/alerting assets as operational configuration guidance unless deployed and verified.
- Define audit retention and external log shipping as explicit infrastructure responsibilities.

## Consequences
Operational logs make service and worker behavior easier to inspect. Committed financial records survive process restarts in PostgreSQL. In-memory counters and local audit structures do not provide durable centralized retention. A database-backed ledger is not, by itself, a complete compliance audit platform.

## Alternatives Considered
Unstructured messages as the only diagnostic format were rejected. Treating metrics and business audit records as interchangeable was rejected. Claiming durable audit retention from process logs alone was rejected.

## Implementation Evidence
pkg/observability/, internal/audit/, internal/ledger/postgres.go, internal/paymentflow/postgres.go, internal/outbox/postgres.go, and cmd/*/main.go.