spec_id: V2-024
title: Universal Catalog, Listing, and Inventory Data Model
contract_status: Blocked - repaired contract awaiting global foundation and production gates
production_enablement_status: Blocked - pilot catalog approval, GST/legal category approval, inventory reconciliation evidence, V2-001 release evidence, and V2-004/V2-026/V2-048/V2-050/V2-051/V2-052 production evidence required
source_v2_spec: specs_v2/V2-024-universal-catalog-data-model.md
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-024.repair.json
generated_at: 2026-06-15

# V2-024: Universal Catalog, Listing, and Inventory Data Model

## Status

contract_status: Blocked - repaired contract awaiting global foundation and production gates

production_enablement_status: Blocked - pilot catalog approval, GST/legal category approval, inventory reconciliation evidence, V2-001 release evidence, and V2-004/V2-026/V2-048/V2-050/V2-051/V2-052 production evidence required

mvp_classification: MVP core for native catalog/listing/inventory and BYO-ERP Phase 1 assisted import into Zapna canonical backend

This repaired contract closes the V2-024 internal schema/API/event/rollout specification gaps identified by the readiness review, but it is not production-ready and it does not authorize engineering start while the shared go/no-go contract still lists V2-024 as blocked. The engineering gate is stated in `BLOCKED DECISIONS`.

## Owner

Commerce platform owner, with implementation review from catalog, inventory, tax, search, security, integrations, checkout, support, and release owners.

## Summary

Zapna uses one canonical catalog/listing/inventory backend.

- Global platform records: `master_product`, `brand`, `category`, and `master_product_gtin`. These records have no `tenant_id` and are changed only through platform moderation controls.
- Tenant operational records: `store_listing`, `store_listing_barcode`, `store_listing_duplicate_exception`, `inventory_balance`, `inventory_movement_ledger`, `stock_confidence_event`, `catalog_checkout_snapshot`, and import lineage tables. These are tenant-scoped, RLS-protected, and used for tenant/store-specific price, availability, stock, local naming, barcode, import, and checkout evidence.

BYO-ERP Phase 1 is assisted import only. File/manual ERP exports and AI-assisted mapping proposals go through human review, dry-run validation, and reconciliation gates before writing approved rows into Zapna canonical backend. After approved import, Zapna canonical backend is the online commerce source of truth. External ERP/POS may continue for in-store billing, but direct public ERP access and external ERP checkout authority are forbidden.

Search is a stale asynchronous projection. Checkout, picker acceptance, reservations, refunds, invoices, and reconciliation must re-read authoritative listing and inventory rows inside a tenant-scoped transaction.

## Problem

Catalog rows, imported ERP evidence, AI mapping proposals, search documents, and inventory projections can become competing sources of truth unless the authority boundary is explicit and testable. This spec defines the migration-ready schema, RLS policies, API contracts, outbox events, state-transition guards, privacy/retention rules, analytics, tests, rollout thresholds, rollback verification, and support visibility required before this model can be implemented.

## Goals

- Define the canonical global product model and tenant listing/inventory model.
- Provide the reservation target expected by V2-003: tenant, outlet, warehouse, listing, and UOM keyed `inventory_balance`.
- Support BYO-ERP Phase 1 as approved import into canonical Zapna rows with import lineage.
- Enforce paise money storage, MRP caps, HSN/GST hint fields, pack/UOM shape, and weighted quantity precision.
- Block duplicate tenant/outlet sellable listings and barcodes unless an explicit audited exception exists.
- Keep global product identity separate from tenant-owned listing overrides and ERP/POS import evidence.
- Make search, Meilisearch, ERP UI, file imports, AI output, and client caches non-authoritative for checkout.
- Define table schemas, indexes, RLS policies, moderation hooks, import lineage, audit fields, events, permissions, tests, metrics, alerts, support runbooks, rollout gates, and rollback gates.

## Non-Goals

- Meilisearch indexing/ranking worker implementation. V2-018 owns search projection.
- Catalog ingestion UI, GS1 lookup, and dedup review queues. V2-025 and V2-035 own those workflows while consuming this target model.
- Pricing, promotion, tax computation, invoice generation, refunds, and GST rate migration. V2-039, V2-040, and V2-056 own those computations.
- Checkout order state, active stock reservation execution, or payment capture. V2-003 and V2-012 own those flows.
- Multi-outlet routing and inter-outlet transfer flows. V2-062 owns those future flows; V2-024 keeps nullable `outlet_id` compatibility.
- ONDC catalog publication. V2-031 owns ONDC and remains deferred.
- Direct public ERP access, live ERP checkout authority, ERP writeback, sales voucher push, or ERP stock journal mutation.

## Source of Truth

| Data or decision | Source of truth | Non-authoritative copies | Read path | Write path | Audit/event |
|---|---|---|---|---|---|
| Global product identity, brand, category, GTIN, pack/UOM, HSN/GST hints | Global catalog tables in this spec | Search index, import preview, AI output, ERP rows, client cache | Catalog API, moderation API, support evidence view | Catalog mutation service after moderator capability and approval gates | `master_product_version`, `catalog_change_request`, V2-051 global events |
| Tenant sellable listing, local display overrides, ERP evidence | `store_listing` and `store_listing_barcode` | Search documents, operator UI cache, ERP UI, import row preview | Customer/operator catalog APIs and checkout snapshot | Operator override API, approved import apply, moderation apply | Listing source events and audit fields |
| Inventory facts used by online checkout | `inventory_balance` plus append-only `inventory_movement_ledger` | Search availability hint, ERP UI, stock confidence, analytics | Checkout snapshot and V2-003 reservation integration | Approved import/reconciliation workers and V2-057 correction flow | Inventory source events, ledger rows, support audit |
| Checkout catalog evidence | `catalog_checkout_snapshot` | Cart preview, pricing snapshot, payment/order ledgers | Internal checkout/pricing/order services | Internal snapshot API only | Snapshot event and immutable snapshot row |
| Import lineage and validation evidence | `catalog_import_batch`, `catalog_import_row_lineage`, `catalog_import_rejection` | Uploaded raw file, AI prompt/output, reviewer UI | Operator/import review and support evidence views | Import validate/apply workers and owner approval API | Import status/rejection events and audit fields |
| Analytics and dashboards | V2-051 events and metrics emitted by this spec | Raw logs, dashboard materializations | Privacy-safe dashboards only | Event/metric producers named in this spec | Event schema, metric labels, dashboard ownership |

## Users and Personas

- Customer: sees visible, tenant/outlet-scoped listings, display price, MRP hint, and availability state.
- Picker/POS operator: validates barcode, pack, weight, MRP, and assigned line identity against server authority.
- Store operator or manager: reviews tenant listings, import conflicts, blocked rows, local display overrides, and correction requests.
- Store owner: approves BYO import mapping, dry-run evidence, and catalog readiness for the tenant.
- Platform catalog moderator: creates, verifies, merges, archives, and repairs global catalog records under audited controls.
- Integrations worker: imports approved ERP evidence into canonical rows, never as checkout authority before approval.
- Checkout/pricing/order service: reads authoritative listing and inventory snapshots and rejects stale or invalid lines.
- Search indexer: consumes source changes and publishes non-authoritative search documents.
- Support agent: views redacted evidence only with an active support case and tenant/case predicate.

## Assumptions

- V2-004 provides request IDs, RLS setup, tenant context, shared idempotency behavior, migration conventions, route hosting, service principal identity, and the stable error envelope.
- V2-026 provides capabilities, fresh step-up, two-person approval controls, device/session proof, and target-bound step-up tokens for high-risk actions.
- V2-048 provides rollout flags that cannot disable RLS, tenant filtering, audit, MRP checks, duplicate checks, import approval, checkout revalidation, or retention.
- V2-050 provides `/v1` API versioning, cursor rules, problem-code stability, generated-client compatibility, and JSON serialization conventions.
- V2-051 provides outbox event schema registration, additive event compatibility, replay, and consumer fixture validation.
- V2-052 provides immutable audit retention and redaction class registry before production enablement.
- The pilot default is single tenant/single outlet. `outlet_id` is nullable for compatibility and normalized only in unique indexes until V2-062.
- Money is integer paise. Persisted quantities are decimal or integer base units; floats are forbidden.

## Dependencies

### Implementation Interface Dependencies

| Spec | Required Contract | Gate |
|---|---|---|
| V2-004 | RLS, transaction tenant context, idempotency, OpenAPI, error envelope, migration conventions, service principals. | No V2-024 write path may ship without V2-004 request, tenant, and idempotency evidence. |
| V2-026 | Capabilities, step-up action registry, target-bound step-up, two-person approval, support/admin audit identity. | High-risk mutations fail closed when step-up, provider proof, or audit proof is unavailable. |
| V2-048 | Server-side rollout flags and emergency-disable behavior. | Flags cannot bypass RLS, audit, MRP, duplicate, import approval, or checkout revalidation. |
| V2-050 | Route namespace, cursor envelope, problem codes, generated-client policy. | OpenAPI fixtures must validate generated clients before implementation signoff. |
| V2-051 | Event schema and outbox publishing contract. | Event registration and replay fixtures block production enablement. |
| V2-052 | Audit, retention, redaction, legal hold, deletion class registry. | Raw uploads, AI artifacts, import lineage, and snapshots cannot process production tenant data until classes are registered. |
| V2-002 | Integration spine patterns for trusted worker identity and source-event idempotency. | Workers must derive tenant from trusted source objects, not queue hints. |

### Same-Wave Coordination

| Spec | Coordination Requirement |
|---|---|
| V2-003 | Uses `inventory_balance` as reservation target and `catalog_checkout_snapshot` as immutable line evidence. V2-003 owns active reservation state transitions. |
| V2-012 | References listing, UOM, MRP, and inventory snapshot identifiers in payment/refund ledgers. Payments consume frozen pricing totals without recomputation. |
| V2-018 | Consumes source versions and events; search remains display-only and cannot expose exact stock. |
| V2-025 | Produces catalog import/change requests, duplicate candidates, and moderation decisions. |
| V2-035 | Produces approved mapping profiles for BYO import; AI output is candidate evidence only. |
| V2-036 | Applies approved BYO import rows into canonical model only after dry-run/reconciliation gates. |
| V2-039 | Uses listing price/MRP/tax hints as pricing inputs and freezes its own pricing/promotion/tax snapshot. |
| V2-040 | Consumes HSN/UOM/product snapshots for invoices and credit-note adjustments. |
| V2-056 | Consumes HSN/tax category fields and owns GST re-slab behavior. |
| V2-057 | Uses `inventory_balance` and `inventory_movement_ledger` for stock correction evidence. |

### OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | Canonical catalog, listing, inventory, import lineage, quantity/UOM precision, and commerce-model vocabulary for Zapna-owned Postgres/RLS tables. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports reviewed Medusa, Saleor, Spree, Solidus, Vendure, and `shopspring/decimal`. |
| Candidates | Medusa, Saleor, Spree, and Solidus are reference-only commerce-model inputs. Vendure is reference-only with GPLv3/license caution. `shopspring/decimal` is a Go dependency candidate for exact quantity/UOM arithmetic; money remains integer paise. |
| Fork/adapt/build decision | Build Zapna's canonical Postgres/RLS catalog model internally. Do not fork a commerce platform for MVP. Use `shopspring/decimal` only behind a small Zapna quantity/rounding wrapper after dependency approval. |
| Reason for rejecting candidates | Wholesale commerce platforms do not match Zapna's tenant/outlet RLS, BYO import lineage, human-approved AI mapping, quick-commerce checkout authority, and India-specific MRP/GST constraints. |
| License/legal/security approval | Required before adopting any dependency: license review, legal approval, security review, provenance check, vulnerability scan, and maintenance review. Vendure must remain reference-only unless a later legal decision reopens it. |
| Provenance/dependency/SBOM scan requirements | Any adopted dependency must appear in lockfiles, SBOM, vulnerability/advisory scan output, license-policy output, and release evidence before merge. |
| Abstraction boundary/wrapper requirement | Commerce platform concepts may inform schema vocabulary only. Runtime code must use Zapna-owned catalog helpers. Decimal arithmetic must be isolated behind a Zapna `QuantityDecimal`/rounding wrapper so it can be replaced. |
| Rollback/replace plan | If a dependency fails review, keep internal fixed-scale decimal behavior and block the dependency import. Catalog rows, source versions, and mutation helpers remain Zapna-owned and do not depend on external platform schemas. |
| Test fixture/adaptation plan | Add schema comparison notes for referenced commerce platforms, exact quantity/UOM golden tests, JSON string quantity tests, paise invariants, import-lineage fixtures, and source-taxonomy compatibility fixtures. |
| Owner approval evidence | Commerce platform owner, catalog/inventory owner, security, privacy, legal/compliance, SRE/release, and V2-025/V2-033/V2-035 owners must sign off before dependency adoption or enum freeze. |

### Production Gates

- Pilot catalog approval by commerce platform owner and store owner.
- GST/legal category approval for enabled categories, HSN/GST hints, restricted-sale markers, and MRP exemptions.
- Inventory reconciliation evidence with zero unresolved high-severity mismatches for checkout-enabled listings.
- V2-001 release/migration/smoke/rollback evidence.
- V2-004, V2-026, V2-048, V2-050, V2-051, and V2-052 production evidence.
- Support runbook staffing and escalation ownership for P0/P1 catalog incidents.

### Release-Cut Build-Start Patch - 2026-06-16

V2-024 is the canonical authority for product, listing, inventory, MRP, and tax-hint fields after an import row is approved and applied. BYO ERP rows, AI mapping output, QR payloads, barcode scans, search documents, Meilisearch records, and client caches are hints or lookup inputs only; they cannot authorize checkout, reservation, pricing, MRP acceptance, tax snapshot input, fulfillment outlet choice, or inventory availability without re-reading V2-024 canonical rows in tenant context.

Tenant/outlet scope normalization is required even in the single-outlet MVP. All write paths, import apply workers, barcode/QR lookup routes, search projections, checkout snapshots, and support evidence must carry `tenant_id` and normalized `outlet_id` semantics consistently, using the spec's nullable `outlet_id` compatibility only at defined schema/index boundaries. Queue payloads and client-provided outlet hints are never authority for tenant/outlet scope.

## BLOCKED DECISIONS

| ID | Owner | Required decision | Engineering gate |
|---|---|---|---|
| V2-024-BD-001 | Program owner plus platform architecture council | Confirm whether V2-024 engineering may start before the shared global no-go is lifted for V2-001, V2-004, V2-026, V2-048, V2-050, V2-051, and V2-052. | Until approved in writing, V2-024 remains blocked for engineering start and production enablement even though this spec contains the repaired internal contract. |
| V2-024-BD-002 | Security/privacy owner plus V2-052 owner | Register the exact retention/redaction/legal-hold classes named in this spec or provide the canonical replacement class names. | No production tenant raw ERP upload, raw AI prompt/output, import lineage, checkout snapshot, or support evidence processing may be enabled until V2-052 registration is complete. |
| V2-024-BD-003 | Tax/legal owner plus commerce platform owner | Approve pilot category list, HSN/GST hint handling, restricted-sale markers, and MRP exemption categories for the first tenant. | No customer-visible checkout for affected categories until the approval artifact is attached to the pilot release gate. |

## User Journeys

1. Customer browses search results. Search returns visible listing IDs, display price/MRP hints, availability state, listing version, and `search_indexed_at`. Checkout must revalidate.
2. Customer confirms checkout. Checkout calls the internal snapshot function inside tenant context, locks listings and inventory balances in deterministic order, rejects stale listing/MRP/UOM/stock facts, and passes accepted snapshots to pricing and reservation.
3. Store owner imports ERP data. The owner uploads a file/manual ERP export, AI mapping proposes field matches, a human reviewer approves the profile, dry run validates rows, reconciliation gates pass, and approved rows write canonical `store_listing` and `inventory_balance` records with lineage.
4. Picker scans a product. The server matches GTIN or tenant barcode, verifies listing/order line/UOM/MRP/weight tolerance, and returns a status. Client parsing is evidence only.
5. Platform moderator merges duplicate global products. The moderator previews blast radius, obtains required approval, moves active GTINs/listing links in one transaction, writes versions/audit, and emits source-change events.
6. Store operator requests a local correction. Tenant staff edit safe local overrides or submit change requests. They cannot directly mutate global identity, HSN, GTIN, category, pack, or brand fields.
7. Support investigates a catalog incident. Support opens the redacted evidence view through an active case, sees safe hashes, versions, events, rejection reasons, and rollback/repair actions, and cannot view raw ERP files or raw AI prompts.

## Functional Requirements

### Catalog Identity

- FR-024-001: Global tables are `master_product`, `brand`, `category`, and `master_product_gtin`; none may contain `tenant_id`.
- FR-024-002: Tenant tables are `store_listing`, `store_listing_barcode`, `store_listing_duplicate_exception`, `inventory_balance`, `inventory_movement_ledger`, `stock_confidence_event`, `catalog_checkout_snapshot`, and import lineage tables; all require RLS where tenant-scoped.
- FR-024-003: New code must not write stale `catalog_product`, `store_sku`, or `store_sku_price` names. Compatibility views, if needed, are read-only, telemetry-instrumented, and removal-dated.
- FR-024-004: Every source row carries `source_version BIGINT NOT NULL DEFAULT 1`; accepted mutations increment source version exactly once in the same transaction.
- FR-024-005: Source-change events emit only after commit through V2-051 outbox.

### Global Product and GTIN Rules

- FR-024-006: `master_product` represents product identity plus pack/UOM shape, not a tenant sellable SKU.
- FR-024-007: Active GTINs live only in `master_product_gtin`; one GTIN may be active on at most one master product globally.
- FR-024-008: Canonical names, brand, category, HSN, GST hint, pack size, base UOM, GTIN, return category, storage class, and substitution family are cross-tenant blast-radius fields requiring platform catalog capability, reason, audit, and moderation hook.
- FR-024-009: Global merge requires preview and two-person approval when more than 10 active tenant listings are affected, when HSN/GST category changes, when GTIN moves, or when pack/UOM changes.

### Tenant Listing Rules

- FR-024-010: `store_listing` is the canonical tenant sellable listing. It may be mapped to a `master_product` or remain local/unmapped with `master_product_id IS NULL`.
- FR-024-011: `erp_item_code` is tenant-scoped import evidence. Customers, pickers, and operator clients cannot invent it.
- FR-024-012: `store_listing.status` values are `imported`, `needs_mapping`, `active`, `hidden`, `blocked`, `discontinued`, and `archived`.
- FR-024-013: Checkout eligibility requires `status='active'`, `visibility='visible'`, valid MRP/price constraints, valid quantity/UOM constraints, fresh `inventory_balance`, and non-unknown inventory.
- FR-024-014: Tenant display overrides are limited to `custom_name`, image reference, visible aliases, display rank, visibility, substitution override, and return-policy override.
- FR-024-015: Listing version increments on any field used by search, pricing, checkout, picker, invoice, or support snapshots.

### BYO-ERP Phase 1 Import

- FR-024-016: V2-024 must not define an independent import source taxonomy. Persisted/API-visible import source fields used by catalog import must align with the V2-032/V2-033/V2-025/V2-035 taxonomy before codegen: V2-029 owns `upload.kind`, V2-032 owns public `source_key` and `transport_class`, V2-033 owns `adapter_id` and `dialect_id`, V2-035 owns mapping-run `source`, and V2-025 owns the import batch `catalog_import_source_type` used by validation/apply. Until the registry steward publishes the accepted taxonomy fixture, code must reject legacy `manual_file`, `file_drop`, `operator_csv`, `byo_erp_export`, `file_manual_erp_import`, and `generic_file_drop` in new API/DB/event/client enum surfaces except explicit migration or compatibility rejection logic.
- FR-024-017: AI mapping output is candidate evidence only. Human approval is required before a mapping profile can write canonical rows.
- FR-024-018: Approved imports write into Zapna canonical tables, not a parallel external catalog. After approval, Zapna canonical backend is online commerce source of truth.
- FR-024-019: Every imported row must reference `catalog_import_batch`, `catalog_import_row_lineage`, source digest, mapping profile id/version, reviewer, validation status, and applied target version.
- FR-024-020: Import rows with missing required fields, MRP violation, quantity precision loss, duplicate conflict, invalid GST/HSN shape, stock parse failure, or LLM security warning are held for review and not customer-visible.
- FR-024-021: External ERP/POS may continue for in-store billing, but it cannot authorize Zapna checkout, reservation, online order state, payment, refund, invoice, or inventory reservation.

### MRP and Price Constraints

- FR-024-022: All money fields use integer paise.
- FR-024-023: Packaged goods require `mrp_paise > 0`, `mrp_source`, and `mrp_verified_at` before checkout.
- FR-024-024: Packaged goods checkout fails when `display_price_paise > effective_mrp_paise`.
- FR-024-025: `effective_mrp_paise` is the lower of listing MRP and selected active lot/package MRP when a lot is selected; otherwise listing MRP is used and picker validation re-checks lot evidence.
- FR-024-026: Loose/non-MRP categories require an allowed exemption reason: `loose_fresh`, `weighed_at_pick`, `non_packaged`, or `service_line`.
- FR-024-027: Lowering MRP below current display price sets listing `status='blocked'` until price is corrected.
- FR-024-028: Changing MRP after checkout preview invalidates preview through listing-version change.

### Quantity Precision and UOM

- FR-024-029: Persisted quantities use `NUMERIC(14,3)` unless stored as integer `*_milliunits`.
- FR-024-030: JSON API quantities are strings matching `^[0-9]+(\.[0-9]{1,3})?$`; JSON numbers and floats are rejected.
- FR-024-031: `quantity_mode` values are `unit_packaged`, `weighted_loose`, `volume_loose`, and `variable_each`.
- FR-024-032: Unit packaged listings use scale 0, `min_order_qty=1.000`, and `order_increment_qty=1.000`.
- FR-024-033: Weighted and volume loose listings require base UOM, sale UOM, precision scale, minimum quantity, increment, weighing flag, and tolerance policy.
- FR-024-034: Weighted line pricing uses decimal arithmetic and rounds half-up to nearest paise at line level.
- FR-024-035: Reservation, pick, substitution, return, refund, invoice, and reconciliation payloads preserve quantity precision and UOM from the accepted checkout snapshot.

### Duplicate SKU and Barcode Rules

- FR-024-036: Non-archived `store_listing` rows are unique by `(tenant_id, outlet_id_normalized, erp_item_code)` when `erp_item_code IS NOT NULL`. This resolves the prior active-only/non-archived conflict: ERP item code identity is non-archived unique; active sellable product identity has its own active-only uniqueness rule.
- FR-024-037: Active sellable listings are unique by `(tenant_id, outlet_id_normalized, master_product_id, pack_size_value, pack_size_uom, sale_uom)` unless a valid duplicate exception exists.
- FR-024-038: Active tenant barcodes are unique by `(tenant_id, outlet_id_normalized, barcode_value)`.
- FR-024-039: Local unmapped listings are duplicate-checked by normalized local name, pack size, and sale UOM.
- FR-024-040: Allowed duplicate exception reasons are `batch_mrp`, `expiry_lot`, `erp_migration_overlap`, `private_label_alias`, and `supplier_pack_variant`.
- FR-024-041: Duplicate exception reasons requiring expiry are `batch_mrp`, `expiry_lot`, and `erp_migration_overlap`; `private_label_alias` and `supplier_pack_variant` may have `expires_at IS NULL` only when `review_cycle_days=180`, `customer_visible_flag=true`, and owner/platform approval evidence exists.
- FR-024-042: Duplicate scanner creates candidates only. It must not auto-merge or auto-hide sellable listings.

### Inventory and Stock Authority

- FR-024-043: `inventory_balance` is the authoritative online reservation target, keyed by tenant, outlet, warehouse, listing, and UOM.
- FR-024-044: `qty_available` is generated or transactionally maintained as `qty_on_hand - qty_reserved - qty_blocked`.
- FR-024-045: Checkout uses locked rows or atomic conditional updates, not search availability or ERP UI.
- FR-024-046: Unknown, stale, timeout, blocked, negative-unresolved, or reconciling inventory is unavailable.
- FR-024-047: Inventory source freshness is represented by `inventory_state`, `source_authority`, `source_version`, `source_event_id`, `last_synced_at`, `fresh_until`, and `reconciliation_status`.
- FR-024-048: BYO-imported stock becomes online-authoritative only after approved import plus reconciliation evidence. Before that it is browse-only or unavailable.
- FR-024-049: `inventory_movement_ledger` is append-only and records every balance-changing event with before/after quantities, source event id, idempotency scope/key, actor, and references.
- FR-024-050: `stock_confidence_event` affects display/routing confidence only. It does not change `qty_available`.
- FR-024-051: Search, AI imports, QR/preference flows, and analytics cannot expose exact stock or mutate stock outside approved `inventory_balance`/`inventory_movement_ledger` contracts.

### Tax and Category Fields

- FR-024-052: `master_product.hsn_code` stores a catalog hint and must be 4, 6, or 8 digits when present.
- FR-024-053: `default_gst_rate_bps` and `default_cess_rate_bps` are hints only. Checkout/invoice tax authority remains V2-039/V2-040/V2-056.
- FR-024-054: `category` is global and hierarchical with path fields, depth, leaf marker, display order, restriction marker, and status.
- FR-024-055: Category changes increment affected source versions and emit source-change events.
- FR-024-056: Restricted sale behavior is not implemented here; V2-046 consumes marker fields.

### Search Versus Checkout Authority

- FR-024-057: Search responses may expose display price, MRP, availability state, and confidence as hints only.
- FR-024-058: Checkout confirm must call the internal catalog checkout snapshot and reject changed listing version, price, MRP, UOM, HSN, precision, visibility, or inventory state.
- FR-024-059: API-proxied search is MVP default. Direct Meilisearch tenant tokens are not required.
- FR-024-060: Search documents must never include exact stock quantity, raw ERP item cost, duplicate exception internals, non-visible listings, raw import rows, raw mapping examples, or identity-linked search text.

### Moderation Hooks

- FR-024-061: Global product changes, GTIN changes, HSN/GST hint changes, category moves, pack/UOM changes, duplicate exceptions, and global merges create `catalog_change_request` rows or accepted source events.
- FR-024-062: `catalog_change_request` stores proposed fields, current snapshot, submitter, source type, risk flags, status, and evidence references.
- FR-024-063: Approved changes apply through one catalog mutation service that writes version, audit, lineage, and source events.

## Non-Functional Requirements

- Checkout snapshot p95 latency must be <= 150 ms for carts up to 50 lines with warm database caches.
- Barcode validation p95 latency must be <= 250 ms excluding image upload or external provider calls.
- Import dry-run for 50,000 rows must produce validation results and lineage hashes without customer exposure.
- Backfills and imports must be resumable, observable per batch, and safe to pause.
- No customer endpoint may leak whether another tenant carries a global product, GTIN, ERP item code, or listing.
- Interactive admin paths must not use broad RLS-bypass connections for tenant listing or inventory detail.
- Global catalog moderation and import application must support rollback or compensating repair inside the retention window.

## Domain Invariants

- Global product identity and tenant sellable listing identity are separate.
- Tenant-owned listing overrides and imports do not directly mutate global catalog fields.
- Zapna canonical backend is online commerce source of truth after approved import.
- External ERP/POS is never checkout, reservation, payment, refund, invoice, or online inventory authority in Phase 1.
- Search, client cache, ERP UI, AI output, import preview, analytics materializations, and Meilisearch are never checkout authority.
- A packaged SKU cannot be sold above effective MRP.
- Missing MRP blocks checkout for packaged SKUs.
- Loose/weighted quantities use decimal or integer base-unit precision, never float.
- Unknown or unreconciled inventory is unavailable inventory.
- Every accepted checkout line has immutable catalog, listing, MRP, tax hint, UOM, quantity precision, and inventory target snapshot references.
- Every inventory balance change has an append-only movement ledger row.
- Every approved import row has lineage back to source batch, row digest, mapping profile, reviewer, and applied target version.
- Compatibility names are read-only views only; new writes use canonical names.

## Data Model

Implementation must generate Postgres DDL equivalent to this contract. DDL may split constraints by name, but table names, column names, types, nullability, defaults, enum values, FK targets, generated columns, partial unique indexes, and RLS behavior are normative.

### Enum Catalog

| Enum | Values |
|---|---|
| `catalog_global_status` | `draft`, `active`, `hidden`, `blocked`, `archived` |
| `store_listing_status` | `imported`, `needs_mapping`, `active`, `hidden`, `blocked`, `discontinued`, `archived` |
| `listing_visibility` | `visible`, `hidden`, `internal_only` |
| `quantity_mode` | `unit_packaged`, `weighted_loose`, `volume_loose`, `variable_each` |
| `barcode_status` | `pending`, `active`, `blocked`, `expired`, `archived` |
| `duplicate_exception_reason` | `batch_mrp`, `expiry_lot`, `erp_migration_overlap`, `private_label_alias`, `supplier_pack_variant` |
| `duplicate_exception_status` | `pending`, `active`, `expired`, `revoked`, `archived` |
| `inventory_state` | `in_sync`, `stale`, `unknown`, `blocked`, `reconciling` |
| `inventory_reconciliation_status` | `not_required`, `pending`, `matched`, `mismatch`, `negative_unresolved`, `repairing` |
| `inventory_source_authority` | `zapna_canonical`, `approved_byo_import`, `manual_reconciliation`, `v2_057_correction` |
| `inventory_movement_type` | `import_set`, `reservation_hold`, `reservation_release`, `reservation_commit`, `manual_adjustment`, `reconciliation_adjustment`, `repair_compensation` |
| `stock_confidence_event_type` | `scan_confirmed`, `picker_shortage`, `customer_missed`, `inventory_timeout`, `manual_confidence_override`, `nightly_decay` |
| `catalog_checkout_snapshot_status` | `created`, `accepted`, `rejected`, `expired`, `superseded`, `voided_by_repair` |
| `catalog_import_source_type` | Pending registry-steward acceptance; do not generate code from this V2-024 row until reconciled with V2-025/V2-032/V2-033/V2-035. Legacy values `manual_file`, `file_drop`, `operator_csv`, `byo_erp_export`, `file_manual_erp_import`, and `generic_file_drop` are rejected except migration compatibility. |
| `catalog_import_batch_status` | `uploaded`, `scanning`, `mapped`, `validating`, `validation_failed`, `needs_review`, `ready_for_approval`, `approved`, `applying`, `applied`, `cancelled`, `rejected`, `rolled_back_by_repair` |
| `catalog_import_validation_status` | `pending`, `valid`, `warning`, `rejected`, `applied`, `superseded` |
| `catalog_change_request_status` | `submitted`, `needs_review`, `approved`, `applied`, `rejected`, `cancelled`, `rolled_back_by_repair` |

### Common Columns and RLS

- `id UUID PRIMARY KEY DEFAULT gen_random_uuid()` on every table.
- `created_at TIMESTAMPTZ NOT NULL DEFAULT now()` on every table.
- `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()` on mutable tables. Append-only tables omit updates except repair metadata explicitly listed.
- Mutable source tables include `source_version BIGINT NOT NULL DEFAULT 1 CHECK (source_version > 0)`.
- Actor fields use `{actor_type TEXT NOT NULL, actor_id UUID NULL, actor_hash TEXT NULL}` when a human/service actor is required. Human support/admin reads must hash actor identifiers in analytics and logs.
- Tenant tables include `tenant_id UUID NOT NULL`; RLS policy is `tenant_id = current_setting('app.tenant_id', true)::uuid` for interactive roles. Service principals may bypass only through V2-004 named policies that set `app.service_principal`, reload tenant from the trusted source row, and emit audit.
- `outlet_id_normalized` is a generated column: `COALESCE(outlet_id, '00000000-0000-0000-0000-000000000000'::uuid)`. Business code must not use the zero UUID as a real outlet.
- All money columns are `BIGINT` paise with `CHECK (value >= 0)`. All quantity columns are `NUMERIC(14,3)` with `CHECK (value >= 0)` unless explicitly named `*_milliunits`.

### Global Tables

| Table | Columns | Constraints, indexes, and RLS |
|---|---|---|
| `brand` | `id`, `canonical_name TEXT NOT NULL`, `normalized_name TEXT GENERATED ALWAYS AS (lower(trim(canonical_name))) STORED`, `aliases JSONB NOT NULL DEFAULT '[]'`, `domain TEXT NULL`, `logo_upload_id UUID NULL`, `status catalog_global_status NOT NULL DEFAULT 'draft'`, `source_version`, `created_at`, `updated_at` | No `tenant_id`; `UNIQUE(normalized_name) WHERE status='active'`; no RLS; writes require `catalog.global.write`; emits `catalog.brand.changed.v1`. |
| `category` | `id`, `parent_id UUID NULL REFERENCES category(id)`, `slug TEXT NOT NULL`, `display_name TEXT NOT NULL`, `path_ids UUID[] NOT NULL DEFAULT '{}'`, `path_slugs TEXT[] NOT NULL DEFAULT '{}'`, `depth INT NOT NULL DEFAULT 0`, `is_leaf BOOLEAN NOT NULL DEFAULT true`, `restriction_marker TEXT NULL`, `display_order INT NOT NULL DEFAULT 0`, `status catalog_global_status NOT NULL DEFAULT 'draft'`, `source_version`, `created_at`, `updated_at` | No `tenant_id`; `UNIQUE(slug)`; `CHECK(parent_id IS NULL OR parent_id <> id)`; cycle prevention trigger required; indexes `category_parent_order_idx(parent_id, display_order)` and `category_path_gin_idx USING GIN(path_slugs)`; emits `catalog.category.changed.v1`. |
| `master_product` | `id`, `canonical_name_en TEXT NOT NULL`, `normalized_name TEXT GENERATED ALWAYS AS (lower(trim(canonical_name_en))) STORED`, `brand_id UUID NULL REFERENCES brand(id)`, `category_id UUID NOT NULL REFERENCES category(id)`, `pack_size_value NUMERIC(14,3) NOT NULL`, `pack_size_uom TEXT NOT NULL`, `base_uom TEXT NOT NULL`, `sale_uom TEXT NOT NULL`, `quantity_mode quantity_mode NOT NULL`, `hsn_code TEXT NULL`, `default_gst_rate_bps INT NULL`, `default_cess_rate_bps INT NULL`, `return_category TEXT NULL`, `storage_class TEXT NULL`, `restricted_sale_marker TEXT NULL`, `substitution_family_id UUID NULL`, `status catalog_global_status NOT NULL DEFAULT 'draft'`, `source_version`, `created_at`, `updated_at` | No `tenant_id`; `CHECK(pack_size_value > 0)`; `CHECK(hsn_code IS NULL OR hsn_code ~ '^[0-9]{4}([0-9]{2})?([0-9]{2})?$')`; `CHECK(default_gst_rate_bps IS NULL OR default_gst_rate_bps BETWEEN 0 AND 4000)`; indexes `master_product_status_category_idx(status, category_id)`, `master_product_brand_idx(brand_id)`, `master_product_hsn_idx(hsn_code)`, `master_product_name_trgm_idx USING GIN(canonical_name_en gin_trgm_ops)`; emits `catalog.master_product.changed.v1`. |
| `master_product_gtin` | `id`, `master_product_id UUID NOT NULL REFERENCES master_product(id)`, `gtin TEXT NOT NULL`, `status catalog_global_status NOT NULL DEFAULT 'draft'`, `valid_from TIMESTAMPTZ NOT NULL DEFAULT now()`, `valid_to TIMESTAMPTZ NULL`, `source TEXT NOT NULL`, `source_version`, `created_at`, `updated_at` | No `tenant_id`; `CHECK(gtin ~ '^[0-9]{8,14}$')`; `UNIQUE(gtin) WHERE status='active' AND valid_to IS NULL`; index `master_product_gtin_master_idx(master_product_id)`; emits `catalog.master_product.changed.v1`. |
| `master_product_version` | `id`, `master_product_id UUID NOT NULL REFERENCES master_product(id)`, `change_type TEXT NOT NULL`, `before_snapshot JSONB NOT NULL`, `after_snapshot JSONB NOT NULL`, `actor_type TEXT NOT NULL`, `actor_id UUID NULL`, `approver_actor_id UUID NULL`, `reason TEXT NOT NULL`, `source_event_id UUID NULL`, `created_at` | Append-only; no `tenant_id`; no updates/deletes except retention-governed redaction of actor hashes; index `master_product_version_product_idx(master_product_id, created_at DESC)`; support view redacts actor id unless active case. |
| `catalog_change_request` | `id`, `tenant_id UUID NULL`, `scope TEXT NOT NULL CHECK(scope IN ('global','tenant'))`, `target_type TEXT NOT NULL`, `target_id UUID NULL`, `proposed_fields JSONB NOT NULL`, `current_snapshot JSONB NOT NULL`, `submitter_actor_type TEXT NOT NULL`, `submitter_actor_id UUID NULL`, `source_type TEXT NOT NULL`, `risk_flags TEXT[] NOT NULL DEFAULT '{}'`, `status catalog_change_request_status NOT NULL DEFAULT 'submitted'`, `evidence_refs JSONB NOT NULL DEFAULT '[]'`, `decision_reason TEXT NULL`, `approved_by UUID NULL`, `approved_at TIMESTAMPTZ NULL`, `applied_at TIMESTAMPTZ NULL`, `source_version`, `created_at`, `updated_at` | `tenant_id` nullable only for global requests; RLS applies when `tenant_id IS NOT NULL`; indexes `catalog_change_request_queue_idx(status, target_type, created_at)` and `catalog_change_request_target_idx(target_type, target_id)`; emits `catalog.change_request.status_changed.v1`. |

### Tenant Tables

| Table | Columns | Constraints, indexes, and RLS |
|---|---|---|
| `store_listing` | `id`, `tenant_id`, `outlet_id UUID NULL`, `outlet_id_normalized`, `master_product_id UUID NULL REFERENCES master_product(id)`, `erp_item_code TEXT NULL`, `local_name TEXT NOT NULL`, `custom_name TEXT NULL`, `normalized_local_name TEXT GENERATED ALWAYS AS (lower(trim(coalesce(custom_name, local_name)))) STORED`, `image_upload_id UUID NULL`, `display_price_paise BIGINT NOT NULL`, `mrp_paise BIGINT NULL`, `mrp_source TEXT NULL`, `mrp_verified_at TIMESTAMPTZ NULL`, `mrp_exemption_reason TEXT NULL`, `pack_size_value NUMERIC(14,3) NOT NULL`, `pack_size_uom TEXT NOT NULL`, `base_uom TEXT NOT NULL`, `sale_uom TEXT NOT NULL`, `quantity_mode quantity_mode NOT NULL`, `precision_scale INT NOT NULL DEFAULT 0`, `min_order_qty NUMERIC(14,3) NOT NULL DEFAULT 1.000`, `order_increment_qty NUMERIC(14,3) NOT NULL DEFAULT 1.000`, `weighing_required BOOLEAN NOT NULL DEFAULT false`, `tolerance_policy JSONB NOT NULL DEFAULT '{}'`, `visibility listing_visibility NOT NULL DEFAULT 'internal_only'`, `status store_listing_status NOT NULL DEFAULT 'imported'`, `listing_version BIGINT NOT NULL DEFAULT 1`, `source_version`, `import_batch_id UUID NULL`, `import_row_lineage_id UUID NULL`, `created_at`, `updated_at` | RLS required; `CHECK(display_price_paise >= 0)`; packaged active/visible listings require `mrp_paise > 0`; `CHECK(mrp_paise IS NULL OR mrp_paise >= 0)`; `CHECK(display_price_paise <= mrp_paise OR mrp_exemption_reason IS NOT NULL OR status <> 'active')`; `UNIQUE(tenant_id, outlet_id_normalized, erp_item_code) WHERE erp_item_code IS NOT NULL AND status <> 'archived'`; active sellable uniqueness by partial unique index or exclusion constraint over `(tenant_id, outlet_id_normalized, master_product_id, pack_size_value, pack_size_uom, sale_uom)` where `status='active'` and no valid duplicate exception; indexes `store_listing_master_idx`, `store_listing_active_idx`, `store_listing_version_idx`; emits `catalog.store_listing.changed.v1`. |
| `store_listing_barcode` | `id`, `tenant_id`, `outlet_id UUID NULL`, `outlet_id_normalized`, `store_listing_id UUID NOT NULL REFERENCES store_listing(id)`, `barcode_value TEXT NOT NULL`, `barcode_type TEXT NOT NULL`, `plu_code TEXT NULL`, `embedded_price BOOLEAN NOT NULL DEFAULT false`, `embedded_weight BOOLEAN NOT NULL DEFAULT false`, `status barcode_status NOT NULL DEFAULT 'pending'`, `valid_from TIMESTAMPTZ NOT NULL DEFAULT now()`, `valid_to TIMESTAMPTZ NULL`, `source_version`, `created_at`, `updated_at` | RLS required; FK tenant consistency trigger required; `CHECK(barcode_value ~ '^[A-Za-z0-9._-]{3,64}$')`; `UNIQUE(tenant_id, outlet_id_normalized, barcode_value) WHERE status='active' AND valid_to IS NULL`; emits `catalog.store_listing_barcode.changed.v1`. |
| `store_listing_duplicate_exception` | `id`, `tenant_id`, `outlet_id UUID NULL`, `outlet_id_normalized`, `listing_id_a UUID NOT NULL REFERENCES store_listing(id)`, `listing_id_b UUID NOT NULL REFERENCES store_listing(id)`, `reason duplicate_exception_reason NOT NULL`, `status duplicate_exception_status NOT NULL DEFAULT 'pending'`, `customer_visible_flag BOOLEAN NOT NULL DEFAULT false`, `expires_at TIMESTAMPTZ NULL`, `review_cycle_days INT NULL`, `approved_by UUID NULL`, `approved_at TIMESTAMPTZ NULL`, `revoked_by UUID NULL`, `revoked_at TIMESTAMPTZ NULL`, `audit_ref TEXT NOT NULL`, `created_at`, `updated_at` | RLS required; `CHECK(listing_id_a < listing_id_b)` using UUID lexical comparison or generated ordered ids; expiry required for `batch_mrp`, `expiry_lot`, `erp_migration_overlap`; no-expiry allowed only for `private_label_alias` and `supplier_pack_variant` with `review_cycle_days=180`; unique active pair `(tenant_id, outlet_id_normalized, listing_id_a, listing_id_b) WHERE status='active'`; emits `catalog.duplicate_exception.changed.v1`. |
| `inventory_balance` | `id`, `tenant_id`, `outlet_id UUID NULL`, `outlet_id_normalized`, `warehouse_code TEXT NOT NULL DEFAULT 'primary'`, `store_listing_id UUID NOT NULL REFERENCES store_listing(id)`, `erp_item_code TEXT NULL`, `stock_uom TEXT NOT NULL`, `qty_on_hand NUMERIC(14,3) NOT NULL DEFAULT 0`, `qty_reserved NUMERIC(14,3) NOT NULL DEFAULT 0`, `qty_blocked NUMERIC(14,3) NOT NULL DEFAULT 0`, `qty_available NUMERIC(14,3) GENERATED ALWAYS AS (qty_on_hand - qty_reserved - qty_blocked) STORED`, `inventory_state inventory_state NOT NULL DEFAULT 'unknown'`, `source_authority inventory_source_authority NOT NULL DEFAULT 'zapna_canonical'`, `source_event_id UUID NULL`, `last_synced_at TIMESTAMPTZ NULL`, `fresh_until TIMESTAMPTZ NULL`, `reconciliation_status inventory_reconciliation_status NOT NULL DEFAULT 'pending'`, `source_version`, `created_at`, `updated_at` | RLS required; `CHECK(qty_on_hand >= 0 AND qty_reserved >= 0 AND qty_blocked >= 0)`; `CHECK(qty_available >= 0 OR reconciliation_status='negative_unresolved')`; `UNIQUE(tenant_id, outlet_id_normalized, warehouse_code, store_listing_id, stock_uom)`; indexes `inventory_balance_checkout_idx(tenant_id, store_listing_id, inventory_state, fresh_until)`, `inventory_balance_stale_idx(tenant_id, last_synced_at) WHERE inventory_state <> 'in_sync'`; emits `catalog.inventory_balance.changed.v1`. |
| `inventory_movement_ledger` | `id`, `tenant_id`, `inventory_balance_id UUID NOT NULL REFERENCES inventory_balance(id)`, `movement_type inventory_movement_type NOT NULL`, `delta_qty NUMERIC(14,3) NOT NULL`, `before_qty_on_hand NUMERIC(14,3) NOT NULL`, `after_qty_on_hand NUMERIC(14,3) NOT NULL`, `before_qty_reserved NUMERIC(14,3) NOT NULL`, `after_qty_reserved NUMERIC(14,3) NOT NULL`, `before_qty_blocked NUMERIC(14,3) NOT NULL`, `after_qty_blocked NUMERIC(14,3) NOT NULL`, `source_event_id UUID NULL`, `source_ref JSONB NOT NULL DEFAULT '{}'`, `idempotency_record_scope TEXT NULL`, `idempotency_record_ref_hash TEXT NULL`, `actor_type TEXT NOT NULL`, `actor_id UUID NULL`, `occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()`, `created_at` | RLS required; append-only; no raw-key uniqueness because replay/conflict authority is the shared V2-004 `idempotency_record`; index `inventory_movement_balance_time_idx(tenant_id, inventory_balance_id, occurred_at DESC)`; emits `catalog.inventory_movement.recorded.v1`. |
| `stock_confidence_event` | `id`, `tenant_id`, `outlet_id UUID NULL`, `store_listing_id UUID NOT NULL REFERENCES store_listing(id)`, `erp_item_code TEXT NULL`, `event_type stock_confidence_event_type NOT NULL`, `weight_delta NUMERIC(6,3) NOT NULL`, `source_actor_type TEXT NOT NULL`, `source_actor_id UUID NULL`, `source_event_id UUID NULL`, `sequence BIGINT NOT NULL`, `occurred_at TIMESTAMPTZ NOT NULL`, `created_at` | RLS required; append-only; does not update inventory quantities; unique source id when provided; emits `catalog.stock_confidence.recorded.v1`; abuse monitor applies to repeated manipulation. |
| `catalog_checkout_snapshot` | `id`, `tenant_id`, `cart_id UUID NULL`, `order_attempt_id UUID NOT NULL`, `store_listing_id UUID NOT NULL REFERENCES store_listing(id)`, `inventory_balance_id UUID NOT NULL REFERENCES inventory_balance(id)`, `master_product_id UUID NULL`, `listing_version BIGINT NOT NULL`, `inventory_source_version BIGINT NOT NULL`, `display_price_paise BIGINT NOT NULL`, `effective_mrp_paise BIGINT NULL`, `hsn_code TEXT NULL`, `default_gst_rate_bps INT NULL`, `base_uom TEXT NOT NULL`, `sale_uom TEXT NOT NULL`, `requested_qty NUMERIC(14,3) NOT NULL`, `quantity_mode quantity_mode NOT NULL`, `status catalog_checkout_snapshot_status NOT NULL DEFAULT 'created'`, `rejection_reason TEXT NULL`, `expires_at TIMESTAMPTZ NOT NULL`, `accepted_at TIMESTAMPTZ NULL`, `source_version`, `created_at` | RLS required; immutable after `accepted`, `rejected`, `expired`, or `voided_by_repair`; `CHECK(requested_qty > 0)`; `CHECK(display_price_paise <= effective_mrp_paise OR effective_mrp_paise IS NULL)`; unique active snapshot `(tenant_id, order_attempt_id, store_listing_id) WHERE status IN ('created','accepted')`; emits `catalog.checkout_snapshot.created.v1`. |

### Import Lineage Tables

| Table | Columns | Constraints, indexes, and RLS |
|---|---|---|
| `catalog_import_batch` | `id`, `tenant_id`, `outlet_id UUID NULL`, `source_type catalog_import_source_type NOT NULL`, `source_system TEXT NULL`, `upload_id UUID NULL`, `mapping_profile_id UUID NOT NULL`, `mapping_profile_version BIGINT NOT NULL`, `source_snapshot_hash TEXT NOT NULL`, `status catalog_import_batch_status NOT NULL DEFAULT 'uploaded'`, `total_rows INT NOT NULL DEFAULT 0`, `valid_rows INT NOT NULL DEFAULT 0`, `warning_rows INT NOT NULL DEFAULT 0`, `rejected_rows INT NOT NULL DEFAULT 0`, `applied_rows INT NOT NULL DEFAULT 0`, `security_warning_rows INT NOT NULL DEFAULT 0`, `approved_by UUID NULL`, `approved_at TIMESTAMPTZ NULL`, `applied_at TIMESTAMPTZ NULL`, `source_version`, `created_at`, `updated_at` | RLS required; `CHECK(total_rows >= valid_rows + warning_rows + rejected_rows)`; applying requires `status='approved'`, human approval, zero rejected blocking rows, and mapping version match; indexes `catalog_import_batch_status_idx(tenant_id, status, created_at DESC)`, `catalog_import_batch_mapping_idx(tenant_id, mapping_profile_id, mapping_profile_version)`; emits `catalog.import_batch.status_changed.v1`. |
| `catalog_import_row_lineage` | `id`, `tenant_id`, `batch_id UUID NOT NULL REFERENCES catalog_import_batch(id)`, `row_ordinal INT NOT NULL`, `source_row_hash TEXT NOT NULL`, `target_table TEXT NOT NULL`, `target_id UUID NULL`, `source_field_hash_map JSONB NOT NULL`, `validation_status catalog_import_validation_status NOT NULL DEFAULT 'pending'`, `error_codes TEXT[] NOT NULL DEFAULT '{}'`, `warning_codes TEXT[] NOT NULL DEFAULT '{}'`, `llm_security_flags TEXT[] NOT NULL DEFAULT '{}'`, `applied_source_version BIGINT NULL`, `applied_listing_version BIGINT NULL`, `applied_inventory_version BIGINT NULL`, `created_at`, `updated_at` | RLS required; no raw source values; `UNIQUE(tenant_id, batch_id, source_row_hash, target_table)`; indexes `catalog_import_row_batch_idx(tenant_id, batch_id, validation_status)`, `catalog_import_row_target_idx(tenant_id, target_table, target_id)`; emits import rejection/status events as needed. |
| `catalog_import_rejection` | `id`, `tenant_id`, `batch_id UUID NOT NULL REFERENCES catalog_import_batch(id)`, `row_lineage_id UUID NOT NULL REFERENCES catalog_import_row_lineage(id)`, `reason TEXT NOT NULL`, `severity TEXT NOT NULL CHECK(severity IN ('info','warning','blocking'))`, `reviewer_decision TEXT NULL CHECK(reviewer_decision IS NULL OR reviewer_decision IN ('accept_with_warning','reject','needs_more_evidence'))`, `safe_message TEXT NOT NULL`, `created_at`, `updated_at` | RLS required; no raw values; support-safe message required; index `catalog_import_rejection_batch_idx(tenant_id, batch_id, severity)`; emits `catalog.import_row.rejected.v1` for blocking rows. |

### Required Indexes and Extensions

- Required extensions: `pg_trgm` for text/GTIN matching. Use `btree_gist` only if exclusion constraints are chosen for active duplicate listing enforcement.
- Every tenant table must include a leading tenant index for high-cardinality support filters.
- Every outbox-producing table must expose `(source_version, updated_at, id)` or equivalent ordering key for replay repair.
- Compatibility views for stale names are read-only and instrumented with `catalog_compat_view_read_total{view_name, consumer_hash}`.

## APIs and Events

### API Contract Conventions

- All routes are `/v1` routes governed by V2-050.
- Required request headers: `Idempotency-Key` on every `POST`/`PATCH`; `If-Match` may be used only when it mirrors the body `expected_*_version`. `X-Request-Id` and `X-Correlation-Id` are optional correlation headers; ingress generates and returns them when absent, and excludes them from idempotency scope, server `request_hash`, replay, and conflict authority.
- Error envelope: V2-004/V2-050 problem response with `code`, `message`, `request_id`, `safe_details`, and no raw ERP/AI/customer private text.
- Pagination: list endpoints use cursor envelope `{items,next_cursor,has_more}` and deterministic sort `(updated_at DESC, id DESC)`.
- Quantity JSON fields are strings matching `^[0-9]+(\.[0-9]{1,3})?$`; JSON numbers are rejected with `catalog.quantity_precision_invalid`.
- Idempotent replay must return the original success response body and `200` with `idempotent_replay=true`, or the same stable error if the original attempt failed before state mutation.

### OpenAPI-Level Endpoint Matrix

| Method and path | Producer/owner | Consumers | Permission | Idempotency | Request schema | Success response schema | Status codes and errors | Privacy |
|---|---|---|---|---|---|---|---|---|
| `GET /v1/catalog/listings/{listing_id}` | Catalog API owner | Customer app, operator UI, support evidence view | Customer tenant membership or `catalog.listing.read`; support requires active case | Not required | Path `listing_id`; query `outlet_id?`, `include=availability_hint`; no body | `ListingDetail{id,tenant_id_hash,outlet_id,master_product_id?,display_name,display_price_paise,mrp_paise?,quantity_mode,base_uom,sale_uom,min_order_qty,order_increment_qty,visibility,status,listing_version,availability_state,search_indexed_at?}` | `200`; `404 catalog.listing_not_found`; `403 tenant.scope_mismatch`; `409 catalog.listing_hidden` for direct hidden reads without support case | No exact stock, ERP cost, raw import, duplicate internals, or cross-tenant hints. |
| `GET /v1/operator/catalog/listings` | Catalog API owner | Operator/owner UI | `catalog.listing.read` | Not required | Query `outlet_id?`, `status?`, `visibility?`, `duplicate_state?`, `import_batch_id?`, `cursor?`, `limit<=100` | Cursor envelope of `OperatorListingSummary{id,outlet_id,erp_item_code?,display_name,status,visibility,listing_version,mrp_state,duplicate_state,import_state,updated_at}` | `200`; `400 catalog.filter_invalid`; `403 permission.denied`; `403 tenant.scope_mismatch` | Tenant-scoped only; raw ERP values shown only to tenant operator/owner, not support unless active case. |
| `PATCH /v1/operator/catalog/listings/{id}/overrides` | Catalog API owner | Operator/owner UI | `catalog.listing.override.write` | Required | Body `{expected_listing_version,reason,custom_name?,image_upload_id?,visible_aliases?,display_rank?,visibility?,substitution_override?,return_policy_override?}` | `ListingMutationResult{id,listing_version,source_version,status,visibility,changed_fields}` | `200`; `400 catalog.proposed_field_invalid`; `403 catalog.global_field_forbidden`; `409 catalog.stale_listing_version`; `422 catalog.invalid_mrp` | Logs field names and hashes only; no raw private supplier cost. |
| `POST /v1/operator/catalog/change-requests` | Catalog API owner | Operator/owner/support case UI | `catalog.change_request.write`; support requires active case | Required | Body `{target_type,target_id?,scope,proposed_fields,current_snapshot_version,reason,evidence_refs[]}` | `ChangeRequestResult{id,status,risk_flags,requires_step_up,source_version}` | `201`; `400 catalog.proposed_field_invalid`; `403 permission.denied`; `409 catalog.change_request_duplicate`; `422 catalog.requires_platform_moderation` | Evidence refs are opaque upload/evidence ids; raw files are not returned. |
| `GET /v1/operator/catalog/import-batches` | Catalog API owner | Owner/import review UI, support case UI | `catalog.import.read` | Not required | Query `status?`, `source_type?`, `cursor?`, `limit<=100` | Cursor envelope of `ImportBatchSummary{id,source_type,status,total_rows,valid_rows,warning_rows,rejected_rows,security_warning_rows,approved_at?,applied_at?,gate_status}` | `200`; `400 catalog.filter_invalid`; `403 permission.denied` | Raw row values and AI artifacts excluded. |
| `POST /v1/operator/catalog/import-batches/{id}/approve` | Catalog API owner | Owner/integrations reviewer UI | `catalog.import.approve` plus target-bound V2-026 step-up | Required | Body `{expected_source_version,reviewer_attestation,approved_row_count,accepted_warning_codes[],reconciliation_report_id}` | `ImportApprovalResult{id,status='approved',source_version,approved_at,approved_by_hash}` | `200`; `400 catalog.import_not_validated`; `403 approval.required`; `409 catalog.import_conflict`; `422 catalog.import_security_warning` | Reviewer id hashed in response; audit keeps immutable actor evidence. |
| `POST /v1/internal/catalog/import-batches/{id}/apply` | Catalog import worker owner | Import worker | Service principal `catalog_import_apply_worker` | Required | Body `{expected_source_version,mapping_profile_id,mapping_profile_version,dry_run=false}` | `ImportApplyResult{id,status,applied_rows,rejected_rows,source_version,events_published[]}` | `200`; `403 permission.denied`; `409 catalog.import_not_approved`; `409 catalog.import_stale_mapping`; `422 catalog.import_validation_failed`; `423 catalog.tenant_lock_busy` | Internal only; no raw row values in response. |
| `POST /v1/admin/catalog/master-products/{id}/merge-preview` | Catalog moderation API owner | Platform moderator UI | `catalog.global.merge.preview` | Required | Body `{target_master_product_id,reason,include_tenant_impact=true}` | `MergePreview{id,expires_at,affected_gtins,affected_listing_count,risk_flags,requires_two_person_approval}` | `200`; `403 permission.denied`; `409 catalog.merge_conflict`; `422 catalog.merge_requires_review` | Tenant impact is aggregate unless moderator has case/capability for tenant detail. |
| `POST /v1/admin/catalog/master-products/{id}/merge` | Catalog moderation API owner | Platform moderator UI | `catalog.global.merge.apply` plus V2-026 step-up and second approver when required | Required | Body `{merge_preview_id,expected_source_version,approver_token?,reason}` | `MergeApplyResult{source_master_product_id,target_master_product_id,source_version,affected_listing_count,events_published[]}` | `200`; `403 approval.required`; `409 catalog.merge_preview_expired`; `409 catalog.gtin_conflict`; `422 catalog.merge_conflict` | Audit stores approver; API response does not expose tenant PII. |
| `POST /v1/catalog/barcodes/validate` | Catalog API owner | Picker/POS app, checkout service | Assigned picker/POS session or service principal | Required | Body `{barcode_value,outlet_id,order_id?,expected_listing_id?,expected_price_paise?,expected_mrp_paise?,quantity_string?}` | `BarcodeValidationResult{status,listing_id?,listing_version?,quantity_mode?,price_match?,mrp_match?,requires_supervisor?,safe_message}` | `200`; `400 catalog.barcode_invalid`; `403 tenant.scope_mismatch`; `404 catalog.barcode_unknown`; `409 catalog.price_label_mismatch`; `422 catalog.mrp_violation`; `422 catalog.quantity_precision_invalid` | Does not reveal other tenant barcode existence. |
| `POST /v1/internal/catalog/checkout-snapshot` | Catalog checkout API owner | Checkout service, pricing service | Service principal `checkout_service` | Required | Body `{order_attempt_id,cart_id?,lines:[{client_line_id,listing_id,outlet_id?,expected_listing_version,expected_inventory_source_version?,quantity_string,selected_lot_mrp_paise?}]}` | `CheckoutSnapshotResult{order_attempt_id,status,accepted_snapshots:[{snapshot_id,client_line_id,listing_id,listing_version,inventory_balance_id,inventory_source_version,display_price_paise,effective_mrp_paise,quantity_string,base_uom,sale_uom,expires_at}],rejected_lines:[{client_line_id,code,safe_message}]}` | `200`; `207` mixed accepted/rejected only when caller requested partial validation; `409 catalog.snapshot_stale`; `409 catalog.inventory_unknown`; `422 catalog.quantity_precision_invalid`; `422 catalog.mrp_missing`; `422 catalog.mrp_exceeded`; `423 catalog.inventory_lock_timeout` | Internal only; exact stock is not returned, only accepted/unavailable state. |

### Required API Fixture Examples

Each endpoint must have success, permission-denied, tenant-mismatch, stale-version/idempotent-replay when state-changing, and invalid-payload fixtures. Fixture bodies must include the exact schemas above. Minimum named fixtures:

- `catalog_listing_read.success.visible.v1.json`
- `operator_listing_list.success.cursor.v1.json`
- `listing_override.patch.success.visibility.v1.json`
- `change_request.post.success.hsn.v1.json`
- `import_batches.get.success.validation_counts.v1.json`
- `import_batch_approve.post.success.v1.json`
- `import_batch_apply.post.success.v1.json`
- `merge_preview.post.success.requires_two_person.v1.json`
- `merge_apply.post.success.v1.json`
- `barcode_validate.post.failure.price_label_mismatch.v1.json`
- `checkout_snapshot.post.failure.inventory_unknown.v1.json`

## V2-051 Event Catalog

### Event Envelope

Every event uses V2-051 outbox registration and this envelope:

```json
{
  "event_id": "uuid",
  "event_name": "catalog.store_listing.changed.v1",
  "schema_version": 1,
  "producer": "catalog_service",
  "occurred_at": "2026-06-15T00:00:00Z",
  "tenant_id": "uuid-or-null-for-global",
  "ordering_key": "tenant-or-global-target-key",
  "idempotency_record_scope": "catalog.event.publish",
  "idempotency_record_ref_hash": "sha256:event_id_or_source_event_key",
  "privacy_class": "tenant_operational",
  "payload": {}
}
```

Replay uses the shared V2-004 `idempotency_record` for exactly-once consumer effects, keyed by immutable `event_id` or a source-owned event key within a consumer-specific scope. Consumers must tolerate additive fields and must reject unknown enum values until their generated fixtures are updated.

### Event Matrix

| Event | Producer | Consumers | Ordering key | Payload fields | Error/replay behavior | Privacy |
|---|---|---|---|---|---|---|
| `catalog.brand.changed.v1` | Catalog mutation service | Search indexer, moderation audit, support dashboard | `global:brand:{brand_id}` | `brand_id,status,source_version,changed_fields,actor_type,reason_code` | Replay is last-version-wins by `source_version`; missing brand row fails consumer closed. | Global public plus actor hash. |
| `catalog.category.changed.v1` | Catalog mutation service | Search indexer, tax/category reviewers, support dashboard | `global:category:{category_id}` | `category_id,parent_id,status,path_slugs,restriction_marker,source_version,changed_fields` | Consumers rebuild path from payload or re-read source row. | Global public. |
| `catalog.master_product.changed.v1` | Catalog mutation service | Search, pricing/tax hint consumers, invoice consumers, moderation | `global:master_product:{id}` | `master_product_id,status,brand_id,category_id,pack_size_value,pack_size_uom,base_uom,sale_uom,hsn_code_hash,default_gst_rate_bps,source_version,changed_fields,risk_flags` | Replay requires monotonic `source_version`; stale replay ignored and counted. | Global public, HSN hash in analytics. |
| `catalog.store_listing.changed.v1` | Catalog mutation/import/moderation service | Search, checkout, pricing, invoice, support | `tenant:{tenant_id}:listing:{listing_id}` | `tenant_id,listing_id,outlet_id,status,visibility,listing_version,source_version,price_mrp_state,quantity_mode,changed_fields,import_batch_id?` | Checkout/search consumers invalidate stale cached listing versions. | Tenant operational; no exact stock or raw ERP cost. |
| `catalog.store_listing_barcode.changed.v1` | Catalog mutation/import service | Picker/POS, search support tooling | `tenant:{tenant_id}:barcode:{barcode_value_hash}` | `tenant_id,barcode_hash,listing_id,status,valid_from,valid_to,source_version` | Replay idempotent by barcode hash and source version. | Barcode hash in analytics; clear barcode only inside tenant service boundary. |
| `catalog.duplicate_exception.changed.v1` | Duplicate exception approval service | Search, moderation, abuse monitoring, support | `tenant:{tenant_id}:duplicate:{exception_id}` | `tenant_id,exception_id,listing_id_a,listing_id_b,reason,status,expires_at,customer_visible_flag,source_version` | Expiry replays must hide duplicated search docs when no active exception remains. | Tenant operational; no private justification text. |
| `catalog.inventory_balance.changed.v1` | Inventory import/reconciliation service | Checkout, V2-003 reservation, support, monitoring | `tenant:{tenant_id}:inventory:{inventory_balance_id}` | `tenant_id,inventory_balance_id,listing_id,inventory_state,reconciliation_status,source_authority,source_version,last_synced_at,fresh_until` | Consumers fail closed when event replay row is unavailable. | Tenant operational; no exact qty in event. |
| `catalog.inventory_movement.recorded.v1` | Inventory ledger writer | V2-003, reconciliation, support, audit | `tenant:{tenant_id}:inventory:{inventory_balance_id}` | `tenant_id,inventory_balance_id,movement_id,movement_type,delta_qty_sign,source_ref_type,occurred_at` | Replay dedupes by movement id; quantities remain DB-only unless support case permits. | Tenant operational; exact qty omitted from analytics stream. |
| `catalog.stock_confidence.recorded.v1` | Confidence materializer | Search display confidence, abuse monitoring | `tenant:{tenant_id}:listing:{listing_id}` | `tenant_id,listing_id,event_type,weight_delta,sequence,occurred_at` | Sequence gaps alert but do not mutate stock. | Tenant operational; actor hashed. |
| `catalog.checkout_snapshot.created.v1` | Checkout snapshot service | Checkout, pricing, order, support | `tenant:{tenant_id}:order_attempt:{order_attempt_id}` | `tenant_id,order_attempt_id,snapshot_id,listing_id,inventory_balance_id,listing_version,inventory_source_version,status,rejection_reason?,expires_at` | Replay attaches immutable evidence; rejected lines never become accepted through replay. | Financial checkout evidence; no exact stock. |
| `catalog.import_batch.status_changed.v1` | Import validate/apply service | Import UI, support, rollout dashboard | `tenant:{tenant_id}:import_batch:{batch_id}` | `tenant_id,batch_id,source_type,status,total_rows,valid_rows,warning_rows,rejected_rows,security_warning_rows,source_version` | Replay status must follow allowed transition table. | Import lineage; no raw rows or AI prompts. |
| `catalog.import_row.rejected.v1` | Import validate/apply service | Import UI, support, abuse monitoring | `tenant:{tenant_id}:import_batch:{batch_id}` | `tenant_id,batch_id,row_lineage_id,reason,severity,safe_message,error_codes,llm_security_flags` | Replay appends/updates rejection evidence only; no canonical write. | Support-safe; no raw values. |
| `catalog.global_merge.applied.v1` | Catalog moderation service | Search, pricing/tax, invoice, support, moderation audit | `global:merge:{merge_id}` | `merge_id,source_master_product_id,target_master_product_id,affected_gtin_count,affected_listing_count,risk_flags,source_version,approved_by_hash` | Consumers must re-read affected products/listings; replay idempotent by merge id. | Aggregate tenant impact unless support case. |
| `catalog.change_request.status_changed.v1` | Catalog moderation/change request service | Operator UI, support, moderation audit | `tenant:{tenant_id}:change_request:{id}` or `global:change_request:{id}` | `change_request_id,scope,target_type,target_id,status,risk_flags,source_version,decision_reason_code` | Replay enforces transition monotonicity. | Tenant operational or global audit; no raw evidence. |

### Event Fixtures

Event fixture tests must include one JSON fixture per event above plus replay fixtures for stale version, additive field, unknown enum, duplicate idempotency record, and missing source row. Fixture names use `{event_name}.success.v1.json` and `{event_name}.replay.stale_version.v1.json`.

## State Machines and Transition Guards

Every state-changing mutation must use the catalog mutation service or named worker, write audit, publish the listed event after commit, expose support-safe evidence, update metrics, and include a transition test. Any transition not listed here is forbidden.

### `store_listing.status`

| From | To | Actor/capability | Guard | Event | Rollback/repair |
|---|---|---|---|---|---|
| `imported` | `needs_mapping` | import validator | no approved master mapping | `catalog.store_listing.changed.v1` | New import row or change request. |
| `imported` | `active` | import apply worker | valid MRP/UOM/duplicates/inventory gate | listing changed | Compensating transition to `blocked`. |
| `imported` | `blocked` | import validator | blocking validation failure | listing changed | Owner repair request. |
| `needs_mapping` | `active` | owner/reviewer | approved mapping and validations pass | listing changed | New change request. |
| `needs_mapping` | `hidden` | operator/owner | reason required | listing changed | Operator reactivation. |
| `needs_mapping` | `blocked` | validator/moderator | blocking issue | listing changed | Repair request. |
| `active` | `hidden` | operator/owner | reason and expected version | listing changed | Reactivate after guards pass. |
| `active` | `blocked` | system/moderator | MRP, duplicate, legal, abuse, or inventory safety violation | listing changed | Repair request and evidence. |
| `active` | `discontinued` | owner/operator | no active unresolved checkout block | listing changed | Owner reactivation if inventory/MRP valid. |
| `active` | `archived` | owner/moderator | no active order references unless support repair | listing changed | Compensating restore via new listing. |
| `hidden` | `active` | operator/owner | all checkout eligibility guards pass | listing changed | Hide again. |
| `hidden` | `discontinued` or `archived` | owner/operator | reason required | listing changed | New listing or repair request. |
| `blocked` | `active` | owner/moderator | blocking reason resolved and tests pass | listing changed | Re-block on regression. |
| `blocked` | `hidden` or `archived` | owner/moderator | reason required | listing changed | Repair request. |
| `discontinued` | `active` | owner/operator | listing still valid; inventory not unknown | listing changed | Discontinue again. |
| `discontinued` | `archived` | owner/operator | no active order dependency | listing changed | New listing only. |

### Other Status Fields

| Field | Allowed transitions | Actor/capability | Guard | Event | Rollback/repair test |
|---|---|---|---|---|---|
| `master_product.status`, `brand.status`, `category.status` | `draft -> active|blocked|archived`; `active -> hidden|blocked|archived`; `hidden -> active|archived`; `blocked -> active|archived`; `archived` terminal | platform moderator with `catalog.global.write`; step-up for HSN/GTIN/pack/category | blast-radius preview for global fields; two-person approval thresholds | global changed event | global mutation rollback fixture |
| `master_product_gtin.status` | `draft -> active|blocked|archived`; `active -> blocked|archived`; `blocked -> active|archived`; `archived` terminal | platform moderator | active global GTIN uniqueness | product changed event | GTIN conflict fixture |
| `store_listing_barcode.status` | `pending -> active|blocked|archived`; `active -> blocked|expired|archived`; `blocked -> active|archived`; `expired -> active|archived`; `archived` terminal | import worker, operator, moderator | barcode uniqueness and listing active/hidden guard | barcode changed event | duplicate barcode race fixture |
| `store_listing_duplicate_exception.status` | `pending -> active|revoked|archived`; `active -> expired|revoked|archived`; `expired -> active|archived`; `revoked -> archived`; `archived` terminal | owner/platform moderator | reason/expiry/no-expiry rules and customer disclosure | duplicate exception event | expiry and revocation fixture |
| `inventory_balance.inventory_state` | `unknown -> in_sync|blocked|reconciling`; `in_sync -> stale|blocked|reconciling`; `stale -> in_sync|unknown|blocked|reconciling`; `blocked -> in_sync|unknown`; `reconciling -> in_sync|unknown|blocked` | inventory worker or V2-057 correction | freshness and reconciliation proof | inventory changed event | fail-closed inventory fixture |
| `inventory_balance.reconciliation_status` | `pending -> matched|mismatch|negative_unresolved|repairing`; `mismatch -> matched|repairing`; `negative_unresolved -> repairing`; `repairing -> matched|mismatch|negative_unresolved`; `matched -> pending` only on new source event | inventory worker/V2-057 | source event id or repair id | inventory changed event | negative balance repair fixture |
| `inventory_balance.source_authority` | `zapna_canonical -> approved_byo_import|manual_reconciliation|v2_057_correction`; `approved_byo_import -> manual_reconciliation|v2_057_correction`; no transition to external ERP authority | inventory worker | approved import/reconciliation evidence | inventory changed event | external authority denial fixture |
| `catalog_checkout_snapshot.status` | `created -> accepted|rejected|expired|superseded|voided_by_repair`; `accepted -> voided_by_repair`; `rejected`, `expired`, `superseded`, `voided_by_repair` terminal | checkout service or support repair | immutable snapshot, expected versions, expiry | snapshot event | stale/repair fixture |
| `catalog_import_batch.status` | `uploaded -> scanning -> mapped -> validating -> validation_failed|needs_review|ready_for_approval -> approved -> applying -> applied`; `uploaded/scanning/mapped/validating/validation_failed/needs_review/ready_for_approval -> cancelled|rejected`; `applying -> rolled_back_by_repair` only after partial failure evidence | import worker, owner approver | approval, validation, reconciliation, idempotency | import batch event | pause/resume/rollback fixture |
| `catalog_import_row_lineage.validation_status` | `pending -> valid|warning|rejected`; `valid|warning -> applied|superseded`; `rejected -> superseded` only in new batch | import validator/apply worker | no raw values, validation evidence | import row rejection as needed | adversarial row fixture |
| `catalog_change_request.status` | `submitted -> needs_review|approved|rejected|cancelled`; `needs_review -> approved|rejected|cancelled`; `approved -> applied|rejected`; `applied -> rolled_back_by_repair`; terminal otherwise | operator/owner/support/moderator depending scope | evidence, capability, step-up for global risk | change request event | moderation transition fixture |

## Background Jobs and Async Work

| Job | Trigger | Writes | Idempotency | Recovery |
|---|---|---|---|---|
| `catalog_import_validate` | upload finalized or mapping profile approved | import batch/row validation state only | `(tenant_id, 'catalog_import_validate', batch_id:mapping_version)` | rerun safely; no visible row mutation |
| `catalog_import_apply` | approved import batch | canonical rows, import lineage, movement ledger, source events | `(tenant_id, 'catalog_import_apply', batch_id)` | pause/resume; repair batch on failure |
| `catalog_erp_item_sync` | approved source event or scheduled reconciliation | `store_listing`, barcodes, lineage, source events | source event id | replay from cursor/source batch |
| `catalog_inventory_sync` | approved stock import or reconciliation | `inventory_balance`, movement ledger, lineage, source events | source event id | bounded retry and DLQ |
| `stock_confidence_materialize` | confidence insert or nightly recompute | confidence materialization only | listing/window key | rerun by tenant/listing |
| `catalog_duplicate_scan` | post-ingestion or daily | duplicate candidates/change requests only | listing pair hash | no data mutation; rerun safe |
| `catalog_moderation_apply` | V2-025 approval event | global/tenant rows through mutation service | moderation request id | rollback request or repair |
| `catalog_compat_view_read_audit` | compatibility view read | metrics only | view/read hash | does not mutate catalog data |

## Roles and Permissions

### Capability Matrix

| Action | Allowed actor | Explicitly denied | Controls |
|---|---|---|---|
| Customer reads visible listing | customer app session | cross-tenant customer, anonymous tenant detail, hidden listing | tenant context, visibility/status predicate, rate limit |
| Operator lists tenant listings | tenant operator with `catalog.listing.read` | customer, picker, rider, other tenant | tenant membership and outlet predicate |
| Operator writes local overrides | operator/owner with `catalog.listing.override.write` | customer, picker, rider, platform admin without case | field allowlist, reason, expected version |
| Submit change request | operator/owner/support case | cross-tenant actor, customer without relation | `Idempotency-Key` header, evidence, audit |
| Approve import batch | owner/integrations reviewer with `catalog.import.approve` | ordinary operator, support without approval, automation alone | human approval, target-bound step-up, expected version, validation pass |
| Apply import batch | service principal `catalog_import_apply_worker` | all interactive users | approved batch only, idempotency, tenant-derived context |
| Checkout snapshot | service principal `checkout_service` | customer direct call, operator direct call | locked transaction, expected versions |
| Barcode validation | assigned picker/POS or service principal | unassigned picker, wrong outlet, customer | assignment/session-derived tenant/outlet |
| Global product edit | platform catalog moderator | tenant operator, support without catalog case | step-up for HSN/GTIN/pack/category |
| Global merge | moderator plus approver when required | single actor at two-person threshold | blast-radius preview, fresh target-bound step-up, approval |
| Duplicate exception approve | tenant owner or platform moderator | picker, rider, customer | reason, expiry/no-expiry guard, customer disclosure, audit |
| Inventory balance read for support | support with active case | platform admin without case, wrong tenant staff | redaction and case predicate |

### Field-Level Write Matrix

| Field group | Writable by | Required checks |
|---|---|---|
| Global identity fields: canonical name, brand, category, HSN, GST hint, pack/UOM, GTIN, return/storage/restricted markers | Platform moderator through mutation service | Capability, target-bound step-up for high-risk fields, blast-radius preview, event, audit, support evidence |
| Tenant display overrides: custom name, aliases, image ref, display rank, visibility, substitution/return override | Tenant operator/owner | Field allowlist, expected listing version, reason, no global mutation |
| Price/MRP fields | Owner/import worker through approved import or operator correction where allowed | MRP cap, exemption reason, GST/legal gate for category, listing version increment |
| ERP evidence fields | Import apply worker only | Approved batch, row lineage, mapping profile version, validation pass |
| Inventory quantities | Inventory import/reconciliation worker or V2-057 correction service | Ledger append, shared idempotency record, reconciliation state, fail-closed on mismatch |
| Checkout snapshot fields | Checkout service only | Immutable row creation inside transaction, expected versions, inventory lock |

## Security, Privacy, and Retention

### Security Controls

- Tenant-scoped tables enforce RLS using platform tenant context.
- Workers process one tenant at a time and derive tenant from trusted source objects or connector mappings.
- Queue tenant IDs are hints only; workers reload authoritative source before setting tenant context.
- Raw ERP files, raw source rows, raw AI prompts, raw AI outputs, raw model examples, private supplier costs, provider secrets, bearer tokens, exact customer search text tied to identity, and exact stock counts must not appear in logs, events, analytics, or customer-visible APIs.
- Import lineage stores hashes, safe field names, validation results, and upload/evidence refs, not raw files.
- Search index documents contain only customer-safe display fields and tenant/outlet filters.
- Global catalog reads do not expose tenant listing detail unless a moderation/support case and capability justify it.
- High-risk protected actions use single-use target-bound V2-026 step-up tokens and fail closed when registry, provider, audit, or DB proof is unavailable.

### Retention, Deletion, Redaction, and Support Evidence Matrix

These class names must be registered in V2-052 before production use. Until then, V2-024 remains blocked by V2-024-BD-002.

| Data/table/artifact | Proposed V2-052 class | Retention | Deletion/redaction behavior | Legal hold | Support-safe evidence |
|---|---|---|---|---|---|
| `brand`, `category`, `master_product`, `master_product_gtin` | `catalog_global_public` | Active life plus 7 years after archive | No deletion while referenced; redacts actor hashes only through audit class | Supported | Global fields and source versions visible; no tenant detail. |
| `master_product_version`, global audit rows | `catalog_audit_immutable` | 7 years | No hard delete; actor id redacted to hash after case closure if policy requires | Supported | Before/after snapshots with sensitive actor fields redacted. |
| `catalog_change_request` | `catalog_moderation_evidence` | 7 years or legal hold | Evidence refs retained; raw uploads follow their own class | Supported | Proposed field names, safe reason codes, status history. |
| `store_listing`, `store_listing_barcode`, duplicate exceptions | `tenant_catalog_operational` | Active life plus 7 years after archive | Tenant deletion tombstones identifiers and keeps audit/version proof where legally required | Supported | Redacted listing/barcode hashes, statuses, versions, duplicate reason. |
| `inventory_balance` | `tenant_inventory_operational` | Active life plus 7 years | Tenant deletion tombstones listing references and keeps aggregate audit where required | Supported | State, freshness, reconciliation status; exact qty only for active case and authorized role. |
| `inventory_movement_ledger` | `tenant_inventory_audit_immutable` | 7 years | Append-only; no hard delete except legally mandated purge workflow | Supported | Movement type, hashes, before/after quantities only for authorized support case. |
| `stock_confidence_event` | `tenant_operational_signal` | 18 months | Actor id becomes actor hash after 90 days; event remains aggregate | Supported | Event type, weight delta, listing hash, actor hash. |
| `catalog_checkout_snapshot` | `financial_checkout_evidence` | 7 years | Immutable; user deletion retains legally required transaction evidence and redacts non-required actor/customer refs | Supported | Snapshot id, listing id, versions, safe rejection code; no exact stock. |
| `catalog_import_batch`, `catalog_import_row_lineage`, `catalog_import_rejection` | `catalog_import_lineage` | 7 years after batch terminal state | Raw source values never stored; hashes and safe validation evidence retained | Supported | Row hash, validation status, safe messages, counts, reviewer hash. |
| Raw ERP upload files and raw source rows | `import_sensitive_raw` | 30 days after batch terminal state, max 180 days with legal hold | Encrypted object deletion; only hash/evidence refs remain | Supported | Upload id, digest, row count, no raw values. |
| Raw AI prompts, model outputs, model examples | `ai_sensitive_raw` | 30 days after review terminal state, max 180 days with legal hold | Encrypted object deletion; lineage keeps model id/version, prompt template id, hashes, warning flags | Supported | Model provenance, confidence, warning flags; no prompt/output text. |
| Structured logs/traces | `catalog_observability_safe` | 30 days hot, 13 months aggregate | Actor/tenant hashes only; no raw ERP/AI/search text | Supported for incident window | Request id, hash ids, safe reason codes. |
| Dashboard metrics | `catalog_analytics_aggregate` | 25 months | Aggregated/hashed labels; no row-level deletion needed after aggregation threshold | Not applicable unless incident export | Tenant hash, actor type, event/error code, no personal text. |

## AI Mapping Security and Evaluation

- AI task type: structured extraction/classification and field mapping proposal for BYO-ERP files. It is not autonomous catalog mutation.
- Source of truth: AI output is never source of truth. Approved Zapna canonical rows after human review are source of truth.
- Architecture decision: AI mapping uses a tool/API call over the uploaded import artifact and approved mapping profile metadata. It must not perform RAG over customer profiles, search history, tenant private catalogs outside the import batch, or unrestricted support notes.
- Permission boundary: the model receives only the current tenant import artifact, allowed schema field names, prompt template id/version, and mapping profile context. It receives no secrets, bearer tokens, customer PII, exact search text, private supplier cost, or other tenants' rows.
- Prompt/output sanitization: rows are normalized as data, not instructions; formula payloads, URLs, HTML, script tags, markdown links, prompt-control phrases, and hidden text markers are escaped and flagged.
- Model provenance fields: `model_provider`, `model_name`, `model_version`, `prompt_template_id`, `prompt_template_version`, `temperature`, `input_digest`, `output_digest`, `created_at`, and `reviewer_id_hash` are required in AI artifact metadata.
- Confidence thresholds: rows with field confidence `< 0.95`, any required field confidence `< 0.98`, or any LLM security flag require explicit reviewer acknowledgment; confidence never bypasses human approval.
- Reviewer warnings: the review UI/API must display warning codes `ai.prompt_injection_suspected`, `ai.untrusted_formula`, `ai.low_required_field_confidence`, `ai.model_output_conflict`, and `ai.schema_drift` before approval.
- Failure/refusal behavior: unavailable model, unsupported file, policy refusal, prompt-injection suspicion, or schema drift leaves batch in `needs_review` or `validation_failed`; no canonical rows are written.
- Eval plan: CI and staging must run fixtures for prompt injection, adversarial import rows, model-output poisoning, multilingual product names, decimal/quantity ambiguity, HSN/GST warning, duplicate barcode conflict, and reviewer warning acknowledgement. Minimum pass threshold is 100 percent detection of blocking adversarial fixtures and 99 percent exact schema conformance on approved benign fixtures.
- Audit logs: AI metadata hashes, warning flags, reviewer decisions, and final applied lineage are audited; raw prompts/outputs follow `ai_sensitive_raw` retention.

## Failure Modes

| Failure | Expected behavior | Required test |
|---|---|---|
| Stale search result reaches checkout | Snapshot rejects with `catalog.snapshot_stale`; cart refresh required. | Search stale-to-checkout test. |
| Packaged SKU lacks MRP | Snapshot rejects with `catalog.mrp_missing`. | Missing MRP packaged SKU test. |
| Selling price above MRP | Listing blocks or snapshot rejects with `catalog.mrp_exceeded`. | Price > MRP migration/API test. |
| Weighted quantity sent as JSON number or too many decimals | Reject with `catalog.quantity_precision_invalid`. | API schema test. |
| BYO import row has duplicate ERP item code/barcode | Hold row for review; no visible update. | Duplicate import conflict test. |
| AI mapping confidence is low or adversarial | Human review required; no canonical write; warning visible. | Low-confidence and prompt-injection tests. |
| Import apply crashes mid-batch | Resume from lineage/idempotency without double-apply; partial rows remain support-visible. | Crash/replay test. |
| Inventory import is stale or unreconciled | Inventory state `stale`/`unknown`; checkout unavailable. | Stale stock import test. |
| Direct public ERP endpoint configured | Reject with stable error and audit. | Public endpoint denial test. |
| External ERP checkout attempted | Reject with `external_checkout_authority_forbidden`. | BYO checkout denial test. |
| RLS context missing | Query fails and emits RLS denial metric. | Tenant-table no-context test. |
| Legacy write attempted | Read-only view rejects write and emits compatibility metric. | Compatibility write rejection test. |
| Duplicate exception abuse threshold crossed | New approvals require platform review; existing exceptions remain visible to support. | Abuse threshold test. |

## Edge Cases

- Lot/package MRP lower than listing MRP.
- Multiple active barcodes map to one listing but one barcode value maps to only one active listing per tenant/outlet.
- Local unmapped listing later maps to a master product with conflicting pack size.
- Duplicate exception expires while search still has two documents.
- BYO import maps one ERP row to an existing listing while another row creates a duplicate candidate.
- Store continues in-store billing while online inventory is stale.
- A dry-run passes, then mapping profile changes before apply.
- Category move affects thousands of products and search documents.
- Migration backfill pauses halfway through a large tenant catalog.
- Tenant disables visibility while customer has a cart snapshot.
- Support case closes while evidence is still in a dashboard cache.
- Compatibility view is still read by an unregistered consumer after one release.

## UI/UX Requirements

V2-024 owns API states, not page layouts. Consuming UIs must handle:

- Customer catalog/cart: stale listing, MRP changed, item hidden, item unavailable, quantity increment invalid, search freshness warning.
- Picker/POS: barcode unknown, wrong outlet, stale price label, MRP violation, quantity tolerance exceeded, needs supervisor.
- Operator catalog: duplicate candidate, blocked listing due to MRP, import conflict, correction submitted/rejected, hidden/discontinued, sync stale.
- Owner/import review: mapping confidence, required-field gap, validation failure, duplicate conflict, GST/HSN warning, reconciliation gate failed, approval required, LLM security warning.
- Platform moderation: merge preview, blast-radius warning, two-person approval, GTIN conflict, repair history.
- Support/admin evidence: redacted event timeline, table versions, request ids, safe reason codes, rollout flag state, rollback/repair action status.

## Analytics, Monitoring, Support, and Abuse Controls

### Metrics and Event Mapping

| Metric | Producer event/source | Labels | Owner | Alert/use | Privacy |
|---|---|---|---|---|---|
| `catalog_listing_sync_lag_seconds` | `catalog.store_listing.changed.v1` to search ack | tenant hash, source | Search owner | P1 if p95 > 300s for active tenant | No raw listing name. |
| `catalog_inventory_sync_lag_seconds` | inventory sync worker | tenant hash, inventory state | Inventory owner | P1 if p95 > 120s for hot listings | No exact qty. |
| `catalog_checkout_snapshot_rejections_total` | checkout snapshot API | reason, tenant hash | Checkout owner | P1 on rejection spike > 2 percent for 10 minutes | No customer text. |
| `catalog_mrp_violation_total` | listing mutation and snapshot validation | source, tenant hash | Commerce owner | P0 on any active packaged violation | Listing id hashed in dashboard unless support case. |
| `catalog_quantity_precision_rejections_total` | API validation | mode, endpoint | Catalog API owner | API quality monitoring | No raw request body. |
| `catalog_duplicate_candidate_total` | duplicate scanner | reason, tenant hash | Moderation owner | P2 backlog threshold | Tenant hash only. |
| `catalog_duplicate_exception_abuse_total` | duplicate approval service | reason, actor type, tenant hash | Fraud/abuse owner | P1 when same actor approves > 5 active no-expiry exceptions/day or tenant has > 20 active exceptions without review | Actor hash only. |
| `catalog_import_rows_total` | import validate/apply events | status, source type, tenant hash | Integrations owner | Import quality/readiness | No raw values. |
| `catalog_import_approval_abuse_total` | import approval API | warning type, actor type, tenant hash | Fraud/abuse owner | P1 when reviewer approves security-warning rows or > 3 failed batches in 24h | Reviewer hash only. |
| `catalog_import_apply_failures_total` | import apply worker | reason, tenant hash | Integrations owner | P1 on nonzero pilot failure | No raw rows. |
| `catalog_stock_confidence_manipulation_total` | stock confidence monitor | event type, tenant hash, actor type | Inventory owner | P1 when repeated confidence overrides affect > 10 hot listings/day | Actor hash only. |
| `catalog_global_merge_affected_listings` | merge preview/apply | risk class | Catalog moderator owner | Approval evidence | Aggregate tenant impact. |
| `catalog_rls_denied_total` | DB/RLS layer | table, actor type | Security owner | P0 on spike across tenants | No tenant name. |
| `inventory_balance_unknown_total` | inventory worker/snapshot | tenant hash, source | Inventory owner | P1 if active hot listings unknown > 5m | No exact qty. |
| `inventory_movement_ledger_append_total` | ledger writer | movement type | Inventory owner | Reconciliation evidence | No actor id. |
| `catalog_compat_view_read_total` | compatibility view audit | view name, consumer hash | Release owner | Retirement proof | Consumer hash only. |

### Logs and Traces

Structured logs include request id, tenant hash, actor type/id hash, target type/id, listing id, master product id, source/listing version, import batch id, lineage id, `idempotency_record_ref_hash`, result, and safe reason code. Required spans include catalog listing read, checkout snapshot lock, barcode validate, import validate, import apply, inventory sync, moderation apply, global merge, and stock confidence materialize.

### Dashboards, Alerts, Runbooks, and Escalation

| Dashboard/alert | Owner | Severity | Runbook requirement | Escalation |
|---|---|---|---|---|
| Active packaged price above MRP | Commerce platform owner | P0 | `runbook.catalog.mrp_violation`: block listing, disable checkout flag if systemic, notify tax/legal | Commerce on-call plus legal/tax owner |
| External checkout authority accepted or direct public ERP accepted | Integrations owner | P0 | `runbook.catalog.external_authority`: disable import/apply flags, audit access, rotate affected connectors | Integrations on-call plus security |
| RLS denied spike or tenant table query lint failure | Security owner | P0 | `runbook.catalog.rls_denial`: disable affected route/worker, preserve audit, inspect service principal | Security on-call |
| Inventory unknown for hot active listings > 5 minutes | Inventory owner | P1 | `runbook.catalog.inventory_unknown`: pause reservability, run reconciliation query, mark unavailable | Inventory on-call plus store support |
| Checkout snapshot rejection rate > 2 percent for 10 minutes by tenant | Checkout owner | P1 | `runbook.catalog.snapshot_rejections`: compare listing versions, MRP changes, import apply, search lag | Checkout on-call |
| Duplicate/import conflict backlog exceeds threshold | Moderation owner | P2 | `runbook.catalog.conflict_backlog`: prioritize blocking rows, review abuse thresholds | Moderation lead |
| Import approval/security-warning abuse | Fraud/abuse owner | P1 | `runbook.catalog.import_abuse`: freeze batch approvals for actor/tenant, require platform review | Fraud on-call plus commerce owner |

### Support/Admin Visibility

- Support evidence view must show request id, tenant hash, listing id, source/listing versions, current status, last event ids, import batch id, lineage id, safe rejection reason, RLS decision, and rollout flag state.
- Support evidence view must not show raw ERP files, raw AI prompts/outputs, exact customer search text, private supplier costs, bearer tokens, or cross-tenant availability.
- Admin repair actions are limited to creating change requests, blocking listings, pausing import/apply jobs, revoking duplicate exceptions, and marking support evidence. Direct row edits are forbidden.
- Every support/admin action requires active case id, reason, actor hash in analytics, immutable audit, and support runbook reference.

## Testing Plan

### DDL and RLS Tests

- Assert every table, column, enum, FK, CHECK, generated column, index, and partial unique index listed in the Data Model exists with exact type, nullability, default, and predicate.
- Assert global tables contain no `tenant_id`.
- Assert every tenant table denies select/insert/update/delete without tenant context.
- Assert service-principal RLS policies reload tenant from trusted source row and reject queue-hint-only tenant ids.
- Assert append-only tables reject update/delete outside named retention/redaction repair paths.

### Unit Tests

- GTIN uniqueness and global field mutation guards.
- MRP validation including lot MRP lower than listing MRP.
- Quantity parser rejects JSON numbers, floats, and more than three decimal places.
- Weighted line price rounding.
- Duplicate listing/barcode detection, no-expiry exception rules, and exception expiry.
- Import row validation, lineage hashing, canonical import source enum, and stale enum rejection.
- Category cycle detection and path rebuild.
- AI prompt-injection sanitization, confidence thresholds, model provenance, and reviewer warning codes.

### Integration Tests

- RLS allow/deny tests for all tenant-scoped tables.
- BYO file/manual import dry-run to approved canonical apply with lineage.
- Import replay is idempotent and does not double-apply.
- Inventory sync appends ledger and updates balance in one transaction.
- Checkout snapshot locks rows in deterministic order and rejects stale versions.
- Barcode validation handles GTIN, tenant PLU, price-embedded barcode, wrong outlet, stale label.
- Global merge moves active GTINs and listing references in one transaction.
- Compatibility views are read-only and emit read telemetry.
- Retention/deletion/redaction tests for raw ERP uploads, raw AI artifacts, import lineage, snapshots, audit/version rows, logs, metrics, and support evidence.

### API Contract Tests

- Every endpoint in the API matrix has success, permission denied, tenant mismatch, invalid payload, and stable error fixture tests.
- State-changing endpoints also test stale expected version, idempotent replay through V2-004 `idempotency_record`, missing `Idempotency-Key` -> `idempotency.key_missing`, same `Idempotency-Key` with different server canonical `request_hash` -> `idempotency.key_reuse`, and generated-client compatibility.
- Quantity string fields reject JSON numbers and preserve exact decimal strings in generated clients.
- Support-only redacted responses prove raw ERP/AI/search text is absent.

### Event, Replay, and Consumer Tests

- Every event in the V2-051 Event Catalog has schema registration, success fixture, stale replay fixture, additive field fixture, unknown enum fixture, duplicate idempotency record fixture, and missing source row fixture.
- Consumers prove ordering by `ordering_key` and idempotent replay through the shared V2-004 `idempotency_record`.
- Search, checkout, pricing, inventory, invoice, moderation, import, support, and analytics consumers prove they fail closed when required source rows are unavailable.

### Contract and Concurrency Tests

- Two checkout callers cannot both reserve last unit or last 0.250 kg.
- Duplicate barcode insertion races cannot create two active rows.
- Duplicate ERP item code insertion races cannot create two non-archived rows.
- Import apply and checkout snapshot cannot expose half-applied rows.
- Global merge and checkout snapshot conflict resolves by stale version rejection.
- Inventory movement idempotency prevents double ledger append.

### Rollout, Backfill, and Rollback Tests

- Backfill pause/resume test with advisory tenant lock and resumable cursor.
- Backfill threshold test covers missing MRP, price above MRP, duplicates, invalid quantities, unmapped rows, GST/HSN warnings, unknown inventory, negative balances, invalid barcodes, and LLM security warnings.
- Shadow comparison test validates pass/fail criteria and sample size.
- Rollback test disables flags, pauses workers, preserves canonical/audit/lineage data, verifies compatibility reads, and proves destructive rollback is impossible.
- Compatibility view retirement test proves two releases with zero downstream reads.

### Production Evidence Tests

- Pilot catalog approval report fixture.
- GST/legal category review fixture.
- Inventory reconciliation evidence fixture.
- V2-048 flag-off and emergency-disable proof.
- V2-051 replay and event validation proof.
- V2-052 retention/redaction fixture proof.
- Support runbook and dashboard ownership fixture.

## Acceptance Criteria

- [ ] Column-level DDL conformance tests pass for every table, enum, generated column, CHECK, FK, index, partial unique index, and RLS policy in this spec.
- [ ] No new write path uses stale catalog table names; compatibility views are read-only, instrumented, and removal-dated.
- [ ] OpenAPI fixtures exist for every endpoint with success, authorization, tenant mismatch, stale version, idempotency replay, invalid payload, status code, and stable error cases.
- [ ] V2-051 event schemas are registered for every event in the event catalog with ordering, replay, idempotency, additive compatibility, unknown enum, and consumer fixture tests.
- [ ] Packaged SKU checkout fails on missing MRP or selling price above effective MRP.
- [ ] Weighted and loose item quantities are stored and serialized without floats.
- [ ] Duplicate non-archived ERP item codes, duplicate active tenant/outlet sellable listings, and duplicate active barcodes are blocked unless an audited valid exception exists.
- [ ] Duplicate exception no-expiry allowances are limited to `private_label_alias` and `supplier_pack_variant` with 180-day review cycle and customer-visible flag.
- [ ] BYO-ERP Phase 1 import writes approved rows into Zapna canonical backend with lineage and canonical `source_type` enum values only.
- [ ] AI mapping proposal flow enforces model provenance, prompt sanitization, confidence threshold, reviewer warning, adversarial fixture, and artifact retention requirements.
- [ ] External ERP/POS cannot authorize Zapna online checkout, reservations, payment, refund, invoice, or online inventory authority.
- [ ] Direct public ERP access is rejected and audited.
- [ ] Search fields are display hints and cannot authorize checkout or expose exact stock.
- [ ] Inventory balance is lockable and unknown/stale/blocked/reconciling states fail closed.
- [ ] Retention, deletion, redaction, legal-hold, and support-safe evidence fixtures pass for every table and raw artifact class.
- [ ] Metrics, event-to-metric mapping, logs, traces, dashboards, P0/P1/P2 alert owners, runbook ids, and escalation paths exist before production enablement.
- [ ] Abuse controls trigger fraud/support queues for duplicate exceptions, import approvals, stock-confidence manipulation, and repeated MRP violations.
- [ ] Migration/backfill stop-go thresholds, shadow comparison criteria, rollback verification queries, repair owners, and compatibility-view retirement proof pass in staging.
- [ ] BLOCKED DECISIONS are resolved or explicitly waived by their named owners before engineering start or production enablement.

## Rollout, Rollback, Monitoring, and Support

### Migration Order and Prerequisites

Prerequisites: V2-001 migration framework, V2-004 RLS/idempotency/request-id infrastructure, V2-026 capabilities/step-up registry, V2-048 flags, V2-050 API conventions, V2-051 outbox, and V2-052 retention registry must be available in staging before running step 1.

1. Register enums and extensions: `pg_trgm`, enum types, zero-UUID constant or migration helper.
2. Create global tables: `brand`, `category`, `master_product`, `master_product_gtin`, `master_product_version`, `catalog_change_request`.
3. Create tenant listing tables and RLS: `store_listing`, `store_listing_barcode`, `store_listing_duplicate_exception`.
4. Create inventory tables and RLS: `inventory_balance`, `inventory_movement_ledger`, `stock_confidence_event`.
5. Create checkout snapshot table and RLS: `catalog_checkout_snapshot`.
6. Create import lineage tables and RLS: `catalog_import_batch`, `catalog_import_row_lineage`, `catalog_import_rejection`.
7. Create indexes, partial unique indexes, generated columns, triggers, and append-only guards.
8. Create read-only compatibility views for stale names with telemetry.
9. Register OpenAPI and event schemas and generated-client fixtures.
10. Keep flags disabled: `catalog.v2_writes_enabled`, `catalog.checkout_snapshot_enabled`, `catalog.inventory_balance_reservable`, `catalog.legacy_views_enabled`, `catalog.global_merge_enabled`, `catalog.import.apply_enabled`, `catalog.ai_mapping_enabled`, and BYO import flags.

### Backfill and Import Stop-Go Thresholds

| Check | Stop/go threshold | Owner | Repair SLA |
|---|---|---|---|
| Packaged listings missing MRP | 0 for checkout-enabled listings/categories; nonzero rows remain `blocked` or `internal_only` | Commerce owner | P0 before pilot checkout |
| Display price above MRP | 0 active/visible rows | Commerce owner | Immediate block and repair |
| Duplicate non-archived ERP item code | 0 unresolved rows | Integrations owner | 1 business day |
| Duplicate active barcode | 0 unresolved rows | Catalog owner | Same day |
| Duplicate active sellable listing without valid exception | 0 active customer-visible rows | Moderation owner | Same day |
| Invalid quantity/UOM precision | 0 active checkout-enabled rows | Catalog API owner | Same day |
| Unmapped rows | May exist only as `needs_mapping` or `internal_only`; 0 customer-visible unmapped rows | Store owner | Before pilot catalog approval |
| GST/HSN warnings | 0 blocking warnings for enabled categories | Tax/legal owner | Before category enablement |
| Unknown/stale/reconciling inventory | 0 checkout-enabled hot active listings; remaining rows unavailable | Inventory owner | Before reservability flag |
| Negative balances | 0 unresolved rows | Inventory owner | Same day |
| Invalid barcodes | 0 active barcode rows | Catalog owner | Same day |
| LLM security warnings | 0 approved rows without reviewer acknowledgement | Security owner | Before import approval |

### Shadow Mode Criteria

- Sample size: 100 percent of pilot tenant listings and at least 10,000 rows or all rows for larger internal tenants.
- Blocking mismatches: any MRP cap mismatch, wrong listing id, wrong barcode mapping, wrong tenant/outlet, missing lineage, RLS mismatch, inventory state mismatch, or exact stock exposure fails shadow mode.
- Non-blocking display mismatches: display-name/order differences may pass only if <= 0.1 percent of sampled rows and approved by commerce owner.
- Duration: 7 consecutive days for internal tenant and 3 consecutive days for pilot tenant with no blocking mismatches.
- Checkout snapshot shadow: 1,000 internal order attempts or 7 days, whichever is larger, with zero accepted lines that would have been rejected by canonical validation.

### Rollback and Repair

Rollback is flag-first and non-destructive.

1. Disable `catalog.v2_writes_enabled`, `catalog.checkout_snapshot_enabled`, `catalog.inventory_balance_reservable`, `catalog.import.apply_enabled`, and `catalog.global_merge_enabled`.
2. Pause `catalog_import_apply`, `catalog_inventory_sync`, and `catalog_moderation_apply` workers.
3. Preserve canonical/audit/lineage data; destructive rollback is forbidden.
4. Keep compatibility views read-only for downstream consumers.
5. Run rollback verification reports:
   - `report_catalog_active_mrp_violations`: must return 0 active visible violations.
   - `report_catalog_duplicate_erp_non_archived`: must return 0 unresolved rows.
   - `report_catalog_duplicate_active_barcodes`: must return 0 unresolved rows.
   - `report_catalog_unknown_inventory_checkout_enabled`: must return 0 checkout-enabled hot active listings.
   - `report_catalog_half_applied_import_batches`: must return 0 batches outside allowed repair state.
   - `report_catalog_snapshot_stale_acceptance`: must return 0 accepted stale snapshots.
   - `report_catalog_rls_policy_gaps`: must return 0 tenant tables without RLS.
6. Repair owner is assigned by failed report: commerce for MRP, catalog for duplicate/barcode/schema, integrations for import, inventory for stock, checkout for snapshot, security for RLS/privacy.
7. Re-enable only after failed report returns 0 and owner attaches repair evidence to the release gate.

### Compatibility View Retirement

Compatibility views may be dropped only after:

- Two production releases with `catalog_compat_view_read_total == 0` for every compatibility view.
- No registered generated client references stale names.
- Release owner signs the retirement proof.
- Drop migration passes rollback rehearsal that recreates read-only views without data mutation.

## Implementation Notes

- Use generated enum types or CHECK constraints; no free-form status strings.
- Use `COALESCE(outlet_id, zero_uuid)` only in indexes and compatibility logic.
- Business code resolves primary outlet explicitly when V2-062 is enabled.
- Event publication is outbox-backed and schema-registered through V2-051.
- Import apply and checkout snapshot use deterministic row lock order: tenant, outlet, listing id, inventory balance id.
- `qty_available` is generated in the normative contract; if a target DB cannot support it, transactionally maintained fallback must pass the same DDL and concurrency tests through an approved compatibility exception.
- Do not copy ADR text as authority unless restated here.

## Open Questions

The defaults below are non-blocking implementation defaults. The `BLOCKED DECISIONS` section above still gates engineering start and production enablement.

| ID | Default for implementation | Blocking |
|---|---|---|
| V2-024-OQ-NB-001 | Keep `outlet_id` nullable until V2-062; normalize in indexes. | No |
| V2-024-OQ-NB-002 | Customer search exposes availability state only, not exact stock. | No |
| V2-024-OQ-NB-003 | Checkout uses listing MRP; picker revalidates selected lot/package MRP. | No |
| V2-024-OQ-NB-004 | API-proxied search remains MVP default; no direct Meilisearch tenant tokens. | No |

## Definition of Done

- Canonical schema, constraints, indexes, RLS policies, migrations, and backfill/import validation pass in CI against the exact contract in this spec.
- OpenAPI and event contracts are registered and fixture-tested for every endpoint and event listed above.
- MRP, weighted quantity, duplicate listing/barcode, import lineage, barcode validation, search stale, inventory unknown, global merge, RLS, retention, AI security, and abuse-control tests pass.
- BYO file/manual import plus AI mapping/human review can apply approved rows to canonical backend in staging without external checkout authority.
- Observability dashboards, alerts, owners, runbooks, and support evidence views are available in staging.
- Rollout flags, backfill thresholds, shadow comparison, compatibility retirement proof, and rollback verification reports are tested without data loss.
- The named owners resolve or formally gate all `BLOCKED DECISIONS`; until then the spec remains blocked for engineering start and production enablement.
