# Migrations and Schema Discipline

## Migration Rules

- `migrations/postgres` holds sequential schema changes for ledger, outbox, and domain tables.
- Schema changes are introduced as explicit forward migrations rather than mutating prior applied migrations in place.

## Verification Discipline

- Changes touching persistence layers stay aligned with repository tests and `gofmt`, `go vet`, `go test -race`, and build checks without unverified claims.
