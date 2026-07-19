spec_id: V2-067
title: Phase 1 Customer Identity, Profile, Addresses, And Receivers
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-067: Phase 1 Customer Identity, Profile, Addresses, And Receivers

## Scope

- +91 E.164 customer identity authenticated by MSG91 SMS OTP before storefront.
- Enumeration-safe start/verify responses, cooldowns, attempt/rate limits,
  short OTP expiry, and session rotation/revocation.
- English profile with name and phone; no guest mode.
- Confirmed Google-assisted delivery addresses with structured text and pin.
- One selected address version for cart/quote.
- Optional alternate receiver name/phone snapshot per order.
- Account deletion request that revokes sessions and erases/minimizes profile,
  addresses, and receivers subject to legally required transaction retention.

## Out Of Scope

- Email/password/social login, WhatsApp/voice OTP fallback, saved cards, wallet,
  membership, preferences/personalization, multi-store context, masked phone
  relay, or behavioral analytics.

## Receiver Privacy

- Receiver phone is visible only to the assigned rider after supermarket pickup
  and until delivered/failed/cancelled.
- Every reveal is audited; terminal state revokes access and clears app cache.
- Raw phone/address is forbidden in logs, metrics, analytics, and notifications.

## Staff Boundary

Customers are separate from staff. Owner/operator-created staff accounts use
the same MSG91 OTP transport but V2-026 owns staff roles/capabilities. Customer
routes never elevate into staff context.

## Verification Evidence Required

- India E.164, DLT/template configuration, rate/cooldown, enumeration, OTP
  expiry/replay, session rotation/revocation tests.
- Address ownership/version and selected-context tests.
- Receiver bounded reveal/audit/cache purge tests.
- Account deletion and legally retained order-minimization tests.
- PII scrub tests.

## Definition Of Done

- Authenticated customers have one safe profile/address context.
- Alternate receiver disclosure is bounded to the assigned active rider.
- Account deletion is explicit and operational.
- No guest mode, fallback OTP channel, masked relay, or personalization system is
  introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-067 customer context.
- Foundation owners: V2-026 identity/session policy and V2-004 RLS/audit.
- Forbidden/deferred: guest, social auth, voice/WhatsApp OTP, masked relay,
  membership, personalization, and multi-store.
- New foundation introduced: No.
