# ADR-0008: Testing and Contract Boundaries

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

The repository contains Go unit tests for domain rules, package behavior and selected concurrent operations. The CI workflow runs the package test suite with the race detector. An OpenAPI document exists, but the current HTTP server exposes only a health endpoint. The repository does not currently demonstrate separate database integration, consumer/provider contract or benchmark suites.

## Decision

- Keep deterministic package-level tests as the baseline for domain and utility behavior.
- Use table-driven and explicit failure-case tests for invalid currencies, unbalanced entries, overflow, duplicate idempotency keys, invalid transitions and reconciliation mismatches.
- Run `go test -race -count=1 ./...` in CI to detect races in the exercised test paths.
- Treat the OpenAPI document as a specification artifact; do not claim it is generated from or contract-tested against all handlers.
- Add integration, contract, property-based or performance suites only when their actual test code and CI invocation exist.

## Consequences

Current tests provide useful confidence in isolated business rules and selected concurrency behavior. They do not establish production database behavior, live bank interoperability, end-to-end workflow correctness or performance capacity. Race detection covers only code paths exercised by tests.

## Alternatives considered

- Treating a passing unit suite as proof of full-system correctness was rejected.
- Claiming integration or contract coverage from an OpenAPI file alone was rejected.
- Using timing-sensitive assertions in ordinary unit tests without controlled conditions was rejected.

## Evidence and revisit

Tests: the 27 Go test files under `internal/` and `pkg/`, including `internal/domain/journal_entry_test.go`, `internal/ledger/service_test.go`, `internal/idempotency/store_test.go`, `internal/reconciliation/reconcile_test.go`, and `pkg/observability/observability_test.go`. Contract artifact: `api/openapi.yaml`. CI: `.github/workflows/pipeline.yml`. Revisit when database-backed integration tests, API contract tests and reproducible benchmarks are added.
