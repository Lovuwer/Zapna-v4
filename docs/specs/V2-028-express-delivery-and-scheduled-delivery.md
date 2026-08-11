spec_id: V2-028
title: Phase 1 Single-Order Delivery Task
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires the cross-app journey
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-028: Phase 1 Single-Order Delivery Task

## Authority

V2-028 owns the delivery task created after V2-016 packs an order with at least
one available line. It projects V2-003 state; it is not a dispatch platform.

## Phase 1 Behavior

```text
available → claimed → picked_up → out_for_delivery → delivered
                                      └────────────→ failed
```

- One delivery task per packed order.
- Eligible active riders for the sole outlet see the available task.
- Claim is an atomic first-valid-writer operation.
- The claimed rider receives only order-bound receiver/address facts, the
  delivery window, and exact integer-paise COD due.
- Google Maps is opened externally for navigation.
- `delivered` requires a durable exact-COD-collected fact when COD due is
  positive.
- Failure uses a small allowlist of reasons and keeps the order visible for
  manual pilot recovery; it does not automate stock or accounting changes.
- Mutations are tenant/outlet scoped, state checked, and idempotent.

## Deferred

Automatic assignment, rider ranking, multi-stop routing, FleetOps/VROOM,
express SLA, live location, ETA, proof media/signature/delivery OTP, cash
custody, automated reattempts/returns, 3PL adapters, and push are deferred.

## Acceptance

Tests prove task creation, claim races, actor/scope denial, illegal transition
denial, exact COD precondition, retry, and minimal receiver disclosure. The
cross-app journey proves the same task/order through rider and customer status.
