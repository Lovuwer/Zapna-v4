spec_id: V2-039
title: Phase 1 Store Pricing Configuration; Promotions Deferred
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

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

- The three launch values are V2-039-owned and operator-configurable; V2-068
  snapshots/consumes them at runtime.
- No promotion engine or launch UI is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-039 pricing configuration.
- Uses V2-013 operator adapter and V2-068 quote/admission authority.
- Forbidden/deferred: V2-048, coupons, membership, bank offers, tips, handling,
  loyalty, referrals, wallet, and surge.
- New foundation introduced: No.

## V2-074 Tenant Configuration Amendment

The three integer-paise facts are stored per independent supermarket tenant and
its sole outlet. V2-074 activation requires a valid configuration version but
does not add a promotion or coupon engine. Quotes remain V2-068-owned and carry
the supermarket/configuration version used. Cross-tenant reads, writes, and
configuration leakage are denied by V2-004 RLS and V2-026 capabilities.

The V2-039 facts, persistence, reader, activation adapter, and review are merged
on the audited baseline. Do not create another V2-039 product lane. V2-074 and
V2-068 integration must consume that implementation and publish cross-tenant,
version, pause/activation rollback, redacted audit/trace, and completion-contract
evidence at their own boundaries.
