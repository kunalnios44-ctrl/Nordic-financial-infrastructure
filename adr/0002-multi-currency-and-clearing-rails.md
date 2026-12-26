# ADR-0002: Multi-Currency Representation and Clearing Rails

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Payments and journal entries need explicit currency identity. The repository models SE, DK, FI, and CH, but the accepted currency set must be consistent across packages before end-to-end support is claimed.

## Decision
- Represent financial amounts in integer minor units, never floating-point balances.
- Carry the currency code with every account, payment, and journal posting.
- Reject cross-currency arithmetic unless an explicit conversion is requested.
- Keep country mapping and currency parsing in dedicated domain packages.
- Keep bank connector and clearing-rail boundaries separate from ledger persistence.
- Treat local connector models as integration boundaries, not proof of live bank connectivity.

## Consequences
Currency identity remains explicit through payment and ledger operations. Unsupported or mismatched currencies fail validation. Country mapping does not imply that a domestic clearing scheme is connected. The current pkg/money currency set differs from internal/currency; CH/CHF support is therefore not uniform end to end.

## Alternatives Considered
Floating-point money was rejected due to rounding risk. Implicit currency conversion was rejected because it hides rates and rounding rules. Claiming live clearing access from local domain packages was rejected.

## Implementation Evidence
pkg/money/money.go, internal/currency/, internal/country/, internal/domain/, internal/paymentflow/postgres.go, and internal/reconciliation/.