# Nordic and Swiss Security and Ops Cadence

## Operational Alignment

- Keep `security/` baselines, `observability/` configurations, and `reliability/` procedures aligned with active service and worker boundaries across `SE`, `DK`, `FI`, and `CH`.
- Verify repository changes continuously through `.github/workflows/verify.yml` alongside `gofmt`, `go vet ./...`, `go test -race ./...`, and `go build ./...`.

## Documentation Integrity

- Update operational notes only when backed by actual repository artifacts and verified runs without unverified claims.
