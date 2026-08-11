spec_id: V2-003
title: Phase 1 COD Order And Fulfilment Lifecycle
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires the cross-app journey
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-003: Phase 1 COD Order And Fulfilment Lifecycle

## Authority

V2-068 atomically admits an order. V2-003 then owns its legal lifecycle and
immutable event history. Customer, operator, picker, and rider applications are
adapters over this one state; none may maintain a competing status machine.

## Phase 1 Lifecycle

```text
confirmed
→ scheduled
→ picking
→ packed
→ rider_claimed
→ out_for_delivery
→ delivered
```

Terminal alternatives are `cancelled` and `delivery_failed`. Transitions are
server-validated, monotonic except for an explicit retry from a recorded
delivery failure, and appended to an immutable event history.

## Required Behavior

- One invited supermarket, one outlet, delivery only, and COD only.
- Immutable order lines snapshot listing identity, approved name, fixed pack,
  integer-paise unit price, quantity, line total, fees, delivery address, and
  selected window.
- Picker work is available from the scheduled release time and is atomically
  self-claimed by one picker.
- Each line becomes `picked` or `unavailable`. No substitution is offered.
- An unavailable line closes its stock commitment exactly once without adding
  the missing units back to sellable stock, records the pilot listing at zero
  available pending a new import, and reduces COD due by the frozen line total.
  If every line is unavailable, the order is cancelled and no delivery task is
  created.
- Packing creates one delivery task. One rider atomically self-claims it.
- The rider records pickup/out-for-delivery and either exact COD collection
  followed by delivery, or a delivery failure.
- Customer cancellation is allowed only before the first line is marked
  `picked`. Its one atomic settlement returns only commitments that are still
  reserved/pickable and releases capacity once. A commitment already closed as
  `unavailable` remains terminal and its missing units remain unavailable.
- Automatic all-unavailable cancellation returns no line stock; it only closes
  the order and releases capacity once.
- Every retryable mutation uses a stable idempotency identity and detects
  payload mismatch.

## Deferred

Prepaid payment, Razorpay, refunds, pickup, substitutions, barcode/weight
workflows, manual dispatch, FleetOps, proof-of-delivery media, live tracking,
offline mutation queues, automated returns, reorder, and accounting settlement
are deferred. No Phase 1 path may depend on them.

## Acceptance

Focused tests cover legal/illegal transitions, concurrent claims,
partial/all-line unavailability, cancellation races, exact-once releases,
integer-paise COD adjustment, and idempotent retry. The candidate-bound
cross-app journey must use one order identifier from customer admission through
operator observation, picker, rider, and final customer status.
