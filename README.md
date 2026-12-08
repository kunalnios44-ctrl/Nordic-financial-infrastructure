<div align="center">
  <img src="assets/nfi-banner.png"
       alt="Nordic Financial Infrastructure"
       width="100%">
</div>
flowchart TB
    CLIENT["HTTP Clients"]

    subgraph SERVICES["Application Services"]
        API["Banking API"]
        LW["Ledger Worker"]
        RW["Reconciliation Worker"]
    end

    subgraph DOMAIN["Implemented Domain Packages"]
        COUNTRY["Country"]
        CURRENCY["Currency"]
        CUSTOMER["Customer"]
        IDENTITY["Identity"]
        AUTH["Authorization"]
        PAYMENT["Payment"]
        SETTLEMENT["Settlement"]
    end

    CLIENT --> API

    subgraph CURRENT["Current Runtime"]
        HEALTH["GET /healthz"]
        LOOP1["Periodic Worker Loop"]
        LOOP2["Periodic Reconciliation Loop"]
    end

    API --> HEALTH
    LW --> LOOP1
    RW --> LOOP2

    DOMAIN -. "Standalone domain models" .-> SERVICES

    FUTURE["Future: Persistence, Ledger Posting, Bank Integrations"]
    DOMAIN -. "Planned integration" .-> FUTURE


<div align="center">Nordic Financial Infrastructure

Multi-Country · Multi-Currency Financial Infrastructure

A Go-based engineering project for exploring secure financial infrastructure across Sweden, Denmark, Finland, and Switzerland.

""Go" (https://img.shields.io/badge/Go-1.26.11-00ADD8?style=for-the-badge&logo=go&logoColor=white)" (https://go.dev/)
""Docker" (https://img.shields.io/badge/Docker-Containerized-2496ED?style=for-the-badge&logo=docker&logoColor=white)" (https://www.docker.com/)
""GitHub Actions" (https://img.shields.io/badge/GitHub%20Actions-CI%2FCD-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)" (https://github.com/features/actions)
""OpenAPI" (https://img.shields.io/badge/OpenAPI-3.0.3-6BA539?style=for-the-badge&logo=openapiinitiative&logoColor=white)" (https://www.openapis.org/)
""License" (https://img.shields.io/badge/Status-Development-orange?style=for-the-badge)" (#project-status)

Sweden 🇸🇪 · Denmark 🇩🇰 · Finland 🇫🇮 · Switzerland 🇨🇭

</div>---

1. Project Overview

Nordic Financial Infrastructure is a ground-up financial infrastructure engineering project written in Go.

The project is intended to develop a modular foundation for multi-country financial operations, with an emphasis on correctness, explicit domain rules, secure authorization, predictable service behavior, and verifiable engineering practices.

The initial implementation establishes core domain models and service processes. The broader architecture is intended to evolve toward payment processing, ledger operations, settlement, reconciliation, banking connectivity, auditability, and operational infrastructure.

This repository is an engineering project under active development. It is not a production banking platform and does not currently connect to live banks or process real customer funds.

2. Supported Countries and Currencies

Country| Country Code| Currency| Currency Code
Sweden 🇸🇪| SE| Swedish Krona| SEK
Denmark 🇩🇰| DK| Danish Krone| DKK
Finland 🇫🇮| FI| Euro| EUR
Switzerland 🇨🇭| CH| Swiss Franc| CHF

The current currency package recognizes SEK, DKK, EUR, and CHF. The country package maps each supported country to its default currency.

Country and currency support in the domain model does not imply live banking connectivity or regulatory approval in those jurisdictions.

3. Engineering Goals

The project is being developed around these principles:

- Correctness first: explicit validation and controlled state transitions.
- Financial precision: represent monetary values in minor units using integers rather than floating-point amounts.
- Modular architecture: keep domain concepts separated into focused Go packages.
- Security-conscious design: define roles, permissions, and identity-provider boundaries.
- Operational reliability: support graceful shutdown and container health checks.
- Verifiable changes: use automated formatting, static analysis, tests, race detection, and builds.
- Traceable decisions: document architectural choices through Architecture Decision Records.

4. Current Architecture

The repository currently contains three executable services and a collection of domain packages.

Nordic-financial-infrastructure/
│
├── .github/
│   └── workflows/
│       └── pipeline.yml
│
├── api/
│   └── openapi.yaml
│
├── adr/
│   └── README.md
│
├── cmd/
│   ├── banking-api/
│   │   └── main.go
│   ├── ledger-worker/
│   │   └── main.go
│   └── reconciliation-worker/
│       └── main.go
│
├── internal/
│   ├── authorization/
│   ├── country/
│   ├── currency/
│   ├── customer/
│   ├── identity/
│   ├── payment/
│   └── settlement/
│
├── infrastructure/
│   └── docker/
│       └── entrypoint.sh
│
├── Dockerfile
├── Makefile
└── go.mod

This is a view of the currently verified core paths, not a claim that all planned modules already exist.

Executable services

Service| Current responsibility
"banking-api"| HTTP service with a JSON health endpoint
"ledger-worker"| Context-aware periodic worker loop
"reconciliation-worker"| Context-aware periodic reconciliation loop

The worker loops currently provide process scaffolding and periodic execution hooks. They do not yet perform real ledger posting or reconciliation against persisted financial records.

5. Implemented Domain Components

Currency

Package: "internal/currency"

- Recognizes SEK, DKK, EUR, and CHF.
- Normalizes currency input.
- Rejects unsupported currency codes.
- Provides a supported-currency check.

Country

Package: "internal/country"

- Recognizes SE, DK, FI, and CH.
- Maps countries to their default currencies.
- Rejects unsupported country codes.

Payment

Package: "internal/payment"

- Defines payment identifiers and transaction references.
- Stores monetary amounts as integer minor units.
- Validates required identifiers and positive amounts.
- Defines "INITIATED", "SETTLED", and "REJECTED" states.
- Prevents a finalized payment from being finalized again.

Settlement

Package: "internal/settlement"

- Defines settlement identifiers and payment references.
- Validates positive settlement amounts.
- Defines "PENDING", "SETTLED", and "CANCELLED" states.
- Records settlement time.
- Prevents repeated finalization.

Customer

Package: "internal/customer"

- Defines customer identity fields.
- Validates required customer information and basic email format.
- Normalizes email and country values.
- Defines pending, verified, and suspended states.
- Prevents verification of a suspended customer.

Authorization

Package: "internal/authorization"

Current roles:

- "SYSTEM"
- "OPERATOR"
- "AUDITOR"

Current permissions:

- "account:read"
- "ledger:write"
- "payment:approve"
- "audit:read"

The package implements explicit role-to-permission checks and rejects missing subjects, unknown roles, and unauthorized operations.

Identity

Package: "internal/identity"

Recognized provider identifiers:

Provider| Country
"BANKID_SE"| Sweden
"MITID_DK"| Denmark
"FTN_FI"| Finland
"SWISSID_CH"| Switzerland

The current implementation validates assertion fields, provider identifiers, validity windows, and expiry against a supplied time.

Important: this is domain-level assertion validation. It is not a cryptographic verification of real identity-provider signatures or a live BankID, MitID, FTN, or SwissID integration.

6. API

The API contract is located at:

"api/openapi.yaml"

Current API endpoint:

Method| Endpoint| Purpose
GET| "/healthz"| Service health response

Example response:

{
  "service": "banking-api",
  "status": "ok"
}

The current API is a health-check foundation. Payment, account, customer, ledger, and settlement endpoints are not yet implemented.

7. Technology Stack

Technology| Current use
Go 1.26.11| Application and domain implementation
Go standard library| HTTP server, JSON, contexts, signals, and time
Docker| Multi-stage container build
Alpine Linux| Runtime container image
GitHub Actions| CI, security checks, and container workflow
OpenAPI 3.0.3| Initial API contract
Make| Development and verification commands
govulncheck| Go vulnerability analysis in CI
Terraform| Formatting check is configured in CI; infrastructure configuration is not yet verified

No additional runtime Go dependencies are declared in the current "go.mod".

8. Security and Reliability Foundations

The current repository includes several early engineering controls:

- Non-root container runtime user ("65532:65532").
- Multi-stage Docker build.
- Reduced Go binary build output using "-trimpath" and linker flags.
- HTTP read-header timeout.
- Signal-aware process shutdown.
- Bounded HTTP server shutdown.
- Explicit authorization roles and permissions.
- Identity assertion validity checks.
- Payment and settlement state-transition validation.
- Automated race-test execution in the verification pipeline.
- Go vulnerability scanning configured in CI.

These controls are foundations, not a complete security certification or production security architecture.

9. Automated Verification

The "Makefile" defines the following commands.

Format Go code

make fmt

Static analysis

make vet

Run tests

make test

Run race detection

make race

Build all Go packages

make build

Run complete local verification

make verify

The "verify" target checks:

1. Go formatting.
2. "go vet ./...".
3. Race-enabled tests.
4. Go package builds.

A configured command is not proof that it has passed. Record actual results from executed verification runs before describing a build as passing.

10. GitHub Actions Pipeline

Workflow:

".github/workflows/pipeline.yml"

The current pipeline defines three jobs:

Verify

- Checks out the repository.
- Sets up Go.
- Checks formatting.
- Runs "go vet".
- Runs race-enabled tests.
- Builds Go packages.

Security and Infrastructure

- Runs "govulncheck".
- Sets up Terraform.
- Checks Terraform formatting when Terraform files are present.

Container Build and Publish

- Sets up Docker Buildx.
- Builds the container image.
- Uses GitHub Container Registry metadata.
- Publishes images on eligible non-PR events.

Container publication depends on the workflow's configured conditions and successful verification/security jobs, except for its separately configured tag path.

11. Run Locally

Requirements

- Go 1.26.11
- Git
- Docker (optional, for container builds)

Clone the repository

git clone https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure.git
cd Nordic-financial-infrastructure

Verify the project

make verify

Start the banking API

go run ./cmd/banking-api

The default HTTP address is:

"http://localhost:8080"

Check service health:

curl http://localhost:8080/healthz

To change the API listening address:

BANKING_API_ADDR=:9090 go run ./cmd/banking-api

Run the ledger worker

go run ./cmd/ledger-worker

Optional interval:

LEDGER_WORKER_INTERVAL=5s go run ./cmd/ledger-worker

Run the reconciliation worker

go run ./cmd/reconciliation-worker

Optional interval:

RECONCILIATION_WORKER_INTERVAL=10s go run ./cmd/reconciliation-worker

Build the Docker image

docker build -t nordic-financial-infrastructure:local .

Run the API container:

docker run --rm -p 8080:8080 nordic-financial-infrastructure:local

Run the ledger worker:

docker run --rm nordic-financial-infrastructure:local ledger-worker

Run the reconciliation worker:

docker run --rm nordic-financial-infrastructure:local reconciliation-worker

12. Financial Engineering Rules

The project intends to maintain strict financial-domain boundaries as implementation expands.

- Store monetary values in integer minor units.
- Avoid floating-point arithmetic for financial amounts.
- Validate currency codes at domain boundaries.
- Keep country and currency mapping explicit.
- Make payment and settlement state transitions deliberate.
- Reject invalid or repeated finalization.
- Keep authorization decisions explicit.
- Use deterministic time inputs in domain validation where practical.
- Preserve traceability for future financial operations.

These principles do not replace jurisdiction-specific legal, accounting, payment-scheme, or regulatory requirements.

13. Planned Engineering Roadmap

The following areas are planned development work. They should not be interpreted as currently operational features.

Area| Planned engineering direction
Ledger| Double-entry ledger model and accounting invariants
Accounts| Account lifecycle and balance management
Payments| Payment orchestration and lifecycle
Settlement| Settlement processing and state management
Reconciliation| Transaction matching and discrepancy handling
FX| Exchange-rate handling and conversion rules
Idempotency| Duplicate-request protection
Persistence| PostgreSQL schema and migrations
Outbox| Reliable event publication
Audit| Append-only audit records
Bank connectivity| Country-specific connector interfaces
Compliance| Configurable compliance boundaries
Risk| Risk evaluation interfaces
Observability| Structured logs, metrics, and traces
Infrastructure| Reproducible deployment and infrastructure-as-code
Security| Stronger identity verification, secrets management, and security testing

Each capability should be implemented, tested, and documented before being marked complete.

14. Architecture Decision Records

Architecture decisions are documented under:

"adr/"

The ADR guidelines define how to record:

- Context and constraints.
- Selected decisions.
- Alternatives considered.
- Consequences and trade-offs.
- Related implementation and verification evidence.

An accepted ADR is an architectural decision, not proof that its implementation is complete.

15. Current Project Status

Development stage: Foundation

The verified repository currently contains:

- Go module foundation.
- Country and currency domain packages.
- Payment and settlement state models.
- Customer lifecycle model.
- Authorization role and permission checks.
- Identity assertion validation.
- Three executable service processes.
- Initial OpenAPI health contract.
- Docker multi-stage build and non-root runtime.
- Makefile verification commands.
- GitHub Actions verification, security, and container workflow definitions.

The project does not yet establish a complete production banking system. Persistent ledger operations, live banking integrations, real reconciliation, production identity-provider verification, and jurisdiction-specific compliance workflows remain future engineering work.

16. Engineering Approach

The project is developed incrementally:

1. Establish the repository foundation.
2. Define and test financial domain invariants.
3. Build persistence and transaction boundaries.
4. Implement payment and ledger workflows.
5. Add idempotency and reliable event processing.
6. Develop reconciliation and settlement.
7. Introduce external banking integration interfaces.
8. Strengthen security, observability, and infrastructure.
9. Verify each capability with repeatable evidence.
10. Document only what the repository actually implements.

17. Disclaimer

This repository is an independent software engineering project and educational/experimental implementation.

It is not a licensed financial institution, payment service provider, banking service, or production-ready financial product. It does not provide live banking access, execute real payments, hold customer funds, or establish regulatory compliance.

Any future real-world deployment would require appropriate legal, regulatory, security, operational, and banking-partner reviews for each jurisdiction.

---

<div align="center">Built with Go. Designed around correctness, security, and verifiable engineering.

Sweden 🇸🇪 · Denmark 🇩🇰 · Finland 🇫🇮 · Switzerland 🇨🇭

"Repository" (https://github.com/kunalnios44-ctrl/Nordic-financial-infrastructure)

</div>
