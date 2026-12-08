# Honest Verification and No-Placeholder Policy

## Core Principles

- Do not present unverified code, synthetic results, or incomplete claims as implemented or tested.
- Keep documentation, schema notes, and operational guides strictly aligned with what is actually present and verified in the repository.

## Verification Gate

- Run `gofmt`, `go vet ./...`, `go test -race ./...`, and `go build ./...` to establish actual verification status before claiming a change is verified.
