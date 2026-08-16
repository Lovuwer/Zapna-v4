spec_id: V2-024
title: V2-024: Phase 1 One-Store Catalog, Listing, Price, And Stock Model
status: Implemented foundation with Phase 1 compatibility amendment
updated_at: 2026-07-19

# V2-024: Phase 1 One-Store Catalog, Listing, Price, And Stock Model

## Status

This is the Phase 1 canonical catalog model for the one-supermarket pilot. It replaces the universal/global catalog platform scope with a focused one-store model while preserving `store_id` and `outlet_id` in every operational record.

This spec defines the records that become authoritative only after V2-025 approved publish. It is not a full marketplace catalog or global dedup platform.

## Purpose

Store the customer-visible catalog, listing, price, and online stock that Zapna uses after an approved import:

```text
approved import rows
-> product/category/listing/price/stock records
-> storefront browse/search/cart/order snapshot
```

Zapna published catalog and stock are the checkout authority for Phase 1. Pending uploads, staged rows, POS files, Gemini suggestions, search documents, and client caches are not checkout authority.

## Phase 1 Scope

- Model one supermarket and one outlet explicitly.
- Preserve `store_id` and `outlet_id` on product, category, listing, price, stock, and publish lineage records.
- Store product identity, category, local listing, optional barcode/PLU,
  fixed-pack label/UOM, optional MRP for fresh produce, required selling price,
  active/hidden status, fixed-scale stock, and stock freshness.
- Store money as integer paise.
- Preserve the implemented fixed-scale `N.NNN` quantity representation. Phase 1
  fixed-pack listings use only whole pack counts encoded as `N.000`; variable
  weight and customer-entered fractional quantities are not supported by
  checkout.
- Enforce selling price not above MRP only where MRP is present.
- Allow product images only through clean V2-029 image references.
- Provide published records for storefront, checkout, picker, rider, and operator views.

## Out Of Scope

- Alcohol, tobacco, prescription medicines, and other age- or prescription-
  controlled goods. Ordinary groceries, packaged food, household goods, meat,
  and personal care remain eligible subject to the supermarket's compliance.
- Global product moderation, marketplace catalog, multi-store discovery, multi-tenant dedup platform, connector marketplace, POS writeback, live POS checkout authority, Frappe, ERPNext, POSNext, generic BYO ERP platform, live Tally, ODBC, local-agent integration, promotions, GST invoice automation, returns/RTO, wallet, loyalty, route optimization, or AI direct publish.
- Search engine implementation; search reads published records and remains non-authoritative.
- Order lifecycle, payment, picker tasks, and rider tasks; those specs consume
  published catalog snapshots.

## Dependencies And Foundation

| Dependency | Use |
|---|---|
| V2-004 | Postgres, RLS, tenant/outlet context, idempotency, API envelope. |
| V2-026 | Capabilities for catalog publish, correction, hide/unhide, support reads. |
| V2-050 | Versioned routes and generated clients. |
| V2-029 | Product image upload readiness. |
| V2-025 | Only approved apply writes into this model. |
| V2-032 | Guardrail reference: source files are evidence, not checkout authority. |
| Domain guards | Catalog publish, stock visibility, and ordering pause are owned by catalog/order specs. |

## Core Data Model

### `store`

| Field | Notes |
|---|---|
| `store_id` | The pilot supermarket. |
| `name` | Store display name. |
| `status` | `setup`, `active`, `paused`, `closed`. |

### `outlet`

| Field | Notes |
|---|---|
| `outlet_id` | Pilot outlet. |
| `store_id` | Parent store. |
| `name` | Outlet display name. |
| `status` | `setup`, `active`, `paused`, `closed`. |

### `category`

| Field | Notes |
|---|---|
| `category_id` | Store-scoped category id. |
| `store_id`, `outlet_id` | Required scope. |
| `parent_category_id` | Optional tree parent. |
| `display_name` | Customer-visible name. |
| `sort_order` | Storefront ordering. |
| `status` | `active` or `hidden`. |

### `product`

| Field | Notes |
|---|---|
| `product_id` | Store-scoped product identity. |
| `store_id`, `outlet_id` | Required scope. |
| `display_name` | Canonical customer-visible name. |
| `brand` | Optional. |
| `pack_size` | Display pack, such as `500 g`. |
| `unit_of_measure` | Controlled unit code. |
| `barcode` | Optional GTIN/barcode. |
| `local_sku` | Optional store item code. |
| `image_upload_id` | Optional while draft/pending image; customer-visible/orderable listing requires one ready clean primary image. |
| `catalog_kind` | `packaged` or `fresh_produce`; both use this same canonical product/listing/stock model. |
| `status` | `draft`, `published`, `hidden`, `archived`. |

### `listing`

| Field | Notes |
|---|---|
| `listing_id` | Sellable item id. |
| `store_id`, `outlet_id`, `product_id` | Required scope. |
| `category_id` | Required for published listing. |
| `mrp_paise` | Optional only for fresh produce; otherwise required when legally/commercially applicable. |
| `selling_price_paise` | Required for published listing. |
| `is_orderable` | Backend-owned orderability flag. |
| `primary_image_state` | `pending`, `ready`, or `blocked`; only `ready` may be customer-visible/orderable. |
| `status` | `draft`, `published`, `hidden`, `out_of_stock`, `archived`. |
| `source_import_run_id` | Latest publish source. |
| `version` | Incremented on visible changes. |

### `stock_snapshot`

| Field | Notes |
|---|---|
| `stock_snapshot_id` | Current online stock row. |
| `store_id`, `outlet_id`, `listing_id` | Required scope. |
| `quantity_available` | Implemented fixed-scale decimal text. Phase 1 fixed-pack stock is encoded as `N.000`. |
| `stock_state` | `in_stock`, `low_stock`, `out_of_stock`, `unknown`, `paused`. |
| `source_import_run_id` | Latest approved import source. |
| `freshness_at` | When source stock was published. |
| `version` | Incremented on stock changes. |

### `catalog_publish_ledger`

Records V2-025 apply decisions, before/after hashes, row counts, actor, and rollback/repair classification.

## API Contract

Read APIs may be used by customer, operator, picker, rider, and backend services.
Mutating APIs split into two narrow lanes: V2-025 publish/correction writes for
product/listing/price/stock, and post-publish operator visibility overlays for
hide/unhide/pause. Visibility overlays cannot create products, change price,
change stock, or bypass V2-025 import publish authority; they require
idempotency, reason codes, capability checks, and audit.

| Route | Method | Purpose |
|---|---|---|
| `/v1/catalog/categories` | `GET` | Customer/operator category list for current store/outlet. |
| `/v1/catalog/listings` | `GET` | Published listing list with filters and search text. |
| `/v1/catalog/listings/{listing_id}` | `GET` | Listing detail with price/MRP/availability. |
| `/v1/internal/catalog/publish` | `POST` | V2-025 applies approved rows atomically. |
| `/v1/internal/catalog/listings/{listing_id}/snapshot` | `POST` | Checkout/order service creates authoritative line snapshot. |
| `/v1/operator/catalog/listings/{listing_id}/visibility` | `POST` | Operator hide/unhide/pause under capability checks. |

### Stable Problem Codes

- `catalog.listing_not_found`
- `catalog.listing_not_published`
- `catalog.price_above_mrp`
- `catalog.stock_unavailable`
- `catalog.stock_unknown`
- `catalog.stale_version`
- `catalog.wrong_store_or_outlet`
- `catalog.publish_not_approved`
- `catalog.feature_disabled`

## Roles And Capabilities

| Actor | Capability |
|---|---|
| Customer | Read published visible catalog only. |
| Owner | Approve publish, hide/unhide listings, pause ordering. |
| Operator | Review catalog, hide listing, view stock state, request correction. |
| Backend publish worker | Apply approved V2-025 import rows. |
| Checkout/order service | Create line snapshots from published records. |
| Picker/rider | Read order-linked listing snapshots, not mutate catalog. |

## Catalog Guards

| Guard | Default | Effect |
|---|---|---|
| `catalog.published_reads.enabled` | Off | Enables storefront catalog reads. |
| `catalog.publish_apply.enabled` | Off | Enables V2-025 approved apply. |
| `catalog.ordering.enabled` | Off | Allows checkout to snapshot orderable listings. |
| `catalog.operator_visibility.enabled` | Off | Enables operator hide/unhide/pause actions. |
| `catalog.emergency_pause_new_orders` | Off | Stops new checkout snapshots while preserving catalog reads and existing order visibility. |

Catalog guards cannot weaken RLS, tenant/outlet filtering, MRP checks, publish
approval, audit, idempotency, or checkout revalidation.

## State Machine

### Listing

```text
draft
-> published
-> hidden
-> published
```

Other terminal or exception states:

```text
out_of_stock
archived
```

### Stock

```text
unknown
-> in_stock
-> low_stock
-> out_of_stock
```

Exception state:

```text
paused
```

Checkout may use only `listing.status = published`, `is_orderable = true`, valid price/MRP, and stock state that permits the requested quantity.

## Thought Experiments

- Operator rejects half the import rows: only approved rows write product/listing/stock records; rejected rows stay out of customer reads.
- Published stock says four units, customer tries to order five: checkout snapshot rejects or caps the cart line using V2-024 stock; it does not query POS.
- Customer orders while new import is under review: order uses current published listing and stock versions, not pending staged rows.
- Search returns stale hidden listing: checkout/internal snapshot re-reads V2-024 and rejects hidden, archived, stale, or out-of-stock listings.
- Gemini maps wrong category or unit: no effect until V2-025 approval; V2-024 constraints can still reject invalid UOM or price/MRP.
- Operator pauses ordering during incident: `catalog.emergency_pause_new_orders` blocks new snapshots while existing catalog, orders, audit, and support views remain readable.
- Phase 2 POS writeback fails after Zapna order succeeds: V2-024 remains the online catalog/stock source; POS failure cannot mutate paid Zapna order state.

## Verification Evidence

Implementation must record:

- DDL/RLS/idempotency/API contract test commands and exit codes.
- Catalog publish fixtures for create/update/hide/unhide, price above MRP rejection, duplicate barcode/SKU warning, and stock update.
- Checkout snapshot tests for stale version, hidden listing, out-of-stock, quantity above available, and wrong store/outlet.
- Evidence that storefront and search read only published visible records.
- Rollback/repair smoke showing publish ledger can identify changed rows and block half-applied imports.

## Narrow V2-068 Transactional Availability Amendment

This amendment does not reopen or rebuild the completed product, category,
listing, price, or stock model.

- The implemented `quantity_available` fixed-scale storage, validation, and
  OpenAPI contract remain unchanged. There is no quantity-column migration and
  no second integer stock authority.
- Phase 1 import publication and the later V2-068 cart/order path represent a
  fixed-pack count `N` as `N.000`. V2-068 must reject fractional cart,
  commitment, release, and consumption quantities rather than changing the
  implemented V2-024 quantity type.
- V2-025 remains the only owner allowed to import-publish an on-hand base,
  source import reference, or other source facts.
- When the later V2-068 stock-account slice is implemented, its typed
  in-process domain command may update only
  `stock_snapshot.quantity_available`, derived `stock_state`, and the visible
  stock `version` for order commitment, release, consumption, or V2-025 rebase.
- That V2-068 write must participate in the same database transaction as its
  owning order/rebase command, preserve V2-025 source facts, use the shared
  deterministic listing lock order, and leave no partially updated projection.
- V2-024 remains the canonical customer-visible stock read projection; V2-068
  owns transactional order-admission accounting, not a second catalog or stock
  read model.
- Until V2-068 is implemented, verified, and enabled, the existing V2-025-only
  update behavior remains unchanged.

Required evidence adds V2-025-rebase/order concurrency, projection parity,
source-fact immutability, exact-once release/consume, rollback tests, and
V2-068 rejection of non-`.000` Phase 1 order quantities.

## Parallel Worktree Contract

- V2-024 is an implemented foundation. The fixed-pack alignment worktree adds
  no storage migration, parallel quantity type, or replacement catalog path.
- Stable catalog fixtures use the existing fixed-scale contract, including
  `4.000` as four fixed packs. V2-068 may consume those fixtures only after
  they are merged; it must not import an unmerged catalog branch.
- V2-068 owns new order-accounting files and cross-domain transaction
  migrations. V2-024/V2-025 worktrees retain exclusive ownership of existing
  catalog publication files and source-fact migrations.
- Exact file paths and migration identifiers must be reserved in the
  implementation plan so concurrent worktrees have disjoint ownership.

## Foundation Usage Evidence

- Owning slice remains V2-024 catalog; the only additive consumer is V2-068
  transactional availability.
- V2-004 owns transaction/RLS/idempotency primitives, V2-026 owns protected
  actions/audit, V2-050 owns generated contracts, and V2-001 owns release gates.
- V2-048, live POS/ERP, PhonePe, automatic reconciliation, and a parallel stock
  foundation remain forbidden/deferred.
- New foundation introduced: No.

## Empty-Catalog Independent Identity Proof

The initial-catalog bulk onboarding consumer may call one narrow V2-024
transaction seam. `CatalogIdentityTransaction` first takes the existing
tenant/store/outlet publication-scope lock and returns an opaque, one-use proof
only when that complete scope contains zero categories, products, listings,
and stock records. The proof is bound to the exact caller transaction and
trusted scope and expires at transaction completion.

With that proof, the V2-024 resolver may accept a stable ordered set whose
category, product, listing, and stock dispositions are all explicitly
`create_new`. It allocates one distinct UUIDv4 identity of each kind per row
and validates their relationships. It does not group repeated labels, infer a
category, match an existing identity, accept client-generated IDs, persist an
import decision, publish catalog data, or start another transaction.

The operator-facing V2-025 action must explicitly confirm the four independent
identities per accepted row. Existing-identity selection, category grouping,
and any scope with existing catalog records remain on the row-level workflow.
The empty proof is an authorization prerequisite for identity allocation, not
evidence that the later apply or publication succeeded.

## Definition Of Done

- Store, outlet, product, category, listing, price, stock, and publish ledger records exist with `store_id` and `outlet_id`.
- Only V2-025 approved apply can import-publish product, price, stock-base, or
  source facts. After the narrow amendment is enabled, V2-068 may update only
  the current transactional quantity/state/version projection defined above;
  operator visibility overlays may hide, unhide, or pause published listings
  under audit.
- Checkout snapshots are created from published Zapna records only.
- Money, MRP, quantity, duplicate identity, visibility, and tenant/outlet checks are enforced.
- Pending imports, AI suggestions, source files, search projections, and client caches are non-authoritative.
