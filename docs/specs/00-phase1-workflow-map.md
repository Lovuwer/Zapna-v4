# Phase 1 Workflow And Authority Map

- **Status:** Accepted specification routing; implementation remains governed by
  each owning specification and reviewed execution capsule.
- **Updated:** 2026-08-03
- **Canonical specifications:** `docs/specs`

## Product Boundary

Phase 1 supports multiple independent supermarket tenants. Each supermarket has
exactly one owner-bound store/outlet. Chains, multiple outlets under one
supermarket, cross-supermarket worker pools, cross-store carts, and overlapping
active service areas remain outside this milestone.

Zapna owns every commerce authority and every user-facing application. A private
FleetOps/VROOM subsystem may compute assignments, grouped routes, and tracking
projections, but it cannot become an authority for customers, identity,
catalog, stock, orders, payments, delivery state, or application APIs.

## End-To-End Workflow

```mermaid
flowchart TD
  REG["Owner self-registers supermarket"] --> ACT["Zapna activates one outlet and exclusive radius"]
  ACT --> UP["Upload ordinary or fresh-produce workbook"]
  UP --> PARSE["Scan, parse, and immutably stage rows"]
  PARSE --> MAP["Deterministic/Gemini mapping against current taxonomy"]
  MAP --> REVIEW["Operator reviews, validates, and approves"]
  REVIEW --> PUB["Atomic publish to Zapna catalog and stock"]
  PUB --> DISC["Customer address resolves zero or one supermarket"]
  DISC --> CART["One saved cart for the resolved supermarket"]
  CART --> ORDER["Atomic COD order, stock commitment, and capacity booking"]
  ORDER --> PICK["Picker claims, scans, resolves, packs, and hands off"]
  PICK --> LOG["Core releases a versioned logistics command"]
  LOG --> FLEET["Private FleetOps assignment, grouping, and VROOM route"]
  FLEET --> ACCEPT["Core validates and accepts versioned logistics facts"]
  ACCEPT --> RIDE["Rider follows route, tracks, records POD/COD, failure or return"]
  RIDE --> OPS["Operator dashboard observes canonical Core state"]
```

The same retained hosted stack must prove this workflow through public/generated
clients and persisted side effects. Direct database fixture handoffs between
implemented slices are not integration evidence.

## Canonical Authority Rules

- V2-074 owns supermarket onboarding, the one-outlet invariant, activation
  lifecycle, and serialization of exclusive service-area activation.
- V2-014 owns serviceability geometry and decisions. An address is eligible only
  inside a radius. Two active radii may touch but must not overlap; the exact
  shared boundary is unserved.
- V2-024 owns published listings, prices, stock reads, and the platform master
  taxonomy. The taxonomy has exactly two levels and stable IDs. Inactive
  categories remain visible as empty navigation entries but cannot receive new
  mappings or listings.
- V2-029/V2-033 own upload, scan, parse, immutable import kind, staging, and raw
  evidence. They never publish catalog or stock.
- V2-035 produces advisory mappings only. Gemini receives the current active
  taxonomy snapshot and may return only IDs from it.
- V2-025 alone validates, approves, revalidates the taxonomy snapshot, and
  atomically applies an import to V2-024.
- V2-067 owns global customer profile/address facts and resolution context.
  V2-068 owns one saved cart per `(customer, supermarket)` and atomic order
  admission. Switching address selects another saved cart; it never copies or
  mixes lines.
- V2-003 owns lifecycle decisions. V2-016 owns picker commands/facts. V2-028
  owns delivery tasks. V2-015 owns the rider adapter. V2-013 is an operator
  adapter. None is a second order authority.
- V2-059 owns substitution permission and catalog-approved candidate bounds.
  `substitution_allowed` is chosen at checkout. No live customer approval is
  required during picking.
- Picker-recorded `picked_weight_g` is a positive integer fulfillment fact only in this
  milestone. It has no tolerance engine and does not reprice, refund, or mutate
  the payment amount.
- V2-012 alone performs Razorpay I/O. COD is the usable milestone path:
  `CollectCOD -> ConfirmCashHandover`. There is no rider wallet, payout, or
  accounting ledger.
- V2-075 owns the private FleetOps boundary. Core publishes durable versioned
  commands and accepts only scoped, idempotent, current-version facts. Apps and
  dashboards never call FleetOps.
- FleetOps outage never blocks fulfillment. Core retains the last accepted
  route, falls back to deterministic stop ordering and external navigation, and
  safely replays queued actions/facts after recovery.
- V2-004, V2-026, and V2-050 remain the transaction/RLS/idempotency, auth/
  capability, and route/OpenAPI/generated-client foundations respectively.

## Active Specification Roles

| Area | Owner | Active contract |
| --- | --- | --- |
| Foundations | V2-001/V2-004/V2-026/V2-050 | Workspace/release, Core/RLS/idempotency, auth/capabilities, route/client lifecycle. |
| Onboarding | V2-074 | Self-service owner setup, one outlet, platform activation, pause/close. |
| Serviceability | V2-014/V2-070 | Google map/address UX and Zapna-owned exclusive radius decisions. |
| Import | V2-029/V2-033/V2-035/V2-025 | Upload/parse/map/review/apply with immutable provenance. |
| Catalog/stock | V2-024/V2-057 | Global taxonomy, listings, stock authority, bounded physical count adjustments. |
| Customer/cart | V2-010/V2-067/V2-068 | Global identity/address, resolved supermarket context, saved per-store carts. |
| Commercial/order | V2-003/V2-039/V2-068/V2-071 | Lifecycle, facts, atomic order/stock/capacity admission. |
| Picking | V2-016/V2-059 | Scan, weight record, shortage, bounded substitution, pack/handoff, offline replay. |
| Delivery | V2-028/V2-075/V2-015/V2-072 | Task, private assignment/route, rider app, privacy-safe tracking/POD/COD. |
| Exceptions/refunds | V2-038 | Unavailable lines, failed delivery/return, refund eligibility and handoff. |
| Operator | V2-013 | Canonical projections and protected commands; no independent domain state. |
| Milestone integration | retained-stack guide | One Core/Postgres/River stack, private FleetOps, cross-app golden receipt. |

## Selective Open-Source Reuse

Use `docs/agent-guides/selective-open-source-porting.md`.

- Port only allowlisted behavior, UI interaction patterns, tests, and narrow
  algorithms from the pinned Navigator, Enatega, InvenTree, and OCA sources.
- Maintain a separate local `zapna-fleetops` adaptation for the V2-075 private
  subsystem.
- Reject upstream IAM, customers, catalogs, stock, orders, payments, public
  dashboards, GraphQL/storage assumptions, and wholesale application imports.
- Expo picker/rider code uses official Expo modules and Zapna generated clients.

## Integration And Completion

Implementation is divided into ready execution capsules with disjoint paths,
migrations, and contract ownership. Shared OpenAPI, generated clients, central
runtime wiring, retained-stack composition, and final golden verification are
serialized integration capsules.

Each capsule publishes a completion fragment. Each finished spec publishes a
registered, hash-valid Spec Completion Contract so dependants can reuse exact
interfaces, source heads, authority decisions, receipts, and known external
blockers without rediscovery.

Required milestone receipts are:

- `OPERATOR_IMPORT_DASHBOARD_E2E_VERIFIED`
- `PICKER_ANDROID_E2E_VERIFIED`
- `RIDER_ANDROID_E2E_VERIFIED`
- `OPERATOR_WEB_E2E_VERIFIED`
- `CROSS_APP_JOURNEY_VERIFIED`
- retained-stack result `VERIFIED`

Repository-complete source may still be `RELEASE_BLOCKED` or
`EXTERNAL_E2E_BLOCKED`. No individual feature test or plan-only change can
claim the overall milestone complete or production ready.

## Still Outside This Milestone

- Multiple outlets per supermarket, chains, shared worker pools, and
  overlapping service areas.
- Customer-app visual design or implementation beyond required backend/client
  contracts.
- A platform-owner main dashboard UI; protected activation/taxonomy APIs and a
  private CLI are sufficient.
- Live POS/ERP/Tally writeback, Odoo/InvenTree runtime, Enatega backend,
  Fleetbase public consoles/IAM, 3PL, rider wallet/payout, loyalty, tips,
  promotions, automatic refunds from weight, and automatic financial
  reconciliation.
- Production deployment, app-store publication, and legal/licensing approval.
