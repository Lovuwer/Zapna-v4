spec_id: V2-028
title: Phase 1 First-Party Delivery Claim And Completion
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-028: Phase 1 First-Party Delivery Claim And Completion

## Status And Purpose

V2-028 owns first-party delivery tasks after an order is packed. Eligible
packed tasks enter one outlet rider pool automatically; the first active rider
whose atomic claim succeeds owns the task.

There is no operator assignment step, route optimizer, batching system, or 3PL
adapter in the pilot.

## Phase 1 Scope

- Automatically create or expose one rider-pool task when an eligible delivery
  order is packed and its frozen timing permits release.
- Show eligible tasks to active riders for the outlet.
- Let the first valid claim win atomically.
- Let the assigned rider open external Google Maps navigation, confirm store
  pickup, start delivery, confirm COD collection when required, and mark
  delivered or failed.
- Reveal an alternate receiver phone only to the assigned rider after
  supermarket pickup and until delivery/failure, with audited access and no
  phone in logs/telemetry.
- Require a controlled failure reason and return to the supermarket after a
  failed delivery.
- Expose backend-owned customer status without live rider mapping.

## Out Of Scope

- Operator assignment/reassignment, offer ranking, rider rejection workflow,
  route optimization, batching, sequencing, 3PL, background location, live
  customer map, delivery OTP, photo/signature proof, tips, surge pricing,
  express SLA, or multi-outlet dispatch.
- Store pickup orders. V2-016 owns their picker handoff and completion.
- Return stock restoration. An operator may restore only after confirming
  returned goods are sellable.

## Deep Module Boundary

The `deliverytasks` module exposes one interface for pool reads, atomic claim,
pickup/start/delivered/failed transitions, and safe operator recovery reads.
Apps and HTTP handlers cannot mutate task repositories directly.

V2-003 consumes typed delivery facts for customer order status. V2-071 supplies
an immutable window snapshot and task release time but never changes delivery
task state.

## Dependencies

- V2-003: order and customer-visible state.
- V2-012: prepaid fact and refund state; no rider payment authority.
- V2-014/V2-070: frozen serviceability/address pin and external Google Maps
  navigation handoff.
- V2-015: rider Android UI consuming this contract.
- V2-016: packed/handoff readiness.
- V2-026: rider/operator capabilities.
- V2-050: generated `/v1` clients.
- V2-067: receiver snapshot and bounded phone disclosure.
- V2-071: immutable delivery-window and release-time snapshot.

## Data Model And Invariants

| Record | Purpose |
|---|---|
| `delivery_task` | Order, outlet, address/receiver snapshot references, window snapshot, state, assigned rider, version, and timestamps. |
| `delivery_task_event` | Append-only release, claim, pickup, delivery, failure, and recovery facts. |
| `rider_availability` | Operator-created rider account's active/inactive outlet availability. |
| `delivery_failure` | Controlled reason, safe note, return-required state, operator sellable disposition, and audit reference. |
| `cash_custody_event` | COD amount in integer paise, collection method (`cash` or supermarket-owned QR), rider collection confirmation, operator deposit confirmation, actor, and timestamps. |

Required invariants:

- One delivery order has at most one active task.
- Task creation/release is idempotent and occurs automatically from the packed
  order fact.
- Claim locks the task, rechecks `available`, outlet, rider role/active state,
  release time, expected version, and then assigns exactly one rider.
- Only the assigned rider can advance the task. Receiver contact additionally
  requires `picked_up`.
- Receiver contact access starts at `picked_up`, ends at
  delivered/failed/cancelled, and every reveal is audited.
- COD delivery cannot complete before the assigned rider confirms cash or
  supermarket-owned-QR collection.
- Operator deposit confirmation records custody only; it does not change
  customer payment provider state or create Zapna money custody.
- Failed delivery records return required. Stock remains unavailable until an
  operator explicitly marks returned units sellable through the owning stock
  recovery command.

## HTTP Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/rider/delivery-pool` | List outlet tasks currently eligible to claim. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/claim` | Atomically claim an available task. Requires idempotency and expected version. |
| `GET` | `/v1/rider/delivery-tasks/{task_id}` | Read assigned task and bounded receiver/navigation facts. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/picked-up` | Confirm supermarket handoff. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/start-delivery` | Move order to `out_for_delivery`. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/cod-collected` | Record assigned-rider amount and `cash|store_qr` collection method. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/delivered` | Confirm delivery; no OTP or media. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/failed` | Record controlled reason and required store return. |
| `GET` | `/v1/operator/delivery-tasks` | Read pool, active, failed, and return-required tasks. |
| `POST` | `/v1/operator/delivery-tasks/{task_id}/deposit-confirmed` | Confirm rider COD deposit custody. |
| `POST` | `/v1/operator/delivery-tasks/{task_id}/return-disposition` | Confirm whether returned goods are sellable; invokes owning stock recovery. |

All mutations require `Idempotency-Key`, expected version, actor scope, and
audited controlled reasons where applicable.

## State Machine

```text
available
-> claimed
-> picked_up
-> out_for_delivery
-> delivered
```

Exception states:

```text
failed_return_required
failed_returned
cancelled
```

Rules:

- A packed delivery order enters `available` automatically at its frozen task
  release time. No operator approval is required.
- Concurrent claims yield one winner. Losers receive the current task result and
  refresh their pool.
- Customer self-cancellation is impossible after the first picker line is
  `Picked`, so a task reaching this module cannot be customer-cancelled.
- `delivered` requires a simple confirmation modal. COD additionally requires
  `cod-collected`; prepaid does not.
- `failed` requires a reason and keeps prepaid refund operator-assisted.
- Terminal states cannot return to active delivery states.

Stable problems include:

```text
delivery_task.not_available
delivery_task.claim_conflict
delivery_task.not_assigned_rider
delivery_task.release_not_reached
delivery_task.cod_collection_required
delivery_task.version_conflict
delivery_task.return_disposition_required
```

## Roles And Guards

| Actor | Allowed behavior |
|---|---|
| Rider | Read pool, claim one eligible task, read own task, navigate, collect COD, deliver, or fail. |
| Picker | Publish packed/handoff readiness; cannot assign a rider. |
| Operator/owner | Read recovery board, confirm COD deposit, and record returned-goods disposition; cannot choose the winning rider. |
| Customer | Read safe status on own order; cannot read rider location or workforce facts. |

| Guard | Default | Effect |
|---|---|---|
| `delivery.phase1.enabled` | off | Enables task release and pool reads. |
| `delivery.rider_claim.enabled` | off | Enables atomic first-party rider claims. |
| `delivery.rider_status.enabled` | off | Enables pickup/delivered/failed actions. |
| `delivery.cod_custody.enabled` | off | Enables COD collection/deposit facts. |

Disabling new claims never hides accepted tasks, receiver privacy cleanup,
audit, COD custody, or failed-return recovery.

## Failure Behavior

| Scenario | Required behavior |
|---|---|
| Two riders claim simultaneously. | Exactly one commits; no manual arbitration or duplicate assignment. |
| No rider is available. | Task remains in the pool; operator sees the blocker but does not assign it. |
| Rider loses network after a mutation. | No offline mutation is queued; online idempotent replay returns the committed result. |
| Rider fails delivery. | COD remains unpaid unless collected; prepaid refund is operator-assisted; goods require store return and sellable confirmation. |
| Receiver phone is requested after terminal state. | Deny and record no new disclosure. |
| Google Maps is unavailable. | Task state remains authoritative; rider may retry external navigation without changing delivery state. |

## Verification Evidence Required

- Concurrent claim tests proving exactly one assigned rider.
- RLS/object-predicate tests for active/inactive and assigned/unassigned riders.
- Idempotency and expected-version tests for every mutation.
- COD sequencing and integer-paise custody tests.
- Receiver phone reveal, audit, terminal revocation, and log-scrubbing tests.
- Packed-task automatic release and frozen timing tests.
- Failed-return tests proving stock cannot restore before operator sellable
  confirmation.
- OpenAPI/generated-client and Android rider integration tests.

## Definition Of Done

- Eligible packed orders enter the first-party rider pool automatically.
- The first valid rider claim wins atomically.
- Assigned riders can complete delivery or record failure without OTP/media.
- COD custody, receiver privacy, and return recovery are explicit.
- No manual dispatch, optimizer, batching, 3PL, live map, or proof-of-delivery
  subsystem is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-028 first-party delivery tasks.
- Foundation owners: V2-004 runtime/RLS/idempotency, V2-026 capabilities,
  V2-050 OpenAPI/generated clients, and V2-001 release evidence.
- Existing V2-003/V2-015/V2-016/V2-071 seams are extended.
- Forbidden/deferred: V2-048, manual dispatch, route optimization, batching,
  3PL, live tracking, OTP/media proof, and multi-outlet.
- New foundation introduced: No.
