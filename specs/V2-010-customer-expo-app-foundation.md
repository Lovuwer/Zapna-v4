spec_id: V2-010
title: V2-010 Resolved Spec: Customer Expo App Foundation
contract_status: Blocked Pending Decisions
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-010-customer-expo-app-foundation.md
worker_source: blocked_unblock_work/V2-010
generated_at: 2026-06-13
repair_updated_at: 2026-06-15

# V2-010 Resolved Spec: Customer Expo App Foundation

## Status

| Status | Value |
|---|---|
| Implementation status | Blocked pending the `BLOCKED DECISION` gates in this spec and shared readiness contract approval |
| Production rollout status | Blocked |
| Public app-store rollout | Not allowed |
| Live paid checkout | Not allowed |
| External engineering start | Blocked by the shared rewrite contract final no-go |

V2-010 defines the customer Expo app foundation for Android and iOS, but it must not be represented as production-ready while the blocked decisions below remain unresolved. Internal implementation planning may use this repaired contract as the target shape only after the named gate owners close the blocked decisions and the shared release-sequencing gate allows V2-010 work.

## Product Scope

Implement `apps/customer-app` as a single Expo Router TypeScript app for Android and iOS using:

- Expo, React Native, and TypeScript.
- Expo Router with typed routes.
- Generated TypeScript Storefront API clients from an approved OpenAPI 3.1 source.
- TanStack Query for server state, cache invalidation, retries, stale markers, and mutation boundaries.
- SecureStore for small secrets only.
- SQLite for non-secret cache, queue, idempotency metadata, stale display payloads, local diagnostics metadata, and approved non-secret `expo-sqlite/kv-store` key-value persistence.
- Expo Notifications behind the V2-011 notification boundary.
- EAS Build, EAS Update, and EAS Submit configuration with `development`, `preview`, and `production` profiles.

## OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | Customer Expo app foundation for discovery, QR suggestion review, explicit store selection, catalog browse, disabled checkout/payment states, local cache/queue, deep links, and release evidence. V2-010 is app-first for authenticated customer UX; web fallback is limited to V2-064 public landing/app-store redirect and must not become route, API, or state authority. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports and addendum: Expo, React Navigation, TanStack Query, FlashList, React Native Reanimated, React Native Gesture Handler, Bottom Sheet, gluestack-ui, Tamagui, React Native Paper, Enatega, and react-native-razorpay. |
| Candidates | Use Expo/Expo Router, React Navigation through Expo Router, TanStack Query, FlashList, Reanimated, Gesture Handler, and Bottom Sheet. Adapt one approved RN UI primitive layer after review. Treat Enatega as reference-only. Defer react-native-razorpay until V2-012 Razorpay and Expo/New Architecture gates approve a mobile bridge. |
| Fork/adapt/build decision | Build the Zapna app internally on Expo. Use selected dependencies behind app-owned wrappers. Do not fork a commerce app backend/runtime. Keep payment handoff disabled until the V2-012 Razorpay contract authorizes test or production behavior. |
| Reason for rejecting candidates | Full commerce app forks do not fit Zapna tenant/RLS/BYO/import/quick-commerce authority. UI libraries cannot own validation, checkout, preference mutation, or payment authority. Native payment bridges cannot introduce client secrets, live money movement, or provider authority. |
| License/legal/security approval | Mobile/release owner, security, privacy, and legal approval required before new native-capable dependencies, copied UI code, or payment bridge adoption. |
| Provenance/dependency/SBOM scan requirements | Lockfile review, Expo Doctor or approved compatibility check, SBOM, vulnerability scan, license-policy result, and EAS development/preview evidence are required before release evidence. |
| Abstraction boundary/wrapper requirement | All backend access goes through generated Storefront TypeScript clients and V2-010 TanStack Query wrappers. Component-level raw HTTP, invented API shapes, local preference authority, local checkout authority, provider SDK authority, and direct QR campaign mutation are forbidden. |
| Rollback/replace plan | Disable route/action flags, revert to safe disabled states, clear approved local caches/queues, roll back EAS Update where compatible, or ship prior native build through approved release controls. |
| Test fixture/adaptation plan | Expo route matrix, generated-client contract tests, raw transport lint, storage boundary tests, QR suggestion explicit-choice tests, deep-link tests, EAS preview smoke, accessibility/visual tests, and no-provider-handoff payment disabled tests. |
| Owner approval evidence | API/platform owner for generated clients, mobile/release owner for Expo/native modules, V2-064 owner for QR suggestion APIs, store-selection owner for preference mutation, V2-012 owner for Razorpay, security/privacy/legal for data handling. |

## Customer App Dependency Hardening

V2-010 inherits the shared Expo SDK and native-module baseline: use Expo SDK 56, or a later stable SDK only after release-owner approval; React Native and React versions must come from that SDK's supported dependency set. The New Architecture is required. Do not add `newArchEnabled: false`, legacy-architecture workarounds, or native modules that are unmaintained, incompatible with New Architecture, or outside the release owner's approved dependency inventory.

All native-capable dependencies must be installed or version-aligned through Expo tooling (`npx expo install` or the repository's Expo-equivalent wrapper once BD-010-010 closes). Direct package-manager adds for Expo SDK modules or React Native native modules require explicit mobile/release owner approval and a recorded Expo Doctor or compatibility check. Release-readiness testing uses EAS `development` and `preview` builds on the approved device matrix; Expo Go is not acceptable evidence for native-module, permission, update, source-map, or rollback readiness.

Standard customer-app modules:

| Module | Required Use | Storage / Privacy Rule |
|---|---|---|
| `expo-application` | Native app id, app name, native version, build version, and platform diagnostics in bootstrap, support, analytics, and release evidence | Diagnostics only; no direct customer identifiers |
| `expo-updates` | Update id, channel, runtimeVersion, embedded/emergency launch state, rollback correlation, and source-map/symbolication correlation | Emit redacted release/update metadata only |
| `@react-native-community/netinfo` | Reachability and connection-quality signal for offline route states and offline queue replay gating | Never replay queued mutations solely because UI focus changed; replay requires approved queue state and reachable network signal |
| `expo-sqlite/kv-store` | Optional replacement for AsyncStorage-style non-secret key-value persistence | Governed by the SQLite allowlist/denylist; secrets remain SecureStore-only |

Avoid or ban without an accepted follow-up decision:

- Do not use `@react-native-async-storage/async-storage` for queues, caches, idempotency metadata, diagnostics, or auth-adjacent persistence unless mobile, privacy, and release owners explicitly approve a narrow exception.
- Do not use legacy `expo-file-system` APIs outside an approved local file adapter. File persistence is out of scope unless a future spec defines retention, privacy, and upload behavior.
- Do not introduce `react-native-fs`.
- Do not introduce `sentry-expo`; crash reporting and source-map upload must use a current release-owner-approved integration and remain blocked by privacy/release gates until evidence exists.
- Do not introduce `expo-background-fetch`; V2-010 queue replay is foreground/reachability-gated unless a future accepted spec approves background work.
- Do not introduce `expo-barcode-scanner` or camera/barcode dependencies for the QR/deep-link surface unless a future accepted spec reopens scanner behavior.
- Do not disable New Architecture or add `newArchEnabled: false`.

## Product Non-Goals And Hard Blocks

- Public App Store or Google Play production rollout.
- Broad pilot distribution beyond explicitly approved internal or closed testing cohorts.
- Live paid checkout, live payment-provider handoff, COD, or offline checkout/payment.
- Self-serve returns, RTO, or refund claims.
- Self-serve data export download.
- Production phone change unless V2-026 and the owning privacy/erasure specs authorize it.
- Production account deletion unless V2-026 and the owning privacy/erasure specs authorize it.
- Automatic multi-outlet routing beyond explicit user-confirmed store selection.
- Any deep link, notification, campaign, or local cache behavior that silently changes preferred store, address, consent, checkout, payment, order, privacy, or notification state.
- AI, RAG, or LLM-assisted behavior. V2-010 has no AI feature surface.

## Roles And Permissions

| Role | Scope | Allowed Actions | Forbidden Actions |
|---|---|---|---|
| Anonymous app visitor | Pre-auth app bootstrap, consent explainer, login, force-upgrade, maintenance, app-integrity error | View non-sensitive shell states, start login, open app-store redirect if allowed | View customer, order, support, cart, address, invoice, notification, privacy, or device data |
| Authenticated customer | Own tenant/outlet/customer scope only | Navigate protected routes, refetch own server state, create approved client mutations through generated clients, manage allowed settings | Access another customer, tenant, outlet, order, ticket, invoice, or device; bypass server authorization; complete locally computed checkout |
| Internal or closed-testing participant | Approved distribution cohort only | Install and test development or preview builds, submit feedback with diagnostic IDs | Share build outside cohort, enable production-sensitive flags, or bypass rollout gates |
| Support operator | Case-scoped support/admin tooling outside the customer app | Use masked diagnostic IDs and redacted logs to troubleshoot customer app failures | Access raw tokens, raw phone numbers, precise addresses, payment data, support message bodies, raw push tokens, or unmasked analytics |
| Release owner | EAS channels, native build rollout, source maps, release manifest, rollback | Approve internal/closed testing releases, perform update rollback, pause rollout | Public production submission without OQ-010 and remaining gate closure |
| API/platform owner | Storefront OpenAPI, generated clients, auth headers, error model, fixtures | Publish pinned client package and compatibility fixtures | Allow raw component-level HTTP, unversioned schemas, or undocumented error behavior |
| Privacy/security owner | Privacy inventory, consent, retention, deletion, redaction, data-safety labels | Approve local data inventory, logging redaction, store disclosure metadata | Permit unapproved retention, support access, or analytics payloads containing direct identifiers |

All protected customer actions require V2-026-compatible authentication. High-risk actions such as phone change, account deletion, data export, payment handoff, and device/session changes must fail closed unless the owning identity/privacy spec supplies target-bound step-up behavior and audit proof.

## Source Of Truth

| Domain | Source Of Truth | Local App Handling | Forbidden Local Behavior |
|---|---|---|---|
| Identity, session, refresh token, device binding, OTP, step-up | V2-026-compatible server contracts | SecureStore stores only approved opaque secrets; app refetches session state after resume and protected deep links | Local role inference, local step-up success, token decoding for authority, or persistence outside SecureStore |
| Tenant/outlet eligibility and store selection | Server eligibility and preference APIs | SQLite or `expo-sqlite/kv-store` may cache only non-secret selected store reference and stale display data | Silent preference mutation, bypassing serviceability, or automatic multi-outlet routing |
| Catalog, search, category, PDP, inventory | Canonical server catalog/inventory APIs | SQLite or `expo-sqlite/kv-store` stale cache may render marked stale UI and must refetch on route entry/resume | Local stock truth, local serviceability truth, or exposing data outside auth scope |
| Cart, price, tax, promotion, checkout intent | Server cart and checkout snapshot APIs | Queue only explicitly approved non-payment cart operations; block checkout while queue is pending | Local final payable amount, tax, discount, delivery fee, payment success, or inventory reservation |
| Payment state | Payment/order server APIs owned outside V2-010 | Render disabled or server-returned payment states only | Live payment handoff, local capture, COD, or offline payment |
| Order, invoice, refund, support | Server order, invoice, refund, and support APIs | Render own authorized records after server fetch; use redacted diagnostic IDs for support | Local order-state transitions, raw invoice URL persistence, or unsupported refund/RTO flows |
| Notifications | V2-011 notification lifecycle and preference contract | Treat payloads as navigation or invalidation hints; refetch protected data | Mutating state from payload, trusting old payloads, or showing unauthorized details |
| Consent, privacy, account deletion, data export | Server privacy/erasure contracts | Show gated disabled states until owning specs authorize production flows | Local deletion/export fulfillment or unapproved retention |
| Analytics and operational metrics | Approved analytics/observability backends | Emit consent-gated, redacted events using the taxonomy below plus `expo-application` and `expo-updates` release metadata | Direct identifiers, precise address, raw phone, tokens, payment data, support bodies, or raw push tokens |

## State-Changing Feature Contract

Every state-changing surface must fail closed unless the owning API contract defines the source of truth, read path, write path, audit trail, rollback/recovery, support visibility, monitoring, and tests.

| Surface | Source Of Truth | Read Path | Write Path | Audit Log | Rollback / Recovery | Support/Admin Visibility | Monitoring | Required Tests |
|---|---|---|---|---|---|---|---|---|
| Login/session/device binding | V2-026 | Generated auth/session client | V2-026 auth/session/device APIs only | Server auth/device audit plus redacted `customer_login_result` | Clear SecureStore and protected caches; route to login | Diagnostic ID, auth error code, release id; no raw tokens | Auth failure rate, token refresh failure | Auth guard, token revocation, device binding, logout purge |
| Store selection/switch | Store eligibility/preference owner | Eligibility and current-store API | Approved confirmation mutation only after explicit user confirmation | Server preference audit plus `customer_store_selection_result` | Undo/recovery only if server contract supplies it; otherwise disabled | Candidate/current store hashes, error code, diagnostic ID | Store selection failure rate | Confirmation, skip, choose another, suspended-store, undo if approved |
| Cart queue operations | Cart/checkout owner | Cart API and local queue status | Approved idempotent mutation replay only | Server cart audit plus queue diagnostic event | Conflict to `needs_user_review`; local queue cancel only if allowed | Queue state, operation type, retry count, error code | Queue backlog, conflict rate | Queue state machine, idempotency, conflict, checkout block |
| Checkout review | Checkout/pricing owner | Server checkout preview/intent | No local payment; server confirm only if upstream allows | Server checkout audit plus `customer_checkout_review_viewed` | Refetch server cart/checkout; block on queue/conflict | Diagnostic ID and normalized error only | Checkout disabled/viewed funnel | Server totals only, pending queue block, offline denial |
| Payment route | Payment owner | Server payment state | Disabled until payment handoff gate approves write path | Server payment audit required before any enablement | Disable flag and route to safe state | Disabled reason only; no payment details | Payment disabled events | Disabled-by-default, no provider handoff |
| Notification settings/token | V2-011 | Notification preference and inbox APIs | V2-011-compatible preference/token APIs only | Server notification audit plus permission/token events | Disable notification flag; ignore old payloads | Token status reference, payload schema version; no raw token | Permission result, registration failure | Permission timing, token redaction, old payload, disabled flag |
| Support ticket creation | Support owner | Support ticket API | Support create/update APIs only; no unsupported refund/RTO | Server support audit with case id | Show support fallback; preserve diagnostic ID | Case-scoped lookup with masked fields | Support route errors, ticket creation failure | Case scope, denial, offline, redaction |
| Privacy/account actions | Privacy/erasure owner + V2-026 | Privacy status/actions API | Disabled until privacy/erasure owner approves write path and step-up | Server privacy audit plus route-open events | Support fallback; no local deletion/export fulfillment | Masked status and reason code only | Privacy action disabled/opened | Step-up required, disabled actions, retention purge |
| Feature-flagged route enablement | V2-048 + release owner | Feature flag evaluation API/cache | Flag admin outside V2-010 only | V2-048 flag audit plus route-disabled events | Stale/unknown flag disables surface | Flag key, snapshot hash, route key | Route disabled rate, stale flag rate | TTL, stale cache, unknown flag, old client |

## Environment Behavior Matrix

| Surface | Development | Preview / Closed Test | Production Profile Before Gate Closure | Public Production |
|---|---|---|---|---|
| App bootstrap, routing, auth shell | Enabled against approved mock/staging contracts | Enabled for approved cohort only | Build profile may exist; rollout blocked | Blocked |
| Store selection | Mock/staging or approved server contract only | Enabled only with explicit user confirmation and server eligibility refetch | Disabled unless flag and upstream contract are approved | Blocked until gates close |
| Catalog/search/PDP/cart display | Mock/staging or approved server contract | Enabled with stale markers and auth scope | Disabled or read-only if API/client contract not pinned | Blocked until gates close |
| Checkout address/delivery/review | Mock/staging only unless upstream checkout contract approved | Enabled for non-payment review only; queue must be empty | Disabled by default | Blocked until gates close |
| Payment/payment processing | Stub or disabled screen only | Disabled screen only unless payment owner explicitly authorizes non-live test rails | Disabled by default | Blocked |
| Orders/invoices/support | Mock/staging or approved server contract | Enabled for own test data only | Disabled or read-only if support/privacy gates unresolved | Blocked until gates close |
| Notifications | Local permission and token-registration test only | V2-011-compatible payloads only | Disabled by default until V2-011 gate closes | Blocked until gates close |
| Privacy/account delete/phone change/data export | Disabled or mocked owner-approved states | Disabled unless owning specs authorize test behavior | Disabled by default | Blocked until gates close |

## Canonical Route Contract

Required UI state codes:

- `L`: loading.
- `E`: empty.
- `ERR`: recoverable error.
- `OFF`: offline.
- `STALE`: stale cache with visible marker.
- `DENY`: permission denied or unauthenticated.
- `DISABLED`: feature-flag or upstream-gate disabled.
- `HIDDEN`: hidden only when the owning upstream spec says the surface is out of scope.
- `MAINT`: maintenance.
- `UPGRADE`: force upgrade.

Every route must be implemented, visibly disabled by an accepted feature flag, or hidden only when the owning upstream spec says the surface is out of scope. Unknown feature flags, stale feature-flag cache beyond the allowed TTL, unsupported app versions, and unavailable upstream contracts fail closed to `DISABLED`, `MAINT`, or `UPGRADE` as applicable.

| Route | Typed Params | Owner / Upstream Contract | Feature Flag | Auth / Permission Rule | Deep-Link Mapping | Required States |
|---|---|---|---|---|---|---|
| `/bootstrap` | none | V2-010 + V2-050 | `customer_app.enabled` | Anonymous allowed; sends version-policy metadata | `zapna://bootstrap` | L, ERR, OFF, MAINT, UPGRADE |
| `/consent` | `returnTo?: RouteKey` | Privacy owner + V2-010 shell | `customer_app.account_privacy.enabled` | Anonymous view allowed; mutation requires auth if server requires it | `zapna://consent` | L, ERR, OFF, DISABLED |
| `/auth/login` | `returnTo?: RouteKey` | V2-026 | `customer_app.enabled` | Anonymous allowed; protected return target refetched after auth | `zapna://login` | L, ERR, OFF, DISABLED |
| `/app-integrity-error` | `reasonCode: string` | V2-026 + release owner | `customer_app.enabled` | Anonymous allowed; no sensitive data | none | ERR, DISABLED |
| `/force-upgrade` | `minVersion: string`, `platform: ios|android` | V2-050 | `customer_app.enabled` | Anonymous allowed; no bypass | `zapna://force-upgrade` | UPGRADE |
| `/maintenance` | `scope?: string` | V2-050 / release owner | `customer_app.enabled` | Anonymous allowed; no protected data | `zapna://maintenance` | MAINT |
| `/store-suggestion/[suggestionId]` | `suggestionId: string` | V2-064 QR suggestion contract plus store eligibility/preference owner | `customer_app.enabled` plus V2-064 QR flags | Auth required before protected suggestion state; explicit confirm, skip, choose-another, or undo only | `zapna://store-suggestion/:suggestionId` | L, E, ERR, OFF, DENY, DISABLED |
| `/store/select` | `candidateStoreId?: string` | Store eligibility/preference owner; CPR-002/CPR-003 | `customer_app.enabled` | Auth required for persistence; anonymous may view non-sensitive prompt only if allowed | `zapna://store/select` | L, E, ERR, OFF, DENY, DISABLED |
| `/store/switch-review` | `fromStoreId: string`, `toStoreId: string` | Store eligibility/preference owner | `customer_app.enabled` | Auth required; explicit confirmation required; serviceability refetch required | `zapna://store/switch-review` | L, ERR, OFF, DENY, DISABLED |
| `/(tabs)/home` | none | V2-010 shell + storefront APIs | `customer_app.enabled` | Auth required unless upstream allows guest read | `zapna://home` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/(tabs)/categories` | none | Catalog owner | `customer_app.enabled` | Auth required unless upstream allows guest read | `zapna://categories` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/(tabs)/cart` | none | Cart/checkout owner | `customer_app.checkout.enabled` | Auth required; checkout blocked while queue pending | `zapna://cart` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/(tabs)/account` | none | V2-026 + privacy owner | `customer_app.account_privacy.enabled` | Auth required | `zapna://account` | L, E, ERR, OFF, DENY, DISABLED |
| `/category/[categoryId]` | `categoryId: string` | Catalog owner | `customer_app.enabled` | Auth or approved guest read; object scoped | `zapna://category/:categoryId` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/search` | `q?: string`, `categoryId?: string` | Catalog/search owner | `customer_app.enabled` | Auth or approved guest read; privacy-safe query logging only | `zapna://search` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/product/[productId]` | `productId: string`, `storeId?: string` | Catalog/inventory owner | `customer_app.enabled` | Auth or approved guest read; refetch by object scope | `zapna://product/:productId` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/checkout/address` | `cartId?: string` | Checkout/address owner + privacy owner | `customer_app.checkout.enabled` | Auth required; precise address never persisted in SQLite | `zapna://checkout/address` | L, E, ERR, OFF, DENY, DISABLED |
| `/checkout/delivery` | `cartId?: string`, `addressId?: string` | Checkout/serviceability owner | `customer_app.checkout.enabled` | Auth required; server serviceability refetch required | `zapna://checkout/delivery` | L, E, ERR, OFF, DENY, DISABLED |
| `/checkout/review` | `cartId?: string`, `checkoutIntentId?: string` | Checkout/pricing owner | `customer_app.checkout.enabled` | Auth required; queue must be empty; server totals only | `zapna://checkout/review` | L, E, ERR, OFF, DENY, DISABLED |
| `/checkout/payment` | `checkoutIntentId: string` | Payment owner outside V2-010 | `customer_app.payment_handoff.enabled` | Auth required; disabled until payment gate approved | `zapna://checkout/payment` | L, ERR, OFF, DENY, DISABLED |
| `/checkout/processing` | `paymentAttemptId?: string`, `orderId?: string` | Payment/order owner | `customer_app.payment_handoff.enabled` | Auth required; server state only | `zapna://checkout/processing` | L, ERR, OFF, DENY, DISABLED |
| `/orders` | `status?: string` | Order owner | `customer_app.enabled` | Auth required; own orders only | `zapna://orders` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/orders/[orderId]` | `orderId: string` | Order owner | `customer_app.enabled` | Auth required; object scoped; resource existence not disclosed on deny | `zapna://orders/:orderId` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/orders/[orderId]/invoice` | `orderId: string`, `invoiceId?: string` | Invoice/tax owner | `customer_app.enabled` | Auth required; no raw invoice URL in SQLite | `zapna://orders/:orderId/invoice` | L, E, ERR, OFF, DENY, DISABLED |
| `/orders/[orderId]/support` | `orderId: string` | Support owner | `customer_app.support.enabled` | Auth required; support case scoped | `zapna://orders/:orderId/support` | L, E, ERR, OFF, DENY, DISABLED |
| `/support` | none | Support owner | `customer_app.support.enabled` | Auth required; own cases only | `zapna://support` | L, E, ERR, OFF, DENY, DISABLED |
| `/support/new` | `orderId?: string`, `topic?: string` | Support owner | `customer_app.support.enabled` | Auth required; no unsupported refund/RTO flows | `zapna://support/new` | L, ERR, OFF, DENY, DISABLED |
| `/support/tickets/[ticketId]` | `ticketId: string` | Support owner | `customer_app.support.enabled` | Auth required; case scoped; resource existence not disclosed | `zapna://support/tickets/:ticketId` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/account/profile` | none | V2-026/profile owner | `customer_app.account_privacy.enabled` | Auth required | `zapna://account/profile` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/account/addresses` | none | Address/privacy owner | `customer_app.account_privacy.enabled` | Auth required; precise address not stored in SQLite | `zapna://account/addresses` | L, E, ERR, OFF, DENY, DISABLED |
| `/account/notification-settings` | none | V2-011 | `customer_app.notifications.enabled` | Auth required; preference source of truth is server | `zapna://account/notification-settings` | L, E, ERR, OFF, DENY, DISABLED |
| `/account/privacy` | none | Privacy/erasure owner | `customer_app.account_privacy.enabled` | Auth required; disabled until owning specs approve actions | `zapna://account/privacy` | L, E, ERR, OFF, DENY, DISABLED |
| `/account/phone-change` | none | V2-026 | `customer_app.phone_change.enabled` | Auth + target-bound step-up required; disabled by default | `zapna://account/phone-change` | L, ERR, OFF, DENY, DISABLED |
| `/account/delete` | none | V2-026 + privacy/erasure owner | `customer_app.account_privacy.enabled` | Auth + step-up + erasure contract required; disabled by default | `zapna://account/delete` | L, ERR, OFF, DENY, DISABLED |
| `/account/devices` | none | V2-026 | `customer_app.account_privacy.enabled` | Auth required; device/session changes require server authority | `zapna://account/devices` | L, E, ERR, OFF, DENY, DISABLED |
| `/notifications` | `cursor?: string` | V2-011 | `customer_app.notifications.enabled` | Auth required; payload is hint only | `zapna://notifications` | L, E, ERR, OFF, STALE, DENY, DISABLED |
| `/offline` | none | V2-010 + API owners for queued ops | `customer_app.enabled` | Auth required to inspect own queue; redacted diagnostics only | `zapna://offline` | L, E, ERR, OFF, DENY, DISABLED |

The mobile `/category/[categoryId]` route is an Expo Router screen key, not an API namespace claim. When the generated Storefront API client must resolve an opaque category id, it uses V2-018 `GET /v1/catalog/categories/by-id/{category_id}`; slug-based category reads remain V2-018 `GET /v1/catalog/categories/{slug}`.

## Store Selection And Store Switch Contract

Store selection and store switch are state-changing customer-preference surfaces and must follow CPR-002 and CPR-003:

1. Candidate store is displayed as a pending suggestion, not a persisted preference.
2. The app must show current store, proposed store, serviceability status, and checkout/cart impact before mutation.
3. The user must explicitly choose `Confirm store`, `Choose another`, or `Skip`.
4. Deep links and notifications may prefill `candidateStoreId` only; they must never persist the selection.
5. The app calls the approved server mutation only after authentication, server eligibility refetch, and confirmation.
6. Server response is the source of truth for selected store and any `preferred_store_changed`-equivalent event.
7. Undo/recovery must be supported by the owning server contract or the surface remains disabled.
8. Suspended, unavailable, non-serviceable, or unknown stores fail closed to `DISABLED` or `ERR`.

The exact store eligibility and preference mutation API is a blocked decision for V2-010 until the owning API contract is supplied.

## Generated Client And API Contract

### Client Boundary

- All Storefront API calls must pass through generated TypeScript clients and V2-010-owned TanStack Query wrappers.
- Component-level raw HTTP transport is forbidden.
- The implementation must add a static enforcement gate that fails CI when `fetch`, `XMLHttpRequest`, unwrapped axios clients, or ad hoc HTTP transports are imported inside app components, hooks, routes, or state modules.
- Generated clients must be pinned by OpenAPI source revision, generated package name, generated package version, and fixture bundle version.
- The exact OpenAPI path, package import path, and generated package version are blocked until the API/platform owner supplies them.

### Request Contract

| Field | Requirement |
|---|---|
| Auth headers | Generated client attaches V2-026-compatible bearer/session metadata only through the auth adapter; route code must not read raw tokens |
| Device/version headers | Bootstrap and protected calls include V2-050-required app, native application id, platform, native version, build number, runtimeVersion, update channel, update id when available, API client version, and install id |
| Tenant/outlet/customer scope | Supplied only from authenticated server state or confirmed store-selection response |
| Idempotency | State-changing operations use server-approved idempotency key semantics; local SQLite stores only hashes and metadata |
| Error model | Wrappers normalize generated errors to `AUTH_REQUIRED`, `PERMISSION_DENIED`, `NOT_FOUND_OR_DENIED`, `CONFLICT`, `VALIDATION`, `RATE_LIMITED`, `OFFLINE`, `MAINTENANCE`, `FORCE_UPGRADE`, `UPSTREAM_DISABLED`, and `UNKNOWN` |
| Retries | GET/refetch wrappers may retry safe transient failures with bounded backoff; state-changing mutations retry only when the API declares them idempotent |
| Privacy | Requests, responses, logs, analytics, and support diagnostics must redact tokens, raw phone, precise address, payment details, invoice URLs, support message bodies, provider payloads, and raw push tokens |

### Required API Families

The exact endpoint paths and operation names must be supplied by the blocked API decision. V2-010 implementation cannot proceed past client-wrapper scaffolding until these contracts exist.

| API Family | Producer / Owner | Consumer | Required Schema/Payload | Error Behavior | Privacy Constraints |
|---|---|---|---|---|---|
| Version policy/bootstrap | V2-050/version owner | V2-010 bootstrap wrapper | App/platform/build/runtime/channel/client/install metadata; response: allow, force-upgrade, maintenance, minimum versions | `FORCE_UPGRADE` routes to `/force-upgrade`; `MAINTENANCE` routes to `/maintenance`; unknown response blocks app | Install id may be opaque; no direct identifiers in logs |
| Auth/session/device binding | V2-026 | Auth wrapper and route guards | Login/session refresh/device binding/token revocation schemas | Auth failure clears local session and protected caches; step-up absence disables protected actions | Tokens only in SecureStore; no analytics token payloads |
| Consent/privacy status | Privacy owner | Consent/privacy routes | Consent state, privacy availability, deletion/export availability | Unavailable owner contract disables route actions | Consent events redacted and purpose-limited |
| Store eligibility/selection | Store eligibility owner | Store select/switch wrappers | Candidate store, current store, serviceability, confirmation mutation, undo/recovery metadata | Suspended/unavailable/unknown store disables mutation | No silent preference mutation; no campaign raw identity |
| Catalog/search/PDP | Catalog/inventory owner | Home/category/search/PDP wrappers | Catalog list, category, search, PDP, stock/display availability | Permission or not-found maps to non-disclosing state | Search analytics must be consent-gated and low-cardinality |
| Cart/checkout review | Cart/checkout owner | Cart and checkout wrappers | Cart, cart version, checkout preview, server totals, queue compatibility | Queue conflict requires refetch and user-visible recovery; pending queue blocks checkout | No local final totals or payment data |
| Payment state | Payment owner | Payment routes | Disabled/test-only payment handoff state, processing status | Missing gate disables route | No live capture or payment detail persistence |
| Orders/invoice | Order/invoice owner | Order routes | Order list/detail, invoice availability | `NOT_FOUND_OR_DENIED` must not disclose existence | No raw invoice URL in SQLite or logs |
| Support | Support owner | Support routes | Ticket list/detail/create, diagnostic ID attach | Case denied maps to non-disclosing state | Support body not persisted in SQLite or analytics |
| Notifications | V2-011 | Notifications/settings wrappers | Permission preference, push-token registration, inbox, payload route map | Disabled flag blocks token registration and inbox | Raw push token not persisted outside approved secret reference |

## Local Storage, Migrations, Queue, And Diagnostics

### SecureStore Allowlist

SecureStore is secrets-only. It may contain only:

- Access token.
- Refresh token.
- Device secret.
- Session secret.
- Push-token secret reference.
- Server-issued opaque install or device-binding secret if V2-026 requires it.

SecureStore entries must include key name, owning spec, created timestamp, last-rotated timestamp, and revocation behavior in implementation docs. Logout, token revocation, account deletion eligibility changes, and session invalidation must clear relevant secrets before clearing route state. SecureStore must not be used as a general cache, queue, diagnostic log, feature-flag cache, or large payload store.

### SQLite And Key-Value Allowlist

SQLite and `expo-sqlite/kv-store` may contain only non-secret data:

- Route cache payloads with tenant/outlet/customer scope.
- Stale metadata and fetch timestamps.
- Operation queue rows for explicitly approved operations.
- Idempotency key hashes and request hashes.
- Retry counts, conflict metadata, and last error code.
- Non-secret selected store reference.
- Local UI drafts that cannot authorize server-side effects.
- Redacted diagnostic event IDs and support correlation IDs.
- Small non-secret key-value settings that would otherwise be AsyncStorage-style persistence, such as UI preference flags, cache timestamps, or release diagnostic breadcrumbs.

SQLite and `expo-sqlite/kv-store` must never contain raw tokens, OTP, raw phone, precise address, payment details, invoice URL, support message body, provider payloads, raw push token, secret references unless explicitly approved for SecureStore, or unredacted campaign/customer identifiers.

### SQLite Schema

| Table | Primary Key | Required Columns | Retention / Eviction | Source Of Truth |
|---|---|---|---|---|
| `route_cache` | `cache_key` | `scope_hash`, `route_key`, `payload_json`, `payload_schema_version`, `fetched_at`, `expires_at`, `stale_reason`, `etag_hash` | Evict on logout, tenant/outlet/customer switch, schema migration failure, or max age set by API wrapper | Server |
| `offline_queue` | `queue_id` | `operation_type`, `operation_schema_version`, `scope_hash`, `request_hash`, `idempotency_key_hash`, `status`, `retry_count`, `next_retry_at`, `created_at`, `updated_at`, `last_error_code`, `conflict_payload_hash` | Evict completed rows after successful server confirmation and audit-safe diagnostic retention window; purge on logout unless server requires recovery | Server after replay |
| `selected_store_cache` | `customer_scope_hash` | `store_id`, `source`, `confirmed_at`, `eligibility_version`, `stale_at` | Evict on logout, server denial, store suspension, or customer scope change | Server preference/eligibility |
| `ui_drafts` | `draft_id` | `draft_type`, `scope_hash`, `payload_json`, `created_at`, `updated_at`, `expires_at` | Evict after submission, logout, expiry, or route disabled | Local draft only |
| `diagnostic_log` | `diagnostic_id` | `event_type`, `redacted_payload_json`, `created_at`, `release_id`, `route_key`, `error_code` | Retain only for the approved support window; purge on logout if linked to customer scope | Local diagnostic mirror |
| `migration_meta` | `schema_name` | `version`, `applied_at`, `checksum`, `status` | Retain current and previous migration metadata | Local implementation metadata |

Migrations must be forward-only. A failed migration must block app startup for protected routes, preserve a redacted diagnostic ID, and offer logout/reset local data without affecting server truth. Production migration/backfill behavior remains blocked until release gate owners approve it.

### Offline Queue State Machine

Allowed queue operations are blocked until the API/platform owner provides the operation allowlist. Until then, queue scaffolding may exist but no server mutation may be enqueued.

Required states:

1. `draft_local`: user-entered local draft, no server effect.
2. `queued`: approved operation stored with idempotency hash and scope hash.
3. `waiting_for_network`: offline or server unavailable.
4. `replaying`: one in-flight replay attempt.
5. `conflict`: server rejected due to stale version, eligibility, or validation.
6. `needs_user_review`: conflict or server response requires visible user choice.
7. `succeeded`: server confirmed; local cache invalidated/refetched.
8. `failed_terminal`: non-retryable failure; user-visible recovery path required.
9. `cancelled`: user cancelled local queued operation before replay if server contract allows.

Queue rules:

- Checkout review, checkout payment, payment processing, order actions, account deletion, phone change, data export, notification token registration, support ticket body submission, and store preference mutation must not be queued unless the owning contract explicitly allows it.
- Checkout is blocked while any cart-affecting queue row is `queued`, `waiting_for_network`, `replaying`, `conflict`, or `needs_user_review`.
- Replay may start only when `@react-native-community/netinfo` reports a reachable network and the operation allowlist, auth state, feature flags, and server version policy all permit replay.
- Replays must use bounded exponential backoff with jitter and must stop on auth failure, permission denial, unsupported version, feature disabled, or server conflict.
- Rollback means local queued/draft state is discarded or reconciled; server-confirmed state is never rolled back locally without a server mutation.
- Support diagnostics expose only queue counts, state, route key, error code, release id, and diagnostic id.

## Feature Flags And Fail-Closed Rules

V2-010 consumes V2-048 feature flags and kill switches. Each flag must be registered with a single owner, default, rollout cohort, TTL, old-client behavior, and audit trail before use.

| Flag | Owner | Default | Consumers | Fail-Closed Behavior |
|---|---|---|---|---|
| `customer_app.enabled` | V2-048 + release owner | Off outside internal/staging | Bootstrap and shell routes | Show maintenance/disabled shell; block protected routes |
| `customer_app.checkout.enabled` | Checkout owner + V2-048 | Off | Cart and checkout routes | Disable checkout routes and block payment |
| `customer_app.payment_handoff.enabled` | Payment owner + V2-048 | Off | Payment and processing routes | Show disabled state; no provider SDK handoff |
| `customer_app.support.enabled` | Support owner + V2-048 | Off until support runbook approved | Support routes and order support | Hide or disable support creation; show approved fallback |
| `customer_app.notifications.enabled` | V2-011 + V2-048 | Off until payload contract approved | Notifications, settings, token registration | Do not request token; ignore notification payloads |
| `customer_app.account_privacy.enabled` | Privacy owner + V2-048 | Off until privacy gates approved | Account/privacy routes | Disable actions and show support fallback |
| `customer_app.self_serve_returns.enabled` | Returns owner + V2-048 | Off | Any return/RTO route, currently non-goal | Hidden unless owning spec approves |
| `customer_app.phone_change.enabled` | V2-026 + V2-048 | Off | Phone change route | Disabled without target-bound step-up |
| `customer_app.data_export.enabled` | Privacy/export owner + V2-048 | Off | Privacy route export action | Disabled until export owner approves |
| `customer_app.cod.enabled` | Payment/checkout owner + V2-048 | Off | Checkout payment options | COD unavailable |

Feature flag cache policy:

- Refresh on app bootstrap, foreground resume, login, logout, store switch, and before protected route entry.
- Maximum foreground TTL is 60 seconds for production-sensitive flags and 5 minutes for read-only shell flags.
- Stale, unavailable, unrecognized, or malformed flag responses fail closed.
- Old clients that do not understand a flag must treat the protected surface as disabled.
- Flag evaluations that hide or disable state-changing surfaces must emit redacted analytics and operational events.

## Deep-Link Contract

Deep links are navigation hints only. They must not authorize access, disclose resource existence, mutate state, or bypass feature flags.

| Case | Required Behavior |
|---|---|
| App installed, valid allowed route | Resolve route, apply version policy, auth guard, feature flag, object authorization, and server refetch before rendering protected data |
| App installed, unauthorized route | Route to login or non-disclosing denied state; do not reveal whether resource exists |
| App installed, not found or denied object | Use `NOT_FOUND_OR_DENIED`; no resource-specific wording until server authorizes |
| App installed, expired or malformed parameters | Show safe error state with diagnostic ID; do not call mutation APIs |
| App not installed | Redirect only to approved app-store listing or safe web fallback; do not include sensitive resource identifiers in redirect URL |
| App installed but unsupported version | Route to `/force-upgrade`; do not render target route |
| Maintenance | Route to `/maintenance`; do not render protected target route |

Universal links, app links, URL scheme, app-store listing URLs, and app-not-installed redirect destination are blocked decisions until the release/platform owner supplies the approved platform contract.

### Release-Cut Build-Start Patch - 2026-06-16

QR is an owned customer-app entry path for the first stable build-start slice, but only as a gated navigation and refetch surface. V2-064 owns QR campaign, touch, suggestion, confirmation, skip, choose-another, undo, and QR audit records. V2-010 owns the app-first Expo route/screen for `/store-suggestion/[suggestionId]` and must consume V2-064 generated customer QR APIs. The canonical store-selection owner owns the final selected/preferred-store mutation. The app may open an approved deep link, resolve it to a server-issued `suggestionId`, refetch serviceability, eligibility, current selection, and suggestion state from the server, then present explicit choices to confirm, skip, choose another store, or undo where available. This flow must never silently mutate preferred store, checkout, order, payment, consent, or notification state.

If the app is installed, QR open handling must use the approved universal/app link contract, route through the same deep-link allowlist and auth guards as other customer routes, and show a non-disclosing safe state when the link is expired, malformed, unauthorized, unsupported, or gated off. If the app is not installed, platform fallback may route only to the approved app-store listing or safe web fallback and must not carry sensitive identifiers beyond the approved opaque QR/link token.

BYO-ERP metadata is server-side only. The customer app may display server-returned eligibility and serviceability results, but it must not trust, parse, persist, or locally apply BYO-ERP import ownership, merchant metadata, campaign state, or store preference assertions from QR/deep-link payloads.

## Notification Contract

Notifications are governed by V2-011. V2-010 may scaffold client-side permission, token-registration shell, notification settings route, inbox route, and payload-to-route resolution, but token registration, inbox, settings mutation, and notification deep links remain disabled until the V2-011 payload contract, provider privacy evidence, and mobile push evidence are accepted.

| Requirement | Contract |
|---|---|
| Permission timing | Ask only after a user action or route where notification value is clear; no startup prompt |
| Token handling | Raw push token is sent directly through the generated client to V2-011-compatible API; SQLite stores no raw token; SecureStore may store only a secret reference if approved |
| Payload allowlist | Payload may contain notification id, route key, object id hash or opaque reference, issued timestamp, expiry timestamp, and invalidation keys |
| Payload denylist | No raw phone, precise address, payment data, invoice URL, support body, auth token, or direct customer identifier |
| Mutation rule | Payloads cannot mutate state; they trigger route navigation and server refetch only |
| Privacy/provider gate | V2-011 must supply retention/provider PII approval, DPA/subprocessor and transfer/region evidence, raw payload handling, push-token retention/deletion/export handling, and release-build app-surface evidence before any notification route leaves disabled or stub behavior |
| Old payload behavior | Expired, unknown route, unsupported schema, disabled flag, or old-client-incompatible payload is ignored with redacted diagnostic event |
| Settings source of truth | Server notification preference contract is authoritative; local toggles are pending UI only until server confirms |

## Analytics And Operational Monitoring

### Event Envelope

All analytics and operational events must name producer, consumer, schema, error behavior, owner, and privacy constraints.

| Field | Requirement |
|---|---|
| Producer | V2-010 customer app analytics adapter |
| Consumer | Approved analytics backend and operational monitoring backend |
| Owner | Mobile analytics owner for emission; analytics platform owner for schemas, dashboards, retention, and alerting |
| Required payload | `event_name`, `schema_version`, `occurred_at`, `release_id`, `platform`, `native_application_id`, `native_version`, `native_build_version`, `runtime_version`, `update_channel`, `update_id` when available, `route_key`, `feature_flag_snapshot_hash`, `install_id_hash`, `session_id_hash`, `tenant_scope_hash`, `outlet_scope_hash`, `customer_scope_hash` when authenticated, and event-specific redacted fields |
| Forbidden payload | Raw customer id, raw phone, precise address, tokens, raw push token, payment detail, invoice URL, support body, provider payload, direct campaign identity |
| Consent gating | Product analytics that are not strictly operational must respect consent state; operational safety events may be emitted only with redacted, purpose-limited payloads |
| Error behavior | Analytics send failure must never block customer flows; events are dropped or retried according to retention limits and must not use unbounded local storage |

### Event Taxonomy

| Event | Type | Trigger | Required Event-Specific Fields | Dashboard / Alert Use |
|---|---|---|---|---|
| `customer_app_bootstrap_started` | operational | App launch before version policy | none | Release adoption and startup funnel |
| `customer_app_bootstrap_blocked` | operational | Force-upgrade, maintenance, app-integrity, or disabled shell | `block_reason` | Release health alert |
| `customer_login_started` | product | User starts login | `return_route_key` | Auth funnel |
| `customer_login_result` | product/operational | Login completes or fails | `result`, `error_code` | Auth failure alert |
| `customer_consent_viewed` | product | Consent route viewed | `consent_surface` | Consent funnel |
| `customer_store_selection_started` | product | Store select/switch review starts | `source`, `candidate_store_hash` | Store selection funnel |
| `customer_store_selection_result` | product/operational | Store selection confirm/skip/fail | `result`, `error_code` | Store selection failure alert |
| `customer_route_disabled_viewed` | operational | Route disabled by flag/gate | `route_key`, `flag_key`, `gate_reason` | Gate/flag dashboard |
| `customer_offline_queue_state_changed` | operational | Queue row changes state | `operation_type`, `old_state`, `new_state`, `error_code` | Queue backlog alert |
| `customer_checkout_review_viewed` | product | Checkout review route renders | `cart_version_hash`, `queue_blocked` | Checkout funnel |
| `customer_payment_disabled_viewed` | operational | Payment route disabled | `reason` | Production gate audit |
| `customer_order_tracking_viewed` | product | Order detail renders | `order_state` | Order support funnel |
| `customer_support_route_opened` | product/operational | Support route opened | `support_surface`, `diagnostic_id` | Support load dashboard |
| `customer_privacy_route_opened` | product | Privacy route opened | `available_actions` | Privacy readiness |
| `customer_notification_permission_result` | product/operational | Permission prompt result | `result` | Notification opt-in dashboard |
| `customer_notification_payload_ignored` | operational | Payload expired/invalid/disabled | `ignore_reason` | Notification failure alert |
| `customer_deep_link_opened` | product/operational | Allowed deep link resolved | `route_key`, `resolution_result` | Deep-link failure alert |
| `customer_force_upgrade_viewed` | operational | Force-upgrade route shown | `min_version`, `current_version` | Old-client dashboard |
| `customer_maintenance_viewed` | operational | Maintenance route shown | `scope` | Maintenance dashboard |
| `customer_crash_report_symbolicated` | operational | Crash grouped with source map | `release_id`, `symbolication_status` | Crash-free sessions |

### Release Health Metrics And Alerts

These thresholds are minimum closed-testing gates. Production thresholds require release-owner approval before public rollout.

| Metric | Window | Alert Threshold | Owner | Required Runbook |
|---|---|---|---|---|
| Crash-free sessions | 1 hour and 24 hours | Alert if below 99.5 percent in closed testing | Release owner | Pause rollout, verify source maps, rollback update or native release |
| Bootstrap block rate | 15 minutes | Alert if above 5 percent excluding planned maintenance | Release owner | Check version policy, flags, app-integrity, and update channel |
| Store selection failure rate | 15 minutes | Alert if above 2 percent | Store/API owner | Inspect eligibility API and route diagnostics |
| API normalized error rate | 15 minutes | Alert if above 2 percent for protected routes | API/platform owner | Check generated client version, upstream health, auth failures |
| Offline queue backlog | 15 minutes | Alert if P95 queued age exceeds 15 minutes or more than 25 queued rows per install | Mobile owner | Disable affected mutation flag, inspect conflict states |
| Deep-link failure rate | 15 minutes | Alert if invalid/denied/failed resolution exceeds 1 percent of opens | Release owner | Check allowlist and platform link config |
| Notification registration failure rate | 15 minutes | Alert if above 2 percent after permission grant | V2-011 owner | Disable notification flag, inspect token API |
| Update adoption mismatch | 24 hours | Alert if active runtimeVersion/channel is outside release manifest | Release owner | Pause EAS Update and force upgrade if required |

Source maps must be uploaded for every EAS Update and native build before distribution. A release without symbolication evidence cannot leave internal testing.

## Security And Privacy Matrix

| Area | Requirement | Acceptance Evidence |
|---|---|---|
| Route authorization | Protected routes require auth guard, object authorization refetch, and non-disclosing denied state | Route-state tests for `DENY` and `NOT_FOUND_OR_DENIED` |
| Token lifecycle | Tokens and device/session secrets only in SecureStore; logout/revocation clears secrets and protected caches | Static storage allowlist test and runtime scanner |
| Device binding | V2-026 controls device binding and revocation; app fails closed if proof unavailable | Auth/device tests against approved fixtures |
| Deep-link privacy | Deep links cannot reveal resource existence or mutate state | Installed/not-installed/denied/malformed tests |
| Local data inventory | SQLite table allowlist and denylist above are enforced | Migration and persistence tests |
| Consent | Product analytics and notification permission respect consent and preference state | Consent-gated event tests |
| Retention/deletion | Local caches purge on logout, account-scope change, migration reset, and deletion eligibility signal; production deletion requires owning specs | Retention purge tests and privacy-owner signoff |
| Log redaction | App, analytics, crash, support, and diagnostic logs redact denylisted fields | Snapshot/redaction tests |
| Support fallback | Disabled privacy/account/support actions show approved fallback without exposing sensitive data | Disabled-route support tests |
| Tenant/customer boundary | Scope hashes are used in local cache keys; cache is evicted on scope change | Multi-scope cache isolation tests |

Public-source-backed evidence defaults:

- Consent/notice evidence must link each analytics, crash, notification, local-cache, device, and support diagnostic purpose to a notice version, consent or lawful-basis state, withdrawal path, rights/grievance path, locale, timestamp, and audit id.
- Retention/deletion evidence must cover logout purge, account-scope change purge, local SQLite/SecureStore inventory, deletion eligibility signal handling, processor deletion propagation, backup behavior, and redaction snapshots before any production privacy/account action is enabled.
- Notification and push evidence must include app-surface permission timing, opt-in/opt-out state, token timestamp/freshness policy, invalid-token cleanup, delivery/failure telemetry choice, and suppression/preference sync with V2-011.
- Public App Store or Google Play submission still requires real app-store assets, privacy disclosures, release-owner approval, production smoke artifacts, and cohort/rollback evidence; these defaults do not close BD-010-007 or BD-010-008.

## Rollout, Rollback, Old-Client, And Support

### Distribution Controls

- `development` builds are for developers and approved internal QA only.
- `preview` builds are for approved closed-testing cohorts only.
- `production` build and submit profiles may exist but public submission is blocked by OQ-010 and remaining gate closure.
- Expo Go may be used only for early local UI exploration; it must not be used as release-readiness, native-module, permission, update, source-map, rollback, or closed-test evidence.
- Cohort proof must include allowed account list or group source, native application id, native version/build, build/channel, runtimeVersion, update id when applicable, install count, access revocation path, and stop condition.
- Release evidence must include device matrix, runtimeVersion compatibility, update id/channel correlation, source maps, app-store metadata, privacy disclosures, permission rationales, internal/closed testing evidence from EAS development or preview builds, staged rollout plan, rollback plan, and release-owner approval.

### EAS Update Rollback

Owner: release owner.

Trigger rollback if any closed-testing alert threshold above is breached, source maps are missing, update channel mismatch is detected, protected route authorization regresses, or support cannot diagnose failures.

Rollback steps:

1. Freeze new update publication for the affected channel.
2. Disable affected feature flags if the issue is route-specific.
3. Republish or repoint the channel to the last known good compatible update for the same `runtimeVersion`.
4. Verify bootstrap, auth guard, route table smoke, feature flags, and crash symbolication on at least one iOS and one Android device in the affected channel.
5. Record release id, update id, channel, runtimeVersion, rollback reason, validation evidence, owner approval, and customer/support communication.

### Native Build Rollback And Mitigation

Native dependency, config plugin, permission, entitlement, app integrity, payment SDK, push credential, or `runtimeVersion` changes require a new EAS build. If a native release fails:

- Pause staged rollout in the app-store console.
- Disable affected server flags and payment/notification/support surfaces as needed.
- Promote the prior native build only through approved store mechanisms.
- Force upgrade or maintenance only through V2-050-compatible version policy.
- Validate source maps, push credentials, deep links, permissions, and app-integrity behavior before resuming.

### Old-Client Support Matrix

| Client State | Required Behavior |
|---|---|
| Supported runtimeVersion and API client version | Normal flow with flags and route contract |
| Supported native version but stale EAS Update | Fetch latest compatible update; if unavailable, continue only on supported API contract |
| Unsupported API client version | Force upgrade before protected routes |
| Unknown or missing flag | Disable protected surface |
| Unsupported notification payload schema | Ignore payload and emit redacted diagnostic event |
| Unsupported deep-link route | Safe error state; no mutation or resource disclosure |
| RuntimeVersion mismatch | Native build update required; EAS Update must not apply incompatible JS/assets |

## Testing And Acceptance Criteria

### Deterministic Acceptance Criteria

- Status language does not mark V2-010 production-ready while blocked decisions remain.
- Dependency evidence proves Expo SDK 56 or later release-owner-approved stable SDK alignment, New Architecture enabled, Expo install discipline, and EAS development/preview build coverage for release-readiness checks.
- The route table above is implemented as typed Expo Router routes with the listed params, auth rules, flags, deep-link mappings, and state coverage.
- Generated client source, package path/version, fixture bundle, endpoint paths, auth headers, error model, idempotency rules, and environment selection are approved before API-consuming implementation starts.
- App code has no component-level raw HTTP transport.
- SecureStore, SQLite, and `expo-sqlite/kv-store` allowlists, denylists, schema migrations, retention/eviction, and redaction rules are enforced by static and runtime tests.
- Offline queue has the state machine above, no unapproved operation types, conflict/retry/backoff handling, rollback/reconciliation behavior, diagnostics, and checkout blocking while queue is pending.
- Feature flags have owners, defaults, cache TTL, stale handling, cohort rules, old-client behavior, and fail-closed tests.
- Deep-link tests cover app installed, app not installed, unauthorized, not found or denied, expired, malformed, force-upgrade, and maintenance behavior.
- Notification tests cover permission timing, token registration, payload allowlist/denylist, route invalidation, disabled flag, old payload, and V2-011 compatibility.
- Security/privacy tests cover route authorization, token revocation, device binding, consent, retention/deletion, log redaction, support fallback, and scope isolation.
- Analytics/observability tests prove event emission, consent gating, redaction, dashboard population, alert thresholds, release-health metrics, source-map upload, and crash symbolication.
- EAS development and preview builds pass smoke tests on the approved device matrix.
- Production profile and submit profiles exist only as gated configuration; public release is blocked until OQ-010 and remaining gates close.

### Required Test Matrix

| Test Area | Required Coverage | Required Evidence |
|---|---|---|
| Route-state matrix | Every route x required states from the route table | Test report listing route key, state, fixture, platform |
| Generated client contract | Pinned OpenAPI fixtures, generated package version, normalized errors, idempotency metadata | Contract-test report and fixture checksum |
| Raw transport enforcement | Component/hooks/routes cannot import raw HTTP transports | Static gate report |
| Dependency baseline | Expo SDK/native module versions, New Architecture, Expo install discipline, Expo Doctor or compatibility output, EAS development/preview build usage | Dependency baseline report and device-matrix smoke evidence |
| Storage boundary | SecureStore allowlist, SQLite and `expo-sqlite/kv-store` denylist, migration success/failure, purge on logout/scope change | Static scanner and runtime persistence report |
| Offline queue | Allowed ops, NetInfo reachability gate, retry/backoff, conflict, needs-user-review, rollback, checkout block | Queue state-machine report |
| Deep links | Installed, not installed, unauthorized, denied/not found, expired, malformed, unsupported version | Platform deep-link test evidence |
| Notifications | Permission, token registration, payload allowlist, old payload, disabled flag, route invalidation | V2-011 compatibility report |
| Rollout/old client | RuntimeVersion compatibility, EAS Update rollback, native rollback drill, force-upgrade, maintenance | Release drill evidence |
| Security/privacy | Auth guard, token revocation, device binding, redaction, retention, consent | Security/privacy test report |
| Analytics/monitoring | Event taxonomy, dashboards, alerts, crash symbolication, source maps | Dashboard screenshots or exported evidence IDs |
| Accessibility/visual/offline | Core route accessibility, visual regression, offline/stale states | Device-matrix test report |

### CI Gate IDs

The implementation must register deterministic CI gates. Exact package-manager syntax is a blocked implementation detail until repository tooling is confirmed, but these gate IDs are mandatory:

- `customer-app:lint`
- `customer-app:typecheck`
- `customer-app:dependency-baseline`
- `customer-app:unit`
- `customer-app:route-state-matrix`
- `customer-app:generated-client-contract`
- `customer-app:storage-boundary`
- `customer-app:offline-queue`
- `customer-app:deep-link-platform`
- `customer-app:notification-contract`
- `customer-app:security-privacy`
- `customer-app:analytics-observability`
- `customer-app:eas-preview-smoke`
- `customer-app:rollback-drill`

Pass/fail threshold: all blocking CI gates must pass with zero high-severity security/privacy findings, zero raw transport violations, zero storage denylist violations, zero unauthorized route disclosures, and zero missing route-state fixtures before any closed-test release.

## Support And Admin Visibility

V2-010 must expose support-safe diagnostics without exposing sensitive customer data:

- Every customer-visible error state includes a short diagnostic ID and timestamp.
- Support lookup uses diagnostic ID, release id, route key, normalized error code, platform, native application id, native version/build, runtimeVersion, update channel, update id when available, feature flag snapshot hash, and redacted queue state.
- Support views must not show raw tokens, raw phone, precise address, payment details, invoice URL, support body, provider payload, raw push token, or direct campaign/customer identifiers.
- Support operations are case-scoped and require masked default fields, immutable audit, reason code, escalation owner, SLA, and access-review cadence.
- If support tooling is unavailable, support-dependent routes must show an approved fallback and must not ask the user to send sensitive screenshots/logs.
- Support runbooks must cover login failure, force upgrade, maintenance, store selection failure, checkout disabled, queue stuck, deep-link failure, notification failure, order/invoice denied, account/privacy disabled, and EAS rollback communication.

## Dependency And Release Sequencing

| Dependency | Required Before | Gate Evidence Required | V2-010 Behavior Until Closed |
|---|---|---|---|
| V2-011 notification boundary | Notification permission, token registration, payload routing, inbox, settings | Accepted payload schema, preference contract, route map, privacy/provider evidence, mobile push evidence, and tests | Notifications disabled; payloads ignored |
| V2-026 auth/device/session | Protected route access, token lifecycle, phone change, account deletion, device management | Auth/session/device binding contracts, step-up behavior, revocation tests | Protected actions fail closed |
| V2-048 feature flags | Production-sensitive route enablement | Flag registry entries, owner, default, TTL, cohort, audit | Unknown or stale flags disable surfaces |
| V2-050 version policy | Bootstrap, force upgrade, maintenance, old-client behavior | Version metadata contract, compatibility policy, tests | App blocks protected routes if version policy unavailable |
| OQ-010 public production gate | Public App Store / Google Play submission | Gate closure evidence and release-owner approval | Production submission blocked |
| Remaining gates | Production rollout | Gate closure evidence; this file was not inspected under scope limits | Production rollout blocked |
| Privacy/erasure specs | Data export, account deletion, retention/deletion, data safety labels | Privacy-owner approval and erasure/export contracts | Actions disabled with support fallback |
| Store eligibility/preference owner | Store selection persistence and switch review | API contract, confirmation/undo behavior, suspended-store blocking | Candidate store can be displayed only as pending suggestion |
| API/platform owner | API-consuming implementation | OpenAPI source, generated package, fixtures, endpoint/error/idempotency contracts | Client-wrapper scaffolding only |

## BLOCKED DECISIONS

### BLOCKED DECISION BD-010-001: Generated Storefront API Client Contract

- Owner: API/platform owner for the Storefront API and generated TypeScript clients.
- Required decision: Approve OpenAPI 3.1 source path/revision, generated package import path, package version, fixture bundle path/version, endpoint paths/operation names, auth headers, error schema, idempotency semantics, and environment selection for development, preview, and production profiles.
- Engineering gate: No API-consuming route, TanStack Query wrapper, offline queue replay, or generated-client contract test may be marked complete until this is supplied.

### BLOCKED DECISION BD-010-002: Offline Queue Operation Allowlist

- Owner: API/platform owner with cart/profile/store preference owners.
- Required decision: Name the exact queueable operation types, schemas, idempotency behavior, conflict response, retry limits, cancellation rules, retention window, and support diagnostic fields.
- Engineering gate: Offline queue may be scaffolded only; no server mutation may be enqueued and checkout must remain blocked until the allowlist is approved.

### BLOCKED DECISION BD-010-003: Store Selection And Preference Authority

- Owner: Store eligibility/preference owner with product and privacy approval.
- Required decision: Approve eligibility API, preferred-store mutation contract, explicit confirmation copy requirements, undo/recovery behavior, suspended-store handling, serviceability checks, and `preferred_store_changed`-equivalent event.
- Engineering gate: Store selection persistence and store-switch review cannot be enabled outside mocked/staging fixtures.

### BLOCKED DECISION BD-010-004: Feature Flag Registry Entries

- Owner: V2-048 feature flag owner and release owner.
- Required decision: Register all V2-010 flags with owner, default, environment/cohort rollout, cache TTL, stale behavior, old-client behavior, audit trail, and kill-switch procedure.
- Engineering gate: Production-sensitive surfaces must remain disabled; route tests may assert disabled states only until registry proof exists.

### BLOCKED DECISION BD-010-005: Deep-Link Platform And App-Store Redirect Contract

- Owner: Release/platform owner.
- Required decision: Approve universal links/app links, URL scheme, allowed host/path list, app-store listing URLs, safe app-not-installed fallback, resource identifier rules, and platform verification evidence.
- Engineering gate: Deep-link implementation cannot pass release readiness and app-not-installed behavior must remain disabled or safe-fallback only.

### BLOCKED DECISION BD-010-006: V2-011 Notification Payload And Preference Contract

- Owner: V2-011 notification owner.
- Required decision: Approve permission timing, push-token registration endpoint, payload schema/version, route mapping, invalidation keys, quiet-hour/opt-out preference behavior, old payload behavior, delivery audit expectations, V2-011 provider privacy evidence, and mobile push evidence for the app surface.
- Engineering gate: Notification permission prompt, token registration, inbox, settings mutation, and notification deep links remain disabled until the V2-011 contract, privacy/provider evidence, and mobile push evidence are approved.

### BLOCKED DECISION BD-010-007: Privacy, Erasure, Retention, And Data Safety

- Owner: Privacy/security owner, DPO where applicable, and owning privacy/erasure specs.
- Required decision: Approve a privacy/security packet for local data inventory, retention windows, deletion/export eligibility, consent gating, notice, rights path, grievance path, support access boundaries, child or guardian processing posture, data safety labels, production analytics, diagnostics, logs, crash reports, support data, and redaction policy. The packet must treat linkable phone numbers, phone hashes, device identifiers, push tokens, diagnostic IDs, local cache rows, analytics events, crash reports, logs, and support records as personal data or personal-data-derived operational evidence unless irreversible unlinkability is evidenced.
- Engineering gate: Account deletion, data export, production phone change, privacy actions, support diagnostics, production analytics, diagnostics, logs, and crash reporting cannot be enabled until approved privacy evidence and executable privacy/security tests exist.

### BLOCKED DECISION BD-010-008: Release Owner, Closed-Testing Cohort, And Emergency Path

- Owner: Release owner.
- Required decision: Name the release owner, emergency contact path, internal/closed testing cohort source, access control, stop condition, release evidence repository, rollback approvers, and production gate closure evidence for OQ-010 and remaining gates.
- Engineering gate: EAS preview/internal testing cannot begin without cohort proof; public production submission remains blocked.

### BLOCKED DECISION BD-010-009: Support/Admin Diagnostic Operating Model

- Owner: Support operations owner with security/privacy owner.
- Required decision: Approve case-scoped support lookup, diagnostic ID schema, masked fields, reason codes, escalation owners, immutable audit requirements, SLA, disabled-route fallback copy, and access-review cadence for disabled or failed support-dependent routes.
- Engineering gate: Support routes, support-assisted diagnostics, raw diagnostic review, and diagnostic lookup remain disabled or mocked outside internal fixtures until the operating model is approved.

### BLOCKED DECISION BD-010-010: Repository Tooling And CI Command Syntax

- Owner: Engineering platform owner.
- Required decision: Confirm package manager, workspace filter syntax, CI job names, artifact retention, device farm target, and evidence export location for the mandatory CI gate IDs.
- Engineering gate: Test plan is not executable and implementation readiness cannot be claimed until commands and artifacts are registered.

## Definition Of Done

V2-010 is not done for production and not ready for public rollout. A future readiness change requires:

1. All `BLOCKED DECISION` items above closed with evidence.
2. Shared rewrite contract no-go lifted for V2-010.
3. Route, API/client, storage, flags, deep-link, notification, security/privacy, analytics, support, rollout, rollback, and QA contracts implemented and verified.
4. OQ-010 and remaining production gates closed.
5. Release owner approval with rollback and support coverage in place.

Until then, the only acceptable outcome is a gated, internal-only foundation target with disabled production-sensitive surfaces.
