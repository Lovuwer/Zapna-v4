spec_id: V2-045
title: Reorder And Recurring Grocery Intents
status: Deferred beyond Phase 1
production_readiness: No active routes, workers, or UI
updated_at: 2026-08-10

# V2-045: Reorder And Recurring Grocery Intents — Deferred

Phase 1 supports order history but not one-tap reorder, recurring templates,
schedules, reminders, subscriptions, or automatic order placement. Donor
reorder UI is preserved but hidden.

When reopened, reorder must create a fresh server cart and revalidate current
visibility, image, price, stock, serviceability, window, and fees. It may never
replay frozen historical commerce facts directly into admission.
