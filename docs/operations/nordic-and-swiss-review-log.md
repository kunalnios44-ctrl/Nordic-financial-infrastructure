# Nordic and Swiss Review Log

## Completed Documentation Milestones

- Architecture Decision Records (`0001` through `0015`) and index (`docs/adr/README.md`).
- System architecture, deployment/infrastructure, and account/customer/API contract baselines (`docs/architecture/`).
- Nordic and Swiss currency/jurisdiction scope across `SE` (`SEK`), `DK` (`DKK`), `FI` (`EUR`), and `CH` (`CHF`) (`docs/country-coverage/`).
- Double-entry ledger, transactional outbox, payments/settlement/reconciliation, and idempotency/FX/state integrity notes (`docs/financial-model/`).
- Security and compliance baselines (`docs/security/`, `docs/compliance/`).
- Operations, schema discipline, verification checklist, and submission protocol (`docs/operations/`).

## Verification Posture

- Documentation stays strictly aligned with actual repository files and deterministic `gofmt`, `go vet`, `go test -race`, and build checks without unverified claims.
