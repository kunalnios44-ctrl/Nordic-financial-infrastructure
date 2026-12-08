# Prometheus Configuration

Metrics scraping and naming conventions for **Nordic Financial Infrastructure**.

## Scrape Targets

- `banking-api`: HTTP service endpoint metrics and health probes.
- `ledger-worker`: Ledger posting throughput, latency, and error counters.
- `reconciliation-worker`: Reconciliation cycle execution and mismatch metrics.

## Conventions

- Use explicit `snake_case` metric names with clear unit suffixes (`_total`, `_seconds`, `_minor`).
- Keep label cardinality bounded to avoid high-series memory pressure.
