# ADR-0009: Jurisdiction and Compliance Boundaries

- **Status:** Accepted
- **Date:** 2026-12-26

## Context
The domain models SE, DK, FI, and CH with country and currency validation. Local software checks do not establish legal approval, regulatory certification, or external sanctions screening.

## Decision
- Keep country normalization and currency parsing in dedicated domain packages.
- Keep authorization permissions separate from risk and compliance evaluation.
- Validate currency before account and ledger persistence.
- Keep jurisdiction-specific rules explicit and reviewable.
- Place external sanctions, PEP, and bank-screening providers behind separate integration boundaries.
- Do not claim regulatory certification or live screening from local validation code.
- Reconcile supported currency codes across packages before claiming uniform country coverage.

## Consequences
Country and currency behavior remains explicit and testable. The current pkg/money currency set is not identical to internal/currency, so the CH/CHF domain mapping is not uniformly supported by every money API. Legal interpretation and provider screening remain outside local validation logic.

## Alternatives Considered
Inferring a country solely from a currency was rejected. Mixing legal conclusions into generic request parsing was rejected. Treating local checks as external watchlist screening was rejected.

## Implementation Evidence
internal/country/, internal/currency/, pkg/money/money.go, internal/compliance/, internal/authorization/, and internal/authn/.