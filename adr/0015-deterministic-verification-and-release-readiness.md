# ADR-0015: Deterministic Verification and Release Readiness

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
The platform contains several Go services, PostgreSQL persistence, migration code, and background workers. Release claims must be tied to the exact commit and checks that actually ran.

## Decision
- Run formatting, go vet, race-enabled tests, and Go builds in CI.
- Keep vulnerability scanning and conditional Terraform formatting as distinct checks.
- Build container images only after required verification jobs succeed.
- Use PostgreSQL 16 Compose configuration for repeatable local execution.
- Verify database migrations and service behavior through the relevant tests.
- Report Actions status only from the run associated with the exact commit SHA.
- Do not claim production deployment, backup validation, SBOM, or signed provenance unless those steps are implemented and verified.

## Consequences
The workflow provides repeatable checks tied to a commit. A passing run proves only the checks included in that run. Local Compose execution demonstrates a reproducible development environment, not production availability, external bank connectivity, or disaster recovery.

## Alternatives Considered
Treating a workflow file or badge as proof of a successful run was rejected. Publishing from pull requests was rejected where the workflow is configured for build-only validation. Claiming production rollout without deployment evidence was rejected.

## Implementation Evidence
.github/workflows/pipeline.yml, Dockerfile, docker-compose.yml, go.mod, migrations/postgres/runner.go, and cmd/banking-api/, cmd/ledger-worker/, cmd/reconciliation-worker/, cmd/platform-api/.