# 0014: Observability and Structured Audit Telemetry

- **Status**: Accepted

## Context

Operating HTTP services and background workers across `SE`, `DK`, `FI`, and `CH` requires runtime telemetry to spot latency spikes, queue lag, and failures quickly without conflating operational metrics with compliance audit logs.

## Decision

- Keep runtime telemetry (`pkg/observability`, `observability/`) focused on bounded labels, clear metric/log naming, and health/lag visibility.
- Maintain dedicated audit records (`internal/audit`) for traceable domain and authorization events rather than relying solely on transient logs.

## Consequences

- Telemetry remains lower-overhead and easier to query under traffic spikes.
- Auditability remains structured and durable even when operational log retention rotates.
