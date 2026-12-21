<!--
Nordic Financial Infrastructure
Repository documentation is intentionally evidence-led:
implemented code, tests, workflows, and documentation are described separately.
-->

<div align="center">
  <img src="assets/nfi-banner.svg" alt="Nordic Financial Infrastructure — Sweden, Denmark, Finland and Switzerland" width="100%">
</div>

<div align="center">

# Nordic Financial Infrastructure

**Multi-country · Multi-currency · Financial systems engineering**

[![Go](https://img.shields.io/badge/Go-1.26.12-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Multi--stage-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/)
[![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-CI%20%7C%20Security%20%7C%20CD-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)](https://github.com/features/actions)
[![OpenAPI](https://img.shields.io/badge/OpenAPI-3.0.3-6BA539?style=for-the-badge&logo=openapiinitiative&logoColor=white)](https://www.openapis.org/)
[![License](https://img.shields.io/badge/License-MIT-yellow?style=for-the-badge)](LICENSE)
[![Stage](https://img.shields.io/badge/Stage-Engineering%20Foundation-orange?style=for-the-badge)](#current-implementation-status)

**Sweden 🇸🇪 · Denmark 🇩🇰 · Finland 🇫🇮 · Switzerland 🇨🇭**

[Architecture](#architecture-and-system-boundaries) · [Financial domains](#financial-domain-implementation) · [Security](#security-risk-and-control-foundations) · [Infrastructure](#infrastructure-and-observability) · [Verification](#verification-and-ci) · [Documentation](#documentation-map) · [Roadmap](#engineering-roadmap)

</div>

---

## Project overview

Nordic Financial Infrastructure is an independently developed Go engineering project for exploring the foundations of multi-country, multi-currency financial systems. The repository is being developed incrementally, with an emphasis on explicit financial domain rules, deterministic behavior, testable boundaries, security-aware service design, operational discipline, and traceable architectural decisions.

The initial jurisdiction and currency model covers:

| Country | ISO country code | Currency | ISO currency code |
|---|---:|---|---:|
| Sweden 🇸🇪 | `SE` | Swedish krona | `SEK` |
| Denmark 🇩🇰 | `DK` | Danish krone | `DKK` |
| Finland 🇫🇮 | `FI` | Euro | `EUR` |
| Switzerland 🇨🇭 | `CH` | Swiss franc | `CHF` |

The country/currency mappings are software domain foundations. They do not imply integrations with national payment schemes, clearing systems, banks, identity providers, or regulators.

### Engineering principles

- **Correctness before convenience:** represent monetary values deliberately and validate state transitions.
- **Explicit boundaries:** keep country, currency, identity, authorization, payment, ledger, and infrastructure concerns understandable.
- **Idempotent behavior:** design request and processing boundaries with duplicate execution in mind.
- **Traceability:** record architecture decisions and keep implementation evidence discoverable.
- **Security by design:** make authorization, audit, risk, compliance, and supply-chain concerns visible in the engineering model.
- **Operational readiness:** treat verification, observability, deployment, and recovery as engineering work—not README claims.
- **Honest status:** distinguish source code and tests that exist from integrations and workflows that are still planned.

> **Scope statement:** This repository is an engineering project, not a licensed bank or production financial service. It does not claim live bank connectivity, real-money payment execution, customer-fund custody, production settlement, or regulatory certification.

## At a glance

| Area | Repository evidence |
|---|---|
| Language and application | Go module, three command entry points, internal domain packages |
| Countries and currencies | Country and currency packages for SE, DK, FI, and CH |
| Financial models | Account, money, journal-entry, payment, settlement, transaction, and FX packages |
| Ledger foundations | Ledger service, audit, idempotency, reconciliation, statement, and summary components |
| Processing patterns | Idempotency store and outbox store packages |
| Risk and controls | Authorization, identity, compliance screening, risk policy, and audit trail packages |
| Bank integration boundary | Bank connector interface/package and tests |
| API contract | OpenAPI documents liveness, readiness, account creation/read, and payment transfer |
| Runtime processes | Banking API, ledger worker, and reconciliation worker |
| Data and schema | PostgreSQL initial ledger migration |
| Container | Multi-stage Docker build and non-root runtime baseline |
| Automation | GitHub Actions verification, vulnerability analysis, infrastructure formatting check, and container build/publish workflow |
| Architecture records | ADR 0001 through ADR 0015 |
| Documentation | Architecture, financial model, country scope, compliance, security, operations, and runbook material |

The table is an inventory of repository artifacts, not a claim that every domain is connected end-to-end or production-ready.

## Architecture and system boundaries

The repository separates executable processes, financial domain packages, shared primitives, infrastructure definitions, and operational documentation.

```mermaid
flowchart TB
    CLIENT["HTTP client"]
    subgraph APP["Executable processes"]
      API["banking-api"]
      LW["ledger-worker"]
      RW["reconciliation-worker"]
    end
    CLIENT -->|"GET /healthz"| API

    subgraph DOMAIN["Internal financial domains"]
      COUNTRY["Country / Currency"]
      CUSTOMER["Customer / Identity"]
      AUTH["Authorization"]
      PAYMENT["Payment / Transaction"]
      LEDGER["Ledger / Journal"]
      SETTLEMENT["Settlement"]
      FX["FX conversion"]
      RECON["Reconciliation"]
      IDEM["Idempotency"]
      OUTBOX["Outbox"]
      RISK["Risk / Compliance"]
      AUDIT["Audit trail"]
      BANK["Bank connector boundary"]
    end

    subgraph SHARED["Shared packages"]
      MONEY["Money"]
      ACCOUNT["Account"]
      CLOCK["Clock"]
      ERRORS["Errors"]
      OBS["Observability"]
    end

    subgraph OPS["Engineering and operations"]
      CI["GitHub Actions"]
      CONTAINER["Docker"]
      DB["PostgreSQL migration"]
      TELEMETRY["Prometheus / Grafana documentation"]
      DOCS["ADRs / architecture / runbooks"]
    end

    APP -. "domain integration is incremental" .-> DOMAIN
    DOMAIN -. "shared primitives" .-> SHARED
    APP --> OPS
    DOMAIN --> OPS
```

**Important boundary:** the diagram is a repository-level component map. It does not assert that all packages are wired into a complete application flow. The current API contract and runtime behavior must be checked against the source and tests before treating any additional endpoint or worker capability as operational.

### Executable processes

| Entry point | Current documented responsibility | Boundary |
|---|---|---|
| `cmd/banking-api` | PostgreSQL-backed accounts and payments HTTP API, plus liveness/readiness | Payment transfers require a durable `Idempotency-Key` |
| `cmd/ledger-worker` | PostgreSQL outbox poller | Claims leased events, validates/logs JSON payloads, marks published or retries failures |
| `cmd/reconciliation-worker` | PostgreSQL ledger balance invariant checker | Compares balances with opening funds plus net journal movement |

The service processes and internal domain packages are separate pieces of the implementation. End-to-end orchestration, persistence, and external integrations must be verified independently.

## Financial domain implementation

The following sections map the source packages and their corresponding tests. Package presence and unit tests are evidence of implementation at a domain/package level; they are not proof of a complete banking product.

### Country, currency, money, and accounts

| Component | Location | Engineering responsibility |
|---|---|---|
| Country rules | `internal/country/` | Country identifiers and country-level domain validation |
| Currency rules | `internal/currency/` | Currency identifiers and supported currency mapping |
| Monetary primitive | `pkg/money/` | Shared money representation and monetary operations |
| Account model | `pkg/account/` | Account domain types and account-level rules |
| Clock abstraction | `pkg/clock/` | Shared time abstraction for deterministic domain behavior |
| Error package | `pkg/errors/` | Shared application/domain error definitions |

Country/currency scope currently documented: Sweden/SEK, Denmark/DKK, Finland/EUR, and Switzerland/CHF. Monetary calculations must preserve precision and must not silently introduce floating-point monetary representations.

### Customer, identity, and authorization

- `internal/customer/` — customer model and lifecycle validation.
- `internal/identity/` — identity assertion/provider domain checks.
- `internal/authorization/` — role and permission decision boundary.

The repository identifies country-specific provider names in its identity domain model. Naming a provider is not the same as integrating it: cryptographic signature verification, trust-chain management, provider API connectivity, and production identity onboarding require separate implementation and evidence.

### Payments and transaction lifecycle

- `internal/payment/` — payment domain model and status validation.
- `internal/transaction/` — transaction domain representation and validation.
- `internal/settlement/` — settlement domain model and lifecycle rules.

The domain model is a foundation for controlled financial state changes. A model or state transition test does not establish that a payment has been sent to a bank, cleared, settled over a live rail, or moved real funds.

### Double-entry ledger and journal model

- `internal/domain/journal_entry.go` — journal-entry domain model.
- `internal/ledger/service.go` — ledger service boundary.
- `internal/ledger/audit.go` — ledger audit-related behavior.
- `internal/ledger/idempotency.go` — ledger idempotency behavior.
- `internal/ledger/reconciliation.go` — ledger reconciliation behavior.
- `internal/ledger/statement.go` — statement-related functionality.
- `internal/ledger/summary.go` — ledger summary functionality.
- `migrations/postgres/001_init_ledger.sql` — initial PostgreSQL ledger schema migration.

The ledger area has dedicated Go test files alongside its implementation files. Review the code and tests for the exact invariants and supported operations. The existence of an initial migration does not, by itself, mean that a production database has been provisioned or that every service uses it.

### Idempotency and outbox

- `internal/idempotency/` — idempotency store abstraction and tests.
- `internal/ledger/idempotency.go` — ledger-specific idempotency behavior and tests.
- `internal/outbox/` — outbox store abstraction and tests.

These components establish important design boundaries for duplicate handling and reliable event-processing patterns. A deployed message broker, durable production delivery guarantee, and end-to-end outbox relay should only be claimed when their implementation and operational evidence are present.

### FX conversion

- `internal/fx/converter.go`
- `internal/fx/converter_test.go`

The FX package is a separate financial domain area. Rate sourcing, quote freshness, provider connectivity, settlement of converted funds, and production FX execution remain distinct concerns and must not be inferred from a converter package alone.

### Reconciliation and bank connector boundary

- `internal/reconciliation/` — reconciliation domain implementation and tests.
- `internal/bankconnector/` — bank connector boundary and tests.
- `internal/ledger/reconciliation.go` — ledger-side reconciliation component.

The connector package provides a place to isolate provider-specific behavior. No live bank connection, credential exchange, production account feed, or external clearing integration is claimed by this README.

## Security, risk, and control foundations

Security-related source packages are kept visible as first-class engineering areas:

| Area | Location | Scope |
|---|---|---|
| Authorization | `internal/authorization/` | Role/permission checks |
| Identity | `internal/identity/` | Identity assertion domain checks |
| Risk | `internal/risk/` | Risk policy model and tests |
| Compliance | `internal/compliance/` | Compliance screening domain and tests |
| Audit | `internal/audit/` | Audit trail behavior and tests |
| Ledger audit | `internal/ledger/audit.go` | Ledger-related audit behavior |
| Supply-chain and threat documentation | `docs/security/`, `security/` | Security engineering documentation and supporting areas |

Security is not a badge or a single scanner. The repository's current automation includes `govulncheck`; the workflow configuration is described in [CI pipeline](#verification-and-ci). A configured scan is not a certification, and a successful scan is not proof that an application is free of vulnerabilities.

### Security boundaries that remain explicit

- Provider names do not establish trusted identity-provider integrations.
- Authorization domain checks do not replace a complete production authentication and authorization deployment.
- Compliance screening code does not establish regulatory approval or complete sanctions/AML coverage.
- Audit structures do not automatically provide tamper-proof, independently retained audit storage.
- A Docker non-root baseline does not replace runtime hardening, image provenance, secrets management, or production security review.

## Infrastructure and observability

### Run the local PostgreSQL-backed demo\n\nWith Docker Compose v2 installed:\n\n```bash\ndocker compose up --build\n```\n\nThe API listens on `http://localhost:8080`; PostgreSQL is exposed on port `5432`. Both workers wait for PostgreSQL health. Check with `curl -i http://localhost:8080/healthz` and `curl -i http://localhost:8080/readyz`. Stop with `docker compose down`; use `docker compose down -v` only when intentionally deleting local database data. Compose credentials are development-only.\n\n### Container and deployment foundations

| Area | Repository location | Current evidence |
|---|---|---|
| Docker build | `Dockerfile` | Multi-stage Go container build |
| Docker runtime entrypoint | `infrastructure/docker/entrypoint.sh` | Runtime command entrypoint |
| Docker notes | `infrastructure/docker/README.md` | Container documentation |
| Helm area | `infrastructure/helm/` | Directory-level documentation |
| Kubernetes area | `infrastructure/kubernetes/` | Directory-level documentation |
| Terraform area | `infrastructure/terraform/` | Environment and module structure |

The Docker baseline documented in the repository uses an Alpine runtime and a non-root UID/GID of `65532:65532`, with a health check against the API health endpoint. Kubernetes, Helm, and Terraform directory presence should not be mistaken for a fully deployed cluster or provisioned cloud environment.

### Observability

- `pkg/observability/` — shared observability package and tests.
- `observability/alerting/` — alerting documentation.
- `observability/dashboards/` — dashboard documentation.
- `observability/grafana/` — Grafana documentation.
- `observability/prometheus/` — Prometheus documentation.

These paths document the observability work area. Do not infer that a production Prometheus server, Grafana deployment, dashboards, alert routes, or telemetry backend is running unless deployment configuration and runtime evidence confirm it.

### Operations and recovery

Operational documentation and runbook entry points:

- `runbooks/README.md`
- `docs/operations/worker-and-api-operations.md`
- `docs/operations/reliability-and-testing-baseline.md`
- `docs/operations/migrations-and-schema-discipline.md`
- `docs/operations/verification-and-release-checklist.md`
- `docs/operations/honest-verification-and-no-placeholder-policy.md`

Operational procedures should be treated as guidance until they have been exercised and their results recorded. A documented recovery approach is not evidence of a completed disaster-recovery exercise.

## API contract

The OpenAPI contract is maintained at [`api/openapi.yaml`](api/openapi.yaml).

| Method | Path | Documented purpose |
|---|---|---|
| `GET` | `/healthz` | Process liveness |\n| `GET` | `/readyz` | PostgreSQL readiness (204/503) |\n| `POST` | `/v1/accounts` | Create PostgreSQL account |\n| `GET` | `/v1/accounts/{id}` | Read PostgreSQL account |\n| `POST` | `/v1/payments` | Transfer funds; requires `Idempotency-Key` |

Example response:

```json
{
  "service": "banking-api",
  "status": "ok"
}
```

Account and payment routes are implemented in `cmd/banking-api/main.go`; payment writes are persisted transactionally by `internal/paymentflow`. Identical requests with the same idempotency key replay the stored response. This does not imply live bank-rail connectivity.

## Verification and CI

### Local verification

**Requirements:** Go `1.26.12`, Git, and optionally Docker for container builds.

Clone the repository:

```bash
git clone https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure.git
cd Nordic-financial-infrastructure
```

Run the complete local verification target:

```bash
make verify
```

The Makefile verification sequence runs:

1. Go formatting check using `gofmt`.
2. Static analysis using `go vet ./...`.
3. Race-enabled tests using `go test -race -count=1 ./...`.
4. Package build using `go build ./...`.

Individual targets:

| Command | Purpose |
|---|---|
| `make fmt` | Format Go source |
| `make vet` | Run Go static analysis |
| `make test` | Run tests without cache |
| `make race` | Run tests with race detection |
| `make build` | Build Go packages |
| `make verify` | Run formatting, vet, race tests, and build |

### GitHub Actions workflow

Workflow: [`.github/workflows/pipeline.yml`](.github/workflows/pipeline.yml)

The workflow defines three jobs:

| Job | Configured checks and actions |
|---|---|
| **Verify** | Go setup, formatting check, `go vet`, race-enabled tests, and build |
| **Security and Infra** | `govulncheck` and conditional Terraform formatting validation |
| **Container Build and Publish** | Docker Buildx build and GHCR publishing on eligible non-pull-request events |

The workflow is configured for pushes to `main`, version tags matching `v*`, pull requests targeting `main`, and manual dispatch. Job permissions are explicitly declared in the workflow.

**Verification integrity:** a workflow file proves that automation is configured; it does not prove a successful run. For current pass/fail status, inspect the live [GitHub Actions runs](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions). Do not treat a configured check as a passing check until GitHub reports a successful run.

## Architecture decision records

The repository contains ADRs **0001–0015**. They preserve the reasoning behind the project's architecture and engineering constraints.

| ADR | Decision area |
|---|---|
| [0001](adr/0001-double-entry-ledger-and-outbox.md) | Double-entry ledger and outbox |
| [0002](adr/0002-multi-currency-and-clearing-rails.md) | Multi-currency and clearing-rail boundaries |
| [0003](adr/0003-idempotency-risk-compliance-and-auditability.md) | Idempotency, risk, compliance, and auditability |
| [0004](adr/0004-deterministic-verification-and-observability.md) | Deterministic verification and observability |
| [0005](adr/0005-infrastructure-isolation-and-environment-boundaries.md) | Infrastructure isolation and environment boundaries |
| [0006](adr/0006-currency-conversion-and-fx-auditing.md) | Currency conversion and FX auditing |
| [0007](adr/0007-reliability-targets-backup-and-recovery.md) | Reliability targets, backup, and recovery |
| [0008](adr/0008-layered-testing-and-contract-boundaries.md) | Layered testing and contract boundaries |
| [0009](adr/0009-jurisdiction-and-compliance-boundaries.md) | Jurisdiction and compliance boundaries |
| [0010](adr/0010-worker-execution-cadence-and-backpressure.md) | Worker execution cadence and backpressure |
| [0011](adr/0011-database-schema-evolution-and-migration-discipline.md) | Database schema evolution and migration discipline |
| [0012](adr/0012-api-contract-and-error-semantics.md) | API contract and error semantics |
| [0013](adr/0013-bank-connector-isolation-and-reconciliation.md) | Bank connector isolation and reconciliation |
| [0014](adr/0014-observability-and-structured-audit-telemetry.md) | Observability and structured audit telemetry |
| [0015](adr/0015-deterministic-verification-and-release-readiness.md) | Deterministic verification and release readiness |

See [ADR conventions](adr/README.md). An accepted architectural decision records intent; it does not prove implementation completeness. The implementation and tests remain the source of truth.

## Documentation map

Use this map to navigate the engineering documentation without searching through the entire repository.

| Documentation area | Path |
|---|---|
| Architecture overview | [`docs/architecture/system-overview.md`](docs/architecture/system-overview.md) |
| Deployment and infrastructure baseline | [`docs/architecture/deployment-and-infrastructure-baseline.md`](docs/architecture/deployment-and-infrastructure-baseline.md) |
| Account, customer, and API contracts | [`docs/architecture/account-customer-and-api-contracts.md`](docs/architecture/account-customer-and-api-contracts.md) |
| Double-entry and outbox | [`docs/financial-model/double-entry-and-outbox.md`](docs/financial-model/double-entry-and-outbox.md) |
| Idempotency, FX, and state integrity | [`docs/financial-model/idempotency-fx-and-state-integrity.md`](docs/financial-model/idempotency-fx-and-state-integrity.md) |
| Payments, settlement, and reconciliation | [`docs/financial-model/payments-settlement-and-reconciliation.md`](docs/financial-model/payments-settlement-and-reconciliation.md) |
| Country coverage | [`docs/country-coverage/nordic-and-swiss-scope.md`](docs/country-coverage/nordic-and-swiss-scope.md) |
| Compliance and audit controls | [`docs/compliance/audit-and-controls.md`](docs/compliance/audit-and-controls.md) |
| Threat and supply-chain baseline | [`docs/security/threat-and-supply-chain-baseline.md`](docs/security/threat-and-supply-chain-baseline.md) |
| Operations documentation index | [`docs/operations/documentation-index.md`](docs/operations/documentation-index.md) |
| Repository structure guide | [`docs/operations/repository-structure-guide.md`](docs/operations/repository-structure-guide.md) |
| Reliability and testing baseline | [`docs/operations/reliability-and-testing-baseline.md`](docs/operations/reliability-and-testing-baseline.md) |
| Worker and API operations | [`docs/operations/worker-and-api-operations.md`](docs/operations/worker-and-api-operations.md) |
| Migration and schema discipline | [`docs/operations/migrations-and-schema-discipline.md`](docs/operations/migrations-and-schema-discipline.md) |
| Verification and release checklist | [`docs/operations/verification-and-release-checklist.md`](docs/operations/verification-and-release-checklist.md) |
| Runbook index | [`runbooks/README.md`](runbooks/README.md) |

## Repository structure

```text
.
├── .github/
│   └── workflows/
│       └── pipeline.yml
├── adr/                         # ADR 0001–0015 and ADR conventions
├── api/
│   └── openapi.yaml
├── assets/
│   └── nfi-banner.svg
├── cmd/
│   ├── banking-api/
│   ├── ledger-worker/
│   └── reconciliation-worker/
├── docs/
│   ├── adr/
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
│   ├── audit/
│   ├── authorization/
│   ├── bankconnector/
│   ├── compliance/
│   ├── country/
│   ├── currency/
│   ├── customer/
│   ├── domain/
│   ├── fx/
│   ├── idempotency/
│   ├── identity/
│   ├── ledger/
│   ├── outbox/
│   ├── payment/
│   ├── reconciliation/
│   ├── risk/
│   ├── settlement/
│   └── transaction/
├── migrations/
│   └── postgres/
├── observability/
│   ├── alerting/
│   ├── dashboards/
│   ├── grafana/
│   └── prometheus/
├── pkg/
│   ├── account/
│   ├── clock/
│   ├── errors/
│   ├── money/
│   └── observability/
├── runbooks/
├── security/
├── testing/
├── Dockerfile
├── LICENSE
├── Makefile
└── go.mod
```

The tree above highlights the main engineering areas. Consult the repository itself for the complete file-level inventory, including tests and supporting documentation.

## Engineering roadmap

The next steps are intentionally separated from the implemented package inventory. They should be considered complete only when source, tests, integration evidence, and operational proof exist.

| Area | Further engineering work |
|---|---|
| Persistence | Connect domain services to PostgreSQL with transaction-safe repositories and migration execution |
| Ledger integrity | Verify balanced journal invariants, posting atomicity, and account-balance derivation |
| Application workflows | Connect API, customer, account, payment, ledger, and settlement services end-to-end |
| Idempotency | Verify durable duplicate-request behavior across process restarts and concurrent requests |
| Outbox delivery | Implement and verify relay, retries, ordering policy, and failure recovery |
| Bank connectivity | Add provider-specific adapters, authentication, contract tests, and sandbox evidence |
| Identity | Implement cryptographic assertion verification and documented provider trust configuration |
| Risk and compliance | Define jurisdiction-specific control coverage, data sources, escalation, and audit evidence |
| FX | Define rate-provider interfaces, freshness, precision, rounding, and audit requirements |
| Reconciliation | Connect persisted internal records to provider statements or feeds and discrepancy workflows |
| Observability | Wire telemetry, dashboards, alerts, and operational service-level indicators |
| Infrastructure | Validate Terraform, Kubernetes, and Helm configuration through reproducible plans and deployment tests |
| Security | Expand threat modelling, dependency controls, secrets handling, supply-chain evidence, and security testing |
| Reliability | Exercise backup/restore, failure recovery, load behavior, and operational runbooks |
| Release engineering | Establish versioned releases, artifact provenance, and repeatable release verification |

## Current implementation status

**Stage: engineering foundation with expanding financial domain components.**

The repository contains Go application entry points, domain packages and tests across financial and control areas, shared packages, an initial PostgreSQL migration, an OpenAPI health contract, Docker and infrastructure areas, GitHub Actions automation, ADRs, and supporting engineering documentation.

The most important remaining distinction is between **implemented domain components** and a **fully integrated financial platform**. Production readiness would require completed persistence and service orchestration, verified external integrations, security and operational controls, deployment evidence, independent review, and jurisdiction-specific legal and regulatory assessment.

## Scope, compliance, and responsible use

This project is not a licensed financial institution, bank, payment service provider, or production banking platform. It does not provide live bank access, execute real payments, hold customer funds, or claim regulatory approval or compliance in Sweden, Denmark, Finland, or Switzerland.

References to financial controls, identity providers, compliance, clearing, or banking infrastructure describe engineering domains and design boundaries. They must not be interpreted as certification, legal advice, an active regulated service, or a statement that external providers have approved an integration.

Any real-world deployment would require suitable banking and infrastructure partners, jurisdiction-specific legal and regulatory review, security assessment, operational controls, and independent assurance.

---

<div align="center">

**Built incrementally. Documented deliberately. Verified with evidence.**

Sweden 🇸🇪 · Denmark 🇩🇰 · Finland 🇫🇮 · Switzerland 🇨🇭

[Repository](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure) · [Actions](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions) · [Issues](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/issues)

</div>
