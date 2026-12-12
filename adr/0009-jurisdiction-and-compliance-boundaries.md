# ADR-0009: Jurisdiction and Compliance Boundaries

- **Status:** Accepted
- **Date:** 2026-12-12

## Context

The domain models four country codes: SE, DK, FI and CH. Their default currencies are SEK, DKK, EUR and CHF respectively. The compliance package provides local validation logic; it is not evidence of jurisdiction-specific legal interpretation, external sanctions screening or regulatory certification.

## Decision

- Keep country normalization and default-currency mapping in `internal/country`.
- Keep currency parsing in `internal/currency` and explicit compliance checks in `internal/compliance`.
- Keep authorization and audit concerns in their own packages rather than mixing them into HTTP handlers.
- Treat supported country codes as software configuration, not a statement that the product is licensed, legally compliant or connected to domestic payment schemes in those countries.
- Require legal/compliance review and external provider integrations before making regulatory or screening claims.

## Consequences

Country and currency behavior is explicit and unit-testable. The software model does not encode every local regulatory requirement. The separate `pkg/money` currency set currently differs from `internal/currency`, which limits claims of uniform CHF handling across all packages.

## Alternatives considered

- Inferring a country from a currency alone was rejected because the relationship is not one-to-one.
- Embedding regulatory conclusions in basic input validation was rejected.
- Claiming certification or live screening from local checks was rejected.

## Evidence and revisit

Implementation: `internal/country/country.go`, `internal/currency/currency.go`, `internal/compliance`, `internal/authorization`, and `internal/audit`. Tests: `internal/country/country_test.go`, `internal/currency/currency_test.go`, `internal/compliance/screen_test.go`, and `internal/authorization/authorization_test.go`. Revisit when jurisdiction-specific rule sources, compliance sign-off and external screening integrations are documented and tested.
