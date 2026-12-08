# 0013: Bank Connector Isolation and Reconciliation

- **Status**: Accepted

## Context

External clearing rails and banking interfaces across `SE`, `DK`, `FI`, and `CH` exhibit variable response latency, batch cutoffs, and reporting formats that should not directly mutate internal ledger balances without explicit reconciliation.

## Decision

- Isolate external bank integration logic behind clear connector boundaries (`internal/bankconnector`) and settlement workflows (`internal/settlement`).
- Treat reconciliation (`internal/reconciliation`) as an explicit comparison and resolution path rather than silently altering historical journal entries.

## Consequences

- External rail changes or delays stay contained within connector and settlement boundaries.
- Discrepancies between internal state and external reporting become visible and auditable.
