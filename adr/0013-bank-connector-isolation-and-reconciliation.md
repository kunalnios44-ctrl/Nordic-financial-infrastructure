# ADR-0013: Bank Connector Boundaries and Reconciliation

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

External bank and clearing integrations should not directly mutate internal balances without validation. The repository has domain packages for bank connectors, payment, settlement and reconciliation. Their presence and unit tests establish local modeling behavior, not live connectivity to banks, production credentials, network protocols or settlement scheme certification.

## Decision

- Keep connector-specific types and mapping behind `internal/bankconnector`.
- Keep payment and settlement domain behavior in `internal/payment` and `internal/settlement`.
- Use `internal/reconciliation` and `internal/ledger/reconciliation.go` to compare statement entries and closing balances, rejecting currency and amount mismatches.
- Do not describe connectors as live integrations unless a concrete transport/client, authentication, external sandbox or production test evidence is present.
- Do not automatically repair or rewrite ledger history when a reconciliation mismatch occurs.

## Consequences

Connector and reconciliation rules can be tested independently of HTTP handlers. Real bank connectivity, external message delivery, settlement cutoffs and exception workflows remain unimplemented unless separately evidenced. Reconciliation detects mismatches in supplied data; it does not prove that an external statement was received securely or completely.

## Alternatives considered

- Allowing external connector responses to directly overwrite balances was rejected because it bypasses ledger validation.
- Treating local rail mapping as a live bank connection was rejected.
- Silently accepting a closing-balance mismatch was rejected because it hides a material discrepancy.

## Evidence and revisit

Implementation: `internal/bankconnector`, `internal/payment`, `internal/settlement`, `internal/reconciliation`, and `internal/ledger/reconciliation.go`. Tests: `internal/bankconnector/connector_test.go`, `internal/payment/payment_test.go`, `internal/settlement/settlement_test.go`, and `internal/reconciliation/reconcile_test.go`. Revisit when a bank adapter has documented protocol, authentication, error handling and sandbox integration tests.
