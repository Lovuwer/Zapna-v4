spec_id: V2-062
title: Multi-Outlet Per Tenant - Catalog, Inventory, and Order Routing
contract_status: implementation-gated - outlet-scoped foundation only
production_enablement_status: Deferred - multi-outlet production traffic disabled by default
source_v2_spec: specs_v2/V2-062-multi-outlet-per-tenant-catalog-inventory-and-order-routing.md
worker_source: spec_hardening_work/V2-062 plus blocked_unblock_work/V2-062 autonomous unblock pass plus V2-062 repair packet
generated_at: 2026-06-15
autonomous_decisions:
  - First launch remains one pilot tenant and one outlet.
  - Buildable scope is outlet-scoped foundation only: schema, RLS, primary outlet backfill, interfaces, route namespaces, and staging fixtures.
  - Production multi-outlet checkout routing, outlet-scoped search filtering, operator outlet actions, and inter-outlet transfers remain disabled.
  - One order binds to one immutable outlet; split fulfillment, hidden child orders, customer outlet override, and cross-outlet checkout allocation are forbidden.
  - Existing POS/ERP may coexist per outlet, but Zapna canonical backend is online commerce source of truth after approved import.
  - External ERP/POS live checkout authority, direct public ERP access, live ERP stock lookup during checkout, and writeback are forbidden.
official_sources_used: []
remaining_human_gates:
  - named product, operations, support, SRE, security/privacy, catalog/inventory, fulfillment, and finance/legal approvers for any production tenant with more than one active outlet
  - support staffing assignment, escalation rota, refund/stock authority, transfer discrepancy owner, and rollback incident commander recorded in the tenant rollout ticket
  - outlet-level GST or invoice-series decision if required by a launch tenant
  - production evidence across checkout, catalog, delivery, picker/rider, operator UI, inventory reconciliation, audit, observability, and rollback
feature_flags:
  - multi_outlet_foundation_enabled: false
  - multi_outlet_enabled: false
  - outlet_scoped_search_enabled: false
  - operator_outlet_management_enabled: false
  - multi_outlet_checkout_routing_enabled: false
  - inter_outlet_transfer_enabled: false
implementation_order:
  - expand-only outlet schema, RLS predicates, and route/capability/event fixtures
  - primary outlet backfill and single-outlet compatibility resolver
  - nullable outlet_id compatibility fields for catalog, inventory, order, delivery, picker, and reconciliation consumers
  - generated OpenAPI/client contracts and denied tests
  - staging-only multi-outlet fixtures for routing, search, picker/rider, transfer, and reconciliation
  - production gates and rollout approval before any live multi-outlet traffic
---

## Summary

V2-062 defines the outlet-scoped foundation for tenants that may later operate more than one physical fulfillment outlet under the same tenant boundary. The safe implementation scope is the foundation: tenant-owned outlet records, one active primary outlet per tenant, primary-outlet compatibility for existing single-outlet behavior, outlet-aware catalog/listing/stock/order/delivery interfaces, outlet-level authorization, route namespaces, event and metric contracts, and staging fixtures.

This pass does not approve live multi-outlet production traffic. The first launch remains one pilot tenant and one outlet. Production checkout, search, picker, rider, operator, transfer, and delivery behavior must continue to use the primary outlet until the production enablement gates pass and the relevant flags are approved for a named tenant.

## MVP / Phase classification

V2-062 is Phase 1 foundation work and post-pilot live-traffic scope.

Included in foundation implementation:

- Expand-only outlet and service-area schema.
- Primary outlet backfill for every tenant.
- Compatibility resolution for omitted `outlet_id`.
- RLS and outlet object predicates.
- Route, capability, flag, event, metric, and generated-client contracts.
- Staging-only multi-outlet fixtures and tests.
- Operator route states with production actions disabled.

Excluded from first launch:

- Live multi-outlet checkout routing.
- Live production inter-outlet transfers.
- Split fulfillment or hidden child orders.
- Customer-selected fulfillment outlet.
- Cross-outlet checkout allocation.
- Outlet-level GST or invoice-series behavior unless finance/legal approves a later extension.
- ONDC or BYO-ERP outlet mapping except as future consumers of stable `outlet_id`.

## Goals

- Preserve single-outlet compatibility through one active primary outlet per tenant.
- Add migration-safe outlet identifiers across catalog, inventory, order, delivery, picker, rider, transfer, and reconciliation contracts.
- Enforce tenant RLS and stricter outlet-level object authorization.
- Keep checkout authoritative in Zapna database rows, not search, ERP, POS, client cache, or route-preview responses.
- Define one-order-one-outlet behavior for future routing.
- Provide deterministic fail-closed behavior for missing primary outlet, stale route quote, stale listing, stale price, stale service area, closed outlet, unknown stock, and insufficient stock.
- Make inter-outlet transfer state, audit, and reconciliation contracts testable without enabling production transfers.
- Preserve existing POS/ERP coexistence per outlet while keeping Zapna canonical backend as online commerce source of truth after approved import.
- Provide production gates for product, operations, support, SRE, security, catalog/inventory, fulfillment, operator UI, audit, and rollback evidence.

## Non-goals

- No live multi-outlet customer traffic by default.
- No split shipment across outlets in one customer order.
- No hidden child orders to emulate split fulfillment.
- No customer-selected fulfillment outlet.
- No external ERP/POS live stock lookup or checkout authority.
- No voucher, stock journal, invoice, tax, or payment writeback to external ERP/POS.
- No ONDC outlet-to-seller mapping.
- No BYO-ERP adapter behavior beyond preserving stable future mapping fields.
- No outlet-level legal entity, GST, or invoice-series behavior unless later approved by finance/legal.
- No separate branded mobile binaries per outlet.

## Dependencies

Hard implementation foundations:

- V2-004 for `/v1` API envelope, tenant context, RLS, idempotency, pagination, generated clients, error taxonomy, audit, and worker tenant isolation.
- V2-048 for tenant-scoped feature flags and kill switches that cannot disable RLS, audit, auth, idempotency, or authorization.
- V2-050 for namespace policy, stable problem codes, compatibility behavior, and generated-client gates.
- V2-051 for registered outbox events and schema compatibility tests.
- V2-052 for audit retention, safe fields, sealed evidence, and support/compliance access gates.

Domain dependencies:

- V2-003 for checkout intent, order state, reservation, compensation, immutable order outlet binding, and no-split enforcement.
- V2-012 for payment/refund sequencing where checkout or transfer exceptions affect money.
- V2-013 for Store Operations Console route shell, route-state matrix, generated-client usage, visual tests, accessibility tests, and disabled production actions.
- V2-014 for geocoding, serviceability, polygon validation, routing distance, and zone primitives.
- V2-015 for rider pickup origin, assignment, task visibility, and delivery evidence.
- V2-016 for picker assignment, queue scoping, scan evidence, picking, and handoff.
- V2-018 for search projection and stale-index behavior; search is never checkout authority.
- V2-024 for canonical `master_product`, `store_listing`, `inventory_balance`, movement ledger, UOM, MRP, and stock-confidence contracts.
- V2-025 for catalog import and moderation writing canonical rows without stale table names.
- V2-028 for delivery quotes, zones, slots, schedules, dispatch, and store-closed handling.
- V2-039 for pricing, promotions, frozen totals, MRP, and tax snapshot inputs.
- V2-057 for physical inventory reconciliation, stock correction, outlet stock, and transfer discrepancy handling.
- V2-059 only when substitution or cold-chain policy is enabled.

Future consumers, not implementation blockers:

- V2-031 ONDC may later map outlets to network seller details.
- V2-032 through V2-037 BYO-ERP may later map external sources per outlet. Existing POS/ERP may coexist for in-store operations and approved import evidence, but Zapna remains online commerce authority after import.

## Ownership and RACI

Foundation implementation may start only with role owners assigned in the engineering plan. Production enablement for any tenant with more than one active fulfillment outlet remains blocked until named individuals are recorded in the tenant rollout ticket.

| Area | Responsible | Accountable | Consulted | Informed | Gate evidence |
|---|---|---|---|---|---|
| Outlet schema, API, routing quote, and order binding contracts | Commerce Platform Engineering | Commerce Platform Engineering Lead | SRE, Security/Privacy, Catalog/Inventory | Support, Product Ops | Migration dry-run, generated OpenAPI, contract tests, route replay |
| Catalog, listing inheritance, stock interaction, and reconciliation | Catalog/Inventory Engineering | Catalog/Inventory Lead | Finance/Tax, Fulfillment Ops | Support | Listing precedence fixtures, stock reservation fixtures, reconciliation evidence |
| Serviceability, ETA, delivery slot, and pickup origin | Fulfillment/Delivery Engineering | Fulfillment Lead | SRE, Product Ops | Support | Service-area overlap tests, ETA freshness checks, delivery E2E |
| Operator/support workflows | Store Operations Engineering | Product Operations Lead | Support Lead, Security/Privacy | Tenant owner | Route-state matrix, support case audit, disabled-action evidence |
| Monitoring, rollout, rollback, and incident response | SRE | SRE Lead | Commerce Platform, Product Ops, Support | Tenant owner | Dashboard links, alert drill, rollback drill |
| Privacy, audit, fraud/abuse, and merchant fairness review | Security/Privacy | Security/Privacy Lead | Product Ops, Legal/Compliance | Support | Field-classification review, fraud thresholds, fairness distribution report |
| Production launch approval | Product Ops | Named launch DRI in rollout ticket | All accountable leads above | Tenant owner | Signed launch ticket with approvers and rollback authority |

## Source of truth and boundaries

| Domain fact | Source of truth | Read path | Write path | Not authoritative |
|---|---|---|---|---|
| Tenant outlet identity, status, primary flag, pickup address, geo point, and operating state | `outlet` with tenant RLS and audited mutations | Outlet resolver and generated `/v1/outlets` clients | Outlet mutation APIs and migration repair jobs only | Client cache, operator UI state, search index, ERP/POS codes |
| Outlet serviceability | Canonical address/geocode plus published `outlet_service_area` version and fresh route graph/ETA projection | Routing service reads current DB rows and approved route graph snapshot | Service-area API with expected version, reason, audit, and projection event | Cached customer projection, search facet, stale route quote |
| Catalog/listing sellability | V2-024 canonical product/listing rows plus outlet inheritance resolution in this spec | Listing resolver inside search projection and checkout transaction | Catalog APIs/import workers that write approved canonical rows | Search document, QR/preference, ERP/POS live lookup, analytics |
| Inventory availability and reservation | V2-024 inventory balance/ledger and V2-003 reservation contract, scoped by outlet | Checkout/reservation transaction reads DB with stock version | Reservation, reconciliation, approved import, and transfer state machines | Search hint, route preview cache, support note, ERP/POS export |
| Pricing, MRP, tax, promotions, and customer charge | V2-039 frozen checkout snapshot | Checkout confirm freezes totals before payment handoff | Pricing/promotion/tax services through their own versioned contracts | Route preview estimate, outlet listing hint, payment recomputation |
| Order lifecycle and immutable outlet binding | V2-003 order saga row with one `fulfillment_outlet_id` | Order, picker, rider, support, reconciliation reads | Checkout confirm transaction; no later silent re-route | Delivery task alone, picker queue, manual support note |
| Analytics and dashboards | Transactional outbox events plus redacted metrics/traces emitted from authoritative services | Aggregated dashboard queries only | Producers named in this spec; schema versioned through V2-051 | Raw customer address, support free text, search-only impressions |

Customer preferred-supermarket or campaign preference can bias neither serviceability nor routing. Preference is an input only when a future preference owner defines explicit customer confirmation, skip/choose-another, undo, expiry, fraud filtering, and aggregate merchant-metric rules; until then V2-062 ignores preference for outlet routing.

## Platform limits

These are hard limits for this foundation contract and must be enforced by validation, load tests, or rollout gates. Larger tenants require a new spec amendment.

| Limit | Value | Enforcement |
|---|---:|---|
| Pilot production outlets per tenant | 3 active outlets | Tenant rollout gate and flag config |
| Foundation schema outlets per tenant | 25 non-archived outlets | `POST /v1/outlets` validation and migration guard |
| Outlet service areas per outlet | 20 active areas | Service-area API validation |
| Polygon vertices per service area | 500 vertices and 1 approved exterior polygon unless V2-014 supplies a stricter primitive | Geometry validator |
| Candidate outlets scored per route preview | 10 after deterministic filter/sort | Routing service cap with `candidate_truncated=true` audit when exceeded |
| Listing override rows per outlet | 25,000 active override/disable rows | Catalog write validation and import preflight |
| Transfer creation throughput | 500 transfer headers or 5,000 lines per tenant per day until transfer GA | Rate limit, metric, and support approval |
| Backfill batch | 1 tenant or 10,000 rows per transaction, whichever is smaller | Migration runner config and resume test |
| Route quote lifetime | 5 minutes maximum | `expires_at` validation and expirer job |
| Route graph/ETA freshness | 5 minutes maximum for checkout routing | Candidate filter excludes stale graph; confirm revalidates |

## Users / actors

- Customer: browses and checks out without seeing internal outlet routing unless availability changes.
- Picker: sees only tasks and transfers assigned to the picker outlet.
- Rider: receives pickup coordinates and handoff context for the routed outlet.
- Store operator: manages assigned-outlet operations after production gates pass.
- Store owner: reads tenant-wide and per-outlet state and approves high-impact changes when granted.
- Platform support/admin: investigates with case-bound, capability-scoped, audited access.
- System worker: processes one tenant and one outlet-scoped unit of work at a time.
- Integration/import worker: may stage approved import evidence per outlet but cannot make ERP/POS live checkout authority.

## User/system journeys

1. Single-outlet tenant compatibility: migration creates one active primary outlet. Existing catalog, checkout, picking, rider, and operator flows resolve omitted `outlet_id` to that primary outlet and preserve current behavior.
2. Foundation staging: an internal tenant creates multiple inactive or staging outlets, service areas, listing overrides, stock rows, picker assignments, and transfer fixtures behind disabled production flags.
3. Route preview in staging: the backend filters outlets by service area, operating state, listing availability, and stock; it returns candidate reasons and a quote that cannot be consumed by production checkout unless the production routing flag is enabled.
4. Checkout confirmation after future enablement: the backend revalidates route quote, outlet, listing, price, tax inputs, service area, operating state, and stock inside the authoritative transaction, then binds the order to exactly one outlet.
5. Picker scoping: picker APIs return only orders and transfer tasks for the assigned outlet; wrong-outlet mutations fail without leaking other outlet state.
6. Rider pickup: rider assignment uses the selected outlet pickup point, not a tenant centroid.
7. Transfer lifecycle in staging: source stock is reserved, dispatch is recorded, destination receipt is recorded, discrepancies are reconciled, and every transition is idempotent and audited.
8. Existing POS/ERP coexistence: per-outlet ERP/POS exports can supply import or reconciliation evidence; after approved import, Zapna canonical backend is online commerce authority.

## Functional requirements

- FR-001: Store tenant-owned outlets in an `outlet` table with `tenant_id UUID NOT NULL` and forced RLS.
- FR-002: Every tenant must have exactly one active primary outlet after backfill.
- FR-003: Primary outlet swaps must be serializable, audited, idempotent, version checked, and impossible to leave a tenant without a primary.
- FR-004: Existing routes that omit `outlet_id` resolve to the active primary outlet or fail closed with `tenant.primary_outlet_unavailable`.
- FR-005: `store_listing`, inventory, reservation, order, delivery, picker, rider, transfer, reconciliation, audit, event, and search contracts must carry or derive `outlet_id`.
- FR-006: `outlet_id` values are UUIDs in APIs, events, database rows, and search facets.
- FR-007: New stock quantity fields must not use money suffixes such as `_paise`.
- FR-008: Tenant-wide default listings and outlet-specific override listings are supported, but V2-062 cannot mutate global product identity, HSN/GST classification, GTIN ownership, brand, category, pack, or UOM semantics.
- FR-009: Stock is authoritative only in Zapna canonical inventory rows after approved import. Unknown stock is unavailable.
- FR-010: Search may show availability hints and UUID outlet facets, but checkout confirmation must re-read database rows and reservation state.
- FR-011: Future route preview returns selected outlet, rejected candidate reasons, line availability, quote expiry, route decision version, and freshness metadata.
- FR-012: Checkout confirmation rejects stale route, stale listing, stale price, stale service area, closed outlet, unknown stock, insufficient stock, and permission failures.
- FR-013: One customer order has one immutable fulfillment outlet.
- FR-014: Split fulfillment and hidden child orders are forbidden.
- FR-015: Inter-outlet transfers track requested, reserved, dispatched, received, return-to-source, discrepancy, cancelled, and reconciled states.
- FR-016: Transfer production creation is disabled until operations staffing, discrepancy SLA, reconciliation, and support gates pass.
- FR-017: Outlet deactivation is blocked by active orders, reservations, slots, transfers, picker sessions, settlement blockers, inventory reconciliation rows, or unresolved support cases.
- FR-018: Every mutation uses the shared V2-004 `idempotency_record (tenant_id, scope, key)`, where `key` is the `Idempotency-Key` and `scope` is a server-derived action/resource string.
- FR-019: Workers must derive tenant and outlet from persisted server-owned rows before mutation; queued tenant/outlet IDs are hints only.
- FR-020: Every outlet, route, service-area, listing override, stock, transfer, denial, primary swap, and support investigation action emits audit.
- FR-021: Existing POS/ERP may coexist per outlet, but cannot authorize online checkout, reservation, payment, refund, invoice, delivery, or stock mutation after approved import.
- FR-022: Route preview and checkout confirmation must use the deterministic routing algorithm in this spec and persist the routing decision version, input hash, candidate reasons, and selected outlet.
- FR-023: Preferred-store, campaign, support, operator, or merchant inputs cannot override serviceability, listing, price, inventory, operating-state, permission, or fraud filters.
- FR-024: Outlet listing inheritance must resolve through the precedence table in this spec; unknown or conflicting sale, price, MRP, listing, or stock state fails closed.
- FR-025: Primary outlet enforcement must use a partial unique index, a deferred constraint trigger, serializable swap transactions, migration validation SQL, and audited repair procedure.
- FR-026: Every API and event added by this spec must name producer, consumer, schema version, idempotency/dedupe key, privacy class, retry behavior, and stable problem codes.
- FR-027: Multi-outlet production enablement must prove support staffing, discrepancy SLA, rollback authority, fraud thresholds, fairness review, and dashboard alerts for the named tenant before flags are enabled.

## Data model

| Table or extension | Purpose | Contract |
|---|---|---|
| `outlet` | Physical fulfillment location under a tenant. | `outlet_id UUID PK`, `tenant_id UUID NOT NULL`, `code`, `name`, `status`, `is_primary`, `address_id`, `geo_point`, `timezone`, `service_radius_m`, `operating_state`, `version`, timestamps; unique `(tenant_id, code)`; exactly one active primary. |
| `outlet_primary_history` | Append-only primary outlet changes. | `tenant_id`, `from_outlet_id`, `to_outlet_id`, actor, reason, request id, timestamp; append-only. |
| `outlet_service_area` | Outlet delivery/service coverage. | `service_area_id`, `tenant_id`, `outlet_id`, delivery mode, polygon or approved spatial primitive, priority, status, version, validity range. |
| `store_listing` extension | Tenant default and outlet override listings. | Add nullable `outlet_id`, inheritance mode, sale status, price/MRP versions, listing version; outlet override rows cannot change global product identity. |
| `inventory_balance` or `stock_level` extension | Authoritative outlet stock. | Add `outlet_id`, warehouse/location where applicable, available/reserved/transfer quantities with fixed precision, stock version, and movement ledger linkage. |
| `checkout_routing_quote` | Durable route decision for future checkout. | `routing_quote_id`, tenant, cart/checkout intent, address, selected outlet, decision version, input hash, candidate summary, line availability, expiry, status. |
| `inter_outlet_transfer` | Transfer header. | `transfer_id`, tenant, source outlet, destination outlet, status, requester, reason, version, timestamps, idempotency key; source and destination differ and share tenant. |
| `inter_outlet_transfer_line` | Transfer lines. | Transfer id, listing/inventory reference, quantity, UOM, source and destination stock versions; quantity greater than zero. |
| `outlet_event_outbox` | Transactional event publication. | Tenant, aggregate type/id, event type, schema version, payload, occurred/published timestamps; V2-051 compatible. |

All outlet-scoped tables must include `tenant_id`, forced RLS, tenant/outlet indexes, deterministic sort columns for list APIs, and migration validation queries.

### Primary outlet database constraints

`active primary` means the tenant's single primary routing identity: `is_primary=true` and `status IN ('active','temporarily_closed')`. A temporarily closed primary remains the compatibility identity for reads, but routing excludes it while closed by `operating_state`.

Minimum enforceable database design:

```sql
CREATE UNIQUE INDEX outlet_one_active_primary_per_tenant_uidx
ON outlet (tenant_id)
WHERE is_primary = true
  AND status IN ('active', 'temporarily_closed');

CREATE INDEX outlet_tenant_status_idx
ON outlet (tenant_id, status, is_primary, outlet_id);

CREATE CONSTRAINT TRIGGER outlet_exactly_one_primary_guard
AFTER INSERT OR UPDATE OR DELETE ON outlet
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION enforce_exactly_one_active_primary_outlet();
```

The trigger must take a tenant-scoped advisory lock or lock the tenant row, count primary-eligible outlets for the affected tenant, and raise `tenant.primary_outlet_invariant_violation` unless the count is exactly one at commit. `archived` outlets cannot be primary. Transitions that would suspend, archive, or deactivation-complete the primary must swap primary in the same serializable transaction or fail.

Serializable primary swap transaction:

1. Require actor capability `outlet.primary.write`, target-bound step-up, reason, expected current primary id, expected target outlet version, and idempotency key.
2. Lock the tenant and all primary-eligible outlet rows for the tenant.
3. Verify target outlet is in the same tenant, not archived, not suspended, has valid address and service-area readiness evidence, and has no deactivation blockers.
4. Set old primary `is_primary=false`, target `is_primary=true`, increment both versions, append `outlet_primary_history`, emit `outlet.primary_swapped.v1`, and audit in the same transaction.
5. Return conflict `409 outlet.primary_swap_conflict` if expected versions changed; retry must use the same idempotency key or a new expected version.

Validation SQL after migration and before each rollout gate:

```sql
SELECT tenant_id,
       COUNT(*) FILTER (
         WHERE is_primary = true
           AND status IN ('active', 'temporarily_closed')
       ) AS active_primary_count
FROM outlet
GROUP BY tenant_id
HAVING COUNT(*) FILTER (
         WHERE is_primary = true
           AND status IN ('active', 'temporarily_closed')
       ) <> 1;
```

Repair procedure:

1. Disable `multi_outlet_checkout_routing_enabled`, `operator_outlet_management_enabled`, and `inter_outlet_transfer_enabled` for the tenant.
2. If count is zero, create or restore exactly one primary from the tenant's existing single-outlet compatibility data; if impossible, keep production disabled and escalate as `tenant.primary_outlet_unavailable`.
3. If count is greater than one, choose the repair target deterministically: latest successful `outlet_primary_history.to_outlet_id`, else outlet with most recent active order binding, else oldest active outlet by `(created_at, outlet_id)`.
4. Apply the serializable swap/repair transaction, write sealed audit evidence, replay route reconciliation, and reopen only after validation SQL returns zero rows.

### Listing inheritance and override precedence

V2-062 resolves a sellable listing for one outlet and one cart line through these modes:

| Mode | Row shape | Meaning | Checkout effect |
|---|---|---|---|
| `tenant_default` | `store_listing.outlet_id IS NULL` | Tenant-wide default listing inherited by outlets unless explicitly disabled or overridden. | Eligible only when active, price/MRP version valid, and outlet inheritance is allowed. |
| `outlet_override` | `store_listing.outlet_id = outlet_id`, `inheritance_mode='override'` | Outlet-specific sellability, price/MRP reference, quantity limits, preparation lead time, and sale status. | Takes precedence over tenant default for allowed fields only. |
| `outlet_disabled` | `store_listing.outlet_id = outlet_id`, `inheritance_mode='disabled'` | Explicitly blocks this product at the outlet. | Fails `listing.not_sellable_at_outlet` even if tenant default is active. |
| `outlet_shadow` | `store_listing.outlet_id = outlet_id`, `inheritance_mode='shadow'` | Staged override not visible to checkout/search until activated. | Ignored by production resolution; visible only in operator staging views. |

Precedence is deterministic:

1. Reject if product identity, UOM, HSN/GST, GTIN, brand, pack, category, or master product state is invalid in V2-024.
2. Apply `outlet_disabled` if present and current.
3. Apply current `outlet_override` if present.
4. Apply current `tenant_default` if outlet inheritance is enabled.
5. Otherwise fail `listing.not_sellable_at_outlet`.

Sale-status conflicts use most restrictive status in this order: `blocked`, `suspended`, `inactive`, `outlet_disabled`, `active`. Unknown status is treated as `blocked`. Inventory state is evaluated after listing resolution: `unknown_stock` and missing stock rows are unavailable, not backorderable. Price/MRP conflicts fail closed: checkout must reject with `listing.price_version_conflict` or `listing.mrp_version_conflict` when the resolved listing version, price book version, MRP version, or tax input version differs from the route quote or checkout snapshot input. Payments consume only the frozen V2-039 totals and never recompute from outlet overrides after handoff.

Examples:

| Tenant default | Outlet row | Stock | Expected resolution |
|---|---|---|---|
| Active listing, valid price/MRP | No outlet row | Known sufficient | Sellable through inherited default |
| Active listing | `outlet_disabled` | Known sufficient | Not sellable; stock is ignored |
| Active listing | `outlet_override` active with valid price/MRP | Known sufficient | Sellable with override fields and versions |
| Active listing | `outlet_override` inactive | Known sufficient | Not sellable; override is more specific |
| Active listing | No outlet row | Unknown stock | Not sellable for checkout; search may show stale-safe hint only |
| Inactive tenant default | Active outlet override | Known sufficient | Sellable only if override references valid product identity and current price/MRP versions |

## Deterministic routing and serviceability

Routing is a pure, versioned decision over server-owned inputs. The algorithm must produce the same selected outlet, rejection reasons, and decision hash for the same tenant, cart, customer address/geocode version, service-area versions, listing versions, stock versions, pricing versions, delivery-slot versions, feature flags, and route graph snapshot.

### Candidate filters

The routing service evaluates all non-archived outlets for the tenant, then applies filters in this order. A rejected candidate records the first fatal `reason_code` plus non-sensitive debug fields for support.

1. Tenant and flag: tenant matches checkout tenant; production routing flag enabled for live checkout or staging mode for route preview.
2. Outlet state: outlet `status='active'`, `operating_state='open'`, not suspended, not under deactivation, and not fraud-held.
3. Permission/scope: customer owns the cart or support has an active case; staff cannot route another tenant or unassigned outlet.
4. Serviceability: canonical address has a current geocode; published `outlet_service_area` contains the address; service-area version is current; route graph/ETA snapshot age is <= 5 minutes; delivery mode and slot are available.
5. Listing: every cart line resolves through the listing inheritance rules above.
6. Inventory: every resolved line has known stock and can be reserved from this outlet under V2-003/V2-024 rules.
7. Pricing/tax: every resolved line has current price, MRP, promotion, and tax inputs; route quote contains only estimates until checkout freezes V2-039 totals.
8. Abuse/fraud: candidate is rejected when route-preview throttles, suspicious geocode churn, stock-probing, or support-case abuse flags require fail-closed behavior.

No partial or split fulfillment is allowed in V2-062 production. A candidate with fewer than all lines available is rejected as `routing.partial_not_supported`. The optional `selected_partial_requires_consent` state remains disabled until a later customer substitution/removal consent policy is approved.

### Ranking and tie-breaks

After filters, candidates are sorted by this exact tuple. Lower values win unless noted.

1. `service_area.priority` from the published service-area row.
2. Delivery promise bucket: `eta_seconds` rounded up to 5-minute buckets.
3. Delivery fee estimate in paise from the current delivery quote input.
4. Freshness risk: max age in seconds across service-area, stock, listing, price, and route graph inputs.
5. Operational load ratio: active unpicked orders plus active transfers divided by configured outlet capacity, bucketed to 5 percentage points.
6. Fairness debt: 24-hour selected-outlet share minus capacity share, bucketed to 5 percentage points, but only when candidates are in the same delivery promise bucket and fee estimate.
7. Primary outlet preference: primary outlet wins only after customer-impacting fields and fairness bucket tie.
8. Oldest `last_selected_at` timestamp.
9. Lexicographic `outlet_id`.

Candidate truncation occurs only after applying fatal filters and sorting by `(service_area.priority, eta_seconds, outlet_id)`; the scorer evaluates the first 10 candidates and records `candidate_truncated=true`. Truncation is forbidden for tenants above the pilot limits until a new performance amendment is approved.

### No-candidate and checkout behavior

Route preview returns `200` with `decision='no_candidate'` and customer-safe messages when no outlet passes filters. It must not expose internal outlet names, stock quantities, staff names, or exact rejection details to customers. Checkout confirm fails with stable problem codes and cannot silently fall back to another outlet after the customer reviewed a quote.

Checkout confirmation always re-runs candidate filters inside the checkout transaction. If the selected route quote is still first-ranked and valid, the order binds to `fulfillment_outlet_id`. If a different outlet would now win, confirm fails `routing_quote.changed` and the customer must re-preview. Confirm never reassigns to a different outlet without an explicit future customer-facing consent flow.

### Expected routing outputs

| Scenario | Inputs | Expected selected outlet or problem |
|---|---|---|
| Single-outlet compatibility | Only primary outlet exists, serviceable, open, all lines sellable and in stock | Primary outlet selected; decision reason `single_primary` |
| Overlap with better service-area priority | Outlet A priority 10 ETA 12m, outlet B priority 5 ETA 15m, both full coverage | Outlet B selected because service-area priority wins before ETA |
| Same priority, same fee, ETA 12m vs 16m | Both ETA values round to 5-minute buckets 15m and 20m | 15m bucket outlet selected |
| Same promise and fee, one overloaded | Both 15m bucket, same fee, load buckets 80% vs 40% | 40% load outlet selected |
| Same customer promise and load, fairness debt differs | Debt +20% vs -10% | -10% debt outlet selected; fairness review logs the decision |
| Primary only wins after full tie | Primary and secondary match all fields through fairness debt | Primary outlet selected |
| Listing disabled at nearest outlet | Nearest outlet has `outlet_disabled`, farther outlet has active override and stock | Farther outlet selected; nearest rejection reason `listing.not_sellable_at_outlet` |
| Unknown stock everywhere | Listings active, stock rows missing or unknown | No candidate; preview customer message `currently unavailable`, confirm problem `stock.unknown` |
| Stale service area between preview and confirm | Quote selected outlet A; service-area version changes before confirm | Confirm fails `service_area.changed`; no fallback |

## API contract

All routes use `/v1`, V2-004/V2-050 problem envelopes, OpenAPI 3.1 schemas, generated clients, cursor pagination for lists, stable problem codes, and idempotency for mutations.

| Method | Path | Actor/capability | Production default |
|---|---|---|---|
| GET | `/v1/outlets` | Owner/operator/support with `outlet.read` and object predicate. | Read disabled except internal/staging until gates pass. |
| POST | `/v1/outlets` | Owner/admin with `outlet.write`, step-up, reason. | Disabled. |
| PATCH | `/v1/outlets/{outlet_id}` | Owner/operator/admin with outlet predicate and `outlet.write`. | Disabled. |
| POST | `/v1/outlets/{outlet_id}/set-primary` | Owner/admin with `outlet.primary.write`, step-up, reason. | Disabled except controlled repair after backfill gate. |
| GET | `/v1/outlets/{outlet_id}/service-areas` | `outlet.service_area.read`. | Disabled except staging/internal. |
| PUT | `/v1/outlets/{outlet_id}/service-areas/{service_area_id}` | `outlet.service_area.write`, version, reason. | Disabled. |
| GET | `/v1/catalog/search?outlet_id=` | Customer/staff with safe visibility. | `outlet_id` ignored or primary-only until search flag passes. |
| GET | `/v1/catalog/listings/{listing_id}?outlet_id=` | Customer/staff with listing visibility. | Primary-outlet compatibility only. |
| PATCH | `/v1/outlets/{outlet_id}/listings/{listing_id}` | `catalog.outlet_listing.write`, reason, expected version. | Disabled. |
| POST | `/v1/checkout/route-preview` | Customer own cart or support case-bound cart. | Disabled for production; staging only. |
| POST | `/v1/checkout/confirm` | Customer own checkout intent. | Primary outlet only until routing flag passes. |
| GET | `/v1/picker/orders` | Picker assigned outlet. | Single primary outlet compatibility until picker outlet gates pass. |
| POST | `/v1/outlet-transfers` | `inventory.transfer.write`. | Disabled. |
| POST | `/v1/outlet-transfers/{transfer_id}/dispatch` | Source outlet actor with dispatch capability. | Disabled. |
| POST | `/v1/outlet-transfers/{transfer_id}/receive` | Destination outlet actor with receive capability. | Disabled. |
| POST | `/v1/outlet-transfers/{transfer_id}/cancel` | Scoped actor with reason. | Disabled except staging fixtures. |
| POST | `/v1/outlet-transfers/{transfer_id}/reconcile` | Owner/admin with `inventory.reconcile.write`, evidence, step-up when stock adjusts. | Disabled. |

Stable error families include `tenant.primary_outlet_unavailable`, `outlet.permission_denied`, `outlet.deactivation_blocked`, `outlet.primary_swap_conflict`, `routing_quote.expired`, `service_area.changed`, `stock.unknown`, `stock.insufficient`, `listing.not_sellable_at_outlet`, `transfer.invalid_state`, and `transfer.reconcile_requires_evidence`.

### Shared API rules

- Mutating requests require `Idempotency-Key` with 24-hour replay protection through the shared V2-004 `idempotency_record (tenant_id, scope, key)`. Actor, capability, and route may be included inside the server-derived `scope` for conflict isolation; `key` is the header value, `request_hash` is stored in the record, matching replays use the V2-004 replay path, and mismatches return `409 idempotency.payload_mismatch`.
- Requests that mutate outlet, service-area, listing, transfer, or primary state require `reason_code`, `expected_version`, actor capability, and audit metadata. High-impact actions also require target-bound step-up.
- Responses include `schema_version`, `tenant_id`, server-owned `outlet_id` when applicable, and `audit_id` for mutations. Customer responses must not expose internal rejection detail.
- Generated clients must be produced from OpenAPI 3.1. CI fails when a route lacks `operationId`, request schema, response schema, problem examples, capability metadata, idempotency metadata for mutations, or enum compatibility tests.

### OpenAPI schema excerpts

`POST /v1/checkout/route-preview` request:

```json
{
  "checkout_intent_id": "uuid",
  "cart_version": 7,
  "address_id": "uuid",
  "address_geocode_version": 12,
  "delivery_mode": "delivery",
  "requested_slot_id": "uuid",
  "client_quote_id": "optional-uuid-for-retry",
  "mode": "staging_preview|production_preview"
}
```

Response:

```json
{
  "schema_version": "outlet.route_preview.response.v1",
  "routing_quote_id": "uuid",
  "decision": "selected_full|no_candidate|selected_partial_requires_consent",
  "selected_outlet_id": "uuid-or-null",
  "route_decision_version": 1,
  "input_hash": "sha256",
  "expires_at": "2026-06-15T12:05:00Z",
  "customer_message_code": "available|currently_unavailable|availability_changed",
  "line_availability": [
    {
      "cart_line_id": "uuid",
      "status": "available|unavailable",
      "safe_reason_code": "ok|unavailable"
    }
  ],
  "support_candidate_summary": [
    {
      "outlet_id": "uuid",
      "rank": 1,
      "fatal_reason_code": null,
      "service_area_version": 14,
      "listing_version_hash": "sha256",
      "stock_version_hash": "sha256",
      "price_version_hash": "sha256",
      "eta_bucket_minutes": 15,
      "fairness_bucket": "-10pct"
    }
  ]
}
```

`POST /v1/checkout/confirm` request adds `routing_quote_id`, `route_decision_version`, `input_hash`, and the V2-039 checkout pricing snapshot input. Confirm returns the immutable `order_id`, `fulfillment_outlet_id`, `reservation_id`, `payment_order_pending` handoff state, and `audit_id`. If quote inputs changed, response is `409 routing_quote.changed`; if the quote expired, response is `409 routing_quote.expired`; if selected outlet is no longer serviceable, response is `409 service_area.changed`; if payment has already been handed off, compensation follows V2-003/V2-012 and no alternate outlet is assigned.

`POST /v1/outlets/{outlet_id}/set-primary` request:

```json
{
  "expected_current_primary_outlet_id": "uuid",
  "expected_target_outlet_version": 9,
  "reason_code": "tenant_launch|repair|incident_rollback",
  "step_up_token": "target-bound-single-use-token",
  "dry_run": false
}
```

Successful response returns `from_outlet_id`, `to_outlet_id`, both new versions, `primary_history_id`, emitted event id, and `audit_id`.

`PATCH /v1/outlets/{outlet_id}/listings/{listing_id}` request:

```json
{
  "expected_listing_version": 22,
  "inheritance_mode": "override|disabled|shadow",
  "sale_status": "active|inactive|suspended|blocked",
  "price_book_version": "string",
  "mrp_version": "string",
  "reason_code": "assortment|price_update|temporary_block|repair"
}
```

Successful response returns resolved listing mode, listing version, price/MRP versions, projection event id, and audit id. Invalid identity/UOM/HSN/GST changes return `422 listing.identity_scope_violation`.

Transfer mutation requests include `expected_transfer_version`, `line_version_hash`, `reason_code`, evidence references for discrepancy/reconcile, and `Idempotency-Key`. Duplicate dispatch, receive, cancel, or reconcile is resolved through the shared V2-004 record without double-applying stock. Transfer domain rows may store only a non-authoritative `idempotency_record_ref_hash` for audit/correlation.

Problem example:

```json
{
  "type": "https://api.zapna.example/problems/routing_quote.changed",
  "code": "routing_quote.changed",
  "status": 409,
  "title": "Routing quote changed",
  "detail": "Availability changed. Create a new route preview before confirming checkout.",
  "safe_for_customer": true,
  "correlation_id": "uuid"
}
```

### Outbox events

All events are produced transactionally by the service that owns the state change, published through V2-051, retried with exponential backoff, deduped by `event_id`, and redacted to the privacy class shown below. Consumers must treat events as notifications and re-read authoritative rows before mutation.

| Event | Producer | Consumers | Key payload fields | Dedupe key | Privacy |
|---|---|---|---|---|---|
| `outlet.primary_swapped.v1` | Outlet service | Search projection, support timeline, route reconciler, audit dashboard | `tenant_id`, `from_outlet_id`, `to_outlet_id`, `actor_type`, `reason_code`, `primary_history_id`, `old_version`, `new_version`, `occurred_at` | `primary_history_id` | Internal tenant ops; no customer PII |
| `outlet.route_previewed.v1` | Routing service | Analytics, support timeline, fraud monitor | `tenant_id`, `routing_quote_id`, `decision`, `selected_outlet_id_hash`, `candidate_count`, `no_candidate_reason_counts`, `eta_bucket`, `fairness_bucket`, `expires_at` | `routing_quote_id` | Pseudonymous; address hash only |
| `outlet.route_no_candidate.v1` | Routing service | Analytics, support, product ops | `tenant_id`, `routing_quote_id`, `safe_reason_code`, `fatal_reason_counts`, `cart_line_count`, `address_geohash_precision5` | `routing_quote_id:no_candidate` | Aggregated/pseudonymous |
| `outlet.listing_override_changed.v1` | Catalog service | Search projection, checkout cache invalidator, audit | `tenant_id`, `outlet_id`, `listing_id`, `inheritance_mode`, `sale_status`, `listing_version`, `price_book_version`, `mrp_version`, `actor_type`, `reason_code` | `tenant_id:outlet_id:listing_id:listing_version` | Internal catalog |
| `outlet.stock_reservation_conflict.v1` | Reservation service | Fraud monitor, inventory ops, alerting | `tenant_id`, `outlet_id`, `listing_id`, `checkout_intent_id_hash`, `stock_version`, `conflict_code`, `available_bucket` | `tenant_id:outlet_id:listing_id:stock_version:checkout_hash` | Pseudonymous; no raw quantity in customer analytics |
| `inter_outlet_transfer.state_changed.v1` | Transfer service | Inventory reconciliation, support, analytics | `tenant_id`, `transfer_id`, `from_state`, `to_state`, `source_outlet_id`, `destination_outlet_id`, `line_count`, `reason_code`, `evidence_id`, `version` | `transfer_id:version` | Internal ops |
| `outlet.cross_scope_denied.v1` | Authz layer | Security monitor, audit dashboard | `tenant_id_hash`, `actor_id_hash`, `attempted_outlet_id_hash`, `route`, `capability`, `denial_code`, `case_id_hash`, `occurred_at` | `correlation_id` | Security; hashed identifiers |
| `outlet.route_reconcile_mismatch.v1` | Route reconciler | SRE, support, incident timeline | `tenant_id`, `order_id_hash`, `order_outlet_id`, `reservation_outlet_id`, `picker_outlet_id`, `delivery_pickup_outlet_id`, `mismatch_type` | `tenant_id:order_hash:mismatch_type` | Restricted internal |
| `outlet.rollback_started.v1` / `outlet.rollback_completed.v1` | Rollout controller | SRE, support, product ops | `tenant_id`, `rollback_id`, `flags_changed`, `started_by`, `reason_code`, `orders_preserved_count`, `transfers_paused_count`, `completed_at` | `rollback_id:event_type` | Internal ops |

## State machines

### Outlet status

| State | Allowed transitions | Guard |
|---|---|---|
| `inactive_pending_setup` | `active`, `archived` | Address, service area, operator, listing/stock readiness, and permissions pass. |
| `active` | `temporarily_closed`, `suspended`, `deactivation_pending` | Reason and audit required; active work cannot be hidden. |
| `temporarily_closed` | `active`, `deactivation_pending` | Existing work continues; new routing excludes outlet after future enablement. |
| `suspended` | `active`, `deactivation_pending` | Owner/admin action with capability and audit. |
| `deactivation_pending` | `archived`, `active` | No active blockers remain. |
| `archived` | terminal | No new work. |

### Routing quote

Allowed future flow:

`created -> selected_full -> consumed`

Optional future partial path:

`created -> selected_partial_requires_consent -> customer_resolved -> consumed`

Terminal paths:

`created|selected_full|selected_partial_requires_consent -> expired|invalidated`

Forbidden:

- `expired -> consumed`
- `invalidated -> consumed`
- `selected_partial_requires_consent -> consumed` without accepted substitution/removal/consent policy
- any route that creates multiple fulfillment outlets for one order

### Inter-outlet transfer

| State | Allowed transitions | Stock effect |
|---|---|---|
| `requested` | `reserved`, `cancelled` | No stock effect until reserve succeeds. |
| `reserved` | `in_transit`, `cancelled` | Source available decreases and source transfer-out increases. |
| `in_transit` | `received`, `return_to_source`, `discrepancy` | No automatic destination availability increase. |
| `received` | `reconciled`, `discrepancy` | Destination stock increases by received quantity; source transfer-out clears. |
| `return_to_source` | `reconciled`, `discrepancy` | Source restored only after physical return receipt. |
| `discrepancy` | `reconciled` | Approved adjustment evidence required. |
| `cancelled` | terminal | Before dispatch, source reservation releases exactly once. |
| `reconciled` | terminal | Included in reconciliation snapshot. |

## Rollback and compensation behavior

V2-062 does not create a second order, split an order, or silently move an order to another outlet as compensation. Compensation preserves the immutable order outlet binding once checkout confirm succeeds.

| Failure point | Compensation | Customer/support behavior | Audit/event |
|---|---|---|---|
| Route preview fails before quote | No stock, price, payment, or order side effect. | Customer receives safe unavailable message; support sees rejected candidate summary. | `outlet.route_no_candidate.v1` |
| Route quote expires or input changes before confirm | Quote invalidated; no reservation or payment handoff. | Customer must re-preview; support cannot force alternate outlet. | `outlet.route_previewed.v1` with invalidation audit |
| Reservation fails during confirm | Release any partial reservation attempt in same transaction; no payment handoff. | Customer sees availability changed. | `outlet.stock_reservation_conflict.v1` |
| Reservation succeeds and payment handoff fails before capture | Release reservation exactly once and keep order unconfirmed or failed per V2-003. | Customer can retry from a fresh quote. | Reservation release audit |
| Payment authorization/capture occurs and fulfillment blocker appears | Follow V2-003/V2-012 refund, void, adjustment, or support exception path; do not re-route silently. | Support explains fixed outlet binding and approved refund/substitution options. | Order exception, refund/adjustment, route mismatch event if applicable |
| Outlet is suspended after order binding | Existing bound orders remain visible; new routing excludes outlet. | Support/ops may cancel, refund, substitute, or manually fulfill only through approved order exception flows. | Suspension audit and route reconciliation |
| Transfer dispatch discrepancy | Move transfer to `discrepancy`; destination stock does not increase until evidence-backed reconcile. | Support/inventory owner follows discrepancy SLA. | `inter_outlet_transfer.state_changed.v1` |
| Rollback from multi-outlet routing | Disable routing/search/operator/transfer flags in order, preserve existing order outlet bindings, route new orders to primary-only, pause new transfers, continue reads/audit/reconciliation. | Support sees rollback banner and tenant incident id. | `outlet.rollback_started.v1`, `outlet.rollback_completed.v1` |

Rollback authority belongs to the named incident commander in the tenant rollout ticket. If a P0 alert fires, SRE may disable production-impact flags immediately and notify the launch DRI after the change; this authority cannot disable RLS, auth, audit, idempotency, authorization, or checkout revalidation.

## Background jobs

| Job | Trigger | Behavior | Production default |
|---|---|---|---|
| `multi_outlet_primary_backfill` | Migration phase | Create and validate one active primary outlet per tenant. | Allowed after migration gate. |
| `multi_outlet_listing_backfill` | Migration phase | Link listing rows to primary outlet or compatibility nulls. | Allowed in dry-run/apply batches with validation. |
| `multi_outlet_stock_backfill` | Migration phase | Link inventory rows to primary outlet and validate no enabled read uses unscoped stock. | Allowed after V2-024 evidence. |
| `outlet_listing_projection` | Listing/stock event | Build UUID outlet facets and freshness metadata. | Staging only until search flag passes. |
| `routing_quote_expirer` | Schedule | Expire stale future route quotes. | Staging only until routing flag passes. |
| `inter_outlet_transfer_reconcile` | Transfer event/schedule | Detect stale transfer and discrepancies. | Staging/internal only until transfer gates pass. |
| `outlet_route_reconcile` | Schedule/incident replay | Verify order outlet, reservation outlet, picker outlet, and delivery pickup match. | Required before production enablement. |
| `outlet_deactivation_guard` | Status change/schedule | Recheck blockers and archive only safe outlets. | Disabled except staging until operator gates pass. |

Jobs process one tenant and one outlet-scoped unit at a time, derive tenant/outlet from persisted rows, and write audit/outbox in the same transaction as state changes where applicable.

## Permissions matrix

| Action | Customer | Picker | Rider | Operator | Owner | Platform support/admin | System |
|---|---|---|---|---|---|---|---|
| View safe availability | Address/cart-safe hints only | Own outlet tasks | Assigned pickup only | Assigned outlets | Tenant-wide | Case-bound or aggregate | Tenant loop |
| Create/update outlet | Denied | Denied | Denied | Denied unless delegated | Step-up, reason | Case-bound, capability, reason | Denied |
| Set primary outlet | Denied | Denied | Denied | Denied | Step-up, reason | Two-person incident path | Denied |
| Manage service areas | Denied | Denied | Denied | Assigned outlet if granted | Tenant-wide with step-up | Case-bound | Denied |
| Edit outlet listing/pricing | Denied | Denied | Denied | Assigned outlet if granted | Tenant-wide | Case-bound | Approved import worker only |
| View picker queue | Denied | Own outlet only | Denied | Assigned outlets | Tenant-wide | Case-bound | Worker read |
| Mutate transfer | Denied | Assigned step only | Denied | Assigned outlets | Tenant-wide | Case-bound/reconciliation | Transition worker only |
| Replay job | Denied | Denied | Denied | Denied | View only | Capability, reason, audit | Idempotent replay |
| Cross-tenant detail | Denied | Denied | Denied | Denied | Denied | Purpose-bound audited case only | One tenant per unit |

All denied cases emit audit without leaking another tenant or outlet existence.

## Support/admin workflows

Support and platform admin access is case-bound, capability-scoped, time-limited, and audited. Support tools must show the same authoritative rows named in the source-of-truth table and must label search, route quote, and analytics data as non-authoritative.

| Workflow | Allowed actor | Required inputs | Allowed action | Forbidden action |
|---|---|---|---|---|
| Explain route/no-candidate decision | Support with active case and `outlet.route.read_support` | Case id, customer/order/cart reference, reason | View redacted candidate summary, safe rejection reasons, versions, and freshness metadata | Reveal exact stock counts, other customers, staff identities, or internal fraud flags to customer |
| Repair primary invariant | Platform admin with `outlet.primary.repair` and incident id | Validation SQL result, reason, step-up, rollback flag state | Run audited repair procedure and route reconciliation | Repair without disabling production-impact flags for affected tenant |
| Listing override investigation | Catalog support with case and `catalog.outlet_listing.read_support` | Tenant, outlet, listing, expected version | View inheritance chain, versions, last actor, projection lag | Mutate product identity, price, MRP, tax, HSN/GST, or UOM outside owning contracts |
| Stock/reservation conflict investigation | Inventory support with case and `inventory.outlet.read_support` | Order/cart hash, outlet, listing, stock version | View stock-version buckets, reservation conflict code, reconciliation links | Manually increase stock or reserve from support view |
| Transfer discrepancy | Inventory owner/admin with `inventory.reconcile.write` | Transfer id, evidence id, discrepancy reason, step-up when stock adjusts | Reconcile with evidence, emit event, notify support | Close discrepancy without evidence or outside SLA |
| Rollback execution | Named incident commander or SRE emergency actor | Rollback id, tenant id, reason, impacted flags | Disable production-impact flags, pause transfers, preserve reads/audit, run reconciliation | Delete outlet/order/stock data or alter historical order outlet binding |

Support SLAs for production multi-outlet tenants are measurable gates: two trained support agents scheduled for the tenant's operating window, one commerce engineer on-call, route/no-candidate cases triaged within 15 minutes during operating hours, P0 route/order mismatches paged immediately, transfer discrepancies acknowledged within 30 minutes and reconciled or escalated within 4 business hours. These values are minimums; stricter tenant contracts override them.

## Security/privacy

- Tenant isolation is enforced before outlet authorization.
- Every outlet-scoped table has `tenant_id` and forced RLS.
- Interactive pools cannot rely on `BYPASSRLS`.
- Outlet object predicates are mandatory for every object route.
- Platform support/admin tenant detail requires capability, case ID, reason, step-up where sensitive, and immutable audit.
- Customer address precision in logs is minimized; exact coordinates are stored only where operationally required and access-controlled.
- Audit, logs, metrics, traces, events, and support exports must not contain bearer tokens, OTPs, payment tokens, raw credentials, raw ERP payloads, full customer address text, or raw evidence URLs.
- Feature flags cannot disable RLS, audit, auth, idempotency, authorization, or checkout revalidation.
- Existing ERP/POS identifiers are import/reconciliation evidence and cannot become authorization or checkout authorities.

### Field privacy treatment

| Data | Classification | Allowed in API response | Allowed in events/metrics/traces | Export/support rule |
|---|---|---|---|---|
| Customer name, phone, full address | Customer PII | Only owning customer or case-bound support through owning specs | Never in V2-062 events/metrics/traces | Case-bound export only through V2-052 |
| Customer geocode | Sensitive location | Never returned by route preview except customer-safe availability | Use address hash or geohash precision 5 maximum | Exact value visible only to delivery/checkout owners with case audit |
| Outlet address and geo point | Merchant operational data | Staff/customer only when needed for pickup/delivery promise | Outlet id may be hashed for analytics; exact geo not in metrics | Tenant owner/support with capability |
| Stock quantity | Merchant confidential inventory | Customer sees availability only, not exact count | Metrics use buckets; events avoid raw quantity except restricted inventory event | Case-bound inventory support |
| Price/MRP/tax versions | Commerce internal | Customer sees final price through pricing owner only | Version hashes allowed | No raw tax evidence in V2-062 export |
| Route candidate reasons | Internal ops/security | Customer receives safe reason codes only | Aggregated reason counts; no outlet names in customer analytics | Support timeline redacts fraud flags |
| Actor/staff identifiers | Staff personal data | Never to customer | Hash in security events, raw id only in sealed audit | Need-to-know support/admin only |

Retention duration is inherited from the V2-052 retention class for operational order evidence, security audit, or aggregate analytics. V2-062 must not introduce a new retention class without Security/Privacy approval.

## Fraud, abuse, and fairness controls

- Route preview is rate-limited by tenant, account, device, IP, address hash, and cart hash. Repeated address/geocode churn, no-candidate probing, or line-by-line stock probing returns customer-safe throttling and emits security metrics.
- Cross-tenant or cross-outlet probes return the V2-004 non-leaking 403/404 behavior and emit `outlet.cross_scope_denied.v1`.
- Support/admin actions require case id, reason, capability, and audit. Bulk route replay, primary repair, and reconciliation require step-up and incident or rollout id.
- Merchant/operator users cannot manually bias routing to a favored outlet, hide eligible outlets from scoring, or override the fairness tuple. Manual exceptions are limited to incident rollback, outlet suspension, service-area update, or listing/stock correction through owning workflows.
- Suspended, fraud-held, deactivation-pending, archived, or policy-blocked outlets are excluded before ranking. Campaign links, preferred-store suggestions, and merchant acquisition flows cannot bypass this exclusion.
- Fairness review runs daily for enabled tenants and compares selected-outlet share to capacity share after controlling for serviceability and inventory. A variance above 20 percentage points for 3 consecutive days requires Product Ops review and either capacity correction, service-area correction, or documented no-action rationale.
- Customer outcome remains first: fairness can only break ties inside the same delivery promise bucket and fee estimate. It cannot choose a materially slower, more expensive, unserviceable, understocked, or lower-confidence outlet.
- Analytics exposed to merchants are aggregate only: no raw customer address, no per-customer route history, no competitor outlet inference, and no exact stock-probe details.

## Failure modes

| Failure | Expected behavior | Recovery | Required test |
|---|---|---|---|
| No active primary outlet | Primary-dependent routes fail `503 tenant.primary_outlet_unavailable`. | Repair primary through audited swap. | Migration and deleted-primary simulation. |
| Primary swap race | One transaction commits; other retries or fails with conflict. | Reload and retry with expected version. | Concurrent swap test. |
| Search facet stale | Response marks stale; checkout ignores search. | Replay projection event. | Stale index E2E. |
| Unknown stock | Treat unavailable. | Revalidate or use approved stock correction/reconciliation path. | Unknown stock fail-closed test. |
| Outlet closes after preview | Confirm fails. | Re-preview or customer edits cart. | Close-between-preview-confirm test. |
| Price/listing changes after preview | Confirm fails with stable problem code. | Customer reviews new preview. | Version conflict test. |
| Transfer cancelled before dispatch | Source reservation releases once. | Idempotent cancel replay. | Duplicate cancel test. |
| Transfer cancelled after dispatch | Moves to return-to-source or discrepancy. | Physical return or discrepancy reconciliation. | Post-dispatch cancel test. |
| Cross-outlet picker mutation | Denied without object leak. | Operator reassigns correctly. | Wrong-outlet negative test. |
| Existing ERP/POS stale export | Import/reconciliation flags row stale; no checkout authority. | New approved import or manual review. | Stale import test. |
| Tenant A probes Tenant B outlet | 404/403 per V2-004 without leak and audit. | Security alert on repeated probes. | Cross-tenant spoof test. |

## Edge cases

- Tenant has no active primary after partial migration.
- Tenant has two primary outlets due to interrupted migration.
- Outlet override disables an inherited active listing.
- Outlet has stock but listing is inactive.
- Listing exists but stock is unknown.
- Service-area polygon changes between preview and confirm.
- Delivery slot exists for the primary outlet but route preview selects another outlet in staging.
- Customer address overlaps multiple future outlet polygons.
- Weighted quantity precision differs between cart, stock, transfer, and reconciliation.
- Transfer receipt quantity is lower than dispatched quantity.
- Staff has tenant membership but no outlet assignment.
- Existing POS/ERP uses outlet-local item codes that conflict across outlets.
- Backfill resumes after worker crash halfway through a tenant.

## UI/UX contract if applicable

V2-013 owns the Store Operations Console shell. V2-062 adds disabled/staging route requirements:

- `/operator/outlets`
- `/operator/outlets/new`
- `/operator/outlets/:outletId`
- `/operator/outlets/:outletId/service-areas`
- `/operator/outlets/:outletId/listings`
- `/operator/outlets/:outletId/transfers`

Each route defines loading, empty, filtered-empty, permission-denied, stale-data, validation-error, conflict, offline, destructive-confirmation, success, and disabled-production-action states.

Production mutations remain disabled until gates pass. Customer UI does not expose outlet selection in v1. Customer-safe message codes for this spec are limited to `available`, `currently_unavailable`, `availability_changed`, `delivery_unavailable_for_address`, and `try_again_later`; none may name internal outlets, exact stock, staff, fraud status, or other tenants. The UI may show delivery-promise changes only from the authoritative route preview response. Partial availability messaging, substitution/removal consent, undo, and `selected_partial_requires_consent` consumption remain blocked until the BLOCKED DECISION is resolved.

## Observability, analytics, and monitoring

Metric labels must use bounded enums and hashed identifiers. No metric, trace, dashboard, or analytics export may include raw customer address, exact coordinates, phone, payment token, raw stock quantity, raw ERP payload, or support free text.

| Metric | Type | Producer | Labels and cardinality budget | Owner | Alert/success use |
|---|---|---|---|---|---|
| `outlet_route_preview_total` | Counter | Routing service | `env`, `tenant_id_hash` <= 100 enabled tenants, `decision`, `mode`, `outlet_count_bucket`, `candidate_truncated` | Commerce Platform | Success: selected_full >= 98% for known-serviceable staging fixtures |
| `outlet_route_preview_latency_ms` | Histogram | Routing service | `env`, `mode`, `outlet_count_bucket`; buckets 50/100/250/500/1000/2000 | Commerce Platform/SRE | P1 if p95 > 500 ms for 15 minutes in enabled production tenant |
| `outlet_route_no_candidate_total` | Counter | Routing service | `env`, `tenant_id_hash`, `safe_reason_code`, `mode` | Product Ops | P1 if no-candidate rate > 5% for 30 minutes after enablement |
| `outlet_primary_swap_total` | Counter | Outlet service | `env`, `tenant_id_hash`, `reason_code`, `result` | Commerce Platform | P1 on failed repair; audit review on any production swap |
| `outlet_listing_override_total` | Counter | Catalog service | `env`, `tenant_id_hash`, `inheritance_mode`, `sale_status`, `source` | Catalog/Inventory | Projection lag and override-volume dashboard |
| `outlet_stock_reservation_conflict_total` | Counter | Reservation service | `env`, `tenant_id_hash`, `conflict_code`, `stock_bucket`, `mode` | Catalog/Inventory/SRE | P1 if conflict rate > 2% of confirms for 15 minutes |
| `inter_outlet_transfer_state_total` | Counter | Transfer service | `env`, `tenant_id_hash`, `from_state`, `to_state`, `reason_code` | Inventory Ops | Transfer funnel and discrepancy SLA |
| `inter_outlet_transfer_stale_seconds` | Gauge | Transfer reconciler | `env`, `tenant_id_hash`, `state` | Inventory Ops/SRE | P1 if any production transfer stale > 4 business hours |
| `outlet_search_projection_lag_seconds` | Gauge | Search projection worker | `env`, `tenant_id_hash`, `projection_type` | Search/Catalog | P1 if p95 > 120 seconds for enabled search |
| `outlet_cross_scope_denied_total` | Counter | Authz layer | `env`, `tenant_id_hash`, `actor_type`, `route_family`, `denial_code` | Security/Privacy | P0 if spike > 5x 7-day baseline or any RLS-disabled signal |
| `multi_outlet_backfill_lag_seconds` | Gauge | Migration runner | `env`, `batch_state` | Commerce Platform/SRE | Rollout blocked if lag remains after migration window |
| `multi_outlet_route_reconcile_mismatch_total` | Counter | Route reconciler | `env`, `tenant_id_hash`, `mismatch_type` | SRE/Commerce Platform | P0 if > 0 in production |
| `outlet_selected_distribution_ratio` | Gauge | Analytics aggregator | `env`, `tenant_id_hash`, `outlet_id_hash`, `capacity_bucket` <= 25 outlets per tenant | Product Ops/Security | Fairness review if variance > 20 pp for 3 consecutive days |
| `outlet_rollback_state_total` | Counter | Rollout controller | `env`, `tenant_id_hash`, `rollback_state`, `reason_code` | SRE | Incident and rollback evidence |

Required traces:

- `outlet.resolve_primary`: includes tenant hash, resolver path, primary outlet hash, version, and failure code.
- `outlet.route_candidates`: includes decision version, candidate count, filter reason counts, ranking tuple hashes, and route graph age.
- `outlet.resolve_listing`: includes listing mode, listing version hash, price/MRP version hash, and conflict code.
- `outlet.reserve_stock`: includes stock version hash, reservation result, and conflict code.
- `checkout.confirm_outlet`: includes routing quote id, selected outlet hash, order id hash, reservation id hash, and compensation branch.
- `outlet.search_project`: includes source event id, projection version, lag seconds, and stale flag.
- `transfer.reserve`, `transfer.dispatch`, `transfer.receive`, `transfer.reconcile`: include transfer id, state version, idempotency replay flag, and discrepancy code.

Dashboard panels and acceptance queries:

| Dashboard | Query/panel requirement | Owner | Gate |
|---|---|---|---|
| Primary backfill | Count tenants with `active_primary_count <> 1`; must be zero before rollout | Commerce Platform | Foundation migration |
| Route decisions | `sum by(decision,safe_reason_code)(rate(outlet_route_preview_total[5m]))` and no-candidate trend | Product Ops | Staging and production enablement |
| Candidate health | Distribution of candidate counts, truncation, fatal reason counts, route graph age | Commerce Platform/SRE | Routing readiness |
| Listing/inventory conflicts | Override changes, stock conflicts, unknown stock, price/MRP conflicts | Catalog/Inventory | Checkout readiness |
| Search projection | p50/p95 lag and stale document count | Search/Catalog | Search flag gate |
| Transfer aging | Transfer state counts and stale seconds by tenant | Inventory Ops | Transfer flag gate |
| Security denials | Cross-scope denial rate by actor type and route family | Security/Privacy | Security gate |
| Fairness distribution | Selected share vs capacity share by outlet, with serviceability-normalized denominator | Product Ops | Daily production review |
| Rollback state | Active rollback id, flags disabled, orders preserved, transfers paused, reconciliation result | SRE | Rollback drill and incidents |

Alert thresholds:

- P0: `multi_outlet_route_reconcile_mismatch_total > 0` for any production tenant.
- P0: RLS disabled, auth bypass detected, or cross-tenant successful access evidence.
- P0: payment captured for an order with missing or mismatched `fulfillment_outlet_id`.
- P1: primary outlet resolver returns `tenant.primary_outlet_unavailable` for an enabled tenant.
- P1: route preview p95 latency > 500 ms for 15 minutes.
- P1: no-candidate rate > 5% for 30 minutes after enablement, excluding planned closure windows.
- P1: stock reservation conflict rate > 2% of checkout confirms for 15 minutes.
- P1: search projection p95 lag > 120 seconds after search flag enablement.
- P1: any production transfer remains unreconciled beyond 4 business hours.
- P2: deactivation pending longer than 2 business days or fairness variance > 20 percentage points for 3 consecutive days.

## Testing plan

Every test fixture must pin tenant id, outlet ids, service-area versions, listing versions, stock versions, price versions, route graph snapshot time, feature flags, and expected output. Tests must not rely on wall-clock order except through explicit frozen timestamps.

| Test class | Required deterministic cases |
|---|---|
| Unit | Primary resolver; primary invariant validator; listing inheritance precedence; sale-status most-restrictive resolution; price/MRP conflict mapping; candidate filters; route ranking tuple; fairness tie-break; no-split invariant; transfer state machine; idempotency replay; problem-code mapping; quantity precision |
| Integration | Forced RLS and tenant context; outlet object predicates; serializable primary swap conflict; validation SQL zero/two-primary cases; service-area overlap; stale route graph exclusion; stock reservation by outlet; search projection from listing events; delivery pickup origin; worker derives tenant/outlet from persisted rows |
| Contract | OpenAPI schemas for all routes; generated clients; `Idempotency-Key` replay/mismatch; problem examples; cursor pagination; UUID outlet facets; each outbox event schema version; stale client without `outlet_id`; malformed payloads; privacy redaction snapshots |
| E2E | Single-outlet compatibility; staging multi-outlet full fulfillment; no candidate; stale quote; service-area change between preview and confirm; outlet close between preview and confirm; price/MRP change between preview and confirm; picker scoping; rider pickup origin; transfer requested-to-reconciled; rollback to primary-only |
| Permission/security | Customer own cart; customer other cart; picker own outlet; picker wrong outlet; rider assigned pickup; operator assigned outlet; owner tenant-wide; support with/without case; admin with/without capability; system worker one tenant; expired step-up; revoked membership; cross-tenant spoof; repeated route probe |
| Concurrency | Two primary swaps; two confirmations for last stock; route preview during service-area update; listing override during checkout; transfer cancel versus dispatch; transfer receive versus discrepancy; worker crash after stock reservation; rollback during route preview |
| Migration | Primary outlet backfill; partial resume; duplicate primary repair; zero primary repair; listing/stock outlet backfill; batch size enforcement; safe-disable; rollback; large tenant at platform limits; validation SQL |
| UI | Store Operations route state matrix; disabled production action; permission denied; conflict recovery; stale data; accessibility; visual regression; keyboard operation; long localized outlet/listing names; dark/light themes where supported |
| Observability | Metric labels and cardinality budget; trace span fields; log redaction; alert threshold drills; dashboard panel queries; fairness distribution report; rollback event evidence |

Expected-output fixtures:

- `routing_overlap_priority`: three active outlets with overlapping service areas; expected outlet is the lowest service-area priority even when ETA is slightly higher.
- `routing_eta_bucket_tie`: two outlets with same priority and fee; expected outlet is lower ETA bucket; exact outlet id asserted.
- `routing_fairness_tie`: two outlets equal through load; expected outlet is lower fairness debt; event contains fairness bucket.
- `routing_primary_final_tie`: two outlets equal through fairness; expected primary outlet by lexicographic-independent primary tie-break.
- `routing_no_candidate_unknown_stock`: all listings active, stock unknown; expected preview `decision=no_candidate`, confirm `stock.unknown`.
- `listing_disabled_overrides_default`: tenant default active and outlet disabled; expected `listing.not_sellable_at_outlet`.
- `listing_override_inactive_blocks_default`: tenant default active and outlet override inactive; expected not sellable.
- `listing_override_price_conflict`: active override with stale price version; expected `listing.price_version_conflict`.
- `event_contract_all_types`: one fixture per event in the outbox table, validated against schema version and privacy redaction.
- `rollback_preserves_bound_orders`: existing order keeps original outlet, new orders route primary-only, transfers paused, rollback events emitted.

## Rollout plan

1. Keep all production-impact flags false.
2. Ship expand-only schema, RLS policies, indexes, event fixtures, and generated contracts.
3. Backfill one active primary outlet per tenant in bounded batches.
4. Validate exactly one active primary outlet per tenant.
5. Backfill or compatibility-resolve listing, inventory, order, delivery, picker, and reconciliation `outlet_id` fields.
6. Enable primary-outlet compatibility in staging and prove single-outlet behavior is unchanged.
7. Build outlet route/UI states with production actions disabled.
8. Build staging multi-outlet fixtures for service areas, listing overrides, stock variations, picker/rider scoping, transfers, and reconciliation.
9. Run full contract, permission, migration, concurrency, E2E, UI, and observability suites.
10. Keep production traffic on primary outlet.
11. For any future tenant rollout, create a rollout ticket with named launch DRI, accountable approvers, support staffing, discrepancy owner, incident commander, tenant limits, rollback drill link, and dashboard links.
12. Enable by tenant in this order only after the gate for that capability passes: foundation read paths, outlet-scoped search, operator outlet management, checkout routing, inter-outlet transfer.
13. Each enablement step must run 24 hours in staging or shadow mode with zero P0/P1 alerts, successful route reconciliation, and dashboard evidence.
14. Rollback disables checkout routing first, then outlet-scoped search/operator write paths/transfer creation as needed, falls back new orders to primary outlet, preserves existing order outlet bindings, pauses new transfer creation, keeps recovery/read/audit paths, and runs route reconciliation.
15. Post-rollback exit requires `outlet.rollback_completed.v1`, validation SQL, route reconciliation zero mismatches, support incident summary, and Product Ops/SRE approval to re-enable.

## Production enablement gates

- Named launch DRI, Product Ops approver, Commerce Platform Engineering approver, Catalog/Inventory approver, Fulfillment approver, SRE approver, Support approver, Security/Privacy approver, and incident commander are recorded in the tenant rollout ticket.
- V2-023 staffed support and operational runbook approval: at least two trained support agents during tenant operating hours, one commerce engineer on call, route/no-candidate triage within 15 minutes, transfer discrepancy acknowledgment within 30 minutes, and reconciliation/escalation within 4 business hours.
- Accepted V2-003, V2-024, V2-028, V2-013, V2-057, V2-048, V2-050, V2-051, and V2-052 production evidence.
- Migration dry-run, validation SQL, partial-resume, duplicate-primary repair, zero-primary repair, safe-disable, and rollback evidence.
- Multi-outlet staging tenant smoke covers positive route, no candidate, unknown stock, listing disabled, stale quote, stale service area, price conflict, picker/rider scope, transfer discrepancy, and rollback.
- No unresolved P0/P1 alerts in staging drills and no P2 fairness variance without documented review.
- Support/admin case-bound access, audit evidence, privacy redaction snapshots, and denied-access tests pass.
- Existing POS/ERP import/reconciliation evidence proves Zapna canonical online authority and no live ERP/POS checkout authority.
- Finance/legal approval for outlet-level GST/invoice-series behavior if required by the tenant; otherwise launch ticket states not applicable.
- Explicit flag approval for each tenant and each production-impact capability, with per-step dashboard links and rollback owner.
- Fairness review baseline exists for selected-outlet distribution versus capacity share and is reviewed daily for the first 14 production days.

## BLOCKED DECISIONS

These decisions are not required for foundation-only implementation, but they block production multi-outlet traffic. The spec must not be labelled production-ready until each item is resolved in the tenant rollout ticket or a later numbered spec.

| Owner | Required decision | Engineering gate |
|---|---|---|
| Product Ops | Named launch DRI and named approvers for the first production multi-outlet tenant | Production flags cannot be enabled without a signed rollout ticket |
| Support Lead | Tenant-specific support roster, escalation rota, refund/stock authority, and discrepancy owner | Transfer and checkout-routing flags remain disabled |
| Security/Privacy Lead | Confirm retention classes/durations for route quote, support timeline, security events, and aggregate analytics if V2-052 does not already cover them | Analytics export and production dashboards remain internal-only |
| Finance/Legal | Outlet-level GST, invoice-series, and tax behavior for any tenant that requires per-outlet legal/finance separation | Tenant launch blocked or scoped to tenant-level invoice behavior only |
| Product Ops and Security/Privacy | Future customer-facing partial availability, substitution/removal consent, undo, and messaging policy | `selected_partial_requires_consent` state remains disabled and cannot be consumed |

## Acceptance criteria

- [ ] Contract status and production enablement status are represented separately.
- [ ] Single-outlet tenants keep unchanged behavior through primary outlet compatibility.
- [ ] Every tenant has exactly one active primary outlet after migration.
- [ ] Exactly-one-active-primary is enforced by partial unique index, deferred trigger, serializable swap, validation SQL, and audited repair.
- [ ] Every outlet-scoped table has `tenant_id`, RLS, indexes, and object predicates.
- [ ] Missing `outlet_id` resolves to primary outlet or fails closed.
- [ ] Routing candidate filters, ranking tuple, tie-breaks, no-candidate behavior, and expected selected outlet examples are implemented and tested.
- [ ] Preferred-store, campaign, support, operator, and merchant inputs cannot bypass serviceability, stock, price, listing, order, or fraud filters.
- [ ] Listing inheritance modes, override precedence, sale-status conflicts, price/MRP conflicts, inactive listing behavior, and unknown-stock behavior match the fixtures.
- [ ] Search uses UUID outlet facets and remains non-authoritative.
- [ ] One order binds to exactly one outlet.
- [ ] Split fulfillment, hidden child orders, and cross-outlet checkout allocation are denied by tests.
- [ ] Checkout confirmation revalidates outlet, listing, price, tax inputs, service area, operating state, and stock.
- [ ] Picker and rider scopes cannot cross outlets without explicit future capability.
- [ ] Transfer state machine is idempotent and discrepancy-safe.
- [ ] Existing POS/ERP cannot authorize online checkout or stock reservation.
- [ ] OpenAPI request/response schemas, idempotency behavior, generated-client gates, problem examples, and stale-client behavior pass contract tests.
- [ ] Every outbox event in this spec has producer, consumer, schema version, payload fixture, dedupe key, retry behavior, privacy class, and contract test.
- [ ] Metrics, labels, cardinality budgets, traces, dashboard queries, alert thresholds, owners, and success metrics pass observability tests.
- [ ] Support/admin workflows are case-bound, audited, privacy-redacted, and unable to mutate stock, price, or outlet binding outside owning workflows.
- [ ] Fraud/abuse controls rate-limit route probing, block suspended/fraud-held outlets, audit cross-scope denials, and produce security alerts.
- [ ] Merchant/operator fairness review proves selected-outlet distribution is explainable, capacity-normalized, and subordinate to customer promise.
- [ ] Production rollout has named approvers, support staffing, discrepancy SLA, rollback authority, and per-tenant flag approvals.
- [ ] Rollback drill proves production can return to primary-outlet routing without data loss.

## Definition of done

- Required artifacts in `blocked_unblock_work/V2-062/` exist and `readiness_after.json` parses.
- Shared files, `specs_v2`, and other worker directories are not edited.
- Foundation contract may be implemented only behind default-off flags.
- Production multi-outlet traffic remains deferred and disabled.
- All remaining gates are explicit, owner-addressable, and testable.
- No external provider/platform claims were introduced without official sources.
