# 01 — System Architecture

## Goal

Understand the running processes, their responsibilities, and how data moves through the system. Architecture is not just a box diagram: each box must map to a real command, package, database object, or documented boundary.

## Components in the repository

| Component | Entrypoint / implementation | Responsibility |
|---|---|---|
| Banking API | `cmd/banking-api` | HTTP account and payment endpoints; JWT verification and authorization |
| Platform API | `cmd/platform-api` | Separate platform health/readiness HTTP service |
| PostgreSQL | `docker-compose.yml`, `migrations/postgres` | Durable accounts, payments, transactions, journal, idempotency, and outbox data |
| Ledger/domain | `internal/domain`, `internal/ledger`, `pkg/money` | Financial invariants, journal postings, and persisted account balances |
| Payment flow | `internal/paymentflow/postgres.go` | Coordinates a transfer in one PostgreSQL transaction |
| Outbox store | `internal/outbox/postgres.go` | Enqueues event intent and claims/retries/acknowledges rows |
| Ledger worker | `cmd/ledger-worker` | Claims outbox rows, validates/normalizes JSON, logs, and marks rows published |
| Reconciliation worker | `cmd/reconciliation-worker` | Compares stored balances with journal-derived balances and logs a summary |

## High-level data flow

```mermaid
flowchart TB
    Client[API client]
    API[banking-api: Go HTTP API]
    Auth[RS256 JWT verification + authorization]
    DB[(PostgreSQL 16)]
    PF[Payment flow transaction]
    LEDGER[Journal entries, lines and account balances]
    OUTBOX[(outbox_events)]
    LW[ledger-worker]
    LOG[Structured application logs]
    RW[reconciliation-worker]
    REPORT[Reconciliation summary]

    Client -->|HTTPS / JSON + Bearer token| API
    API --> Auth
    API -->|account and payment operations| DB
    API --> PF
    PF -->|atomic writes| LEDGER
    PF -->|same transaction| OUTBOX
    DB -->|leased batch, SKIP LOCKED| LW
    LW --> LOG
    LW -->|acknowledge or retry| DB
    DB -->|accounts + journal_lines| RW
    RW --> REPORT
    REPORT --> LOG
```

The diagram is a logical view of the documented implementation. Local requests in the README use `http://localhost`; HTTPS is the expected external deployment boundary, not a claim that the local demo is already TLS-terminated.

## Important boundaries

- The banking API exposes liveness and database readiness endpoints plus account and payment routes.
- The ledger worker currently parses and re-encodes event JSON, logs the payload, and marks the row published. It has no external publisher.
- The reconciliation worker calculates and logs a summary. It does not modify or repair account balances.
- The platform API is a separate small service; do not confuse it with the banking API.
- Infrastructure folders and extension points do not prove that cloud infrastructure, bank rails, Kafka, dashboards, or production deployments are running.

## How to trace a payment

1. Start at the `POST /v1/payments` handler in `cmd/banking-api/main.go`.
2. Follow the call to `paymentflow.NewPostgresStore(db)` and `Transfer`.
3. In `internal/paymentflow/postgres.go`, follow transaction creation, account locks, journal writes, balance updates, and outbox insert.
4. Follow `internal/outbox/postgres.go` to see how the worker claims and acknowledges the event.
5. Follow `cmd/ledger-worker/main.go` to see what processing actually happens today.
6. Follow `cmd/reconciliation-worker/main.go` to see the independent balance comparison.

## Architecture review questions

- Which process accepts client requests?
- Which data is the source of truth?
- Which writes must commit atomically?
- Which work happens asynchronously?
- What does the worker actually deliver, and what does it not deliver?
- Which component detects a balance mismatch, and does it repair it?

## Evidence locations

- `README.md` — architecture diagram and command overview.
- `cmd/banking-api/main.go`
- `internal/paymentflow/postgres.go`
- `internal/outbox/postgres.go`
- `cmd/ledger-worker/main.go`
- `cmd/reconciliation-worker/main.go`
- `docker-compose.yml`
