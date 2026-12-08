# Nordic and Swiss Milestone Tracker

## Completed Foundations

- **Architecture Decisions**: `0001` through `0015` recorded and indexed under `docs/adr/README.md`.
- **Jurisdiction and Currency Scope**: Sweden (`SE` / `SEK`), Denmark (`DK` / `DKK`), Finland (`FI` / `EUR`), and Switzerland (`CH` / `CHF`) documented under `docs/country-coverage/`.
- **Core System and Financial Models**: System overview, deployment/infrastructure baseline, API/account contracts, double-entry ledger, transactional outbox, settlement/reconciliation, and idempotency/FX notes recorded under `docs/architecture/` and `docs/financial-model/`.
- **Security, Compliance, and Operations**: Threat/supply-chain baseline, audit/controls, verification checklists, and operational guides recorded under `docs/security/`, `docs/compliance/`, and `docs/operations/`.

## Ongoing Discipline

- Maintain continuous green verification via `.github/workflows/verify.yml`, `gofmt`, `go vet ./...`, `go test -race ./...`, and `go build ./...` without unverified claims.
