# Operational Runbooks

Incident response and routine maintenance guidelines for **Nordic Financial Infrastructure**.

## Core Procedures

- **Service & Worker Recovery:** Inspect application logs and available health checks, review shutdown signals, and confirm that workers resume processing safely after restart.
- **Outbox & Reconciliation Triage:** Inspect pending-event age, delivery attempts, retry status, and reconciliation mismatches across the supported country scope (`SE`, `DK`, `FI`, `CH`). Never modify ledger records manually to clear an incident.
- **Database & Migration Checks:** Confirm database connectivity and schema version, review migration status, and verify backup and rollback readiness before applying changes. Validate the resulting schema and application behavior afterward.

## Operational Principles

- Prefer repeatable diagnostics and documented recovery steps.
- Define clear severity levels, escalation thresholds, and ownership before taking action.
- Preserve audit evidence and avoid destructive or irreversible changes during triage.
- Record incident timelines, actions taken, outcomes, and verified follow-up items.
- Verify service health and data consistency before closing an incident.

> These are operational guidelines. Use procedures only where the corresponding services, health checks, workers, and database integrations are implemented and available.
