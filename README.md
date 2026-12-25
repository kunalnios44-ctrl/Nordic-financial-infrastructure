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

The repository contains four executable commands:

| Command | Responsibility |
|---|---|
| `cmd/banking-api` | PostgreSQL-backed account and payment HTTP API |
| `cmd/platform-api` | Small platform health/readiness HTTP service |
| `cmd/ledger-worker` | Claims outbox events, validates/normalizes their JSON payload and records processing outcome in logs |
| `cmd/reconciliation-worker` | Compares account balances with journal-derived balances and logs a reconciliation summary |

The project is designed around explicit financial invariants and database transactions. It is an engineering implementation, not a live banking network or a licensed financial product.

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

This is a source-derived response from the health handler, not a claim that the API has been started or tested in your environment.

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

### Compose configuration note

The current `docker-compose.yml` supplies `DATABASE_URL` and service intervals, but does **not** pass `JWT_ISSUER`, `JWT_AUDIENCE`, or `JWT_JWKS_URL` to the `banking-api` container. Since the API validates these settings before opening its listener, a plain `docker compose up --build` does not provide a fully configured banking API. Configure those variables in the Compose service before treating the entire stack as a one-command local launch. The README deliberately does not claim otherwise.

The Compose file also starts the ledger and reconciliation worker containers. Their actual behavior and limits are described in the architecture section above.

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

Use this table as a screen-share guide. Each line gives the engineering problem and the recorded decision in simple Hindi + technical English. The linked ADR is the source of truth for context, trade-offs and consequences.

| ADR | Problem → recorded decision |
|---|---|
| [ADR-0001 · Double-entry ledger and outbox](adr/0001-double-entry-ledger-and-outbox.md) | **Problem:** debit/credit imbalance और partial balance updates का risk. **Decision:** integer minor units, balanced journal validation और staged posting; ADR यह भी साफ़ कहता है कि current in-memory ledger/outbox durable atomic DB flow नहीं है. |
| [ADR-0002 · Multi-currency and clearing rails](adr/0002-multi-currency-and-clearing-rails.md) | **Problem:** country/currency mismatch और accidental cross-currency arithmetic. **Decision:** explicit country/currency registries और conversion के बिना currency mixing reject करना; ADR package-level currency mismatch को भी record करता है. |
| [ADR-0003 · Idempotency, risk, compliance and auditability](adr/0003-idempotency-risk-compliance-and-auditability.md) | **Problem:** retries से duplicate work और unclear risk/audit boundaries. **Decision:** request-key replay checks, threshold-based local risk rules और separate audit/compliance packages; इसे external screening या regulatory certification नहीं माना गया है. |
| [ADR-0004 · Deterministic verification and observability](adr/0004-deterministic-verification-and-observability.md) | **Problem:** code changes को repeatably verify करना और runtime signals को अलग रखना. **Decision:** gofmt, vet, race tests, build और local structured telemetry; ADR exporter/dashboard deployment का दावा नहीं करता. |
| [ADR-0005 · Infrastructure isolation and environment boundaries](adr/0005-infrastructure-isolation-and-environment-boundaries.md) | **Problem:** application code और deployment concerns को mix होने से रोकना. **Decision:** Docker, Terraform, Kubernetes और Helm concerns अलग directories में; documentation-only areas को deployed infrastructure नहीं कहना. |
| [ADR-0006 · Currency conversion and FX auditing](adr/0006-currency-conversion-and-fx-auditing.md) | **Problem:** FX conversion में rate validation और rounding ambiguity. **Decision:** explicit pair/rate, rational arithmetic और defined half-up rounding; historical rate provenance अभी persist नहीं होती. |
| [ADR-0007 · Reliability, backup and recovery](adr/0007-reliability-targets-backup-and-recovery.md) | **Problem:** restart, backup और disaster recovery के बारे में unsupported guarantees. **Decision:** RPO/RTO या restore capability तभी claim करना जब targets और restore evidence मौजूद हों. |
| [ADR-0008 · Layered testing and contract boundaries](adr/0008-layered-testing-and-contract-boundaries.md) | **Problem:** unit tests को end-to-end या production proof समझ लेने का risk. **Decision:** deterministic package tests और race checks; API contract/integration coverage को उतना ही बताना जितना वास्तव में मौजूद है. |
| [ADR-0009 · Jurisdiction and compliance boundaries](adr/0009-jurisdiction-and-compliance-boundaries.md) | **Problem:** country support को legal compliance या payment-scheme approval समझा जा सकता है. **Decision:** country/currency mapping को software configuration तक सीमित रखना और legal/provider review को अलग requirement मानना. |
| [ADR-0010 · Worker cadence and backpressure](adr/0010-worker-execution-cadence-and-backpressure.md) | **Problem:** worker scheduling, shutdown और queue pressure. **Decision:** configurable intervals और signal-aware shutdown; ADR में worker loops को processing scaffolding बताया गया है. |
| [ADR-0011 · Schema evolution and migration discipline](adr/0011-database-schema-evolution-and-migration-discipline.md) | **Problem:** database schema changes से compatibility और data integrity टूट सकती है. **Decision:** reviewed SQL migrations और constraints; ADR के समय migration runner/transaction integration को pending बताया गया है. |
| [ADR-0012 · API contract and error semantics](adr/0012-api-contract-and-error-semantics.md) | **Problem:** documented API और actual handlers में drift. **Decision:** implemented routes का contract ही claim करना; missing domain handlers को implemented बताना नहीं. |
| [ADR-0013 · Bank connector isolation and reconciliation](adr/0013-bank-connector-isolation-and-reconciliation.md) | **Problem:** external bank data को सीधे ledger state बदलने देना unsafe है. **Decision:** connector, payment, settlement और reconciliation boundaries अलग रखना; live bank connectivity का दावा न करना. |
| [ADR-0014 · Observability and structured audit telemetry](adr/0014-observability-and-structured-audit-telemetry.md) | **Problem:** operational metrics/logs और business audit trail को एक समझना. **Decision:** अलग telemetry और audit components; in-memory lifetime और monitoring-export gaps स्पष्ट रखना. |
| [ADR-0015 · Deterministic verification and release readiness](adr/0015-deterministic-verification-and-release-readiness.md) | **Problem:** workflow definition को successful release समझ लेना. **Decision:** verify/security gates के बाद image build/publish; success केवल उसी commit के Actions run से साबित होगा. |

**Documentation drift to discuss honestly:** some ADRs describe an earlier implementation state (for example ADR-0001, 0010, 0011 and 0012). The current source tree now contains PostgreSQL stores, a migration runner and expanded banking API handlers. When presenting the project, explain the ADR's recorded decision separately from the newer code state; update the ADRs in a dedicated documentation review rather than silently rewriting their history.

## 09 · Honest project scope

This repository demonstrates Go backend engineering and local financial-domain components. The following boundaries matter:

- **No live bank connectivity:** connector/domain code is not proof of authenticated production bank integrations or clearing-rail access.
- **No production certification:** country/currency models and compliance checks do not establish regulatory approval, licensing, or legal compliance.
- **No external outbox delivery:** the ledger worker currently logs normalized event payloads and updates outbox state; it does not publish to an external broker or bank.
- **Reconciliation is not auto-repair:** the worker compares account and journal-derived balances and logs mismatches; it does not rewrite ledger history.
- **No disaster-recovery guarantee:** backup/restore automation and verified RPO/RTO are not claimed here.
- **No production deployment claim:** Docker and CI definitions show build/verification workflows, not a deployed production banking service.
- **Configuration is required:** the banking API requires a configured PostgreSQL DSN and JWT issuer/audience/JWKS endpoint.

The repository is a practical engineering project. Read the source, tests, migrations and ADRs together; where documentation and implementation differ, the implementation and its tests describe current behavior while ADRs preserve the decision record.

## 10 · Further reading

- [OpenAPI contract](api/openapi.yaml)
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
