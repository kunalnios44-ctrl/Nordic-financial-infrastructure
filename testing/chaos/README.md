# Chaos Testing

Controlled resilience and fault-injection guidelines for **Nordic Financial Infrastructure**.

## Scenarios

- **Worker & API Interruptions**: Verify graceful shutdown and clean recovery on `SIGTERM` and `SIGINT`.
- **Upstream & Rail Delays**: Test timeout, retry, and reconciliation handling when external clearing or storage is slow.
- **Partial Batch States**: Validate idempotency and outbox consistency across interrupted processing runs.

## Safety Rules

- Run fault experiments only in non-production environments with clear blast-radius limits and abort criteria.
