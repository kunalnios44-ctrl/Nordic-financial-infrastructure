# Repository Structure Guide

## Top-Level Layout

- `cmd/`: Service and worker entrypoints, including the banking API, ledger worker, and reconciliation worker.
- `internal/`: Private application and domain packages for banking, compliance, risk, audit, settlement, reconciliation, currency, country, bank connectors, FX, idempotency, and outbox processing.
- `pkg/`: Shared primitive packages such as money, clock, errors, and observability.
- `api/`: API contracts and interface definitions.
- `migrations/`: Database schema and migration files.
- `infrastructure/`: Infrastructure-as-code and supporting infrastructure definitions.
- `observability/`: Monitoring, metrics, logging, and alerting configuration.
- `security/`: Security policies, threat-model material, and supply-chain artifacts.
- `testing/`: Test support, test assets, and verification-related material.
- `runbooks/`: Operational procedures and incident-response guidance.
- `docs/`: Architecture, decisions, operations, and other project documentation.
- `adr/`: Architecture Decision Records documenting significant technical decisions.

## Verification Discipline

This guide describes the repository's intended organization. It does not claim that runtime behavior or verification checks have passed.

Record verification outcomes only after the corresponding checks have actually run. The standard Go verification sequence is:

- `gofmt` for Go source formatting.
- `go vet ./...` for static analysis.
- `go test -race ./...` for race-enabled tests.
- `go build ./...` for compilation.

Keep documentation aligned with the directories and files present in the repository. Update this guide when the repository structure changes.
