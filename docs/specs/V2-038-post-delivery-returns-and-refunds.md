spec_id: V2-038
title: Phase 1 Narrow Refund Intents
status: Phase 1 reset contract
production_readiness: Not self-approved; requires payment review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-038: Phase 1 Narrow Refund Intents

## Purpose

Own refund eligibility, reason, and amount for the few automated pilot cases.
V2-012 alone executes Razorpay refunds.

## Automated Refund Reasons

| Reason | Eligibility | Amount |
|---|---|---|
| `customer_cancel_before_first_picked` | V2-003 accepted cancellation while no line is Picked | Remaining unallocated captured liability after any prior line obligations, including the frozen delivery fee. No obligation exists when nothing was captured. |
| `picker_line_unavailable` | V2-016 accepted Unavailable line | Frozen unavailable line total. |
| `all_lines_unavailable` | Every line terminal Unavailable | Remaining unallocated captured liability after prior line obligations, which necessarily includes the frozen delivery fee. |
| `late_capture_after_closed_order` | Verified capture arrives after expiry or an accepted pre-capture cancellation already closed/released the order | Remaining unallocated captured liability; fulfilment never reopens. |

- One immutable intent is unique per order/reason/line revision.
- All money uses integer paise.
- Refund obligations partition the captured amount: the sum of immutable
  obligation amounts cannot exceed captured paise, and no paise may belong to
  two obligations.
- Provider execution state does not change business liability. Completed plus
  in-flight provider attempts cannot exceed captured payment, but a
  definitively failed attempt leaves its original obligation outstanding.
- COD/pay-at-pickup creates no provider refund; V2-003 lowers amount due or
  closes unpaid.
- Partial shortages do not refund the delivery fee or rerun delivery eligibility.
- V2-038 supplies deterministic eligibility, reason, line revision, and amount
  rules to V2-068. V2-068 alone persists the immutable refund obligation with
  the order/line transition in the same order-root Postgres transaction. No
  closed/reduced order can commit without the durable obligation. The
  obligation is authoritative at commit; only its V2-012 provider-execution
  request is delivered asynchronously.
- That provider-execution request uses the existing V2-004 durable idempotency
  contract. V2-012 claims the committed outstanding obligation as its durable
  source; V2-038 does not own a second outbox, webhook ledger, dispatcher, or
  Razorpay payload. `store_payment_fact_outbox` is reserved for verified
  provider outcomes returning to the order root.
- When a terminal full-closure reason occurs, lock the order's refund-liability
  row and allocate only `captured_paise - sum(existing_obligation_paise)`.
  Existing line obligations count regardless of whether their provider attempt
  is pending, unknown, succeeded, or definitively failed.
- A pre-capture cancellation closes the order without a refund obligation. If a
  capture later verifies, `late_capture_after_closed_order` allocates the then
  unallocated captured liability exactly once.

## Operator-Assisted Case

A prepaid failed delivery may create a scoped operator review item. Returned
goods remain unavailable until operator sellable confirmation. This is the
V2-028 failed-delivery return-to-supermarket path, not a customer
post-delivery-return feature. Customer return requests, return windows,
exchange, pickup/dropoff, wallet/store credit, and arbitrary refund entry remain
out of scope.

## Deep Module Boundary

The `refundintents` rule module validates one allowlisted owning fact and
returns a data-only obligation decision. It does not persist, open a
transaction, call Razorpay, or modify order/stock. V2-068 privately persists
the accepted decision inside `orderroot`.

## Verification Evidence Required

- Eligibility and exact-paise amount tests for all four automated reasons.
- Duplicate/concurrent cross-reason obligation partition and captured-balance
  cap tests.
- Provider verified-failure tests proving the same obligation remains
  outstanding and can receive a new attempt without changing its amount.
- Transaction rollback tests proving neither the order/line transition nor its
  obligation can commit alone, plus replay tests proving one obligation creates
  one provider-execution request.
- COD/pay-at-pickup no-provider-refund tests.
- Failed-delivery operator-review and no-auto-stock-restore tests.

## Definition Of Done

- Only approved narrow reasons can reach V2-012.
- Refund eligibility/amount and provider execution remain separate authorities.
- No broad returns platform, exchange, wallet/store credit, or automatic stock
  restoration is introduced.

## Parallel Worktree Contract

- V2-068/order-root owns cross-domain order transactions, V2-012 owns provider
  execution and verified payment/refund facts, and V2-038 owns refund
  eligibility and obligation policy.
- Their implementation worktrees use disjoint owned files and integrate only
  through committed published facts and shared fixtures.
- No slice imports source, generated output, or fixtures from an unmerged
  worktree. A shared contract change merges independently before consumers use
  it.

## Foundation Usage Evidence

- Owning product/spec slice: V2-038 narrow refund intent policy.
- Uses V2-003/V2-016 facts and V2-012 execution.
- Forbidden/deferred: exchange, 3PL, wallet/store credit, automatic failed
  delivery refund, arbitrary refund entry, and V2-048.
- New foundation introduced: No.
