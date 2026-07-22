spec_id: V2-039
title: Phase 1 Store Pricing Configuration; Promotions Deferred
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-039: Phase 1 Store Pricing Configuration; Promotions Deferred

## Active Scope

The supermarket owner/operator configures three outlet values in integer paise:

- `minimum_order_subtotal_paise`;
- `delivery_fee_paise`; and
- `free_delivery_subtotal_threshold_paise`.

The minimum subtotal must be greater than zero. The free-delivery threshold
must be at least the minimum subtotal. V2-068 is the
sole quote/admission authority and snapshots the applied configuration version.
Pickup has no delivery fee.

## Deferred

Coupons, promotion codes, campaign budgets, discounts, bank/card offers,
membership pricing, loyalty, referrals, wallet, tips, handling fees, surge,
first-order offers, and personalized pricing are not launch scope.

No hold, redemption, campaign worker, coupon route, UI, or generated client
should be implemented.

## Verification Evidence Required

- Integer-paise and configuration-version tests.
- Minimum/threshold equality and invalid-threshold tests.
- Delivery versus pickup fee tests.
- Proof that quotes contain no promotion/coupon adjustment or redemption.

## Definition Of Done

- The three launch values are operator-configurable and V2-068-owned at runtime.
- No promotion engine or launch UI is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-039 pricing configuration.
- Uses V2-013 operator adapter and V2-068 quote/admission authority.
- Forbidden/deferred: V2-048, coupons, membership, bank offers, tips, handling,
  loyalty, referrals, wallet, and surge.
- New foundation introduced: No.
