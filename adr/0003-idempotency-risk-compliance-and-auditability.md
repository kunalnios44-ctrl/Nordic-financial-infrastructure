# ADR-0003: Idempotency, Risk, Compliance, and Auditability

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Payment retries must not silently create duplicate transfers. Request replay protection, risk rules, compliance validation, and audit evidence have different responsibilities and storage guarantees.

## Decision
- Require an Idempotency-Key for payment creation.
- Persist the request fingerprint, response, and processing state in PostgreSQL.
- Reject reuse of a key with a different request fingerprint.
- Use stable payment, transaction, journal, and outbox IDs with database uniqueness.
- Keep risk thresholds and local compliance checks separate from authentication.
- Describe audit storage according to its actual implementation; operational logs are not a durable audit ledger.
- Treat idempotency reservation and payment execution as separate database operations in the current API flow.

## Consequences
Completed requests can replay their stored response; conflicting key reuse returns a conflict. Payment, journal, account balance, and outbox writes commit atomically. Because the idempotency record is finalized separately, interrupted requests require recovery handling. Local risk rules do not constitute a calibrated fraud platform or external sanctions screening.

## Alternatives Considered
Process-local idempotency was rejected for payment replay protection. Reusing a key for different request content was rejected. Treating logs as tamper-proof audit storage was rejected.

## Implementation Evidence
cmd/banking-api/main.go, internal/paymentflow/postgres.go, internal/ledger/postgres.go, internal/risk/, internal/compliance/, and migrations for idempotency_records.