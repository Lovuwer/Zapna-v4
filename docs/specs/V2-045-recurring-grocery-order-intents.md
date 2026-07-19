spec_id: V2-045
title: Recurring Grocery Intents Deferred
status: deferred_not_launch_scope
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-045: Recurring Grocery Intents Deferred

Phase 1 supports reorder into a fresh current cart through V2-003/V2-068. It
does not support saved recurring baskets, schedules, reminders, auto-order,
subscriptions, mandates, or recurring charges.

No recurring template, scheduler, reminder, route, table, worker, notification,
or customer UI should be implemented from this spec.

## Reopening Condition

A future accepted spec must prove demand and define explicit customer consent,
current-price/stock/window reconciliation, reminder delivery, cancellation, and
operational ownership. It may never silently place or charge an order.

## Definition Of Done

- Launch apps hide recurring-order UI.
- Reorder remains the only repeat-purchase helper.
- Active specs do not depend on V2-045.
