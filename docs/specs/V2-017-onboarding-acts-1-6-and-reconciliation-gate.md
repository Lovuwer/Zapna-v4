spec_id: V2-017
title: Phase 1 Multi-Supermarket Fulfilment Readiness Gate
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent rollout review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-10

# V2-017: Phase 1 Multi-Supermarket Fulfilment Readiness Gate

## Purpose

Block launch until independent supermarket fixtures can complete the approved end-to-end
pilot with real configured actors and recovery ownership.

## Required Evidence

1. Onboarding: two independently approved owners use deployment-provisioned,
   expiring single-use invitations to bootstrap one outlet each; signup without
   an invitation fails closed. Protected Zapna activation proves exclusive 2D
   radius, overlap rejection, touching boundary denial, pause,
   edit/reapproval, reject/edit/resubmit, and isolation.
2. Staff: individual owner, operator, picker, and rider accounts authenticate by
   MSG91 OTP and belong to one supermarket; no shared or cross-store account.
3. Catalog: ordinary and fresh-produce files parse, map, validate, approve, and
   publish fixed-pack listing/price/stock; restricted goods are rejected.
4. Images/storefront contract: one safe primary image and global two-level
   category projection are correct; inactive categories remain empty/visible.
   Customer-app visual implementation is not a milestone requirement.
5. Customer API/client: global identity/address, Google-assisted confirmed pin,
   zero-or-one supermarket resolution, saved per-store carts, current quote,
   and both checkout substitution choices work.
6. Admission/payment: COD order + all stock + capacity are atomic. Razorpay,
   payment UI, wallet, payout, and settlement are later release work.
7. Picking: paired picker device self-claims, official `expo-camera` barcode
   evidence, Picked/Unavailable, positive integer `picked_weight_g` without
   repricing, pre-pick cancellation race, bounded checkout-authorized
   substitution, pack, and pickup collection work without manual assignment.
8. Delivery: packed task receives automatic single/multi-delivery assignment
   advice, Core accepts one automatic assignment revision, navigation opens,
   bounded tracking and
   Expo Camera POD work, cash/store-owned-QR COD collection precedes delivery,
   and failure requires return.
9. Recovery/privacy: unavailable stock zero/review, allowed/forbidden
   substitution,
   deterministic Core fallback when FleetOps is unavailable, COD deposit,
   failed-return sellable disposition, account deletion, receiver phone expiry,
   offline replay/conflict evidence, secret/PII scrubbing, audit, and
   operational alerts are owned.
10. Rollback: new actions can stop while expiry, refunds, payment
    reconciliation, reads, privacy cleanup, cash custody, and recovery continue.

## Launch Blockers

- Any manual order-confirm, picker-assign, or rider-assign dependency.
- Any Zapna money custody/split/settlement path or non-store Razorpay credential.
- Partial order admission, oversold stock/window, or missing idempotency/RLS.
- Live POS/ERP, PhonePe, FCM/push dependency, raw FleetOps/app provider calls,
  a second route/delivery authority, 3PL, or hidden unbounded feature UI.
- Missing exact verification command/output or independent review.
- Missing `OPERATOR_IMPORT_DASHBOARD_E2E_VERIFIED`, picker/rider/operator/cross-
  app UI receipts, registered completion contracts, or retained-stack
  `VERIFIED` receipt.

## Definition Of Done

- Every item above has fresh named evidence and an operational owner.
- Required guards are enabled only for the named supermarkets/environment.
- Independent reviewer returns the repository's production-readiness verdict
  for the declared pilot scope.

## Foundation Usage Evidence

- Owning product/spec slice: V2-017 readiness only; no runtime domain authority.
- Uses V2-001 release evidence plus the active owning specs.
- Forbidden/deferred: V2-048 dependency and every launch blocker listed above.
- New foundation introduced: No.
