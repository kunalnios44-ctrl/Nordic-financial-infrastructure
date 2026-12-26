# ADR-0005: Infrastructure Isolation and Environment Boundaries

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
The system has distinct HTTP services, background workers, and a shared relational database. Local execution should reproduce the database dependency without implying that documentation-only infrastructure is deployed.

## Decision
- Use PostgreSQL 16 as the persistent relational store.
- Keep banking-api, ledger-worker, reconciliation-worker, and platform-api as separate Go entry points.
- Configure database-backed processes through DATABASE_URL.
- Use a persistent Compose volume for local PostgreSQL data.
- Keep container build and executable selection in the Docker infrastructure.
- Supply production credentials through deployment secrets, not committed templates.
- Treat Terraform/Kubernetes/Helm documentation as guidance unless executable configuration and deployment evidence exist.

## Consequences
Service responsibilities and process lifecycles remain isolated. The banking API and both workers connect to PostgreSQL; the current platform API provides health/readiness routes and request-ID middleware without a PostgreSQL dependency. Compose is a local environment, not proof of a production rollout.

## Alternatives Considered
Combining all processes into one executable was rejected because it weakens operational separation. In-memory-only financial persistence was rejected. Treating README plans as deployed infrastructure was rejected.

## Implementation Evidence
docker-compose.yml, Dockerfile, infrastructure/docker/entrypoint.sh, and the four cmd/* service entry points.