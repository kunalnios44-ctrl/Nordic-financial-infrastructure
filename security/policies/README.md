# Security Policies

Baseline security policy guidelines for **Nordic Financial Infrastructure**.

## Key Policy Areas

- **Access & Authorization**: Enforce least-privilege roles and explicit subject verification across services.
- **Secrets & Credentials**: Never commit secrets or credentials to source control; inject them at runtime.
- **Data Protection**: Protect account, ledger, and audit records in transit and at rest.
- **Change & Release Control**: Require review and CI verification before promoting changes to production.
