# Nordic and Swiss Maintenance Cadence

## Ongoing Hygiene

- Keep repository dependencies minimal and review automated dependency updates carefully before merging.
- Ensure every new package, migration, or documentation update stays consistent with existing ADRs (`0001` through `0015`).

## Continuous Verification

- Rely on `.github/workflows/verify.yml` along with local `gofmt`, `go vet ./...`, `go test -race ./...`, and `go build ./...` runs to keep `main` verifiable at every step.
