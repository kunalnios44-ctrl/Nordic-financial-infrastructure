<!--
  Nordic Financial Infrastructure
  Documentation is intentionally limited to behavior visible in this repository.
-->

<div align="center">
  <img src="assets/nfi-banner.svg" alt="Nordic Financial Infrastructure" width="100%" />

  # Nordic Financial Infrastructure

  **Go-based financial infrastructure engineering: ledger, payments, PostgreSQL, outbox processing and reconciliation.**

  [![Go](https://img.shields.io/badge/Go-1.26.4-00ADD8?logo=go&logoColor=white)](go.mod)
  [![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](docker-compose.yml)
  [![Docker](https://img.shields.io/badge/Docker-Multi--stage-2496ED?logo=docker&logoColor=white)](Dockerfile)
  [![GitHub Actions](https://img.shields.io/badge/GitHub%20Actions-CI%20%2F%20Security-2088FF?logo=githubactions&logoColor=white)](.github/workflows/pipeline.yml)
  [![Workflow](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions/workflows/pipeline.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions/workflows/pipeline.yml)

  <sub>Engineering portfolio project · Main branch · Go + PostgreSQL</sub>
</div>

---

## 01 · What this project is

Nordic Financial Infrastructure is a Go project exploring the backend building blocks of a financial platform: account balances, double-entry journal entries, payment transfers, idempotency, transactional outbox records, and reconciliation.

For a concise engineering case study, implementation evidence, verification scope, and known boundaries, see the [Proof of Work](docs/PROOF_OF_WORK.md).

The repository contains four executable commands:

| Command | Responsibility |
|---|---|
| `cmd/banking-api` | PostgreSQL-backed account and payment HTTP API |
| `cmd/platform-api` | Small platform health/readiness HTTP service |
| `cmd/ledger-worker` | Claims outbox events, validates/normalizes their JSON payload and records processing outcome in logs |
| `cmd/reconciliation-worker` | Compares account balances with journal-derived balances and logs a reconciliation summary |

The project is designed around explicit financial invariants and database transactions.

## 02 · Architecture at a glance

The diagram below reflects the current command implementations and PostgreSQL data flow. It does **not** imply an external bank connection or a message broker.

```mermaid
flowchart TB
    Client[API Client]
    API[banking-api<br/>HTTP + JWT verification]
    DB[(PostgreSQL 16)]
    PF[Payment flow<br/>single DB transaction]
    JOURNAL[Journal entries<br/>journal lines + account balances]
    OUTBOX[(Transactional outbox<br/>outbox_events)]
    LW[ledger-worker<br/>claim / lease / retry]
    LOG[Structured application logs]
    RW[reconciliation-worker<br/>periodic SQL comparison]
    RESULT[Reconciliation summary<br/>account count / mismatches / delta]

    Client -->|HTTPS / JSON + Bearer JWT| API
    API -->|accounts / payments| DB
    API --> PF
    PF -->|atomic commit| JOURNAL
    PF -->|same transaction| OUTBOX
    JOURNAL --> DB
    OUTBOX --> DB
    DB -->|ClaimBatch: FOR UPDATE SKIP LOCKED| LW
    LW -->|normalize payload + log outcome| LOG
    LW -->|mark published or schedule retry| DB
    DB -->|accounts + journal_lines| RW
    RW --> RESULT
    RESULT --> LOG
```

### Important worker boundary

The ledger worker currently claims leased outbox rows, decodes and re-encodes their JSON payload, logs the payload, and marks the row published. It does **not** send events to Kafka, a webhook, a bank, or another external consumer. The reconciliation worker compares the stored account balance with the opening balance plus journal-derived net postings; it logs a summary rather than automatically correcting balances.

## 03 · Implemented capabilities

| Area | Evidence in source | What the code does |
|---|---|---|
| Double-entry journal | `internal/domain`, `internal/ledger` | Validates journal entries and applies debit/credit postings |
| Money representation | `pkg/money` | Uses integer minor units and explicit currency values |
| PostgreSQL ledger | `internal/ledger/postgres.go` | Persists accounts, journal entries, journal lines and balance updates |
| Payment transaction | `internal/paymentflow/postgres.go` | Writes payment, transaction, journal, account balances and outbox event in one DB transaction |
| Idempotency | `internal/idempotency`, `cmd/banking-api` | Stores request identity/state and handles completed replays and key conflicts |
| Transactional outbox | `internal/outbox/postgres.go` | Enqueues in a caller-owned transaction; claims batches using leases and `SKIP LOCKED`; supports retry and acknowledgement |
| Authentication | `internal/authn`, `internal/authorization` | Verifies RS256 JWTs using an HTTPS JWKS endpoint and checks permissions |
| Reconciliation | `cmd/reconciliation-worker`, `internal/reconciliation` | Compares ledger-derived values and identifies mismatches |
| Migration runner | `migrations/postgres/runner.go` | Applies embedded SQL migrations under an advisory transaction lock and checks historical checksums |
| API contract | `api/openapi.yaml` | OpenAPI 3.0.3 description of the API contract |
| CI / security | `.github/workflows/pipeline.yml` | Go verification, vulnerability scan, ADR integrity check and container build/publish workflow |

## 04 · API quick reference

The banking API exposes these routes in `cmd/banking-api/main.go`:

| Method | Route | Purpose | Authentication |
|---|---|---|---|
| GET | `/healthz` | Process liveness | No bearer token |
| GET | `/readyz` | PostgreSQL readiness (`204` when reachable) | No bearer token |
| POST | `/v1/accounts` | Create a PostgreSQL account | Bearer JWT + account-write permission |
| GET | `/v1/accounts/{id}` | Read an account | Bearer JWT + account-read permission |
| POST | `/v1/payments` | Execute a same-currency account transfer | Bearer JWT + payment-approve permission + `Idempotency-Key` |

The API requires these environment variables at startup:

- `DATABASE_URL`
- `JWT_ISSUER`
- `JWT_AUDIENCE`
- `JWT_JWKS_URL` — must be an absolute HTTPS URL

The JWT verifier loads its signing keys during startup. Protected account/payment routes require a valid RS256 bearer token with the configured issuer, audience, subject and an authorized role.

### Safe liveness request

Once the API is running:

```bash
curl -i http://localhost:8080/healthz
```

The handler in `cmd/banking-api/main.go` returns HTTP `200` and this JSON body:

```json
{
  "service": "banking-api",
  "status": "ok"
}
```


### Payment request shape

The payment handler expects all of the following fields: `payment_id`, `transaction_id`, `journal_entry_id`, `outbox_event_id`, `from_account_id`, `to_account_id`, `amount_minor`, and `currency`. It also requires a bearer token and an `Idempotency-Key` header. Use unique stable identifiers and existing accounts in the same currency.

See the exact schema and response/error contract in [api/openapi.yaml](api/openapi.yaml). No fabricated payment response is included here.

## 05 · Run locally

### Requirements

- Go version declared in [go.mod](go.mod)
- Docker Engine and Docker Compose v2
- A reachable PostgreSQL instance
- A JWT issuer, audience and HTTPS JWKS endpoint for starting `banking-api`

### Start PostgreSQL

The Compose file defines PostgreSQL 16, maps `migrations/postgres/` into the image's initialization directory, and persists database files in the `pgdata` volume.

```bash
docker compose up -d postgres
```

### Start the API

Set the database and JWT configuration in your shell, then run the API:

```bash
export DATABASE_URL='postgres://nfi_user:nfi_password@localhost:5432/nfi_ledger?sslmode=disable'
export JWT_ISSUER='https://your-issuer.example/'
export JWT_AUDIENCE='your-api-audience'
export JWT_JWKS_URL='https://your-issuer.example/.well-known/jwks.json'

go run ./cmd/banking-api
```

Replace the example issuer/audience/JWKS values with a real test identity-provider configuration. The project does not ship a fake token issuer or hard-coded development JWT.

In another terminal:

```bash
curl -i http://localhost:8080/healthz
curl -i http://localhost:8080/readyz
```

### Compose configuration

Pass the JWT settings into the `banking-api` service in `docker-compose.yml` so Compose can start the API with its required identity-provider configuration:

```yaml
  banking-api:
    # Keep the existing build, depends_on and ports configuration.
    environment:
      DATABASE_URL: postgres://nfi_user:nfi_password@postgres:5432/nfi_ledger?sslmode=disable
      BANKING_API_ADDR: ":8080"
      JWT_ISSUER: ${JWT_ISSUER}
      JWT_AUDIENCE: ${JWT_AUDIENCE}
      JWT_JWKS_URL: ${JWT_JWKS_URL}
```

Export the values in your shell (or define them in a project-level `.env` file), then launch the full stack:

```bash
export JWT_ISSUER='https://your-issuer.example/'
export JWT_AUDIENCE='your-api-audience'
export JWT_JWKS_URL='https://your-issuer.example/.well-known/jwks.json'

docker compose up --build
```

Use the HTTPS JWKS URL and issuer/audience values from your test identity provider. Compose passes these settings to the API container alongside the database configuration. The Compose file also starts the ledger and reconciliation worker containers; their behavior is described in the architecture section above.

## 06 · Verify the code

The [Makefile](Makefile) provides the repository's standard targets:

```bash
make fmt       # gofmt -w .
make vet       # go vet ./...
make test      # go test -count=1 ./...
make race      # go test -race -count=1 ./...
make build     # go build ./...
make verify    # formatting + vet + race tests + build
```

The CI workflow at [.github/workflows/pipeline.yml](.github/workflows/pipeline.yml) defines:

1. **Verify** — Go setup, formatting check, `go vet`, race-enabled tests and build, with PostgreSQL 16 available as a service.
2. **Security and ADR integrity** — `govulncheck ./...` and checks that the 15 numbered ADR records exist and are linked from the ADR index.
3. **Container build and publish** — builds the multi-binary Docker image after required checks; publishing is skipped for pull requests.

Check the [Actions history](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions) for the result tied to a specific commit. A badge or workflow definition alone is not proof that the latest commit passed.

## 07 · Repository map

```text
.
├── .github/workflows/       # CI, security and container workflow
├── adr/                    # 15 Architecture Decision Records + index
├── api/                    # OpenAPI contract
├── cmd/
│   ├── banking-api/         # Banking HTTP API
│   ├── ledger-worker/       # Outbox worker process
│   ├── platform-api/        # Platform health/readiness service
│   └── reconciliation-worker/
├── dashboard/              # Static dashboard assets
├── docs/
│   ├── architecture/
│   ├── compliance/
│   ├── country-coverage/
│   ├── financial-model/
│   ├── operations/
│   └── security/
├── infrastructure/
│   ├── docker/
│   ├── helm/
│   ├── kubernetes/
│   └── terraform/
├── internal/
│   ├── audit/ authn/ authorization/
│   ├── bankconnector/ compliance/
│   ├── country/ currency/ customer/
│   ├── domain/ fx/ idempotency/ identity/
│   ├── ledger/ outbox/ payment/ paymentflow/
│   ├── reconciliation/ risk/ settlement/ transaction/
├── migrations/postgres/     # SQL migrations + migration runner
├── observability/           # Monitoring and dashboard guidance
├── pkg/                     # Shared account, clock, errors, money, telemetry
├── runbooks/                # Operational runbook documentation
├── security/                # Policy and supply-chain documentation
├── testing/                 # Integration, contract, load and chaos test guidance
├── Dockerfile
├── Makefile
├── docker-compose.yml
├── go.mod
└── go.sum
```

## 08 · Interview walkthrough — ADR control centre

Use this table as a screen-share guide. Each row explains the engineering problem and the decision in clear, simple English. Open the linked ADR for the full context, trade-offs, and consequences.

| ADR | Problem → decision |
|---|---|
| [ADR-0001 · Double-entry ledger and outbox](adr/0001-double-entry-ledger-and-outbox.md) | **Problem:** Unbalanced debit and credit entries could cause incorrect balances or partial updates. **Decision:** Use integer minor units, validate balanced journal entries, and stage balance changes before applying them. The ADR also records that the current in-memory ledger and outbox are not a durable, atomic database workflow. |
| [ADR-0002 · Multi-currency and clearing rails](adr/0002-multi-currency-and-clearing-rails.md) | **Problem:** Country and currency rules can conflict, and mixing currencies without conversion can produce incorrect results. **Decision:** Use explicit country and currency registries, and reject cross-currency calculations unless a conversion is provided. The ADR also records differences between currency support in separate packages. |
| [ADR-0003 · Idempotency, risk, compliance and auditability](adr/0003-idempotency-risk-compliance-and-auditability.md) | **Problem:** Retries can create duplicate work, while risk and audit responsibilities need clear boundaries. **Decision:** Check request keys for replays, use local threshold-based risk rules, and keep audit and compliance logic in separate packages. These checks are not external screening or regulatory certification. |
| [ADR-0004 · Deterministic verification and observability](adr/0004-deterministic-verification-and-observability.md) | **Problem:** Changes need repeatable checks, and runtime signals should be kept separate from business behavior. **Decision:** Run formatting, vet, race tests, and builds, and use the available structured logging and local metrics. The ADR does not claim that exporters or dashboards are deployed. |
| [ADR-0005 · Infrastructure isolation and environment boundaries](adr/0005-infrastructure-isolation-and-environment-boundaries.md) | **Problem:** Application code and deployment concerns should not become tightly coupled. **Decision:** Keep Docker, Terraform, Kubernetes, and Helm work in separate areas. Documentation-only folders are not presented as deployed infrastructure. |
| [ADR-0006 · Currency conversion and FX auditing](adr/0006-currency-conversion-and-fx-auditing.md) | **Problem:** Exchange rates need validation, and rounding rules must be predictable. **Decision:** Require an explicit currency pair and rate, use rational arithmetic, and apply a defined round-half-up rule. Historical rate sources are not currently stored. |
| [ADR-0007 · Reliability, backup and recovery](adr/0007-reliability-targets-backup-and-recovery.md) | **Problem:** Restart, backup, and disaster recovery claims need evidence. **Decision:** Do not claim RPO, RTO, or tested restore capability until targets are documented and restore tests have been completed. |
| [ADR-0008 · Layered testing and contract boundaries](adr/0008-layered-testing-and-contract-boundaries.md) | **Problem:** Unit tests can be mistaken for proof of end-to-end or production behavior. **Decision:** Use deterministic package tests and race checks, and describe API contract and integration coverage only where the corresponding tests exist. |
| [ADR-0009 · Jurisdiction and compliance boundaries](adr/0009-jurisdiction-and-compliance-boundaries.md) | **Problem:** Country support can be mistaken for legal compliance or approval to use a payment scheme. **Decision:** Treat country and currency mapping as software configuration. Legal review and provider approval remain separate requirements. |
| [ADR-0010 · Worker cadence and backpressure](adr/0010-worker-execution-cadence-and-backpressure.md) | **Problem:** Workers need predictable scheduling and safe shutdown, while queue pressure must be handled deliberately. **Decision:** Use configurable intervals and signal-aware shutdown. The ADR describes the worker loops as basic processing scaffolding, not complete workload processing. |
| [ADR-0011 · Schema evolution and migration discipline](adr/0011-database-schema-evolution-and-migration-discipline.md) | **Problem:** Database changes can break compatibility or data integrity. **Decision:** Use reviewed SQL migrations and database constraints. The ADR records that migration execution and transaction integration were not yet implemented at the time of that decision. |
| [ADR-0012 · API contract and error semantics](adr/0012-api-contract-and-error-semantics.md) | **Problem:** API documentation can drift away from the handlers that are actually available. **Decision:** Document and claim only implemented routes. Do not present missing business endpoints as working features. |
| [ADR-0013 · Bank connector isolation and reconciliation](adr/0013-bank-connector-isolation-and-reconciliation.md) | **Problem:** External bank data should not change ledger balances without validation. **Decision:** Keep connector, payment, settlement, and reconciliation responsibilities separate. The repository does not claim live bank connectivity. |
| [ADR-0014 · Observability and structured audit telemetry](adr/0014-observability-and-structured-audit-telemetry.md) | **Problem:** Operational metrics and logs serve a different purpose from business audit records. **Decision:** Keep telemetry and audit components separate, and state clearly that current in-memory data is temporary and is not exported to a monitoring platform. |
| [ADR-0015 · Deterministic verification and release readiness](adr/0015-deterministic-verification-and-release-readiness.md) | **Problem:** A workflow definition alone does not prove that a release has passed. **Decision:** Run verification and security checks before building or publishing an image. Confirm success from the Actions run for the exact commit. |

**Documentation note:** Some ADRs describe an earlier implementation state, including ADR-0001, ADR-0010, ADR-0011, and ADR-0012. The current source tree now includes PostgreSQL stores, a migration runner, and additional banking API handlers. In an interview, explain the decision recorded in each ADR separately from the current code. Keep the decision history intact and update ADRs through a separate documentation review when needed.

## 09 · Architecture Boundaries & Extensibility

The platform's modular domain packages and interface boundaries provide clear extension points for integrating external infrastructure without coupling provider-specific behavior to core financial logic.

- **Payment rails:** Adapter implementations can connect payment workflows to SEPA, SWIFT and Stripe while keeping rail-specific protocols, validation and responses behind dedicated interfaces.
- **Message brokers:** Outbox delivery can be extended with Kafka or NATS publishers, preserving the transactional boundary between database writes and asynchronous event delivery.
- **Observability:** The telemetry and logging boundaries can be connected to production observability stacks for metrics, traces, dashboards and centralized log collection.

These extension points keep core ledger, payment, settlement and reconciliation responsibilities modular as external providers and operational infrastructure are introduced.

## 10 · Further reading

- [OpenAPI contract](api/openapi.yaml)
- [Engineering foundation study guide](docs/foundation/README.md) — seven-stage architecture and implementation revision notes.
- [ADR index](adr/README.md)
- [Architecture documentation](docs/architecture/system-overview.md)
- [Operations documentation index](docs/operations/documentation-index.md)
- [Migration and schema discipline](docs/operations/migrations-and-schema-discipline.md)
- [Worker and API operations](docs/operations/worker-and-api-operations.md)
- [Honest verification policy](docs/operations/honest-verification-and-no-placeholder-policy.md)
- [Security documentation](docs/security/threat-and-supply-chain-baseline.md)
- [Runbooks](runbooks/README.md)
- [CI workflow](.github/workflows/pipeline.yml)

---

<div align="center">
  <sub>Built as an independent Go and financial-infrastructure engineering project. Claims are intentionally limited to code and workflow evidence in this repository.</sub>
</div>
