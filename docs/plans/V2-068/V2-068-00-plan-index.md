# V2-068 Server Cart, Checkout, And Stock Commitments Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Use `ponytail:ponytail` at `full` intensity before every design or coding decision. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the single-supermarket Phase 1 server cart, immutable checkout quote, atomic order admission, stock commitment, legal order mutation, and exact-once release authority without creating holds, duplicate stock/order/payment authorities, or cross-service transactions.

**Architecture:** One deep `orderroot` module owns every cart/quote/order-root mutation and the complete admission transaction. It consumes merged data-only decisions from V2-003, V2-014, V2-067, and V2-071; reuses V2-004 tenant/idempotency primitives and V2-024 catalog snapshots; and publishes committed payment-authorization facts for V2-012 to execute outside the transaction. Product code and one core migration land before shared route/OpenAPI/client and runtime integration lanes.

**Tech Stack:** Go 1.26.4, pgx v5, Huma v2, chi v5, PostgreSQL 16.8 forced RLS, goose v3, V2-004 idempotency/audit/problems, V2-024 catalog validation, V2-003 lifecycle rules, Redocly, openapi-typescript, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Authority And Planning Evidence

1. Active source: `docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md`, SHA-256 `B26A68C5B921C00E617B500FEE394F5FC7A3B096EC81DC56D67A459E1BCA115B`.
2. Read with `docs/specs/00-phase1-workflow-map.md`, `docs/agent-guides/v2-foundation-spec-usage.md`, `docs/plans/single-supermarket-v3-reset/01-spec-rewrite-map.md`, and `docs/plans/phase1-architecture-hardening/00-plan-index.md`.
3. Owning foundations: V2-004 (tenant transaction, RLS, idempotency, audit, problems), V2-026 (capability/object authorization), V2-050 (`/v1`, route/OpenAPI/generated-client source truth), V2-001 (release gates), V2-024/V2-025 (approved catalog and imported stock snapshot), V2-003 (legal lifecycle decisions), V2-016 (trusted picker facts), V2-071 (window facts/schema), V2-067 (customer/address facts), V2-014 (serviceability decision), V2-039/V2-013 (commercial values/configuration mutation), V2-038 (refund eligibility/amount), V2-012 (external Razorpay execution), V2-028 (rider handoff consumer), and V2-040 (completion/invoice consumer).
4. `docs/plans/V2-033/**` was inspected only for planning structure and shared-file sequencing; none of its business assumptions are inherited.
5. Code discovery used the repository knowledge graph first. The planning worktree was indexed as `C-Users-Joel-.config-superpowers-worktrees-Zapna-v3-master-V2-068`; targeted `rg`/Git reads covered non-code files and stale graph gaps.
6. Planning review evidence: `docs/plans/V2-068/V2-068-plan-set-review-evidence.md`. Its 2026-07-21 clean verdicts predate the proven all-tenant RLS defect and are superseded; the 2026-07-22 amendment records the replacement reviews and blockers. It is not implementation or production-readiness evidence.

## Baseline And Dependency Classification

| Surface | Status at planning commit `94b2167779dbf63eb20602caab4c892a73d9a47a` | Planning consequence |
| --- | --- | --- |
| V2-003 `internal/orderlifecycle/**` | Implemented and merged locally | Reuse its pure decisions/effects; do not recreate transitions. |
| V2-004 db/idempotency/audit/migration authority | Runtime foundation is merged; `failed_retryable` restart remains a separate follow-up, and no dedicated DDL/all-tenant migration principal or tenant manifest exists | Plan 03 is blocked on reviewed/merged V2-004 Plans 08/09. Plan 09 remains separately blocked on the idempotency follow-up below. |
| V2-024 catalog/publish | Implemented and merged locally | Reuse checkout snapshot validation/query and add only the narrow quantity accessor and deterministic publish ordering named in Plan 07. |
| V2-025 import provenance | Approval-evidence seam only; no implementation plan/branch publishes `source_observed_at` | Stock rebase is blocked until V2-025 adds an attested observation time/provenance contract; `freshness_at` is not a substitute. |
| V2-068 | Missing | `internal/orderroot/**`, both reserved migrations, routes, jobs, and evidence are genuine gaps. |
| V2-071 | Partial only in unmerged `codex/v2-071-plans` | Package, migration, fixture, and problem constants are forbidden until reviewed and merged. |
| V2-012 | Partial only in unmerged `codex/v2-012-plans` | No import, provider call, provider table, or Razorpay enablement before merge. |
| V2-038 | Plans only in unmerged `codex/v2-038-plans` | Its pure `refundintents` contract and fixture are forbidden until merged; its existing `202607210068` reservation is preserved here, not duplicated. |
| V2-016 | Plans only in unmerged `codex/v2-016-plans` | Picker-fact adapter integration is forbidden until its trusted fact contract merges. |
| V2-067, V2-014 | Specification only | Delivery quote/admission integration is blocked until merged immutable/versioned facts and transaction-safe recheck contracts exist. |
| V2-039/V2-013 | Specifications only; runtime values assigned to V2-068 and mutation to V2-013 | Plan 03 owns immutable revisions/read locking; no activation path may ship until V2-013 adopts the same lock/write contract. |
| V2-028, V2-040 | Specification only | Rider/completion consumers remain default-off; V2-068 publishes only committed minimal facts after their contracts merge. |

V2-003, V2-004, and V2-033 are completed merged foundations; this plan does not ask to merge or reimplement any of them. The planning worktree's current Git refs are split (`git rev-list --left-right --count HEAD...origin/main` returned `44 105`): local `main` contains the accepted V2-003 anchor while `origin/main` contains the GitHub-merged V2-033 anchor, and merged V2-004 is an ancestor of both. Before any implementation worktree is created, a maintainer must produce and review one integration baseline containing both exact anchors `94b2167779dbf63eb20602caab4c892a73d9a47a` and `b528df5002b4acf5c11c7e0cd0e44734b8225541`, then rerun all collision scans. This is Git-history reconciliation only; neither completed feature is redone, discarded, or copied file-by-file.

**Execution status:** `BLOCKED_PENDING_RECONCILED_BASELINE_AND_PUBLISHED_DEPENDENCIES`. Plan 03/04 approval is invalidated by the newly reproduced all-tenant forced-RLS backfill gap. It remains blocked until V2-004 Plans 08/09 are reviewed and merged **and** the owner-controlled external V2-068 specification accepts that foundation dependency. Plans 07/09/15/16/17 cannot consume the historical Plan 04 approval. After reconciliation, re-index the graph and amend exact paths/commands if the merged architecture moved them. Plan 05 is additionally blocked on an exact quote-TTL spec amendment; Plans 07/09/15 have the explicit upstream blockers below. These are execution blockers, not permission to guess.

## Foundations And Forbidden Dependencies

- V2-068 owns calculation and transaction coordination, not customer profiles, serviceability, window configuration, payment execution, catalog import, or lifecycle legality.
- V2-048 feature flags, kill switches, rollout APIs/SDKs, and experiments are forbidden. Guards are local typed defaults-off facts.
- Also forbidden: stock holds/reapers, guest/offline carts, variable-weight quantities, substitutions, coupons/promotions/wallet/loyalty/tips/surge, PhonePe, provider calls inside a transaction, live POS/ERP, Frappe/ERPNext/POSNext, automatic reconciliation, and a second order/stock/outbox platform.
- An unmerged branch is evidence, never a dependency. Consumers may use only merged symbols and fixtures.

### Required idempotency follow-up to merged V2-004

This is a new foundation-owned prerequisite discovered while planning V2-068, not a request to merge V2-004 again and not a V2-068 product-slice edit. Its isolated worktree modifies only `services/core/internal/idempotency/{store.go,postgres_store.go,postgres_store_integration_test.go,middleware.go,idempotency_test.go}`; it adds no migration because `failed_retryable` is already an allowed persisted state. Add `MarkRetryableAbort(ctx, class)` to the mutable stored-response execution context and `FailRetryable(ctx, tenantID, scope, key, requestHash) (Record,error)`: under tenant context it locks the row, verifies the same fingerprint, changes only `in_progress -> failed_retryable`, and returns `completed` unchanged when an apparently ambiguous commit actually succeeded. Also add read-only `StoredResponseExecutionDigestFromContext(ctx) (string,bool)`, returning lowercase hex SHA-256 of `(uint32 big-endian byte length || UTF-8 bytes)` for `tenant_id`, then `scope`, then `key`, from the already-started context; it never returns the raw key and is the sole identity used for deterministic customer-command fact IDs. Orderroot marks only classified `40001`, `40P01`, definite transaction rollback, or ambiguous-commit reconciliation before returning—whether failure occurs before or after `PrepareStoredResponseCompletion`. Middleware checks that signal before its ordinary recorder completion path and calls `FailRetryable`; it replays a returned completed row or emits the existing retryable generic system problem without completing that problem as the stored success. `Begin` atomically changes same-fingerprint `failed_retryable -> in_progress`, refreshes request/actor/expiry metadata, and returns `BeginStarted`; a different fingerprint remains `BeginKeyReuse`. Tests cover digest stability/separation/no raw-key exposure, pre-prepare deadlock/serialization/rollback, post-prepare commit failure, completed-during-reconciliation, same-fingerprint restart, different-fingerprint conflict, two concurrent restarters (one winner), and both paths through the real middleware/store. Plan 09 is blocked until this new follow-up is independently reviewed and merged.

### Required V2-004 all-tenant migration authority follow-up

The disposable PostgreSQL 16.8 reproduction proved two distinct failures under correct forced RLS: unscoped fixture seed writes fail with SQLSTATE `42501`, and merely adding `app.tenant_id` for that seed still leaves the later Goose `SELECT FROM stock_snapshot` without tenant context, so it sees zero rows. The accepted architecture exposes no complete tenant registry/manifest or approved cross-tenant maintenance function. V2-068 must not mask this with one fixture tenant, an RLS exception, or runtime bypass.

V2-004 now owns the bounded implementation/review pair `docs/plans/V2-004/V2-004-08-dedicated-migration-authority.md` and `V2-004-09-dedicated-migration-authority-review.md`, blocked first on an owner-approved V2-004 spec amendment. It retains `databasemigrate.Up` and the advisory lock, separates privileged/runtime secrets, and adds a `NOLOGIN NOBYPASSRLS` object owner plus one `NOINHERIT BYPASSRLS` deployment-only migrator that may SET—but not inherit—the owner. Cluster authentication admits that cluster-global bypass login to exactly the target database, including denial against a sibling that retains `PUBLIC CONNECT`; its permanent schema privilege is `USAGE`, never `CREATE`. Goose DDL runs as owner; only an owning migration's locked, temporary-table-ACL global block restores the authenticated migrator, then returns to owner before commit. Every request/admin/worker pool remains `NOBYPASSRLS`, cannot assume either role, and receives neither secret. An admin-only, transactional cutover handles existing database/schema/Goose/V2-024 ownership and exact ACLs; a foundation-owned synthetic two-tenant test proves cutover, role switching, failure rollback/retry, and runtime denial without depending on V2-068 bytes. After Plans 08/09 merge, Plan 03 owns the real `--suite orderroot` consumer gate.

Plan 03 cannot execute or regain Plan 04 approval until that pair is reviewed, merged into the reconciled trunk, and available in the deployment adapter. The external dependency-wave router remains read-only here; its owner updates the route only after the reviewed merge.

The owner-controlled external V2-068 spec currently retains SHA-256 `B26A68C5B921C00E617B500FEE394F5FC7A3B096EC81DC56D67A459E1BCA115B` and does not name the migration principal. This plan amendment does not silently widen an approved product contract. Its owner must amend/synchronize the spec to require the V2-004 deployment-only authority, two-tenant evidence, transactional global coverage, the source-write fence, and the no-RLS-weakening rule before implementation starts.

`202607200068` is an ancestor of this local planning candidate but is not an ancestor of `codex/phase1-reconciled-trunk`; the 2026-07-21 cached-worker application is test evidence, not proof of persistent/shared deployment. Therefore local ancestry alone does not freeze its final bytes. Plan 03 may amend it in a new commit only after a fresh ref scan and authoritative environment-application audit prove it remains absent from the accepted baseline and every persistent/shared/deployable database. If either proof fails, editing it is forbidden and a fresh collision-free forward repair must be planned.

### Required V2-012 spec and orderroot bridge amendment

The current V2-012 authoritative spec and plan set have a stale circular dependency on direct V2-068 commands (`payment_initiation.authorize`, `payment.describe`, and refund claim/describe/reserve/outcome`) that are absent from the closed Plan 01 interface, while V2-068 requires V2-012 execution before Plan 15 can produce a deployable candidate. Before any bridge plan/code integrates, a V2-012 owner must amend and independently review `docs/specs/V2-012-razorpay-full-integration.md`. The approved amendment defines the event-driven authorization boundary and preserves the customer `POST /v1/customer/orders/{order_id}/payments/razorpay-order` create/replay contract by making both that route and the committed event call one V2-012-owned idempotent provider-order seam. They converge on one attempt identity derived from trusted tenant/store/order ID, order version, amount, and Razorpay mode, so event-first or route-first races make at most one provider Order and the route returns/replays the same safe provider-order result. Both ingress paths obey `payments.razorpay.order_create.enabled`; disabling it retains/retries committed events and blocks route-side issuance without a provider call.

The spec amendment replaces the cross-module authorization direct command with consumption of the exact committed `orderroot.payment_initiation.authorize.v1` `OutboxFact`: require `schema_version="1"`, exact `authorizePayload` fields from Plan 09, `AggregateID=OrderID`, `AggregateVersion=OrderVersion`, payload hash verification, event-ID idempotency, and trusted tenant/store/outlet scope. It also changes V2-012's fact-delivery boundary from a direct V2-068 interface call to Plan 11's payment-fact DTO and Plan 13's active internal route using both `order.payment_fact.apply` and `order.payment_fact.v2_012.apply`; stable V2-012 source identities and the route's strict expected-order-version rules own replay/conflict behavior. Provider calls remain outside orderroot/database transactions. Unknown outcomes remain V2-012 retry/manual review and never synthesize paid state.

After that spec amendment is approved, amend/review the V2-012 plan and implementation. Remove `payment.describe` as a required V2-068 command and bind any refund claim/describe/reserve/outcome work solely to the merged V2-038 durable refund-obligation contract, not invented Plan 01 methods. Contract tests compile against the exact Plan 09 payload and Plan 11 DTO and prove event-first/route-first/concurrent replay, disabled issuance on both ingress paths, timeout/unknown outcome, closed capability issuance, and no direct provider or orderroot-table access. After Plan 14 approves the non-deployable contract checkpoint, integrate the reviewed V2-012 bridge commit into `codex/v2-068-integration`; only then may Plan 15 consume it and create the first deployable candidate. The amendment may not require an already deployed/active V2-068 runtime—its compile-time contract comes from Plans 09/11/13 on the same non-deployable integration branch—so this serialized handoff breaks the cycle.

## Reserved Ownership And Collision Rules

| Lane | Exclusive paths |
| --- | --- |
| Product domain | `services/core/internal/orderroot/**`, `services/core/internal/orderroot/testdata/**` |
| Core schema | `services/core/migrations/202607200068_v2_068_order_root.sql`; local candidate ancestry is not accepted merge. Final bytes may be amended in a new commit only while absent from the accepted baseline and every persistent/shared/deployable database; otherwise immutable and followed by a fresh collision-free repair migration |
| Refund integration schema | Sole owner is the amended V2-038 Plan 02 worktree `codex/v2-068-refund-obligations`: `services/core/migrations/202607210068_v2_068_refund_obligations.sql`, `internal/orderroot/refunds.go`, `refunds_postgres.go`, `refunds_test.go`, `refunds_postgres_integration_test.go`, and `testdata/refunds.json`; V2-068 Plan 09 does not create/edit them |
| Stock rebase schema | `services/core/migrations/202607220068_v2_068_stock_rebase.sql` after V2-025 merge |
| Upstream snapshot schema | `services/core/migrations/202607230068_v2_068_context_snapshots.sql` after V2-067/V2-014/V2-071 merge |
| Catalog-owner dependency | V2-024/V2-025 worktree alone owns `internal/catalog/**`, `internal/db/queries/v2_024_catalog.sql`, generated `queries_v2_024.go`, and their tests; V2-068 consumes only the merged whole-pack/provenance/projection contract |
| Contract integration | `services/core/internal/api/{route_record,openapi}.go`, their tests, `services/core/internal/apiversioning/**`, `packages/api-contracts/**`, generated clients, API/forbidden-scope gates, and `services/core/migrations/202607240068_v2_068_route_registry_seed.sql` |
| Runtime integration | `services/core/cmd/core/**`, `services/core/internal/httpserver/**`, shared authz/problem/ratelimit/jobs/observability, smoke/gate scripts, and `docs/release/production-readiness/v2-068/**` |

- Product plans do not edit `services/core/sqlc.yaml`, `services/core/internal/db/queries/**`, generated `internal/db/*sql.go`, OpenAPI snapshots, generated clients, central route records, or central runtime wiring. Transaction SQL stays private in `internal/orderroot` using handwritten typed pgx row scans, matching the V2-071 pattern.
- Re-scan all branches and worktrees before either migration lands; the current database gate does not prove global Goose-version uniqueness.
- `codex/v2-071-plans` names `orderroot/create_order.go`, `release_order.go`, and `window_capacity.go`; its owner must relinquish those paths to this reservation before Plan 09.
- Active uncommitted changes in `codex-v2-001-repair` (`httpserver`), `codex/v2-024-pr` (`db/tenant_context.go`), `codex-composition-hardening` (workflow/plan indices), and `codex/v2-016-plans` (`internal/authz/capability.go` and its test) must be preserved. Plans 13/15 run an exact changed-path intersection against every worktree and stop on overlap; `git worktree list --porcelain` alone is not a dirty-state check.

## Published V2-068 Contract

### Routes and operation IDs

| Method/path | Operation ID | Capability | Idempotency scope |
| --- | --- | --- | --- |
| `GET /v1/customer/cart` | `getCustomerCart` | `cart.read` | none |
| `PUT /v1/customer/cart/lines/{listing_id}` | `setCustomerCartLine` | `cart.write` | `cart.line.set.v1` |
| `POST /v1/customer/cart/reconcile` | `reconcileCustomerCart` | `cart.write` | `cart.reconcile.v1` |
| `POST /v1/customer/checkout/preview` | `previewCustomerCheckout` | `checkout.preview` | `checkout.preview.v1` |
| `GET /v1/customer/checkout/payment-methods?quote_id=` | `getCustomerCheckoutPaymentMethods` | `checkout.read` | none |
| `POST /v1/customer/orders` | `createCustomerOrder` | `order.create` | `orders.create.v1` |
| `GET /v1/customer/orders` | `listCustomerOrders` | `order.read` | none |
| `GET /v1/customer/orders/{order_id}` | `getCustomerOrder` | `order.read` plus customer ownership | none |
| `POST /v1/customer/orders/{order_id}/cancel` | `cancelCustomerOrder` | `order.cancel` plus customer ownership | `orders.cancel.v1` |
| `POST /v1/customer/orders/{order_id}/reorder` | `reorderCustomerOrder` | `order.reorder` plus customer ownership | `orders.reorder.v1` |
| `GET /v1/operator/orders` | `listOperatorOrders` | `order.operator.read` | none |
| `GET /v1/operator/orders/{order_id}` | `getOperatorOrder` | `order.operator.read` | none |
| `POST /v1/internal/orders/{order_id}/payment-facts` | `applyInternalOrderPaymentFact` | `order.payment_fact.apply` | `orders.payment_fact.apply.v1` |
| `POST /v1/internal/orders/{order_id}/fulfilment-facts` | `applyInternalOrderFulfilmentFact` | `order.fulfilment_fact.apply` | `orders.fulfilment_fact.apply.v1` |

Plan 13's non-deployable contract checkpoint keeps all fourteen code records and database seed rows lifecycle `proposed` and out of Runtime. Plan 15, before the first deployable source candidate, changes the unlanded code/seed lifecycle to `active` and registers the same records atomically with handlers, controls, a pre-idempotency lifecycle gate, and default-off entry guards. Plan 16 reviews that final source state. The proposed checkpoint or a code/database status mismatch must never deploy; seed replay must never downgrade a later active row.

Expiry uses the internal scope `orders.payment_expire.v1`; it is not a public route. Internal fact routes authenticate a trusted workload and derive tenant/store/outlet from trusted claims.

The multiplexed fulfilment route first requires `order.fulfilment_fact.apply`, then after strict body decode requires one derived producer capability from trusted workload claims: `order.fulfilment_fact.picking.apply` for V2-016 picking, `order.fulfilment_fact.pickup.apply` for V2-016 pickup, or `order.fulfilment_fact.delivery.apply` for V2-028 delivery. Plan 13 adds these three closed capabilities to the existing V2-026 registry; merged V2-016/V2-028 workload issuance must grant only its own capabilities. Body content never selects authority.

The payment-fact route first requires `order.payment_fact.apply`, then requires the closed `order.payment_fact.v2_012.apply` capability from trusted V2-012 workload claims before it constructs metadata with `Producer="v2-012"`. The generic route capability never implies this producer capability, and no other workload receives it.

Both internal fact routes require the existing closed `X-Internal-API-Version: 1` contract. Missing or unsupported values return `api.internal_version_unsupported` (`426`) before actor/object/capability authorization, producer decoding, idempotency, or handler execution; that problem is published only on the two internal route records and their OpenAPI operations.

### Guards

```text
commerce.cart.enabled=false
commerce.checkout_preview.enabled=false
commerce.order_admission.enabled=false
commerce.cod.enabled=false
commerce.pay_at_pickup.enabled=false
commerce.razorpay.enabled=false
```

`commerce.cart.enabled` governs cart reads and mutations exactly as the spec states. The other guards block only their named new entry. Disabling admission never blocks accepted-order reads, cancellation, expiry, exact-once release, audit, or recovery.

### Stable problem codes

```text
cart.revision_conflict
cart.listing_not_addable
cart.quantity_capped
cart.reconcile_required
checkout.quote_stale
checkout.quote_expired
checkout.quote_consumed
checkout.minimum_not_met
checkout.unserviceable
checkout.payment_mode_unavailable
checkout.stock_changed
fulfilment_window.full
fulfilment_window.cutoff_passed
stock.commitment_conflict
stock.rebase_overcommitted
```

Lifecycle execution also publishes the already-owned V2-003/V2-004 codes `object.version_conflict`, `state.invalid_transition`, `order.cancellation_window_closed`, and `order.action_disabled`. Their exact HTTP mappings are respectively `409` (retryable true), `409`, `409`, and `409`; V2-068 reuses these identifiers and does not declare parallel aliases. Every decision rejection is tested through the deep service, HTTP adapter, route metadata, and generated OpenAPI problem catalogue.

Handlers emit V2-004 problem envelopes. Safe recovery facts contain IDs, versions, caps, and reason codes only; never address, receiver phone, coordinates, raw idempotency keys, or provider payloads.

### Facts, interfaces, and fixtures

- Public deep interface: `GetCart`, `SetCartLine`, `ReconcileCart`, `PreviewCheckout`, `PaymentMethods`, `AdmitOrder`, `GetOrder`, `ListOrders`, `CancelOrder`, `Reorder`, `ApplyPaymentFact`, `ApplyFulfilmentFact`, `ExpireAwaitingPayment`, and `DispatchOutbox`. It exposes commands/results only—no `db.Tx`, repository, query object, SQL, or lock token.
- Every idempotent mutation result carries `SealedResponse{StatusCode, Body}` produced by canonical `orderroot` JSON-envelope functions before transaction completion. The domain stores those bytes; the handler writes the same bytes without reserialization. `SealedResponse` contains no writer, transaction, repository, or callback.
- Stable fixture files: `v2_068_cart_quote_cases.json`, `v2_068_stock_cases.json`, `v2_068_admission_cases.json`, and `v2_068_lifecycle_cases.json` under `internal/orderroot/testdata`.
- Quantity is canonical fixed scale `N.000` and converted once to checked whole-pack `int64`; money is signed-safe integer paise and non-negative at persisted commerce boundaries.
- One immutable `orderroot.payment_initiation.authorize.v1` outbox fact contains trusted tenant/store/order IDs, order version, amount paise, payment mode, and expiry; V2-012 executes it after commit.
- Other outbound facts are exact translations of V2-003 effects with real external consumers: `orderroot.picking_task.cancel.v1` and `orderroot.completion.emit.v1`. Each carries source fact ID, order/line version, safe reason, and only the minimum payload in the approved producer contract. Picker-unavailable availability is a local locked-account update and emits no second availability fact. Duplicate aggregate-version/type rows are impossible. V2-040 invoice consumption is out of V2-068 scope and does not block proof of the committed completion-fact producer.
- Refund liability is not an outbox wish. After merged V2-038 `refundintents.Decide`, V2-068 locks `payment_refundable_balance` and persists one immutable `refund_obligation` with the owning transition. V2-012 claims that durable obligation; no `orderroot.refund_intent.request` fact or second refund outbox exists.
- Inbound `payment-facts` and `fulfilment-facts` use the merged V2-003 fact kinds and metadata unchanged; V2-068 adds no competing fact vocabulary.
- Commercial revisions contain only `minimum_order_subtotal_paise`, `delivery_fee_paise`, `free_delivery_subtotal_threshold_paise`, version, and effective time. Pickup fee is zero; absent configuration fails closed.
- Payment disabled reasons are exactly `guard_disabled`, `provider_configuration_unavailable`, `fulfilment_mode_incompatible`, and `quote_stale`. Quote blocker/refetch kinds are exactly `cart_reconcile_required`, `minimum_not_met`, `catalog_refetch_required`, `customer_context_refetch_required`, `serviceability_refetch_required`, `window_refetch_required`, and `payment_methods_refetch_required`.

## Transaction, Retry, Failure, And Rollback Invariants

```text
V2-004 idempotency record
-> quote or existing order root
-> fulfilment window slot
-> catalog snapshot and listing stock account pairs in ascending listing_id
-> order, booking, commitment, ledger, timeline, outbox child rows
```

- Every final mutable fact is re-read after its protecting lock. The server clock is read after locks. Mutable upstream facts must publish a merged row-lock/immutable-version/serialization contract before integration; ordinary pre-transaction validation is insufficient.
- Commercial revision activation and quote/admission call the same V2-068 SQL advisory-lock function after the quote lock and before the window lock. V2-013 must merge this write protocol before any operator configuration or admission guard enables.
- Admission atomically creates one order and immutable lines/snapshots, one active commitment group and all commitments, one V2-071 booking, consumes one quote/cart, appends timeline/outbox facts, and completes one V2-004 stored response. Any error rolls back all of them.
- Same-key replay returns the stored byte-identical success. Different-key races on one quote serialize; the loser receives `checkout.quote_consumed`. Fingerprint conflicts fail closed.
- Razorpay creates `awaiting_payment` with a ten-minute expiry and only a committed authorization fact. Provider I/O occurs after commit. COD and pay-at-pickup follow V2-003 admission decisions.
- Release is exact once: update the active group/booking to released with `RETURNING`; only a returned row decrements counters/releases commitments. Retry and worker replay are no-ops.
- Imported stock rebases in the existing V2-024 publish transaction through a V2-068-owned database trigger; active commitments and post-observation fulfilled consumption remain applied. Negative availability is clamped to zero and records `stock_overcommitment_exception`.
- The server performs no in-process admission/mutation transaction retry. SQLSTATE `40001`/`40P01`, ambiguous commit, or transport failure rolls back or returns the existing safe V2-004 retryable system problem; the online client repeats the same request with the same idempotency key. This avoids reusing a prepared-response context across different transaction attempts.
- Rollback is expand-only: default-off guards stop quote/admission/provider initiation first. Disable `commerce.cart.enabled` only when cart itself is unsafe, accepting that both cart reads and mutations then stop. Accepted-order reads, release, audit, and repair stay enabled. Migrations are not destructively reversed while persisted orders/commitments exist.

## Required Skills And Review Protocol

- Every implementation plan: `using-git-worktrees`, `ponytail:ponytail` (`full`), `test-driven-development`, `systematic-debugging` when a test fails, `verification-before-completion`, and `requesting-code-review`. The exact review schemas, phase rules, commands, and verdict constants in this plan are authoritative; execution must not depend on an unavailable verdict helper skill.
- Design/rules: `codebase-design`, `golang-testing`, `zapna-paise-discipline`, and `zapna-pii-scrubber-india` where data crosses a boundary.
- Persistence/admission/runtime: add `golang-database`, `golang-concurrency`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, and `review-failure-invariants` if a failure class recurs.
- Use `subagent-driven-development` or `executing-plans` for execution. Ponytail full requires the smallest solution that meets the accepted contract: no speculative package, framework, cache, generic event bus, provider abstraction, or duplicated validator.
- Each implementation plan is followed by its paired read-only independent GPT-5.6 Luna review. Use reasoning `high`; use `xhigh` for schema/RLS, money, privacy, auth, idempotency, transactions, concurrency, payment, and final readiness.
- Valid P0–P2 findings require TDD repair, fresh verification, and fresh independent re-review. Conditional approval is a block. Only Plan 17 may evaluate full production readiness.

## Durable Review And Evidence Paths

| Review | Exclusive artifact directory |
| --- | --- |
| Plan 02 | `docs/release/production-readiness/v2-068/reviews/01-contract/{review.md,finding-resolution.json,verification-commands.json}` |
| Plan 04 | `docs/release/production-readiness/v2-068/reviews/03-schema/{review.md,finding-resolution.json,verification-commands.json}` |
| Plan 06 | `docs/release/production-readiness/v2-068/reviews/05-commerce/{review.md,finding-resolution.json,verification-commands.json}` |
| Plan 08 | `docs/release/production-readiness/v2-068/reviews/07-stock/{review.md,finding-resolution.json,verification-commands.json}` |
| Plan 10 | `docs/release/production-readiness/v2-068/reviews/09-admission/{review.md,finding-resolution.json,verification-commands.json}` |
| Plan 12 | `docs/release/production-readiness/v2-068/reviews/11-http/{review.md,finding-resolution.json,verification-commands.json}` |
| Plan 14 | `docs/release/production-readiness/v2-068/reviews/13-contract/{review.md,finding-resolution.json,verification-commands.json}` |
| Plan 16 | `docs/release/production-readiness/v2-068/reviews/15-runtime/{review.md,finding-resolution.json,verification-commands.json}` |
| Plan 17 | `docs/release/production-readiness/v2-068/reviews/final/{architecture-contracts.md,security-transactions.md,operations-readiness.md}`, `docs/release/production-readiness/v2-068/independent-review.md`, and `docs/release/production-readiness/v2-068/production-readiness-verdict.json` |

Every paired review binds reviewer identity/model, reasoning effort, reviewed base/head SHA, plan/spec hashes, command/exit/result/artifact entries, findings and resolutions. Plan 15's `scripts/repo/v2-068-verification.ts` writes the candidate-wide `evidence/verification-commands.json` atomically and the packet/gate verifies all eight paired-review directories plus three distinct final reviewers.

`finding-resolution.json` is the machine-readable paired-review attestation and has exactly `{schema_version:"1",spec_id:"V2-068",review_kind:"paired",review_phase,reviewer_identity,model,reasoning_effort,candidate_sha,reviewed_base_sha,reviewed_head_sha,components,spec_sha256,plan_path,plan_sha256,review_plan_path,review_plan_sha256,reviewed_at,verdict,findings}`. `review_phase` is `slice` or `candidate_refresh`; `candidate_sha` is null for the initial slice review and is the immutable manifest SHA for a refresh. `reviewed_base_sha` and `reviewed_head_sha` are full Git SHAs. `components` is an array of exact `{name,sha}` objects, sorted by name; Plan 10 records at least `plan09` and `v2-038-refund`, while other reviews use an empty array unless they genuinely review multiple merged components. `plan_path` is the paired implementation plan (`01`, `03`, `05`, `07`, `09`, `11`, `13`, or `15`), while `review_plan_path` is its following review plan. After the Plan 15 source candidate is fixed, Plan 16 requires all eight independent paired reviewers to refresh their attestation against that immutable candidate: `review_phase=candidate_refresh`, `candidate_sha=reviewed_head_sha`, owned commands rerun, and owned paths rechecked. Only those refreshed attestations enter paired pack. `verdict` is `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`; findings are exact `{severity,class,path,line,invariant,resolution}` objects.

Each paired `verification-commands.json` has exactly `{schema_version:"1",spec_id:"V2-068",review_kind:"paired",review_phase,candidate_sha,reviewed_base_sha,reviewed_head_sha,plan_path,review_plan_path,commands}`. `commands` is a nonempty ordered array of exact `{command,cwd,started_at,ended_at,exit_code,result,artifacts}` objects; `result` is `passed` or `failed`, and each artifact is exact `{path,sha256}` with a lowercase 64-hex digest. Command authority is phase-aware: initial evidence uses `review_phase=slice`, null `candidate_sha`, and the slice/paired-review command set; refreshed evidence uses `review_phase=candidate_refresh`, `candidate_sha=reviewed_head_sha`, the manifest `reviewed_base_sha`, and the closed refresh command set. The `13-contract` refresh specifically uses Plan 14's ordinary active-candidate block instead of Plan 13's initial preview-only block; cross-phase preview commands are rejected. No phase accepts caller-substituted commands. Paired pack validates this schema, the exact plan/review paths, expected phase command set, all exit codes `0`, all results `passed`, artifact existence/hash, and equality with the paired attestation before accepting the directory.

Each final Markdown review starts with exact YAML frontmatter fields `schema_version`, `spec_id`, `review_kind: final`, `review_focus`, `reviewer_identity`, `model`, `reasoning_effort`, `candidate_sha`, `spec_sha256`, `plan_set_sha256`, `reviewed_at`, `recommendation`, and `findings`. `findings` is an array of exact `{severity,class,path,line,invariant,resolution}` objects and is the machine-readable source; narrative Markdown is explanatory only. The recommendation is one allowed final verdict and may be `APPROVE_PRODUCTION_READY` only when `findings` contains no P0-P2. Pack tests reject absent/duplicate/unknown fields, invalid finding objects, blocking recommendations, or hash mismatches before parsing narrative Markdown.

`candidate_sha` always means the immutable reviewed source commit produced after Plan 15 source verification and commit. The exact candidate manifest also records `reviewed_base_sha`, the reconciled V2-003/V2-033 integration base. Candidate-refresh attestations must use that exact base; pack verifies with Git that the base, every required component SHA, and candidate form the declared ancestry chain. Later commits may change only `docs/release/production-readiness/v2-068/**`; the gate proves `candidate_sha` is an ancestor and rejects any non-evidence path in `git diff --name-only candidate_sha..HEAD`. Evidence runners read these values from the manifest rather than recomputing them from an evidence-only descendant HEAD.

All implementation commits accumulate on the named `codex/v2-068-integration` branch created from the reconciled V2-003/V2-033 baseline. Slice worktrees may produce reviewed commits in parallel, but those commits are review checkpoints that are integrated into that branch and MUST NOT merge to a deployable branch, run a deployment migration job, or be released independently. The first deployable candidate is the Plan 15 source candidate after all five migrations `202607200068`, `202607210068`, `202607220068`, `202607230068`, and `202607240068` are present together; the migration scan must prove none was applied from an earlier partial candidate. This rule prevents the V2-038 lower-version migration from arriving after a deployed Plan 09 migration and prevents contract/runtime partial releases.

## Ordered Plans And Parallel Execution

| Order | Implementation | Paired review | Dependency and concurrency |
| --- | --- | --- | --- |
| 01–02 | Deep contract, facts, guards, problems, fixtures | Boundary/scope review (`high`) | First; publishes the only product contract. |
| 03–04 | Schema, immutable commercial revisions, forced RLS, all-tenant legacy account backfill, source-write fence | Migration/RLS review (`xhigh`) | After 02, accepted V2-068 spec amendment, and reviewed/merged V2-004 Plans 08/09; may then run parallel with 05 and Plan 07's pure Go work in disjoint files. Historical Plan 04 evidence is superseded. |
| 05–06 | Active cart, reconciliation, quote, payment-method eligibility | Commerce/money/privacy review (`xhigh`) | After 02; runtime delivery/Razorpay cases stay disabled until upstream contracts merge. |
| 07–08 | Stock account, import rebase trigger, commitments/consumption | Concurrency/stock review (`xhigh`) | After 02; may run parallel with 03 and 05. |
| 09–10 | Context schema, atomic admission, booking, legal fact application, exact-once release; then V2-038 Plan 02 refund extension before review | Transaction/idempotency/refund review (`xhigh`) | Requires 03/05/07 approvals and merged V2-071. Plan 09 integrates first on the non-deployable integration branch with refund-bearing paths disabled; the amended sole-owner V2-038 extension then rebases/integrates, and Plan 10 reviews the combined result before those paths enable. |
| 11–12 | Unregistered HTTP adapters and authorization inputs | HTTP/security/privacy review (`xhigh`) | After 09; edits only `internal/orderroot`. |
| 13–14 | Shared route/OpenAPI/generated-client contract lane | Contract/source-truth review (`high`) | After product slices integrate on `codex/v2-068-integration`; serialized with V2-071/V2-012 shared contract work and still non-deployable. |
| 15–16 | Shared runtime, jobs, observability, rollback, release evidence | Runtime/operations review (`xhigh`) | After 14 and the approved V2-012 spec amendment plus reviewed orderroot bridge are integrated into the same non-deployable branch; serialized with all shared runtime work. |
| 17 | Independent production-readiness verdict | Final verdict only | Last; cannot approve while external/operational evidence is missing. |

After the accepted spec amendment and V2-004 migration-authority dependency merge, Plans 03, 05, and Plan 07's pure stock-rule work may run concurrently in separate worktrees created from the reviewed Plan 01 commit. Plan 03 alone owns `202607200068` and its narrow `orderroot_00_seed_listing_stock_account` trigger, Plan 05 owns cart/quote Go, and Plan 07 owns stock Go plus `202607220068` after V2-025 reconciliation. Plan 07's later rebase trigger must compose after the seed trigger or prove equivalent account creation; it cannot remove continuous account coverage. Catalog-owner and shared/generated changes are external merged preconditions or later serialized integration work; no V2-068 product slice edits them. Plans 13 and 15 are deliberately serialized integrations and contain no unfinished business rules.

## Coverage Matrix

| Requirement | Plans |
| --- | --- |
| Deep module, commands/facts/problems/guards/fixtures | 01–02 |
| Tables, constraints, RLS, immutable snapshots/config, outbox | 03–04 |
| One active cart, revision conflicts, reconciliation, quote math/expiry/eligibility | 05–06 |
| Available-stock formula, rebase, commitments, consumption, overcommitment | 07–08 |
| Refund obligations, upstream snapshots, lock order, atomic admission, capacity, idempotency, lifecycle effects, release/expiry/reorder | 09–10 |
| Fourteen HTTP adapters, trusted scope, customer ownership, safe problems | 11–12 |
| Route registry/OpenAPI/generated clients/compatibility/forbidden scope | 13–14 |
| Wiring, guards, jobs, metrics, alerts, smoke, rollback, evidence | 15–16 |
| Independent final verdict | 17 |

## Reusable Execution Prompt

```text
Implement only V2-068 Plan NN from its named isolated worktree.
Read AGENTS.md, the active V2-068 spec, v2-foundation-spec-usage.md, Plan 00, the slice plan, and its paired review plan. Use codebase-memory-mcp before text search.
Use ponytail full, TDD, the named technology skills, and fresh verification. Stop at the smallest existing/native solution that satisfies the contract.
Do not import an unmerged worktree, edit another reservation, expose a transaction object, add a hold, call a provider/internal HTTP service inside the transaction, or edit shared/generated files from a product slice.
Make one scoped commit, then request the independent Luna review. Do not start a dependent slice without APPROVE_SLICE_SCOPE.
```

## Micro-Step Rule For Every Implementation Plan

Each numbered task is a milestone, not one work unit. The executor must check off its nested RED/run/minimal-code/GREEN/refactor steps in order. One micro-step creates one named test or one named function/table/fixture case and should take roughly 2–5 minutes. Never batch several tables, handlers, routes, or failure cases into one edit. After each RED command, record the expected failing test name/message; after each GREEN command, record exit `0` before moving to the next named symbol. The code/SQL shapes printed in the slice are contractual—if a missing merged upstream contract prevents filling a field exactly, stop the slice and amend/re-review the plan rather than using a generic map/JSON blob.

## Final Plan-Set Acceptance

- [ ] Every active V2-068 requirement maps to one implementation/review pair.
- [ ] Product slices own disjoint files and independently executable tests.
- [ ] Shared/generated changes exist only in Plans 13 and 15.
- [ ] All unmerged/missing dependencies are forbidden or explicit blockers rather than copied assumptions.
- [ ] Commands, expected results, failure behavior, rollback, and review evidence are exact.
- [ ] This plan set makes no implementation or production-readiness claim.
