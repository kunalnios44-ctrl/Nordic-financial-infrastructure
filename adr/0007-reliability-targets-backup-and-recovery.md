# 0007: Reliability Targets, Backup, and Recovery Posture

- **Status**: Accepted

## Context

Critical ledger postings, outbox processing, and clearing reconciliation across `SE`, `DK`, `FI`, and `CH` require clear service-level expectations, durable backups, and tested recovery paths so incidents remain bounded and auditable.

## Decision

- Define explicit reliability targets and error budgets (`reliability/slo`) aligned with core API and worker workflows.
- Maintain verified backup and restore procedures (`reliability/backup`, `reliability/recovery`) with clear recovery objectives before relying on them in incidents.
- Restrict chaos/fault-injection exercises (`reliability/chaos`) to controlled non-production environments with clear guardrails.

## Consequences

- Recovery steps and reliability expectations are documented ahead of operational incidents.
- Fault testing exercises resilience without risking live ledger or settlement state.
