# Open-source fork viability for Zapna

## Decision

Zapna should not be rebuilt as a fork of any one candidate. Backend reuse is
still in scope, but it must be evaluated per bounded capability rather than
accepted or rejected as one monolith. The repository already owns Go services,
PostgreSQL/RLS, catalog import and mapping, order lifecycle, payments,
authentication, idempotency, and generated API clients. Replacing all of that
with Fleetbase, Odoo, InvenTree, or Enatega would discard completed work.

The useful path is selective acceleration:

- Keep the Zapna backend and operator dashboard.
- Build the customer grocery app as planned.
- Use Fleetbase Navigator and Enatega Rider as rider-workflow references.
- Use InvenTree Mobile and OCA Shopfloor as picker/barcode workflow references.
- Port bounded backend behavior and test cases where they save work.
- Consider Fleetbase/FleetOps as a later isolated delivery subsystem if the
  integration and license decision is cheaper than building dispatch,
  tracking, routing, and proof-of-delivery services in Zapna.
- Reimplement selected interactions in Zapna's existing Expo apps against the
  Zapna-generated TypeScript client.

This is not a claim that the source cannot legally or technically be forked.
Most of it can be forked subject to its license. It is a conclusion that a
wholesale platform fork does not reduce Zapna's remaining work.

## Current Zapna boundary

At review time, Zapna's core already has owned packages for catalog,
catalog import, upload, parsing, mapping, commercial configuration, orders,
fulfilment windows, payments, authorization, idempotency, tenant scope, jobs,
and observability. The picker and rider apps, by contrast, are thin Expo 56 /
React Native 0.85 surfaces using `@zapna/api-client-ts`.

That makes mobile workflow implementation the reuse opportunity. A second
backend, persistence model, or stock authority is not.

## Candidate decisions

| Candidate | Can it be forked? | Zapna decision | Useful part |
|---|---|---|---|
| Fleetbase core/FleetOps | Yes, under AGPL-3.0 or a commercial Fleetbase license | **Conditional backend candidate for a separate delivery bounded context; not a Zapna-core replacement** | Dispatch, assignment, routing, tracking, drivers, delivery activity and proof |
| Fleetbase Navigator | Yes, AGPL-3.0 | **Conditional rider donor; do not drop in** | Driver jobs, navigation, proof-of-delivery, photos, signatures, QR scanning, location, chat |
| Fleetbase Pallet | Technically yes, but its license metadata is inconsistent and it requires Fleetbase | **Reject as Zapna inventory foundation** | Warehouse information architecture only |
| Enatega Multivendor | Yes, the published frontends are MIT; its backend is proprietary | **Use only as rider/store UX donor** | Expo rider screens, status presentation, maps, notifications |
| InvenTree server + Mobile | Yes, MIT | **Reference and test-oracle candidate; not a current live authority** | Barcode/scanner UX, stock lookup, stock adjustment behavior and test vectors |
| OCA Shopfloor/Odoo | Yes, subject to per-module licenses; scenario repositories are AGPL | **Reference and test-oracle candidate; production fork only after an explicit WMS platform pivot** | Cluster/zone picking, packing, delivery, stock-move and barcode scenarios |
| CarGator | Accessible mirrors claim MIT/ISC, but source authority and maintenance are weak | **Skip as a dependency; limited dispatch reference** | Generic place/track/cancel order bridge, sockets, driver assignment |

## Backend acceleration decision

Backend reuse was evaluated in four forms:

| Reuse form | Result |
|---|---|
| Replace the Zapna core with an upstream backend | **No.** Rewriting completed catalog/import/order/payment/auth/RLS foundations costs more than it saves. |
| Run Fleetbase/FleetOps as a separate delivery service | **Potentially yes, later.** This is the only serious ready-made backend candidate. Zapna can remain the grocery order/stock/payment authority while Fleetbase owns delivery jobs, drivers, routes, tracking, and proof. |
| Run InvenTree or Odoo as a live warehouse sidecar | **Not currently a speed win.** Both want to own inventory and picking state, so safe synchronization, replay, conflict handling, and reconciliation become a substantial new system. |
| Port bounded backend behavior/tests into Zapna | **Yes.** Port assignment rules, activity/POD states, scan state machines, shortage/backorder cases, batch/expiry vocabulary, and test vectors into Go/PostgreSQL without importing foreign persistence or auth. |
| Fork CarGator's Node backend | **No.** Its generic delivery bridge is small, but stale mirrors, uncertain provenance, security debt, weak tests, Mongo/Redis/socket operations, and repair work erase the apparent shortcut. |

The safe Fleetbase service boundary would be:

`Zapna admitted order → versioned delivery request → Fleetbase delivery job → status/POD facts → Zapna`

Fleetbase must not modify catalog, available stock, payment, or the commercial
order. The adapter requires idempotent export, tenant/identity mapping,
replay/dead-letter handling, webhook authentication, timeout/fallback policy,
and reconciliation. This can accelerate a later logistics milestone because
FleetOps already contains substantial dispatch/tracking behavior, but it is not
free integration.

## Why Fleetbase is not a shortcut

[Fleetbase](https://github.com/fleetbase/fleetbase) is a real logistics
platform, but its core is a PHP-based operating system with its own API,
console, IAM, order model, data model, sockets, extensions, and deployment
stack. Adopting it as Zapna's foundation would be a platform migration, not a
fork-and-reskin exercise. It would still not supply Zapna's fresh-produce
import, Gemini mapping, approval/publish rules, PostgreSQL RLS model, generated
Zapna clients, or Razorpay path.

Fleetbase also uses dual licensing. Its repository describes AGPL network
source-disclosure obligations and a paid commercial license for deployments
that do not want those obligations. This requires an explicit product and
license decision before copying Fleetbase code into a proprietary Zapna
surface.

[Navigator](https://github.com/fleetbase/navigator-app) is the strongest
individual donor in the list. It is React Native and already implements
driver-oriented jobs, routing, QR scanning, signatures, photos, status
updates, and communication. However, it is a bare React Native CLI app,
AGPL-licensed, and designed around Fleetbase API keys and the Fleetbase API.
A Zapna fork would need to:

1. Remove the Fleetbase SDK, API, authentication, and data models.
2. Replace them with V2-026 authentication and `@zapna/api-client-ts`.
3. Port or reconcile native background-location and map dependencies with
   Zapna's Expo 56 architecture.
4. Map every driver transition to Zapna-owned order/fulfilment commands.
5. Preserve offline, retry, privacy, and proof-of-delivery behavior under
   Zapna's contracts.

That is feasible, but it is still a deliberate rider-app port. Pairing
Navigator with an isolated Fleetbase/FleetOps delivery service reduces the
amount of client API replacement, while increasing backend integration and
operational work. If Zapna is not
prepared to publish the derivative rider source under AGPL, use Navigator only
as a behavioral/design reference or obtain suitable commercial licensing.

[Pallet](https://github.com/fleetbase/pallet) is not a standalone warehouse
system. Its documented installation requires Fleetbase core and FleetOps, and
the frontend/backend use Ember and PHP. Fleetbase's own roadmap marked Pallet
as in development in 2026. The repository page labels the license AGPL while
the README says MIT, so it must be treated as unresolved/AGPL until clarified.
It would duplicate Zapna's stock authority and should not be forked into the
current architecture.

## InvenTree and OCA Shopfloor

[InvenTree Mobile](https://github.com/inventree/inventree-app) is an
MIT-licensed Flutter companion to the separate InvenTree stock-management
server. Forking it directly means either keeping Flutter beside Zapna's Expo
fleet or rewriting its InvenTree REST/model adapter for Zapna. It does not
provide a general offline stock engine that can simply be detached. Its main
value is the scanner, lookup, stock-count, transfer, and adjustment UX.

The efficient route is to reproduce those proven interactions in
`apps/picker-app`, using Expo camera/scanner capabilities and Zapna's generated
client. Do not copy InvenTree's identifiers, stock model, token semantics, or
server assumptions.

[OCA Shopfloor](https://github.com/OCA/wms) contains mature warehouse
scenarios, including operator barcode flows and picking/packing patterns.
Those scenarios sit on Odoo's Python ORM, stock models, module graph, and
workflow authority. Forking them would introduce Odoo and a second inventory
authority, explicitly conflicting with Zapna's accepted direction.

Treat Shopfloor scenarios as requirements and acceptance-test sources:

- scan location, item, lot, or package;
- prevent wrong-item and wrong-location actions;
- support quantity/weight confirmation;
- define cluster and zone picking;
- handle substitutions, shortages, damaged stock, and retry;
- retain an auditable order-to-pick-to-pack state trail.

Implement those behaviors in Zapna-owned Go/PostgreSQL APIs and the Expo picker
app. Disposable InvenTree/Odoo instances can be used as behavioral reference
oracles while deriving fixtures and tests. A live production fork only becomes
reasonable if Zapna deliberately delegates warehouse execution to an external
WMS and accepts the synchronization and operational burden.

## Enatega and CarGator after excluding the customer app

[Enatega Multivendor](https://github.com/enatega/food-delivery-multivendor)
publishes a broad set of MIT frontends, including Expo rider and store apps.
Its backend/API is proprietary, and the frontends are tightly built around its
hosted GraphQL/Mongo contract. Since Zapna's customer app is being built
separately, Enatega's remaining value is rider/store information architecture,
maps, order-status presentation, notifications, and a few component-level
ideas. Navigator is the deeper rider reference; Enatega is the easier
license-compatible visual donor.

CarGator is a small ride-booking stack rather than grocery fulfilment software.
The original organization, mirrors, and current authoritative source are not
clear enough to justify a dependency, and activity is much weaker than the
other candidates. Its driver/rider patterns are already covered more fully by
Navigator and Enatega. Do not spend integration time on it.

## Recommended implementation use

### Rider app

Use Navigator as the workflow baseline and Enatega Rider as the Expo/UI
comparison. Write a Zapna-owned rider specification first, then implement the
minimum screens and transitions directly in `apps/rider-app`.

Do not transplant Fleetbase order state, API keys, socket contracts, routing
authority, or persistence. The first slice should be assignment list/detail,
accept/reject where Zapna permits it, pickup proof, delivery proof, status
updates, location permission/privacy, retry, and operator-visible failure.

### Picker app

Use OCA Shopfloor for workflow coverage and InvenTree Mobile for scanner
interaction design. Implement directly in `apps/picker-app` against
Zapna-owned picking/reservation APIs. Do not adopt Odoo or InvenTree servers.

The first slice should cover pick-list retrieval, item/location scan,
quantity/weight confirmation, shortage/substitution escalation, pack
completion, deterministic retry, and operator-visible exceptions.

### Backend

Keep Zapna's Go/PostgreSQL commerce core. Port bounded upstream behavior and
tests where helpful. Add the missing rider and picker commands, facts, read
models, and generated API operations required by those apps.

For delivery, compare two implementation estimates before committing:

1. native Zapna assignment/tracking/POD modules; and
2. an isolated Fleetbase/FleetOps deployment plus the Zapna anti-corruption
   adapter and Navigator licensing/port.

For warehouse execution, native Zapna work is currently the faster path.
InvenTree/Odoo can remain disposable reference systems unless a future platform
decision explicitly makes one the WMS authority.

## Bottom line

The repos contain interaction design plus some valuable backend behavior.
The fastest safe plan is:

1. **Do not fork a complete platform into the main Zapna core.**
2. **Port concepts and selected permissively licensed components into Zapna's
   rider and picker Expo apps.**
3. **Port useful backend rules/test vectors into Go where that is cheaper.**
4. **Treat Fleetbase/FleetOps + Navigator as the sole credible full-stack
   logistics fork option, isolated behind a Zapna-owned delivery contract.**
5. **Use a true Fleetbase/Navigator fork only if the integration estimate and
   AGPL/commercial license decision beat a native implementation.**
6. **Skip Pallet and CarGator as foundations; keep InvenTree/OCA as references
   or disposable test oracles unless Zapna explicitly pivots to an external
   WMS.**

## Primary sources and pinned revisions

- Fleetbase core:
  [`851f0512b0cbbb739ec1b5c676165dd7415600e2`](https://github.com/fleetbase/fleetbase/tree/851f0512b0cbbb739ec1b5c676165dd7415600e2)
- Fleetbase Navigator:
  [`36292d369f4a314381db21985a82526d9eaefef3`](https://github.com/fleetbase/navigator-app/tree/36292d369f4a314381db21985a82526d9eaefef3)
- Fleetbase Pallet:
  [`9d87fc26fee41db9a7901b56599e4062f08e3ef9`](https://github.com/fleetbase/pallet/tree/9d87fc26fee41db9a7901b56599e4062f08e3ef9)
- Enatega Multivendor:
  [`7bbfbcc73946cb2698b98f036c3d20ee44b6654b`](https://github.com/enatega/food-delivery-multivendor/tree/7bbfbcc73946cb2698b98f036c3d20ee44b6654b)
- InvenTree Mobile:
  [`73b8de565a6ec8a959ff4bb3b2160576fde89940`](https://github.com/inventree/inventree-app/tree/73b8de565a6ec8a959ff4bb3b2160576fde89940)
- OCA Shopfloor backend scenario modules:
  [`7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc`](https://github.com/OCA/stock-logistics-shopfloor/tree/7b0c1d39594fff3c5c9a9197cf934f0caf93ddcc)
- OCA Shopfloor mobile/web app:
  [`84f9ef8f776797ed390ca543fa04b4ece5588375`](https://github.com/OCA/shopfloor-app/tree/84f9ef8f776797ed390ca543fa04b4ece5588375)

This report is an engineering recommendation, not legal advice. Any code copy
still requires file-level license, attribution, dependency, and secret review.
