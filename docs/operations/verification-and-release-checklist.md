# Verification and Release Checklist

## Pre-Merge and Release Checks

- Format Go code with `gofmt`.
- Run static analysis with `go vet ./...`.
- Run race-enabled tests with `go test -race ./...`.
- Verify compilation with `go build ./...`.
- Confirm documentation, schema, and configuration statements match actual verified repository state without unverified claims.
