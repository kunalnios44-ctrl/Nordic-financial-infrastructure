# ADR-0003: Idempotency, Risk, Compliance, and Auditability

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

Retries and duplicate requests must not silently create duplicate local work. Risk decisions, compliance checks and audit records also need explicit boundaries. The current implementations are local in-memory components and simple policy/validation logic, not a durable fraud platform or regulatory screening service.

## Decision

- Use `internal/idempotency.Store` to reserve a key against a request key, identify replays, reject a key reused for a different request and store a response.
- Keep the separate `internal/ledger.IdempotencyStore` behavior documented as an in-memory duplicate-key guard; do not conflate it with a durable request-response idempotency service.
- Use `internal/risk.Evaluate` for the implemented positive-amount and currency checks with configurable review/block thresholds and a default-policy fallback for invalid thresholds.
- Describe `internal/compliance` only by the checks its code actually performs; it is not external sanctions, PEP or watchlist screening.
- Treat `internal/audit` and ledger audit events as in-memory records, not tamper-proof or durable audit storage.

## Consequences

The packages provide testable local primitives for replay detection, threshold decisions, validation and event recording. Their maps and slices are process-local; restart loses state. The risk policy is threshold-based and must not be presented as a calibrated risk model. Compliance logic does not establish legal or regulatory compliance by itself.

## Alternatives considered

- Allowing the same idempotency key to represent different request content was rejected because it makes replay ambiguous.
- Describing fixed amount thresholds as machine-learning or comprehensive fraud detection was rejected.
- Claiming durable audit retention or external compliance screening without those integrations was rejected.

## Evidence and revisit

Implementation: `internal/idempotency/store.go`, `internal/ledger/idempotency.go`, `internal/risk/policy.go`, `internal/compliance`, and `internal/audit`. Tests: `internal/idempotency/store_test.go`, `internal/risk/policy_test.go`, `internal/compliance/screen_test.go`, `internal/audit/trail_test.go`, and `internal/ledger/idempotency_test.go`. Revisit when durable storage, external screening providers and independently protected audit retention are implemented.
