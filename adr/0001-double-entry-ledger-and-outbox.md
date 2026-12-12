# ADR-0001: Double-Entry Ledger and Outbox

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

The ledger needs to reject unbalanced postings and avoid partially changing in-memory account balances when one posting fails. Downstream event intent also needs a simple representation. The current implementation contains an in-memory ledger service and a separate in-memory outbox store. A PostgreSQL schema migration exists, but the inspected Go code does not wire ledger posting and outbox enqueue into one database transaction.

## Decision

- Represent amounts in integer minor units through `pkg/money`; reject currency mismatches and arithmetic overflow.
- Construct journal entries through `internal/domain.NewJournalEntry`, which requires at least two positive postings, one currency, valid debit/credit directions and equal totals.
- Apply postings in `internal/ledger.Service.PostEntry` by staging account copies and writing them back only after every posting succeeds.
- Keep `internal/outbox.Store` as a separately synchronized in-memory queue with pending/published states and duplicate-ID handling.
- Treat the SQL schema as a persistence foundation, not evidence that the Go ledger and outbox are transactionally persisted.

## Consequences

Invalid or unbalanced entries are rejected before account mutation, and a later posting failure does not leave earlier account balances partially changed. The outbox supports deterministic local enqueue/list/mark-published behavior. Both service state and outbox events are lost on process restart; atomicity across ledger and outbox is not currently guaranteed.

## Alternatives considered

- Mutating each account immediately while iterating was rejected because a later failure could leave partial state.
- Floating-point amounts were rejected in favor of integer minor units.
- Claiming a transactional database outbox was rejected because no database-backed Go repository or shared transaction is wired into these packages.

## Evidence and revisit

Implementation: `pkg/money/money.go`, `internal/domain/journal_entry.go`, `internal/ledger/service.go`, `internal/outbox/store.go`, and `migrations/postgres/001_init_ledger.sql`. Tests: `pkg/money/money_test.go`, `internal/domain/journal_entry_test.go`, `internal/ledger/service_test.go`, and `internal/outbox/store_test.go`. Revisit when database-backed posting and outbox persistence share a verified transaction.
