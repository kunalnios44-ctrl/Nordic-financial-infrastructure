<div align="center">
  <img src="assets/nfi-banner.svg" alt="Nordic Financial Infrastructure — Sweden, Denmark, Finland and Switzerland" width="100%">
</div>

<div align="center">

# Nordic Financial Infrastructure

**Multi-country · Multi-currency financial systems engineering**

[![Go](https://img.shields.io/badge/Go-1.26.11-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Multi--stage-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/)
[![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-CI-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)](https://github.com/features/actions)
[![OpenAPI](https://img.shields.io/badge/OpenAPI-3.0.3-6BA539?style=for-the-badge&logo=openapiinitiative&logoColor=white)](https://www.openapis.org/)
[![Status](https://img.shields.io/badge/Project-Foundation-orange?style=for-the-badge)](#project-status)

**Sweden 🇸🇪 · Denmark 🇩🇰 · Finland 🇫🇮 · Switzerland 🇨🇭**

[Architecture](#architecture) · [Implemented domains](#implemented-domain-foundations) · [Run locally](#run-locally) · [Roadmap](#engineering-roadmap)

</div>

---

## Project overview

Nordic Financial Infrastructure is a Go-based engineering project building the foundations for multi-country, multi-currency financial systems.

The initial country and currency model covers Sweden (SEK), Denmark (DKK), Finland (EUR), and Switzerland (CHF). The codebase focuses on explicit domain rules, integer-based monetary amounts, controlled state transitions, authorization boundaries, service lifecycle behavior, and repeatable verification.

This repository is being built incrementally from a clean foundation. It is **not** a production banking platform: it does not currently connect to live banks, execute real payments, hold customer funds, or establish regulatory compliance.

## Countries and currencies

| Country | Country code | Currency | Currency code |
|---|---:|---|---:|
| Sweden 🇸🇪 | `SE` | Swedish krona | `SEK` |
| Denmark 🇩🇰 | `DK` | Danish krone | `DKK` |
| Finland 🇫🇮 | `FI` | Euro | `EUR` |
| Switzerland 🇨🇭 | `CH` | Swiss franc | `CHF` |

The current Go packages recognize these four country/currency mappings. This is domain-level support only; it does not mean that local payment rails, banks, identity providers, or jurisdiction-specific controls are integrated.

## Architecture

The repository currently has three executable processes. Only the banking API exposes an HTTP endpoint today; the two workers are lifecycle-aware periodic-loop scaffolds. Domain packages are independently implemented and tested foundations, not yet wired into an end-to-end banking workflow.

```mermaid
flowchart TB
    CLIENT["HTTP Client"]

    subgraph RUNTIME["Executable processes"]
        API["banking-api"]
        LEDGER["ledger-worker"]
        RECON["reconciliation-worker"]
    end

    CLIENT -->|"GET /healthz"| API
    API --> HEALTH["JSON liveness response"]

    LEDGER -->|"Periodic UTC tick"| LLOOP["Worker callback hook"]
    RECON -->|"Periodic UTC tick"| RLOOP["Reconciliation callback hook"]

    subgraph DOMAIN["Standalone domain packages"]
        COUNTRY["Country + Currency"]
        CUSTOMER["Customer lifecycle"]
        IDENTITY["Identity assertion checks"]
        AUTH["Role-based authorization"]
        PAYMENT["Payment state model"]
        SETTLEMENT["Settlement state model"]
    end

    DOMAIN -. "Not yet connected to service workflows" .-> RUNTIME

    NEXT["Next engineering layer: persistence, ledger posting, APIs, event processing and bank adapters"]
    DOMAIN -. "Planned" .-> NEXT
```

### Runtime processes

| Process | Current verified behavior |
|---|---|
| `banking-api` | HTTP server with `GET /healthz`, JSON response, configurable listen address, read-header timeout, signal-aware shutdown, and bounded graceful shutdown |
| `ledger-worker` | Configurable periodic loop; invokes a timestamp callback and exits cleanly on context cancellation |
| `reconciliation-worker` | Configurable periodic loop; invokes a timestamp callback and exits cleanly on context cancellation |

The worker processes currently log periodic ticks/cycles. They do **not** yet post ledger entries, reconcile stored transactions, consume a queue, or persist financial records.

## Implemented domain foundations

These are the capabilities present in the current Go source packages. They are domain models and validation logic, not complete banking workflows.

### Country and currency — `internal/country`, `internal/currency`

- Normalizes country and currency codes.
- Maps `SE → SEK`, `DK → DKK`, `FI → EUR`, and `CH → CHF`.
- Rejects unsupported country and currency codes.

### Customer — `internal/customer`

- Defines customer ID, name, email, country, and lifecycle status.
- Validates required fields and basic email shape.
- Normalizes email and country values.
- Models `PENDING`, `VERIFIED`, and `SUSPENDED` states.
- Prevents a suspended customer from being verified.

### Identity — `internal/identity`

- Recognizes provider identifiers `BANKID_SE`, `MITID_DK`, `FTN_FI`, and `SWISSID_CH`.
- Validates subject presence, provider identifier, assertion validity window, not-yet-valid state, and expiry against a supplied time.

**Security boundary:** this package performs domain-level assertion checks. It does not cryptographically verify provider signatures or connect to BankID, MitID, Finnish Trust Network, or SwissID.

### Authorization — `internal/authorization`

- Defines `SYSTEM`, `OPERATOR`, and `AUDITOR` roles.
- Defines explicit permissions for account reads, ledger writes, payment approval, and audit reads.
- Rejects missing subjects, unknown roles, and forbidden actions.

### Payment — `internal/payment`

- Models payment ID, transaction reference, amount in minor units, currency, creation time, and status.
- Validates required identifiers and positive amounts.
- Models `INITIATED`, `SETTLED`, and `REJECTED` states.
- Prevents a finalized payment from being finalized again.

### Settlement — `internal/settlement`

- Models settlement ID, payment reference, amount in minor units, currency, timestamps, and status.
- Validates required identifiers and positive amounts.
- Models `PENDING`, `SETTLED`, and `CANCELLED` states.
- Records settlement time and prevents repeated finalization.

## API contract

The OpenAPI document is at [`api/openapi.yaml`](api/openapi.yaml) and currently describes one endpoint:

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/healthz` | Banking API liveness response |

Example response:

```json
{
  "service": "banking-api",
  "status": "ok"
}
```

Payment, account, customer, ledger, and settlement HTTP endpoints are not implemented yet.

## Engineering and security foundations

- **Money representation:** payment and settlement amounts use integer minor units, not floating-point fields.
- **Explicit state changes:** payment and settlement transitions reject repeated finalization.
- **Authorization checks:** role-to-permission decisions are explicit and deny unsupported actions.
- **Process lifecycle:** services respond to termination signals; the API uses bounded graceful shutdown.
- **HTTP baseline:** the API configures a read-header timeout.
- **Container baseline:** multi-stage Go build, Alpine runtime, non-root UID/GID `65532:65532`, and a health check against `/healthz`.
- **Build hygiene:** Go binaries are built with `-trimpath` and linker symbol/debug stripping flags.
- **Security analysis:** the CI workflow configures `govulncheck`.
- **Concurrency checks:** the verification workflow runs Go tests with the race detector.

These are foundational controls. They do not amount to a security certification, production threat model, or regulatory approval.

## Technology currently present

| Technology | Verified role in this repository |
|---|---|
| Go 1.26.11 | Application, workers, and domain packages |
| Go standard library | HTTP, JSON, contexts, signals, and time |
| Docker | Multi-stage container build |
| Alpine Linux 3.22 | Container runtime image |
| GitHub Actions | Verification, vulnerability scan, and container workflow |
| OpenAPI 3.0.3 | Initial API contract |
| Make | Local development and verification targets |
| govulncheck | Go vulnerability analysis configured in CI |
| Terraform setup action | CI formatting step is conditional; no Terraform configuration is claimed here |

The current `go.mod` declares the Go module and toolchain version, with no third-party Go module dependencies.

## Repository layout

```text
.
├── .github/
│   └── workflows/
│       └── pipeline.yml
├── adr/
│   └── README.md
├── api/
│   └── openapi.yaml
├── assets/
│   └── nfi-banner.svg
├── cmd/
│   ├── banking-api/
│   ├── ledger-worker/
│   └── reconciliation-worker/
├── infrastructure/
│   └── docker/
│       └── entrypoint.sh
├── internal/
│   ├── authorization/
│   ├── country/
│   ├── currency/
│   ├── customer/
│   ├── identity/
│   ├── payment/
│   └── settlement/
├── Dockerfile
├── Makefile
└── go.mod
```

## Run locally

### Requirements

- Go **1.26.11**
- Git
- Docker (optional, for container builds)

### Clone and verify

```bash
git clone https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure.git
cd Nordic-financial-infrastructure
make verify
```

The `make verify` target runs:

1. Go formatting check.
2. `go vet ./...`.
3. `go test -race -count=1 ./...`.
4. `go build ./...`.

Other Make targets:

| Command | Action |
|---|---|
| `make fmt` | Format Go source |
| `make vet` | Run static analysis |
| `make test` | Run tests without cache |
| `make race` | Run tests with race detection |
| `make build` | Build all Go packages |
| `make verify` | Run the complete local verification sequence |

### Start the banking API

```bash
go run ./cmd/banking-api
```

The default address is `http://localhost:8080`.

In another terminal:

```bash
curl http://localhost:8080/healthz
```

To change the listen address:

```bash
BANKING_API_ADDR=:9090 go run ./cmd/banking-api
```

### Start the worker scaffolds

```bash
go run ./cmd/ledger-worker
```

Optional interval:

```bash
LEDGER_WORKER_INTERVAL=5s go run ./cmd/ledger-worker
```

Start the reconciliation worker:

```bash
go run ./cmd/reconciliation-worker
```

Optional interval:

```bash
RECONCILIATION_WORKER_INTERVAL=10s go run ./cmd/reconciliation-worker
```

### Build and run the container

```bash
docker build -t nordic-financial-infrastructure:local .
docker run --rm -p 8080:8080 nordic-financial-infrastructure:local
```

The image entrypoint accepts `banking-api`, `ledger-worker`, or `reconciliation-worker` as its command. The API container health check targets `/healthz`.

## CI pipeline

Workflow: [`.github/workflows/pipeline.yml`](.github/workflows/pipeline.yml)

The workflow defines three jobs:

1. **Verify** — checks formatting, runs `go vet`, race-enabled tests, and builds all packages.
2. **Security and Infra** — runs `govulncheck` and configures a conditional Terraform formatting check when Terraform files are present.
3. **Container Build and Publish** — builds the Docker image and is configured to publish to GHCR on eligible non-pull-request events.

A workflow definition is not proof of a successful run. Check the repository's Actions tab for the actual status of each run.

## Architecture decision records

Architectural decision guidelines live in [`adr/README.md`](adr/README.md). ADRs are intended to record context, decisions, alternatives, consequences, and implementation references.

An accepted ADR documents a decision; it does not prove the implementation exists. Link code and tests as each decision is implemented.

## Engineering roadmap

The following items are **planned**, not represented as completed capabilities:

| Area | Next engineering objective |
|---|---|
| Persistence | Design database schema, migrations, and transaction boundaries |
| Ledger | Implement double-entry posting and accounting invariants |
| Accounts | Define account lifecycle and balance rules |
| Payments | Connect payment domain state to API and application services |
| Idempotency | Prevent duplicate request execution |
| Outbox and events | Add reliable event publication and consumption |
| Settlement | Implement persisted settlement processing |
| Reconciliation | Match persisted records and report discrepancies |
| FX | Define rate sourcing, precision, and conversion rules |
| Bank adapters | Introduce provider interfaces and test doubles before any live integration |
| Audit | Add traceable, tamper-aware audit records |
| Compliance and risk | Define jurisdiction-aware policy boundaries with evidence |
| Observability | Add structured operational telemetry |
| Deployment | Introduce reproducible infrastructure and environment configuration |
| Identity security | Add cryptographic verification and provider integration only with documented trust requirements |

## Project status

**Current stage: Foundation**

The repository currently provides country/currency mapping, customer and identity domain checks, role-based authorization, payment and settlement state models, three executable processes, an initial health endpoint, a Docker image definition, and automated verification/security workflow definitions.

The next major milestone is to connect the tested domain foundations to real application workflows with persistence, transactional ledger behavior, and end-to-end tests.

## Scope and disclaimer

This is an independent software engineering project. It is not a licensed bank, financial institution, payment service provider, or production financial product. It does not provide live banking access, execute real payments, hold customer funds, or claim regulatory compliance in Sweden, Denmark, Finland, or Switzerland.

Any real-world deployment would require appropriate banking partnerships and jurisdiction-specific legal, regulatory, security, operational, and independent assurance reviews.

---

<div align="center">

**Built with Go · Engineered with explicit rules · Verified one step at a time**

Sweden 🇸🇪 · Denmark 🇩🇰 · Finland 🇫🇮 · Switzerland 🇨🇭

[Repository](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure) · [Issues](https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/issues)

</div>
