# Enatega Food Delivery: usefulness for Zapna Phase 1

## Scope and pinned upstream

This is a primary-source review of Enatega's frontend repository at commit
[`7bbfbcc73946cb2698b98f036c3d20ee44b6654b`](https://github.com/enatega/food-delivery-multivendor/commit/7bbfbcc73946cb2698b98f036c3d20ee44b6654b), inspected on 2026-08-03. The
review covers only the repository and first-party files linked below. It does
not treat an uninspected API repository, hosted service, or paid package as
available for Zapna. No production code is changed by this research.

## Verdict

Enatega is a broad, actively maintained *frontend* product for a
multi-vendor food/grocery/parcel marketplace. It is not a reusable Zapna
Phase 1 backend, catalog foundation, stock-source import pipeline, or payment
foundation. The repository's own README says the frontend is open source while
the backend/API is proprietary and licensable as a paid package
([README](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/README.md), lines 48-51 and 350-352).

Recommended disposition: retain Enatega as a product/UX reference and, only
after an isolated license and secret review, consider small MIT-licensed UI
components as porting references. Do not add Enatega as a runtime dependency,
copy its API/client contract into Zapna, or make it a dependency of the Phase 1
upload/import/validate/approve/publish path.

## What is actually in the repository

The pinned tree contains separate customer, rider, store, admin, and web
frontends plus a `lib` directory; it does not contain the backend/API
repository ([pinned tree](https://github.com/enatega/food-delivery-multivendor/tree/7bbfbcc73946cb2698b98f036c3d20ee44b6654b)). The README describes
Apollo GraphQL, Express, MongoDB, Firebase, Expo, React, and ReactJS rather
than Go/Postgres/RLS ([technology and components](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/README.md)). The app's environment configuration points development, staging, and production at a hosted `aws-server-v2.enatega.com/graphql` GraphQL endpoint and WebSocket endpoint ([environment.config.js](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/environment.config.js)).

Relevant package manifests show a version-mixed frontend fleet:

| Area | Pinned manifest evidence | Implication for Zapna |
|---|---|---|
| Admin | Next 14, React 18, Apollo Client 3.11, GraphQL 16, Node >=20 ([package.json](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-admin/package.json)) | Useful information architecture; not a drop-in for the Zapna operator dashboard or generated OpenAPI clients. |
| Customer app | Expo 53, React Native 0.79, React 19, Apollo/GraphQL, Firebase messaging, Sentry and EAS ([package.json](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/package.json)) | Native dependency and Expo-version gap from Zapna's current Expo 56/RN 0.85 path; porting would be a deliberate rewrite. |
| Rider app | Expo 53, RN 0.79, Expo Router, Apollo/GraphQL, location/maps, Jest/jest-expo ([package.json](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-rider/package.json)) | Workflow reference only; not a Zapna Phase 1 dependency. |
| Store app | Expo 54, RN 0.81, Expo Router, Apollo/GraphQL WS, thermal-printer/native modules ([package.json](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-store/package.json)) | Contains useful operator/store UX ideas but significant native/version coupling. |
| Web | Next 16, React 19, Apollo/GraphQL, Firebase, Axios, Cypress ([package.json](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-web/package.json)) | Treat as a visual/product reference, not a shared Zapna web foundation. |

The upstream commit itself is a large revert (325 files, about 30k deletions)
([commit patch](https://github.com/enatega/food-delivery-multivendor/commit/7bbfbcc73946cb2698b98f036c3d20ee44b6654b.patch)). Releases, Dependabot, and
workflow activity show ongoing maintenance ([releases](https://github.com/enatega/food-delivery-multivendor/releases), [actions](https://github.com/enatega/food-delivery-multivendor/actions), [Dependabot config](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/.github/dependabot.yml)), but the
revert and sparse test evidence warrant a compatibility and regression review
before copying code. Activity is not evidence that the absent backend is
available or that the system meets Zapna's production gates.

## Architecture and data assumptions that do not transfer

### GraphQL/Mongo contract

The customer query fragments use Mongo-style `_id` values and a deeply nested
restaurant/category/food/variation/add-on model ([customer queries](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/api/graphql/queries.js)). Orders carry payment method,
amounts, addresses, statuses, and rider data; nearby restaurant queries use
latitude/longitude and delivery flags. The customer mutation contract is
GraphQL (`placeOrder`, user login/create, S3 uploads, chat) rather than a
generated REST/OpenAPI contract ([customer mutations](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/api/graphql/mutations.js)); rider location, order status, and chat are GraphQL subscriptions ([subscriptions](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/api/graphql/subscriptions.js)).

The Apollo setup combines HTTP and WebSocket GraphQL, JWT headers, and a
second public-access token/nonce header ([Apollo setup](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/api/index.js), [public access token service](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/services/publicAcccessService.js)). This is a vendor-specific auth and transport contract, not Zapna's V2-026/V2-050 foundation or RLS boundary.

The repository's own backend instructions describe a separate customer server
and Mongoose `Restaurant` model, including changes needed in that backend
([QUAL-012 backend instructions](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/QUAL-012_BACKEND_INSTRUCTIONS.md)). There is no evidence here of
Zapna's canonical catalog, import validation, approval/publish state machine,
Postgres constraints, or tenant-scoped RLS.

### Payments and configuration

Admin configuration mutations explicitly select PayPal and Stripe settings
([configuration mutation](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-admin/lib/api/graphql/mutations/configuration/index.ts)), and customer configuration includes payment-related fields. The app manifest does not
provide a Razorpay SDK. Zapna's active payment direction is Razorpay, so these
provider assumptions must be rejected rather than adapted implicitly.

### Tenant and deployment workflow

The only clearly evidenced tenant feature is a manually dispatched EAS workflow
that accepts a tenant slug/name/icon, sets EAS secrets, builds an APK, and POSTs
a callback with the artifact URL ([build-tenant-apk workflow](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/.github/workflows/build-tenant-apk.yml)). This is white-label build automation, not tenant data
isolation, catalog ownership, RLS, or Zapna's one-supermarket Phase 1 model.

### Security and supply-chain cautions

The app stores JWTs in Expo SecureStore when available but falls back to
AsyncStorage when it is not ([secure token service](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/services/secureToken.js)). That is an assumption to audit, not a security control to copy without Zapna's threat model. The pinned tree also contains committed mobile configuration/credential-like material (including a rider Sentry token observed during review); any reuse requires a secret scan, revocation check, and sanitization. Do not copy values into Zapna or reproduce them in tickets/logs.

The web CSP is a useful review signal but is not a Zapna security baseline: it
allows `unsafe-inline` and `unsafe-eval` and broad WebSocket/connect hosts
([web next.config.mjs](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-web/next.config.mjs)).

## Reuse matrix for Zapna Phase 1

| Candidate | Decision | Required boundary |
|---|---|---|
| Admin information architecture (vendor/store, categories, products, orders, rider views, zones, out-of-stock controls) | **Reuse with adaptation** | Rebuild screens against Zapna's generated OpenAPI TypeScript clients and operator permissions. Do not import Apollo queries or Mongo field names. |
| Customer/store/rider order timelines, status presentation, chat/push concepts, multilingual/theme UX | **UI/product reference only** | Keep only requirements and interaction ideas unless a component passes license, secret, accessibility, and Expo/RN compatibility review. |
| Food/item variations, options/add-ons, delivery windows, geospatial discovery, delivery bounds | **Adapt only as domain concepts** | Map to Zapna canonical catalog/stock/order schemas and RLS; no direct schema or resolver reuse. |
| Out-of-stock and availability toggles | **Reuse with adaptation** | Implement in Zapna stock-source/import/publish model; Enatega's restaurant CRUD toggle is not an import approval/publish workflow. |
| JWT expiry/session UX and SecureStore usage | **Reference, then reimplement** | Zapna V2-026/V2-050 auth and generated clients own token/session semantics; review fallback behavior before adopting any code. |
| Maps/reverse-geocode UI flow | **Reference / adapt** | Use Zapna's approved provider and server-side policy; Enatega calls a separate backend reverse-geocode endpoint. |
| Enatega GraphQL API, hosted AWS endpoint, public `bop-auth` token, nonce, subscriptions | **Reject** | Proprietary/separate backend and incompatible with Go/Postgres/RLS/OpenAPI foundations. |
| PayPal/Stripe configuration and Stripe restaurant state | **Reject for active payment path** | Zapna's active provider is Razorpay; introduce no legacy provider naming or contract. |
| EAS white-label tenant APK workflow | **Reject as a Phase 1 dependency** | Build branding is not tenant isolation or one-supermarket catalog ownership. Revisit only under a future accepted spec. |
| Direct copy of mobile apps or admin/web applications | **Reject as drop-in** | Expo/React Native/Next/Apollo versions, native modules, hosted envs, and credential/config baggage make this a porting project, not reuse. |
| Vendor commissions, wallets, withdrawals, multi-region dispatch/logistics | **Out of Phase 1 scope** | Do not expand Zapna's one-supermarket BYO stock-source/import foundation without an accepted future spec. |

## License and attribution

The repository root is MIT-licensed, Copyright (c) 2023 Ninjas Code; copies or
substantial portions must retain the copyright and permission notice
([LICENSE](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/LICENSE)). Some frontend directories carry
additional third-party notices (for example, Creative Tim notices observed in
the admin/web packages). A code-level reuse decision must preserve every
applicable notice and dependency license. The MIT license does not grant access
to Enatega's proprietary backend/API or paid package described in the README.

## Zapna decision and safe next step

1. Keep Zapna's existing V2-001/V2-004/V2-026/V2-050 foundations, Go core,
   Postgres/RLS model, generated OpenAPI clients, and Phase 1
   upload/import/validate/approve/publish path as the source of truth.
2. Use this upstream only to seed product requirements and UI review questions
   (operator list/detail layouts, stock visibility, order status presentation,
   map and rider context). Record those ideas in Zapna-owned specs before
   implementation.
3. If a specific MIT UI component is proposed, perform component-level
   provenance/license/secret scans, remove hosted Enatega endpoints and
   credentials, port it to Zapna's current Expo/Next versions, and write tests
   against generated OpenAPI clients. Do not add the Enatega repository or API
   as a package/deployment dependency.

## Primary sources

- [Pinned repository tree](https://github.com/enatega/food-delivery-multivendor/tree/7bbfbcc73946cb2698b98f036c3d20ee44b6654b)
- [README](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/README.md)
- [Pinned commit patch](https://github.com/enatega/food-delivery-multivendor/commit/7bbfbcc73946cb2698b98f036c3d20ee44b6654b.patch)
- [Root license](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/LICENSE)
- [Security policy](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/SECURITY.md) and [contributing guide](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/CONTRIBUTING.md)
- [Release history](https://github.com/enatega/food-delivery-multivendor/releases) and [workflow history](https://github.com/enatega/food-delivery-multivendor/actions)
- [Tenant APK workflow](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/.github/workflows/build-tenant-apk.yml)
- [Customer app environment](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/environment.config.js)
- [Customer GraphQL queries](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/api/graphql/queries.js), [mutations](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/api/graphql/mutations.js), and [subscriptions](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/src/lib/api/graphql/subscriptions.js)
- [QUAL-012 backend instructions](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-app/QUAL-012_BACKEND_INSTRUCTIONS.md)
- [Admin GraphQL query index](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-admin/lib/api/graphql/queries/index.ts) and [mutation index](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/enatega-multivendor-admin/lib/api/graphql/mutations/index.ts)

