# Load Testing

Performance and throughput guidelines for **Nordic Financial Infrastructure**.

## Focus Areas

- **API & Ledger Throughput**: Measure sustained write/read rates, tail latency, and error budgets under load.
- **Worker & Outbox Saturation**: Track queue backlog growth, processing intervals, and recovery after bursts.
- **Multi-Currency & Rail Mix**: Exercise realistic `SE` (`SEK`), `DK` (`DKK`), `FI` (`EUR`), and `CH` (`CHF`) workloads.

## Practices

- Keep baseline metrics comparable across runs with consistent test parameters and environment isolation.
