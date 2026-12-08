# Integration Testing

Component and workflow verification guidelines for **Nordic Financial Infrastructure**.

## Coverage Areas

- **API & Domain Flows:** Verify account, payment, settlement, and reconciliation lifecycles across internal components.
- **PostgreSQL & Migrations:** Check schema constraints, migration ordering, transaction behavior, and persistence guarantees.
- **Background Workers:** Verify ledger and reconciliation worker cycles, outbox delivery, retry behavior, and graceful shutdown.

## Verification Standard

- Keep integration tests isolated and safe to run repeatedly.
- Use deterministic test data and controlled dependencies.
- Ensure test runs are reproducible in local and CI environments.
- Verify persisted state and observable outcomes, not only internal implementation details.
- Avoid relying on live external services in the default test suite.

> This document defines testing guidelines. It does not claim that all listed integrations or test suites are already implemented.
