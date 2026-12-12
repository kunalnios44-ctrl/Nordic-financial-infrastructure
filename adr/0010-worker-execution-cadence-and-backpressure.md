# ADR-0010: Worker Execution Cadence and Shutdown

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

The repository provides two worker binaries. The ledger worker runs a ticker loop and logs timestamps; the reconciliation worker does the same for its cycle. The current callbacks are placeholders and do not invoke the outbox, ledger, bank connector or reconciliation packages. There is no implemented queue backpressure, bounded batch execution or retry policy in these command loops.

## Decision

- Keep worker cadence configurable through `LEDGER_WORKER_INTERVAL` and `RECONCILIATION_WORKER_INTERVAL`, with positive parsed durations accepted and safe defaults otherwise.
- Execute an initial callback before entering the ticker loop, then invoke it on each tick.
- Use context cancellation from SIGINT/SIGTERM and stop the ticker on exit.
- Describe the current binaries as lifecycle/timer scaffolding, not active financial processing workers.
- Design batch limits, retry/backoff, queue pressure and idempotent processing separately before wiring real workloads.

## Consequences

The loops have simple, testable cadence and shutdown behavior. They currently only log cycle timestamps; they do not consume or publish outbox events, post ledger entries or reconcile external statements. No throughput or backpressure guarantee follows from the ticker.

## Alternatives considered

- Busy loops were rejected in favor of a ticker.
- Ignoring cancellation was rejected because it makes process shutdown unpredictable.
- Claiming retries and bounded batch processing without code was rejected.

## Evidence and revisit

Implementation: `cmd/ledger-worker/main.go` and `cmd/reconciliation-worker/main.go`. Container selection: `infrastructure/docker/entrypoint.sh`. Revisit when worker callbacks execute real work and tests cover retries, duplicate delivery, batch limits and shutdown during processing.
