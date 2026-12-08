# Documentation Index

## Architecture and Scope

- `docs/architecture/system-overview.md`: High-level repository overview across `SE`, `DK`, `FI`, and `CH`.
- `docs/architecture/deployment-and-infrastructure-baseline.md`: Infrastructure, deployment, and observability directory layout.
- `docs/architecture/account-customer-and-api-contracts.md`: Account, customer, error, and OpenAPI contract boundaries.
- `docs/country-coverage/nordic-and-swiss-scope.md`: Jurisdiction and currency scope for `SE` (`SEK`), `DK` (`DKK`), `FI` (`EUR`), and `CH` (`CHF`).
- `docs/adr/README.md`: Index of architecture decision records `0001` through `0015`.

## Financial Model, Security, and Operations

- `docs/financial-model/double-entry-and-outbox.md`: Double-entry ledger and transactional outbox boundaries.
- `docs/financial-model/payments-settlement-and-reconciliation.md`: Payment, settlement, bank connector, and reconciliation responsibilities.
- `docs/financial-model/idempotency-fx-and-state-integrity.md`: Idempotency, FX, monetary value, and clock boundaries.
- `docs/security/threat-and-supply-chain-baseline.md`: Identity, authorization, and security baseline references.
- `docs/compliance/audit-and-controls.md`: Risk, compliance, and audit control boundaries.
- `docs/operations/worker-and-api-operations.md`: API and worker runtime roles.
- `docs/operations/reliability-and-testing-baseline.md`: Layered testing and reliability directory scope.
- `docs/operations/migrations-and-schema-discipline.md`: Forward migration and schema evolution rules.
- `docs/operations/verification-and-release-checklist.md`: Baseline `gofmt`, `go vet`, `go test -race`, and build checklist.
- `docs/operations/nordic-and-swiss-role-alignment.md`: Role and relocation scope alignment.
- `docs/operations/repository-structure-guide.md`: Top-level repository layout guide.
