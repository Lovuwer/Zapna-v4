# Fleetbase + Navigator + Pallet: fork-candidate research

**Snapshot:** 2026-08-03 (repository state inspected locally on this date)
**Decision scope:** rider logistics, warehouse/inventory, and backend fit for Zapna Phase 1. The customer grocery app is being built separately, so Fleetbase Storefront is treated only as an out-of-scope boundary and not as a candidate dependency.

## Executive decision

Do **not** wholesale-fork Fleetbase, Navigator, and Pallet into Zapna. Treat Fleetbase as a workflow and product-reference source; if a later mobile effort needs a bounded driver UX, reimplement the useful Navigator flows against Zapna's generated client. Do not import Fleetbase's Laravel/MySQL/session-tenancy foundations, Fleetbase SDK, SocketCluster protocol, or Pallet's backend schema into the Zapna core.

The reason is architectural, not a lack of useful logistics behavior:

* Fleetbase is a Laravel/PHP monolith assembled from Fleetbase-owned packages, with MySQL 8, Redis, SocketCluster, and an external Fleetbase Composer registry. Its authorization and tenant isolation are company/session Eloquent scopes, not Zapna's Go/Postgres/forced-RLS model.
* Navigator is a useful driver/field-agent reference (dispatch, route activity, proof of delivery, issue/fuel reporting, chat, and online status), but it is a Fleetbase client: it bootstraps `@fleetbase/sdk`, Fleetbase API keys/tokens, and Fleetbase SocketCluster configuration. It is not a standalone rider application.
* Pallet is a Fleetbase extension, not an independent WMS. Its current source requires `fleetbase/core-api` and `fleetbase/fleetops-api`, mounts under Fleetbase's protected route group, and stores warehouse/inventory data in company-scoped tables linked to Fleetbase entities and FleetOps places. Official documentation calls it Beta; the public repository has only the 0.0.1 release and its last commit is from July 2024.
* Fleetbase's licenses are AGPL-3.0-or-later. Fleetbase additionally advertises a paid Fleetbase Commercial License (FCL); Navigator's official platform page describes a commercial proprietary white-label option. A proprietary Zapna fork would need a license review and likely a commercial agreement. This is a legal risk as well as an engineering risk.

**Recommended posture:** keep Zapna's accepted V2 foundations and port only bounded workflow ideas (for example, a rider's activity/POD state machine or a pallet pick/pack checklist) through Zapna-owned contracts. Use a clean-room reimplementation; do not copy Fleetbase domain models, migrations, SDK assumptions, or API authentication into the core.

## What was pinned and how

The following are the exact Git commits checked out locally. “HEAD” means the repository's `main` at inspection time; where a tag exists it is also shown. The date is the commit's author/merge date, not a promise of future maintenance.

| Surface | First-party repository | Revision inspected | Date / release signal |
|---|---|---|---|
| Fleetbase platform shell | [fleetbase/fleetbase](https://github.com/fleetbase/fleetbase/tree/851f0512b0cbbb739ec1b5c676165dd7415600e2) | `851f0512b0cbbb739ec1b5c676165dd7415600e2` (`main`, tag `v0.7.52` resolves to this commit) | 2026-07-17; merge `dev-v0.7.52` |
| Fleetbase core API dependency | [fleetbase/core-api](https://github.com/fleetbase/core-api/tree/b024182813515b9561647b53f8786151656fbe4f) | `b024182813515b9561647b53f8786151656fbe4f` (composer `1.6.54`) | 2026-07-17 |
| FleetOps dependency | [fleetbase/fleetops](https://github.com/fleetbase/fleetops/tree/df0ed096c152a753daa39198bf73aaaba991af7f) | `df0ed096c152a753daa39198bf73aaaba991af7f` (composer `0.6.58`) | 2026-07-17 |
| Driver/field-agent app | [fleetbase/navigator-app](https://github.com/fleetbase/navigator-app/tree/36292d369f4a314381db21985a82526d9eaefef3) | `36292d369f4a314381db21985a82526d9eaefef3` (`main`; package `2.0.10`; latest tag observed was `v2.0.9`) | 2026-07-17 |
| Warehouse/inventory extension | [fleetbase/pallet](https://github.com/fleetbase/pallet/tree/9d87fc26fee41db9a7901b56599e4062f08e3ef9) | `9d87fc26fee41db9a7901b56599e4062f08e3ef9` (`main`, tag `v0.0.1`) | 2024-07-05 |
| (Out of scope) Storefront API | [fleetbase/storefront](https://github.com/fleetbase/storefront/tree/86b61de21cd79d4b28e0cffaae4cb8c0e5ba7924) | `86b61de21cd79d4b28e0cffaae4cb8c0e5ba7924` (tag `v0.4.17`) | 2026-07-17 |
| (Out of scope) Storefront mobile app | [fleetbase/storefront-app](https://github.com/fleetbase/storefront-app/tree/c021d32080438bd08188b809997a9911e4cb08cf) | `c021d32080438bd08188b809997a9911e4cb08cf` (tag `v0.0.20`) | 2026-07-07 |

The Fleetbase root `composer.lock` pins core-api, FleetOps, and Storefront API to the dependency revisions above and obtains several other Fleetbase packages through `registry.fleetbase.io` ([lockfile](https://github.com/fleetbase/fleetbase/blob/851f0512b0cbbb739ec1b5c676165dd7415600e2/api/composer.lock), [composer manifest](https://github.com/fleetbase/fleetbase/blob/851f0512b0cbbb739ec1b5c676165dd7415600e2/api/composer.json)). That registry is a reproducibility and supply-chain coupling to carry into a fork.

The inspection searched the pinned repositories for checked-in OpenAPI/Swagger artifacts and found none. This is a repository observation, not a claim that Fleetbase has no external or generated API documentation; the observed integration style is route/controller code plus the Fleetbase SDK.

## Licensing and commercial status

| Project | Source evidence | Practical implication |
|---|---|---|
| Fleetbase platform | Root manifest is AGPL-3.0-or-later ([composer.json](https://github.com/fleetbase/fleetbase/blob/851f0512b0cbbb739ec1b5c676165dd7415600e2/api/composer.json)); root README describes AGPL default and an FCL alternative ([README](https://github.com/fleetbase/fleetbase/blob/851f0512b0cbbb739ec1b5c676165dd7415600e2/README.md)). | A networked derivative normally carries AGPL source-offer obligations. FCL pricing/terms are commercial and can change; legal review is required before incorporating or modifying Fleetbase code in a proprietary product. |
| Navigator | `LICENSE.md` and package metadata are AGPL-3.0-or-later ([license](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/LICENSE.md), [package.json](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/package.json)); the official platform page says AGPL self-hosting and a commercial proprietary white-label option ([Navigator platform](https://fleetbase.io/platform/navigator)). | Open-source use is copyleft. A proprietary white-label build is a commercial licensing decision, not a free component extraction. |
| Pallet | Current `LICENSE.md`, Composer manifest, and Ember package metadata all say AGPL-3.0-or-later ([license](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/LICENSE.md), [composer.json](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/composer.json), [package.json](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/package.json)). | Treat Pallet as AGPL Fleetbase extension. The GitHub page's stale license badge/text has differed from the checked-in source metadata; the pinned files are the stronger evidence. |
| Storefront (out of scope) | API and mobile manifests are AGPL ([API composer](https://github.com/fleetbase/storefront/blob/86b61de21cd79d4b28e0cffaae4cb8c0e5ba7924/composer.json), [mobile license](https://github.com/fleetbase/storefront-app/blob/c021d32080438bd08188b809997a9911e4cb08cf/LICENSE.md)). | Not a reason to add it: Zapna is building its own customer app. |

## Architecture evidence

### Fleetbase platform and backend

Fleetbase's root project is a Laravel 10/PHP application assembled from Fleetbase-owned packages: core-api, FleetOps API, Storefront API, customer portal, ledger, AI, Valhalla, and Vroom are declared in the API Composer manifest ([manifest](https://github.com/fleetbase/fleetbase/blob/851f0512b0cbbb739ec1b5c676165dd7415600e2/api/composer.json)). The console is an Ember application that loads Fleetbase engines ([console package](https://github.com/fleetbase/fleetbase/blob/851f0512b0cbbb739ec1b5c676165dd7415600e2/console/package.json)).

The supplied development topology is materially different from Zapna: MySQL 8, Redis 4, SocketCluster, queue/scheduler workers, and OSRM are wired by Docker Compose ([docker-compose.yml](https://github.com/fleetbase/fleetbase/blob/851f0512b0cbbb739ec1b5c676165dd7415600e2/docker-compose.yml)). It is not a Postgres/RLS service that can be dropped behind Zapna's API.

Core-api's service provider defines Fleetbase's protected middleware around Sanctum authentication, session setup, authorization, presence, and ETag handling ([CoreServiceProvider.php](https://github.com/fleetbase/core-api/blob/b024182813515b9561647b53f8786151656fbe4f/src/Providers/CoreServiceProvider.php)). Its bearer/API-key middleware accepts Sanctum tokens or Fleetbase `ApiCredential` key/secret pairs and resolves a Fleetbase company/user session ([AuthenticateOnceWithBasicAuth.php](https://github.com/fleetbase/core-api/blob/b024182813515b9561647b53f8786151656fbe4f/src/Http/Middleware/AuthenticateOnceWithBasicAuth.php), [SetupFleetbaseSession.php](https://github.com/fleetbase/core-api/blob/b024182813515b9561647b53f8786151656fbe4f/src/Http/Middleware/SetupFleetbaseSession.php)).

Tenant isolation is implemented in application code. `CompanyScope` applies a global Eloquent constraint from `session('company')`, and `HasApiModelBehavior` adds session company attributes/constraints ([CompanyScope.php](https://github.com/fleetbase/core-api/blob/b024182813515b9561647b53f8786151656fbe4f/src/Scopes/CompanyScope.php), [HasApiModelBehavior.php](https://github.com/fleetbase/core-api/blob/b024182813515b9561647b53f8786151656fbe4f/src/Traits/HasApiModelBehavior.php)). The models use company UUIDs and Sanctum users/credentials ([Company.php](https://github.com/fleetbase/core-api/blob/b024182813515b9561647b53f8786151656fbe4f/src/Models/Company.php), [User.php](https://github.com/fleetbase/core-api/blob/b024182813515b9561647b53f8786151656fbe4f/src/Models/User.php), [ApiCredential.php](https://github.com/fleetbase/core-api/blob/b024182813515b9561647b53f8786151656fbe4f/src/Models/ApiCredential.php)). This is a coherent Fleetbase design, but it conflicts with Zapna's required tenant/outlet context and Postgres forced-RLS boundary; replacing one with the other would be a foundation rewrite, not an adapter.

Fleetbase's root README lists REST, sockets, webhooks, IAM, telematics, routing, and installable extensions ([README](https://github.com/fleetbase/fleetbase/blob/851f0512b0cbbb739ec1b5c676165dd7415600e2/README.md)). Those are useful capabilities to compare, but the root `api/app` is a shell around package-owned domains. A Zapna fork would inherit package/version/registry coupling as well as the platform itself.

### FleetOps and Navigator (rider logistics)

FleetOps is the relevant logistics domain rather than the three named repositories alone. The pinned monorepo contains dispatch/action capability schemas (including schedule, dispatch, cancel, optimize, import/export, assignment, and driver/fleet roles), orchestration engines, route/tracking providers, and regression tests ([FleetOps action schema](https://github.com/fleetbase/fleetops/blob/df0ed096c152a753daa39198bf73aaaba991af7f/server/src/Auth/Schemas/FleetOps.php), [orchestration directory](https://github.com/fleetbase/fleetops/tree/df0ed096c152a753daa39198bf73aaaba991af7f/server/src/Orchestration), [tracking directory](https://github.com/fleetbase/fleetops/tree/df0ed096c152a753daa39198bf73aaaba991af7f/server/src/Tracking), [tests](https://github.com/fleetbase/fleetops/tree/df0ed096c152a753daa39198bf73aaaba991af7f/server/tests)). It is a substantial feature reference, but it is not a bounded Go service or a generated OpenAPI contract that can be linked to Zapna by configuration.

Navigator is a native React Native app for Fleetbase drivers/agents. Its README lists order/route activity, QR scanning, digital signatures, photos, fuel reports, issue management, and chat ([README](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/README.md)). The package is React Native 0.86.0, depends on `@fleetbase/sdk`, Fleetbase Storefront types, SocketCluster, background geolocation, maps, notifications, secure keychain/MMKV, and has an Expo-free native toolchain ([package.json](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/package.json)). Its config and auth contexts initialize the Fleetbase host/key, use Fleetbase driver login/token flows, and switch organizations ([Fleetbase hook](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/src/hooks/use-fleetbase.ts), [auth context](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/src/contexts/AuthContext.tsx), [config context](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/src/contexts/ConfigContext.tsx)). That makes its screens and interaction patterns valuable references, but its SDK/network layer is not reusable without replacing the integration seam.

### Pallet (warehouse/inventory)

Pallet's own README describes an Ember frontend and PHP backend extension installed into Fleetbase ([README](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/README.md)). Its Composer and package manifests explicitly require Fleetbase core-api and FleetOps API ([Composer](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/composer.json), [Ember package](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/package.json)); `PalletServiceProvider` extends Fleetbase's provider and loads Fleetbase routes/migrations ([provider](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/server/src/Providers/PalletServiceProvider.php)).

Pallet mounts internal routes at `pallet/int/v1` behind `fleetbase.protected`, exposing CRUD/bulk-delete resources for warehouses, sections/aisles/racks/bins/docks, products, batches, inventories, suppliers, purchase/sales orders, audits, and stock adjustments ([routes](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/server/routes.php)). Migrations create `pallet_*` tables with `company_uuid` and foreign links to Fleetbase companies/entities/transactions/users and FleetOps places ([migrations](https://github.com/fleetbase/pallet/tree/9d87fc26fee41db9a7901b56599e4062f08e3ef9/server/migrations)). Inventory creation takes company/user from the Fleetbase session and creates inventory/batch records ([InventoryController.php](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/server/src/Http/Controllers/InventoryController.php)).

This is a useful warehouse vocabulary and screen checklist, but source inspection did not show Zapna-equivalent atomic order admission, stock commitment, or reservation semantics. Importing Pallet would therefore add Fleetbase's schema and tenancy without satisfying Zapna's stock authority invariants. The official documentation calls Pallet Beta and notes active development/advanced picking and barcode work ([Pallet docs](https://fleetbase.io/docs/pallet), [Pallet platform page](https://fleetbase.io/platform/pallet)).

### Customer Storefront boundary (not a candidate)

Fleetbase Storefront would be the missing customer commerce surface, but it is intentionally outside this decision. Its API README describes Fleetbase-coupled catalog, carts, checkout, customer auth, orders, fulfillment, and Stripe/QPay/COD integrations ([Storefront README](https://github.com/fleetbase/storefront/blob/86b61de21cd79d4b28e0cffaae4cb8c0e5ba7924/README.md)). The companion mobile app is AGPL and currently documents Stripe as its only gateway, with multi-vendor work in progress ([Storefront app README](https://github.com/fleetbase/storefront-app/blob/c021d32080438bd08188b809997a9911e4cb08cf/README.md)). None of this is needed for the rider/warehouse/backend decision, and adding it would introduce further Fleetbase coupling and a payment mismatch with Zapna's Razorpay direction.

## Workflow comparison

| Zapna need | Fleetbase evidence | Reuse decision |
|---|---|---|
| Rider accepts assigned order and follows route | FleetOps dispatch/assignment/orchestration/tracking plus Navigator order and navigation screens | **Workflow reference.** Reimplement against Zapna order/assignment APIs; do not port FleetOps's service or SocketCluster model. |
| Delivery activity timeline and status updates | Navigator README and order/driver management screens; FleetOps action schemas and order activity tests | **Extract behavior, not code.** Define Zapna status transitions and audit events first. |
| Proof of delivery (photo, signature, QR) | Navigator explicitly supports digital signatures, photos, QR and POD flows | **Good bounded UX reference.** Implement with Zapna generated client, object-storage policy, and audit/outbox rules. |
| Driver online/device/location state | Navigator auth/config contexts and FleetOps driver capabilities | **Reference only.** Zapna must own device credentials, consent/privacy, location cadence, and tenant/outlet authorization. |
| Warehouse locations and stock units | Pallet warehouses, bins, batches, inventories, stock transactions and adjustments | **Vocabulary/reference only.** Zapna's catalog/stock and Order Admission remain authoritative; no Pallet table import. |
| Picking/packing workflow | Pallet docs say fulfillment/picking/packing are capabilities but also call the product Beta and advanced picking/barcode features “coming soon” | **Do not treat as production-complete.** Implement the smallest Zapna picker workflow required by Phase 1. |
| Customer shopping/checkout | Storefront API/app | **Out of scope.** Customer app is being built by Zapna. |

## Maturity, tests, and maintenance signals

* Fleetbase root, core-api, FleetOps, and Navigator all have July 2026 commits in the pinned snapshot. The Fleetbase root has a broad release history, but its CI is primarily container/build/release automation; the root repository's example tests are not evidence that every installed extension is production-tested ([workflows](https://github.com/fleetbase/fleetbase/tree/851f0512b0cbbb739ec1b5c676165dd7415600e2/.github/workflows)).
* Navigator has a Jest script and one app test in the inspected tree, but its React Native CI workflow creates an environment and builds Android/iOS; the Jest invocation is commented as optional ([CI](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/.github/workflows/react-native-ci.yml)). The workflow uses Node 18 while the pinned package declares Node 20.19/22.13/24.3 or newer ([package](https://github.com/fleetbase/navigator-app/blob/36292d369f4a314381db21985a82526d9eaefef3/package.json)); this is a release-maintenance risk to validate before any fork.
* Pallet's last pinned commit and sole tag are from 2024-07-05. Its server CI runs Composer validation/lint, but the Pest unit-test step is explicitly commented out; Ember CI builds the addon and uses older Node/action versions ([server CI](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/.github/workflows/server.yml), [Ember CI](https://github.com/fleetbase/pallet/blob/9d87fc26fee41db9a7901b56599e4062f08e3ef9/.github/workflows/ember.yml)). This is consistent with the official Beta label and means Pallet should not be assumed to meet Zapna's stock-admission or warehouse-operational bar.
* The source trees contain many tests in FleetOps, but those tests validate Fleetbase's Laravel package boundaries and models. They cannot substitute for Zapna's Go, Postgres, RLS, generated-client, Razorpay, and mobile acceptance gates.

These are evidence signals, not a claim that the projects are unusable. They set the verification burden if Zapna were to depend on or fork them.

## Backend reuse options (including a sidecar)

The backend question is not binary. The following four shapes were evaluated against the pinned source and Zapna's authority rules.

| Shape | What is genuinely reusable | Integration cost / invariant risk | Assessment |
|---|---|---|---|
| **(a) Replace Zapna core with Fleetbase** | Fleetbase already bundles IAM, companies, orders, dispatch, routing, tracking, sockets, and extension loading. | Replaces Go, Postgres/RLS, generated OpenAPI clients, tenant/outlet context, idempotency/audit/outbox, and Razorpay-facing contracts; adds Laravel/MySQL/Redis/SocketCluster/registry operations and AGPL/FCL obligations. | **Reject.** This is a platform migration, not an accelerator for Phase 1. |
| **(b) Run a standalone forked Fleetbase logistics service** | FleetOps orchestration, assignment, route/tracking providers, and action capabilities are the strongest backend feature candidates ([orchestration](https://github.com/fleetbase/fleetops/tree/df0ed096c152a753daa39198bf73aaaba991af7f/server/src/Orchestration), [tracking](https://github.com/fleetbase/fleetops/tree/df0ed096c152a753daa39198bf73aaaba991af7f/server/src/Tracking), [actions](https://github.com/fleetbase/fleetops/blob/df0ed096c152a753daa39198bf73aaaba991af7f/server/src/Auth/Schemas/FleetOps.php)). | FleetOps is a Fleetbase Laravel package, not a deployable bounded service. A fork still depends on core-api models, company/session authorization, Fleetbase IDs/events, and package registry/versioning. Synchronizing Zapna orders, assignments, driver status, POD, retries, and deletion/consent across two authorities creates a distributed-saga and reconciliation burden. | **Reject for Phase 1.** Consider only after a future logistics-service spec defines ownership and an anti-corruption API. |
| **(c) Port a backend module/algorithm into Zapna Go** | Clean-room port of bounded ideas is feasible: action/capability matrix, route/waypoint sequencing heuristics, assignment constraints, tracking-provider adapter shape, POD/activity state vocabulary, and Pallet's bin/batch/pick/adjustment vocabulary. | Source code is PHP/Laravel/Eloquent and assumes Fleetbase session/company scopes; there is no checked-in OpenAPI contract. Porting implementation means translating behavior, tests, failure semantics, tenant checks, and observability into Go/Postgres/RLS. Direct code copying carries AGPL obligations. | **Preferred backend reuse path.** Write a Zapna-owned spec and tests first; port only bounded behavior, with Zapna order/stock remaining authoritative. |
| **(d) Narrow sidecar with Zapna authoritative order/stock** | Fleetbase could supply optional route optimization/tracking or an operator-facing experiment while Zapna owns catalog, stock commitments, order admission, payment, and customer/rider identity. | Needs a one-way/export contract, idempotent command/event mapping, identity and tenant translation, replay/dead-letter handling, freshness/timeout policy, and a hard rule that Fleetbase cannot mutate Zapna stock/order authority. Pallet itself is not a good sidecar for stock writes because its records are tied to Fleetbase companies/entities/transactions. Navigator can be a sidecar-like client only after its SDK/auth/socket seam is replaced. | **Potential future option, not Phase 1.** If pursued, make it an isolated integration with explicit failure/rollback evidence, not a hidden dependency. |

The genuinely reusable backend slices are therefore *behavioral* rather than drop-in packages:

* FleetOps's capability/action vocabulary and route/assignment/tracking concepts can seed Zapna specs, but Zapna must enforce its own tenant/outlet capabilities and audit events.
* FleetOps's orchestration engines can be studied for constraints and test cases. They should not be copied into the Phase 1 admission path, which intentionally avoids route optimization and 3PL complexity.
* Navigator's POD/activity/error workflow can define rider acceptance criteria; it is not a backend module because the app calls Fleetbase's SDK and API directly.
* Pallet's warehouse vocabulary (location hierarchy, batch/expiry, adjustment, pick/pack and audit) can inform a Zapna schema review. Pallet CRUD/controllers are not safe stock authority because they rely on Fleetbase sessions and company-linked foreign keys.

For any sidecar or port, Zapna should retain the “system of record” boundary: Zapna order admission creates the order and stock commitment; an optional logistics component receives a versioned assignment/export, returns status/POD/route results, and cannot commit or release Zapna stock. That boundary is the only reuse shape that can accelerate logistics without weakening V2-004/V2-026/V2-050 invariants.

## Comparison with Zapna's accepted foundations

Zapna's Phase 1 plan is one supermarket/one outlet: import CSV/XLSX, stage/map/approve, publish canonical catalog and fixed-pack stock, admit orders atomically, then picker and rider fulfillment. The workflow map and checklist are the authority for that scope ([Phase 1 workflow map](../specs/00-phase1-workflow-map.md), [Phase 1 checklist](../plans/single-supermarket-phase1-checklist.md)).

The accepted foundations are deliberately different:

* **V2-004:** Go API base with Postgres, tenant/outlet context, forced RLS, idempotency, audit, and webhook/outbox invariants ([foundation guide](../agent-guides/v2-foundation-spec-usage.md), [V2-004 plan](../plans/V2-004/V2-004-00-plan-index.md)).
* **V2-026:** auth, roles/capabilities, step-up/support recovery, and audit policy ([V2-026 plan](../plans/V2-026/V2-026-00-plan-index.md)).
* **V2-050:** `/v1` route lifecycle, OpenAPI as the API source, generated TypeScript clients, compatibility/drift gates, and mobile compatibility ([V2-050 plan](../plans/V2-050/V2-050-00-plan-index.md)).
* **V2-001:** repository/mobile paths and release/tooling constraints, with no product-domain behavior added under the infrastructure foundation ([V2-001 plan](../plans/V2-001-00-plan-index.md)).

The current Go module and API contracts are visible in [services/core/go.mod](../../services/core/go.mod), [OpenAPI contracts](../../packages/api-contracts/openapi), and [the generated TypeScript client](../../packages/api-client-ts). Postgres RLS is explicit in the V2-004 base migration ([migration](../../services/core/migrations/202606280001_v2_004_base_tables.sql)). These are not interchangeable with Fleetbase's Laravel session/company scopes.

## Decision matrix

| Option | Verdict | Why |
|---|---|---|
| Wholesale fork of Fleetbase + Navigator + Pallet | **Reject** | Would replace Zapna's Go/Postgres/RLS/generated-client foundations, add MySQL/Redis/SocketCluster/registry operations, inherit AGPL/FCL licensing, and still require payment, tenant/outlet, stock-admission, and mobile integration rewrites. |
| Fork only Fleetbase backend/platform surface | **Reject for Phase 1** | FleetOps/Pallet are package- and session-coupled; separating them is effectively a new product fork. No bounded API seam or OpenAPI contract was found. |
| Fork Navigator app surface | **Only as a later, clean-room reimplementation** | Screens and POD/navigation patterns are useful, but the app is Fleetbase SDK/API-key/SocketCluster coupled and AGPL/commercial-white-label licensed. Rebuild against Zapna's generated client after rider contracts stabilize. |
| Extract a generic UI/component | **Prefer reimplementation** | There is no independent UI package with Zapna-compatible data contracts; copying source still carries license and platform-coupling questions. Use behavior and interaction references, not code. |
| Use Fleetbase/FleetOps/Pallet as workflow reference | **Accept** | Product vocabulary, state/checklist ideas, and rider POD patterns can inform Zapna-owned specs without importing runtime or data authority. |

## Concrete recommendation for Zapna Phase 1

1. Keep V2-001, V2-004, V2-026, and V2-050 as the only infrastructure/auth/API authorities. Do not add Fleetbase MySQL, Redis, SocketCluster, Laravel Sanctum, company scopes, or Composer registry dependencies.
2. Finish the Zapna rider/picker slices against `@zapna/api-client-ts`: assigned-order list, explicit activity transitions, POD evidence, issue/failure capture, and operator-visible audit/outbox events. Use Navigator only as a checklist for the user journey.
3. Use Pallet as a warehouse vocabulary review: bin/location, batch/expiry, stock adjustment, pick/pack, and audit concepts. Reconcile each with Zapna's catalog/stock schemas and atomic Order Admission before writing a spec or migration. Do not copy Pallet's `pallet_*` tables or `company_uuid` model.
4. Defer FleetOps route optimization, multi-stop orchestration, telematics, and continuous background tracking unless a future accepted Zapna spec reopens them. Phase 1 explicitly excludes route optimization/3PL/live-tracking complexity.
5. If a future commercial decision requires a Navigator-derived product, obtain a written AGPL/FCL/white-label interpretation first, pin a revision, replace Fleetbase SDK/auth/socket seams, and run an independent security/privacy/production-readiness review. A copied mobile app is not a drop-in client.

**Bottom line:** Fleetbase is a strong reference for logistics workflows and Navigator is a credible source of rider UX ideas. Pallet is useful as a Beta warehouse feature checklist, not as a production warehouse authority. Zapna should build the bounded workflows natively on its existing Go/Postgres/RLS/OpenAPI foundations rather than forking the Fleetbase stack.
