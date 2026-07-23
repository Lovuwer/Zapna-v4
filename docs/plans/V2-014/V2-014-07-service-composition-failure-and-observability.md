# V2-014 Plan 07: Service Composition, Failure Behavior, And Observability Contract

> **For agentic workers:** REQUIRED SUB-SKILL: use `test-driven-development`, `codebase-design`, Ponytail full, `golang-context`, `golang-database`, `golang-security`, `golang-testing`, `golang-observability`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, and `verification-before-completion`.

**Goal:** Compose the approved pure rules and store behind `DeliveryDecider`, and publish safe product-local observer events without central runtime wiring.

**Dependencies:** approved Plans 02, 04, and 06. Plan 04 cannot approve before the V2-004 blocker clears.

**Files:**

- Create: `services/core/internal/serviceability/service.go`
- Create: `services/core/internal/serviceability/service_test.go`
- Create: `services/core/internal/serviceability/observability.go`
- Create: `services/core/internal/serviceability/observability_test.go`

## Task 1: RED transaction-bound service

- [ ] Test that the PostgreSQL bridge requires trusted scope/request/actor facts and uses `WithTenantScopeTx` on the caller-owned transaction.
- [ ] Test exact ordering: validate trusted scope/pin, load one version/snapshot, calculate precedence, insert immutable decision, emit one terminal observer event, return.
- [ ] Test missing config, invalid pin, cancellation at every boundary, store failure, insert failure, caller rollback, observer panic isolation, and zero duplicate decision insert attempts.
- [ ] Test the caller-owned transaction sees the inserted decision and loses it on caller rollback; V2-014 never commits or rolls back it.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestTransactionalService|TestTrustedOperationContext" -count=1'
```

Expected RED before composition; GREEN exits 0.

## Task 2: Safe observer vocabulary

- [ ] Define a no-op-by-default observer with bounded decision, policy-mutation, and provider-request events from Plan 00.
- [ ] Emit duration from a monotonic clock and terminal outcome exactly once.
- [ ] Unit-test label allowlists and reject forbidden address/query/token/provider-reference/key/raw-body/customer/idempotency fields.
- [ ] Keep descriptor registration, exporters, dashboards, alerts, and runtime logger/tracer adaptation out of this package.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestObserver|TestTelemetryRedaction" -count=1'
```

Expected RED before observer code; GREEN exits 0.

## Task 3: Hostile combined tests and evidence

- [ ] Prove provider candidates are inert until separately confirmed and cannot be supplied directly as `DeliveryCommand`.
- [ ] Prove deny precedence remains stable under concurrent reads of immutable snapshots.
- [ ] Prove no provider HTTP call occurs during a decision or policy mutation.
- [ ] Run:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -count=1'
Invoke-V2014Worker 'cd services/core && go test -race ./internal/serviceability -count=1'
Invoke-V2014Worker 'cd services/core && test -n "$ZAPNA_TEST_DATABASE_URL" && export ZAPNA_REQUIRE_INTEGRATION_DB=1 && go test ./internal/serviceability -run "Integration|Migration|RLS|Transactional" -count=1'
```

- [ ] Record exact commands, exits, pass summary, DB/worker snapshot, redaction evidence, and known deferrals under `docs/release/production-readiness/v2-014/reviews/07-bounded-core/`.
- [ ] Commit only Plan 07 files/evidence, then invoke Plan 08.
