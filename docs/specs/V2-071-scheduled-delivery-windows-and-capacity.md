spec_id: V2-071
title: Scheduled Delivery Windows And Capacity
status: Rich-commerce extension contract; implementation-ready behind default-off domain guards
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review
updated_at: 2026-07-13

# V2-071: Scheduled Delivery Windows And Capacity

## Status

V2-071 adds scheduled delivery-window selection for the single-supermarket
experience. It is the authority for slot templates, generated capacity, timed
holds, confirmed bookings, release, and hold reaping.

V2-071 does not replace current V2-028. V2-028 remains the authority for
delivery tasks, manual rider assignment, and delivery-task state after an order
is packed.

## Scope And Authority

- Versioned operator-managed weekly delivery-window templates.
- Deterministic slot generation in `Asia/Kolkata` for one outlet.
- Customer-visible available windows bound to a current V2-068 checkout quote
  and current V2-014 serviceability decision.
- Transactional, row-locked capacity holds.
- Idempotent hold confirmation into an order-bound scheduled booking.
- Idempotent release/expiry and a mandatory hold reaper.
- Safe operator closure of future windows without silently cancelling confirmed
  orders.
- Immutable window snapshots consumed by V2-003 and V2-028.

Source-of-truth rules:

- `delivery_window_slot` plus its row-locked counters is available-capacity
  authority.
- A list response, client countdown, cache, pending-feed event, or analytics
  projection is advisory until a hold commits.
- A confirmed booking reserves one unit of capacity but does not create an
  order, capture payment, start picking, create a delivery task, or assign a
  rider.

## Out Of Scope

- Express/ten-minute promises, route ETA, route optimization, batching, rider
  capacity, or automated dispatch.
- V2-028 delivery-task creation, assignment, pickup, delivery, or failure state.
- Payment capture/refund, order cancellation policy, promotions, memberships,
  stock ownership, or serviceability decisions.
- Subscription-reserved capacity, priority slots, surge pricing, multi-outlet
  pooling, 3PL capacity, or overnight preparation.

## Dependencies And Consumers

| Spec | Relationship |
|---|---|
| V2-004 | Postgres transactions, row locks, RLS, idempotency, workers, server time, and API errors. |
| V2-026 | Operator capabilities, customer ownership, protected closure actions, and audit. |
| V2-050 | Public routes, OpenAPI, generated clients, and compatibility. |
| V2-068 | Supplies the current checkout quote/cart/address versions, attaches the active hold to a revised quote, and consumes customer window selection. |
| V2-014 | Supplies the snapshottable serviceability decision; V2-071 never recomputes it. |
| V2-003 | Confirms a hold into one order-bound booking and releases booking capacity on an accepted pre-fulfillment cancellation. |
| V2-028 | Reads a confirmed booking/window snapshot and remains delivery-task authority. |
| V2-010 | Renders generated-client list, hold, countdown, expiry, and conflict states. |
| V2-013 | Hosts operator template/window controls without owning capacity state. |

V2-048 is not a dependency. V2-071 owns its default-off domain controls.

## Module Design

The `deliverycapacity` module has one interface: list windows, hold capacity,
confirm or release a booking, and execute a versioned template/window command.
Customer/operator HTTP handlers, the materialization/reaper jobs, and V2-003
order coordination are adapters or in-process callers of that interface;
capacity math, cutoff handling, expiry, and transition rules remain local.

Postgres is local-substitutable and contains the row-lock implementation. The
clock is an internal seam with system and deterministic test adapters; timezone
conversion remains pure in-process implementation. Confirmation and release
stay in-process inside the V2-003 transaction and global lock order; V2-068 and
V2-014 supply typed quote and serviceability facts. Tests cross the module
interface and assert windows, holds, bookings, conflicts, expiry, DST behavior,
and concurrency outcomes.

## Time Contract

- Phase 1 accepts only IANA timezone `Asia/Kolkata`. Any other template
  timezone is rejected.
- Templates store local weekday, local start/end time, effective local dates,
  cutoff minutes, assignment lead minutes, and timezone.
- Generated slots freeze `service_date`, `starts_at`, `ends_at`, `cutoff_at`,
  `assignment_not_before`, template version, and timezone. Instants are stored
  in UTC and returned with the timezone for display.
- When local end time is not after local start time, end belongs to the next
  local day. A `23:30-00:30` window is valid and keeps the local start date as
  `service_date`.
- Server time is authoritative. Device clocks and client countdowns cannot
  admit a hold or confirmation.
- Editing a template creates a new version and never changes already generated
  slots.

## Data Model And Invariants

| Record | Required purpose and fields |
|---|---|
| `delivery_window_template` | Tenant/outlet, immutable version, weekday, local start/end, `Asia/Kolkata`, effective dates, capacity, cutoff minutes, assignment lead minutes, state, actor, and audit ref. |
| `delivery_window_slot` | Template/version, service date, frozen UTC instants, capacity, `hold_count`, `confirmed_count`, state, version, and timestamps. |
| `delivery_window_hold` | Slot, customer, checkout quote/version, address/serviceability versions, state, version, expiry, and idempotency ref. |
| `delivery_window_booking` | Confirmed hold, order, immutable window snapshot, state, version, confirmed/released timestamps, and release reason. |
| `delivery_window_event` | Append-only safe lifecycle facts for template, slot, hold, booking, closure, and recovery. |

Required database invariants:

- `capacity >= 0`, `hold_count >= 0`, and `confirmed_count >= 0`.
- `hold_count + confirmed_count <= capacity` for every open slot.
- One hold can reach `confirmed` at most once; one order has at most one active
  scheduled booking.
- One checkout quote has at most one active hold. Replacing a selection releases
  the prior hold and creates the new hold under the same locked transaction, so
  a customer cannot reserve multiple windows for one checkout.
- Hold create, confirm, release, expiry, and booking release lock
  `delivery_window_slot FOR UPDATE` before reading or changing counts.
- When confirmation/release participates in a V2-003 create/cancel transaction,
  it follows the V2-068 global relative order: quote/order root, slot,
  promotion-budget parents, ascending listing-stock parents, then child
  hold/redemption/commitment rows. A slot-only worker keeps `slot -> hold` and
  never acquires a later parent in reverse order.
- Hold insertion and `hold_count + 1` commit in one transaction.
- Confirmation changes one active hold to confirmed, decrements `hold_count`,
  increments `confirmed_count`, and inserts the booking in one transaction.
- V2-003 invokes the V2-071 confirmation domain command inside the same
  Postgres transaction that commits the order and V2-068 stock commitments. An
  order cannot commit with an unconfirmed scheduled selection, and a booking
  cannot commit for an order that failed to commit.
- Release/expiry decrements `hold_count` at most once. Booking release decrements
  `confirmed_count` at most once and participates in the accepted V2-003
  cancellation transaction.
- Capacity or closure edits cannot make capacity lower than committed
  `confirmed_count`; confirmed orders require the owning cancellation/recovery
  flow rather than silent removal.
- Tenant/outlet/customer facts are derived from persisted checkout and slot
  rows, not accepted as authority from request payloads.

## HTTP Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/customer/delivery-windows` | List advisory windows for a current checkout quote and local date range. |
| `POST` | `/v1/customer/delivery-window-holds` | Row-lock and hold one unit of capacity. Requires `Idempotency-Key`. |
| `DELETE` | `/v1/customer/delivery-window-holds/{hold_id}` | Idempotently release the customer's active hold. Requires `Idempotency-Key`. |
| `GET` | `/v1/operator/delivery-window-templates` | Read template versions for the scoped outlet. |
| `POST` | `/v1/operator/delivery-window-templates` | Create a new template version with expected prior version and idempotency. |
| `GET` | `/v1/operator/delivery-windows` | Read generated windows, counts, cutoff, and safe blockers. |
| `POST` | `/v1/operator/delivery-windows/{slot_id}/close` | Close future holds; confirmed orders require explicit owning recovery. |

The customer list response includes `slot_id`, local display date/time,
`starts_at`, `ends_at`, `timezone`, availability state, safe reason,
`cutoff_at`, and `slot_version`; it does not expose exact remaining capacity.

Hold creation requires the latest `checkout_quote_id`, `checkout_quote_version`,
`slot_id`, `slot_version`, address version, and serviceability-decision version.
Its default TTL is 300 seconds and cannot pass `cutoff_at`. Confirmation also
requires expected hold/slot versions through the owning V2-003 order-create
request. Confirmation and booking release are typed backend domain commands,
not parallel public/internal HTTP authorities; both are idempotent and audited
inside the owning order transaction.

Stable problems include:

```text
delivery_window.disabled
delivery_window.quote_stale
delivery_window.unserviceable
delivery_window.slot_full
delivery_window.cutoff_passed
delivery_window.hold_expired
delivery_window.hold_not_active
delivery_window.version_conflict
delivery_window.slot_closed
delivery_window.confirmed_orders_present
```

## Roles And Capabilities

| Actor | Allowed behavior |
|---|---|
| Customer | List windows and create/release a hold for their current checkout only. |
| Order service | Confirm one hold for its committed order and release a booking only through accepted cancellation/recovery policy. |
| Operator | View scoped windows and close future availability when capability permits. |
| Owner/manager | Create template versions and change future capacity with expected version and audit reason. |
| Picker/rider | Read only the confirmed immutable window snapshot attached to an assigned order/task. |

Intended protected capabilities are `delivery_window.read`,
`delivery_window.template.write`, and `delivery_window.close`; V2-026 owns their
registration and enforcement.

## Domain Guards

| Guard | Default | Effect |
|---|---|---|
| `scheduled_delivery.enabled` | off | Enables customer scheduled-delivery entry points for the approved outlet. |
| `scheduled_delivery.holds.enabled` | off | Enables new capacity holds. |
| `scheduled_delivery.confirm.enabled` | off | Enables order-bound confirmation after checkout revalidation. |
| `scheduled_delivery.operator_config.enabled` | off | Enables protected template/capacity mutations. |

The hold reaper, booking reconciliation, audit, and safe read/recovery paths are
not disabled after any hold exists. Rollback disables new list/hold/confirm
entry, lets active holds expire or release, preserves confirmed bookings, and
never rewrites delivery-task state.

## State Machines

```text
template:
draft -> active -> superseded
draft -> inactive
active -> inactive

slot:
open -> closed
open -> cutoff_passed

hold:
active -> confirmed
active -> released
active -> expired

booking:
confirmed -> released
```

`full` is a derived availability result, not a terminal slot state. Terminal
hold/booking mutation replay returns the existing result without count drift.

## Jobs, Failure Behavior, And Rollback

| Job | Contract |
|---|---|
| `delivery-window-generator` | Generates each outlet/template/service-date once and preserves frozen instants. |
| `delivery-window-hold-reaper` | Runs at least once per minute and uses the shared `slot -> hold -> booking` lock order before expiring a due hold and decrementing once. It remains active during rollback. |
| `delivery-window-reconciler` | Detects count drift or orphan booking/order references, blocks affected slots, and emits operator recovery facts; it never guesses a correction. |

| Failure | Required behavior |
|---|---|
| Last unit claimed concurrently | Exactly one transaction succeeds; losers receive `delivery_window.slot_full`. |
| Reaper races confirmation | Row lock permits exactly one terminal hold transition and no count drift. |
| Address/cart/serviceability changes after hold | Confirmation rejects as stale; hold remains until explicit release or expiry. |
| Cutoff passes while waiting for lock | Server time is checked after lock; reject if cutoff has passed. |
| Worker crashes after commit | Idempotent replay observes persisted terminal state. |
| Outlet/template changes | Existing slots and confirmed bookings retain frozen versions; only new generation uses the new version. |
| Guard disabled mid-checkout | New confirmation fails closed; hold release/expiry and confirmed-booking reads continue. |
| Scheduled order packed early | V2-028 may create a task but must reject rider assignment before the frozen `assignment_not_before`. |

## Verification Evidence Required

- Migration/RLS tests for constraints, tenant/outlet isolation, unique booking,
  and row-lock counter invariants.
- Deterministic `Asia/Kolkata` fixtures for normal windows, midnight crossing,
  local-date ranges, cutoff, assignment lead, and immutable generated slots.
- Concurrent last-capacity, confirm/reaper, release/reaper, close/hold, and
  duplicate-confirm tests proving zero oversubscription and count drift.
- Cross-domain create-versus-cancel/reaper/import/promotion tests proving the
  V2-068 global lock order cannot deadlock or partially commit capacity.
- Contract tests for every route, auth/capabilities, idempotency, expected
  versions, problem codes, OpenAPI, and generated clients.
- Integration tests proving V2-014 serviceability and V2-068 quote versions are
  revalidated, V2-003 binds one order, and V2-028 honors
  `assignment_not_before` without owning slot state.
- Rollback tests proving reaper/reconciliation stay active, confirmed bookings
  remain visible, and delivery tasks are not mutated.

## Definition Of Done

- One `deliverycapacity` module interface is the caller and test surface; HTTP and job adapters contain no capacity, cutoff, or booking decisions.
- Templates generate deterministic `Asia/Kolkata` windows with frozen UTC
  instants.
- Capacity cannot oversubscribe under concurrent hold, confirm, release, and
  expiry paths.
- Checkout can bind exactly one confirmed booking to an order.
- V2-028 consumes the booking snapshot but remains delivery-task authority.
- No express, ETA, routing, subscription capacity, multi-outlet, 3PL, or V2-048
  foundation is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-071 scheduled delivery windows and capacity.
- Foundation dependencies read: V2-004, V2-026, V2-050, Phase 1 workflow map, and V2 foundation usage guide.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, express SLA, route optimization, multi-outlet, subscription capacity, 3PL, and legacy V2-028 broad scope are excluded.
- Existing files/routes/gates extended: existing `/v1`, idempotency, expected-version, RLS, worker, generated-client, and delivery-task patterns.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.
