# 05 — Idempotency

## Problem

HTTP clients may retry a request after a timeout or lost response. Without idempotency, a retry can create a second payment even though the first attempt may already have succeeded.

Idempotency gives a client request a stable key so a repeated attempt can be recognized and handled consistently.

## Current API behavior

The `POST /v1/payments` handler in `cmd/banking-api/main.go`:

1. Requires an `Idempotency-Key` header.
2. Serializes the decoded payment request and calculates a SHA-256 request fingerprint.
3. Looks up the key in `idempotency_records`.
4. Returns a conflict if the same key is reused with a different request fingerprint.
5. Returns the cached response when the record is `COMPLETED`.
6. Reports an in-progress conflict when the prior request is not complete.
7. Creates an `IN_PROGRESS` record for a new key, executes the payment flow, and then stores the completed response.

The payment and transaction tables also have stable caller-provided IDs and database primary-key/unique constraints, which form additional durable duplicate boundaries in the payment flow.

## Key concepts

- **Idempotency key:** client-supplied identity for one logical operation.
- **Request fingerprint:** hash of the normalized request body, used to detect key reuse with different input.
- **IN_PROGRESS:** request has been claimed but has not yet been finalized.
- **COMPLETED:** response can be replayed to a retry.
- **Conflict:** same key with a different request, or a request that is still in progress.

A key should be unique to one logical operation and reused only when retrying that same operation. A new payment should use a new key.

## Important implementation boundary to review

The idempotency-record lifecycle in the HTTP handler is performed through separate database statements around the payment-flow transaction. It is not the same atomic transaction as the payment, journal, balance, and outbox writes. This means crash windows and concurrent retry behavior deserve explicit tests and careful review. Do not describe the whole HTTP idempotency lifecycle as fully atomic unless the implementation is changed and verified to make it so.

The payment-flow transaction's database IDs/constraints provide a separate protection against duplicate business records, but they do not by themselves prove that every retry returns the original HTTP response in every failure window.

## Verification scenarios

When a test identity provider is configured, exercise:

1. Submit a valid payment with key `K1`.
2. Repeat the identical request with `K1`; expect the stored completed response rather than another transfer.
3. Reuse `K1` with a changed amount or account; expect a conflict.
4. Submit concurrent requests using the same key.
5. Simulate process interruption between the `IN_PROGRESS` record and payment completion, then inspect recovery behavior.
6. Confirm that journal lines and balances are not duplicated.

Use isolated test data only. Do not run these scenarios against real financial accounts.

## Evidence locations

- `cmd/banking-api/main.go` — key lookup, fingerprint, replay and state transitions.
- `internal/paymentflow/postgres.go` — transfer transaction and stable record IDs.
- `migrations/postgres/` — idempotency schema and constraints.
