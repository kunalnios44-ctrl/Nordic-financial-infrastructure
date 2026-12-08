# 0015: Deterministic Verification and Release Readiness

- **Status**: Accepted

## Context

Shipping changes across API services, background workers, database migrations, and multi-currency domain packages for `SE`, `DK`, `FI`, and `CH` requires consistent pre-merge and release verification so unverified changes or broken assumptions do not slip through.

## Decision

- Require formatting (`gofmt`), static analysis (`go vet`), race testing (`go test -race`), and build verification to pass before treating changes as verified.
- Keep documentation, schema, and configuration claims strictly aligned with what is actually implemented and verified in the repository.

## Consequences

- Engineering progress stays honest, reproducible, and grounded in actual test and build results.
- Reviewers and operators can trust the verification status of each change.
