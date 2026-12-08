# Worker and API Operations

## Runtime Processes

- `cmd/banking-api`: Serves external API requests and enforces request contract and idempotency boundaries.
- `cmd/ledger-worker`: Consumes outbox events and advances ledger workflows asynchronously.
- `cmd/reconciliation-worker`: Runs reconciliation checks and surfaces discrepancies for review.

## Operational Discipline

- Changes across entrypoints, domain packages, and migrations are checked via `gofmt`, `go vet`, `go test -race`, and build verification without claiming unverified behavior.
