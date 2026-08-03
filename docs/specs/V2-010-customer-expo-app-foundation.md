spec_id: V2-010
title: Phase 1 Customer Android App
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-010: Phase 1 Customer Android App

## Purpose

Migrate the approved interaction/layout language from
`C:\Users\Joel\Downloads\UI designs V2\zapna` into the canonical
`apps/customer-app`. The download project is a donor, not a second app or
domain authority.

The app is an adapter over generated backend clients. Backend catalog, cart,
quote, order, payment, stock, serviceability, window, and status facts always
win over fixtures or local state.

## Launch Contract

- Android only, English only, INR, and the supermarket's Indian timezone.
- Authenticate with +91 MSG91 SMS OTP before showing the storefront.
- No guest mode, voice/WhatsApp OTP fallback, or open staff flow.
- The resolved supermarket context always names exactly one outlet; no raw
  tenant/store header, QR/deep-link routing, or customer-designed store
  selector is authoritative.
- Google place search, map pin, and reverse geocoding for address UX.
- Fixed typed Home/category/banner/rail layouts fed by backend-owned ordered
  content.
- Search, categories, product detail, cart, current checkout, Razorpay/COD,
  scheduled delivery, optional pickup, order history/detail, status tracking,
  reorder, support phone/reference, addresses/profile, and account deletion.
- Refetch/poll backend state while visible. No push-notification dependency.
- Online-only mutations; cached reads must display a stale/offline state.

## Visible Product Facts

PDP may show:

- approved primary image;
- name, brand when supplied, fixed pack, category, veg marker;
- supermarket selling price and optional MRP;
- short approved description; and
- ingredients, allergens, nutrition, manufacturer, FSSAI, or storage only when
  an approved source supplied them.

AI-generated copy or images cannot invent/change product identity or facts.

## Hidden/Deferred Surfaces

Do not render membership, bank/card offers, wallet, rider tips, handling fees,
ratings/reviews, voice search, live rider map, referrals, reels, shopping
lists, wishlist/bookmarks, coupons, behavioral personalization,
support chat/tickets, or unsupported account menu items.

## Checkout UX

- Show configured minimum subtotal, one delivery fee, and free-delivery
  threshold/progress.
- Offer today/tomorrow two-hour delivery windows and optional pickup windows.
- A listed window is advisory until the order admission succeeds.
- Pay invokes current V2-068 quote/admission. If price, stock, address,
  serviceability, mode, or window changed, stop and display the refreshed quote;
  never charge the changed amount silently.
- Razorpay opens only after an `awaiting_payment` order exists.
- COD applies to delivery; pay-at-pickup applies only to enabled pickup.
- Orders cannot be edited. Cancellation action is shown only before first
  `Picked`; otherwise offer reorder from current facts.

## Customer Status

Render only backend-returned states:

```text
Awaiting payment
Confirmed
Scheduled
Picking
Packed
Rider accepted
Out for delivery
Ready for pickup
Delivered
Collected
Cancelled
Refund pending
Refunded
Delivery failed
```

There is no live rider location. The detail screen polls/refetches while visible.

## Local-State Rules

- SecureStore contains only the minimum auth/session material; auth tokens are
  never written to AsyncStorage or bundled configuration.
- The generated client reads the current SecureStore session for every request
  and injects the bearer header at request time. It must not capture a login-time
  token in a long-lived closure.
- Logout uses an idempotency key and purges the local session and device secret
  even when the server request fails.
- Cart/order/payment/stock/window state is not authoritative in Zustand,
  AsyncStorage, fixtures, or fake services.
- A network failure never predicts a mutation result or queues it for later.
- Idempotency keys survive a single online retry of the same intent.
- Requests propagate `AbortSignal`; leaving a screen cancels obsolete reads.
- Raw phone, address, receiver details, OTP, provider payloads, and map queries
  are forbidden in logs/analytics.
- No behavioral analytics SDK or event pipeline is included.

## Accessibility And UX

Preserve the donor's useful visual hierarchy while ensuring touch targets,
screen-reader labels, focus order, text scaling, loading/empty/error/stale
states, and Android back behavior for all critical journeys.

## Parallel Worktree Contract

- Customer feature worktrees own `apps/customer-app` routes, presentation, and
  app-local adapters only.
- The shared-runtime worktree owns non-generated `packages/api-client-ts`
  request/session behavior and stable cross-app runtime fixtures.
- The contract-integration worktree owns V2-050 registry changes, OpenAPI
  sources/snapshots, and all generated client files.
- Stable request/response fixtures must land before customer screen work fans
  out. Feature worktrees must not regenerate clients or import donor code,
  fixtures, or modules from an unmerged donor/feature worktree.

## Verification Evidence Required

- Route inventory proving approved donor screens migrate into
  `apps/customer-app` without a second client/state authority.
- Android/English/auth-before-storefront tests.
- Hidden/deferred surface snapshot and navigation tests.
- Current-quote price-change, minimum/fee, window, Razorpay/COD/pickup tests.
- Online-only/no-queued-mutation and stale-read tests.
- SecureStore read/write/delete, dynamic bearer, logout purge, and request
  cancellation tests.
- Status polling and no-live-map/no-push-dependency tests.
- Account deletion, support phone/reference, PII scrub, and accessibility tests.

## Definition Of Done

- The canonical Android app delivers the approved pilot journey.
- Generated clients/backend facts replace donor fixtures as authority.
- Unsupported UI is hidden rather than backed by speculative systems.
- No parallel app, guest mode, offline writes, push/live tracking, or
  server-driven page builder is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-010 customer Android adapter.
- Foundation owners: V2-001 canonical `apps/customer-app`, V2-026 auth,
  V2-050 generated clients, V2-067 customer context.
- Forbidden/deferred: iOS, V2-048, guest mode, offline writes, push, live map,
  membership, promotions, ratings, personalization, and donor-state authority.
- New foundation introduced: No.

## V2-074 Multi-Supermarket Consumption Amendment

The former one-supermarket launch bullets are superseded for the onboarding
contract. The app consumes a generated supermarket context, a global customer
identity/address, one supermarket-keyed cart, the shared two-level taxonomy,
and backend serviceability facts. It does not choose a tenant from raw headers.
It renders every master category in platform order, including inactive/empty
categories with no products. Distinct sellable packs or flavours are ordinary
listing choices with their own IDs, prices, and stock; the app does not invent
a separate variant authority.
The generated checkout contract exposes a required yes/no
`substitution_allowed` choice, with omitted legacy input treated as false.
Customer-app visual design and implementation are outside this fulfilment
program, but the generated client and future-app acceptance contract must
preserve the choice and its immutable order snapshot. Changing addresses keeps
the prior supermarket cart stored but unavailable; returning to that
supermarket restores it only after server reconciliation.

Implementation remains pending V2-074 activation, V2-050 OpenAPI/client
publication, and independent review. Acceptance must prove two tenants cannot
cross-read catalog/cart/order data, a missing context fails closed, and stale
taxonomy/serviceability versions force refetch. RLS, idempotency, abort,
PII-scrub, and online-only evidence remain required; app-local state is never
authoritative.
