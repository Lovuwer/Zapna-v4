spec_id: V2-059
title: Product Substitutions Deferred
status: deferred_not_launch_scope
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-059: Product Substitutions Deferred

Phase 1 does not substitute products. A picker has exactly two line actions:
`Picked` and `Unavailable`.

No substitution preference, candidate search, proposal, customer decision,
manual note, price adjustment, notification, operator queue, API route, table,
worker, or generated client should be implemented from this spec.

V2-003/V2-016/V2-038 own the approved unavailable-line behavior: release stock,
set online availability to zero pending review, adjust COD/pay-at-pickup due, or
create the exact Razorpay refund intent.

## Reopening Condition

A future accepted spec must justify the customer UX and implement explicit
consent, stock transfer, pricing/refunds, timeouts, and concurrency without
weakening the first-Picked cancellation rule.

## Definition Of Done

- Launch apps expose no substitution affordance.
- Active checkout/order/payment specs do not depend on V2-059.
- Picker `Unavailable` converges without a substitute.
