# ADR-0002: Multi-Currency Representation and Clearing Rails

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

Country and currency validation must be explicit so unsupported values and mismatched arithmetic are rejected. The repository models SE, DK, FI and CH in its country package and SEK, DKK, EUR and CHF in its currency package. The separate `pkg/money` package currently accepts SEK, DKK, EUR and NOK, but not CHF. These registries are not yet fully aligned.

## Decision

- Use `internal/country.Lookup` to map SE to SEK, DK to DKK, FI to EUR and CH to CHF.
- Use `internal/currency.Parse` and `Code.IsSupported` for the internal currency set SEK, DKK, EUR and CHF.
- Keep currency identity attached to money values and journal postings; reject cross-currency arithmetic unless an explicit conversion is performed.
- Keep payment, settlement, bank-connector and reconciliation rules in their respective packages. Describe them as domain models and local logic, not live clearing-rail connectivity.
- Do not imply that every currency supported by `internal/currency` is currently accepted by `pkg/money`.

## Consequences

Country and internal currency validation are explicit and testable. There is a real package-boundary inconsistency: CHF is accepted by `internal/currency` but rejected by `pkg/money.New`, while NOK is accepted by `pkg/money` but is not part of the country/currency registry. CHF-denominated journal entries using `pkg/money` therefore cannot currently be constructed through that API. This must be resolved before claiming complete end-to-end CH support.

## Alternatives considered

- Silently converting currencies was rejected because it would hide rate and rounding decisions.
- Treating country code and currency code as interchangeable strings was rejected because they represent different concepts.
- Claiming all country/currency combinations are fully supported was rejected while the package registries differ.

## Evidence and revisit

Implementation: `internal/country/country.go`, `internal/currency/currency.go`, `pkg/money/money.go`, `internal/domain/journal_entry.go`, `internal/payment`, `internal/settlement`, `internal/bankconnector`, and `internal/reconciliation`. Tests: `internal/country/country_test.go`, `internal/currency/currency_test.go`, `pkg/money/money_test.go`, and the corresponding payment, settlement, connector and reconciliation tests. Revisit when the supported-currency policy is unified across packages and connector behavior is backed by real integrations.
