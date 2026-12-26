# ADR-0006: Currency Conversion and FX Rate Handling

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
Cross-currency conversion needs an explicit pair, rate, and rounding rule. Ledger persistence does not automatically make exchange-rate inputs durable or historically reproducible.

## Decision
- Keep conversion explicit in the FX domain package.
- Require a configured positive finite rate for a supported currency pair.
- Convert integer minor units using rational arithmetic after rate ingestion.
- Round to the nearest target minor unit, with exact halves rounded upward.
- Reject unsupported pairs, negative amounts, invalid rates, and int64 overflow.
- Treat configured rates as process-local values, not persisted FX quotes.
- Require source, timestamp, and quote identity before claiming historical FX auditability.

## Consequences
The calculation avoids additional floating-point arithmetic after the rate is supplied and has a defined rounding rule. The rate is still accepted as float64 before conversion to a rational representation, so the original decimal intent may already be lost. Historical replay requires persisted quote provenance.

## Alternatives Considered
Implicit conversion was rejected because it hides the applied rate. Continuing calculations in float64 was rejected because it complicates minor-unit rounding. Treating an in-memory rate map as a durable FX audit record was rejected.

## Implementation Evidence
internal/fx/converter.go, internal/currency/currency.go, and pkg/money/money.go. FX quote persistence is not part of the current PostgreSQL payment transaction.