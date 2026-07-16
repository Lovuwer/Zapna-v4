spec_id: V2-039
title: One-Store Promotions, Coupons, And Discount Allocation
status: Rich-commerce follow-on contract
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; campaigns require finance/operations approval and independent review
updated_for: single-supermarket rich-commerce follow-on
updated_at: 2026-07-13

# V2-039: One-Store Promotions And Coupons

## Status

V2-039 replaces the legacy pricing-platform contract with store-funded
promotions and coupons for one supermarket. V2-024 remains completed catalog
authority; this spec adds offer rules and quote-time discount facts without
editing catalog price or MRP.

## Purpose

Give customers transparent offers and coupons while keeping all eligibility,
budget, stacking, and paise allocation server-authoritative and reproducible at
checkout and later returns.

## Follow-On Scope

- Item, category, cart-threshold, first-order, and customer-entered coupon rules
  with fixed-paise, percentage-basis-point, and free-delivery rewards.
- Public offer summaries for home/search/PDP and authoritative evaluation for a
  server cart/checkout quote.
- Explicit campaign windows, audience rules, per-customer limits, redemption
  limits, and one-store budgets.
- Deterministic line-level allocation of order discounts in integer paise.
- Operator create, review, schedule, pause, resume, and retire workflow.
- Frozen promotion snapshot consumed by V2-003, V2-038, and V2-040.

## Out Of Scope

- Dynamic surveillance pricing, marketplace/vendor funding, ad auctions,
  wallets, gift cards, loyalty points, referrals, memberships, bank/card offers,
  Razorpay offers, POS promotion sync, AI-authored live campaigns, personalized
  price discrimination, or a platform-admin pricing engine.
- Changing V2-024 selling price/MRP or trusting client-calculated savings.

## Dependencies And Authority

- V2-024 owns listing identity, published selling price, MRP, and availability.
- V2-068 composes the final server-cart/checkout quote and calls V2-039;
  V2-039 owns only promotion eligibility, discount allocation, budget hold, and
  redemption facts.
- V2-003 freezes the accepted quote/promotion allocation on the order.
- V2-038 and V2-040 consume frozen allocations for refund and tax documents.
- V2-013 renders operator campaign controls; V2-011 provides transactional
  refetch hints, not marketing delivery.
- V2-004 owns runtime/RLS/idempotency; V2-026 owns protected actions; V2-050
  owns `/v1`, OpenAPI, and generated clients.

## Module Design

The `promotions` module has one interface: read displayable offers, evaluate a
server-owned quote, hold or release an allocation, apply a verified order fact,
and execute a versioned campaign command. Customer/operator HTTP handlers and
asynchronous fact consumers are adapters; campaign rules, stacking, budget
locking, audience predicates, and reward allocation remain local to the module.

Postgres is local-substitutable. Calls that participate in V2-068 quote or
V2-003 order transactions are in-process and use the global lock order. Later
verified order/payment facts arrive through event or job adapters that invoke
the same module interface; inbound facts do not create a dependency port. The
interface is the test surface: tests provide authoritative cart/order inputs and
assert priced results, holds, redemptions, releases, and stable problems without
testing repositories or individual rule helpers directly.

## Core Data Model

| Record | Purpose |
| --- | --- |
| `promotion_campaign` | Store/outlet, type, window, state, priority, audience, funding source `store`, and version. |
| `promotion_rule` | Typed eligibility predicates and reward with bounded integer paise/quantity fields. |
| `coupon_code` | Normalized keyed hash, campaign reference, state, safe display label, and limits; raw codes are not logged. |
| `promotion_budget` | Approved budget paise, held/redeemed/released totals, and version. |
| `promotion_quote` | Cart/version-bound evaluation with eligible/rejected reasons, total discount, line allocations, expiry, and ruleset hash. |
| `promotion_redemption` | Order-bound hold/redeem/release record with customer, campaign, amount, and idempotency lineage. |

There is at most one active redemption hold per
`(quote_id, campaign_ruleset_composition_hash)`, enforced independently of the
caller's idempotency key. Concurrent different-key requests return the existing
hold or a stable conflict. Replacing a quote's campaign composition locks all
affected budgets in ascending promotion id, releases the prior hold, and
creates the new hold in one transaction.

## Pricing Invariants

- Every money field is integer `*_paise`; floating-point discount math is
  forbidden.
- V2-024 published selling price and MRP are inputs, never mutated.
- Line payable cannot be negative and cannot exceed the line's pre-discount
  payable/MRP constraint.
- Total discount equals the exact sum of deterministic line allocations.
  Rounding remainder is distributed by a documented stable order such as
  greatest remainder then listing/line id.
- Default stacking is one automatic promotion plus at most one coupon. Any
  stackable combination must be explicitly configured and independently tested.
- Coupon validity, audience, limits, stock, cart, time, and budget are
  re-evaluated at order creation; a UI badge is never authority.
- Budget and per-customer redemption are held atomically under the V2-068
  global lock order. Failed/expired order creation releases the hold
  idempotently. For manual payment, V2-003 redeems it in the same transaction
  that commits the order as `payment_skipped`; for Razorpay, the verified
  V2-012 `paid` fact redeems it exactly once.
- An order-bound hold is never released by a generic age reaper. It remains
  held through `payment_pending` and releases only from a verified terminal
  payment failure/expiry or legal V2-003 cancellation fact.

## HTTP Adapter Contract

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/v1/promotions/available` | Customer-safe active offer summaries for current storefront context. |
| `POST` | `/v1/internal/promotions/evaluate` | Evaluate authoritative cart lines and optional coupon for a quote version. |
| `POST` | `/v1/internal/promotions/quotes/{quote_id}/hold` | Atomically hold budget/redemption before order commit. |
| `POST` | `/v1/internal/promotions/redemptions/{id}/facts` | Redeem or release from V2-003 terminal facts. |
| `GET` | `/v1/operator/promotions` | Campaign queue, budget, redemption, and exception visibility. |
| `POST` | `/v1/operator/promotions` | Create a draft campaign. |
| `POST` | `/v1/operator/promotions/{promotion_id}/actions` | Validate, schedule, pause, resume, or retire a versioned campaign. |

Coupon entry is part of the owning cart/checkout route; clients do not call a
separate enumerable coupon-validation endpoint. Every mutation uses V2-004
idempotency and expected version.

Manual-order redemption is an in-process V2-039 domain command inside the
V2-003 transaction, not a call to the internal facts route while locks are
held. The internal facts route accepts later verified asynchronous Razorpay or
terminal order facts and reconciles the same persisted redemption idempotently.

## Roles And Capabilities

Customers see safe eligible offers and submit a coupon through checkout.
Operators may draft campaigns. A store owner/finance-authorized actor approves
budget and activation under step-up. Service identities evaluate/hold/redeem
only within persisted cart/order context. No actor can bypass MRP, budget,
audience, per-customer, or tenant/outlet predicates.

## Domain Guards

Promotion-owned controls default off: `promotions.display.enabled`,
`promotions.evaluate.enabled`, `promotions.coupons.enabled`, and
`promotions.operator_activation.enabled`. Emergency disable blocks new holds
and releases abandoned holds while preserving order snapshots, redemptions,
refund allocations, and reads. No V2-048 dependency is introduced.

## State Machines

```text
draft -> validated -> scheduled -> active -> paused -> active
active -> ended -> retired
```

```text
evaluated -> held -> redeemed
held -> released
```

No edit to an active rule changes existing quotes or orders; material edits
create a new campaign/rule version.

## Failure, Abuse, And Privacy Rules

- Coupon errors use non-enumerating customer-safe reason groups.
- Rate-limit repeated coupon guesses by customer/session/device risk context
  without storing raw attempt values in logs.
- Expired/stale quote, price, stock, audience, or budget returns a fresh quote
  requirement, never silent repricing.
- Operator audit stores rule changes, approval, budget, and reason; customer PII
  is excluded from campaign analytics.

## Thought Experiments

| Scenario | Required answer |
| --- | --- |
| Two final redemptions race for the remaining budget. | Atomic hold permits only the amount within approved budget. |
| Search shows an ended offer badge. | Checkout re-evaluation removes it and returns a safe reason/fresh quote. |
| Partial return follows an order coupon. | V2-038 uses the frozen deterministic line allocation, not a new campaign evaluation. |
| Operator pauses a campaign after order creation. | Existing frozen order remains unchanged; new quotes cannot hold it. |
| Manual discounted order commits. | The promotion redemption and V2-003 `payment_skipped` order commit are atomic; no abandoned-hold reaper can release it. |
| Customer guesses coupon codes. | Non-enumerating response and rate limit apply; raw guesses are not logged. |

## Verification Evidence Required

- Paise property tests for proportional allocation, rounding remainder, zero,
  threshold boundaries, MRP caps, and no-negative payable.
- Concurrency tests for budget, customer limit, hold/redeem/release, duplicate
  requests, manual `payment_skipped`, Razorpay payment-pending/paid/failure,
  order-bound hold reaper exclusion, abandoned quote recovery, concurrent
  different-key same-composition holds, and atomic composition replacement.
- Eligibility tests for item/category/cart/customer/time/audience, stacking,
  stale price/stock/quote, and coupon non-enumeration.
- RLS/capability/generated-client tests and rollback evidence.
- Frozen-allocation integration tests with V2-003, V2-038, and V2-040.

## Foundation Usage Evidence

- Owning product/spec slice: V2-039 store-funded promotions and coupons.
- Foundation dependencies read: V2-001, V2-004, V2-026, V2-050 usage guide; V2-003, V2-013, V2-024 and legacy V2-039.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, POS/ERP, wallet, loyalty, marketplace ads, platform admin.
- Existing files/routes/gates extended: published V2-024 listing reads, checkout quote handoff, V2-003 snapshots, V2-013 modules.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.

## Definition Of Done

- One `promotions` module interface is the caller and test surface; HTTP and fact adapters contain no pricing or budget decisions.
- The server can reproduce every displayed/applied offer from versioned rules,
  a quote hash, and frozen paise allocations.
- Budget/redemption concurrency cannot overspend and rollback releases holds.
- V2-024 remains catalog price authority and clients remain non-authoritative.
- Production activation remains gated on finance/operations approval, abuse
  controls, rollback, observability, and independent review.
