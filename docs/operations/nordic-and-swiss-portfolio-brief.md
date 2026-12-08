# Nordic and Swiss Portfolio Brief

## Overview

- **Repository**: `github.com/kunalnios44-ctrl/Nordic-financial-infrastructure`
- **Contact**: `kunalnios44@gmail.com`
- **Target Jurisdictions**: Sweden (`SE`), Denmark (`DK`), Finland (`FI`), and Switzerland (`CH`) with visa sponsorship for relocation.
- **Core Focus**: Cloud Infrastructure, DevSecOps, Platform Engineering, and Go systems engineering.

## Engineering Highlights

- **Service and Worker Split**: `cmd/banking-api`, `cmd/ledger-worker`, and `cmd/reconciliation-worker`.
- **Financial Core**: Balanced double-entry accounting (`internal/ledger`), transactional outbox (`internal/outbox`), idempotency (`internal/idempotency`), FX (`internal/fx`), risk/compliance (`internal/risk`, `internal/compliance`), and audit logging (`internal/audit`).
- **Architecture and Verification**: Grounded in ADRs `0001` through `0015` and deterministic `gofmt`, `go vet`, `go test -race`, and build checks without unverified claims.
