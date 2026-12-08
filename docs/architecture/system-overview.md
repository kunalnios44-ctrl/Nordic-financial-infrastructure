# System Overview

## Scope

This repository models core financial infrastructure primitives across `SE` (`SEK`), `DK` (`DKK`), `FI` (`EUR`), and `CH` (`CHF`), pairing synchronous API handling with asynchronous ledger and reconciliation workers.

## Core Components

- **Entrypoints (`cmd/`)**: `banking-api`, `ledger-worker`, and `reconciliation-worker`.
- **Domain and Application (`internal/`, `pkg/`)**: Modular bounded contexts for accounts, customers, identity, authorization, double-entry ledger, transactions, payments, settlement, reconciliation, currency, country, bank connectors, FX, risk, compliance, audit, idempotency, and outbox, backed by `pkg/money`, `pkg/clock`, `pkg/errors`, and `pkg/observability`.
- **Persistence and Delivery (`migrations/`, `api/`, `infrastructure/`, `deployments/`, `observability/`, `reliability/`, `tests/`)**: PostgreSQL ledger migrations, OpenAPI contracts, infrastructure/deployment definitions, telemetry/SLO artifacts, and layered test suites.

## Verification Baseline

- Changes are verified deterministically via formatting (`gofmt`), static analysis (`go vet`), race-enabled tests (`go test -race`), and build checks without unverified claims.
