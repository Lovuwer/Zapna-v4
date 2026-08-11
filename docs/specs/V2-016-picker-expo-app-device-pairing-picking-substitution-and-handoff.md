spec_id: V2-016
title: Phase 1 Online Picker Android App
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires the cross-app journey
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-016: Phase 1 Online Picker Android App

## Purpose

`apps/picker-app` is a thin online adapter over V2-003. An individually
authenticated pilot picker sees released work, atomically self-claims an order,
records each frozen line as picked or unavailable, and packs it for rider claim.

## Required Screens And Actions

- MSG91 sign-in and current session.
- Released unclaimed tasks for the sole outlet.
- Atomic self-claim with a visible conflict if another picker wins.
- Frozen order-line identity, quantity, and pack facts.
- Per-line `picked` or `unavailable` action.
- Partial-unavailability summary showing the server-calculated COD reduction.
- All-unavailable cancellation state.
- Pack completion when at least one line is picked.
- Refresh/relaunch recovery from authoritative server state and polling while
  active.

The app uses `packages/api-client-ts`. It cannot change products, prices,
quantities, stock directly, substitute a line, or invent a task transition.

## Deferred

Device pairing, barcode scanning, weighted-item capture, substitutions,
manual assignment, offline mutation queues, batching/waves, pickup handoff,
label printing, and performance analytics are deferred.

## Acceptance

Agent Device proves login, queue, concurrent claim, each line decision,
partial/all-unavailable behavior, pack, retry/idempotency, refresh, and
propagation to operator/customer using the real admitted order.
