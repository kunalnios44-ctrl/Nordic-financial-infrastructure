# 0002: Multi-Currency Representation and Clearing Rails

- **Status**: Accepted

## Context

Operations across Sweden (`SE` / `SEK`), Denmark (`DK` / `DKK`), Finland (`FI` / `EUR`), and Switzerland (`CH` / `CHF`) involve distinct currency conventions, FX handling, and settlement rails where implicit conversions or mismatched currencies would corrupt balances.

## Decision

- Require explicit currency codes on accounts, money values, FX rates, and journal entries (`internal/currency`, `internal/country`, `internal/fx`).
- Route payments and settlements through domain-modeled rails and bank connectors (`internal/payment`, `internal/settlement`, `internal/bankconnector`).
- Reconcile expected vs. reported settlement outcomes explicitly (`internal/reconciliation`).

## Consequences

- Cross-currency and cross-jurisdiction rules remain explicit in domain types rather than hidden in stringly typed inputs.
- Reconciliation workflows can surface discrepancies deterministically without mutating historical entries in place.
