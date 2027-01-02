# 07 — Reconciliation and Failure Testing

## Reconciliation purpose

Reconciliation independently checks whether the stored account balance agrees with the balance implied by the opening balance and journal postings. It is a detection mechanism: it reports mismatches rather than silently changing financial data.

## Current calculation

The query in `cmd/reconciliation-worker/main.go` groups journal lines by account and calculates net journal movement:

- CREDIT contributes a positive amount.
- DEBIT contributes a negative amount.

For each account, the expected balance is:

```text
expected_balance_minor =
    opening_balance_minor + journal_net_balance_minor
```

The worker compares that value with `accounts.balance_minor` and logs:

- account count,
- mismatch count,
- net difference in minor units,
- status (`OK` or `FAILED`).

It runs periodically and uses a bounded timeout for each reconciliation cycle. It does not automatically repair a mismatch.

## What reconciliation can reveal

- A balance update that does not match the journal.
- Missing or unexpected journal postings.
- Data drift introduced by a bug or manual database change.
- Differences between the stored operational balance and the independently derived balance.

A zero mismatch result is useful evidence for the data inspected at that time; it is not proof that every possible failure mode is impossible.

## Failure-testing matrix

| Scenario | Expected property to verify | Evidence to collect |
|---|---|---|
| Invalid JSON | API rejects malformed or oversized input | HTTP status and response |
| Database unavailable | Readiness fails | `/readyz` response and logs |
| Insufficient source balance | Transfer is rejected and no partial writes remain | DB rows before/after |
| Currency mismatch | Transfer is rejected | Error and unchanged records |
| Duplicate payment IDs | Database uniqueness prevents a second business record | DB rows and response |
| Concurrent opposite-direction transfers | Row locking and retry behavior preserve valid balances | Test result and DB state |
| Worker crashes after claiming | Expired lease allows a later claim | Outbox status/lease timestamps |
| Invalid outbox JSON | Worker schedules retry and logs failure | Worker log and row state |
| Deliberate balance drift in isolated test DB | Reconciliation reports a mismatch | Summary log |
| Full suite under race detector | Go code passes race-enabled tests | Command output / CI run |

Only run destructive or drift-inducing scenarios in a disposable test database.

## Verification commands

From the repository root:

```bash
make fmt
make vet
make test
make race
make build
make verify
```

For the latest CI state, open the Actions run associated with the exact commit being reviewed. A workflow file, badge, or old successful run is not proof for a different commit.

## Evidence discipline

For each test, record:

- commit SHA,
- exact command or request,
- environment (local disposable database or CI),
- observed output,
- database state before/after when relevant,
- pass/fail result.

Do not claim a test passed unless it was actually executed and its output or CI result was inspected.

## Evidence locations

- `cmd/reconciliation-worker/main.go`
- `cmd/ledger-worker/main.go`
- `internal/outbox/postgres.go`
- `internal/paymentflow/postgres.go`
- `Makefile`
- `.github/workflows/pipeline.yml`
