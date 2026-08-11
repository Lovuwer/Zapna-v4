spec_id: V2-017
title: Phase 1 Single-Supermarket Fulfilment Readiness Gate
status: Phase 1 bounded pilot contract
production_readiness: Not self-approved; requires one retained-stack journey and independent review
updated_for: single-supermarket COD completion scope
updated_at: 2026-08-10

# V2-017: Phase 1 Single-Supermarket Fulfilment Readiness Gate

## Purpose

Block the pilot until one real invited supermarket can complete the complete
customer-to-delivery journey without fixture-only or manual database handoffs.
This readiness gate consumes owning specifications; it creates no runtime
domain authority.

## Required Evidence

1. One deployment-provisioned, expiring, single-use invitation bootstraps the
   pilot owner through MSG91 OTP and creates one tenant/store/outlet shell.
2. Individual owner/operator/picker/rider identities can authenticate and act
   only inside the pilot supermarket. Initial staff provisioning may use the
   private pilot command; a staff-management product is not required.
3. One real ordinary or fresh-produce workbook passes upload safety, parsing,
   deterministic/manual mapping, operator review, protected approval, and
   atomic publish.
4. Every listed product has one safe primary image. Missing-image products
   remain hidden and not orderable.
5. The canonical customer app uses the complete intentional donor design for
   every active Phase 1 screen and state. Generated clients replace donor
   fixtures and local commerce authority.
6. A confirmed Google-assisted address resolves against the pilot outlet's one
   active radius.
7. One COD order atomically commits order, every stock line, and one delivery
   capacity booking or commits nothing.
8. An online picker atomically self-claims, marks every line `Picked` or
   `Unavailable`, packs at least one picked line, and hands it to delivery.
9. An online rider atomically self-claims the packed task, opens external Google
   navigation, records the exact integer-paise COD amount, and records
   `delivered` or `failed`.
10. Customer, picker, rider, and operator read the same canonical order state
    and the final stock result survives refresh/relaunch.

## Deferred Evidence

Phase 1 does not require a second supermarket, overlap geometry, Razorpay,
refund execution, pickup, substitutions, stock counts, barcode/weight proof,
offline replay, tracking, POD media, cash deposit, returned-stock automation,
FleetOps/VROOM, Gemini, autonomous image generation, advanced merchandising, or
multiple per-spec completion receipts.

Existing implementation for any deferred item may remain disabled or unused;
it does not count as authority and cannot block the golden journey.

## Launch Blockers

- Partial order admission, oversold stock/window capacity, float money, missing
  tenant isolation, or missing critical idempotency.
- Customer, operator, picker, or rider surface terminating in fixtures, fake
  success, blank application roots, or manual database mutation.
- Missing image gate, real workbook evidence, customer catalogue read, or
  canonical cross-app order-state propagation.
- A required dependency on Razorpay, FleetOps, live POS/ERP, push
  notifications, offline mutation queues, or any explicitly deferred system.
- Missing `CROSS_APP_JOURNEY_VERIFIED` receipt or unresolved P0/P1 independent
  review finding.

## Definition Of Done

- One retained candidate executes every required stage continuously.
- The terminal customer/order/catalogue/stock assertions use persisted Core
  state through generated clients.
- Deferred systems remain hidden and non-blocking.
- A human retains release approval.

## Foundation Usage Evidence

- Uses V2-004/V2-026/V2-050 without expanding them.
- Uses owning product specifications through their Phase 1 Pilot Dispositions.
- New foundation introduced: No.
