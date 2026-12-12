# ADR-0006: Currency Conversion and FX Rate Handling

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

Cross-currency calculations need explicit source and target currencies, a known rate and a defined rounding rule. The current converter accepts a `float64` rate, converts that binary floating-point value to a `big.Rat`, and stores it in memory. It does not persist rate sources, timestamps, quotes or conversion snapshots alongside ledger entries.

## Decision

- Keep conversion explicit in `internal/fx.Converter`; callers set a rate for a supported currency pair before converting.
- Reject non-finite or non-positive rates, unsupported pairs and negative input amounts.
- Convert minor units using rational arithmetic and round to the nearest target minor unit, with exact half values rounded upward.
- Document that `big.Rat` preserves the exact rational representation of the supplied float64 value; it does not restore decimal intent lost before the call.
- Do not claim rate provenance, historical replay or durable FX audit snapshots until those are stored with the business record.

## Consequences

The conversion calculation avoids additional floating-point arithmetic after rate ingestion and has a defined rounding rule. Rate configuration is process-local and callers must supply it. Decimal-exact input would be better represented by decimal strings or numerator/denominator values. Historical reproducibility is limited because rates are not persisted as immutable quotes.

## Alternatives considered

- Implicit conversion based on currency names was rejected because it hides the applied rate.
- Continuing calculations in float64 was rejected because it makes minor-unit rounding harder to reason about.
- Claiming full FX auditability from an in-memory rate map was rejected.

## Evidence and revisit

Implementation: `internal/fx/converter.go` and `internal/currency/currency.go`. Tests: `internal/fx/converter_test.go` covers identity conversion, configured conversion, unsupported currencies/pairs, invalid rates and negative amounts. Revisit when rate inputs become decimal-exact and quotes are persisted with source, timestamp and transaction references.
