# Helm Charts

Chart layout and release conventions for **Nordic Financial Infrastructure**.

## Components

- `banking-api`: Chart templates and environment value files for the API service.
- `ledger-worker`: Chart configuration for scheduled ledger background workers.
- `reconciliation-worker`: Chart configuration for reconciliation background workers.

## Release Conventions

- Pin image tags explicitly per release rather than using mutable tags.
- Validate rendered manifests and environment overrides before upgrading `prod`.
