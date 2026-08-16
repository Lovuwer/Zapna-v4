# Inventory and shopfloor fork-candidate review

## Scope and pinned upstream

This is a primary-source review of the current upstream repositories that were
identified as “InvenTree Mobile” and “OCA Shopfloor”. The review was performed
on 2026-08-03. No production code is changed by this research. The revisions
below are the revisions to use if a future experiment needs to reproduce the
assessment:

| Candidate | Pinned revision | What is actually pinned |
| --- | --- | --- |
| [InvenTree Mobile](https://github.com/inventree/inventree-app/tree/73b8de565a6ec8a959ff4bb3b2160576fde89940) | `master@73b8de565a6ec8a959ff4bb3b2160576fde89940` | Flutter companion app; MIT ([README](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/README.md), [LICENSE](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/LICENSE)) |
| InvenTree backend (compatibility reference only) | `master@5e9a840e41c51264b642f6089e018c174bd83912` | Django/DRF server required by the app ([README](https://raw.githubusercontent.com/inventree/InvenTree/5e9a840e41c51264b642f6089e018c174bd83912/README.md)) |
| [OCA stock-logistics-shopfloor](https://github.com/OCA/stock-logistics-shopfloor/tree/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc) | `18.0@7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc` | Odoo stock/picking scenarios; repository root AGPL-3 and module licenses in manifests ([README](https://raw.githubusercontent.com/OCA/stock-logistics-shopfloor/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc/README.md)) |
| [OCA shopfloor-app](https://github.com/OCA/shopfloor-app/tree/84f9ef8f776797ed390ca543fa04b4ece5588375) | `18.0@84f9ef8f776797ed390ca543fa04b4ece5588375` | Split `shopfloor_base`/mobile frontend/auth modules; per-module LGPL-3/AGPL-3 ([README](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/README.md)) |

The OCA pin is intentionally two repositories: the scenarios depend on
`shopfloor_base` and `shopfloor_mobile_base`, while those base modules now live
in `shopfloor-app`. A checkout of only `stock-logistics-shopfloor` is therefore
not a runnable Shopfloor candidate.

## Decision

Neither candidate is a drop-in replacement for Zapna's inventory authority,
backend, or picker application. Both encode a complete foreign server contract
(Django or Odoo), foreign identity and authorization, and foreign stock
records. The backend alternatives are evaluated explicitly below; the key
constraint is that a production design must not create a second source of truth
for quantity, allocation, lot/serial state, or picking completion.

Recommended disposition:

* **Workflow reference:** use both projects to seed Zapna-owned picker and
  barcode requirements. OCA is especially valuable for the state-machine and
  exception flows; InvenTree is useful for compact mobile barcode and stock
  screens.
* **Code fork:** no wholesale fork. At most, consider an isolated MIT InvenTree
  UI fragment or an LGPL OCA mobile-base fragment only after provenance,
  dependency, security, and Expo compatibility review. Port it to Zapna's
  generated client; do not retain its API/model layer.
* **Production runtime dependency:** not recommended for the current Phase 1
  architecture. Do not add InvenTree/Django, Odoo, `base_rest`, OCA components,
  API-key auth, or either project's database schema without an explicit platform
  pivot and authority/migration plan.

This answers the practical question for the customer grocery app: a picker
operator may copy the *interaction ideas*, but the Go/Postgres/RLS service and
the Expo picker app remain the only inventory authority and client foundation.

## Explicit backend-reuse evaluation

The question is not whether either backend has useful warehouse behavior; both
do. The question is whether that behavior accelerates Zapna more than it costs
in authority, contract, deployment, and license integration. InvenTree's
server is a Python/Django/DRF stock system ([backend README](https://raw.githubusercontent.com/inventree/InvenTree/5e9a840e41c51264b642f6089e018c174bd83912/README.md)); OCA Shopfloor is an Odoo module family whose services operate on Odoo stock/picking ORM records ([scenario manifest](https://raw.githubusercontent.com/OCA/stock-logistics-shopfloor/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc/shopfloor/__manifest__.py), [base service](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_base/services/service.py)).

| Backend reuse path | Likely acceleration | Integration and authority cost | Decision for Zapna |
| --- | --- | --- | --- |
| **Wholesale authority replacement — InvenTree server** | Immediate stock-item, location, receive/count/transfer and order APIs; mobile app already exercises them. | Replaces the Go/Postgres/RLS core, generated OpenAPI clients, V2-004/026/050 auth/versioning, and Zapna's canonical catalog/import/approval/publish lineage. Requires migrating data and rewriting the customer/picker apps to Django REST semantics. | **Reject for current scope.** Consider only if Zapna explicitly chooses a platform pivot with a migration, tenant/RLS, and license/operations plan. |
| **Wholesale authority replacement — Odoo + OCA Shopfloor** | Broadest ready-made warehouse behavior: reservations, packages/lots, cluster/zone picking, checkout, backorders, returns, and Odoo transaction semantics. | Odoo plus a large OCA dependency graph becomes the system of record; the mobile API is Vue/Odoo REST with API-key and profile headers, not Zapna's generated client/auth. OCA scenario modules are AGPL-3 and v18 migration status is mixed. | **Reject for current scope.** It could accelerate a separate Odoo product, but not the existing Zapna Go/RLS product without abandoning its foundations. |
| **Sidecar with live synchronization** (either backend) | Could expose mature operator workflows while Zapna customer features continue in parallel; useful for a short warehouse pilot. | Every stock mutation needs a direction, idempotency key, conflict policy, reservation ownership, SKU/location/lot mapping, audit trail, tenant isolation, failure replay, and reconciliation. A write-capable sidecar is a second inventory authority even if Zapna remains the “master” on paper. | **Do not use as a production dependency.** A read-only shadow or disposable local demo can be time-boxed, but it must not accept live writes or gate Zapna checkout/import/publish. |
| **Selective backend logic, fixtures, and tests** | High-value behavior can be captured quickly: scan-context transitions, quantity/UoM rules, shortage/backorder/return cases, package/lot constraints, and stock-control edge cases. OCA's scenario tests and InvenTree's API/barcode tests provide concrete cases. | Rewriting behavior against Zapna commands still requires domain mapping and concurrency/idempotency tests. Copying OCA AGPL implementation code creates license obligations; copying InvenTree MIT code requires notices and dependency/secret review. | **Preferred.** Port requirements and restated test vectors into Go/API/mobile tests; use a disposable upstream instance only as a reference oracle. Keep no upstream runtime or database in production. |

This makes backend reuse an explicit trade-off rather than an automatic “no.”
The only option with a favorable acceleration-to-integration ratio for the
current customer-app build is selective behavior/test porting. A local Odoo or
InvenTree instance may be useful to compare expected transitions while a Zapna
implementation is developed, but it must remain non-authoritative and outside
the deployed request path.

## InvenTree Mobile findings

### Stack and coupling

The upstream README describes a native Android/iOS Flutter companion app for
the InvenTree stock-management system ([README](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/README.md)). The pinned manifest is Dart 3.8,
Flutter/FVM, and a large native plugin set including `mobile_scanner`, camera,
`http`, `flutter_secure_storage`, Sentry, image/file pickers, and `sembast`
([pubspec.yaml](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/pubspec.yaml), [build instructions](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/BUILDING.md)). Zapna's picker is
Expo SDK 56/React Native 0.85 with the workspace-generated TypeScript client
([picker manifest](../../apps/picker-app/package.json)); this is a porting
project, not a drop-in mobile fork.

`lib/api.dart` is a hand-written REST client. It negotiates an InvenTree API
version, logs in with username/password to obtain a server token, and sends
`Authorization: Token ...` to a user-selected `/api/` server
([api.dart](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/api.dart)). The app consequently
requires the matching InvenTree Django/DRF endpoint set; it is not a generic
barcode client that can be pointed at Zapna's OpenAPI routes.

### Useful picker/barcode workflows

The app has a real barcode camera and keyboard-wedge path, with context
handlers that post a scanned value to the server's `barcode/` endpoint
([barcode handler](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/barcode/handler.dart), [barcode routing](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/barcode/barcode.dart)). The server-side match can resolve parts,
stock items, locations, orders, build orders, and transfers. This is a good
source of interaction requirements (scan feedback, unknown-code handling,
contextual routing, and repeated scans), not reusable Zapna API code.

The stock models expose count, add, remove, and transfer operations, while
purchase, sales, and transfer-order models expose receive, allocate, ship, and
state-transition flows ([stock model](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/inventree/stock.dart), [purchase order](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/inventree/purchase_order.dart), [sales order](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/inventree/sales_order.dart), [transfer order](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/inventree/transfer_order.dart)). Translate these into Zapna acceptance cases only after mapping them to canonical catalog/stock and picker contracts.

### Offline, data model, and tests

`sembast` stores local profiles/preferences and secure storage stores the API
token. The API implementation retries a failed network request, but inventory
reads and mutations are HTTP calls; there is no durable offline mutation queue,
replay protocol, or conflict/idempotency model. Image caching is network cache,
not stock state. The data wrappers assume InvenTree integer IDs, nested detail
JSON, parts, locations, lots/serials, and stock-item quantities. They have no
Zapna tenant/outlet RLS boundary or import/approval/publish lineage.

The test workflow runs Flutter analysis/tests against a freshly cloned InvenTree
server and fixture database ([CI](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/.github/workflows/ci.yaml)); barcode and API tests are useful behavioral references. That CI setup also demonstrates the
backend coupling and does not provide a pinned, Zapna-compatible generated
client.

### InvenTree fork conclusion

MIT permits a properly attributed isolated copy ([LICENSE](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/LICENSE)), but copying the app wholesale would copy the Flutter architecture,
InvenTree model assumptions, token auth, and a second inventory server. Treat
it as workflow/reference material. If a small UI fragment is ever ported,
retain the MIT notice and all dependency notices, remove hosted configuration
and Sentry/credential material, and write Zapna client tests before merge.

## OCA Shopfloor findings

### What is in the split repositories

The stock repository describes barcode applications for warehouse operators,
with cluster/zone picking, checkout/packing, delivery, location-content
transfer, reception, and related scenarios ([description](https://raw.githubusercontent.com/OCA/stock-logistics-shopfloor/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc/shopfloor/readme/DESCRIPTION.md)). It warns that v18 scenarios are being migrated one-by-one and that the availability checklist is not complete. The scenario module is Beta,
AGPL-3, and depends on Odoo stock/picking plus many OCA modules
([manifest](https://raw.githubusercontent.com/OCA/stock-logistics-shopfloor/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc/shopfloor/__manifest__.py)).

The split `shopfloor-app` repository supplies the base app, profiles/menus,
REST route registration, and Vue/Vuetify mobile frontend. `shopfloor_base` is
LGPL-3 and depends on OCA `base_rest`, `component`, `jsonifier`, sparse fields,
and route handling ([manifest](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_base/__manifest__.py)). The
base model creates Odoo `shopfloor.app`, profile, menu, and scenario records
and dynamic `/shopfloor/api/` routes ([app model](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_base/models/shopfloor_app.py)).

### Useful stock-control workflows

The OCA scenarios are the stronger workflow reference. They model scanning a
location, product, lot, package, or transfer; setting source/destination;
recording picked quantities; handling reservations and stock issues; validating
done moves; creating backorders/returns; and packing or shipping a delivery.
The frontend receives a `next_state`/data/message/popup response envelope while
the Odoo service owns the transaction and validation
([base service](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_base/services/service.py)). These cases should become Zapna picker acceptance tests for
quantity/rounding, lot/serial, package, shortage, backorder, and retry behavior.

### API, auth, offline, and model mismatch

The Vue client calls Odoo REST endpoints with `fetch`; it has no generated
TypeScript/OpenAPI client. The API-key extension sends a static `API-KEY`
header ([transport](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_mobile_base/static/src/services/odoo.esm.js), [auth](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_mobile_base_auth_api_key/static/src/login.esm.js)). The base app caches profile/configuration and language in browser storage, but operational calls remain network `GET`/`POST`; there is no offline mutation queue or replay/idempotency contract ([mobile bootstrap](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_mobile_base/static/src/main.esm.js)). It requires an Odoo instance reachable from the device ([mobile description](https://raw.githubusercontent.com/OCA/stock-logistics-shopfloor/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc/shopfloor_mobile/readme/DESCRIPTION.md)).

The backend assumes Odoo ORM records (`stock.picking`, `stock.move.line`,
`stock.quant`, locations, packages, lots, operation types, UoMs, and Odoo
states/permissions). Odoo transactions, not Zapna's Go service, own stock
quantity and reservation. There is no Zapna tenant/outlet RLS or canonical
catalog/import lineage.

OCA's Odoo 18 CI and extensive scenario tests are valuable evidence of tested
warehouse behavior, but module maturity is mixed (Beta/Alpha and the v18
migration warning) and the dependency graph is large. The repository root is
AGPL-3; manifests state that individual modules can differ. In the split repo,
the base/mobile/auth modules are LGPL-3 while scenario and example modules are
AGPL-3 ([module table and license note](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/README.md)).

### OCA fork conclusion

Do not fork OCA Shopfloor into Zapna's backend or picker. AGPL scenario code
would impose source/distribution obligations and would import an Odoo stock
authority; even the LGPL mobile base is a Vue2/Vuetify web client bound to Odoo
routes and API-key auth. A legally isolated LGPL fragment could be a UI
porting reference, but reimplementing the client and auth against Zapna is
likely less work and safer than preserving the foreign runtime boundary.

## Zapna fit and reuse matrix

Zapna's existing picker manifest selects Expo SDK 56/React Native 0.85 and the
workspace `@zapna/api-client-ts` generated client ([picker manifest](../../apps/picker-app/package.json)). The accepted V2 foundations and Phase 1
upload/import/validate/approve/publish path remain authoritative (see
[V2-001](../../specs/V2-001-repo-infrastructure-phase-0-scaffold.md),
[V2-004](../../specs/V2-004-storefront-api-base-scaffold.md),
[V2-050](../../specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md),
[picker/device workflow](../specs/V2-016-picker-expo-app-device-pairing-picking-substitution-and-handoff.md)).

| Upstream asset | Zapna disposition |
| --- | --- |
| InvenTree scan overlay, camera/wedge ergonomics, unknown-code feedback | **Workflow reference; reimplement in Expo** |
| InvenTree count/add/remove/transfer and order receive/allocate/ship screens | **Acceptance criteria; map to Zapna stock/picking commands** |
| OCA scan-context handlers and `next_state` scenario transitions | **Strong workflow reference; encode in Zapna picker spec/state model** |
| OCA shortage, reservation, package/lot, backorder, return, and stock-issue cases | **Derive focused Go/API/mobile tests** |
| InvenTree MIT UI fragment | **Possible isolated port only**, with notices, secret scan, and generated-client rewrite |
| OCA LGPL mobile-base fragment | **Possible isolated visual/code reference only**, after legal review; no Odoo transport/auth |
| OCA AGPL scenarios/backend, InvenTree API/model/client, API-key auth | **Reject as code/runtime dependency** |

The implementation rule is simple: a scan may resolve a Zapna SKU/location or
picker task, and a pick/adjust/transfer mutation must be committed by Zapna's
Go/Postgres/RLS service. If an upstream adapter is ever used to import source
stock, it must terminate in the existing canonical upload/import/validate/
approve/publish pipeline; it must never maintain a parallel live quantity store.

## License, security, and maintenance obligations

* Preserve InvenTree's MIT copyright and permission notice for any copied code,
  and preserve notices for every Dart/native dependency.
* Treat OCA module licenses individually. AGPL scenario/backend code is not a
  safe dependency of Zapna's Go/Expo services; LGPL code still requires license
  notices and compliant modification/linking boundaries. Obtain legal review
  before distributing any derivative.
* Do not copy API keys, hosted endpoints, Sentry DSNs, or test credentials from
  either tree. Run secret and dependency-license scans on any proposed
  component.
* Pin source commits in an experiment and record the exact subtree and notices;
  do not track moving `master`/`18.0` branches as a package dependency.

## Safe next step

1. Convert the OCA and InvenTree workflows into a Zapna-owned matrix: scan
   location/product/lot/package, pick quantity, shortage, reservation,
   backorder, transfer, receive, and cycle-count correction.
2. Implement one thin Expo picker slice using `@zapna/api-client-ts`, V2-026
   auth/session behavior, and Zapna's Go idempotency/RLS commands. Do not add an
   Odoo or InvenTree service to make the prototype work.
3. Add focused API and mobile tests for duplicate scans, concurrent picks,
   offline/retry behavior (if the picker requires it), tenant/outlet scope,
   UoM/rounding, lot/serial rules, and audit events.
4. Revisit code reuse only for a named MIT/LGPL file after the provenance,
   license, secret, accessibility, and Expo compatibility checks pass.

## Primary sources

* [InvenTree Mobile pinned tree](https://github.com/inventree/inventree-app/tree/73b8de565a6ec8a959ff4bb3b2160576fde89940), [API client](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/api.dart), [barcode handler](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/barcode/handler.dart), [stock model](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/lib/inventree/stock.dart), [CI](https://raw.githubusercontent.com/inventree/inventree-app/73b8de565a6ec8a959ff4bb3b2160576fde89940/.github/workflows/ci.yaml)
* [OCA scenario pinned tree](https://github.com/OCA/stock-logistics-shopfloor/tree/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc), [scenario description](https://raw.githubusercontent.com/OCA/stock-logistics-shopfloor/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc/shopfloor/readme/DESCRIPTION.md), [scenario manifest](https://raw.githubusercontent.com/OCA/stock-logistics-shopfloor/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc/shopfloor/__manifest__.py)
* [OCA split base/mobile pinned tree](https://github.com/OCA/shopfloor-app/tree/84f9ef8f776797ed390ca543fa04b4ece5588375), [base manifest](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_base/__manifest__.py), [REST service](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_base/services/service.py), [mobile transport](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_mobile_base/static/src/services/odoo.esm.js), [API-key auth](https://raw.githubusercontent.com/OCA/shopfloor-app/84f9ef8f776797ed390ca543fa04b4ece5588375/shopfloor_mobile_base_auth_api_key/static/src/login.esm.js)
