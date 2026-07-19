# V2-003 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the V2-003 Phase 1 order-lifecycle policy as a pure, deterministic Go module and publish executable integration contracts without creating a second order transaction authority.

**Architecture:** `services/core/internal/orderlifecycle` is a deep rule module with focused pure functions: immutable order facts plus a typed operation produce a deterministic decision or customer-safe projection. It has no umbrella dispatcher or framework. V2-068 remains the only `orderroot` implementation and the sole owner of transactions, locks, persistence, idempotency completion, stock/window changes, refund obligations, audit, outbox, and runtime wiring.

**Tech Stack:** Go 1.26.4, standard-library `testing`, JSON fixtures, existing V2-004/V2-026/V2-050 foundations, PowerShell verification.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `writing-plans`
- `using-git-worktrees`
- `codebase-design`
- `dispatching-parallel-agents`
- `verification-before-completion`

Ponytail applies to the complete plan set: prefer focused functions, existing foundation vocabulary, standard-library tests, and the minimum disjoint files required by the canonical spec. Do not add umbrella dispatch, one-implementation interfaces, speculative extension points, or parallel authorities.

## Source Authority

- Canonical spec: `docs/specs/V2-003-reservation-saga.md`
- Canonical spec SHA-256: `2C7E3290A2D7EB953FB842AC9A469DA1EE8919B87C5408CC0346B2BFAB44CAF8`
- Planning base commit: `dacea919fb5545923ec303a31225bc8074c8ad6c`
- Foundation guide: `docs/agent-guides/v2-foundation-spec-usage.md`
- Workflow map: `docs/specs/00-phase1-workflow-map.md`
- Legacy `specs/V2-003-reservation-saga.md` is not implementation authority.

If the canonical spec hash changes, stop before implementation, review the diff, and update this complete plan set before continuing.

## Foundation Usage Evidence

- Owning product/spec slice: V2-003 order lifecycle.
- API/runtime/RLS/idempotency owner: V2-004.
- Auth/capability/audit owner: V2-026.
- Route/OpenAPI/generated-client owner: V2-050.
- Repo/release evidence owner: V2-001.
- Atomic order-root transaction owner: V2-068.
- Payment verification/execution owner: V2-012.
- Picker task owner: V2-016.
- Delivery task owner: V2-028.
- Refund eligibility/allocation owner: V2-038.
- Completion-invoice consumer: V2-040.
- Window policy and immutable booking facts owner: V2-071.
- New foundation introduced: No.

## Forbidden Dependencies

- V2-048 feature-flag SDKs, admin APIs, experiment scaffolding, or kill-switch platform.
- Reservation sessions, temporary stock/capacity holds, hold confirmation, or reapers.
- PhonePe, generic payment-provider abstractions, settlement, payout, wallet, or Zapna money custody.
- Substitutions, barcode/scale evidence, offline mutations, route optimization, batching, 3PL, live tracking, OTP/media proof, or POS/ERP runtime.
- Direct imports from `internal/api`, `internal/httpserver`, `internal/jobs`, `internal/db`, `internal/idempotency`, `internal/audit`, `internal/webhooks`, `internal/storepayments`, `internal/refundintents`, `internal/picking`, `internal/deliverytasks`, `internal/fulfilmentwindows`, or `internal/orderroot`.

## Exact File Reservations

| Plan | Owned implementation paths |
|---|---|
| 01 | `services/core/internal/orderlifecycle/doc.go`, `facts.go`, `states.go`, `decision.go`, `problems.go`, `guards.go`, and same-name `_test.go` files |
| 03 | `services/core/internal/orderlifecycle/payment.go`, `cancellation.go`, their tests, `testdata/payment/**` |
| 05 | `services/core/internal/orderlifecycle/picking.go`, its tests, `testdata/picking/**` |
| 07 | `services/core/internal/orderlifecycle/fulfilment.go`, `projection.go`, `reorder.go`, their tests, `testdata/fulfilment/**` |
| 09 | `services/core/internal/orderlifecycle/contract_test.go`, `architecture_test.go`, `testdata/handoff/**` |

Each implementation plan owns only its explicitly named `verification-commands.json` in `docs/release/production-readiness/v2-003/reviews/<slice>/`. Each paired review owns only the exact review and finding-resolution files listed in that review plan. Reviewers never patch implementation or an implementation plan's verification record.

## Shared And Generated Files Reserved For Later Integration

V2-003 implementation slices must not edit:

- `services/core/migrations/**`
- `services/core/internal/api/**`
- `services/core/internal/httpserver/**`
- `services/core/internal/jobs/**`
- `services/core/internal/observability/**`
- `services/core/internal/db/**`
- `services/core/cmd/core/**`
- `services/core/sqlc.yaml` or generated SQLC output
- `packages/api-contracts/**`
- `packages/api-client-ts/**`
- route/OpenAPI snapshots or global guard registries
- global gate scripts or job registration

V2-003 reserves no migration. `202607200068_v2_068_order_root.sql` is a later V2-068 reservation and must be collision-checked again before that worktree starts.

## Canonical Decisions

- Unpaid Razorpay expiry ends in terminal `payment_expired`.
- Every-line unavailable ends in terminal `unable_to_fulfil`.
- COD and pay-at-pickup admission record `confirmed -> scheduled`.
- Verified capture before expiry records `awaiting_payment -> confirmed -> scheduled`.
- Successful picker claim records `scheduled -> picking`.
- The first successful line `Picked` records `first_picked_at`; cancellation is then rejected with `order.cancellation_window_closed`.
- Delivery rider claim records `packed -> rider_accepted`; start records `rider_accepted -> out_for_delivery`.
- Rider failure records terminal `delivery_failed`; V2-028 owns later return disposition/recovery and never reopens the V2-003 fulfilment state.
- Pickup readiness records `packed -> ready_for_pickup`; valid handoff records `ready_for_pickup -> collected`.
- Payment/refund projection remains orthogonal to canonical order state.

## Published Contract Names

### Domain problems

- `order.cancellation_window_closed`
- `order.action_disabled`

Reuse V2-004 codes for request validation, capability denial, object not found, expected-version conflicts, invalid transitions, and idempotency conflicts. Later V2-012 transport integration normalizes `payment_not_required` to `payment.not_required`.

### Later route capabilities

- `order.read`
- `order.cancel`
- `order.reorder`
- `order.operator.read`
- `order.payment_fact.apply`
- `order.fulfilment_fact.apply`

Customer routes use `customer_owns_order`; operator routes use `actor_outlet_matches_order`; internal fact routes use service identity plus `service_fact_matches_order_scope`. Routine customer cancel/reorder does not require step-up. Staff/system actions require controlled reasons and required audit.

### Guard ownership

- V2-068 exclusively owns admission and payment-mode guards.
- V2-016 owns picker release/action guards.
- V2-028 owns rider release/action guards.
- V2-003 accepts only resolved `CustomerCancelEnabled` and `ReorderEnabled` booleans.
- Accepted recovery/payment/fulfilment facts and safe reads bypass disabled new-action guards.

## Ordered Execution

1. Execute Plan 01, then Plan 02. No other implementation plan starts until Plan 02 emits `APPROVE_SLICE_SCOPE`.
2. Plans 03, 05, and 07 may then run concurrently from the accepted Plan 01 commit in separate worktrees because their files are disjoint.
3. Each implementation plan is immediately followed by its paired review; unresolved P0-P2 findings block merge.
4. Execute Plans 09-10 only after Plans 03-08 merge.
5. Execute Plan 11 last.

Suggested implementation branches:

- `codex/v2-003-contract`
- `codex/v2-003-payment`
- `codex/v2-003-picking`
- `codex/v2-003-fulfilment`
- `codex/v2-003-handoff`

No branch imports code or fixtures from another unmerged worktree.

## Mandatory Review Protocol

- Every implementation and review plan requires `ponytail:ponytail` at `full` intensity: reuse existing V2-004/V2-026/V2-050 patterns, use the Go standard library, introduce no new dependency or one-implementation interface, and implement only behavior required by the canonical spec.
- Every implementation slice uses `test-driven-development`, `golang-testing`, and `verification-before-completion`.
- Every slice receives independent `gpt-5.6 Luna` review: `high` normally; `xhigh` for money, refunds, auth, concurrency, or final review.
- Reviews lead with P0-P2 findings and classify each as `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`.
- Each review records merge-base SHA, head SHA, commands, exit codes, result summaries, artifacts, finding resolutions, `slice_scope_verdict`, and `production_readiness_verdict`.
- A repeated failure class invokes `review-failure-invariants` and requires a plan/invariant repair before further patching.
- Only `APPROVE_SLICE_SCOPE` allows the next dependent plan.
- All slice reviews must return `BLOCK_NOT_PRODUCTION_READY` until the later runtime/full-spec gates exist.

## Plan Set

| Order | Implementation | Paired review | Dependency |
|---|---|---|---|
| 01-02 | Lifecycle facts, states, decisions, problems, guards | Interface/state/authority review | V2-004/V2-026/V2-050 foundations read |
| 03-04 | Payment/refund facts, expiry, cancellation, late capture | Money/concurrency review | 01-02 approved |
| 05-06 | Picker claim, Picked/Unavailable, shortages, pack decisions | Picking/refund seam review | 01-02 approved |
| 07-08 | Delivery/pickup facts, projections, reorder eligibility | Fulfilment/privacy review | 01-02 approved |
| 09-10 | Cross-slice fixtures, forbidden imports, integration handoff | Architecture/security review | 03-08 approved |
| 11 | Independent slice and full-production gate review | Final verdict | 01-10 approved |

## Spec Coverage Matrix

| Requirement | Owning plan |
|---|---|
| Canonical states, immutable snapshots, typed facts, decisions, terminality | 01 |
| Ten-minute expiry, capture/expiry race, cancellation, late capture, refund projection | 03 |
| First-Picked race, partial/all unavailable, frozen fee, COD/pay-at-pickup due effects | 05 |
| Rider/pickup transitions, customer status/actions, history/detail projection, reorder eligibility, completion fact | 07 |
| Cross-spec handoffs, replay/conflict sequences, forbidden dependencies, capability/problem mapping | 09 |
| Complete spec/readiness evidence assessment | 11 |

Atomic persistence, RLS, idempotency completion, stock/window/refund obligation writes, API adapters, workers, OpenAPI, generated clients, and staging rollback remain explicit V2-068/dependent-spec full-production gates; they are not hidden implementation work in Plan 09.

## Verification

Per implementation slice:

```powershell
Push-Location services/core
$unformatted = Get-ChildItem ./internal/orderlifecycle -Filter *.go |
  ForEach-Object { gofmt -l $_.FullName }
if ($unformatted) { $unformatted; Pop-Location; exit 1 }
go test ./internal/orderlifecycle -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/orderlifecycle
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
```

Final pure-rule slice:

```powershell
function Invoke-Checked {
  param([scriptblock]$Command, [string]$Label)
  & $Command
  if ($LASTEXITCODE -ne 0) { throw "$Label failed with exit code $LASTEXITCODE" }
}
Push-Location services/core
Invoke-Checked { go test ./internal/orderlifecycle -count=1 } "orderlifecycle tests"
Pop-Location
Invoke-Checked { corepack pnpm repo:typecheck --report json } "repo typecheck"
Invoke-Checked { corepack pnpm repo:test:unit --report json } "repo unit tests"
Invoke-Checked { corepack pnpm repo:spec } "spec gate"
Invoke-Checked { corepack pnpm repo:docs } "docs gate"
Invoke-Checked { git diff --check } "diff check"
```

The current Windows toolchain has `CGO_ENABLED=0`, so `go test -race` is not runnable (`-race requires cgo`) and is not a pure-slice acceptance command. Concurrency correctness is covered by both serialized race-ordering fixtures. A later supported CGO/Linux runtime worktree must run the race detector before full production approval. Every command above must exit 0; the evidence ledger records each command separately and stops on the first non-zero exit.

`source-truth:forbidden-scope --spec V2-003` is currently `not_applicable` and is not acceptance evidence. The later integration worktree must add tested V2-003 support to forbidden-scope, DB, security, observability, smoke, readiness-pack, and readiness-gate tooling before Plan 11 can consider full production readiness.

## Evidence Artifact Contracts

- Every `verification-commands.json` reuses `schema_version: "verification-commands.v1"` and the command-entry shape from `docs/release/production-readiness/v2-024/evidence/verification-commands.json`: command, working directory, start/end timestamps, exit code, summary, and artifact paths.
- Every `finding-resolution.json` uses `schema_version: "1.0"` plus `reviewed_base_sha`, `reviewed_head_sha`, and a `findings` array whose entries contain `id`, `priority`, `classification`, `status`, `summary`, `resolution`, and `verification`.
- Plan 11's verdict JSON reuses `schema_version: "production-readiness-verdict.v1"` and the evidence-reference pattern from `docs/release/production-readiness/v2-024/production-readiness-verdict.json`, and must contain both required V2-003 verdict fields.

## Acceptance Criteria

- [ ] Every V2-003 requirement maps to one implementation plan or one explicit later owner.
- [ ] Product plans own disjoint files and are independently testable and mergeable.
- [ ] The focused public Go surface remains data-only, has no umbrella command/dispatcher, and contains no database transaction, repository, lock token, HTTP, provider, or generated-client type.
- [ ] Refund amount/eligibility stays in V2-038 and refund persistence stays in V2-068.
- [ ] All P0-P2 plan and implementation findings are resolved and re-reviewed.
- [ ] Plan 11 may approve the pure slice for integration but must return `BLOCK_NOT_PRODUCTION_READY` for the complete product until all later full-spec gates exist.
