# Kubernetes Deployments

Kubernetes workload layout notes for **Nordic Financial Infrastructure**.

## Workloads

- `banking-api`: Deployment and Service exposing `/healthz` for liveness probes.
- `ledger-worker`: Deployment running periodic ledger processing cycles.
- `reconciliation-worker`: Deployment running reconciliation cycles with graceful shutdown on `SIGTERM`.

## Operational Notes

- Keep resource requests and limits explicit per environment.
- Inject runtime configuration via ConfigMaps and Secrets.
