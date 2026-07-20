# V2-016 Picker Workflow Implementation Plan Index

> **For implementation agents:** REQUIRED SUB-SKILL: Use `executing-plans` to implement this plan set task-by-task. Start every slice in its own worktree and apply Ponytail full mode: prefer the smallest design that satisfies the active spec, reject speculative abstractions, and add no dependency without a named requirement.

**Goal:** Deliver the Android/English picker workflow defined by V2-016 without creating a second order, stock, payment, refund, delivery, identity, or transaction authority.

**Architecture:** `picking` is a deep, pure task module for release, atomic claim, assignment guards, projections, and typed picker inputs. V2-003 exclusively decides order/line/shortage/pack/pickup legality; V2-068 `orderroot` remains the only cross-domain transaction authority and composes both modules. V2-050 contract integration publishes the eight HTTP operations and callable generated wrappers; thin runtime adapters compose merged modules. The Expo app consumes only those wrappers and the existing secure session runtime.

**Tech Stack:** Go 1.26.4, PostgreSQL/Goose/RLS, V2-004 idempotency and tenant transactions, OpenAPI and generated TypeScript client, Expo SDK 56, Expo Router, TanStack Query for reads only, SecureStore, Jest Expo.

---

## 1. Authority and foundation evidence

Read these in order before executing any slice:

1. `docs/specs/V2-016-picker-expo-app-device-pairing-picking-substitution-and-handoff.md` (SHA-256 `EE5BEC55E982ECDD99D64EFF62679804D2D89F2F7995940FFFFD5755A31F8388`)
2. `docs/specs/00-phase1-workflow-map.md`
3. `docs/agent-guides/v2-foundation-spec-usage.md`
4. `docs/plans/phase1-architecture-hardening/00-plan-index.md`
5. V2-001, V2-004, V2-026, and V2-050 plan indexes
6. Active V2-003, V2-012, V2-028, V2-038, V2-068, and V2-071 specs

Owning foundations are V2-001 (mobile/release), V2-004 (tenant transaction, RLS, idempotency, audit, outbox), V2-026 (Kratos identity, picker role/capabilities, MSG91 OTP), and V2-050 (route records, OpenAPI, generated clients). V2-003 owns order lifecycle, V2-068 order-root writes, V2-071 release time/capacity, V2-028 rider tasks, V2-038 refund policy, and V2-012 Razorpay execution.

The retired `specs/V2-016-*.md` and legacy route registry are not implementation authority. Device pairing, substitutions, scanning, scale/weight, offline writes or queues, manual assignment, chat, delivery OTP/proof, rider assignment, payment/refund decisions, V2-048 rollout infrastructure, Frappe/POS scaffolding, and non-Razorpay provider vocabulary are forbidden.

## 2. Current implementation evidence and gaps

| Surface | Evidence | Status |
|---|---|---|
| Tenant/RLS/idempotency/problem foundation | `services/core/internal/db`, `idempotency`, `api` | Implemented; reuse |
| Picker assignment predicate | `authz.PredicatePickerAssignment` | Implemented; reuse |
| `/v1/picker` namespace | `202607190050_v2_050_phase1_product_namespaces.sql` | Implemented; do not edit |
| Dynamic bearer, AbortSignal, logout purge | `packages/api-client-ts/src/client.ts` | Implemented; 14 tests pass |
| Secure token/device-secret adapter | `apps/picker-app/src/security` | Implemented; 5 tests pass |
| Picker app | `apps/picker-app/app/index.tsx` returns `null` | Scaffold only |
| `picking`, task SQL, eight routes, generated methods | absent on `main` | Missing |
| V2-003 | unmerged plan plus untracked donor code | Forbidden until merged |
| V2-012/V2-038/V2-071 | clean planning worktrees at baseline | Not implemented |
| V2-028/V2-068 | no worktree or implementation | Missing |
| V2-033 shared API/runtime changes | unmerged worktree | Forbidden until merged |

The V2-026 mobile-native Kratos proof/session acquisition adapter and outlet-scoped picker provisioning contract are not published. They are explicit external foundation blockers: no V2-016 plan may invent device-binding/pairing or a second token/storage authority. Plans 05/07/13 cannot execute until an accepted, independently reviewed V2-026 plan and merged commit publish those contracts.

## 3. Reserved ownership

| Slice | Exclusive paths / identifiers |
|---|---|
| 01 | `services/core/internal/picking/{doc,types,decide,problems,projection}.go`, their focused tests, and `services/core/internal/picking/testdata/*.json` |
| 03 | `services/core/migrations/202607200016_v2_016_picking_tasks.sql` |
| 05 | V2-050 contract worktree: exact API, generator, wrapper, and usage-gate paths in Plan 05; reserve `202607200050_v2_016_picker_routes.sql` after a fresh collision check |
| 07 | Picker shell/auth/provider paths and app dependency manifests only |
| 09 | Picker queue/order-read paths only |
| 11 | Picker line/pack/pickup mutation paths only |
| 13 | Integration worktree only: V2-068 orderroot adapter, SQLC/query output, `cmd/core`, `httpserver`; reserve `202607210016_v2_016_picking_order_fk.sql` for the post-merge same-scope FK |
| 15 | V2-016 evidence/runbook/gate-specific paths only |

Never edit global OpenAPI snapshots, generated clients, central HTTP wiring, shared job registration, SQLC output, or `pnpm-lock.yaml` from a product slice. Plans 05, 07, and 13 are the only owners of those shared files for their respective merge window.

## 4. Published contract decisions

- Claim is one command and one transaction that records both ordered task events `available -> claimed -> picking`; final stored state is `picking`. There is no second “start” route, but the required `claimed` transition is never collapsed.
- Pickup `/packed` records `packed` and `ready_for_pickup` atomically; delivery `/packed` records `packed` and emits `picker.delivery.handoff_ready`.
- Queue ordering is `picking_release_at ASC, order_id ASC`; cursor is opaque. Unreleased tasks are absent.
- Every mutation body carries `expected_version`; every request carries a fresh intent-scoped `Idempotency-Key`. Retrying the same intent reuses that key.
- Generic existing problems are reused. Picker-specific additions are limited to:
  `picker.release_not_reached` (`409`, retry after server release time),
  `picker.claim_conflict` (`409`, refetch; do not replay the claim),
  `picking.lines_incomplete` (`409`, resolve remaining lines), and
  `picking.payment_collection_required` (`409`, record pay-at-pickup receipt first).
  Wrong tenant/outlet/assigned picker is deliberately hidden as existing
  `object.not_found`; stale revisions use existing `object.version_conflict`.
- Capabilities are:
  `picker.tasks.read`, `picker.tasks.claim`, `picker.orders.read`,
  `picker.lines.resolve`, `picker.orders.pack`, and `picker.pickup.handoff`.
- V2-026 must publish the exact `picker_outlet_membership` object predicate for
  queue/claim (server-loaded task outlet plus actor outlet membership). Assigned
  order/line/pack/pickup operations reuse existing `picker_assignment`. Until
  the first predicate and provisioning contract merge, Plans 05 and 13 are blocked.
- Typed facts are:
  `picker.task.claimed`, `picker.task.cancelled`, `picker.line.picked`,
  `picker.line.unavailable`, `picker.order.packed`,
  `picker.delivery.handoff_ready`, `picker.pickup.ready`,
  `picker.pickup.payment_received`, and `picker.pickup.collected`.
- The claim command also persists two internal task events,
  `picking.task.claimed` (sequence `1`) and `picking.task.started` (sequence `2`).
  Both carry the single command result version `expected_version + 1`; only
  `picker.task.claimed` is published outside the task module.
- Stable fixtures cover claim winner/loser, wrong picker, release boundary,
  cancellation/first-Picked orderings, partial/all unavailable, delivery pack,
  Razorpay pickup, pay-at-pickup sequencing, and collection without OTP.

## 5. Execution graph

```mermaid
flowchart LR
  X026["External reviewed V2-026 native session + picker outlet contract"] --> P05
  X026 --> P07
  X026 --> P13
  P01["01 Picking policy"] --> R02["02 Review"]
  R02 --> P03["03 Task schema/RLS"]
  R02 --> P05["05 V2-050 contract"]
  P03 --> R04["04 Review"]
  P05 --> R06["06 Review"]
  R06 --> P07["07 Expo shell/auth"]
  P07 --> R08["08 Review"]
  R08 --> P09["09 Queue/detail"]
  R08 --> P11["11 Mutations/handoff"]
  P09 --> R10["10 Review"]
  P11 --> R12["12 Review"]
  R04 --> P13["13 Runtime/orderroot"]
  R06 --> P13
  P13 --> R14["14 Review"]
  R10 --> P15["15 Evidence/readiness"]
  R12 --> P15
  R14 --> P15
  P15 --> R16["16 Review"]
  R16 --> P17["17 Independent production review"]
```

Plans 03 and 05 may run concurrently after Plan 02 approves. Plans 09 and 11 may run concurrently after Plan 08 approves. Plan 13 may run only after Plans 04/06 approve and the published contracts from V2-003, V2-068, V2-071, V2-038, and V2-028 merge; V2-012 is required only for provider execution, not picker policy. An unmerged worktree contract is forbidden.

## 6. Plans

1. `V2-016-01-picking-policy-and-fixtures.md`; review: `V2-016-02-picking-policy-review.md`
2. `V2-016-03-task-schema-and-rls.md`; review: `V2-016-04-task-schema-review.md`
3. `V2-016-05-contract-and-generated-client.md`; review: `V2-016-06-contract-review.md`
4. `V2-016-07-expo-shell-auth-and-online-data.md`; review: `V2-016-08-expo-shell-review.md`
5. `V2-016-09-queue-claim-and-order-detail.md`; review: `V2-016-10-queue-review.md`
6. `V2-016-11-line-pack-and-pickup-actions.md`; review: `V2-016-12-mutations-review.md`
7. `V2-016-13-orderroot-and-http-runtime-integration.md`; review: `V2-016-14-runtime-review.md`
8. `V2-016-15-observability-rollback-and-release-evidence.md`; review: `V2-016-16-release-evidence-review.md`
9. `V2-016-17-independent-production-readiness-review.md`

The coordinator must use `using-git-worktrees` and `dispatching-parallel-agents`: one named worktree/branch per plan, no two agents in one worktree, and only the concurrency shown above. Every task must use the skills named in its plan, test-first where code changes, capture command/exit/result/artifact evidence, and receive an independent `gpt-5.6 Luna` review (`high`; `xhigh` for RLS/auth/transaction/release plans). Correct every valid P0-P2 finding and repeat review until none remain. Review approval is never a substitute for fresh verification.

## 7. Global acceptance and rollback

All mutations run inside V2-004 `BeginTx`/`CompleteTx`, use `db.WithTenant`, lock the idempotency record then order root/window/stock/task in the canonical order, recheck version and assignment after locks, and write audit/outbox/idempotency response atomically. No network/provider call occurs in the transaction. RLS is forced on tenant tables. Logs, metrics, traces, problems, and fixtures contain opaque IDs only—never phone, OTP, address, token, device secret, notes, or free-form customer data.

Additive migrations roll back by disabling V2-016 route records, draining in-flight requests, deploying the previous runtime/app release, and applying the explicit Goose Down only after retention approval. Do not erase audit/outbox evidence. Mobile rollback uses the V2-001/EAS channel; no offline mutation replay exists.

Global final commands:

```powershell
Push-Location services/core
go test ./internal/picking ./internal/orderroot -count=1
go vet ./internal/picking ./internal/orderroot
Pop-Location
docker run --rm -v "${PWD}:/workspace" -w /workspace/services/core golang:1.26.4-bookworm go test -race ./internal/picking ./internal/orderroot ./internal/httpserver ./cmd/core -count=1
corepack pnpm --filter @zapna/picker-app test
corepack pnpm --filter @zapna/picker-app typecheck
corepack pnpm repo:lint
corepack pnpm repo:security
corepack pnpm db:migration:check
corepack pnpm api:lint
corepack pnpm api:check-drift
corepack pnpm api:compat --report json --spec V2-016
corepack pnpm storefront-api:usage --report json --spec V2-016
corepack pnpm repo:spec --report json
corepack pnpm repo:docs --report json
corepack pnpm repo:observability
corepack pnpm source-truth:forbidden-scope --spec V2-016 --report json
node --experimental-strip-types scripts/launch/v2-016-picker-smoke.ts --out docs/release/production-readiness/v2-016/evidence/runtime-smoke.json
node --experimental-strip-types scripts/launch/v2-016-android-device-lab.ts --out docs/release/production-readiness/v2-016/evidence/android-device-lab.json
corepack pnpm production-readiness:pack -- --spec V2-016 --out docs/release/production-readiness/v2-016/reviewer-packet.md --evidence docs/release/production-readiness/v2-016/evidence/verification-commands.json
corepack pnpm repo:production-ready -- --spec V2-016 --packet docs/release/production-readiness/v2-016/reviewer-packet.md --report json
git diff --check
```

Expected slice gates and runner tests exit `0`; live smoke/device/readiness commands follow Plan 15's fail-closed expectations. Go race/concurrency, Postgres RLS, Android accessibility/device-lab, API drift, rollback rehearsal, and independent review artifacts attach to the draft PR. If `ZAPNA_TEST_DATABASE_URL`, the accepted V2-026 native Kratos/outlet contract, merged dependency contracts, real Android/EAS evidence, or production-review configuration is absent, production readiness remains blocked and Plan 17 cannot approve.
