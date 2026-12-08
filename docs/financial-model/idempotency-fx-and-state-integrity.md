# Idempotency, FX, and State Integrity

## Integrity Primitives

- `internal/idempotency` prevents duplicate side effects on retried requests and worker deliveries.
- `internal/fx` and `pkg/money` keep currency conversion and monetary values explicit across `SE` (`SEK`), `DK` (`DKK`), `FI` (`EUR`), and `CH` (`CHF`).
- `pkg/clock` provides explicit time boundaries so tests and state transitions do not depend on implicit global time.

## Verification Discipline

- Changes to idempotency, FX, or monetary logic are verified via `gofmt`, `go vet`, `go test -race`, and build checks before being treated as verified.
