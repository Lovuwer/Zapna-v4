spec_id: V2-068
title: Phase 1 Server Cart, COD Admission, And Stock Commitments
status: Active bounded-pilot contract
production_readiness: Pending implementation and candidate-bound journey
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-068: Phase 1 Server Cart, COD Admission, And Stock Commitments

## Authority

V2-068 owns the server cart, checkout preview, and one atomic `admit_order`
transaction. It is the only path from customer intent to an order and stock/
window commitment.

## Phase 1 Scope

- One authenticated customer, one active cart, one pilot outlet, delivery only.
- Cart lines reference V2-024 listing IDs and desired integer quantities.
- Every read reconciles current visibility, image readiness, fixed pack, price,
  stock, and orderability; the server returns the authoritative bill in paise.
- Checkout preview binds the selected V2-067 address/version, current V2-014
  serviceability decision, one V2-071 window, current commercial configuration,
  and COD as the only payment method.
- `admit_order` revalidates all inputs and atomically creates the V2-003 order,
  freezes lines/fees/address/window, commits every stock line, consumes one
  window-capacity unit, and records one idempotency result — or changes nothing.
- The same idempotency key and canonical payload returns the original result;
  a payload mismatch fails.
- After admission, cart cleanup may be retried without affecting the order.

## Stock Rules

All money is integer paise. Stock decrement and transition are exact-once
ledgered operations. Picker unavailability closes that line commitment without
returning the missing units to sellable availability, sets the listing to zero,
and reduces COD due by the frozen line total; all-unavailable cancels and
releases the window without returning missing units. Customer cancellation
before the first `picked` line atomically returns only commitments still in the
reserved/pickable state and releases capacity once; unavailable commitments
remain closed and zeroed. Every per-line settlement is compare-and-set and
idempotent. Stock never goes negative.

## Deferred

Razorpay/prepaid, pickup/pay-at-pickup, promotions/coupons/tips, stock holds
before admission, multiple stores/carts, reorder, substitutions, physical-count
reconciliation, automated return disposition, and provider refund state are
deferred.

## Interfaces

Generated V2-050 contracts cover cart read/replace/reconcile, checkout preview,
available COD method, order admission, and order reads. Clients cannot submit
tenant/store/price/stock authority.

## Acceptance

Tests cover stale price/stock/address/window, insufficient stock, capacity
races, mixed-line atomicity, idempotent retry/mismatch, cancellations, and
partial/all unavailability. The cross-app journey must place a real COD order
from a real published product without direct database changes.
