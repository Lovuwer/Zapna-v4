# Customer App Screen-To-Contract Adoption Matrix

Status: active implementation contract
Donor: `C:\Users\Joel\Downloads\UI designs V2\zapna`
Canonical app: `apps/customer-app`
Product authority: current specifications under `docs/specs/`
Phase 1 disposition synchronized: 2026-08-10

## Adoption Rules

- Preserve the donor's screens, navigation, components, assets, layout, and
  useful interaction behavior. Move them into the canonical app; do not
  redesign or rebuild them from memory.
- Donor fixtures, local fake services, fake OTP/geocoding, synthetic orders,
  captured WebViews, and local commerce stores are not authorities and are not
  copied as runtime dependencies.
- Every network operation goes through `packages/api-client-ts`. `existing:`
  below names an operation already present in `core.v1.json`. `required:` names
  an operation that must be added to OpenAPI and generated clients before that
  screen can be called connected.
- Backend profile, address, catalogue, stock, cart, quote, window, order,
  fulfilment, and status facts always win. Local state may hold only
  presentation state and the minimum secure session material allowed by
  V2-010.
- Deferred donor controls are hidden, not left visible, disabled, or fake.
- Deferred donor routes and components remain available as source material.
  Deferral never authorizes deleting the completed design.
- A screen is adopted only when its listed failure states and agent-device
  checkpoint pass against the real candidate on `zapna_pixel`.

## Current Baseline

`apps/customer-app` currently contains the runtime/API policy shell and returns
no customer product UI. The donor contains the intended customer journey.
Current OpenAPI already exposes authentication and basic catalogue read
operations, but the customer location, profile/address, storefront composition,
search, cart, COD checkout, order, and fulfilment operations named below are
still missing from the generated contract.

## Phase 1 Disposition

- The Payment screen remains active as the donor-designed COD checkout and
  order-confirmation surface. Razorpay, cards, wallets, bank offers, payment
  callbacks, and refund presentation are hidden.
- Reorder remains preserved but its route and tab entry are hidden for the
  pilot.
- Order detail remains active for canonical status, cancellation, unavailable
  line adjustments, COD due, and delivery outcome. Pickup, prepaid, refund, and
  proof-of-delivery controls are hidden.
- The active screen matrix below is exhaustive for the bounded pilot. Everything
  else in the donor is preserved under the deferred table.

## Active Screen Matrix

| Donor screen or surface | Canonical route | Owning current specs | Generated API operation(s) | Authoritative state | Required failure states | `agent-device` checkpoint |
|---|---|---|---|---|---|---|
| `app/_layout.tsx`, `app/(tabs)/_layout.tsx`, `app/onboarding/_layout.tsx` | root stack, onboarding stack, and tabs | V2-010 | `existing:getAuthSessionContext`; route-specific reads below | Secure session plus backend route data | bootstrap failure, expired session, blocked client, offline read | Launch on `zapna_pixel`; auth gate precedes storefront; onboarding back behavior and active Home/Categories/Daily Picks navigation match donor; Reorder entry is absent |
| `app/onboarding/login.tsx` | `/onboarding/login` | V2-010, V2-067 | none until phone submit; no guest operation | unauthenticated client state only | blocked client and offline explanation | Login screen matches donor; Skip/guest action is absent |
| `app/onboarding/phone.tsx` | `/onboarding/phone` | V2-010, V2-011, V2-067 | `existing:sendAuthOTP` | server OTP challenge/cooldown | invalid India number, cooldown/rate limit, safe provider/unavailable error | Submit a `+91` number; observe server-issued challenge and cooldown with no fixed OTP |
| `app/onboarding/otp.tsx` | `/onboarding/otp` | V2-010, V2-011, V2-067 | `existing:verifyAuthOTP`, `existing:getAuthSessionContext` | rotated backend session in SecureStore | wrong/expired/replayed OTP, attempts exhausted, resend cooldown, network failure | Verify test OTP; storefront opens only after authoritative session context; relaunch retains only permitted session |
| `app/onboarding/location.tsx` | `/onboarding/location` | V2-010, V2-067, V2-070 | `required:listCustomerAddresses`, `required:selectCustomerAddress` | backend-owned address list and selected address version | permission denied/blocked, empty list, API unavailable, stale cached read | Existing addresses render from API; selecting one records its server version; location permission denial remains usable |
| `app/onboarding/place-search.tsx` | `/onboarding/place-search` | V2-010, V2-014, V2-070 | `required:searchCustomerLocations`, `required:getCustomerLocationPlace` | server-mediated Google session and place result | empty query/result, provider limit/unavailable, cancelled/stale request, offline | Search a real place; choose a server result; raw query is absent from logs |
| `app/onboarding/map.tsx` | `/onboarding/map` | V2-010, V2-014, V2-070 | `required:getCustomerLocationPlace`, `required:reverseGeocodeCustomerLocation` | Google-suggested pin/address pending customer confirmation | reverse-geocode error, moved-pin stale result, permission denial, offline | Move the pin; observe a fresh reverse-geocoded suggestion; no client serviceability or fake coordinate calculation |
| `app/onboarding/address-details.tsx` | `/onboarding/address-details` | V2-010, V2-067, V2-070 | `required:createCustomerAddress`, `required:updateCustomerAddress`, `required:selectCustomerAddress`, `required:checkCustomerServiceability` | confirmed structured address/pin and version, then Zapna serviceability decision | validation error, version conflict, unserviceable, provider/API failure, offline save denial | Confirm and save; relaunch shows the same server address/version; serviceable and unserviceable fixtures render distinct states |
| `app/(tabs)/index.tsx` | `/` | V2-010, V2-014, V2-024, V2-069 | `existing:listCatalogCategories`, `existing:listCatalogListings`, `required:checkCustomerServiceability` | application-owned fixed Home composition over current published catalog facts for the selected serviceable address/outlet | loading, empty, stale cache marker, unserviceable, session/interface failure with retry | Home preserves the donor composition while rendering published products from Core; change selected address and observe authoritative serviceability/refetch |
| `app/(tabs)/categories.tsx` | `/categories` | V2-010, V2-024, V2-069 | `existing:listCatalogCategories` | published visible categories | loading, empty, stale, API failure | Categories match published Core records and survive process relaunch without fixture data |
| `app/category/[id].tsx` | `/category/[id]` | V2-010, V2-018, V2-024, V2-069 | `existing:listCatalogListings` | current visible/orderable listings, price, pack, image and stock | missing category, empty, pagination failure/retry, stale, API failure | Open a real category; every visible card has current price/stock and a safe ready image |
| `ProductSheet` / full PDP surface | route-preserving modal from cards | V2-010, V2-024, V2-069 | `existing:getCatalogListing` | fresh listing experience response | listing removed, sold out, price changed, API failure/stale | Tap a product; PDP refetches by listing ID, shows one approved primary image and source-backed facts, and hides ratings/gallery/bank offers |
| `app/search.tsx` | `/search` | V2-010, V2-018, V2-024 | `required:searchCustomerCatalog` | bounded one-outlet backend search | idle, empty, no result, pagination failure/retry, stale/cancelled query, offline | Search a published SKU; result opens the same real PDP; voice search is absent |
| `app/(tabs)/daily-picks.tsx` | `/daily-picks` | V2-010, V2-024, V2-069 | `existing:listCatalogListings` | application-owned fixed Daily Picks composition over current published, image-ready, orderable listing facts | empty selection, stale, unavailable listing, interface failure | Daily Picks preserves the donor layout without a server-driven section or recommendation interface and contains only current published/orderable listings |
| `app/cart.tsx` | `/cart` | V2-010, V2-039, V2-068 | `required:getCustomerCart`, `required:replaceCustomerCart`, `required:reconcileCustomerCart` | server cart, current listing facts and commercial configuration | empty, syncing, unavailable line, stock clamp, price/pack change, revision conflict, interface failure | Add/update/remove a real listing through authoritative cart replacement/reconciliation; kill/relaunch the app and observe the same server cart and integer-paise bill |
| `app/cart-address.tsx` | `/cart-address` | V2-010, V2-014, V2-067, V2-068, V2-070 | `required:listCustomerAddresses`, `required:selectCustomerAddress`, `required:checkCustomerServiceability`, `required:previewCustomerCheckout` | selected address/version, serviceability decision and current quote | no address, unserviceable, version conflict, quote refresh, API failure | Switch address from cart; cart/quote refreshes and checkout remains blocked until current serviceability succeeds |
| `app/payment.tsx` | `/payment` | V2-010, V2-068, V2-071 | `required:previewCustomerCheckout`, `required:listCustomerFulfilmentWindows`, `required:admitCustomerOrder` mapping only to V2-068 `admit_order` | current single-use quote with fixed COD availability, selected window, and atomically admitted order | stale quote/window, admission conflict, sold out, capacity race, idempotency payload mismatch, COD unavailable | Submit the canonical admission payload with a stable idempotency key; one submit creates one admitted order, an identical retry returns that order, and no route can create an order outside `admit_order` |
| `app/account.tsx` | `/account` | V2-003, V2-010, V2-067 | `required:getCustomerProfile`, `required:listCustomerOrders` | own backend profile and order history | empty orders, stale/API failure, session expired | Profile and real placed order appear after relaunch; no membership, wishlist, or unsupported menu entry |
| `app/account/saved-addresses/index.tsx` | `/account/saved-addresses` | V2-010, V2-067, V2-070 | `required:listCustomerAddresses`, `required:createCustomerAddress`, `required:updateCustomerAddress`, `required:deleteCustomerAddress`, `required:selectCustomerAddress` | own versioned backend addresses | loading, empty, validation/version conflict, delete-in-use denial, API failure | Add/edit/select/delete through the donor UI; refresh proves backend persistence and ownership |
| `app/edit-account.tsx` | `/edit-account` | V2-010, V2-067 | `required:getCustomerProfile`, `required:updateCustomerProfile` | own versioned backend profile | validation/version conflict, API failure | Edit name; relaunch proves persistence; phone change routes through OTP rather than local mutation |
| `app/profile-otp.tsx` | `/profile-otp` | V2-011, V2-067 | `required:startCustomerPhoneChange`, `required:verifyCustomerPhoneChange` | server challenge and rotated identity/session | bound-phone conflict, wrong/expired/replayed OTP, cooldown, API failure | Complete test phone-change OTP; old session is revoked and new session context owns the updated number |
| `app/settings.tsx` | `/settings` | V2-010, V2-067 | `required:requestCustomerAccountDeletion` | backend account-deletion request | reauthentication required, pending/already requested, API failure | The donor deletion confirmation performs a real account-deletion request; session/local secrets are purged and storefront cannot reopen |
| `app/logout-options.tsx` | `/logout-options` | V2-010, V2-067 | `existing:logoutAuthSession`, `existing:logoutAllAuthSessions` | backend session revocation plus unconditional local secret purge | server unavailable, already revoked, logout-all step-up failure | Logout with Core unavailable still clears local session; app returns to login and cannot reveal cached PII |
| `app/order/[id].tsx` | `/order/[id]` | V2-003, V2-010 | `required:getCustomerOrder`, `required:cancelCustomerOrder` | backend order/status projection, unavailable-line adjustment, and current integer-paise COD due | not found/forbidden, cancellation forbidden, partial/all unavailability, delivery failure, polling/API failure | Follow one real COD order through picker/rider changes; the screen polls backend and reaches Delivered without elapsed-time simulation or prepaid/refund state |

## Deferred Donor Screens And Controls

| Donor surface | Required canonical behavior | Authority |
|---|---|---|
| `app/(tabs)/reorder.tsx` and Reorder tab entry | Preserve the completed route and components; route and navigation entry absent | V2-003, V2-010, and V2-068: reorder deferred |
| `app/wishlist.tsx` and wishlist/bookmark actions | Route and entry points absent | V2-010 hidden/deferred |
| `app/onboarding/notifications.tsx` | Skip the push-permission route; onboarding completes after required address context | V2-010 and V2-011: no push dependency |
| Voice-search sheet/action | Hidden | V2-010 |
| Membership card and membership settings | Hidden | V2-010 and V2-073 |
| Order-message and recommendation/reminder toggles inside `app/settings.tsx` | Hidden; Phase 1 has no order-notification or marketing-message product | V2-010 and V2-011 |
| Coupons, tips, handling fee, wallet, bank/card offers | Hidden | V2-010 and V2-039 |
| Razorpay/card/wallet controls, payment callbacks, and refund presentation inside `app/payment.tsx` or order surfaces | Hidden; the active Payment screen admits COD orders only | V2-012 and V2-038 deferred; V2-068 owns COD admission |
| Pickup, collection, proof-of-delivery, and live rider controls | Hidden; Phase 1 is delivery-only with status polling | V2-003, V2-010, V2-028, and V2-072 |
| Ratings/reviews, gallery, invented description/trust claims | Hidden unless a future accepted spec supplies authoritative facts | V2-010 and V2-069 |
| Live rider map and notification tracking | Hidden; order detail polls backend status only | V2-010 and V2-072 |

## Adoption Gate

A row moves to connected only when:

1. its required operation exists in `core.v1.json` and the generated TypeScript
   client;
2. the canonical route uses that client and contains no fixture/fake transport;
3. focused contract and screen tests cover success plus listed failure states;
4. its `agent-device` checkpoint passes on the candidate-bound
   `zapna_pixel` build; and
5. dependent backend state is visible from the next application in the
   vertical order journey.
