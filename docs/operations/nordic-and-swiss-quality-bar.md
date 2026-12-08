# Nordic and Swiss Quality Bar

## Code and Architecture Standards

- Keep domain, application, infrastructure, and port boundaries explicit across `internal/` and `pkg/`.
- Isolate currency (`SEK`, `DKK`, `EUR`, `CHF`) and jurisdiction (`SE`, `DK`, `FI`, `CH`) rules rather than hardcoding single-region assumptions.
- Treat historical ledger entries and applied database migrations as immutable records.

## Verification Standard

- Every change must pass `gofmt`, `go vet ./...`, `go test -race ./...`, and `go build ./...` before being represented as verified.
