# 0006: Currency Conversion and FX Auditing

- **Status**: Accepted

## Context

Cross-currency transfers, settlement comparisons, and reporting across `SEK`, `DKK`, `EUR`, and `CHF` require transparent exchange rate handling so converted amounts and rate snapshots remain traceable over time.

## Decision

- Keep currency conversion explicit (`internal/fx`) with clear source and target currency codes rather than silent or implicit rate assumptions.
- Preserve rate context and calculated values alongside ledger and settlement records so historical figures stay reproducible during audits.

## Consequences

- Cross-currency calculations are easier to verify and reconcile after the fact.
- Callers and domain workflows must handle currency pairing rules explicitly.
