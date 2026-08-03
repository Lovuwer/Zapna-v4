spec_id: V2-003
title: Phase 1 Order Lifecycle
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review before merge/use
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-003: Phase 1 Order Lifecycle

## Status And Purpose

V2-003 owns the legal lifecycle of one supermarket order after V2-068 Atomic
Order Admission constructs it. It is not a general reservation saga.

Zapna records commerce and fulfilment facts but is not the seller, invoice
issuer, payment merchant, settlement party, or owner of customer money.

## Phase 1 Scope

- Every order is bound to one supermarket and that supermarket's sole outlet;
  delivery and optional store pickup never cross that boundary.
- Razorpay prepaid, delivery COD collected as cash or supermarket-owned QR, and
  pay-at-pickup.
- Immutable order, line, price, fee, address/receiver, serviceability, payment,
  and fulfilment-window snapshots.
- Ten-minute initial expiry for `awaiting_payment`.
- Picker self-claim and line-level `Picked`/`Unavailable`, official Expo Camera
  barcode evidence, positive integer `picked_weight_g` facts, and bounded
  checkout-authorized substitutions.
- Customer cancellation until, but not including, the first `Picked` line.
- Automatic narrow Razorpay refunds for accepted pre-pick cancellation and
  picker-confirmed unavailable lines.
- Automatically assigned first-party delivery and picker-completed store pickup.
- Customer history, status timeline, cancellation eligibility, and reorder into
  a fresh current cart.

## Out Of Scope

- Pre-order reservation sessions, separate stock/window holds, marketplace
  settlement, Zapna money custody, wallet, loyalty, coupons, broad returns
  platform, 3PL, POS/ERP lookup/writeback, or AI order decisions.

## Dependencies

- V2-004: transaction, RLS, idempotency, audit, and problem envelope.
- V2-012: store-scoped Razorpay execution and verified payment/refund facts.
- V2-013: operator board and exception recovery.
- V2-014/V2-067/V2-070: customer, address, receiver, pin, and serviceability
  snapshots.
- V2-016: picker claim, line resolution, packed, and pickup handoff.
- V2-028: automatic assignment and delivery facts.
- V2-038: narrow refund-intent policy for pre-pick cancellation and unavailable
  lines; broader post-delivery returns remain deferred.
- V2-040: supermarket-issued completion invoice.
- V2-050: `/v1` OpenAPI and generated clients.
- V2-068: cart/quote, atomic admission, stock commit/release/consume.
- V2-071: delivery/pickup capacity and immutable window snapshot.
- V2-059: checkout authorization, bounded candidates, and immutable
  substitution decisions.
- V2-075: private FleetOps/VROOM advisory assignments, routing, tracking, and
  replay/fallback boundary.

## Data Model

| Record | Purpose |
|---|---|
| `commerce_order` | Customer/outlet, mode, payment, totals, window, state, first-picked timestamp, version, and expiry. |
| `commerce_order_item` | Frozen listing, name, pack/UOM, quantity, selling price, optional MRP, optional positive integer `picked_weight_g` fact, line state, substitution decision, and unavailable/refund facts. |
| `commerce_order_source` | Consumed quote/context/catalog/stock/window versions and commitment group. |
| `commerce_order_payment` | Razorpay/COD/pay-at-pickup, amount due/paid/refunded in paise, provider attempt, and state. |
| `order_status_event` | Append-only actor/source/reason/previous/next customer-safe timeline. |
| `order_exception` | Payment ambiguity, unavailable/substitution decision, failed delivery, return-disposition, POD, or replay recovery. |

All money uses integer paise. Tenant/outlet/customer identity is derived from
authenticated and persisted context, never trusted request fields.

## Atomic Admission

`POST /v1/customer/orders` is an adapter to the single V2-068
`admit_order` command. One transaction commits:

```text
order + every order item
+ every stock commitment
+ one delivery/pickup booking
+ quote/cart consumption
```

Failure creates none of them. Razorpay is called only after this transaction
commits and the order is `awaiting_payment`. COD/pay-at-pickup orders enter the
scheduled fulfilment path immediately.

## Order-Root Seam

Every HTTP adapter, payment worker, expiry worker, picker action, rider action,
and customer cancellation crosses the V2-068 `orderroot` interface. V2-003
defines legal lifecycle policy; callers do not open a transaction or mutate
order, stock, booking, idempotency, refund-intent, or outbox repositories
directly.

For every accepted mutation, the `orderroot` implementation follows the V2-068
global order: lock the V2-004 idempotency record first, then the quote or
existing order root, capacity, and stock. It commits the lifecycle transition
plus all required stock, capacity, successful idempotency result,
refund-obligation, audit, and outbox facts in one tenant-scoped transaction.
External provider calls occur only after commit.

## API Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/customer/orders` | Atomically admit from a current quote and selected window. |
| `GET` | `/v1/customer/orders` | Paginated own-order history. |
| `GET` | `/v1/customer/orders/{order_id}` | Own safe detail, status, refund, and available actions. |
| `POST` | `/v1/customer/orders/{order_id}/cancel` | Cancel only while no line has reached `Picked`. |
| `POST` | `/v1/customer/orders/{order_id}/reorder` | Reconcile lines into a fresh current cart. |
| `GET` | `/v1/operator/orders` | Outlet order/exception board. |
| `GET` | `/v1/operator/orders/{order_id}` | Scoped payment, pick, delivery/pickup, and recovery facts. |
| `POST` | `/v1/internal/orders/{order_id}/payment-facts` | Apply verified V2-012 facts exactly once. |
| `POST` | `/v1/internal/orders/{order_id}/fulfilment-facts` | Apply constrained V2-016/V2-028 facts exactly once. |

Every mutation requires idempotency, expected version, actor capability, and a
controlled audited reason where staff/system initiated.

## Canonical And Customer-Visible State

Canonical lifecycle:

```text
Razorpay:
awaiting_payment -> confirmed -> scheduled -> picking -> packed
-> rider_accepted -> out_for_delivery -> delivered

COD delivery:
confirmed -> scheduled -> picking -> packed
-> rider_accepted -> out_for_delivery -> delivered

store pickup:
confirmed -> scheduled -> picking -> packed
-> ready_for_pickup -> collected
```

Order exception states:

```text
payment_expired
cancelled
delivery_failed
unable_to_fulfil
```

Payment and refund state are orthogonal to order fulfilment. A partial refund
may be `refund_pending` or `refunded` while the order remains `picking`,
`packed`, or later. Customer status projection may show the refund state beside
the current order state; it must not replace the canonical order state.

Customer UI may render:

```text
Awaiting payment
Confirmed
Scheduled
Picking
Packed
Rider accepted
Out for delivery
Ready for pickup
Delivered
Collected
Cancelled
Refund pending
Refunded
Delivery failed
```

## Legal Rules

- `awaiting_payment` lasts 10 minutes from admission. Only verified V2-012
  evidence confirms it; expiry atomically cancels and releases stock/window.
- COD and pay-at-pickup do not use Razorpay. They enter `confirmed`.
- Scheduled picker work becomes claimable at the frozen
  `picking_release_at`.
- The first successful picker line transition to `Picked` records
  `first_picked_at`. From that commit onward customer cancellation is rejected.
- An accepted pre-pick cancellation immediately cancels the picker task,
  releases unconsumed stock/window, and for prepaid creates the exact
  remaining unallocated captured-liability obligation in the same transaction.
  If nothing is captured, it creates no refund obligation.
- `Unavailable` releases only that line, sets its online availability to zero
  pending operator review, and creates an exact prepaid refund or lowers
  COD/pay-at-pickup amount due.
- If every line is unavailable, cancel the order, release the window, and
  allocate/refund only the remaining unallocated captured liability after prior
  line obligations, including the delivery fee. COD/pay-at-pickup closes unpaid.
- A partial shortage never adds a delivery fee, reruns minimum-order
  eligibility, or cancels the remaining order.
- When the admitted order permits substitution and V2-059 returns a valid
  server candidate, the picker may select it. The immutable substitution fact
  never changes the payable amount, tax, or quantity bounds. There is no live
  customer proposal/approval round trip.
- Barcode scans and positive integer `picked_weight_g` values are evidence
  facts only. The server validates the line and barcode; a scan or weight never
  mutates stock or money by itself.
- Packed delivery orders enter V2-028 automatic assignment. No operator manual
  assignment is required.
- Pickup completion is owned by the picker: confirm payment received when
  pay-at-pickup, then `Handed to customer`/`Collected`. No OTP or operator
  approval is required.
- Delivery completion is a rider confirmation. COD requires cash or
  supermarket-owned-QR collection first; operator deposit confirmation records
  later custody only.
- Failed delivery requires store return. Prepaid refund is operator-assisted;
  stock restores only after operator sellable confirmation.
- Terminal orders never return to active fulfilment.
- Reorder never mutates the source order or copies its old quote.

## Order-Root Concurrency

Payment confirmation, payment expiry, cancellation, and picker line mutation
lock the V2-004 idempotency record and then the order root before rechecking
current state. Exactly one conflicting transition can win:

- cancellation commits first: task becomes cancelled and picker mutation is
  rejected/refreshed;
- first `Picked` commits first: cancellation returns
  `order.cancellation_window_closed`.
- expiry/cancellation commits before a delayed verified capture: the order stays
  closed/released and the same transaction applying the capture creates a
  `late_capture_after_closed_order` full remaining-balance refund obligation;
  fulfilment never reopens.
- verified captured payment commits before expiry: the order confirms and the
  expiry attempt replays current state without release.

Barcode scans, POD uploads, and offline mutation replays cannot race the server
authority. Each queued action carries an idempotency key, expected order
version, actor, local sequence, and replay receipt; conflicting replay halts
the queue for explicit refresh and never predicts success.

## Guards

| Guard | Default | Effect |
|---|---|---|
| `orders.phase1.enabled` | off | Enables new admissions. |
| `orders.customer_cancel.enabled` | off | Enables server-returned pre-pick cancellation action. |
| `orders.fulfilment_release.enabled` | off | Enables picker/rider work release. |
| `orders.reorder.enabled` | off | Enables current-fact reorder. |

Disabling new actions never blocks expiry, release, refund reconciliation,
privacy cleanup, status reads, audit, or recovery.

V2-068 exclusively owns Razorpay/COD/pay-at-pickup eligibility guards. V2-003
consumes the admitted immutable mode and does not define duplicate mode guards.

## Verification Evidence Required

- Atomic order/stock/window admission and rollback tests.
- Interface-level tests proving adapters and workers cannot coordinate caller
  transactions or write order child repositories directly.
- Single-use quote and atomic successful-idempotency-result tests.
- Ten-minute expiry and verified-paid race tests.
- Concurrent cancel-versus-first-Picked tests proving exactly one result.
- Partial/all-unavailable tests for stock, availability zero, fee freeze, COD
  due, full/partial refund intents, and status.
- Barcode identity, positive integer `picked_weight_g`, checkout substitution permission,
  candidate validation, POD, and offline replay/conflict tests.
- Picker/rider/pickup legal-transition, authorization, idempotency, and stale
  version tests.
- FleetOps advisory assignment, VROOM route, deterministic Core fallback, and
  duplicate/out-of-order fact replay tests.
- Customer ownership/history/status/reorder tests.
- COD collection-before-delivered and operator deposit custody tests.
- Failed-return sellable-disposition tests.
- OpenAPI/generated-client and privacy/redaction tests.

## Parallel Worktree Contract

- The V2-003 worktree owns only lifecycle policy, state-transition fixtures,
  and their tests; it does not add order, stock, booking, or idempotency
  migrations.
- Its rule module is verified against stable data-only order facts and expected
  decisions. It does not import code from an unmerged V2-068 or V2-071 branch.
- After the rule contract is merged, the V2-068 integration worktree invokes it
  behind the `orderroot` interface and owns the cross-domain write transaction.
- Exact file paths and migration identifiers must be reserved in the
  implementation plan so concurrent worktrees have disjoint ownership.

## Definition Of Done

- V2-068 admission is the only order creation path.
- One backend lifecycle serves customer, operator, picker, and rider adapters.
- Pre-pick cancellation and picker-unavailable outcomes converge immediately and
  refund/adjust the exact accepted amount.
- Delivery and pickup work without manual approval or parallel state authority;
  FleetOps remains advisory and Core remains authoritative.
- Barcode, weight, bounded substitution, POD, tracking, multi-delivery advice,
  and offline replay are implemented only through their owning contracts, with
  no reservation session, 3PL, POS/ERP authority, or Zapna money custody.

## Foundation Usage Evidence

- Owning product/spec slice: V2-003 order lifecycle.
- Foundation owners: V2-004 runtime/RLS/idempotency, V2-026 capabilities,
  V2-050 OpenAPI/generated clients, and V2-001 release evidence.
- Existing V2-012/V2-016/V2-028/V2-068/V2-071 seams plus V2-059/V2-075 are
  extended.
- Forbidden/deferred: V2-048, PhonePe, marketplace settlement, live POS/ERP,
  3PL, and broad returns; FleetOps is never a second order/stock/payment
  authority.
- New foundation introduced: No.
