<!-- Project banner -->
<p align="center">
  <img
    src="https://capsule-render.vercel.app/api?type=rect&height=220&color=0:0b132b,45:164e63,100:0f766e&text=NORDIC%20FINANCIAL%20INFRASTRUCTURE&fontColor=ffffff&fontSize=31&fontAlignY=43&desc=GO%20%7C%20FINANCIAL%20SYSTEMS%20%7C%20LEDGER%20%7C%20RECONCILIATION&descAlignY=68&descSize=13"
    alt="Nordic Financial Infrastructure banner"
    width="100%"
  />
</p>

<p align="center">
  <strong>A Go-based engineering foundation for reliable, auditable financial systems.</strong>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions/workflows/verify.yml">
    <img src="https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions/workflows/verify.yml/badge.svg?branch=main" alt="Verify workflow">
  </a>
  <img src="https://img.shields.io/badge/Go-1.26.4-00ADD8?logo=go&logoColor=white" alt="Go 1.26.4">
  <img src="https://img.shields.io/badge/Dependencies-Standard%20Library-2E7D32" alt="Standard library">
  <img src="https://img.shields.io/badge/Stage-Active%20Development-2563EB" alt="Active development">
</p>

<p align="center">
  <a href="#overview">Overview</a> ·
  <a href="#implemented-foundations">Implemented foundations</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="#verification">Verification</a> ·
  <a href="#roadmap">Roadmap</a>
</p>

---

## Overview

**Nordic Financial Infrastructure** is a modular Go project exploring the core engineering building blocks behind dependable financial software.

The current codebase focuses on financial domain primitives and independently testable packages: money representation, currency and country validation, journal entries, ledger operations, transaction and payment models, settlement, foreign-exchange conversion, reconciliation, audit trails, authorization, compliance screening, idempotency, and an outbox store.

The project is being developed incrementally. Package-level implementations and automated checks are documented separately from future service deployments and integrations.

### Project principles

- **Correctness first:** represent monetary values in integer minor units and validate domain inputs.
- **Traceability:** make audit and reconciliation concerns explicit in the domain.
- **Safe retries:** explore idempotency and outbox patterns for dependable processing.
- **Testable design:** keep domain packages small and exercise them with Go tests.
- **Honest delivery:** distinguish code that exists today from planned architecture.

## Implemented foundations

The following areas have source files in the repository today:

| Area | Current code evidence |
|---|---|
| Money primitives | `pkg/money` — monetary value handling and tests |
| Account primitives | `pkg/account` — account model and tests |
| Currency validation | `internal/currency` — parsing and supported-code validation |
| Country model | `internal/country` — country primitives and tests |
| Journal domain | `internal/domain` — journal-entry model and tests |
| Ledger | `internal/ledger` — service, audit, statements, summaries, idempotency and reconciliation helpers |
| Transactions | `internal/transaction` — transaction model and tests |
| Payments | `internal/payment` — payment domain logic and tests |
| Settlement | `internal/settlement` — settlement logic and tests |
| FX | `internal/fx` — currency conversion primitives and tests |
| Reconciliation | `internal/reconciliation` — internal/external entry matching and mismatch reporting |
| Identity and access | `internal/identity`, `internal/authorization` |
| Risk and compliance | `internal/risk`, `internal/compliance` |
| Audit trail | `internal/audit` — audit-trail primitives and tests |
| Idempotency and messaging | `internal/idempotency`, `internal/outbox` |
| Shared clock | `pkg/clock` — clock abstraction and tests |
| Continuous verification | `.github/workflows/verify.yml` and root `Makefile` |

> These are code-level foundations, not a claim that a complete banking product, live banking integration, or production deployment is available.

## Architecture

### Current codebase map

This diagram groups packages that currently have source code. It is a package map, not a claim that every domain is already connected into a running application.

```mermaid
flowchart TB
    subgraph Shared["Shared primitives"]
        MONEY["pkg/money"]
        ACCOUNT["pkg/account"]
        CLOCK["pkg/clock"]
    end

    subgraph Core["Financial domain foundations"]
        CURRENCY["Currency"]
        COUNTRY["Country"]
        JOURNAL["Journal entry"]
        LEDGER["Ledger service"]
        TX["Transactions"]
        PAYMENT["Payments"]
        SETTLEMENT["Settlement"]
        FX["FX conversion"]
        RECON["Reconciliation"]
    end

    subgraph Controls["Trust, control and delivery"]
        IDENTITY["Identity"]
        AUTH["Authorization"]
        RISK["Risk policy"]
        COMPLIANCE["Compliance screening"]
        AUDIT["Audit trail"]
        IDEMP["Idempotency"]
        OUTBOX["Outbox"]
        CI["GitHub Actions verification"]
    end

    MONEY --> JOURNAL
    ACCOUNT --> LEDGER
    CURRENCY --> FX
    COUNTRY --> CURRENCY
    JOURNAL --> LEDGER
    TX --> PAYMENT
    PAYMENT --> SETTLEMENT
    LEDGER --> RECON
    LEDGER --> AUDIT
    IDENTITY --> AUTH
    RISK --> COMPLIANCE
    IDEMP --> OUTBOX
    CI -. verifies .-> Shared
    CI -. verifies .-> Core
    CI -. verifies .-> Controls
```

### Repository layout — files currently present

```text
.
├── .github/
│   └── workflows/
│       └── verify.yml
├── internal/
│   ├── audit/
│   │   ├── trail.go
│   │   └── trail_test.go
│   ├── authorization/
│   │   ├── authorization.go
│   │   └── authorization_test.go
│   ├── compliance/
│   │   ├── screen.go
│   │   └── screen_test.go
│   ├── country/
│   │   ├── country.go
│   │   └── country_test.go
│   ├── currency/
│   │   ├── currency.go
│   │   └── currency_test.go
│   ├── customer/
│   │   ├── customer.go
│   │   └── customer_test.go
│   ├── domain/
│   │   ├── journal_entry.go
│   │   └── journal_entry_test.go
│   ├── fx/
│   │   ├── converter.go
│   │   └── converter_test.go
│   ├── identity/
│   │   └── identity.go
│   ├── idempotency/
│   │   ├── store.go
│   │   └── store_test.go
│   ├── ledger/
│   │   ├── audit.go
│   │   ├── audit_test.go
│   │   ├── idempotency.go
│   │   ├── idempotency_test.go
│   │   ├── reconciliation.go
│   │   ├── reconciliation_test.go
│   │   ├── service.go
│   │   ├── service_test.go
│   │   ├── statement.go
│   │   ├── statement_test.go
│   │   ├── summary.go
│   │   └── summary_test.go
│   ├── outbox/
│   │   ├── store.go
│   │   └── store_test.go
│   ├── payment/
│   │   ├── payment.go
│   │   └── payment_test.go
│   ├── reconciliation/
│   │   └── reconcile.go
│   ├── risk/
│   │   ├── policy.go
│   │   └── policy_test.go
│   ├── settlement/
│   │   ├── settlement.go
│   │   └── settlement_test.go
│   └── transaction/
│       ├── transaction.go
│       └── transaction_test.go
├── pkg/
│   ├── account/
│   │   ├── account.go
│   │   └── account_test.go
│   ├── clock/
│   │   ├── clock.go
│   │   └── clock_test.go
│   └── money/
│       ├── money.go
│       └── money_test.go
├── Makefile
├── go.mod
└── README.md
```

## Currency and country scope

The currency package currently accepts these codes:

| Code | Currency |
|---|---|
| SEK | Swedish krona |
| DKK | Danish krone |
| EUR | Euro |
| CHF | Swiss franc |

Currency parsing trims surrounding whitespace and normalizes letter case before validating the code. **NOK is not currently enabled** in `internal/currency`; it should only be listed as supported after implementation and tests are added.

Country coverage and currency support are separate concepts. The presence of a country package does not imply live payment-rail connectivity or regulatory coverage.

## Engineering and verification

The repository uses Go **1.26.4** and currently declares no third-party Go module dependencies.

### Local commands

```bash
# Format Go source
make fmt

# Static analysis
make vet

# Run tests
make test

# Run race-enabled tests
make race

# Build all packages
make build

# Run the complete local verification sequence
make verify
```

The `verify` target and GitHub Actions workflow check:

1. Go formatting (`gofmt`)
2. Static analysis (`go vet ./...`)
3. Race-enabled tests (`go test -race -count=1 ./...`)
4. Package build (`go build ./...`)

### Latest recorded CI evidence

The GitHub Actions **Verify** workflow completed successfully for the repository's current recorded `main` commit at the time this README was prepared.

- Workflow: [Verify](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions/workflows/verify.yml)
- Commit: [`c829455` — Add reconciliation core](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/commit/c829455ad564c19263d6f9d1d41504bf33350ad3)
- Run: [GitHub Actions run #58](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/actions/runs/47892457170)
- Result: **success** — formatting, vet, race tests and build steps passed in that run.

CI status is time-dependent; the workflow badge above reflects the latest status reported by GitHub.

## Integration testing strategy

Integration tests are intended to verify component interactions and persistence behavior across the financial infrastructure. They will be introduced alongside the corresponding API, database and worker implementations.

### Coverage areas

- **API and domain flows:** exercise account, payment, settlement and reconciliation workflows across internal packages.
- **Database and migrations:** verify PostgreSQL schema behavior, constraints and idempotency against versioned migrations.
- **Background workers:** test ledger and reconciliation worker cycles, outbox delivery and graceful shutdown.

### Test design practices

- Keep integration tests isolated from one another and safe to run repeatedly.
- Make test data, dependencies and execution order deterministic in both CI and local runs.
- Verify observable outcomes and persistence state rather than relying only on implementation details.
- Keep external services out of the default test path; use controlled test dependencies where required.

> These are integration-testing guidelines. They do not indicate that PostgreSQL persistence, production workers or end-to-end integration suites are already implemented.

## Planned architecture

The following components are part of the intended direction. They are **planned**, not represented as completed services or deployment assets yet:

- Service entrypoints: `cmd/banking-api`, `cmd/ledger-worker`, `cmd/reconciliation-worker`
- Layered ledger boundaries: domain, application, infrastructure and ports
- Bank connectors and external payment-rail adapters
- PostgreSQL migrations and persistence adapters
- OpenAPI contracts and API versioning
- Terraform modules and environment configuration
- Docker, Kubernetes and Helm deployment definitions
- Security threat models, policy-as-code, SBOM and supply-chain attestations
- Prometheus, Grafana, alerting and operational dashboards
- Chaos testing, backup, recovery and SLO definitions
- Integration, contract, property-based and performance test suites
- Architecture decision records and operational documentation

## Development roadmap

| Stage | Focus | Status |
|---|---|---|
| 1 | Go module, shared primitives and domain foundations | In progress |
| 2 | Ledger invariants, accounting flows and reconciliation coverage | In progress |
| 3 | Persistence ports, PostgreSQL adapters and migrations | Planned |
| 4 | Banking API and background workers | Planned |
| 5 | Security controls, observability and deployment automation | Planned |
| 6 | Integration, reliability and performance validation | Planned |

## Scope and responsible-use boundary

This repository is an engineering project and learning implementation. It is **not** a licensed bank, payment institution, production banking platform, or a connection to live banking rails. No customer funds are handled. Regulatory, security, operational and country-specific requirements would need independent professional review before any real-world financial use.

---

<p align="center">
  <strong>Built incrementally. Verified continuously. Designed for financial correctness.</strong>
</p>
