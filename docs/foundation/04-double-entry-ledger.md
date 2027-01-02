# 04 — Double-Entry Ledger

## Purpose

A double-entry ledger records each financial movement as balanced debit and credit postings. Account balances are operational values; journal entries provide the accounting record from which balances can be independently derived and checked.

## Money representation

The project represents amounts as integer minor units plus an explicit currency (for example, a currency's smallest supported unit). Do not use binary floating-point values for persisted financial amounts. Currency is part of the value and must match across a same-currency transfer.

## Transfer posting model

For a same-currency transfer of amount `A` from account `SOURCE` to account `DESTINATION`, the conceptual journal contains two equal and opposite postings:

| Account | Side | Amount |
|---|---|---:|
| SOURCE | DEBIT | A |
| DESTINATION | CREDIT | A |

The exact accounting meaning of debit and credit depends on the account model; in this repository, the reconciliation query interprets CREDIT as positive and DEBIT as negative when deriving the account's net movement. Do not generalize that sign convention to every accounting system.

## Invariants to understand

- Amount must be positive.
- Source and destination must be different accounts.
- Both accounts must use the requested currency.
- The source must be able to cover the debit under the account domain rules.
- The journal entry must be balanced before it is persisted.
- Account balance updates and journal writes must commit atomically.
- A failed transfer must not leave only one side of the posting committed.

## Persistence flow

The payment flow constructs/validates a journal entry, inserts the journal entry and its lines, updates both account balances, and commits all related writes in one PostgreSQL transaction. Account rows are locked before balance changes.

The journal and current account balances are both stored. This supports efficient account reads while retaining journal data for audit and reconciliation.

## Important distinction

A balanced journal entry and a correct account balance are related but separate properties. Reconciliation compares the stored balance with the opening balance plus journal-derived net postings. That independent calculation can expose drift between the two.

## What to inspect

- Domain validation and journal construction in `internal/domain`.
- PostgreSQL ledger store in `internal/ledger/postgres.go`.
- Transfer orchestration in `internal/paymentflow/postgres.go`.
- Integer money type in `pkg/money`.
- SQL schema and constraints in `migrations/postgres/`.

## Review checklist

- Can you explain why money uses integer minor units?
- Can you show the two postings for one transfer?
- Where is balance sufficiency checked?
- Where is journal balance validated?
- Are journal lines and account balances committed together?
- How would a failed second posting affect the transaction?

## Evidence boundary

This guide describes the repository's internal same-currency account transfer. It does not claim live bank settlement, SEPA/SWIFT connectivity, FX conversion execution, or regulatory approval.
