# ADR-0012: API Contract and Error Semantics

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

The repository has an OpenAPI 3.0.3 document and a Go HTTP server. The current server registers only `GET /healthz`; other methods receive 405. The OpenAPI file describes this health response only. Shared error definitions exist in `pkg/errors`, but the current handler does not expose a broader set of domain operations or demonstrate a complete domain-error-to-HTTP mapping.

## Decision

- Keep the currently implemented HTTP surface explicit and small: `GET /healthz`.
- Return the documented service/status JSON for GET and Method Not Allowed for other methods.
- Treat `api/openapi.yaml` as the current health endpoint contract, not as evidence of a complete banking API.
- Do not claim payment, account, ledger or settlement endpoints are implemented until handlers, request validation, response schemas and tests exist.
- Introduce consistent error mapping when business endpoints are added, with safe client messages and internal diagnostic detail kept separate.

## Consequences

The current liveness endpoint has a narrow, testable contract. API consumers cannot currently initiate payments or query ledger operations through this server. The shared error package is available to application code but does not itself create HTTP semantics.

## Alternatives considered

- Publishing undocumented endpoints was rejected because clients need a stable contract.
- Treating package-level domain functionality as an HTTP API was rejected.
- Returning internal error details directly to clients was rejected as an unsafe default.

## Evidence and revisit

Implementation: `cmd/banking-api/main.go` and `pkg/errors`. Contract: `api/openapi.yaml`. Revisit when business handlers, request/response validation, error mapping and handler tests are implemented together.
