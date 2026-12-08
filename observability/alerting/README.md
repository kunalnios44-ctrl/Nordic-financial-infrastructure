# Alerting Guidelines

Alerting principles and escalation rules for **Nordic Financial Infrastructure**.

## Alert Categories

- **Reconciliation Drift**: Alert on unexpected amount mismatches or missing settlement items.
- **Outbox & Worker Lag**: Alert when event publication or worker processing falls behind expected thresholds.
- **Service Availability**: Alert on health probe failures or elevated error rates.

## Practices

- Route alerts to actionable runbooks and avoid noisy low-signal pages.
- Classify severity clearly so critical ledger or clearing incidents receive immediate attention.
