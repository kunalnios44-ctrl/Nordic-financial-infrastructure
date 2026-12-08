# 0009: Jurisdiction and Compliance Boundaries

- **Status**: Accepted

## Context

Financial operations spanning Sweden (`SE` / `SEK`), Denmark (`DK` / `DKK`), Finland (`FI` / `EUR`), and Switzerland (`CH` / `CHF`) involve country-specific rules, customer/account context, and compliance checks that must remain explicit across domain boundaries.

## Decision

- Keep country/jurisdiction attributes (`internal/country`), compliance evaluation (`internal/compliance`), and audit records (`internal/audit`) distinct from raw transport or presentation layers.
- Require explicit validation and clear error reporting when cross-border or currency rules are not satisfied.

## Consequences

- Jurisdiction and compliance logic stays testable in isolation without HTTP or worker coupling.
- Audit trails preserve clear context for why a check passed, failed, or required review.
