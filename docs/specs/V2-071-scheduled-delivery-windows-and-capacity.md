spec_id: V2-071
title: Phase 1 Delivery Windows And Capacity
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires admission race evidence
updated_for: single-supermarket delivery pilot
updated_at: 2026-08-10

# V2-071: Phase 1 Delivery Windows And Capacity

## Scope

The pilot owner configures a small set of two-hour delivery windows in
Asia/Kolkata with a positive integer order capacity. Customer checkout lists
only future enabled windows. V2-068 consumes one capacity unit inside the same
transaction that admits the order and releases it exactly once on eligible
pre-picking cancellation or all-line unavailability.

No separate reservation/hold or reaper exists. Merely viewing or selecting a
window does not consume capacity. Concurrent final-slot admissions allow
exactly one winner.

## Deferred

Pickup windows, per-zone capacity, picker/rider capacity models, dynamic slots,
lead-time optimization, after-hours preorder policy, holiday calendars,
overbooking, forecasting, and automatic schedule generation are deferred.

## Acceptance

Tests cover timezone boundaries, disabled/past windows, exact final-slot races,
atomic rollback with order/stock, and exact-once release. The customer journey
proves one configured window appears, is admitted, and is retained throughout
fulfilment.
