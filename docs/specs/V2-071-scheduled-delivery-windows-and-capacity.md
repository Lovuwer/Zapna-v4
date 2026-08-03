spec_id: V2-071
title: Phase 1 Fulfilment Windows And Capacity
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review before merge/use
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-071: Phase 1 Fulfilment Windows And Capacity

## Status And Purpose

V2-071 owns the single outlet's delivery and optional store-pickup windows. It
provides advisory availability plus deterministic capacity decision rules to
V2-068 Atomic Order Admission. It does not expose a transaction-bound command.

There is no customer capacity-hold resource, hold confirmation, hold expiry, or
hold-reaper job. Capacity is consumed only when the order, all stock
commitments, and its fulfilment-window booking commit together.

## Phase 1 Scope

- Operator-configured two-hour windows in the outlet's Indian timezone.
- Booking for today or tomorrow only.
- Separate delivery and store-pickup capacity for each window.
- Store pickup is independently enabled or disabled by the operator.
- A configurable preparation lead, default 60 minutes, closes booking even when
  capacity remains.
- Customers may place tomorrow's preorder while the supermarket is closed.
- Picker work becomes claimable at the booking's frozen
  `picking_release_at`, default 60 minutes before the window starts.
- Capacity booking and release occur only inside V2-068 `orderroot`
  transactions; cancellation applies the legal transition supplied by V2-003.

## Out Of Scope

- Temporary checkout holds, countdown timers, hold reapers, waitlists, priority
  capacity, surge pricing, express promises, 3PL, subscription capacity, or
  multi-outlet pooling. V2-075 owns private route optimization/grouping and
  V2-028 owns automatic dispatch.
- Delivery-task state, automatic rider assignment, pickup handoff, delivery, and failed-return
  recovery; V2-028 owns those.

## Module Seam

The `fulfilmentwindows` module exposes one narrow interface for behavior that
does not participate in an order-root mutation:

- list advisory delivery/pickup windows for the current quote;
- apply versioned operator configuration for future windows.

HTTP handlers, generated clients, workers, the customer app, and the operator
dashboard cannot reach slot repositories or capacity counters directly.

Order-bound capacity consume/release is a private part of the V2-068
`orderroot` implementation. `fulfilmentwindows` defines its rules and owns
advisory/configuration behavior, but its interface does not accept a caller's
database transaction. V2-068 alone begins, commits, and rolls back the
transaction containing the order, booking, stock, idempotency result, and
outbox facts.

## Dependencies And Consumers

| Spec | Contract |
|---|---|
| V2-004 | Postgres transaction, RLS, idempotency, audit, and problem envelope. |
| V2-014 | Delivery serviceability decision; pickup does not require a delivery address. |
| V2-026 | Owner/operator capabilities and outlet scope. |
| V2-050 | `/v1` OpenAPI and generated clients. |
| V2-068 | Owns the `orderroot` transaction and privately applies these capacity invariants during admission and release. |
| V2-003 | Supplies legal cancellation/expiry rules to the V2-068 order-root mutation; it does not invoke a transaction-bound capacity interface. |
| V2-016 | Reads `picking_release_at`; it never owns capacity. |
| V2-028 | Reads the immutable delivery window snapshot; it never owns capacity. |

## Time And Availability Contract

- The outlet timezone is `Asia/Kolkata` for the pilot.
- Each generated window freezes local service date, UTC start/end instants,
  fulfilment mode, capacity, booking cutoff, and picking release time.
- Customer queries return only today and tomorrow in outlet-local time.
- A window is unavailable when disabled, closed, at capacity, outside the
  today/tomorrow horizon, or at/past `cutoff_at`.
- `cutoff_at` is the earlier of an operator closure and
  `starts_at - preparation_lead_minutes`.
- Store opening hours do not prevent a future preorder. The selected window and
  preparation lead determine eligibility.
- Server time after the row lock is authoritative for final admission.

## Data Model And Invariants

| Record | Purpose |
|---|---|
| `fulfilment_window_template` | Outlet, immutable version, mode (`delivery` or `pickup`), local start/end, effective dates, capacity, preparation lead, state, and audit reference. |
| `fulfilment_window_slot` | Template/version, local service date, frozen UTC instants, mode, capacity, `booked_count`, cutoff, picking release time, state, and version. |
| `fulfilment_window_booking` | One order, one slot, immutable display/timing snapshot, state, version, booked/released timestamps, and release reason. |
| `fulfilment_window_event` | Append-only safe configuration, booking, release, closure, and recovery facts. |

Required invariants:

- `capacity >= 0`, `booked_count >= 0`, and `booked_count <= capacity`.
- Every admitted nonterminal order has exactly one active fulfilment booking.
  A terminal expired/cancelled order retains one unique historical released
  booking and has no active booking.
- Delivery and pickup use distinct slots/counters even when their display times
  match.
- During admission, the V2-068 `orderroot` implementation locks the selected
  slot `FOR UPDATE`, rechecks mode, version, horizon, cutoff, state, and
  capacity, increments `booked_count`, and inserts the unique booking in its
  transaction.
- No booking may commit unless the V2-003 order and every V2-068 stock
  commitment commit.
- A legal payment expiry, pre-pick customer cancellation, or all-lines-
  unavailable cancellation decrements `booked_count` at most once in the same
  transaction that releases stock and changes order state.
- Capacity edits cannot reduce capacity below `booked_count`. Existing bookings
  retain their frozen snapshot.
- Request bodies never provide trusted tenant, outlet, customer, or counter
  values.

The V2-068 `orderroot` implementation uses this relative lock order:

```text
V2-004 idempotency record
-> quote/order root
-> fulfilment window slot
-> listing stock accounts in ascending listing_id
-> child booking/commitment rows
```

No provider call or internal HTTP request occurs while these locks are held.

## HTTP Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/customer/fulfilment-windows?quote_id=&mode=` | List advisory today/tomorrow windows for delivery or enabled pickup. |
| `GET` | `/v1/operator/fulfilment-window-templates` | Read outlet-scoped delivery/pickup configuration under `operator.fulfilment_window.read`. |
| `POST` | `/v1/operator/fulfilment-window-templates` | Create a versioned future configuration. Requires idempotency and expected version. |
| `GET` | `/v1/operator/fulfilment-windows` | Read generated windows, booked counts, cutoff, and safe blockers under `operator.fulfilment_window.read`. |
| `POST` | `/v1/operator/fulfilment-windows/{slot_id}/close` | Stop future admissions without changing accepted orders. |

The selected `slot_id` and `slot_version` travel in the V2-068 checkout quote
and V2-003 order-create request. There is no public create/delete hold route.

Stable problems include:

```text
fulfilment_window.disabled
fulfilment_window.pickup_disabled
fulfilment_window.quote_stale
fulfilment_window.unserviceable
fulfilment_window.full
fulfilment_window.cutoff_passed
fulfilment_window.version_conflict
fulfilment_window.closed
fulfilment_window.outside_booking_horizon
fulfilment_window.confirmed_orders_present
```

## Roles And Guards

| Actor | Allowed behavior |
|---|---|
| Customer | List advisory windows and submit one current selection with order creation. |
| Atomic Order Admission | Consume capacity for a committing order. |
| Order lifecycle | Release capacity only through accepted expiry/cancellation/recovery. |
| Operator | View windows and close future availability. |
| Owner | Configure future delivery/pickup windows, capacities, pickup toggle, and preparation lead. |
| Picker/rider | Read only the immutable booking snapshot attached to eligible work. |

| Guard | Default | Effect |
|---|---|---|
| `fulfilment_windows.delivery.enabled` | off | Enables delivery-window reads and admissions. |
| `fulfilment_windows.pickup.enabled` | off | Enables store-pickup reads and admissions. |
| `fulfilment_windows.operator_config.enabled` | off | Enables protected future configuration changes. |

The two operator mutations are V2-026 registered protected actions:
`fulfilment_window_template_create` requires
`operator.fulfilment_window_template.write`, and `fulfilment_window_close`
requires `operator.fulfilment_window.close`. Both require target-bound fresh
staff proof, exact tenant/store/outlet object predicates, expected version, and
V2-004 idempotency. They remain fail-closed until the additive registry and
generated route metadata land.

Disabling admission never hides accepted bookings or blocks safe
release/recovery.

## Failure Behavior

| Scenario | Required behavior |
|---|---|
| Two orders claim the last unit concurrently. | Exactly one admission transaction succeeds; the other returns `fulfilment_window.full` and creates no order or stock commitment. |
| Cutoff passes while waiting for the lock. | Admission rechecks server time and rolls back the entire transaction. |
| Cart, address, serviceability, mode, or slot changes after quote. | Admission returns a stale/current-facts response and creates nothing. |
| Database failure occurs after a counter write. | The enclosing transaction rolls back counter, booking, order, and stock together. |
| Operator closes a window during admission. | Row locking and version checks produce one deterministic result; accepted orders are never silently removed. |
| Razorpay is not completed within 10 minutes. | V2-003 expiry releases stock and the booking exactly once. |

## Verification Evidence Required

- RLS and migration tests for tenant/outlet isolation, unique active order
  booking, nonnegative counters, and capacity constraint.
- Deterministic `Asia/Kolkata` tests for today/tomorrow horizon, midnight,
  two-hour windows, cutoff, closed-store preorder, and picking release.
- Concurrent last-capacity tests proving no oversubscription or partial order.
- Cross-domain tests proving the global lock order and all-or-nothing
  order/stock/window commit and release.
- Contract tests proving there are no public hold routes and generated clients
  expose only list/configuration plus order selection.
- Rollback tests proving accepted bookings remain readable and expiry/
  cancellation recovery remains available.

## Parallel Worktree Contract

- The V2-071 worktree owns window policy, advisory/configuration behavior,
  stable slot facts, fixtures, and their tests. It does not add order,
  commitment, or idempotency migrations.
- Its rule module is verified without importing an unmerged V2-068 branch.
  Stable inputs describe slot/version/mode/cutoff/capacity; outputs are
  deterministic eligibility or rejection facts.
- After the rule contract is merged, the V2-068 integration worktree owns the
  private booking writes and the single cross-domain `orderroot` transaction.
- Exact file paths and migration identifiers must be reserved in the
  implementation plan so concurrent worktrees have disjoint ownership.

## Definition Of Done

- One deep `fulfilmentwindows` module owns capacity policy, configuration, and
  deterministic decisions; V2-068 `orderroot` exclusively owns booking and
  counter persistence inside order transactions.
- One V2-068 admission transaction commits order, all stock, and one window.
- Today/tomorrow two-hour windows, separate capacities, pickup toggle, cutoff,
  and after-hours preorder are deterministic.
- No temporary capacity hold, hold reaper, manual confirmation, optimizer, 3PL,
  or parallel scheduling authority is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-071 fulfilment windows and capacity.
- Foundation owners: V2-004 runtime/RLS/idempotency, V2-026 capabilities,
  V2-050 OpenAPI/generated clients, and V2-001 release evidence.
- Existing V2-003/V2-068 transaction and lock contract is extended.
- Forbidden/deferred: V2-048, multi-outlet, route optimization, 3PL, priority
  slots, subscriptions, and temporary hold infrastructure.
- New foundation introduced: No.
