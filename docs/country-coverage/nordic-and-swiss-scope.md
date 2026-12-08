# Nordic and Swiss Scope

## Covered Jurisdictions and Currencies

- **Sweden (`SE`)**: `SEK`
- **Denmark (`DK`)**: `DKK`
- **Finland (`FI`)**: `EUR`
- **Switzerland (`CH`)**: `CHF`

## Module Alignment

- Jurisdiction and currency primitives live in `internal/country` and `internal/currency`, with multi-currency value handling in `pkg/money` and conversion rules in `internal/fx`.
- Specific local clearing rails, regulatory obligations, and external bank connectivity are modeled cleanly without assuming identical rules across all jurisdictions.
