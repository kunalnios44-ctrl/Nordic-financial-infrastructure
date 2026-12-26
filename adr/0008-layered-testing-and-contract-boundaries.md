# ADR-0008: Layered Testing and Contract Boundaries

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
The platform combines domain rules, PostgreSQL adapters, HTTP handlers, and background workers. Verification must distinguish package behavior from database, API, and external-provider behavior.

## Decision
- Test domain invariants such as currency validation and balanced journal postings independently.
- Verify PostgreSQL adapters against database constraints and transaction behavior.
- Cover rollback, duplicate identifiers, account locking, and payment/outbox atomicity.
- Test worker lease claims, retry scheduling, and lease-owner acknowledgement.
- Test JWT validation, authorization, API request validation, and HTTP error behavior.
- Run the repository Go test suite with race detection in CI.
- Keep external bank interoperability tests separate from local domain tests.

## Consequences
Layered tests make failures easier to isolate. Race detection covers only code paths exercised by tests. A passing unit suite does not prove production database capacity, external bank connectivity, or disaster recovery. PostgreSQL-specific behavior must be tested against a compatible server version.

## Alternatives Considered
Treating compilation as runtime correctness was rejected. Treating domain unit tests as proof of SQL correctness was rejected. Coupling every test to a live bank provider was rejected.

## Implementation Evidence
internal/ledger/, internal/paymentflow/, internal/outbox/, internal/authn/, internal/reconciliation/, cmd/*_test.go, and .github/workflows/pipeline.yml.