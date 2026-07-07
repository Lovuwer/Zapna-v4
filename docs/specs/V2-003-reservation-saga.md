spec_id: V2-003
title: Phase 1 Order Lifecycle
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review before merge/use
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-04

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
- Freeze item, quantity, price, MRP, stock, customer, address or pickup,
  serviceability decision id/version/reason, and payment-mode snapshots at
  order creation.
- Support manual payment and Razorpay prepaid payment states.
- Release orders to fulfillment only after the backend reaches
  `payment_skipped` or `paid`.
- Own legal state transitions for customer, operator, picker, and rider apps.
- Record a simple status timeline and audit trail for every state-changing
  action.
- Keep `store_id`, `outlet_id`, and `tenant_id` in records even though Phase 1
  has one supermarket.

## Out Of Scope

- Full stock reservation saga, hold expiry, re-reservation, stock hold abuse
  controls, or ERP/POS commit before order creation.
- Automated refunds, returns/RTO, settlement, wallet, loyalty, promotions, GST
  invoice automation, route optimization, 3PL, marketplace policy, or POS
  writeback.
- Live POS lookup during cart, checkout, payment, picking, or delivery.
- Any AI decision about order, payment, stock, picking, or delivery state.

## Dependencies And Foundation

- V2-004: Go API base, Postgres, RLS, request IDs, idempotency, API envelope.
- V2-024/V2-025/V2-029/V2-033/V2-035: published catalog and stock produced by
  approved import rows.
- V2-012 Razorpay: prepaid payment attempt creation and verification.
- V2-013: operator order board and manual recovery actions.
- V2-014: serviceability decision from pincode, radius, or manual area.
- V2-016: picker task state.
- V2-015/V2-028: first-party delivery assignment and delivery status.
- V2-026: roles and capabilities.
- V2-050: `/v1` API contract and generated clients.
- Domain-owned pause config: default-off ordering, payment, fulfillment, and
  recovery guards live in the order/payment/fulfillment specs.

## Core Data Model

| Record | Purpose |
|---|---|
| `commerce_order` | One customer order with store, outlet, customer, address/pickup, serviceability snapshot, payment mode, totals, state, and version. |
| `commerce_order_item` | Frozen listing id, product name, SKU/barcode, pack/UOM, quantity, price, MRP, and stock snapshot. |
| `commerce_order_payment` | Manual or Razorpay payment mode, amount, state, attempt reference, and verification timestamp. |
| `order_status_event` | Append-only state timeline with actor, source app, reason code, previous state, next state, and safe notes. |
| `order_idempotency_record` | Mutation key, request fingerprint, stored response, actor, and expiry. |
| `order_exception` | Manual recovery item for unavailable product, cancellation, payment mismatch, or delivery failure. |

All money fields use integer paise. Request bodies never provide trusted tenant,
store, or outlet IDs; the backend derives them from session, storefront, or
persisted order context.

## API Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/customer/orders` | Create an order from current cart or submitted lines after catalog/stock revalidation. Requires `Idempotency-Key`. |
| `GET` | `/v1/customer/orders/{order_id}` | Customer-safe order detail and status timeline. |
| `GET` | `/v1/operator/orders` | Operator order board projection for the active outlet. |
| `GET` | `/v1/operator/orders/{order_id}` | Operator detail with payment, pick, delivery, and exception state. |
| `POST` | `/v1/operator/orders/{order_id}/transitions` | Operator-only legal transitions such as cancel before picking or mark manual payment received. |
| `POST` | `/v1/internal/orders/{order_id}/payment-facts` | Payment service applies verified payment facts. |
| `POST` | `/v1/internal/orders/{order_id}/fulfillment-events` | Picker/rider modules request legal state transitions. |

Every mutation requires idempotency, expected order version, actor capability,
and an audited reason code when staff initiated.

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Customer | Create own order, read own order, cancel only while allowed by backend state. |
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
unable_to_fulfill
delivery_failed
```

Legal transition rules:

- `draft` can be created only after catalog/listing/stock revalidation.
- `payment_pending` is used only for Razorpay prepaid attempts.
- `paid` is set only by verified V2-012 payment facts.
- `payment_skipped` is set only for enabled manual/cash mode.
- `draft` and payment handoff require a current allowed V2-014 serviceability
  decision attached to the order snapshot unless the order is explicitly marked
  store-pickup.
- Picker and rider apps request transitions; the backend decides whether they
  are legal.
- V2-028 delivery task `start_delivery` is the normal trigger for order
  `out_for_delivery`; V2-028 terminal `delivered`, `failed`, or
  `store_pickup_fallback` maps back to the corresponding V2-003 order state.
- Terminal states cannot move back to active fulfillment states.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Published stock says four units and customer orders five. | `POST /v1/customer/orders` rejects or caps before order creation; no payment handoff begins for invalid quantity. |
| Address is not serviceable. | V2-003 rejects order creation/payment handoff unless V2-014 returns an allowed store-pickup or audited override decision. |
| Customer orders while a new import is under review. | Checkout reads the last published Zapna catalog/stock version only; pending import rows are invisible. |
| Manual/cash payment is selected. | Order enters `payment_skipped` and may release to picking if manual mode flag and store policy allow it. |
| Razorpay webhook arrives before client callback. | V2-012 verifies the event and posts a payment fact; V2-003 moves to `paid` idempotently. |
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
- Payment tests for manual mode, Razorpay paid fact, duplicate payment fact, and
  payment failure.
- Fulfillment tests for picker unavailable item, packed transition, rider
  picked-up/delivered/failed transitions, and stale expected version.
- Rollback tests proving disabled domain guards block new actions while
  preserving reads and recovery.

## Definition Of Done

- The rewritten Phase 1 order lifecycle is implemented with Postgres-backed
  state, idempotency, RLS, generated `/v1` clients, and audit events.
- Orders can be created only from published Zapna catalog/stock.
- Manual and Razorpay payment states are backend-owned and tested.
- Picker/rider/operator transitions are legal-state guarded.
- Thought experiments above pass with automated or documented evidence.
- No full reservation saga, automated refunds, POS checkout authority, 3PL,
  route optimization, wallet, loyalty, promotions, returns/RTO, or GST invoice
  automation is introduced by this spec.
