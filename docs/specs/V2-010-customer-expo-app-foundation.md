spec_id: V2-010
title: Customer Expo App Foundation And Commerce Journey
contract_status: rewritten_for_single_supermarket_phase1
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: BLOCKED_PENDING_IMPLEMENTATION_VERIFICATION_AND_INDEPENDENT_REVIEW
last_rewritten_at: 2026-07-13

# V2-010 Customer Expo App Foundation And Commerce Journey

## Status And Purpose

V2-010 is the customer mobile app contract for `apps/customer-app`.
It is rewritten for the one-supermarket Phase 1 reset while preserving the
long-term customer product vision.

Phase 1 implementation is allowed to target a supervised pilot only after the
backend route contracts, generated clients, auth, domain guard config, release
channels, and verification commands are present. This spec is not a production
readiness approval.

The purpose of the app is to make one real supermarket usable online: customers
open the store, browse published catalog and stock, build a cart, place an
order, use the backend-selected payment mode, and track the order through
fulfillment.

## Current Tooling Evidence

Official documentation checked on 2026-07-04:

- Expo Router: https://docs.expo.dev/router/introduction/
- Expo SQLite: https://docs.expo.dev/versions/latest/sdk/sqlite/
- TanStack Query mutations: https://tanstack.com/query/v5/docs/framework/react/guides/mutations
- TanStack Query React Native guidance: https://tanstack.com/query/v5/docs/framework/react/react-native

Tool decisions for this spec:

- Use Expo Router typed routes as the app route inventory mechanism.
- Use TanStack Query for server state, explicit stale states, invalidation,
  foreground refresh, reconnect refresh, and generated-client mutation wrappers.
- Use SQLite only for non-secret stale display cache, approved cart queue
  metadata, idempotency metadata, and support-safe diagnostics.
- Use SecureStore only for approved opaque secrets and small auth/session
  references.

## Long-Term Product Contract Preserved

The long-term customer app remains a rich, low-friction quick-commerce grocery
experience. Swiggy Instamart may be used as behavioral research, but Zapna must
not copy Swiggy trademarks, proprietary source code, assets, product copy, or a
pixel-identical trade dress. Zapna owns its product identity and final design.

Long-term V2-010 includes:

- Store discovery, QR/deep-link entry, explicit store selection, and future
  multi-outlet behavior when the backend supports it.
- Rich catalog browse with categories, search, product detail, variants,
  galleries, pack-size clarity, stock visibility, verified ratings, related
  products, recommendations, personalization, and merchandising surfaces.
- Cart, checkout, serviceability, delivery or pickup choice, backend-owned
  pricing, backend-owned payment state, and backend-owned order state.
- Order tracking, notifications, support, invoice/refund surfaces, privacy
  surfaces, consent handling, release/update policy, app-store readiness, and
  support-safe diagnostics.
- Additive rich-commerce contracts cover promotions/coupons, returns/refunds,
  receipts/invoices, substitutions, scheduled windows, live rider tracking,
  recurring grocery intents, and an optional Support Zapna membership. They are
  not initial launch blockers until explicitly promoted into a release slice.

The customer app never becomes source of truth for catalog, stock, price,
serviceability, cart totals, payment, order state, fulfillment state, delivery
state, support decisions, audit, privacy decisions, or POS behavior.

## Phase 1 Pilot Slice

Phase 1 is a direct storefront for one named supermarket and one outlet modeled
explicitly by the backend.

Phase 1 includes:

- App bootstrap, version-policy check, auth/session guard, backend guard status,
  and maintenance/force-upgrade states.
- Minimal customer profile, saved-address CRUD, selected-address context, and
  simple V2-014 serviceability through V2-067.
- Direct supermarket entry from an app launch link, QR/deep link, or known store
  route. Multi-store marketplace discovery is out of Phase 1.
- Published category list, product list, search or browse, product detail, MRP,
  selling price, pack size, and stock availability read from Zapna published
  records.
- Server-owned cart reads and mutations using generated V2-050 clients.
- Checkout review using backend-calculated totals, stock validation,
  serviceability result, address or pickup mode, and backend-selected payment
  mode.
- Atomic V2-068 order-bound stock commitment; there is no client or search-owned
  stock reservation.
- Order creation using frozen order item, price, quantity, stock, customer,
  address/pickup, and payment snapshots.
- Payment status display for manual/cash mode or Razorpay prepaid mode as
  returned by the backend. The app does not verify payment locally.
- Order status timeline through ready for picking, picking, packed, out for
  delivery, delivered, cancelled, unable to fulfill, or delivery failed.
- Customer-owned order history, eligible cancellation, and reorder into a
  current reconciled cart.
- Support-safe diagnostics for failed app states.

Phase 1 excludes:

- Marketplace discovery, multi-store preference automation, broad
  personalization, wallet, loyalty, live POS lookup, POS writeback, ONDC, 3PL,
  route optimization, generic BYO ERP behavior, and every rich-commerce contract
  that has not yet passed its own implementation and enablement gates.

## UI-Design Handoff Gate

The recovered customer programme and `UI requirments.txt` are accepted design
and state-coverage inputs. They are not an API source of truth and do not prove
that an endpoint exists. Final visual acceptance still requires the user's
current Zapna design handoff and regression evidence.

Implementation may create route shells, state contracts, test fixtures, and
data-bound prototype surfaces. Final screens must wait for the user-provided UI
design handoff before visual acceptance or app-store screenshots are claimed.

## Route Inventory Only

The route names below are inventory and contract anchors, not final UI.

| Route key | Intended route | Phase 1 purpose | Required server facts |
|---|---|---|---|
| `bootstrap` | `/(app)/bootstrap` | Version policy, domain status, auth/session, selected store bootstrap | app version decision, customer/order guard state, session summary, store/outlet summary |
| `login` | `/(auth)/login` | Customer auth entry through V2-026 | auth challenge state, session result |
| `storefront` | `/(store)/[storeId]` | Direct one-store landing after bootstrap | store/outlet status, serviceability summary, catalog freshness |
| `addresses` | `/(account)/addresses` | Create, edit, archive and select owned addresses | V2-067 address/context versions and V2-014 decision |
| `categories` | `/(store)/[storeId]/categories` | Browse published categories | category list and visibility status |
| `search` | `/(store)/[storeId]/search` | Search or browse published listings | query result, hidden/out-of-stock markers, freshness |
| `product` | `/(store)/[storeId]/product/[listingId]` | Product detail and add/update cart intent | listing, price, MRP, pack, stock, addable state |
| `cart` | `/(cart)` | Server cart and line conflict review | cart snapshot, totals preview, line eligibility |
| `checkout` | `/(checkout)/review` | Checkout review before order creation | serviceability, backend totals, payment mode, blocking reasons |
| `payment` | `/(checkout)/payment` | Razorpay or manual payment status display when enabled | payment attempt state, redirect/handoff data if backend allows it |
| `order` | `/(orders)/[orderId]` | Order status and recovery actions | order snapshot, fulfillment state, eligible customer actions |
| `orders` | `/(orders)` | Customer-owned history and reorder entry | V2-003 paginated summaries and V2-068 reconciliation result |
| `support` | `/(support)/[orderId]` | Support-safe route for Phase 1 order issues | case eligibility, diagnostic id, allowed support actions |
| `settings` | `/(account)/settings` | Session, version, privacy links, diagnostic state | account/session summary, allowed actions |
| `blocked` | `/(system)/blocked` | Maintenance, force upgrade, disabled feature, unsupported route | stable reason code and allowed next action |

Unsupported or old routes must resolve to a safe blocked state or V2-050
force-upgrade behavior without leaking resource existence.

## Backend Contract Ownership Matrix

| Customer surface | Owning spec | Authority boundary |
|---|---|---|
| Bootstrap transport/handler | V2-010/V2-050 | Existing `/v1/mobile/customer/bootstrap`; domain blocks retain their own authority. |
| Profile, addresses, selected context bootstrap block | V2-067 | V2-026 still owns identity/session; V2-014 owns serviceability. |
| Catalog/listing/stock | V2-024 | Only published canonical facts are sellable. |
| Search/suggestions/facets | V2-018 | Search is a hint and never checkout authority. |
| Variant grouping, galleries, ratings, related products | V2-069 | Presentation references V2-024 listings; it never owns price/stock. |
| Cart, quote, delivery threshold, stock commitment | V2-068 | Backend paise totals and atomic order commitment. |
| Order/history/cancel/reorder | V2-003 | Canonical order state and legal actions. |
| Payment | V2-012 Razorpay | Backend verified payment facts only. |
| Location candidates and confirmed pin | V2-070 | Provider candidates are suggestions; V2-067 stores confirmation. |
| Scheduled window/capacity | V2-071 | Slot capacity/hold only; V2-028 still owns delivery tasks. |
| Live rider map | V2-072 | Customer-safe fresh point only; V2-028 owns delivery state. |
| Promotions/coupons | V2-039 | Deterministic pricing result consumed by V2-068. |
| Returns/refunds/invoices/substitutions | V2-038/V2-040/V2-059 | Separate recovery, document and consent authorities. |
| Grocery recurrence/support membership | V2-045/V2-073 | Intents/membership are not orders or payment authority. |

## Server Authority And Generated Client Rule

All API calls must use V2-050 generated TypeScript clients produced from the
Go-emitted OpenAPI contract. Component-level raw HTTP, invented response shapes,
or hand-written route clients are forbidden.

Server authority:

- Catalog, stock, prices, MRP, pack/unit facts, listing visibility, and search
  results are backend-owned.
- Customer profile/address context is V2-067-owned. Cart totals, stock caps,
  checkout totals and commitments are V2-068-owned. Payment mode, Razorpay references,
  manual payment state, order creation, order state, fulfillment release,
  cancellation, support decisions, and audit are backend-owned.
- The app may request idempotent cart mutations and order actions, but only the
  backend response changes canonical state.
- Push notifications, deep links, and stale cache are invalidation hints only.

Every mutating request must include the generated-client contract's auth headers,
idempotency key, request id/correlation id where required, expected version where
required, and app/runtime/client version metadata.

## Local State, Offline, And Conflict Rules

TanStack Query owns server-state caching and invalidation. SQLite may store
non-secret stale display payloads and approved queue metadata, but cached data is
never checkout authority.

Queueable Phase 1 mutations are limited to backend-approved cart changes. The
cart route must show a conflict or needs-review state when queued mutations
conflict with current backend stock, price, listing visibility, or serviceability.

Checkout and payment remain blocked while:

- the app is offline,
- a cart mutation is queued or replaying,
- the backend returns a cart conflict,
- the generated client is unsupported,
- the backend checkout/order guard disables the action,
- serviceability is denied,
- payment verification is pending or failed.

The app never creates a local order, local payment success, local delivery
status, or local refund state.

## Phase 1 Data Contracts

The generated API contract must expose typed responses for:

- customer bootstrap/version-policy result,
- customer profile, address list/mutation, selected context and serviceability result,
- store/outlet summary,
- published category list,
- published listing search/list result,
- product detail,
- cart snapshot,
- cart mutation result,
- checkout preview,
- eligible payment modes and stock-conflict/reconciliation result,
- order creation result,
- payment attempt status,
- order status/timeline,
- paginated order history, cancellation disposition and reorder reconciliation,
- support-safe diagnostic result.

Required stable state codes:

- `loading`
- `ready`
- `empty`
- `stale`
- `offline`
- `conflict`
- `disabled`
- `denied`
- `maintenance`
- `force_upgrade`
- `error_recoverable`
- `error_support_required`

## Roles And Capabilities

| Actor | Phase 1 allowed actions | Forbidden actions |
|---|---|---|
| Anonymous visitor | Bootstrap, login, version-policy, maintenance/force-upgrade, non-sensitive direct-store shell if backend allows | View customer cart/order/address/payment/support data |
| Authenticated customer | View own store/catalog/cart/order data, request approved cart/order mutations, view backend payment status, request support action | Access another customer/order, compute checkout total locally, force order/payment/delivery state, override stock/price |
| Support actor | Uses separate support/operator tooling, not the customer app | Browse customer app secrets, raw tokens, raw phone/address outside case scope, payment provider data |
| Release owner | Controls EAS channels, rollout, rollback, force-upgrade policy through V2-050 | Public rollout without evidence |

## Customer App Guards

The customer app reads domain-owned guard state from backend bootstrap and
route responses. These controls default closed until the owning domain has
implementation evidence, old-client behavior, audit, and rollback path:

- `customer_app.enabled`
- `customer_app.direct_storefront.enabled`
- `customer_app.catalog_browse.enabled`
- `customer_app.cart.enabled`
- `customer_app.checkout.enabled`
- `customer_app.razorpay_handoff.enabled`
- `customer_app.manual_payment.enabled`
- `customer_app.order_status.enabled`
- `customer_app.support_entry.enabled`
- `customer_app.addresses.enabled`
- `customer_app.order_history.enabled`
- `customer_app.rich_storefront.enabled`
- `customer_app.scheduled_delivery.enabled`
- `customer_app.live_tracking.enabled`
- `customer_app.promotions.enabled`
- `customer_app.returns.enabled`
- `customer_app.subscriptions.enabled`
- `customer_app.support_zapna.enabled`

Disabling a guard must stop new unsafe actions without hiding existing orders,
audit trails, support visibility, or recovery routes.

## Rich-Commerce Follow-On Contracts

Accepted as additive contracts, but not initial one-store launch blockers:

- Multi-store marketplace discovery and automatic store preference changes.
- V2-069 rich PDP, variants, galleries, verified ratings and related products.
- V2-070 location search/map pin, V2-071 scheduled capacity, and V2-072
  customer-safe live rider tracking.
- V2-039 promotions/coupons, V2-038 returns/refunds, V2-040 receipts/invoices,
  V2-059 customer-approved substitutions, V2-045 recurring grocery intents,
  and V2-073 Support Zapna membership/contributions.
- Rich personalization, ads/merchandising, loyalty, wallet, and surge/dynamic pricing.
- Full marketing consent center, data export, account deletion, phone change,
  advanced support/chat, and features without accepted owners.
- Offline checkout, offline payment, local stock reservation, and deferred
  external retail-system authority/write paths governed by V2-032.
- App-store public rollout and production growth loops.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Customer app sees stale stock | Route may render stale markers, but add-to-cart and checkout refetch. Backend caps/rejects the line from current published stock. |
| Published stock says four units and customer requests five | Backend returns cap/reject result; app displays the returned cart conflict and cannot create an order for five. |
| Customer orders while a new stock import is under review | Checkout uses the currently published Zapna catalog and stock only. Pending import rows are invisible to the app. |
| Old app version hits unsupported route | V2-050 version-policy or route guard returns force-upgrade/unsupported route; app routes to blocked state without mutation. |
| Offline cart mutation conflicts with backend state | Queue replays through generated client; backend conflict wins; checkout remains blocked until customer reviews returned state. |
| Razorpay callback is delayed or duplicated | App displays backend payment attempt state only. Fulfillment release waits for backend verified paid state or manual payment-skipped state. |
| Manual/cash payment mode is selected | App shows backend manual payment state and order eligibility returned by backend; it does not collect or reconcile cash. |
| Search returns hidden or out-of-stock listing | Search result is not checkout authority. Product/cart/checkout refetch against published listing/stock state before mutation succeeds. |
| Customer, picker, and rider disagree about order state | Order route refetches backend canonical order state. App-local state and notification hints lose. |
| Operator pauses new ordering during incident | New checkout/order creation is disabled by order/checkout guards; existing orders remain visible with support-safe recovery states. |
| Forbidden actor attempts another customer's order | Generated client receives V2-026/V2-004 denial; app shows denied/support-safe state and emits no sensitive details. |
| Phase 2 POS writeback fails after a Zapna order succeeds | Customer app continues to show Zapna order state. POS writeback is not a Phase 1 app dependency. |

## Verification Evidence Required

Every implementation claim must record exact commands, exit codes, pass/fail
summary, and artifacts.

Required evidence:

- `git status --short` before and after edits or implementation work.
- Generated-client contract report proving no raw HTTP and no invented API shape.
- Route inventory test covering every route key and stable state code above.
- Cart/offline queue test covering replay, conflict, stale stock, and checkout
  blocking.
- Search/product/cart/order tests proving backend-published data is authority.
- Profile/address ownership and snapshot tests; cart/order concurrency tests;
  safe fallback tests for every disabled rich-commerce module.
- Payment tests for manual mode and Razorpay pending/verified/failed states when
  enabled.
- Version-policy/force-upgrade tests for unsupported generated client and old
  runtime.
- Domain-guard tests proving disabled guards stop new unsafe actions while
  preserving existing order visibility.
- Privacy/storage tests proving SecureStore and SQLite allowlists/denylists.
- EAS development/preview smoke evidence before any closed pilot distribution.

## Definition Of Done

V2-010 is done for the Phase 1 spec rewrite when:

- Long-term customer product vision remains intact.
- Phase 1 direct one-supermarket storefront, cart, checkout/order creation, and
  order status contracts are explicit.
- UI finalization is gated on user design handoff.
- Each design surface maps to exactly one backend owner or an explicit safe
  disabled/fallback state; the UI inventory is not treated as an endpoint list.
- Server authority and V2-050 generated clients are mandatory.
- Rich-commerce contracts are additive and independently gated rather than
  silently becoming launch blockers.
- Thought experiments above have one clear answer.
- Fresh verification evidence is recorded.
- An independent reviewer returns `APPROVE_PRODUCTION_READY` for the declared
  implementation scope before merge or production enablement.

## Foundation Usage Evidence

- Owning product/spec slice: V2-010 customer app.
- Foundation owner for API/runtime/RLS/idempotency: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients/mobile compatibility: V2-050.
- Foundation owner for repo/release evidence: V2-001.
- Forbidden or deferred specs considered: V2-048, PhonePe, live POS/ERP,
  platform admin, route optimization, 3PL, copied third-party assets/trade dress.
- New foundation introduced: No.
