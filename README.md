# Nordic Financial Infrastructure

A focused Go (`1.26.4`) exploration of deterministic double-entry ledger primitives and Nordic currency handling (`SEK`, `DKK`, `NOK`, `EUR`) built with zero third-party dependencies.

## Current Stage (Number 1 — Root Foundation)
- `go.mod`: Initialized with module path `github.com/kunalnios44-ctrl/Nordic-financial-infrastructure` and Go `1.26.4`.
- `README.md`: Defines project scope, incremental build order, and explicit boundaries.

## Planned Incremental Sequence
1. **Root Foundation:** `go.mod`, `README.md`, `Makefile`
2. **Architecture & ADRs:** Design decisions (`docs/adr/`) and architecture overview
3. **Shared Core Packages:** `pkg/money` and `pkg/clock`
4. **Core Domain Logic:** `internal/ledger`, `internal/idempotency`, `internal/outbox`
5. **Entrypoints & Verification:** `cmd/banking-api`, `-race` tests, and CI workflows

## Explicitly Out of Scope
- Live banking rails, regulated financial licensing, production customer workloads, and unverified metrics are not implemented or claimed here.
- 
