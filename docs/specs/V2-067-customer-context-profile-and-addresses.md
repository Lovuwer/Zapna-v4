spec_id: V2-067
title: Phase 1 Customer Identity, Profile, Addresses, And Receivers
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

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
  membership, preferences/personalization, masked phone relay, or behavioral
  analytics. Cross-supermarket cart/order joins remain forbidden even though
  customer identity and address ownership are global.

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
  membership, personalization, cross-supermarket joins, and mixed-store carts.
- New foundation introduced: No.

## V2-074 Global Customer And Supermarket Context Amendment

Customer identity and saved addresses are global to Zapna, subject to the
existing ownership/deletion rules. A customer may hold one selected context and
one active cart per supermarket; context includes the resolved supermarket and
sole outlet, serviceability decision/version, and address version. A raw
store/outlet header never selects another tenant. Customer routes fail closed
when context is missing, stale, or unauthorized.

Changing the selected address never copies, mixes, or deletes cart lines. If
the new address resolves another supermarket or none, the former
supermarket-keyed cart is preserved but unavailable in the new context. When
the customer returns to an address resolving that supermarket, the saved cart
is restored only after V2-068 revalidates every line, price, stock, taxonomy,
and serviceability fact.

Implementation remains pending. E2E acceptance must prove one customer can use
two independent supermarket carts without cross-reading catalog/orders,
address-switch preservation/restoration without line copying, address ownership
and deletion, strict-radius boundary denial, idempotent context updates,
forced-RLS denial, PII-redacted audit, and generated-client completion
publication. The checkout-only `substitution_allowed` choice is accepted and
snapshotted by V2-068/V2-059, not stored as a global customer profile preference
by V2-067.
