spec_id: V2-003
title: Phase 1 Order Lifecycle
status: Phase 1 reset contract
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review before merge/use
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-13

# V2-003: Phase 1 Order Lifecycle

## Status

V2-003 is rewritten for the one-supermarket Phase 1 pilot. It is no longer a
full reservation saga spec.

The active scope is a simple backend-owned order lifecycle for one store and one
outlet, using Zapna's published catalog and stock as checkout authority. This
spec is an implementation-planning contract, not a production-readiness
approval.

## Purpose

Let a customer place an order from the published online catalog, let the backend
freeze the order snapshot, and let store staff move that order through payment,
picking, packing, rider handoff, and terminal delivery states.

## Phase 1 Scope

- Create orders from published Zapna catalog/listing/stock records only.
- Create an order only from a current V2-068 checkout quote and commit every
  required order-line quantity atomically with the order.
- Freeze item, quantity, price, MRP, stock, customer, address or pickup,
  serviceability decision id/version/reason, and payment-mode snapshots at
  order creation.
- Support manual payment and Razorpay prepaid payment states.
- Release orders to fulfillment only after the backend reaches
  `payment_skipped` or `paid`.
- Own legal state transitions for customer, operator, picker, and rider apps.
- Record a simple status timeline and audit trail for every state-changing
  action.
- Provide customer order history, eligible cancellation, and reorder-to-current-
  cart behavior without copying stale commercial facts.
- Keep `store_id`, `outlet_id`, and `tenant_id` in records even though Phase 1
  has one supermarket.

## Out Of Scope

- Pre-order stock holds, checkout-session reservation, re-reservation, broad
  reservation-abuse platform, or ERP/POS commit before order creation. Narrow
  order-bound stock commitments and exact-once release are owned by V2-068.
- Automated refunds, returns/RTO, settlement, wallet, loyalty, promotions, GST
  invoice automation, route optimization, 3PL, marketplace policy, or POS
  writeback.
- Live POS lookup during cart, checkout, payment, picking, or delivery.
- Any AI decision about order, payment, stock, picking, or delivery state.

## Dependencies And Foundation

- V2-004: Go API base, Postgres, RLS, request IDs, idempotency, API envelope.
- V2-024/V2-025/V2-029/V2-033/V2-035: published catalog and stock produced by
  approved import rows.
- V2-067: authenticated customer profile, selected address, and immutable
  address snapshot input.
- V2-068: server cart, current checkout quote, atomic stock commitment, release,
  and reorder reconciliation.
- V2-012 Razorpay: prepaid payment attempt creation and verification.
- V2-013: operator order board and manual recovery actions.
- V2-014: serviceability decision from pincode, radius, or manual area.
- V2-016: picker task state.
- V2-015/V2-028: first-party delivery assignment and delivery status.
- V2-026: roles and capabilities.
- V2-050: `/v1` API contract and generated clients.
- V2-038: later return/refund and paid-cancellation recovery; Phase 1 may keep
  paid cancellation operator/manual only until V2-038 is enabled.
- V2-039/V2-059/V2-071: optional promotion redemption, customer-approved line
  substitution, and scheduled-booking commands that participate in the shared
  V2-068 transaction/lock contract when enabled.
- Domain-owned pause config: default-off ordering, payment, fulfillment, and
  recovery guards live in the order/payment/fulfillment specs.

## Core Data Model

| Record | Purpose |
|---|---|
| `commerce_order` | One customer order with store, outlet, customer, address/pickup, serviceability snapshot, payment mode, totals, state, and version. |
| `commerce_order_item` | Frozen listing id, product name, SKU/barcode, pack/UOM, quantity, price, MRP, and stock snapshot. |
| `commerce_order_source` | Consumed cart/quote/context versions and V2-068 commitment group reference. |
| `commerce_order_payment` | Manual or Razorpay payment mode, amount, state, attempt reference, and verification timestamp. |
| `order_status_event` | Append-only state timeline with actor, source app, reason code, previous state, next state, and safe notes. |
| `order_idempotency_record` | Mutation key, request fingerprint, stored response, actor, and expiry. |
| `order_exception` | Manual recovery item for unavailable product, cancellation, payment mismatch, or delivery failure. |
| `customer_order_projection` | Customer-safe paginated summary derived from canonical orders, not a second state authority. |

All money fields use integer paise. Request bodies never provide trusted tenant,
store, or outlet IDs; the backend derives them from session, storefront, or
persisted order context.

## API Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/customer/orders` | Create from current V2-068 quote after full revalidation and atomic stock commitment. Requires `Idempotency-Key`. |
| `GET` | `/v1/customer/orders` | Paginated customer-owned order history with stable status filters. |
| `GET` | `/v1/customer/orders/{order_id}` | Customer-safe order detail and status timeline. |
| `POST` | `/v1/customer/orders/{order_id}/cancel` | Request cancellation when the backend returns the action as eligible. |
| `POST` | `/v1/customer/orders/{order_id}/reorder` | Reconcile source order lines into the current V2-068 cart. |
| `GET` | `/v1/operator/orders` | Operator order board projection for the active outlet. |
| `GET` | `/v1/operator/orders/{order_id}` | Operator detail with payment, pick, delivery, and exception state. |
| `POST` | `/v1/operator/orders/{order_id}/transitions` | Operator-only legal transitions such as cancel before picking or mark manual payment received. |
| `POST` | `/v1/internal/orders/{order_id}/payment-facts` | Payment service applies verified payment facts. |
| `POST` | `/v1/internal/orders/{order_id}/fulfillment-events` | Picker/rider modules request legal state transitions. |

Every mutation requires idempotency, expected order version, actor capability,
and an audited reason code when staff initiated.

Order-create request contains `quote_id`, `quote_version`, selected payment mode,
and the expected cart/context versions. It does not accept trusted prices,
totals, stock quantities, tenant/store/outlet ids, provider payment state, or a
client-created order id. V2-003 and V2-068 perform the order/commitment write in
one database transaction.

That transaction uses the V2-068 global relative lock order across quote/order,
optional delivery-window slot, optional promotion budget, ascending listing
stock accounts/snapshots, and child facts. V2-003 invokes typed in-process
domain commands while locks are held; it does not coordinate atomic order state
through internal HTTP calls.

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Customer | Create own order, list/read own orders, cancel only while allowed, and reorder into the current cart. |
| Operator | Read outlet orders, mark manual payment received, assign recovery owner, cancel before picking when policy allows. |
| Picker | Move assigned order into picking, mark picked/unavailable through V2-016, request packed transition. |
| Rider | Move assigned delivery through picked-up, delivered, or failed through V2-028/V2-015. |
| Owner/manager | Same as operator plus staff assignment oversight where V2-013 grants it. |
| System worker | Apply verified payment facts and fulfillment events through constrained service identity. |

## Domain Guards

| Guard | Default | Effect |
|---|---|---|
| `orders.phase1.enabled` | off | Allows new customer orders. |
| `orders.manual_payment.enabled` | on for pilot if prepaid is not selected | Allows `payment_skipped` or manual received flow. |
| `orders.razorpay_prepaid.enabled` | off | Allows Razorpay prepaid handoff through V2-012. |
| `orders.fulfillment_release.enabled` | off | Releases eligible orders to picker/rider flows. |
| `orders.operator_cancel.enabled` | off | Allows operator cancellation before picking. |
| `orders.recovery_events.enabled` | on | Keeps recovery/status visibility active during rollback. |
| `orders.customer_cancel.enabled` | off | Enables customer cancellation only for backend-returned eligible states. |
| `orders.customer_reorder.enabled` | off | Enables reorder reconciliation into V2-068 cart. |

Domain guards may stop new unsafe actions. They must not hide existing orders,
audit events, payment facts, or recovery paths.

## State Machine

Happy path:

```text
draft
-> payment_pending
-> paid
-> ready_for_picking
-> picking
-> packed
-> out_for_delivery
-> delivered
```

Manual payment path:

```text
draft
-> payment_skipped
-> ready_for_picking
```

Exception states:

```text
payment_failed
cancelled
cancel_pending_refund
unable_to_fulfill
delivery_failed
```

Legal transition rules:

- `draft` can be created only after catalog/listing/stock revalidation.
- `draft` plus all V2-068 commitments are created atomically. Failure to commit
  any line creates neither the order nor any surviving commitment.
- `payment_pending` is used only for Razorpay prepaid attempts.
- `paid` is set only by verified V2-012 payment facts.
- `payment_skipped` is set only for enabled manual/cash mode.
- When an enabled V2-039 promotion is held, the manual `payment_skipped`
  order commit redeems it in the same transaction. A Razorpay order-bound hold
  waits for the verified V2-012 paid/failure/expiry fact.
- Unpaid terminal payment failure/expiry or an eligible unpaid cancellation
  releases V2-068 commitments exactly once.
- A captured/verified paid order cannot report cancellation complete until
  V2-038/manual recovery records the required refund disposition. It may enter
  `cancel_pending_refund` while stock and payment recovery remain visible.
- `draft` and payment handoff require a current allowed V2-014 serviceability
  decision attached to the order snapshot unless the order is explicitly marked
  store-pickup.
- Picker and rider apps request transitions; the backend decides whether they
  are legal.
- V2-028 delivery task `start_delivery` is the normal trigger for order
  `out_for_delivery`; V2-028 terminal `delivered`, `failed`, or
  `store_pickup_fallback` maps back to the corresponding V2-003 order state.
- Terminal states cannot move back to active fulfillment states.
- Reorder never reopens or mutates the source order. It creates a reconciliation
  result against current V2-024/V2-068 facts.
- An accepted V2-059 substitution revises the order line only in the same
  transaction that V2-068 acquires candidate stock before releasing original
  stock and persists the unique downward-adjustment outbox fact.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Published stock says four units and customer orders five. | `POST /v1/customer/orders` rejects or caps before order creation; no payment handoff begins for invalid quantity. |
| Two customers order the last unit concurrently. | V2-068 deterministic stock locking commits one order; the loser receives a current cart/stock conflict and no partial order. |
| Address is not serviceable. | V2-003 rejects order creation/payment handoff unless V2-014 returns an allowed store-pickup or audited override decision. |
| Customer orders while a new import is under review. | Checkout reads the last published Zapna catalog/stock version only; pending import rows are invisible. |
| Manual/cash payment is selected. | Order enters `payment_skipped` and may release to picking if manual mode flag and store policy allow it. |
| Razorpay webhook arrives before client callback. | V2-012 verifies the event and posts a payment fact; V2-003 moves to `paid` idempotently. |
| Customer cancels after verified payment. | Order enters the allowed paid-cancellation recovery path; it is not reported cancelled until refund disposition is recorded. |
| Customer reorders an old order. | V2-068 adds only currently published/addable lines and returns changed, capped, unavailable and unresolved items. |
| Customer app, picker app, and rider app disagree. | Apps refetch backend state; local app state is not authority. |
| Picker cannot find one paid item. | Picker records unavailable item; order enters or remains in a recoverable fulfillment exception handled by the operator. |
| Operator pauses new ordering during an incident. | `orders.phase1.enabled` stops new orders but existing order reads, recovery, and audit remain available. |
| Phase 2 POS writeback fails later. | V2-003 order remains Zapna source of truth; POS writeback creates a separate reconciliation task outside Phase 1. |

## Verification Evidence Required

- OpenAPI examples for create/read/operator/internal transition routes.
- Unit tests for every legal and forbidden state transition.
- Idempotency replay tests for duplicate order creation and staff transitions.
- Permission tests for customer, operator, picker, rider, owner, and service
  identities.
- Integration tests proving checkout uses published catalog/stock, not pending
  import or POS state.
- Concurrent order/stock tests proving atomic all-line commitment and no
  oversell, plus exact-once unpaid release tests.
- Cross-domain create/cancel/substitution tests proving the V2-068 global lock
  order, in-process commands, atomic promotion/slot/stock facts, and no
  deadlock/partial release.
- Payment tests for manual mode, Razorpay paid fact, duplicate payment fact, and
  payment failure.
- Fulfillment tests for picker unavailable item, packed transition, rider
  picked-up/delivered/failed transitions, and stale expected version.
- Rollback tests proving disabled domain guards block new actions while
  preserving reads and recovery.
- Customer-history ownership/pagination, cancellation eligibility, paid refund-
  pending, and reorder reconciliation tests.

## Foundation Usage Evidence

- Owning product/spec slice: V2-003 order lifecycle.
- Foundation owner for API/runtime/RLS/idempotency: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, full pre-order reservation
  saga, live POS/ERP, PhonePe, automatic refunds without V2-038.
- New foundation introduced: No.

## Definition Of Done

- The rewritten Phase 1 order lifecycle is implemented with Postgres-backed
  state, idempotency, RLS, generated `/v1` clients, and audit events.
- Orders can be created only from published Zapna catalog/stock.
- Order creation and V2-068 stock commitments are atomic; import rebases,
  payment expiry/failure and cancellation preserve exact stock accounting.
- Manual and Razorpay payment states are backend-owned and tested.
- Picker/rider/operator transitions are legal-state guarded.
- Customer history, eligible cancellation and current-fact reorder are explicit,
  ownership-scoped, versioned and tested.
- Thought experiments above pass with automated or documented evidence.
- No pre-order reservation session, automatic refund without V2-038, POS checkout authority, 3PL,
  route optimization, wallet, loyalty, promotions, returns/RTO, or GST invoice
  automation is introduced by this spec.
