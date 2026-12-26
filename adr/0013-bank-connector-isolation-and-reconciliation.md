# ADR-0013: Bank Connector Boundaries and Reconciliation

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Internal balances need independent checks against journal history, while external bank statements require a separate secure ingestion boundary. A mismatch must remain visible for investigation.

## Decision
- Keep connector-specific mapping and transport boundaries in internal/bankconnector.
- Keep reconciliation comparison rules in the reconciliation domain package.
- Persist account balances and journal lines in PostgreSQL.
- Run periodic account-to-journal checks from reconciliation-worker.
- Compare each balance with opening balance plus the net journal-line movement.
- Report account count, mismatch count, and net difference in minor units.
- Do not rewrite ledger history automatically when a mismatch is detected.
- Treat live bank statement ingestion as a separate provider integration.

## Consequences
The worker can identify differences between persisted balances and journal history. A failed cycle is visible in logs. This is an internal consistency check, not proof of external statement ingestion, secure bank connectivity, or settlement-scheme certification. Exceptions require investigation and controlled correction.

## Alternatives Considered
Overwriting balances to hide differences was rejected. Treating connector package presence as a live bank integration was rejected. Ignoring a closing-balance mismatch was rejected.

## Implementation Evidence
cmd/reconciliation-worker/main.go, internal/reconciliation/reconcile.go, internal/ledger/postgres.go, internal/bankconnector/, and migrations/postgres/.