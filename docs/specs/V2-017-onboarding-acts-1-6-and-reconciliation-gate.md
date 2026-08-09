spec_id: V2-017
title: Phase 1 One-Supermarket Readiness Gate
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent rollout review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-08-10

# V2-017: Phase 1 One-Supermarket Readiness Gate

## Purpose

Block launch until the one supermarket can complete the approved end-to-end
pilot with real configured actors and recovery ownership.

## Required Evidence

1. Owner bootstrap: one deployment-provisioned, expiring, single-use
   invitation bound to the approved supermarket and `+91` owner phone is
   redeemed through MSG91 OTP; it atomically creates only the initial owner
   membership and supermarket/store shell, is enumeration-safe and
   non-replayable, and requires no manual database mutation.
2. Store: legal/invoice/support identity, hours, pricing/minimum/fee,
   serviceability radius/overrides, and today/tomorrow delivery/pickup windows.
3. Staff: the bootstrapped owner creates the remaining individual
   owner/operator/picker/rider accounts; all authenticate by MSG91 OTP, with no
   shared account, public staff registration, or extra pilot role.
4. Catalog: ordinary and fresh-produce files parse, map, validate, approve, and
   publish fixed-pack listing/price/stock; restricted goods are rejected.
5. Images/storefront: one safe primary image and typed curated sections render;
   unsupported customer surfaces are absent.
6. Customer: Android/English auth, Google-assisted address, cart/current quote,
   minimum/fee, delivery/pickup selection, and status polling work.
7. Admission/payment: order + all stock + capacity are atomic; supermarket-
   direct Razorpay test mode, COD, pay-at-pickup, ten-minute expiry, and refund
   reconciliation are evidenced.
8. Picking: eligible picker self-claim, Picked/Unavailable, pre-pick
   cancellation race, pack, and pickup collection work without barcode or
   manual assignment.
9. Delivery: packed task enters rider pool, one rider atomically claims, Google
   Maps opens, cash/store-owned-QR COD collection precedes delivery, and failure
   requires return.
10. Recovery/privacy: unavailable stock zero/review, COD deposit, failed-return
   sellable disposition, account deletion, receiver phone expiry, secret/PII
   scrubbing, audit, and operational alerts are owned.
11. Rollback: new actions can stop while expiry, refunds, payment
    reconciliation, reads, privacy cleanup, cash custody, and recovery continue.

## Launch Blockers

- Any manual order-confirm, picker-assign, or rider-assign dependency.
- Any Zapna money custody/split/settlement path or non-store Razorpay credential.
- Partial order admission, oversold stock/window, or missing idempotency/RLS.
- Live POS/ERP, PhonePe, FCM/push dependency, live tracking, substitution,
  offline mutation, route optimizer/3PL, or hidden deferred UI becoming active.
- Missing exact verification command/output or independent review.

## Definition Of Done

- Every item above has fresh named evidence and an operational owner.
- Required guards are enabled only for the named outlet/environment.
- Independent reviewer returns the repository's production-readiness verdict
  for the declared pilot scope.

## Foundation Usage Evidence

- Owning product/spec slice: V2-017 readiness only; no runtime domain authority.
- Uses V2-001 release evidence plus the active owning specs.
- Forbidden/deferred: V2-048 dependency and every launch blocker listed above.
- New foundation introduced: No.
