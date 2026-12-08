# Deployment and Infrastructure Baseline

## Infrastructure and Delivery Layout

- `infrastructure/terraform/modules` and `infrastructure/terraform/environments` organize infrastructure definitions across isolated environment boundaries.
- `deployments/docker`, `deployments/kubernetes`, and `deployments/helm` group container build and orchestration manifests for API and worker services across `SE`, `DK`, `FI`, and `CH`.

## Telemetry and Operations Alignment

- `observability/prometheus`, `observability/grafana`, `observability/alerts`, and `observability/dashboards` align runtime metrics, dashboards, and alert definitions with service and worker execution.

## Verification Discipline

- Infrastructure and deployment documentation stays aligned with actual repository artifacts and verified build/test checks without assuming unverified deployments.
