# 0008: Layered Testing and Contract Boundaries

- **Status**: Accepted

## Context

The Nordic financial infrastructure must preserve correctness across domain logic, persistence, service integrations, and externally visible APIs. A single test layer cannot provide sufficient confidence: fast unit tests catch local regressions, while integration and contract tests verify interactions and compatibility at system boundaries. Concurrent execution, generated or varied inputs, and performance-sensitive paths introduce additional failure modes that must be tested deliberately.

The system serves jurisdiction-specific financial workflows (SE, DK, FI, CH). Its API contracts must remain explicit so internal implementation changes do not silently alter client-facing behavior.

## Decision

- Use **fast, deterministic unit tests** as the default feedback loop for domain rules and isolated components. Tests must avoid unnecessary network access, wall-clock dependencies, and shared mutable state.
- Add **integration tests** for meaningful interactions between components, including persistence, transaction boundaries, idempotency, and service orchestration. Use controlled test dependencies and isolated test data.
- Define **contract tests** at service and adapter boundaries to verify request/response shapes, required fields, error semantics, and compatibility expectations between consumers and providers.
- Test **concurrency behavior** wherever operations may execute in parallel, including idempotent requests, shared state, and transaction-sensitive workflows. Use Go's race detector for Go packages where applicable; concurrency tests must assert observable invariants rather than rely on timing assumptions.
- Use **property-based or table-driven testing** to exercise broad input spaces and domain invariants. Include boundary values, malformed inputs, duplicate operations, and jurisdiction-specific cases where relevant. Record reproducible seeds when the chosen test framework supports randomized generation.
- Maintain a **performance test layer** for critical paths. Establish representative workloads and measurable baselines for latency, throughput, and resource use; treat performance thresholds as explicit, environment-aware guardrails rather than flaky unit-test assertions.
- Treat **OpenAPI specifications as the API contract boundary**. Keep schemas, operation identifiers, validation rules, and documented error responses aligned with implemented handlers. Review contract changes as deliberate compatibility decisions and test the generated or published specification against the implementation.
- Keep test layers independently runnable. The fast unit suite should remain suitable for frequent local and CI execution; slower integration, contract, concurrency, property, and performance suites may run in appropriately scoped CI stages.
- Ensure failures are diagnosable: tests should identify the violated invariant or boundary and should not depend on execution order.

## Consequences

- Fast deterministic tests provide short feedback cycles for routine changes.
- Integration and contract coverage reduce the risk of regressions across persistence, adapters, services, and API consumers.
- Concurrency and property testing improve confidence in retry-safe and invariant-preserving financial workflows.
- Performance checks make critical-path regressions visible while avoiding brittle timing assertions in ordinary unit tests.
- OpenAPI becomes a reviewable compatibility boundary, helping internal refactoring remain separate from externally observable API behavior.
- Additional test layers increase CI execution and maintenance cost; suites must therefore remain focused, reproducible, and proportionate to the risk of the behavior they cover.
