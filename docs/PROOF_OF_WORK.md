# Nordic Financial Infrastructure — Proof of Work

## Project summary

An independent Go backend engineering project exploring financial-platform primitives with PostgreSQL 16. The implementation focuses on preserving ledger invariants across payment writes, handling retries safely, recording asynchronous work transactionally, and making verification repeatable.

This is an engineering portfolio project. It is not a live bank, a regulated payment service, or evidence of production customer traffic.

## Engineering problem

A payment transfer can fail or be retried at several points. If balance changes, journal records, payment state, and event intent are written independently, the system can leave partial state or process the same request more than once.

The project addresses these problems through explicit domain rules and database transaction boundaries.

## Implemented design

1. **Money and ledger invariants** — monetary values use integer minor units with an explicit currency. Journal postings are validated for balanced debits and credits.
2. **Atomic payment writes** — the PostgreSQL payment flow writes payment/transaction state, journal records, account balance changes, and the outbox event within one database transaction.
3. **Concurrency control** — affected account rows are locked in stable ID order with `FOR UPDATE` to serialize conflicting balance updates.
4. **Idempotency** — request identity and persisted state provide replay handling and conflict detection for repeated keys.
5. **Transactional outbox** — event intent is stored with the financial transaction. The worker claims batches using leases and `FOR UPDATE SKIP LOCKED`, then records processing outcomes.
6. **Authentication and authorization** — the API verifies RS256 JWTs using an HTTPS JWKS endpoint and checks permissions for protected routes.
7. **Reconciliation** — a separate worker compares stored account balances with journal-derived balances and reports mismatches.

## Evidence map

| Engineering concern | Source evidence |
|---|---|
| Payment transaction boundary | `internal/paymentflow/postgres.go` |
| Ledger persistence and postings | `internal/ledger/postgres.go`, `internal/domain/` |
| Outbox enqueue, claim and retry | `internal/outbox/postgres.go` |
| Idempotency behavior | `internal/idempotency/`, `cmd/banking-api/` |
| Authentication and permissions | `internal/authn/`, `internal/authorization/` |
| Reconciliation comparison | `internal/reconciliation/`, `cmd/reconciliation-worker/` |
| Database schema and migrations | `migrations/postgres/` |
| API contract | `api/openapi.yaml` |
| Architecture decisions | [15 ADRs](../adr/README.md) |
| Automated verification | [GitHub Actions workflow](../.github/workflows/pipeline.yml) |

## Verification evidence

The repository's CI workflow defines these checks:

- Go formatting check
- `go vet ./...`
- `go test -race -count=1 ./...` with PostgreSQL 16 available as a service
- `go build ./...`
- `govulncheck ./...`
- Integrity checks for all 15 numbered ADRs
- Container build after the required verification jobs succeed

**Recorded main-branch evidence:** GitHub Actions run [#51902274622](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions/runs/51902274622) completed successfully for commit [`53bbe1039d74454cfee755aa42afad7621df593c`](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/commit/53bbe1039d74454cfee755aa42afad7621df593c) on 26 December 2026.

This is a historical CI result for that exact commit. It is not a claim that checks have been rerun after this documentation change. Check the Actions run associated with any later commit before describing that commit as passing.

## Deliberate boundaries

- The ledger worker currently claims outbox rows, normalizes their JSON payload, logs the outcome, and updates outbox state. It does not deliver events to Kafka, webhooks, banks, or external consumers.
- The reconciliation worker reports differences; it does not automatically repair balances.
- No live bank/payment-rail integration or regulated production operation is claimed.
- No production deployment, measured availability, disaster-recovery test, or backup-restore result is claimed.
- Architecture folders and extension interfaces do not by themselves prove that external infrastructure is deployed or connected.

## Architecture decisions

The [ADR index](../adr/README.md) records the reasoning and trade-offs behind the system. Key decisions include PostgreSQL-backed double-entry accounting and transactional outbox behavior (ADR-0001), worker execution and backpressure (ADR-0010), bank-connector isolation and reconciliation (ADR-0013), and deterministic verification/release readiness (ADR-0015).

## Interview walkthrough

A useful technical walkthrough is:

1. Start with the payment request and idempotency key.
2. Explain how the payment flow validates the request and protects account updates.
3. Trace the PostgreSQL transaction across payment, journal, balances, and outbox.
4. Explain how row locks protect concurrent transfers.
5. Follow the outbox worker's lease, claim, retry, and acknowledgement behavior.
6. Explain what reconciliation compares and what it intentionally does not repair.
7. Finish with the exact CI evidence and the boundaries above.

The strongest proof is the implementation and its tests, not the size of the repository or the number of documents.
