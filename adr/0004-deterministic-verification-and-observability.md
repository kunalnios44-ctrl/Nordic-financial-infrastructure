# ADR-0004: Deterministic Verification and Runtime Observability

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
The repository runs separate Go services and workers against shared domain and PostgreSQL code. CI verification and runtime telemetry must be described independently from deployed monitoring infrastructure.

## Decision
- Run formatting, go vet, race-enabled tests, and Go builds in CI.
- Keep vulnerability scanning and infrastructure formatting checks as separate CI gates.
- Use structured logs for service startup, worker activity, failures, and reconciliation summaries.
- Keep process liveness distinct from dependency readiness.
- Have banking-api readiness verify its PostgreSQL connection.
- Treat in-process counters and logging helpers as application primitives, not a deployed metrics platform.

## Consequences
CI provides repeatable checks for the exact commit it tests. Banking readiness reflects database connectivity. Worker logs expose operational outcomes. In-process counters do not provide durable metrics, and documentation for Prometheus/Grafana does not prove exporters, dashboards, or alert routes are deployed.

## Alternatives Considered
Developer-only checks were rejected as the sole verification gate. Treating a counter library as a metrics backend was rejected. Treating liveness as proof of database availability was rejected.

## Implementation Evidence
.github/workflows/pipeline.yml, pkg/observability/, cmd/banking-api/main.go, cmd/ledger-worker/main.go, cmd/reconciliation-worker/main.go, and observability/.