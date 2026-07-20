# V2-071 Runtime, Security, Observability, And Rollback Integration Plan

> **For agentic workers:** Execute only in the designated runtime-integration worktree. Use `ponytail:ponytail` full; extend existing runtime authorities.

**Goal:** Register the reviewed handlers, capabilities, local guards, stable problems, rate limits, audit/metrics, and operational evidence needed to run and safely disable V2-071.

**Bounded scope:** This is wiring and operations only. It may edit the shared runtime reservation after Plans 08 and 10 merge. It must not add business decisions, booking/counter SQL, a worker, persistence model, API schema, generated client, or unfinished product behavior.

**Architecture:** Existing `cmd/core`, `httpserver`, `api`, `authz`, `ratelimit`, `observability`, and audit foundations adapt the merged deep module. Route records remain the contract source. V2-071 guards are local configuration, not V2-048 flags. Rollback disables new admission/configuration while accepted booking read/release remains operable.

**Tech Stack:** Go 1.26.4, chi v5/Huma v2, existing authz/rate/problem/observability packages, Node/TypeScript repository gates, staging smoke tooling.

---

## Merge Gates, Foundations, And Skills

- Merged Plans 05/06 product handlers, 07/08 orderroot behavior, and 09/10 API contract.
- Merged architecture-hardening amendment reserving every exact shared path below to this single runtime worktree.
- Merged V2-004/V2-026/V2-050 foundations. No worktree copying.
- Owning specs: V2-071 behavior, V2-004 runtime/idempotency/audit/problem/RLS, V2-026 authz, V2-050 API lifecycle, V2-001 release evidence.
- Required skills: `using-git-worktrees`, `ponytail:ponytail`, `codebase-design`, `test-driven-development`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, `requesting-code-review`.
- Forbidden: V2-048 SDK/flags/kill switches, shared job registration unless measured work requires an accepted follow-up, holds/reapers, and new observability/auth/rate/problem clients.

## Exact Owned Integration Surfaces

Modify/create exactly:

- `services/core/cmd/core/main.go`
- `services/core/cmd/core/main_test.go`
- create `services/core/cmd/core/fulfilment_windows_runtime.go`
- create `services/core/cmd/core/fulfilment_windows_runtime_test.go`
- `services/core/internal/httpserver/listener_router.go`
- `services/core/internal/httpserver/route_authorization.go`
- `services/core/internal/httpserver/route_controls.go`
- create `services/core/internal/httpserver/fulfilment_windows_route_test.go`
- `services/core/internal/api/problem.go` and `problem_test.go`
- `services/core/internal/authz/capability.go` and `capability_test.go`
- `services/core/internal/ratelimit/policy.go` and `ratelimit_test.go`
- create `services/core/internal/observability/fulfilment_windows.go`
- create `services/core/internal/observability/fulfilment_windows_test.go`
- `scripts/launch/smoke.ts` and `scripts/launch/smoke.test.mjs`
- `scripts/repo/observability-gate.ts` and `scripts/repo/observability-gate.test.mjs`
- `tools/gate-runner/src/security-gate.mjs` and `tools/gate-runner/src/security-gate.test.mjs`
- `tools/gate-runner/src/security-cli.mjs`
- `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`, and `scripts/repo/production-readiness.test.mjs`
- `scripts/repo/production-readiness-evidence.ts` and `scripts/repo/production-readiness-evidence.test.mjs`
- create `scripts/repo/fixtures/v2-071-runtime-verification.commands.json`
- create `docs/release/production-readiness/v2-071/runbook.md`
- create `docs/release/production-readiness/v2-071/rollback-drill.md`
- create `docs/release/production-readiness/v2-071/observability-dashboard.json`
- create `docs/release/production-readiness/v2-071/alert-rules.yaml`
- create `docs/release/production-readiness/v2-071/evidence/verification-commands.json`
- create `docs/release/production-readiness/v2-071/evidence/observability-gate.json`
- create `docs/release/production-readiness/v2-071/evidence/security-gate.json`
- create `docs/release/production-readiness/v2-071/evidence/last-capacity.v2-071-staging-candidate-001.json`
- create `docs/release/production-readiness/v2-071/evidence/rollback.v2-071-staging-candidate-001.json`

Do not edit OpenAPI/generated/SQLC/product/orderroot/migration files here. Record every resolved path before editing; stop if a path belongs to another active integration worktree.

## Published Runtime Facts

Register the exact Plan 00 guards, capabilities, operation rate policies, audit events, idempotency scopes, and ten stable problems.

Metrics (names stable; allowed labels in braces):

```text
fulfilment_window_advisory_requests_total{mode,result}
fulfilment_window_admission_rejections_total{reason}
fulfilment_window_booked_count{mode}
fulfilment_window_capacity_release_total{reason}
fulfilment_window_config_mutations_total{action,result}
fulfilment_window_materialization_failures_total
```

No tenant/outlet/slot/order/quote/customer/idempotency value is a metric label. Traces/logs carry safe correlation and reason codes only. Dashboard/runbook queries must alert on sustained advisory/materialization errors, abnormal full/cutoff rejection changes, release failures, counter invariant violations, and idempotency/audit failures without exposing PII.

Runtime configuration is exactly:

```go
type FulfilmentWindowGuards struct {
    DeliveryEnabled       bool
    PickupEnabled         bool
    OperatorConfigEnabled bool
}
```

Missing environment variables resolve to `false`. The observer accepts only enum-validated `mode`, `result`, `reason`, and `action` values and rejects all other labels.

## Tasks

### Task 1: Fail-closed capability and problem registration

- [ ] RED tests for all four capabilities, role/outlet assignment, customer own-quote predicate, unregistered capability denial, and body-scope injection.
- [ ] Register capabilities in the existing V2-026 authority; do not invent step-up because the spec has none.
- [ ] RED tests then register all ten stable problems in the V2-004 envelope with stable HTTP status, retryability, safe detail, and correlation semantics.

### Task 2: Local guards and rate policies

- [ ] Add typed startup configuration for exactly the three Plan 00 guards, explicit secure defaults, environment parsing tests, and configuration inventory evidence.
- [ ] Delivery/pickup false blocks new respective advisory/admission; operator config false blocks template/close mutations.
- [ ] Prove accepted booking reads and V2-003 legal releases bypass those admission/config guards.
- [ ] Register the five exact rate policy names using the existing middleware. Tests prove tenant/actor separation and fail-closed missing policy.

### Task 3: Construct and register five routes

- [ ] Build the merged store/service/handler adapters in current `cmd/core`.
- [ ] Route the two POST handlers through Plan 05's transaction-aware path without ordinary `idempotency.Middleware`; GETs retain normal read middleware. Route tests prove exactly one begin and exact replay after ambiguous commit.
- [ ] Register exactly the five route-record-backed handlers in `httpserver`; route inventory tests compare method/path/operation/auth/rate/idempotency to canonical records.
- [ ] Prove unauthenticated, wrong-role, wrong-outlet, cross-tenant, stale quote, malformed body, missing/conflicting key, and guard-disabled paths return stable problems.
- [ ] Prove there is no hold route and no handler performs final order admission.

### Task 4: Audit, metrics, privacy, and failure injection

- [ ] Wire the two mutation audit event names through the existing audit writer in the same transaction.
- [ ] Add the six metrics through the existing registry; bounded label tests reject arbitrary values/high-cardinality labels.
- [ ] Adapt Plan 07's post-commit `CapacityObservation`; never emit admitted/released metrics before commit. Exporter failure is recorded by the existing observability health path and does not reverse committed business state.
- [ ] Failure-injection tests cover database, audit, metrics exporter, idempotency, and downstream cancellation/release behavior. Metrics/export failure follows the repository's accepted fail/open semantics without corrupting business state.
- [ ] Scan logs, traces, metrics, audit fixtures, problem bodies, and evidence for phone/address/coordinates/customer identity/raw token/raw idempotency key.

### Task 5: Operational runbook and rollback drills

- [ ] Create `docs/release/production-readiness/v2-071/runbook.md` with owners, dashboards/alerts, counter invariant query, idempotency recovery, stuck materialization response, safe release recovery, incident escalation, and evidence links.
- [ ] Create the exact dashboard JSON and alert-rules YAML from the six published metrics; gate tests require bounded labels, thresholds/windows, owner, severity, runbook link, and synthetic fixture evaluation.
- [ ] Create `docs/release/production-readiness/v2-071/rollback-drill.md` and execute in staging:
  1. seed an accepted delivery booking and a legal release candidate;
  2. disable delivery/operator config guards;
  3. prove new delivery admission/configuration fails;
  4. prove customer delivery advisory remains blocked while accepted-booking/operator-safe reads and exact-once lifecycle release still work;
  5. re-enable and prove recovery without counter drift.
- [ ] Use synthetic UUIDs and record environment, UTC timestamps, actor role, request IDs, before/after counter query, command exit codes, and artifact locations.
- [ ] Database rollback is expand-only: do not run down migration while bookings exist. Forward disable/redeploy is the release rollback.
- [ ] Add RED gate tests then register V2-071-owned paths, required evidence commands, reviewer packet fields, two allowed verdicts, and fail-closed missing evidence in the existing production-readiness pack/gate. Prove V2-071 never renders or validates a V2-001 packet.
- [ ] Extend `security-cli.mjs` and `scripts/launch/smoke.ts` with tested atomic `--out` JSON writing. Extend `production-readiness-evidence.ts` with tested `run-manifest` and `validate` CLI modes for `verification-command-evidence.v1`, exact V2-071 command membership, reviewed-checkout binding, per-command exit code/time/artifact hashes, duplicate rejection, privacy validation, and caller-selected artifact root.

### Task 6: Pin the implementation and run evidenced verification

- [ ] Stage only runtime/gate code, excluding `docs/release/production-readiness/v2-071/evidence/**`, and commit `feat(v2-071): wire fulfilment windows runtime`.
- [ ] Set `REVIEWED_CHECKOUT_SHA` to that immutable commit. Any repair creates a new implementation commit, discards the old ledger, and reruns every command.
- [ ] Encode the following exact entries in `scripts/repo/fixtures/v2-071-runtime-verification.commands.json`. The runner is the sole executor and records success or failure before returning the entry's exit code.

| ID | cwd | environment | executable and argv | artifact |
| --- | --- | --- | --- | --- |
| `go-unit` | `services/core` | none | `go test ./internal/fulfilmentwindows ./internal/orderroot ./internal/httpserver ./internal/api ./internal/authz ./internal/ratelimit ./internal/observability -count=1` | captured stdout/stderr |
| `go-integration` | `services/core` | `ZAPNA_REQUIRE_INTEGRATION_DB=1`; inherit required `ZAPNA_TEST_DATABASE_URL` | `go test -v -tags=integration ./internal/fulfilmentwindows ./internal/orderroot ./internal/httpserver ./internal/db -count=1` | captured stdout/stderr |
| `go-race` | `services/core` | none | `go test -race ./internal/fulfilmentwindows ./internal/orderroot ./internal/httpserver -count=1` | captured stdout/stderr |
| `observability` | repository root | none | `corepack pnpm repo:observability -- --spec V2-071 --report json --out {artifact_root}/observability-gate.json` | `observability-gate.json` |
| `security` | repository root | none | `corepack pnpm repo:security -- --spec V2-071 --report json --out {artifact_root}/security-gate.json` | `security-gate.json` |
| `typecheck` | repository root | none | `corepack pnpm repo:typecheck --report json` | captured stdout/stderr |
| `unit-suite` | repository root | none | `corepack pnpm repo:test:unit --report json` | captured stdout/stderr |
| `last-capacity-smoke` | repository root | none | `corepack pnpm launch:smoke -- --spec V2-071 --window v2-071-staging-candidate-001 --env staging --mode fulfilment-window-last-capacity --actor-role role:sre_oncall --request-id req_v2_071_capacity_001 --out {artifact_root}/last-capacity.json` | `last-capacity.json` |
| `rollback-smoke` | repository root | none | `corepack pnpm launch:smoke -- --spec V2-071 --window v2-071-staging-candidate-001 --env staging --mode fulfilment-window-rollback --actor-role role:sre_oncall --request-id req_v2_071_rollback_001 --out {artifact_root}/rollback.json` | `rollback.json` |
| `diff-check` | repository root | none | `git diff --check` | captured stdout/stderr |

Expected: each manifest entry exits `0`, V2-071 is selected rather than fallback, no required test is skipped, and JSON/staging artifacts are linked. Missing staging, dashboards, runtime roles, or gate support blocks completion.

Pin the immutable implementation tree and invoke the sole execution path:

```powershell
$env:REVIEWED_CHECKOUT_SHA=(git rev-parse HEAD).Trim()
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
node --experimental-strip-types scripts/repo/production-readiness-evidence.ts run-manifest --spec V2-071 --reviewed-checkout-sha $env:REVIEWED_CHECKOUT_SHA --manifest scripts/repo/fixtures/v2-071-runtime-verification.commands.json --artifact-root docs/release/production-readiness/v2-071/evidence --out docs/release/production-readiness/v2-071/evidence/verification-commands.json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
node --experimental-strip-types scripts/repo/production-readiness-evidence.ts validate --spec V2-071 --reviewed-checkout-sha $env:REVIEWED_CHECKOUT_SHA --input docs/release/production-readiness/v2-071/evidence/verification-commands.json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

The `run-manifest` mode launches each entry in its declared process with explicit cwd/environment, captures timestamps/output/exit code, writes the ledger atomically **even on failure**, stops after the failed entry, and returns the same exit code. It rejects a missing DSN rather than skipping. Final validation fails until every entry is present once with exit code `0`, fresh timestamps, the same reviewed checkout SHA, and existing hashed artifacts.

### Task 7: Commit immutable evidence and request Plan 12

- [ ] After Task 6 passes, stage only the exact dashboard/alert/runbook/drill/evidence files and commit `chore(v2-071): record fulfilment window evidence`.
- [ ] Record `CANDIDATE_SHA=HEAD` outside the ledger. The pack/gate must prove `REVIEWED_CHECKOUT_SHA` is an ancestor and the diff to `CANDIDATE_SHA` contains only the exact immutable evidence files from this plan with matching hashes; the ledger never embeds its own final commit SHA.
- [ ] Request independent xhigh Plan 12. Do not call the system production ready.

## Acceptance Criteria

- [ ] Exactly five routes are live through existing runtime authorities.
- [ ] Capabilities, problems, guards, rate limits, idempotency, audit, and metrics are fail-closed and privacy-safe.
- [ ] Rollback blocks new actions without stranding accepted bookings or releases.
- [ ] Staging/concurrency/observability/security evidence is executable and linked.
- [ ] No business behavior, second authority, V2-048 dependency, worker, hold, or shared contract drift is hidden here.
