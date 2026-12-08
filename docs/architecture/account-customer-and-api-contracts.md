# Account, Customer, and API Contracts

## Domain and Contract Boundaries

- `internal/account` and `internal/customer` structure account and customer domain entities and workflows across `SE`, `DK`, `FI`, and `CH`.
- `api/openapi/openapi.yaml` and `pkg/errors` define external API contract shapes and consistent error reporting semantics.

## Verification Discipline

- Changes touching account, customer, or API contract layers remain verified via `gofmt`, `go vet`, `go test -race`, and build checks without unverified claims.
