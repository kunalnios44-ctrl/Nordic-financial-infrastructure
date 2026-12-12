# ADR-0005: Infrastructure Isolation and Environment Boundaries

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

The repository separates application code from container and infrastructure directories. Some infrastructure areas currently contain README-level conventions rather than deployable configuration. The Dockerfile and entrypoint are executable artifacts; the Terraform, Kubernetes and Helm directories must be assessed by their actual files, not their directory names.

## Decision

- Keep reusable Terraform module notes and environment notes under `infrastructure/terraform/`.
- Keep the container build and service selection entrypoint under `infrastructure/docker/`.
- Keep Kubernetes and Helm deployment conventions under their own directories.
- Describe README-only areas as planned/documented structure, not deployed infrastructure. Do not claim provisioned VPCs, managed PostgreSQL, cluster resources or Helm releases without actual configuration and deployment evidence.
- Keep secrets out of shared templates and supply deployment-specific values through an appropriate external mechanism when real manifests are added.

## Consequences

The repository has a clear intended separation of infrastructure concerns and a working multi-binary container build definition. The current documentation directories alone do not create isolated environments or infrastructure resources. Deployment readiness must be evaluated from actual Terraform files, manifests, chart templates and successful environment applies.

## Alternatives considered

- Combining application code and deployment notes in one directory was rejected because it obscures ownership boundaries.
- Treating directory names and README plans as deployed resources was rejected because it overstates implementation.
- Hardcoding credentials in version-controlled configuration was rejected.

## Evidence and revisit

Implementation: `Dockerfile`, `infrastructure/docker/entrypoint.sh`, `infrastructure/docker/README.md`, `infrastructure/terraform/modules/README.md`, `infrastructure/terraform/environments/README.md`, `infrastructure/kubernetes/README.md`, and `infrastructure/helm/README.md`. Revisit when deployable `.tf`, Kubernetes manifests and Helm chart templates are committed and validated in target environments.
