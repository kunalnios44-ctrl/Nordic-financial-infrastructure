# Nordic and Swiss Interview Discussion Guide

## System Walkthrough Flow

1. **Service Topology (`cmd/`)**: Explain the separation between synchronous request handling (`banking-api`), asynchronous posting (`ledger-worker`), and settlement verification (`reconciliation-worker`).
2. **Financial Integrity (`internal/ledger`, `internal/idempotency`, `internal/outbox`)**: Walk through balanced double-entry postings, deterministic idempotency keys, and transactional outbox event delivery.
3. **Regional Isolation (`internal/country`, `internal/currency`, `internal/fx`)**: Highlight explicit modeling for Sweden (`SE` / `SEK`), Denmark (`DK` / `DKK`), Finland (`FI` / `EUR`), and Switzerland (`CH` / `CHF`).
4. **Operational & Security Discipline (`security/`, `observability/`, `reliability/`, `.github/workflows/verify.yml`)**: Show how policy baselines, telemetry, SLOs, and deterministic `gofmt`, `go vet`, `go test -race`, and build checks keep the repository verifiable.
