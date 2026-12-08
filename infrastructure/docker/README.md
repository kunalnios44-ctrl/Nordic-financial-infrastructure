# Docker Deployments

Container definitions and runtime notes for **Nordic Financial Infrastructure**.

## Services

- `banking-api`: HTTP service entrypoint exposing liveness and health endpoints.
- `ledger-worker`: Background worker processing ledger intervals and events.
- `reconciliation-worker`: Background worker running reconciliation cycles.

## Usage Notes

- Keep container images minimal and deterministic across environments.
- Configure runtime endpoints and worker intervals via environment variables.
