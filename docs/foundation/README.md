# Engineering Foundation Study Guide

This folder is a revision guide for the current repository. It explains the system in seven connected stages, points to implementation evidence, and separates implemented behavior from boundaries and future work.

## Study path

1. [System architecture](01-system-architecture.md) — components, responsibilities, and request/data flow.
2. [Go backend API](02-go-backend-api.md) — HTTP entrypoints, validation, authentication, configuration, and lifecycle.
3. [PostgreSQL](03-postgresql.md) — persistence, transactions, row locks, migrations, and data integrity.
4. [Double-entry ledger](04-double-entry-ledger.md) — money representation, journal postings, and balance invariants.
5. [Idempotency](05-idempotency.md) — request identity, replay behavior, and concurrency boundaries.
6. [Transactional outbox](06-transactional-outbox.md) — atomic event intent, leases, retries, and current delivery limits.
7. [Reconciliation and failure testing](07-reconciliation-and-failure-testing.md) — independent balance checks and evidence-driven verification.

## How to use these notes

For each stage:

- Read the concept and the flow.
- Open the linked source files and compare the explanation with the implementation.
- Trace one request or database operation from entrypoint to persistence.
- Run the listed checks when a development environment is available.
- Record what you personally verified; do not treat documentation as runtime proof.

## Repository-wide verification commands

Run from the repository root:

```bash
make fmt
make vet
make test
make race
make build
make verify
```

These are the repository's documented Makefile targets. A command listed here is a verification procedure, not a claim that it has just been run. Check the GitHub Actions run for the exact commit before claiming CI passed.

## Scope and honesty

This is an engineering portfolio project, not a production banking service or regulatory certification. The current ledger worker validates/normalizes outbox JSON and logs it; it does not deliver to Kafka, a webhook, a bank, or another external consumer. The reconciliation worker reports mismatches; it does not repair balances. See each stage for more precise boundaries.
