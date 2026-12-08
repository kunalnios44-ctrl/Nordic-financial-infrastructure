# Grafana Dashboards

Dashboard organization and visualization guidelines for **Nordic Financial Infrastructure**.

## Dashboard Groups

- **Ledger & Outbox**: Posting throughput, error rates, and outbox delivery lag.
- **Clearing & Reconciliation**: Rail routing volume (`SE`, `DK`, `FI`, `CH`) and mismatch counts.
- **Service Health**: API latency, worker loop stability, and resource utilization.

## Guidelines

- Keep panels focused on actionable SLOs and operational anomalies.
- Use consistent time ranges, currency units, and labels across views.
