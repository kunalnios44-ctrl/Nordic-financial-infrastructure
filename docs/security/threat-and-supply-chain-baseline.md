# Threat and Supply Chain Baseline

## Security Boundaries

- `internal/identity` and `internal/authorization` scope caller authentication and permission checks across service boundaries.
- `security/threat-models`, `security/policies`, `security/sbom`, and `security/supply-chain` hold threat analysis, security policies, software bill of materials artifacts, and build/dependency provenance notes.

## Verification Discipline

- Security claims remain tied to actual repository artifacts and verified build/test checks without assuming unverified hardening.
