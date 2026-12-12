# ADR-0004: Deterministic Verification and Runtime Observability

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

The repository has three Go binaries and shared packages. CI verifies code quality and buildability, while the observability package currently provides in-process counters and JSON logging. Configuration directories also contain Prometheus, Grafana and alerting guidance, but those documents do not prove that exporters, dashboards or alert pipelines are deployed.

## Decision

- Run `gofmt`, `go vet ./...`, `go test -race -count=1 ./...` and `go build ./...` in the verification job.
- Keep the security job's `govulncheck ./...` and conditional Terraform formatting check distinct from application runtime behavior.
- Use `pkg/observability` for the implemented mutex-protected counters and serialized JSON log entries.
- Treat `observability/` content as configuration guidance unless concrete configuration and deployment artifacts are present.
- Keep signal-aware cancellation and graceful HTTP shutdown in the service binaries; do not infer readiness of external dependencies from a process liveness endpoint.

## Consequences

The workflow provides repeatable formatting, static-analysis, race-test and build checks for the commit it runs against. The local metrics and logger can be tested without a monitoring backend. There is no Prometheus exporter, metrics HTTP endpoint or verified Grafana/alerting deployment in the current Go implementation.

## Alternatives considered

- Relying only on local developer checks was rejected because CI provides a repeatable shared gate.
- Treating a counter library as a complete metrics backend was rejected.
- Treating liveness as dependency readiness was rejected because the endpoint does not perform dependency checks.

## Evidence and revisit

Implementation: `.github/workflows/pipeline.yml`, `pkg/observability/observability.go`, `cmd/banking-api/main.go`, `cmd/ledger-worker/main.go`, `cmd/reconciliation-worker/main.go`, and `observability/`. Tests: `pkg/observability/observability_test.go` and the command-package tests. Revisit when exporters, scrape endpoints, deployed dashboards and actionable alert routes are implemented and exercised.
