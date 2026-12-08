# Nordic and Swiss Repository Map

## Top-Level Structure

- **`cmd/`**: Service and worker entrypoints (`banking-api`, `ledger-worker`, `reconciliation-worker`).
- **`internal/`**: Core domain and application packages (`account`, `customer`, `identity`, `authorization`, `ledger`, `transaction`, `payment`, `settlement`, `reconciliation`, `currency`, `country`, `bankconnector`, `fx`, `risk`, `compliance`, `audit`, `idempotency`, `outbox`).
- **`pkg/`**: Shared primitives (`money`, `clock`, `errors`, `observability`).
- **`api/` & `migrations/`**: OpenAPI specifications (`api/openapi/`) and PostgreSQL schema migrations (`migrations/postgres/`).
- **`infrastructure/` & `deployments/`**: Terraform modules/environments and container, Kubernetes, and Helm manifests.
- **`security/`, `observability/`, & `reliability/`**: Threat models, policies, SBOM/supply-chain baselines, Prometheus/Grafana/alerting configs, and chaos, backup, recovery, and SLO specifications.
- **`tests/`**: Integration, contract, concurrency, property, and performance verification suites.
- **`docs/`, `scripts/`, & `.github/`**: Architecture notes, ADRs (`0001`–`0015`), regional/financial/operational documentation, automation scripts, and CI/CODEOWNERS configurations.
