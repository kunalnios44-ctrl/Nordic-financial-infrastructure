# Contract Testing

Schema and interface compatibility guidelines for **Nordic Financial Infrastructure**.

## Boundaries

- **HTTP & OpenAPI Contracts**: Verify request/response shapes, status codes, and error structures against `api/openapi/openapi.yaml`.
- **Bank & Clearing Connectors**: Validate settlement payload fields, currency codes (`SEK`, `DKK`, `EUR`, `CHF`), and idempotency keys.
- **Event & Outbox Payloads**: Ensure domain event schemas remain backward-compatible for downstream consumers.

## Practices

- Run contract checks before merging API or connector changes to catch breaking mismatches early.
