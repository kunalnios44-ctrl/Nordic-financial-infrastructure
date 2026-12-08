# Reliability and Testing Baseline

## Testing Layers

- Repository test layouts organize verification across `integration`, `contract`, `concurrency`, `property`, and `performance` suites alongside package-level Go tests.

## Reliability and Recovery Scope

- `reliability/chaos`, `reliability/backup`, `reliability/recovery`, and `reliability/slo` group resilience scenarios, recovery procedures, and service-level objectives for `SE`, `DK`, `FI`, and `CH` services.

## Verification Discipline

- Treat formatting (`gofmt`), static analysis (`go vet`), race-enabled tests (`go test -race`), and build checks as the baseline verification gate before claiming a change is verified.
