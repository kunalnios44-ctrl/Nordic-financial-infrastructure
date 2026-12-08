# 0001: Double-Entry Ledger and Transactional Outbox

- **Status**: Accepted

## Context

Financial transfers, settlements, and reconciliations across `SE` (`SEK`), `DK` (`DKK`), `FI` (`EUR`), and `CH` (`CHF`) require unambiguous accounting balances and reliable event delivery without floating-point rounding drift or lost downstream notifications.

## Decision

- Represent monetary amounts as integer minor units paired with explicit currency codes (`pkg/money`).
- Record balanced double-entry journal postings with immutable ledger entries (`internal/ledger`).
- Persist outbox events alongside state changes (`internal/outbox`) so background workers can publish and retry delivery deterministically.

## Consequences

- Every balance change stays auditable and balanced by construction.
- Background workers require idempotent consumers and clear lag/retry visibility.
