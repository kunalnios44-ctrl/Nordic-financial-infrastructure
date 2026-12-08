# Threat Models

Threat modeling scope and focus areas for **Nordic Financial Infrastructure**.

## Core Focus Areas

- **Ledger & Settlement Integrity**: Preventing unauthorized mutations, double postings, or mismatched balances.
- **Identity & Access Control**: Enforcing strong subject verification and role-based permissions.
- **Clearing & External Connectors**: Validating rail routing (`SE`, `DK`, `FI`, `CH`) and handling upstream failures safely.
- **Supply Chain & Runtime**: Protecting dependencies, container builds, and deployment workflows.

## Practice

- Review threat assumptions whenever new payment rails, external integrations, or state transitions are added.
