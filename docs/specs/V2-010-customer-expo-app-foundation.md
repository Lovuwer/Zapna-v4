spec_id: V2-010
title: Phase 1 Customer Android App
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires the Phase 1 cross-app journey
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-010: Phase 1 Customer Android App

## Purpose And Product Authority

The canonical app is `apps/customer-app`. The completed design application at
`C:\Users\Joel\Downloads\UI designs V2\zapna` is mandatory product and visual
source material. Before replacing a donor implementation, inventory its routes,
components, states, interactions, and navigation. Migrate and wire the intended
experience; do not replace it with a generic shell.

The donor is not backend authority. Catalog, price, stock, serviceability,
cart, window, order, and status facts come from generated Zapna clients.
Fixtures, elapsed-time order simulations, local-only cart authority, fake OTP,
and buttons that terminate without a server mutation cannot ship.

## Phase 1 Pilot Scope

- Android, English, INR, one invited supermarket, and one outlet.
- MSG91 OTP before storefront access; no guest checkout.
- Google place search, editable pin, saved delivery address, and server
  serviceability decision.
- The donor-derived home, bottom navigation, categories, search, product cards,
  product detail sheet/page, cart, address selection, checkout, account, order
  history, order detail, and status presentation.
- Only catalog listings with a safe approved primary image are visible.
- One server-authoritative cart, one selected delivery window, and COD order
  admission through V2-068.
- Backend-returned order status polling through Confirmed, Scheduled, Picking,
  Packed, Rider claimed, Out for delivery, Delivered, Cancelled, or Delivery
  failed.
- Profile, saved-address management, logout, and account deletion.
- Online mutations. A cached read may be shown only with a visible stale state
  and must not invent price, stock, orderability, or order status.

## Required Donor Reuse

The implementation shall preserve the donor's intentional layouts, interaction
patterns, visual hierarchy, loading/empty/error states, product sheet behavior,
cart presentation, navigation, and account/order surfaces where they belong to
the active scope. It may adapt components to Expo/runtime constraints and real
contracts, but may not discard working design work for engineering convenience.

Every donor route must be recorded as one of:

1. `active_wired` — migrated and connected to a real backend contract;
2. `deferred_hidden` — preserved for later, unreachable in the pilot; or
3. `retired_conflict` — contradicts current product authority and is not used.

The launch journey must show that no active route relies on bundled commerce
fixtures, fake transports, mock success, or manual database edits.

The initial route disposition is:

| Donor surface | Pilot disposition |
| --- | --- |
| `onboarding/login`, `phone`, `otp` | `active_wired`; remove guest/fake OTP behavior. |
| `onboarding/location`, `place-search`, `map`, `address-details` | `active_wired`; replace fixture places/fake coordinates/local address authority. |
| Home, Categories, Daily Picks, category detail, Search | `active_wired`; preserve presentation and use current server catalog/search facts. |
| Product cards, product sheet, and full PDP layer | `active_wired`; refresh the listing and show only approved source-backed facts. |
| Cart, cart address, delivery-window sheet, and Payment screen | `active_wired`; preserve design but make Payment perform real COD admission. |
| Account, Saved Addresses, Edit Account, Settings, Logout | `active_wired`; use customer/session/address contracts. |
| Order history cards and `order/[id]` | `active_wired`; replace seeded/elapsed-time demo state with real order reads/polling. |
| Reorder, Wishlist, Membership, Voice Search, Coupons/Tips | `deferred_hidden`; preserve components for later. |
| Notification-permission onboarding and live rider map | `deferred_hidden`; polling is the pilot authority. |
| Guest/skip login, fake OTP/geocode, fixture catalog/order server, mock payment success | `retired_conflict`; these may be retained only in isolated design/test fixtures. |

## Deferred But Preserved

Razorpay UI, pickup, coupons, tips, wishlist, membership, voice search, product
ratings/reviews, image galleries, bank offers, push notifications, live rider
maps, recurring orders, and other donor-only surfaces are `deferred_hidden`.
They must not be deleted merely to reduce Phase 1 scope, and they must not be
made visible until their real backend behavior is accepted.

Reorder is also deferred for the pilot; order history remains active.

## Contract Rules

- Use `packages/api-client-ts`; handwritten duplicate HTTP clients are not
  allowed.
- Use integer paise from server responses; the app never recalculates money.
- Product descriptions and claims must be approved source-backed facts.
- Secrets and session material use the platform-secure store; logs and
  analytics pass through the PII scrubber.
- V2-024 owns product/listing/price/stock, V2-067 identity/addresses, V2-014
  serviceability, V2-068 cart/admission, V2-003 order state, and V2-028
  delivery state.

## Acceptance

The app is complete only when Agent Device drives the real Android flow from
OTP and address selection through product discovery, cart, COD order placement,
cross-app fulfilment, and final customer-visible status using the same
candidate-bound environment and order identifier.
