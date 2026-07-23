# V2-014 Plan 01: Core Contract, Distance, Precedence, And Fixtures

> **For agentic workers:** REQUIRED SUB-SKILL: use `test-driven-development`, `codebase-design`, Ponytail full, `golang-context`, `golang-testing`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, and `verification-before-completion`.

**Goal:** Publish the transaction-free delivery-decision interface and deterministic pure rules without persistence, provider calls, HTTP, or runtime wiring.

**Files:**

- Create: `services/core/internal/serviceability/doc.go`
- Create: `services/core/internal/serviceability/model.go`
- Create: `services/core/internal/serviceability/distance.go`
- Create: `services/core/internal/serviceability/decision.go`
- Create: `services/core/internal/serviceability/model_test.go`
- Create: `services/core/internal/serviceability/distance_test.go`
- Create: `services/core/internal/serviceability/decision_test.go`
- Create: `services/core/internal/serviceability/testdata/v2_014_decision_cases.json`

## Task 1: Freeze the public vocabulary

- [ ] Add compile-time tests for `DeliveryDecider`, `DeliveryCommand`, `ConfirmedAddressPin`, immutable `Decision`, `PolicySnapshot`, and `OverrideSnapshot`.
- [ ] Assert the public contract contains no `pgx`, repository, HTTP, provider, quote, order, actor, request-body scope, or raw address field.
- [ ] Assert all invalid scope, address confirmation, coordinate, radius, version, override effect/time, and reason-code cases return exact typed product problems.

RED:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestContract|TestValidation" -count=1'
```

Expected: non-zero because the package/types do not exist. Implement the minimum types and validation, then rerun with exit 0.

## Task 2: Make distance deterministic

- [ ] Implement E7 validation and haversine distance exactly as Plan 00 specifies.
- [ ] Table-test same point, equator, antimeridian, near-pole, exact radius boundary, one millimetre outside, invalid range, and clamp behavior.
- [ ] Use only the Go standard library; do not add a geospatial dependency.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestDistance|TestCoordinate" -count=1'
```

Expected RED: the named tests fail before distance code. Expected GREEN: exit 0 and every table case passes.

## Task 3: Encode exact precedence and fixture

- [ ] Write fixture cases for deny+allow conflict, deny only, allow only, inclusive radius boundary, outside radius, expired/future override, and policy-version mismatch.
- [ ] Load the fixture in tests and require one of exactly four stable reasons.
- [ ] Decide only from one `PolicySnapshot`; reject mixed override versions rather than falling through.
- [ ] Add the Ponytail snapshot-copy comment specified in Plan 00 beside the bounded snapshot model.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestDecisionPrecedence|TestDecisionFixture" -count=1'
```

Expected RED: precedence/fixture tests fail. Expected GREEN: exit 0 with deny overriding allow and boundary equality allowed.

## Task 4: Focused slice verification

- [ ] Run:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -count=1'
Invoke-V2014Worker 'cd services/core && go test -race ./internal/serviceability -count=1'
```

- [ ] Record command, exit code, pass summary, worker snapshot commit, and synthetic fixture path under `docs/release/production-readiness/v2-014/reviews/01-core/`.
- [ ] Commit only Plan 01 files and its evidence, then invoke Plan 02.
