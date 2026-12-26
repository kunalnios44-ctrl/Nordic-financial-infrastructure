# ADR-0012: API Contract, RS256 Authentication, and Error Semantics

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Banking operations require authenticated callers, permission checks, validated requests, and durable account/payment behavior. The platform API is a separate lightweight service and has a narrower route surface.

## Decision
- Expose account creation and lookup through POST /v1/accounts and GET /v1/accounts/{id}.
- Expose payment transfer through POST /v1/payments with a required Idempotency-Key.
- Verify bearer JWTs using RS256 and signing keys loaded from an HTTPS JWKS endpoint.
- Validate issuer, audience, subject, expiry, and not-before claims before authorization.
- Apply account-read, account-write, and payment-approval permissions separately.
- Use PostgreSQL for account and payment operations; expose GET /healthz and GET /readyz.
- Keep platform-api health/readiness and request-ID middleware separate from banking-api business routes.

## Consequences
JWKS key IDs support signing-key rotation through refresh. Authentication and authorization remain distinct. Database readiness is checked independently of liveness. Idempotency reservation and payment completion are separate database steps, while the payment, journal, balance, and outbox writes share a transaction.

## Alternatives Considered
Static shared bearer secrets were rejected. Accepting unsigned or non-RS256 tokens was rejected. Treating authentication as authorization was rejected.

## Implementation Evidence
cmd/banking-api/main.go, internal/authn/jwks.go, internal/authorization/, internal/paymentflow/postgres.go, and cmd/platform-api/main.go.