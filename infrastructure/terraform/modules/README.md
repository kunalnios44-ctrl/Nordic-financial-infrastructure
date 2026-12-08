# Terraform Modules

Reusable infrastructure module definitions for **Nordic Financial Infrastructure**.

## Planned Modules

- `network`: VPC, subnets, and security group boundaries for service workloads.
- `postgres`: Managed PostgreSQL instance configuration for ledger and outbox persistence.
- `observability`: Metrics, logs, and alerting pipelines for operational visibility.

## Scope & Guardrails

- Target regions and jurisdictions align with `SE`, `DK`, `FI`, and `CH`.
- Changes are added incrementally and verified through repository CI checks.
