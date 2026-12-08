# Payments, Settlement, and Reconciliation

## Flow Boundaries

- `internal/transaction` and `internal/payment` coordinate transaction lifecycle and payment initiation steps.
- `internal/settlement` and `internal/bankconnector` separate internal workflow coordination from external banking interfaces.
- `internal/reconciliation` matches expected states against external records and surfaces discrepancies for explicit handling without silently mutating historical ledger entries.

## Verification Discipline

- Changes touching payment, settlement, or reconciliation paths remain subject to `gofmt`, `go vet`, `go test -race`, and build checks before being treated as verified.
