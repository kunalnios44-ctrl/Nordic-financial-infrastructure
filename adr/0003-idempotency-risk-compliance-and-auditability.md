# 0003: Idempotency, Risk, Compliance, and Auditability

- **Status**: Accepted

## Context

Payment initiation, risk evaluation, compliance checks, and privileged actions must remain safe under retries, timeouts, and partial failures while preserving a traceable record of state transitions across jurisdictions (`SE`, `DK`, `FI`, `CH`).

## Decision

- Enforce idempotency keys on mutating operations (`internal/idempotency`) so duplicate requests do not cause duplicate ledger postings or side effects.
- Keep risk checks (`internal/risk`), compliance checks (`internal/compliance`), identity/authorization (`internal/identity`, `internal/authorization`), and audit logging (`internal/audit`) as explicit domain steps.
- Preserve immutable historical records rather than overwriting past state or audit trails.

## Consequences

- Retries become deterministic and safer across network and worker boundaries.
- Every state decision and authorization check leaves a clear audit trail for investigation and verification.
