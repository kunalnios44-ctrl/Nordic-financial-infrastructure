# Nordic Financial Infrastructure — Interview Guide

> Purpose: a practical walkthrough for explaining the current repository clearly in a technical interview. Keep answers tied to the implementation; distinguish working code from future integrations.

## 1. 60-second architecture pitch

"This project is a Go-based banking backend built around PostgreSQL. A payment request enters through `banking-api`, where the API validates the request and its authorization. The payment flow then performs the financial writes in one PostgreSQL transaction: it creates the payment and transaction records, locks the two account rows, updates integer-minor-unit balances, writes a balanced double-entry journal entry, and inserts an outbox event. If a database operation fails, the transaction rolls back.

The `ledger-worker` claims outbox rows in batches using `FOR UPDATE SKIP LOCKED` and a time-limited lease. In the current implementation it validates and normalizes each JSON payload, logs it, and acknowledges the row; it does not yet publish to an external broker. Separately, the `reconciliation-worker` periodically compares stored account balances with the opening balance plus journal movements and reports mismatches. It detects differences; it does not automatically repair balances."

**Request path**

`Client → banking-api → paymentflow.PostgresStore → PostgreSQL transaction → outbox_events → ledger-worker`

**Independent verification path**

`reconciliation-worker → accounts + journal_lines → reconciliation summary`

### 2. Practical code walkthrough

Use these files when sharing your screen:

| What to show | File | What to explain |
|---|---|---|
| Payment transaction | `internal/paymentflow/postgres.go` | `Transfer` validates the request, starts a transaction, inserts payment/transaction rows, locks accounts in sorted ID order, updates balances, writes journal lines, and inserts the outbox event before commit. |
| Outbox claiming | `internal/outbox/postgres.go` | `ClaimBatch` selects eligible rows with `FOR UPDATE SKIP LOCKED`, marks them as processing, increments attempts, and assigns a worker lease. |
| Worker behavior | `cmd/ledger-worker/main.go` | The worker processes bounded batches, checks that payloads contain valid JSON, logs normalized payloads, and acknowledges or schedules a retry. |
| Balance verification | `cmd/reconciliation-worker/main.go` | The query compares each account's stored balance against opening balance plus signed journal movements. The worker logs account count, mismatch count, net difference, and status. |
| Migration safety | `migrations/postgres/runner.go` | Migrations run in a transaction under a PostgreSQL advisory transaction lock. SHA-256 checksums detect edits to migrations that were already applied. |

**Explain the payment transaction in this order**

1. Validate required IDs, distinct source/destination accounts, positive amount, and currency.
2. Begin a PostgreSQL transaction.
3. Insert the payment and transaction records.
4. Lock both account rows using `SELECT ... FOR UPDATE`, in sorted account-ID order.
5. Check currency and debit/credit through the account domain methods.
6. Insert the journal entry and its debit/credit lines.
7. Update both account balances and complete the payment/transaction statuses.
8. Insert the outbox event in the same transaction, then commit.

**Important implementation details**

- Money is stored as integer minor units, not floating-point values.
- The payment flow retries the complete transaction for PostgreSQL serialization failures (`40001`) and deadlocks (`40P01`), up to four attempts.
- Account locks are acquired in a stable order to reduce opposite-direction transfer deadlocks.
- The outbox row is committed with the financial writes, so a committed payment does not lose its event intent.
- The worker's current successful path is JSON validation/normalization, logging, and database acknowledgement—not external message-broker delivery.
- Reconciliation is periodic and read-only: it reports mismatches but does not correct account balances.

### 3. Failure scenarios: explain what happens

| Scenario | Current behavior | Interview explanation |
|---|---|---|
| A payment write fails before commit | PostgreSQL transaction is rolled back; none of the transaction's writes are committed. | "The payment, journal, balance updates, and outbox insert share one transaction boundary." |
| PostgreSQL reports serialization failure or deadlock | The payment flow retries the whole transaction, up to four attempts. | "I retry only recognized transaction-conflict SQL states, and each attempt starts a fresh transaction." |
| Two transfers touch the same account | Account rows are locked with `FOR UPDATE`; IDs are sorted before locking. | "The row locks serialize conflicting balance changes, and stable lock order reduces deadlock risk." |
| Two workers claim outbox rows concurrently | `SKIP LOCKED` lets them claim different eligible rows; each claim receives a worker ID and lease expiry. | "Workers do not wait on rows already locked by another claimant." |
| A worker stops while holding a claim | The row remains processing until its lease expires, after which it becomes eligible to be claimed again. | "The lease allows recovery from a worker that disappears before acknowledging the event." |
| Event payload is invalid JSON | The worker records the failure and schedules a retry 30 seconds later. | "Malformed payloads are not acknowledged as successful." |
| Reconciliation finds a balance mismatch | It logs a failed summary with mismatch count and net difference; it does not mutate balances. | "Detection is implemented; investigation and correction remain an operational action." |
| The same payment identifiers are submitted again | Database uniqueness constraints can reject duplicate inserts; API-level idempotency behavior should be explained from the handler implementation, not assumed from the store alone. | "I distinguish database duplicate protection from the API's idempotency contract." |

### 4. Rapid-fire CTO questions

**Q1. Why use integer minor units instead of `float64` for money?**  
"Floating-point values can introduce rounding errors. I store amounts as integer minor units and keep the currency explicit, so arithmetic and comparisons are deterministic."

**Q2. How do you keep the account balance and journal consistent?**  
"The payment flow writes the balance changes and the double-entry journal inside one PostgreSQL transaction. If any statement fails, the transaction rolls back instead of leaving only part of the financial update."

**Q3. Why use a transactional outbox?**  
"The outbox event is inserted in the same transaction as the payment and ledger writes. That makes the event intent durable whenever the payment transaction commits, without relying on a separate best-effort database write."

**Q4. What does `FOR UPDATE SKIP LOCKED` solve?**  
"It lets multiple workers claim separate rows without blocking on rows another worker has already locked. The claim also assigns a lease, so an abandoned processing row can become eligible again after expiry."

**Q5. What happens if a worker crashes after claiming an event?**  
"The row remains in processing until its lease expires. Another worker can then claim it; this is why event handling must be designed to tolerate retries."

**Q6. How do you reduce deadlocks during transfers?**  
"I lock the source and destination account rows in sorted account-ID order. I also retry the full transaction for PostgreSQL deadlock and serialization SQL states, with a bounded number of attempts."

**Q7. How are database migrations protected?**  
"The migration runner takes a transaction-scoped advisory lock, applies ordered embedded SQL migrations in a transaction, and stores a SHA-256 checksum. If an already-applied migration file changes, the runner reports a checksum mismatch."

**Q8. Is the outbox already integrated with Kafka or another broker?**  
"No. The database outbox, leasing, retry, and acknowledgement path are implemented, but the current worker validates and logs payloads rather than delivering them to an external broker. I describe that as a clear integration boundary, not a completed broker integration."

### 5. More interview practice: short spoken answers

**"What is the hardest consistency problem here?"**  
"Keeping the account balance, journal entry, payment state, and event intent aligned. I handle the database part with one transaction and use reconciliation as an independent check."

**"Does reconciliation fix incorrect balances?"**  
"No. It calculates the expected balance from the opening balance and journal lines, then reports differences. It is a detection mechanism, not an automatic repair system."

**"Can the outbox deliver an event more than once?"**  
"Retries and lease expiry mean a consumer must be safe if an event is processed again. The current worker is a logging/acknowledgement implementation, so an external consumer's deduplication contract is still a separate integration concern."

**"What would you improve next?"**  
"I would add a real broker publisher and an integration test for delivery and retry behavior, then define consumer-side deduplication and operational alerting. I would keep the existing database transaction boundary."

**"How do you prove the system is correct?"**  
"I use focused unit and integration tests for the domain and persistence boundaries, and the reconciliation query independently checks stored balances against journal movements. I only claim a CI result when I can point to the actual workflow run."

### 6. ADR-0001 to ADR-0015: one-line map

| ADR | Decision area | One-line summary |
|---|---|---|
| ADR-0001 | Double-entry ledger and outbox | Keep balanced journal postings and event intent within the financial transaction boundary. |
| ADR-0002 | Currency and clearing rails | Make currency and clearing boundaries explicit rather than mixing unlike monetary values. |
| ADR-0003 | Idempotency, risk, and audit | Define duplicate-request and audit boundaries around payment operations. |
| ADR-0004 | Verification and observability | Make verification repeatable and operational signals observable. |
| ADR-0005 | Infrastructure boundaries | Separate API, worker, database, and environment responsibilities. |
| ADR-0006 | FX conversion and audit | Treat conversion rates, rounding, and FX evidence as explicit data. |
| ADR-0007 | Reliability and recovery | Separate database durability from backup and disaster-recovery planning. |
| ADR-0008 | Testing boundaries | Use layered tests for domain behavior, persistence, and service contracts. |
| ADR-0009 | Jurisdiction and compliance | Keep jurisdiction-specific rules and compliance boundaries explicit. |
| ADR-0010 | Worker cadence and backpressure | Use bounded batches, leases, retries, and controlled worker cadence. |
| ADR-0011 | Schema evolution | Apply ordered migrations with advisory locking and checksums. |
| ADR-0012 | API contracts and errors | Define API authentication, permissions, request validation, and error semantics. |
| ADR-0013 | Connectors and reconciliation | Isolate external bank connectors and independently verify ledger balances. |
| ADR-0014 | Audit telemetry | Separate operational logs/metrics from durable financial and audit records. |
| ADR-0015 | Release readiness | Tie release confidence to repeatable checks on the exact commit. |

### 7. Final interview reminder

- Explain the implemented path first; label future work clearly.
- Do not say the worker publishes to Kafka or another broker—the current code does not.
- Do not say reconciliation repairs balances—it only reports mismatches.
- Do not claim a CI run is green unless you have checked that exact GitHub Actions run.
- When asked about a detail, open the relevant file and walk through the actual function rather than guessing.

## Commit command

```bash
git add docs/INTERVIEW_GUIDE.md && git commit -m "docs: add rapid-fire architecture interview walkthrough guide" && git push origin main
```
