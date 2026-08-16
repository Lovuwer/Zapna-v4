# CarGator versus Enatega for Zapna

## Scope and decision

This is a primary-source review performed 2026-08-03. It does not modify
production code. The candidate referred to as CarGator is not currently
available from an authoritative upstream GitHub organization: the official
CarGator site links its **GITHUB** button to `github.com/cargator`, but that
organization currently returns 404 ([official site](https://cargatordeltaopen-source.netlify.app/),
[linked organization](https://github.com/cargator)). The vendor's own project
page describes separate backend, admin, driver, and customer repositories and
the React/Node/MongoDB/Express/React Native/Socket.IO/Redis stack
([Code B project page](https://code-b.dev/work/cargator)).

The only accessible snapshots found by repository search are four
`vegadome` repositories. Their READMEs still instruct users to clone the
deleted `cargator/*` paths, and GitHub metadata reports them as ordinary
repositories (not forks) created on 2024-10-24 even though their oldest
commits begin in January 2024. They are therefore usable inspection snapshots,
not proven canonical upstreams. This missing source authority is itself a
material fork risk.

**Verdict: donor/reference only; do not wholesale-fork CarGator or add it as a
Zapna runtime dependency.** If a future, separately approved task needs a
driver-dispatch surface, port a narrowly selected interaction after provenance,
secret, compatibility, and security review. The customer grocery UI is being
built by Zapna and is out of scope here. CarGator has no picker/store app and
does not provide the catalog, stock-source import, validation, approval, or
publish foundation that Zapna Phase 1 owns.

## Pinned accessible snapshots

| Component | Snapshot (default `main`) | Evidence and freshness |
|---|---|---|
| Backend/socket server | [`0f929718e299be976db7d93b64a7a508351e92f7`](https://github.com/vegadome/cargator-backend/commit/0f929718e299be976db7d93b64a7a508351e92f7) | Latest commit 2024-07-03; repository metadata ([API](https://api.github.com/repos/vegadome/cargator-backend)) says 0 stars, 2 forks, and no open issues. |
| Admin panel | [`d4693daa39045ebc811202a6b465401c0149f666`](https://github.com/vegadome/cargator-admin-panel/commit/d4693daa39045ebc811202a6b465401c0149f666) | Latest commit 2024-09-10; metadata ([API](https://api.github.com/repos/vegadome/cargator-admin-panel)) says 0 stars, 2 forks. |
| Driver app | [`556aa90f6554f58fc961aa2d59e8584f7b7fe2b8`](https://github.com/vegadome/cargator-driver-app/commit/556aa90f6554f58fc961aa2d59e8584f7b7fe2b8) | Latest commit 2024-07-31; metadata ([API](https://api.github.com/repos/vegadome/cargator-driver-app)) says 0 stars, 3 forks. |
| Customer/rider app | [`3543c10006607f6e9cbf19abaa5a83f537024452`](https://github.com/vegadome/cargator-rider-app/commit/3543c10006607f6e9cbf19abaa5a83f537024452) | Latest commit 2024-06-11; metadata ([API](https://api.github.com/repos/vegadome/cargator-rider-app)) says 0 stars, 2 forks. |

All four snapshots are at least 22 months old at review time, and there is no
evidence of a maintained canonical upstream after the `cargator` organization
disappeared. Do not treat the `vegadome` account as an authorized project owner
without separate provenance confirmation.

## What the snapshots actually contain

### Backend and domain

The backend README calls the project a Socket.IO server and documents local
MongoDB/Redis Docker Compose, Node 18, Docker, `npm run build`, and a Docker
run path ([backend README at the pinned tree](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/README.md)). The implementation is an Express/TypeScript process using Mongoose, Socket.IO, Redis pub/sub/adapter, AWS S3 presigned URLs, map providers, and Razorpay ([package manifest](https://raw.githubusercontent.com/vegadome/cargator-backend/0f929718e299be976db7d93b64a7a508351e92f7/package.json), [entrypoint](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/src/index.ts)).

The Mongoose schemas are ride/dispatch centric: admins, drivers, riders,
rides, vehicles, vehicle types, fares, spots, location caches, payments, and
settings. There is no catalog, SKU, stock ledger, inventory reservation,
warehouse, picker, or supplier-import schema ([models](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/src/models/index.ts)).

There is a generic order bridge: `PlaceOrder` accepts a vendor order ID,
pickup/drop details, and an `order_items` array of name/quantity/price; REST
handlers expose place, track, and cancel operations, and Socket.IO events
dispatch orders to available drivers ([order handlers](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/src/main/order.ts),
[status enum](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/src/shared/enums/status.enum.ts),
[socket order events](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/src/helpers/driverEvents.ts)). This is a delivery-dispatch integration shape, not a source-of-truth product or stock system. The code also contains Petpooja callback references, but no catalog or stock synchronization implementation.

The backend uses Razorpay order creation and webhook handling ([payment
module](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/src/main/payment.ts)). This does not replace Zapna's V2-050 payment foundation or its generated API/auth contracts.

### Operator, driver, and customer surfaces

The admin panel is a Create React App/Tailwind/Chakra application. Its routes
are dashboards, drivers, riders, vehicles, rides, spots, fares, country codes,
flows, and analytics; there are no product, inventory, stock, purchase, or
picker routes ([routes](https://github.com/vegadome/cargator-admin-panel/blob/d4693daa39045ebc811202a6b465401c0149f666/src/routes.tsx),
[API service](https://github.com/vegadome/cargator-admin-panel/blob/d4693daa39045ebc811202a6b465401c0149f666/src/services/customAPI.js)). It is a useful dispatch-console information-architecture reference only.

`cargator-driver-app` is a native React Native 0.72.1 app for driver login,
online/offline state, live GPS, ride requests, pickup OTP, navigation, chat,
and previous rides ([manifest](https://raw.githubusercontent.com/vegadome/cargator-driver-app/556aa90f6554f58fc961aa2d59e8584f7b7fe2b8/package.json),
[map/dispatch screen](https://github.com/vegadome/cargator-driver-app/blob/556aa90f6554f58fc961aa2d59e8584f7b7fe2b8/src/post-login/MapScreen.tsx)).

`cargator-rider-app` is the customer/rider ride-hailing app, not a picker app:
booking/scheduling, map/location, driver tracking, chat, Razorpay payment, and
ride history ([manifest](https://raw.githubusercontent.com/vegadome/cargator-rider-app/3543c10006607f6e9cbf19abaa5a83f537024452/package.json),
[booking screen](https://github.com/vegadome/cargator-rider-app/blob/3543c10006607f6e9cbf19abaa5a83f537024452/src/post-login/BookingScreen.tsx),
[payment service](https://github.com/vegadome/cargator-rider-app/blob/3543c10006607f6e9cbf19abaa5a83f537024452/src/services/paymentservices.ts)). There is no store/merchant or picker surface.

The mobile Axios clients point at hard-coded private LAN addresses, with hosted
URLs left commented out ([driver client](https://github.com/vegadome/cargator-driver-app/blob/556aa90f6554f58fc961aa2d59e8584f7b7fe2b8/src/services/appservices.ts),
[rider client](https://github.com/vegadome/cargator-rider-app/blob/3543c10006607f6e9cbf19abaa5a83f537024452/src/services/appservices.ts)). They are not deployable Zapna clients without deliberate configuration and API porting.

## License, security, and maturity risks

Each snapshot has a root MIT notice ([backend](https://raw.githubusercontent.com/vegadome/cargator-backend/0f929718e299be976db7d93b64a7a508351e92f7/LICENSE),
[admin](https://raw.githubusercontent.com/vegadome/cargator-admin-panel/d4693daa39045ebc811202a6b465401c0149f666/LICENSE),
[driver](https://raw.githubusercontent.com/vegadome/cargator-driver-app/556aa90f6554f58fc961aa2d59e8584f7b7fe2b8/LICENSE),
[rider](https://raw.githubusercontent.com/vegadome/cargator-rider-app/3543c10006607f6e9cbf19abaa5a83f537024452/LICENSE)). The backend `package.json` independently declares `ISC`, so licensing/provenance should be resolved before any copying ([manifest](https://raw.githubusercontent.com/vegadome/cargator-backend/0f929718e299be976db7d93b64a7a508351e92f7/package.json)). The admin tree also contains Horizon UI attribution in `public/index.html`; retain all third-party notices if any component is ported.

Security concerns in the pinned backend include a production-looking Redis
credential fallback in source, a JWT socket path that accepts a decoded token
without a robust null guard, and fixed test/bypass OTP behavior in auth. These
are review findings, not values to copy ([Redis/socket setup](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/src/index.ts),
[auth](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/src/main/auth.ts)). Treat the snapshots as requiring secret rotation and a full security review.

The backend and admin repositories have no test/spec paths. Driver and rider
each contain only the React Native scaffold render test
([driver test](https://github.com/vegadome/cargator-driver-app/blob/556aa90f6554f58fc961aa2d59e8584f7b7fe2b8/__tests__/App.test.tsx),
[rider test](https://github.com/vegadome/cargator-rider-app/blob/3543c10006607f6e9cbf19abaa5a83f537024452/__tests__/App.test.tsx)). CI workflows are deploy-only (GCP backend and S3/CloudFront admin), with no test, lint, dependency, migration, or security gates ([backend workflows](https://github.com/vegadome/cargator-backend/tree/0f929718e299be976db7d93b64a7a508351e92f7/.github/workflows),
[admin workflows](https://github.com/vegadome/cargator-admin-panel/tree/d4693daa39045ebc811202a6b465401c0149f666/.github/workflows)). Terraform is a Cloud Run hello-app placeholder, not a production deployment foundation ([Terraform](https://github.com/vegadome/cargator-backend/blob/0f929718e299be976db7d93b64a7a508351e92f7/terraform/main.tf)).

Fresh verification in isolated temporary clones produced the following
evidence:

* `npm ci --ignore-scripts` backend: exit 0; 53 audit findings (including 4 critical).
* `npm run build` backend: exit 0 (Prettier and TypeScript compilation completed).
* `npm ci --ignore-scripts` driver/rider: exit 0; 41 and 48 audit findings respectively (4 critical each).
* `npm test -- --runInBand --watchAll=false` driver: exit 1; Jest failed on native gesture-handler/navigation asset setup. Rider: exit 1; Jest failed on native gesture-handler and AsyncStorage setup.
* Admin has no lockfile: `npm ci` exit 1. `npm install --ignore-scripts` exit 1 on an ApexCharts peer conflict; forcing legacy peers installed dependencies, but `npm run build` then exited 1 (`ajv/dist/compile/codegen` missing).

These are reproducibility and maintenance blockers, not claims that the source
cannot ever be repaired.

## Comparison with Enatega and Zapna decision

The existing pinned Enatega review found a broad customer/rider/store/admin
frontend fleet, but the backend/API is proprietary and absent from the public
repository; its GraphQL/Mongo/Apollo contract is incompatible with Zapna's
Go/Postgres/RLS/OpenAPI foundations ([existing Enatega report](enatega-usefulness-for-zapna.md),
[pinned Enatega README](https://raw.githubusercontent.com/enatega/food-delivery-multivendor/7bbfbcc73946cb2698b98f036c3d20ee44b6654b/README.md)). Enatega is therefore a product/UX reference, with no runtime dependency.

CarGator is the inverse trade-off: it exposes a small runnable backend and
driver dispatch loop, but it is ride-hailing first, has no picker/store or
catalog/stock foundation, has stale/uncertain source authority, hard-coded
deployment endpoints, and weak verification. Its generic order bridge may
inform a future delivery-dispatch requirement, but it must not become a
dependency of Zapna's Phase 1 upload/import/validate/approve/publish path.

| Surface | Decision for Zapna |
|---|---|
| CarGator backend, Mongo schemas, REST/socket contract, hosted infra | **Reject as fork/runtime dependency**; rebuild against V2-001/V2-004/V2-026/V2-050 and Zapna's canonical catalog/stock/order model. |
| CarGator admin dispatch information architecture | **Reference only**; if needed later, port screens to generated OpenAPI clients and Zapna operator permissions. |
| CarGator driver live-location/ride status interactions | **Potential donor reference** for a separately scoped rider/delivery surface; no direct copy until provenance, secret, license, accessibility, and RN-version review passes. |
| CarGator customer/rider app | **Out of scope** for this work; Zapna is building the customer grocery app. |
| Picker/store, catalog, inventory, stock import/approval/publish | **Absent**; no reuse candidate. |
| Enatega frontend UX | **Reference only**, as already recorded; do not import its proprietary API/client contract. |

The safe next step is to keep Zapna's accepted foundations as the source of
truth and record any useful dispatch/operator requirements in Zapna-owned specs.
No CarGator repository should be added to a Zapna workspace, package manifest,
deployment, or Phase 1 dependency graph based on these snapshots.
