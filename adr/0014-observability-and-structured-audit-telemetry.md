# ADR-0014: Observability and Structured Audit Telemetry

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

Operational telemetry and business audit records serve different purposes. The current observability package provides synchronized in-memory counters and a JSON logger writing to an injected `io.Writer`. Audit packages keep event records in memory. The repository also contains Prometheus, Grafana and alerting documentation, but the reviewed Go code does not expose a Prometheus scrape endpoint or persist audit records.

## Decision

- Use `pkg/observability.Metrics` for in-process named counters protected by an RWMutex.
- Use `pkg/observability.Logger` for JSON log entries with UTC timestamps, normalized levels and caller-supplied fields.
- Keep business audit records in `internal/audit` and ledger audit records in `internal/ledger`, separate from operational logs.
- Describe both metrics and audit stores according to their current in-memory lifetime.
- Treat files under `observability/` as conventions/documentation until runnable exporter, collector, dashboard and alert configurations are present.

## Consequences

The primitives support unit testing and basic structured output. Metrics are not exported to Prometheus, counters reset on process restart, and audit records are not durable in the current implementation. Log output depends on the writer supplied by the caller; this package does not configure a centralized logging backend.

## Alternatives considered

- Using unstructured log strings as the only diagnostic format was rejected in favor of structured JSON records.
- Treating audit events and operational metrics as interchangeable was rejected because their retention and integrity requirements differ.
- Claiming durable compliance audit or production monitoring from in-memory primitives was rejected.

## Evidence and revisit

Implementation: `pkg/observability/observability.go`, `internal/audit`, and `internal/ledger/audit.go`. Tests: `pkg/observability/observability_test.go` and `internal/audit/trail_test.go`. Documentation: `observability/prometheus/README.md`, `observability/grafana/README.md`, `observability/alerting/README.md`, and `observability/dashboards/README.md`. Revisit when metrics export, persistent audit storage and deployed dashboards/alerts are implemented.
