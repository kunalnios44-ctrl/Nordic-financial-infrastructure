# ADR-0015: Deterministic Verification and Release Readiness

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

The repository's GitHub Actions workflow has separate verification, security/infrastructure and container build/publish jobs. The workflow can build and publish an image after the required checks succeed. A workflow definition alone does not prove a particular commit passed; that must be established from the run associated with its exact SHA.

## Decision

- In the `verify` job, require formatting, `go vet ./...`, race-enabled tests and `go build ./...`.
- In the `security` job, run `govulncheck ./...` and check Terraform formatting only when Terraform `.tf` files exist.
- Make the container build/publish job depend on successful verify and security jobs for non-tag refs; pull requests build without publishing, while eligible non-PR events may publish to GHCR.
- Report CI status only from the Actions run for the exact commit SHA. Do not treat a queued, cancelled, skipped or unrelated run as green.
- Do not claim signed provenance, SBOM publication, deployment to production or runtime release validation unless those steps are added and pass.

## Consequences

The workflow provides distinct code verification, vulnerability scanning, conditional Terraform formatting and container image build/publish stages. Its success is commit-specific. The workflow does not by itself deploy the application to a production environment or prove operational readiness of external banking systems.

## Alternatives considered

- Treating a workflow file as proof of a successful run was rejected.
- Publishing images from pull requests was rejected in favor of build-only validation.
- Claiming production deployment or supply-chain attestations without configured steps was rejected.

## Evidence and revisit

Workflow: `.github/workflows/pipeline.yml`. Build definition: `Dockerfile` and `infrastructure/docker/entrypoint.sh`. Revisit when provenance/attestation, SBOM, deployment promotion and post-deployment verification are implemented and required by the release process.
