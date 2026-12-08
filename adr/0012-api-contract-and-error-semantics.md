# 0012: API Contract and Error Semantics

- **Status**: Accepted

## Context

HTTP callers, bank integrations, and internal services interacting with `banking-api` across `SE`, `DK`, `FI`, and `CH` need predictable request/response shapes, explicit currency/amount fields, and structured error handling so failures are diagnosable without leaking internal details.

## Decision

- Align HTTP endpoints and schemas with the OpenAPI contract (`api/openapi`) rather than ad-hoc payload shapes.
- Map domain, validation, authorization, and infrastructure failures into consistent error semantics (`pkg/errors`) with safe external messaging.

## Consequences

- API consumers and contract tests have a clear specification to validate against.
- Clients and operators can distinguish retryable, validation, and authorization outcomes reliably.
