# Phase 1 Architecture Hardening Plan

**Goal:** Resolve the five approved reliability gaps without replacing the
implemented V2-004, V2-024, V2-029, V2-032, V2-026, or V2-050 foundations,
while treating V2-033 as a separately pending foundation until its worktree
merges.

**Architecture:** Keep one modular Go/Postgres runtime. New commerce specs name
one deep Order-root module as transaction owner. Implemented catalog, webhook,
idempotency, tenant, generated-client, and mobile release mechanisms are reused
through their existing interfaces.

## Foundation Usage Evidence

- Owning product/spec slices: V2-003, V2-010, V2-012, V2-015, V2-016,
  V2-024, V2-038, V2-068, and V2-071.
- API/runtime/RLS/idempotency/workers/webhooks: V2-004.
- Auth/capability/audit: V2-026.
- OpenAPI/generated clients/route lifecycle: V2-050.
- Release evidence and canonical app paths: V2-001.
- Implemented foundations preserved: V2-024, V2-029, V2-032, and earlier
  accepted slices.
- Pending foundation: V2-033 exists in the separate
  `codex/v2-033-parser-staging` worktree. No slice in this plan may import or
  consume its code, fixtures, generated output, or shared-runtime changes until
  its published contract merge commit is present in that slice's base.
- Forbidden dependencies: V2-048, parallel webhook ledgers, a second stock
  authority, a second generated client, microservices, live POS/ERP, PhonePe,
  and offline mutation queues.
- New foundation introduced: No.

## Work

## Parallel Worktree Contract

Each product slice may be implemented in its own worktree when these rules hold:

- The worktree owns disjoint package, migration, contract-fixture, and spec
  files. It must not edit another slice's implementation files.
- A slice publishes stable commands, facts, problems, and contract fixtures;
  it does not import another unmerged worktree or copy its implementation.
- Tests run against the published interface and fixtures. A later integration
  worktree wires adapters after both sides merge.
- V2-068 is the only owner of Order-root write transactions. Parallel V2-003,
  V2-012, V2-016, V2-038, and V2-071 worktrees may implement legal decisions,
  provider execution, task behavior, and capacity rules, but cannot create a
  second Order/stock/window/refund write path.
- Implemented V2-024/V2-029/V2-032 foundations are consumed through their
  published interfaces. V2-033 is consumed only after the
  `codex/v2-033-parser-staging` contract merge commit lands; until then it is a
  pending, forbidden dependency rather than an implemented base.
- Generated files are refreshed only by the designated contract integration
  worktree, avoiding generated-client and OpenAPI merge conflicts.
- Schema migrations are additive and use non-overlapping version numbers
  reserved in the worktree plan before implementation.

“Slice complete” means its reserved package, migration (when owned), stable
contract fixtures, and slice-specific verification are independently mergeable
without edits to global OpenAPI, generated clients, server wiring, or SQLC
outputs. It does not mean independently deployed. Contract integration and
Runtime integration are explicit release-integration gates after completed
product slices merge; they must not contain unfinished product decisions or
business behavior.

Suggested independent slices:

| Worktree | Owns | Consumes as contract |
|---|---|---|
| Order-root | V2-068 transaction, quote consumption, stock commitments | V2-003 legal decisions, V2-071 capacity rules, V2-004 idempotency |
| Order lifecycle | V2-003 state-transition decisions and facts | Frozen V2-068 admission snapshot |
| Windows | V2-071 templates, availability, capacity rules | Order ID and immutable fulfilment snapshot |
| Payments | V2-012 Razorpay adapter, receipt processing, payment facts | Existing V2-004 webhook receipt; admitted Order reference |
| Picking | V2-016 task claim and line-resolution facts | Order task projection; no stock authority |
| Mobile runtime | shared session/security/data behavior | V2-050 generated client and route lifecycle |
| Contract integration | OpenAPI, generated client, route registry, end-to-end wiring | Merged slice interfaces and fixtures |

Reserved ownership for the first implementation fan-out:

| Worktree | Exact owned implementation/fixture paths | Reserved migration |
|---|---|---|
| Order-root | `services/core/internal/orderroot/**`, `services/core/internal/orderroot/testdata/**` | `202607200068_v2_068_order_root.sql` |
| Order-root refund obligations | V2-038 Plan 02's sole `codex/v2-068-refund-obligations` extension worktree, after V2-068 Plan 09 base service merges | `202607210068_v2_068_refund_obligations.sql` |
| Order-root stock rebase | V2-068 stock worktree after merged V2-025 source-observation contract | `202607220068_v2_068_stock_rebase.sql` |
| Order-root upstream snapshots | V2-068 worktree after merged V2-067/V2-014/V2-071 contracts | `202607230068_v2_068_context_snapshots.sql` |
| Order-root route registry | V2-068 designated contract-integration worktree only | `202607240068_v2_068_route_registry_seed.sql` |
| Order lifecycle rules | `services/core/internal/orderlifecycle/**`, `services/core/internal/orderlifecycle/testdata/**` | None; persistence belongs to Order-root |
| Windows rules/configuration | `services/core/internal/fulfilmentwindows/**`, `services/core/internal/fulfilmentwindows/testdata/**` | `202607200071_v2_071_fulfilment_windows.sql` |
| Payments/provider facts | `services/core/internal/storepayments/**`, `services/core/internal/storepayments/testdata/**` | `202607200012_v2_012_store_payments.sql` |
| Refund policy rules | `services/core/internal/refundintents/**`, `services/core/internal/refundintents/testdata/**` | None; obligation persistence belongs to Order-root |
| Picking | `services/core/internal/picking/**`, `services/core/internal/picking/testdata/**` | `202607200016_v2_016_picking_tasks.sql` |
| Mobile runtime | `packages/api-client-ts/src/native-secure-auth-storage.ts`, `packages/api-client-ts/src/native-secure-auth-storage.js`, `packages/api-client-ts/src/client.ts`, `packages/api-client-ts/src/client.test.mjs`, `packages/api-client-ts/src/index.ts`, `packages/api-client-ts/package.json`, `apps/customer-app/src/api-client.ts`, `apps/picker-app/src/api-client.ts`, `apps/rider-app/src/api-client.ts`, and each app's exact `src/security/secure-auth-storage.ts` plus `src/security/secure-auth-storage.test.mjs` | None |
| Contract integration | `services/core/internal/api/openapi.go`, `services/core/internal/api/openapi_test.go`, `services/core/internal/api/route_record.go`, `services/core/internal/api/route_record_test.go`, `services/core/internal/apiversioning/**`, `packages/api-contracts/openapi/**`, `packages/api-contracts/fixtures/**`, `packages/api-client-ts/src/generated/core.ts`, `packages/api-client-ts/openapi-client-manifest.json`, and `services/core/migrations/202607190050_v2_050_phase1_product_namespaces.sql` | `202607190050_v2_050_phase1_product_namespaces.sql` (used by this hardening slice) |
| Runtime integration | `services/core/cmd/core/**`, `services/core/internal/httpserver/**`, `services/core/internal/api/problem.go`, `services/core/internal/authz/capability.go`, `services/core/internal/jobs/**`, `services/core/internal/observability/**`, `services/core/internal/db/queries.go`, `services/core/internal/db/queries/**`, `services/core/internal/db/*sql.go`, and `services/core/sqlc.yaml` | None; starts only after all consumed product contracts and V2-033 (when required) are merged |

These reservations are exclusive. Product-slice worktrees do not edit the
Contract integration or Runtime integration paths. A worktree that needs a
shared contract first lands that contract as its own mergeable change;
consumers do not edit or copy the reserved path before it merges. Contract
integration runs after product contracts merge; Runtime integration runs after
Contract integration and any required V2-033 contract merge.

V2-071 additionally reserves these exact evidence and integration paths for
the numbered plans in `docs/plans/V2-071/`. The reservation does not waive the
merge and dependency gates above:

| V2-071 owner | Exact reserved paths |
|---|---|
| Paired review plans 02/04/06/08/10/12 and final review plan 13 | `docs/release/production-readiness/v2-071/reviews/**` and `docs/release/production-readiness/v2-071/reviewer-packet.md` |
| Contract integration plan 09 | `services/core/internal/api/route_record.go`, `services/core/internal/api/route_record_test.go`, `services/core/internal/api/openapi.go`, `services/core/internal/api/openapi_test.go`, `scripts/repo/api-gate.ts`, `scripts/repo/api-gate.test.mjs`, `packages/api-contracts/fixtures/v2-071-fulfilment-windows.valid.json`, `packages/api-contracts/fixtures/v2-071-fulfilment-windows.invalid.json`, and the V2-050-owned generated contract/client outputs named by plan 09 |
| Runtime integration plan 11 | `services/core/cmd/core/main.go`, `services/core/cmd/core/main_test.go`, `services/core/cmd/core/fulfilment_windows_runtime.go`, `services/core/cmd/core/fulfilment_windows_runtime_test.go`, `services/core/internal/httpserver/listener_router.go`, `services/core/internal/httpserver/route_authorization.go`, `services/core/internal/httpserver/route_controls.go`, `services/core/internal/httpserver/fulfilment_windows_route_test.go`, `services/core/internal/api/problem.go`, `services/core/internal/authz/capability.go`, `services/core/internal/ratelimit/policy.go`, `services/core/internal/ratelimit/ratelimit_test.go`, `services/core/internal/observability/fulfilment_windows.go`, `services/core/internal/observability/fulfilment_windows_test.go`, `scripts/repo/observability-gate.ts`, `scripts/repo/observability-gate.test.mjs`, `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`, `scripts/repo/production-readiness.test.mjs`, `scripts/repo/production-readiness-evidence.ts`, `scripts/repo/production-readiness-evidence.test.mjs`, `scripts/repo/fixtures/v2-071-runtime-verification.commands.json`, and `docs/release/production-readiness/v2-071/{runbook.md,rollback-drill.md,observability-dashboard.json,alert-rules.yaml,evidence/**}` |

### 1. Order-root transaction contract

- Make one Order-root module own each order write transaction.
- Keep stock, window, refund-liability, invoice, and idempotency completion
  behind that interface.
- Make quotes single-use and bind a consumed quote to its admitted Order.
- Keep Razorpay, Google, messaging, and internal HTTP outside the transaction.
- Do not create unused Go commerce scaffolding before a real Order command
  exists.

### 2. Fixed-pack compatibility

- Preserve implemented V2-024 fixed-scale quantity storage.
- Represent a fixed-pack count as `N.000` at the V2-024 seam.
- Reject fractional fixed-pack counts before future Order admission.
- Do not add a parallel integer stock projection or migrate accepted catalog
  persistence in this hardening slice.

### 3. Shared mobile runtime

- Consolidate byte-identical secure session behavior used by customer, picker,
  and rider apps.
- Support SecureStore read/write/delete and current bearer injection.
- Clear session and user-scoped cache state on logout or invalidation.
- Keep mutations online-only and one idempotency key per exact intent.
- Register the product namespaces required by the accepted route lifecycle.

### 4. Webhook and outbox reuse

- Reuse V2-004 `api_webhook_receipt`, server-owned tenant resolution, replay,
  and dead-letter behavior for Razorpay.
- Do not add `razorpay_webhook_event`.
- Persist durable facts in the owning transaction; deliver at least once and
  apply exactly once through tenant-scoped idempotency.
- Add implementation only where an existing caller exercises the behavior; do
  not add an unused generic queue framework.

### 5. Catalog publication test surface

- Exercise approved publish/apply through the existing public module interface
  with the real Postgres adapter.
- Assert published category/product/listing/stock, ledger, audit, RLS, and
  rollback outcomes.
- Keep Postgres queries and transaction details inside the module.
- Retain focused memory tests for pure validation only.

## Verification

- Order-root worktree, from `services/core`:
  `go test ./internal/orderroot -count=1`.
- Lifecycle worktree, from `services/core`:
  `go test ./internal/orderlifecycle -count=1`.
- Windows worktree, from `services/core`:
  `go test ./internal/fulfilmentwindows -count=1`.
- Payments worktree, from `services/core`:
  `go test ./internal/storepayments -count=1`.
- Refund-policy worktree, from `services/core`:
  `go test ./internal/refundintents -count=1`.
- Picking worktree, from `services/core`:
  `go test ./internal/picking -count=1`.
- Shared mobile worktree, from the repository root:
  `node --experimental-strip-types --test packages/api-client-ts/src/client.test.mjs apps/customer-app/src/security/secure-auth-storage.test.mjs apps/picker-app/src/security/secure-auth-storage.test.mjs apps/rider-app/src/security/secure-auth-storage.test.mjs`,
  `pnpm --filter @zapna/api-client-ts typecheck`,
  `pnpm --filter @zapna/customer-app typecheck`,
  `pnpm --filter @zapna/picker-app typecheck`, and
  `pnpm --filter @zapna/rider-app typecheck`.
- Contract integration worktree, from the repository root:
  `pnpm api:generate`, `pnpm api:check-drift`, `pnpm api:lint`,
  `pnpm db:migration:check`, and `go test ./internal/api
  ./internal/apiversioning -count=1` from `services/core`.
- Catalog Postgres surface, from `services/core` with a non-superuser,
  non-`BYPASSRLS` database role:
  `go test ./internal/catalog -run
  'TestCatalogPublishPostgresAdapter(AppliesThroughModuleInterface|RollsBackPartialApply)$'
  -count=1 -v`. Absence of `ZAPNA_TEST_DATABASE_URL` blocks this evidence; it
  is never converted into a pass.
- Final integration, from `services/core`: `go test ./... -count=1`.
  From the repository root: `pnpm repo:typecheck`, `pnpm repo:spec`,
  `pnpm repo:docs`, and `git diff --check`.
- Independent code review followed by a final codebase-design and
  improve-codebase-architecture pass.

## Deliberately Skipped

- The documentation-gate overhaul identified as audit item 8.
- New product screens, full Order implementation, payment provider calls, and
  migrations for unimplemented commerce records.
