# 02 — Go Backend API

## Responsibility

The banking API is the synchronous entrypoint for account and payment operations. It translates HTTP requests into validated application/domain operations and PostgreSQL calls. The API is not the ledger itself: the ledger and payment-flow packages own financial behavior and persistence coordination.

## Current HTTP surface

| Method | Route | Purpose | Access |
|---|---|---|---|
| GET | `/healthz` | Process liveness | Public |
| GET | `/readyz` | PostgreSQL readiness; returns 204 when reachable | Public |
| POST | `/v1/accounts` | Create an account | Bearer JWT + account-write permission |
| GET | `/v1/accounts/{id}` | Read an account | Bearer JWT + account-read permission |
| POST | `/v1/payments` | Execute a same-currency transfer | Bearer JWT + payment-approve permission + `Idempotency-Key` |

Use `api/openapi.yaml` as the API contract and `cmd/banking-api/main.go` as the handler implementation. If they differ, report the mismatch rather than assuming one is correct.

## Request handling

The handler's JSON decoder:

- Limits request bodies to 1 MiB.
- Rejects unknown JSON fields.
- Requires one JSON object and rejects trailing JSON values.
- Returns a client error for malformed JSON.

The handlers normalize currency input before creating money values. Domain constructors and stores perform additional validation; HTTP validation is not a replacement for database constraints.

## Authentication and authorization

The API uses an RS256 JWT verifier backed by an HTTPS JWKS URL. Startup requires:

- `DATABASE_URL`
- `JWT_ISSUER`
- `JWT_AUDIENCE`
- `JWT_JWKS_URL` (absolute HTTPS URL)

Protected routes require a valid bearer token with the configured issuer, audience, subject, and an authorized role/permission. Do not invent a local fake JWT or bypass this check for a demo. Use a real test identity-provider configuration when exercising protected routes.

## Health versus readiness

- `/healthz` answers whether the HTTP process is alive. It does not prove the database is reachable.
- `/readyz` pings PostgreSQL with a short timeout and returns 204 only when the database is reachable.
- A successful liveness check must not be described as proof that payment processing works.

## Lifecycle and operational behavior

The command opens PostgreSQL using the pgx stdlib driver, configures connection-pool limits, applies the embedded PostgreSQL migration runner, constructs the JWT verifier, and runs an HTTP server with signal-aware shutdown. Inspect the current source for exact timeout and shutdown settings before changing operational documentation.

## Safe local checks

Once the API is configured and running:

```bash
curl -i http://localhost:8080/healthz
curl -i http://localhost:8080/readyz
```

The first is a liveness check. The second checks database readiness. Protected account/payment routes additionally require valid identity-provider credentials and permission claims.

## Review checklist

- Is the request size bounded?
- Are unknown fields rejected?
- Are errors mapped to appropriate HTTP status codes?
- Is authentication performed before protected business operations?
- Is authorization distinct from authentication?
- Does readiness check its dependency?
- Are secrets and real issuer URLs kept out of committed source?

## Evidence locations

- `cmd/banking-api/main.go`
- `internal/authn`
- `internal/authorization`
- `api/openapi.yaml`
- `migrations/postgres/runner.go`
