spec_id: V2-028
title: Automatic First-Party Delivery Assignment And Completion
status: Active Phase 1 contract pending implementation
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-028: Automatic First-Party Delivery Assignment And Completion

## Purpose And Authority

V2-028 owns Zapna Core delivery tasks after an order is packed. It automatically
assigns one or more compatible tasks to an eligible rider using Core-accepted
V2-075 advice or deterministic Core fallback. Riders cannot claim arbitrary
tasks, apps cannot call FleetOps, and operators do not manually choose riders.

Core remains the sole delivery-state authority. V2-075 computes advisory
assignment/grouping/route facts; V2-015 is the mobile adapter; V2-072 owns the
privacy-safe tracking projection.

## Scope

- Idempotently release one delivery task for every eligible packed delivery
  order at its frozen V2-071 release time.
- Automatically assign/group tasks only within one tenant/supermarket/sole
  outlet, compatible windows, rider capacity, and current worker availability.
- Persist accepted assignment source, input task/rider versions, route revision,
  stop order, and reason.
- Let the assigned rider acknowledge, pick up, start delivery, record bounded
  tracking/POD/COD, deliver, fail, and return.
- Reveal bounded receiver contact only to the assigned rider after pickup and
  purge it at terminal state.
- Support encrypted offline mutation replay through V2-015.
- Expose canonical operator/customer-safe projections from Core.

No task can span supermarkets/outlets. No 3PL, manual dispatch, rider auction,
offer/rejection market, wallet/payout, unrestricted background location,
customer raw-coordinate map, surge price, or stock restoration authority is
introduced.

## Data And State

| Record | Purpose |
| --- | --- |
| `delivery_task` | Order/outlet/window/receiver references, state, version, assigned route/rider, release and terminal times. |
| `delivery_destination_snapshot` | Core-owned encrypted address-version snapshot frozen from the accepted order: `address_version`, rider-safe `display_address`, `destination_lat_e7`, and `destination_lng_e7`. It is not sourced from FleetOps. |
| `delivery_assignment` | Immutable accepted source (`fleetops_vroom` or `core_fallback`), input versions/hash, grouped tasks/rider/capacity, decision and route revisions. |
| `delivery_task_event` | Append-only release/assignment/pickup/delivery/failure/return/recovery facts. |
| `delivery_return_fact` | Immutable terminal return evidence: `return_fact_id`, tenant/outlet/order/task IDs, terminal task version/state, rider actor, request/correlation IDs, returned time, payload hash, and lines `{order_line_id, listing_id, picker_line_fact_id, picked_quantity, returned_quantity}`. |
| `rider_availability` | Outlet-bound active state and bounded capacity facts owned by Core. |
| `cash_custody_event` | Integer-paise COD collection and later operator handoff confirmation. |
| `proof_of_delivery` | V2-029-owned task-bound private media receipt/hash/type/size/capture metadata plus V2-028-owned recipient confirmation and policy result. |

```text
packed_order -> unassigned -> assigned -> acknowledged -> picked_up
-> out_for_delivery -> delivered

out_for_delivery -> failed_return_required -> returned
unassigned|assigned -> cancelled_by_authoritative_order_fact
```

Assignment is a separate versioned fact; it cannot transition the commercial
order. Terminal tasks never reactivate.

## Assignment And Fallback

Core supplies V2-075 a versioned eligible snapshot. On response it revalidates
tenant/outlet, task/rider membership, availability, capacity, windows, task
versions, duplicate stops, and route schema in one transaction.

- Valid advice becomes one accepted assignment/route revision.
- Stale, invalid, timed-out, or unavailable advice is rejected and audited.
- V2-028 owns the one fallback comparator. It sorts eligible tasks ascending by
  `(window_start, release_at, task_id)`, sorts eligible riders by available
  capacity descending then `rider_id` ascending, and fills each selected rider
  in that task order without crossing outlet or capacity boundaries.
- Concurrent advice/fallback/retry produces one accepted revision for each input
  version. Replaying the same decision is a no-op; conflicting content under the
  same ID/hash is quarantined.
- With no eligible rider, the task remains `unassigned`; the operator sees the
  reason but cannot select a rider.

## Commands And Routes

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/v1/rider/routes` | Read the authenticated rider's current accepted routes/tasks. |
| `GET` | `/v1/rider/routes/{route_id}` | Read ordered stops, permitted actions, and the bounded Core destination projection described below. |
| `POST` | `/v1/rider/routes/{route_id}/acknowledge` | Acknowledge an automatic assignment; cannot change it. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/picked-up` | Confirm supermarket handoff. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/start-delivery` | Start the assigned stop. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/cod-collected` | Record exact amount and `cash|store_qr`. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/tracking` | Submit a bounded V2-072 active-task sample. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/proof-upload` | Create a task-bound V2-029 signed delivery-proof upload request. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/proof` | Commit a clean V2-029 receipt plus V2-028-owned recipient confirmation. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/delivered` | Complete after POD/recipient and COD prerequisites. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/failed` | Record controlled failure and required return. |
| `POST` | `/v1/rider/delivery-tasks/{task_id}/returned` | Confirm whole failed-order supermarket return and create one immutable return fact; no stock restore. |
| `GET` | `/v1/operator/delivery-tasks` | Read bounded assignment/route/tracking/COD/failure/return projections under `operator.delivery_task.read`. |
| `POST` | `/v1/operator/delivery-tasks/{task_id}/deposit-confirmed` | Confirm rider COD cash handoff custody only. |
| `POST` | `/v1/operator/delivery-tasks/{task_id}/return-disposition` | After inspection, build and invoke V2-068 `ApplyReturnedStockDisposition`. |

Every mutation requires idempotency, its expected task/route/stock version,
object predicate, and audited request/correlation IDs. Rider routes require the
paired device plus `rider.delivery_task.execute`, bound to the assigned rider
for that exact current task and route. These bounded operational facts do not
require a fresh V2-026 step-up on every mobile tap: route acknowledgement,
pickup, start, COD claim, tracking, POD receipt, delivery, failure, and return
cannot reassign work, change the frozen COD amount, confirm cash custody,
restore stock, or mutate a commercial order directly. They remain protected by
the paired-device session, current assignment predicate, monotonic version,
state-machine guard, V2-004 idempotency, and immutable audit. A stolen,
unpaired, unassigned, stale, cross-task, cross-store, or replaying session fails
closed. Recording `cod-collected` is only the rider's bounded collection fact;
the later operator custody confirmation is the separate step-up-protected
money action.

Operator routes
require the current tenant/store/outlet-scoped operator capability:
`operator.delivery_task.read` for the bounded list/read projection,
`operator.cod_custody.confirm` for `deposit-confirmed` and
`operator.return_disposition.write` for `return-disposition`. Neither operator
capability permits rider transitions, and neither assigned-rider capability
permits operator custody or stock-disposition actions. Both operator mutations
are V2-026 registered protected actions with target-bound fresh staff proof.

At order acceptance, Core freezes the confirmed V2-067 address version and its
V2-014-normalized destination pin into
`delivery_destination_snapshot`; later profile/address edits cannot move that
delivery. Before pickup, the assigned route projection exposes only stop order
and a coarse area label. From `picked_up` until terminal state, only the current
paired assigned rider may read
`{address_version, display_address, destination_lat_e7,
destination_lng_e7, task_version, route_revision}` and pass that Core-owned pin
to an external navigation intent. It contains no provider payload, customer
profile, neighboring store, or FleetOps data. Access is audited, encrypted at
rest/in transit, omitted from logs/analytics/receipts, removed from mobile cache
on terminal/logout, and purged from the active rider projection at terminal
state; governed order evidence retains only the address-version reference.

Stable problems include:

```text
delivery_task.not_assigned
delivery_task.not_assigned_rider
delivery_task.version_conflict
delivery_task.release_not_reached
delivery_task.route_revision_stale
delivery_task.cod_collection_required
delivery_task.pod_required
delivery_task.return_required
```

## COD, POD, Failure, And Privacy

- COD delivery cannot complete before the assigned rider records the frozen
  amount. Operator confirmation records later cash handoff only; no Zapna wallet
  or payout ledger is created.
- Delivery completion requires accepted recipient confirmation and POD policy.
  POD media uses V2-029 signed upload and never passes through FleetOps.
- Failed delivery records a controlled reason and store return requirement.
  Prepaid refund remains V2-038/V2-012 policy/execution; returned stock stays
  unavailable until an operator classifies every returned line as exactly
  `restock_sellable` or `discard`. The HTTP request contains
  `expected_task_version`, `expected_stock_versions`, and each
  `order_line_id`/disposition only. Core derives immutable quantities and the
  V2-028 `return_fact_id`, then invokes V2-068
  `ApplyReturnedStockDisposition`; callers cannot write quantities or stock.
- The returned command accepts only expected task version and controlled
  handoff reason. Core builds `delivery_return_fact` from immutable picker line
  facts: each `picked_quantity` is copied from its `picker_line_fact_id`, and
  the whole-order failed-delivery path sets `returned_quantity` to that exact
  picked quantity. Neither rider nor operator can submit a quantity. A missing,
  damaged, or otherwise unsellable returned line is later classified
  `discard`, so it never increases stock. The fact is append-only, unique per
  task terminal return, tenant/outlet/order bound, and hash-verified before
  V2-068 accepts it.
- Receiver contact is available only from pickup to terminal state, is audited,
  never logged, and is purged from mobile/cache projections afterwards.

## Failure And Replay

- FleetOps/VROOM outage uses deterministic fallback and never blocks delivery.
- Navigation outage keeps the task active and preserves external-navigation
  fallback.
- Offline mobile actions are encrypted, ordered per task, idempotent, and halt
  on version conflict for refresh.
- Duplicate/out-of-order facts cannot repeat COD, POD, delivery, return, stock,
  or order transitions.
- Disabling new assignment never hides accepted tasks or blocks privacy cleanup,
  COD handoff, failure/return, replay, or audit.

## Exact Acceptance

1. Three compatible tasks and two riders produce one deterministic grouped
   assignment/route; cross-store/window/capacity candidates are rejected.
2. Concurrent advice/fallback/replay accepts one current revision with no
   duplicate assignment or task transition.
3. No eligible rider leaves tasks unassigned and observable without manual
   dispatch.
4. FleetOps outage permits fallback pickup/delivery; restart/replay reconciles
   without duplicates.
5. POD/COD sequencing, exact paise, failure/return, no automatic stock restore,
   and refund handoff pass.
6. Assigned/unassigned/cross-tenant RLS and receiver privacy/terminal purge
   probes fail closed.
7. Offline rider replay, out-of-order receipt, and version-conflict halt pass.
8. V2-050 OpenAPI/generated clients, retained-stack journey, device E2E,
   observability receipt, and independent Luna-max review are published.

Implementation remains pending. The final integration capsule publishes the
registered Spec Completion Contract; this specification alone is not a
production-readiness approval.
