# V2-071 Fulfilment Windows And Capacity Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Use `ponytail:ponytail` at `full` intensity before every design or coding decision. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the single-outlet Phase 1 delivery and optional pickup window contract without creating holds, a second capacity authority, or a transaction seam outside V2-068 `orderroot`.

**Architecture:** One deep `fulfilmentwindows` module owns deterministic time/capacity rules, versioned future configuration, advisory reads, stable slot facts, and immutable booking snapshots. V2-068 alone owns capacity booking/release writes inside the order-root transaction. Product work lands before the shared contract and runtime integration worktrees so OpenAPI, generated clients, SQLC output, route records, and central wiring remain collision-free.

**Tech Stack:** Go 1.26.4 standard `time` package, Huma v2, chi v5, pgx v5, goose v3, Postgres 16.8 forced RLS, V2-004 idempotency/audit/problem foundations, Redocly, openapi-typescript, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Authority And Precedence

1. The active source of truth is `docs/specs/V2-071-scheduled-delivery-windows-and-capacity.md`, read with `docs/specs/00-phase1-workflow-map.md`, `docs/agent-guides/v2-foundation-spec-usage.md`, and `docs/plans/phase1-architecture-hardening/00-plan-index.md`.
2. V2-068 owns every order-root transaction and every booking/counter write. V2-071 supplies deterministic rules and window persistence but never accepts a caller transaction.
3. V2-003 supplies legal lifecycle decisions. Until its data-only contract merges, it is a forbidden unmerged dependency rather than a source file to copy.
4. `docs/plans/V2-033/**` is a structural planning example only. None of its parser assumptions, files, migrations, or implementation details apply here.
5. If this plan conflicts with the active V2-071 spec, stop the affected slice, follow the spec, correct this plan on the same draft PR, and rerun its paired review.

## Current Implementation Evidence And Gaps

- Local `main` at planning start contains V2-004, V2-024, V2-026, V2-029, V2-032, and V2-050 foundations.
- No committed `services/core/internal/fulfilmentwindows`, `services/core/internal/orderroot`, `fulfilment_window_*` table, V2-071 route, generated client operation, capability, problem registration, or V2-071 gate exists.
- V2-003 has unmerged plans and an evolving untracked `orderlifecycle` package in another worktree. Do not import or copy it.
- V2-014, V2-028, and V2-068 are specification-only on the planning baseline. V2-016 has only its app/runtime foundation shell.
- V2-068 order-bound integration and quote-backed customer route behavior are blocked until their published contracts merge. Plans 01 through 06 publish V2-071-owned facts without consuming unmerged branches.
- `repo:docs` and `repo:spec` are baseline wrappers, not semantic plan validators. Passing them is necessary evidence, not proof of plan correctness.

## Foundation Usage Evidence

- Owning product/spec slice: V2-071 fulfilment windows and capacity.
- API/runtime/RLS/idempotency/audit/problem envelope: V2-004.
- Auth/capability/object authorization: V2-026.
- `/v1`, route lifecycle, OpenAPI, generated clients, compatibility gates: V2-050.
- Release evidence and repository gates: V2-001.
- Transaction owner and booking/counter writer: V2-068 `orderroot`.
- Lifecycle legality: V2-003 data-only decisions.
- Serviceability input: V2-014 trusted decision/version; pickup bypasses delivery serviceability.
- Read-only consumers: V2-016 `picking_release_at`, V2-028 immutable delivery-window snapshot.
- Forbidden/deferred: V2-048, PhonePe, temporary holds, hold confirmation/expiry/reapers, waitlists, priority/surge capacity, subscriptions, route optimization, batching, 3PL, multi-outlet pooling, manual dispatch, live POS/ERP, Frappe/ERPNext/POSNext, and automatic reconciliation.
- Existing files extended: V2-004 tenant transaction/idempotency/audit/problem modules, V2-026 capability guards, V2-050 route/OpenAPI/client gates.
- New foundation introduced: No.

## Reserved Ownership

The reservation in `docs/plans/phase1-architecture-hardening/00-plan-index.md` is authoritative:

| Surface | Exclusive owner |
| --- | --- |
| V2-071 product code | `services/core/internal/fulfilmentwindows/**` |
| Stable fixtures | `services/core/internal/fulfilmentwindows/testdata/**` |
| V2-071 migration | `services/core/migrations/202607200071_v2_071_fulfilment_windows.sql` |
| V2-068 transaction integration | `services/core/internal/orderroot/**` in the V2-068 worktree |
| Contract integration | `services/core/internal/api/{route_record,openapi}.go`, their tests, `services/core/internal/apiversioning/**`, `scripts/repo/api-gate*`, `packages/api-contracts/**`, and generated TypeScript client artifacts |
| Runtime integration | `services/core/cmd/core/**`, `services/core/internal/httpserver/**`, shared problem/authz/ratelimit/jobs/observability, shared DB query/SQLC output, and runtime smoke tooling |

- No product slice edits `services/core/sqlc.yaml`, `services/core/internal/db/queries/**`, `services/core/internal/db/*sql.go`, central route records, OpenAPI snapshots, or generated clients.
- `202607200071` is the only V2-071 migration identifier. Re-scan every worktree immediately before implementation and merge because the current DB gate does not detect duplicate goose versions.
- The migration owns `fulfilment_window_template`, `fulfilment_window_slot`, `fulfilment_window_booking`, and `fulfilment_window_event`. Booking writes remain private to V2-068 even though the schema belongs to V2-071.
- The current architecture-hardening table does not reserve the API/production gate scripts, `ratelimit`, or V2-071 evidence directory. Before Plan 01 starts, its owner must reserve the disjoint exact review-evidence paths named in Plans 02/04/06/08/10/12/13. Before Plan 09 or 11 starts, its owning integration maintainer must also reserve every exact script/runtime/dashboard/alert/evidence path named there. Both amendments must merge and active worktrees must be re-scanned; until then the affected paths/plans are forbidden and blocked.

## Published Contract Vocabulary

### Guards

```text
fulfilment_windows.delivery.enabled=false
fulfilment_windows.pickup.enabled=false
fulfilment_windows.operator_config.enabled=false
```

These are V2-071-owned local guards. They do not use or depend on V2-048. Disabling admission/configuration never blocks accepted-booking reads, exact-once release, audit, or recovery.

### Capabilities

```text
fulfilment_windows.customer.read
fulfilment_windows.operator.read
fulfilment_windows.operator.close
fulfilment_windows.owner.configure
```

Customer reads additionally require own-quote object authorization. Operator/owner actions derive tenant/store/outlet from trusted session assignment; request bodies never supply trusted scope.

### Operations, idempotency, rate limits, and audit

| Method/path | Operation ID | Capability | Idempotency scope | Rate policy | Audit event |
| --- | --- | --- | --- | --- | --- |
| `GET /v1/customer/fulfilment-windows` | `listCustomerFulfilmentWindows` | `fulfilment_windows.customer.read` | none | `customer.fulfilment_windows.read` | none |
| `GET /v1/operator/fulfilment-window-templates` | `listOperatorFulfilmentWindowTemplates` | `fulfilment_windows.operator.read` | none | `operator.fulfilment_window_templates.read` | none |
| `POST /v1/operator/fulfilment-window-templates` | `createOperatorFulfilmentWindowTemplate` | `fulfilment_windows.owner.configure` | `operator.fulfilment_window_templates.create` | `operator.fulfilment_window_templates.create` | `fulfilment_window.template_version_created` |
| `GET /v1/operator/fulfilment-windows` | `listOperatorFulfilmentWindows` | `fulfilment_windows.operator.read` | none | `operator.fulfilment_windows.read` | none |
| `POST /v1/operator/fulfilment-windows/{slot_id}/close` | `closeOperatorFulfilmentWindow` | `fulfilment_windows.operator.close` | `operator.fulfilment_windows.close` | `operator.fulfilment_windows.close` | `fulfilment_window.slot_closed` |

No V2-071 action is a V2-026 step-up action because the accepted spec does not require one. Do not invent a protected-action row.

### Stable problems

```text
fulfilment_window.disabled
fulfilment_window.pickup_disabled
fulfilment_window.quote_stale
fulfilment_window.unserviceable
fulfilment_window.full
fulfilment_window.cutoff_passed
fulfilment_window.version_conflict
fulfilment_window.closed
fulfilment_window.outside_booking_horizon
fulfilment_window.confirmed_orders_present
```

After trusted scope/shape validation, admission rejection precedence is: guard/mode disabled, quote/serviceability mismatch, outside horizon, closed state, version conflict, cutoff reached, then capacity full. Closing an already changed slot therefore returns `closed`; a still-open version mismatch returns `version_conflict`.

`slot_version` is a structural version. Configuration, close, retime, or mode/state changes increment it; booking/release counter-only writes do not. Two orders quoted against the same structural version can therefore serialize at the slot lock and the last-capacity loser deterministically reaches `fulfilment_window.full`.

### Stable facts and fixture

`services/core/internal/fulfilmentwindows/testdata/v2_071_policy_cases.json` publishes:

- `WindowSnapshot`: slot id/version, outlet-local service date, UTC start/end, mode, capacity, cutoff, `picking_release_at`, state, and safe display label.
- `AdmissionFacts`: trusted quote/slot/mode/serviceability/guard facts plus server time after the slot lock.
- `AdmissionDecision`: accepted or one exact problem code plus safe `current_facts` for stale/unserviceable selection recovery.
- `ReleaseFacts`: booking state plus one V2-003-approved release reason.
- `ReleaseDecision`: decrement once or replay as a no-op.

V2-003, V2-016, V2-028, and V2-068 consume only these merged data facts/fixtures. They do not import another worktree.

## Transaction, Security, Privacy, And Failure Invariants

```text
V2-004 idempotency record
-> quote or existing order root
-> fulfilment window slot
-> listing stock accounts in ascending listing_id
-> order, booking, and commitment child rows
```

- V2-068 starts, commits, and rolls back the transaction. No public V2-071 method accepts `db.Tx`, a repository, query object, or lock token.
- Final admission uses server time after locking the selected slot `FOR UPDATE` and rechecks mode, version, horizon, cutoff, state, and capacity.
- Slot counters satisfy `0 <= booked_count <= capacity`; delivery and pickup always use distinct rows.
- One order has one unique booking. Release changes `active -> released` and decrements its slot only when the booking update returns a row.
- Configuration cannot reduce capacity below `booked_count`, replace a booked slot's immutable time/mode, or mutate an existing booking snapshot.
- Closing sets `cutoff_at` to the earlier of its existing value and database time, increments structural slot version, and leaves bookings/counters unchanged. `confirmed_orders_present` is reserved for destructive retime/mode/removal or below-floor capacity edits, not close.
- Exact idempotency replay returns the stored successful response; conflicting fingerprints fail closed; identical keys remain tenant-separated.
- No provider/internal HTTP call occurs while order-root locks are held.
- Logs, metrics, audit, and fixtures contain synthetic UUIDs and safe reason codes only—never address, phone, coordinates, customer identity, quote payload, or raw idempotency key.
- Rollback is expand-only. Disabling guards stops new actions but preserves accepted bookings, safe reads, expiry/cancellation release, audit, and recovery.

## Mandatory Execution And Review Protocol

- [ ] Use `using-git-worktrees`, `ponytail:ponytail` (`full`), `test-driven-development`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review` for every implementation slice.
- [ ] Use `codebase-design` to keep the external module interface deep and transaction-free.
- [ ] Use `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, and `zapna-idempotency-pattern` where named by the slice.
- [ ] Use `zapna-pii-scrubber-india` for HTTP, audit, logs, metrics, runbooks, fixtures, and evidence.
- [ ] Record every command, exit code, pass/fail summary, and artifact path. A missing Postgres role, unmerged V2-003/V2-014/V2-068 contract, staging endpoint, dashboard export, or reviewer verdict is a blocker, never a pass.
- [ ] Every implementation slice is followed immediately by its paired read-only review. Do not start a dependent slice until the prior review records `APPROVE_SLICE_SCOPE`.
- [ ] Required implementation review uses independent GPT-5.6 Luna reviewer(s), reasoning `high`; use `xhigh` for RLS, migrations, transaction/idempotency composition, privacy, concurrency, and production-readiness gates.
- [ ] Reviews use `zapna-slice-review-verdict` and emit both `slice_scope_verdict` and `production_readiness_verdict`. Only Plan 13 may return `APPROVE_PRODUCTION_READY`.
- [ ] Fix valid P0–P2 findings with TDD, rerun verification, and rerun independent review. When a failure class repeats, use `review-failure-invariants` and strengthen the plan plus an executable invariant before another patch.

## Single Draft PR Workflow

- [ ] Create one implementation worktree from the accepted planning commit on branch `codex/v2-071-fulfilment-windows`.
- [ ] Plan 01 opens one draft PR to `main`. Product plans 01–06 use that PR only.
- [ ] Plan 07 executes only in the V2-068 order-root worktree after the V2-071 rule contract merges.
- [ ] Plans 09 and 11 execute only in the designated contract-integration and runtime-integration worktrees after every consumed product contract merges.
- [ ] Never copy files or generated output between unmerged worktrees. Exchange only merged commits and published fixtures.
- [ ] Keep every PR draft while its paired review is blocked. No plan auto-merges or self-approves production readiness.

## Split Triggers

Stop and add a separately reviewed slice before execution when:

- a task crosses another reserved ownership path;
- a required dependency exists only in an unmerged worktree;
- the slice cannot be implemented, verified, and committed in one focused session;
- a new worker, provider, cache, hold, generated client, persistence model, or public route is proposed outside this index;
- a repeated review finding shows that an invariant or verifier is incomplete.

## Ordered Plan Pairs And Parallelism

| Order | Implementation | Paired review | Dependency and concurrency |
| --- | --- | --- | --- |
| 01–02 | Pure time/capacity/release rules and fixture | Rule/interface review (`high`) | Runs immediately and independently |
| 03–04 | Reserved schema, forced RLS, Postgres store | Migration/RLS review (`xhigh`) | Starts after 02; can overlap unrelated product slices |
| 05–06 | Advisory/configuration behavior and unregistered HTTP adapters | Auth/idempotency/privacy review (`xhigh`) | Depends on 03 |
| 07–08 | V2-068 private booking/counter transaction integration | Transaction/concurrency review (`xhigh`) | Separate V2-068 worktree; requires merged 01, V2-003, V2-014, and V2-068 base contract |
| 09–10 | Route/OpenAPI/generated-client contract integration | Contract/source-truth review (`high`) | Separate integration worktree; requires merged 05 and stable V2-068 selection DTO |
| 11–12 | Runtime wiring, guards, capabilities, observability, rollback | Security/operations review (`xhigh`) | Separate integration worktree; requires 07 and 09 |
| 13 | Independent production-readiness verdict | Final verdict only | Requires all paired approvals and operational evidence |

Plans 01 and unrelated V2-003/V2-014/V2-068 rule/design work may run concurrently in disjoint worktrees. Plans 03 and 05 own only V2-071 paths. Plans 07, 09, and 11 are sequential integration gates because they edit reserved shared surfaces.

## Coverage Matrix

| V2-071 requirement | Owning plans |
| --- | --- |
| Asia/Kolkata, two-hour windows, today/tomorrow, cutoff, after-hours preorder, picking release | 01–02 |
| Templates, slots, bookings, events, constraints, forced RLS, tenant/outlet isolation | 03–04 |
| Advisory customer/operator reads, versioned future configuration, pickup toggle, close behavior | 05–06 |
| Atomic booking/release, lock order, last capacity, rollback, exact-once release | 07–08 |
| Five routes, no hold routes, OpenAPI, generated clients, compatibility | 09–10 |
| Capabilities, local guards, problem envelope, central wiring, metrics, runbook, rollback drills | 11–12 |
| Full verification and independent production verdict | 13 |

## Reusable Implementation Prompt

```text
Implement only V2-071 Plan NN in the worktree named by Plan 00.
Read AGENTS.md, the active V2-071 spec, v2-foundation-spec-usage.md, phase1-architecture-hardening/00-plan-index.md, Plan 00, the named implementation plan, and its paired review.
Use codebase-memory-mcp before text search. Use ponytail full and stop at the first existing/stdlib/native solution that satisfies the spec.
Use TDD, the mandatory technology skills, fresh verification evidence, and one scoped commit.
Do not import unmerged worktrees, edit another reservation, expose a transaction-bound fulfilmentwindows method, or create holds.
Push the existing draft PR, then run read-only GPT-5.6 Luna review. Do not start a dependent plan until APPROVE_SLICE_SCOPE.
```

## Reusable Review Prompt

```text
Review V2-071 Plan NN against AGENTS.md, the active V2-071 spec, Plan 00, the slice plan, merge-base diff, and fresh verification evidence.
Use zapna-slice-review-verdict. This is production-risk review, not style review.
Reviewers are read-only. Use GPT-5.6 Luna high; use xhigh for RLS, migrations, transaction/idempotency, privacy, concurrency, or readiness.
Return findings first with P0-P3, file/line, failure class, evidence, required invariant, slice_scope_verdict, and production_readiness_verdict.
Classify each blocker as slice_owned, inherited_global, external_evidence, or future_full_spec_gate.
Conditional approval is a block. Valid P0-P2 findings require TDD repair, fresh verification, and fresh independent review.
```

## Final Verification For The Implemented Plan Set

```powershell
corepack enable
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm install --frozen-lockfile
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
go test ./internal/fulfilmentwindows -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { Pop-Location; throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/fulfilmentwindows ./internal/orderroot ./internal/db -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test -race ./internal/fulfilmentwindows ./internal/orderroot -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm storefront-api:usage --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:observability -- --spec V2-071 --report json --out docs/release/production-readiness/v2-071/evidence/observability-gate.json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:security -- --spec V2-071 --report json --out docs/release/production-readiness/v2-071/evidence/security-gate.json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:typecheck --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:test:unit --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm launch:smoke -- --spec V2-071 --window v2-071-staging-candidate-001 --env staging --mode fulfilment-window-last-capacity --actor-role role:sre_oncall --request-id req_v2_071_capacity_001
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm launch:smoke -- --spec V2-071 --window v2-071-staging-candidate-001 --env staging --mode fulfilment-window-rollback --actor-role role:sre_oncall --request-id req_v2_071_rollback_001
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm production-readiness:pack -- --spec V2-071 --out docs/release/production-readiness/v2-071/reviewer-packet.md
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:production-ready -- --spec V2-071 --packet docs/release/production-readiness/v2-071/reviewer-packet.md --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Expected: every command exits `0` in a fully provisioned environment. Missing Postgres/staging/observability/reviewer evidence remains an explicit blocker. The implementation is not production ready until Plan 13 independently records `APPROVE_PRODUCTION_READY`.

## Acceptance Criteria

- [ ] Every active spec requirement maps to one primary implementation/review pair.
- [ ] Every product slice owns disjoint paths and the single reserved migration.
- [ ] Shared/generated files appear only in later integration plans.
- [ ] No unmerged worktree is a dependency, no unfinished business behavior is hidden in integration, and no public hold route exists.
- [ ] Each task names exact paths, skills, commands, expected outcomes, dependencies, rollback, and evidence.
- [ ] Production readiness remains blocked until Plan 13's independent verdict.
