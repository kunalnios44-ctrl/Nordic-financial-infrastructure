# Terraform Environments

Environment-specific infrastructure configurations for **Nordic Financial Infrastructure**.

## Environments

- `dev`: Isolated development environment for integration verification.
- `staging`: Pre-production environment mirroring production topology and policies.
- `prod`: Production environment serving `SE`, `DK`, `FI`, and `CH` workloads.

## Operational Guardrails

- Remote state locking and encryption are required per environment.
- Production changes require peer review and CI verification before apply.
