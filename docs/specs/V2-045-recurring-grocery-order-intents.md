spec_id: V2-045
title: Recurring Grocery Order Intents
status: Rich-commerce follow-on contract
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; recurring reminders require customer-consent and operations review
updated_for: single-supermarket rich-commerce follow-on
updated_at: 2026-07-13

# V2-045: Recurring Grocery Order Intents

## Status

V2-045 replaces the legacy automatic subscription-order contract with
customer-controlled recurring grocery intents. Each cycle creates a suggested
cart/reminder only. It never auto-places an order, reserves stock/slot, or
charges Razorpay without a fresh customer confirmation.

## Purpose

Let a customer save a repeatable basket and cadence, receive a reminder, review
current availability/price/serviceability/slot/promotion facts, and explicitly
confirm an ordinary checkout each time.

## Follow-On Scope

- Saved recurring basket template with V2-024 listing selections, optional
  V2-069 variant-presentation hints, and quantities.
- Weekly, every-N-weeks, or monthly cadence in `Asia/Kolkata`, next reminder,
  pause, resume, skip, edit, and cancel.
- Per-cycle immutable intent with availability differences and customer action.
- Server-cart creation or merge only after the customer opens and confirms the
  current cycle.
- Current checkout quote, serviceability, delivery window, promotions, stock,
  substitutions, and payment-mode revalidation on every cycle.
- V2-011 pending-feed reminder and order-created linkage.

## Out Of Scope

- Razorpay mandates, recurring provider charges, stored payment instruments,
  auto-order, auto-confirm, silent cart mutation, advance stock reservation,
  guaranteed future price/discount/slot, milk route logistics, POS sync, wallet,
  membership billing, or operator-created subscriptions for customers.

## Dependencies And Authority

- V2-069 supplies current product/listing/variant presentation; identifiers in
  a template are hints until revalidated.
- V2-068 owns the current server cart and quote; V2-039 owns current offers;
  V2-014/V2-070/V2-071 own current location/serviceability/window decisions.
- V2-003 owns the order created after explicit checkout confirmation; V2-012
  owns manual/Razorpay payment for that order.
- V2-011 owns reminders; V2-013 may show safe aggregate failures but cannot
  confirm a cycle for a customer.
- V2-004 owns RLS/idempotency/jobs; V2-026 owns customer identity; V2-050 owns
  public routes and generated clients.

## Module Design

The `recurringorders` module has one interface: query a customer's schedule,
execute a typed template command, materialize due cycles, and prepare an
ordinary V2-068 cart from one customer-approved cycle. HTTP handlers, the clock
scheduler, and reminder/failure consumers are adapters; cadence calculation,
consent versions, deduplication, drift reporting, and cycle state stay inside.

Postgres is local-substitutable, and system time is an internal clock seam with
production and deterministic test adapters. V2-068 is an owned-module port when
not in-process; V2-011 consumes durable reminder facts through an outbox adapter
rather than a synchronous port. No adapter may confirm an order or payment.
Tests use the module interface with a local database and deterministic clock,
asserting observable cycles, reminders, prepared-cart facts, conflicts, and
stable problems rather than scheduler or repository internals.

## Core Data Model

| Record | Purpose |
| --- | --- |
| `recurring_order_template` | Customer/store/outlet, name, cadence, timezone, next due date, state, version, and consent timestamp. |
| `recurring_order_template_line` | Authoritative V2-024 listing reference, optional non-authoritative V2-069 variant-presentation hint, desired quantity, substitution preference reference, and display snapshot. |
| `recurring_cycle_intent` | One due occurrence with template version, due date, state, diff summary, expiry, and optional resulting cart/order. |
| `recurring_cycle_line_result` | Current resolved listing/variant, availability, quantity cap, price-change indicator, and safe blocking reason. |
| `recurring_status_event` | Append-only customer action, scheduler, reminder, and resulting-order timeline. |

Templates store no payment credential, provider token, or guaranteed money
amount. Display amounts are current quote facts in integer paise.

## Scheduling And Consent Rules

- Server calculates due dates using a typed cadence and `Asia/Kolkata`; clients
  do not submit authoritative future timestamps.
- DST is not currently applicable to the default timezone, but date-based
  scheduling still uses timezone-aware calendar arithmetic.
- A scheduler creates at most one intent per `(template_id, due_date)`.
- Silence, reminder delivery, opening a deep link, previous orders, membership,
  or a prior cycle does not confirm a new cycle.
- Confirming a cycle first resolves every line and returns a current server cart
  and quote. Customer must accept changed, removed, capped, or substituted lines
  through owning contracts before ordinary order creation.
- Editing a template increments its version and affects only future uncreated
  cycles; an existing intent retains its source version and refetch requirement.

## HTTP Adapter Contract

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/v1/customer/recurring-order-intents` | List customer's active/paused templates and current due intents. |
| `POST` | `/v1/customer/recurring-order-intents` | Create a versioned recurring template. |
| `GET` | `/v1/customer/recurring-order-intents/{template_id}` | Template, next due date, and cycle history. |
| `PATCH` | `/v1/customer/recurring-order-intents/{template_id}` | Edit cadence/lines with expected version. |
| `POST` | `/v1/customer/recurring-order-intents/{template_id}/actions` | Pause, resume, skip-next, or cancel. |
| `GET` | `/v1/customer/recurring-cycles/{cycle_id}` | Resolve/refetch the current cycle and differences. |
| `POST` | `/v1/customer/recurring-cycles/{cycle_id}/prepare-cart` | After explicit action, create/merge an ordinary server cart for fresh checkout. |

All mutations require V2-004 `Idempotency-Key`, expected version where an
aggregate exists, server-derived customer/store/outlet, and exact replay.

## Roles And Capabilities

Customers alone create, edit, pause, resume, skip, cancel, or prepare their own
templates/cycles. The scheduler creates due intents and reminders but cannot
confirm carts/orders. Operators see support-safe aggregate failures only and
cannot create or confirm a customer cycle. Support is case-scoped and cannot
change consent.

## State Machines

Template:

```text
active -> paused -> active
active|paused -> cancelled
```

Cycle:

```text
scheduled -> due -> awaiting_customer -> cart_prepared -> order_created
due|awaiting_customer -> skipped|expired
```

`cart_prepared` does not mean ordered or paid. A later ordinary checkout may
fail or change and remains governed by its owning specs.

## Domain Guards

`recurring_intents.enabled`, `recurring_intents.scheduler.enabled`, and
`recurring_intents.reminders.enabled` default off. Disabling the scheduler stops
new cycle creation but preserves template/cycle reads, customer pause/cancel,
and audit. These are domain-local controls and do not use V2-048.

## Failure And Privacy Rules

- Unpublished, hidden, unavailable, repriced, variant-changed, unserviceable, or
  slot-unavailable lines produce explicit current diffs; they are never silently
  ordered.
- Scheduler retry uses the unique cycle key and cannot produce duplicate carts
  or orders.
- Pending feed contains only cycle/template ids, safe reason, route hint, and
  expiry; no basket contents, address, phone, or payment information.
- Missed reminders do not alter cycle state beyond normal expiry.

## Thought Experiments

| Scenario | Required answer |
| --- | --- |
| Price doubles before the next cycle. | Cycle shows a current quote/change and waits for explicit checkout confirmation. |
| One listing is out of stock. | Resolve to unavailable/capped/eligible substitution; no automatic line or order mutation. |
| Reminder job runs twice. | Unique due-cycle/idempotency contract produces one intent and one reminder key. |
| Customer pauses while a due intent is open. | Future scheduling pauses; open intent becomes skipped/expired according to returned server action. |
| Razorpay was used last month. | No credential or consent is reused; the new ordinary checkout starts a fresh payment attempt. |

## Verification Evidence Required

- Calendar tests for weekly/every-N-weeks/monthly boundaries, month-end,
  timezone, pause/resume, skip, edit, and cancellation.
- Scheduler concurrency/idempotency tests for cycle, reminder, prepare-cart, and
  resulting-order linkage.
- Integration fixtures for changed price, promotion, stock, variant,
  serviceability, slot, substitution, and payment mode.
- Consent tests proving no silence/open/reminder/prior-cycle auto-confirm path.
- RLS/privacy/generated-client/rollback tests.

## Foundation Usage Evidence

- Owning product/spec slice: V2-045 recurring grocery intent and reminder lifecycle.
- Foundation dependencies read: V2-001, V2-004, V2-026, V2-050 usage guide; V2-003, V2-011, V2-012 and legacy V2-045.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, payment mandates, auto-ordering, POS, wallet, platform admin.
- Existing files/routes/gates extended: customer generated client, server-cart handoff, V2-011 pending feed, V2-003 order link.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.

## Definition Of Done

- One `recurringorders` module interface is the caller and test surface; HTTP, scheduler, and reminder adapters contain no cadence or consent decisions.
- Recurrence creates reminders and reviewable intents, never authoritative
  orders, stock/slot reservations, or charges.
- Every cycle revalidates all commerce facts and requires explicit customer
  confirmation through the ordinary checkout path.
- Duplicate scheduler/retry/deep-link behavior is deterministic and private.
