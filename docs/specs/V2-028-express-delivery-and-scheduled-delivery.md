spec_id: V2-028
title: Phase 1 Manual Delivery Assignment
status: Phase 1 reset contract
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-04

# V2-028: Phase 1 Manual Delivery Assignment

## Status

V2-028 is rewritten as manual first-party delivery assignment and delivery
status for the one-supermarket pilot. It no longer defines express delivery,
scheduled delivery, slot capacity, SLA refunds, route optimization, or 3PL.

The V2-071 extension may attach an immutable confirmed delivery-window snapshot
to an order. V2-028 consumes that snapshot and its `assignment_not_before`
instant, but never owns templates, slots, holds, bookings, or capacity. V2-072
may project customer-safe rider location from an active task; it never owns or
changes delivery-task state.

## Purpose

Let an operator assign a packed order to a first-party rider and let the rider
move the task through pickup, start-delivery, delivered, or failed states.

## Phase 1 Scope

- Create one delivery task per delivery order after the order is packed.
- Operator manually assigns or reassigns a first-party rider.
- Rider accepts the assigned task, sees pickup and customer address details,
  opens external map navigation, marks picked up, starts delivery, then marks
  delivered or failed.
- Phase 1 has no rider offer pool and no rider reject route. Reassignment is an
  operator action.
- After packing, the normal sequence is: V2-003 order `packed`; operator creates
  and assigns the V2-028 delivery task; V2-016 may request handoff readiness;
  rider pickup/start-delivery advances the backend delivery task and order
  state.
- Operator can see delivery blockers and failed delivery reason.
- Store pickup can remain a manual fallback if the pilot store supports it.
- Delivery status is backend-owned and exposed to customer, operator, and rider
  apps.
- For an order with a confirmed V2-071 booking, delivery-task creation remains
  V2-028-owned and manual rider assignment is rejected before the frozen
  `assignment_not_before` instant.

## Out Of Scope

- Express promises, scheduled slots, capacity engine, SLA engine, automated
  premium refunds, route optimization, batching, route sequencing, 3PL provider
  integration, background-location complexity, OTP/proof-of-delivery media,
  returns, RTO, surge pricing, tips, cold-chain, or multi-outlet dispatch.
- V2-071 owns scheduled-window templates, holds, confirmed bookings, release,
  and expiry; V2-072 owns optional raw samples and the customer-safe latest
  point. Neither extension transfers delivery-task authority from V2-028.

## Dependencies And Foundation

- V2-003: order lifecycle and packed/out-for-delivery/delivered transitions.
- V2-013: operator order board and rider assignment controls.
- V2-014: serviceability result attached to the order.
- V2-015: rider app screen and navigation handoff consumes this contract.
- V2-016: packed/handoff state from picker flow.
- V2-026: rider/operator capabilities.
- V2-050: generated `/v1` clients.
- V2-071: optional confirmed delivery-window snapshot and assignment timing.
- V2-072: optional tracking projection consumes task assignment/state without
  mutating it.
- Delivery-owned assignment/pause controls.

## Core Data Model

| Record | Purpose |
|---|---|
| `delivery_task` | Order id, store/outlet, customer address snapshot, optional immutable V2-071 booking/window snapshot, state, assigned rider, version, and timestamps. |
| `delivery_task_event` | Append-only timeline of assignment, accept, handoff readiness, pickup, start delivery, delivered, failed, and reassignment events. |
| `rider_availability` | Simple operator-maintained availability status for first-party riders. |
| `delivery_failure_reason` | Controlled reason code and safe note for failed delivery. |

Customer address details are shown only to the assigned rider and operator roles
that have order scope. Logs, metrics, and analytics use hashes or reason codes.

## API Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/operator/orders/{order_id}/delivery-task` | Create or ensure delivery task after packed state. |
| `POST` | `/v1/operator/delivery-tasks/{task_id}/assign` | Assign/reassign rider manually. Requires idempotency and expected version. |
| `GET` | `/v1/operator/delivery-tasks` | Operator delivery board. |
| `GET` | `/v1/rider/delivery-tasks` | Rider task list for assigned tasks only. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/accept` | Rider accepts assigned task. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/picked-up` | Rider marks order picked up from store. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/start-delivery` | Rider starts delivery after pickup; maps order to `out_for_delivery`. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/delivered` | Rider marks delivered. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/failed` | Rider marks failed with reason. |

All mutations require idempotency, expected version, actor scope, and audit.

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Operator | Create delivery task, assign/reassign rider, view failed delivery. |
| Owner/manager | Same as operator plus rider availability management. |
| Rider | Read assigned tasks, accept, mark picked up, start delivery, mark delivered, mark failed. |
| Customer | Read safe delivery state on own order. |
| Picker | Read handoff status only where assigned order requires it. |

## Delivery Guards

| Guard | Default | Effect |
|---|---|---|
| `delivery.phase1.enabled` | off | Enables delivery task surface. |
| `delivery.operator_assignment.enabled` | off | Allows manual rider assignment. |
| `delivery.rider_accept.enabled` | off | Allows rider accept action. |
| `delivery.rider_status.enabled` | off | Allows pickup/delivered/failed rider actions. |
| `delivery.store_pickup_fallback.enabled` | off | Allows operator to mark store pickup fallback where policy allows. |

Rollback blocks new assignment/status actions but keeps existing task reads,
audit, and recovery visible.

## State Machine

```text
pending_assignment
-> assigned
-> accepted
-> handoff_ready
-> picked_up
-> out_for_delivery
-> delivered
```

Exception states:

```text
assignment_blocked
failed
cancelled
store_pickup_fallback
```

Rules:

- Delivery task can be created only for eligible packed delivery orders.
- A task with a V2-071 booking cannot be assigned before its frozen
  `assignment_not_before`; slot fullness or hold state is never recomputed here.
- Only assigned rider can accept and advance rider states.
- Picker handoff readiness is allowed only after an operator-created delivery
  task exists and backend assignment rules allow handoff.
- `picked_up` confirms store handoff; `start-delivery` maps the V2-003 order to
  `out_for_delivery`.
- Operator can reassign before `picked_up`; after `picked_up`, reassignment
  requires a failure/recovery action.
- `delivered`, `failed`, `cancelled`, and `store_pickup_fallback` are terminal
  for the delivery task.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| No rider is available after packing. | Task stays `pending_assignment` or `assignment_blocked`; operator handles manual recovery. |
| Assigned rider cannot go. | Operator reassigns before pickup with audited reason. |
| Rider loses network after accepting. | Backend remains authoritative; rider app resubmits idempotent transition when online. |
| Rider marks delivered on stale screen after reassignment. | Backend rejects by expected version/assignment predicate. |
| Address is outside service area. | Delivery task is blocked unless an operator override exists from V2-014. |
| Customer asks for pickup instead. | Operator can use store pickup fallback only if the flag and store policy allow it. |
| Scheduled order is packed before its window. | Task may exist, but assignment is rejected until V2-071 `assignment_not_before`; V2-028 does not modify the booking. |
| Rider tracking is stale or disabled. | Delivery-task state is unchanged; V2-072 returns a safe stale/unavailable projection. |

## Verification Evidence Required

- State-machine unit tests for legal and forbidden transitions.
- Permission tests for operator, owner, assigned rider, unassigned rider,
  customer read, and wrong outlet.
- Idempotency tests for assignment, accept, handoff readiness, pickup,
  start-delivery, delivered, and failed.
- Capability tests proving the assigned rider can invoke `start-delivery` and
  unassigned/stale riders cannot.
- Integration tests with V2-003 packed/out-for-delivery/delivered transitions.
- Serviceability blocker test with V2-014 decision.
- Rider stale-version and reassignment conflict tests.
- V2-071 timing test proving assignment before `assignment_not_before` is
  rejected without changing booking capacity or task state.
- V2-072 boundary test proving location freshness or ingestion failure cannot
  advance, fail, revoke, or complete a delivery task.
- Redaction tests for address/customer data in logs, metrics, and events.
- Rollback tests for each delivery flag.

## Definition Of Done

- Packed orders can receive a manual first-party delivery task.
- Operator can assign/reassign a rider.
- Rider can accept, pick up, start delivery, deliver, or fail the assigned task.
- Customer/operator/rider views converge on backend state.
- No express/scheduled delivery, route optimization, batching, 3PL, SLA engine,
  automated refund, OTP/proof-media, returns/RTO, or multi-outlet dispatch is
  added.
