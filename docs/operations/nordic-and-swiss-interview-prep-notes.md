# Nordic and Swiss Interview Prep Notes

## Core Technical Talking Points

- **Ledger and Outbox Discipline**: Walk through balanced double-entry accounting (`internal/ledger`) and transactional outbox delivery (`internal/outbox`) across `cmd/banking-api`, `cmd/ledger-worker`, and `cmd/reconciliation-worker`.
- **Multi-Currency and Jurisdiction Boundaries**: Explain separation across `SE` (`SEK`), `DK` (`DKK`), `FI` (`EUR`), and `CH` (`CHF`) via `internal/country`, `internal/currency`, `pkg/money`, and `internal/fx`.
- **Idempotency, Risk, Compliance, and Audit**: Highlight duplicate prevention (`internal/idempotency`), policy checks (`internal/risk`, `internal/compliance`), and traceable audit logs (`internal/audit`).
- **Deterministic Verification**: Reference `gofmt`, `go vet`, `go test -race`, and build checks alongside architecture decisions `0001` through `0015`.

## Honesty Guardrail

- Discuss only implemented packages, documented decisions, and verified test/build behavior without overstating unimplemented features.
