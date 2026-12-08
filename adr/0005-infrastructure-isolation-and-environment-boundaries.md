# 0005: Infrastructure Isolation and Environment Boundaries

- **Status**: Accepted

## Context

Deploying services, workers, and data stores across environments and regional jurisdictions (`SE`, `DK`, `FI`, `CH`) requires clear separation between reusable modules, environment configuration, container images, and cluster manifests so accidental cross-environment drift is prevented.

## Decision

- Keep reusable infrastructure building blocks separate from environment-specific configuration across Terraform (`infrastructure/terraform/modules/`, `infrastructure/terraform/environments/`), container definitions (`infrastructure/docker/`), Kubernetes manifests (`infrastructure/kubernetes/`), and Helm charts (`infrastructure/helm/`).
- Avoid hardcoding environment-specific secrets or cross-environment state assumptions into shared templates.

## Consequences

- Environment changes stay scoped, reviewable, and easier to reason about before rollout.
- Shared modules remain reusable across environments without unintended side effects.
