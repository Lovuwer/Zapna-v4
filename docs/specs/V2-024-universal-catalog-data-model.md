spec_id: V2-024
title: V2-024: Phase 1 Multi-Supermarket Catalog, Listing, Price, And Stock Model
status: Implemented foundation with Phase 1 compatibility amendment
updated_at: 2026-08-03

# V2-024: Phase 1 Multi-Supermarket Catalog, Listing, Price, And Stock Model

## Status

This is the Phase 1 canonical catalog model for multiple independent
supermarket tenants, each with exactly one outlet. It preserves `store_id` and
`outlet_id` in every operational record while reserving the platform master
taxonomy for shared category identity.

V2-074's detailed `onboarding_state` is separate. Its
`draft|configured|activation_pending|rejected` states project to existing
store/outlet `setup`; `active`, `paused`, and `closed` project one-to-one. No
additional V2-024 status value is introduced.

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

- Model each independent supermarket and its exactly one outlet explicitly.
- Preserve `store_id` and `outlet_id` on product, category, listing, price, stock, and publish lineage records.
- Store product identity, category, local listing, optional barcode/PLU,
  fixed-pack label/UOM, optional MRP for fresh produce, required selling price,
  active/hidden status, fixed-scale stock, and stock freshness.
- Represent each independently sellable grocery choice, such as a distinct
  pack size or flavour, as its own product/listing with its own stable ID,
  barcode/SKU, price, and stock. Phase 1 does not add a generic option/variant
  engine.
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
| `category_id` | Platform-owned stable master-category ID. |
| `taxonomy_version` | Version bound to mapping and publication. |
| `level` | Exactly `1` or `2`. |
| `parent_category_id` | Absent at level one; exactly one level-one parent at level two. |
| `display_name` | Customer-visible name. |
| `sort_order` | Platform-owned storefront ordering. |
| `mapping_active` | Boolean; false categories remain visible but empty. |

Stores reference these IDs from listings. They cannot create, delete, rename,
reorder, or reactivate category definitions.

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
| `category_id` | Required active master-category ID for a newly published listing. |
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

### `catalog_substitution_relationship`

V2-024 owns the operator-authored directed relationship between one original
listing and one allowed substitute listing. Both listings must belong to the
same tenant/store/outlet and active master category. Phase 1 equivalence is
deliberately one-for-one: each unavailable original unit may consume one
substitute unit. The row stores relationship ID, both listing IDs, active
state, version, actor, reason, and timestamps. It contains no price, stock, or
order state. V2-059 compares the current candidate price with the particular
order's frozen original price. Deactivation preserves history.

## API Contract

Read APIs may be used by customer, operator, picker, rider, and backend services.
Mutating APIs split into two narrow lanes: V2-025 publish/correction writes for
product/listing/price/stock, and post-publish operator visibility overlays for
hide/unhide/pause. Visibility overlays cannot create products, change price,
change stock, or bypass V2-025 import publish authority; they require
idempotency, reason codes, capability checks, and audit.

| Route | Method | Purpose |
|---|---|---|
| `/v1/catalog/categories` | `GET` | Canonical latest platform taxonomy snapshot for customer/operator reads, including inactive/empty categories. |
| `/v1/catalog/listings` | `GET` | Published listing list with filters and search text. |
| `/v1/catalog/listings/{listing_id}` | `GET` | Listing detail with price/MRP/availability. |
| `/v1/internal/catalog/publish` | `POST` | V2-025 applies approved rows atomically. |
| `/v1/internal/catalog/listings/{listing_id}/snapshot` | `POST` | Checkout/order service creates authoritative line snapshot. |
| `/v1/operator/catalog/listings/{listing_id}/visibility` | `POST` | Operator hide/unhide/pause under `catalog.listing.override.write`. |
| `/v1/operator/catalog/listings/{listing_id}/substitutes/{candidate_listing_id}` | `PUT` | Create, activate, or deactivate one directed same-store substitute relationship under `catalog.substitute_relationship.write`. |

The substitution-relation mutation is a routine tenant merchandising action,
not a V2-026 high-risk protected action: it cannot change price, stock, order
state, payment, or customer preference, and V2-059 still requires customer
opt-in plus server-side candidate validation at pick time. It therefore uses a
current paired staff session rather than a fresh step-up challenge, but still
requires the exact capability, server-loaded tenant/store/outlet ownership for
both listings, `expected_version`, V2-004 idempotency, and an immutable audit
event. Customer, picker, rider, cross-store, stale-version, and service-actor
writes fail closed.

The visibility mutation follows the same routine tenant-config boundary under
`catalog.listing.override.write`: current paired staff session, server-loaded
tenant/store/outlet/listing, `expected_version`, V2-004 idempotency, and audit
are mandatory. It needs no fresh step-up because it changes only the reversible
visibility overlay, never price, stock, payment, order history, or the canonical
listing record. Missing capability, cross-scope, stale, service-actor, picker,
rider, and customer writes fail closed.

### Stable Problem Codes

- `catalog.listing_not_found`
- `catalog.listing_not_published`
- `catalog.price_above_mrp`
- `catalog.stock_unavailable`
- `catalog.stock_unknown`
- `catalog.stale_version`
- `catalog.wrong_store_or_outlet`
- `catalog.publish_not_approved`
- `catalog.substitute_not_same_scope`
- `catalog.substitute_not_equivalent`
- `catalog.substitute_relationship_stale`
- `catalog.feature_disabled`

## Roles And Capabilities

| Actor | Capability |
|---|---|
| Customer | Read published visible catalog only. |
| Owner | Approve publish, hide/unhide listings, pause ordering, and manage same-store substitute relations with `catalog.substitute_relationship.write`. |
| Operator | Review catalog, hide listing, view stock state, request correction, and manage same-store substitute relations only when granted `catalog.substitute_relationship.write`. |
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
- V2-025 remains the only owner allowed to import-publish an on-hand base and
  source import reference. An approved V2-057 physical count may publish a
  later on-hand observation only through V2-068's canonical stock-account
  command; neither V2-057 nor its UI writes this projection directly.
- When the later V2-068 stock-account slice is implemented, its typed
  in-process domain command may update only
  `stock_snapshot.quantity_available`, derived `stock_state`, and the visible
  stock `version` for order commitment, release, consumption, V2-025 rebase, or
  a V2-057-approved physical observation.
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

## Definition Of Done

- Store, outlet, product, listing, price, stock, and publish ledger records
  exist with `store_id` and `outlet_id`; platform master categories retain
  stable IDs without becoming store-owned records.
- Only V2-025 approved apply can import-publish product, price, stock-base, or
  source facts. After the narrow amendment is enabled, V2-068 may update only
  the current transactional quantity/state/version projection defined above;
  operator visibility overlays may hide, unhide, or pause published listings
  under audit.
- Checkout snapshots are created from published Zapna records only.
- Money, MRP, quantity, duplicate identity, visibility, and tenant/outlet checks are enforced.
- Pending imports, AI suggestions, source files, search projections, and client caches are non-authoritative.

## V2-074 Multi-Supermarket And Master-Taxonomy Amendment

This amendment supersedes earlier store-owned category-definition clauses.
Existing store-scoped category records are compatibility projections only, not
an authority.

V2-024 now applies to multiple independent supermarket tenants, each with
exactly one outlet. `store_id` identifies the supermarket within its tenant;
all operational records remain tenant/store/outlet scoped and RLS-bound. A
second outlet is rejected by the onboarding aggregate, not represented as a
second catalog scope.

Add a platform-owned `master_category` contract with stable ID, taxonomy
version, level (`1` or `2`), parent ID for level two only, display name, sort
order, and mapping-active state. The database must enforce no parent for level one,
exactly one level-one parent for level two, no cycles, and no level greater than
two. Stores reference active master IDs; they cannot create or mutate master
categories. Customer navigation returns every master category, including
inactive categories as empty entries; deactivation never erases the stable ID
or removes the category from the app. New mappings/listings may reference only
mapping-active IDs. V2-035 mapping runs bind a taxonomy snapshot; V2-025 approval
revalidates the snapshot and rejects stale/inactive/unknown IDs.

The platform owner may add, rename, reorder, or deactivate categories through
protected `/v1/admin/catalog/taxonomy` routes or a private CLI that calls the
same service. There is no platform-owner dashboard requirement. Categories are
never physically deleted or removed from customer navigation. Every
supermarket receives the same ordered taxonomy; categories with no currently
published products render empty.

The exact CLI identities are `cmd/catalog-taxonomy create-category` and
`cmd/catalog-taxonomy update-category`. They use the same V2-026 registered
create/update action, platform actor, target-bound single-use staff proof,
expected taxonomy version, and V2-004 idempotency key as the HTTP route. They
cannot use a service credential or direct SQL to bypass the protected command.

The canonical snapshot is:

```text
taxonomy_version
taxonomy_sha256
categories[] {
  category_id, level, parent_category_id?,
  display_name, sort_order, mapping_active
}
```

The route contract is:

| Method | Route | Contract |
| --- | --- | --- |
| `GET` | `/v1/catalog/categories` | Latest complete customer-safe snapshot, including inactive/empty categories. |
| `GET` | `/v1/admin/catalog/taxonomy` | Latest complete snapshot plus audit-safe management facts. |
| `POST` | `/v1/admin/catalog/taxonomy/categories` | Add one level-one or level-two category using expected taxonomy version and idempotency. |
| `PATCH` | `/v1/admin/catalog/taxonomy/categories/{category_id}` | Rename, reorder, activate, or deactivate; physical deletion is forbidden. |

`/v1/catalog/categories` is the one public taxonomy read; it is not a
store-scoped category authority or an alias backed by another model. Each
successful admin command atomically creates the next immutable taxonomy
version and returns its full snapshot/hash. V2-035 and V2-025 consume the same
in-process `ReadTaxonomySnapshot(version)` contract; they do not maintain a
copy. Unknown/stale expected version, invalid parent/level, duplicate ID/order,
and conflicting idempotency fail without partial publication. Stable problems
are `taxonomy.version_stale`, `taxonomy.category_not_found`,
`taxonomy.invalid_parent`, `taxonomy.inactive_for_mapping`, and
`taxonomy.idempotency_conflict`.

The existing store-scoped category records may remain as compatibility aliases
only while every published listing carries a valid master-category ID. A
deactivated category retains historical listing references but publishes zero
currently selectable products. No
parallel global catalog or search authority is introduced. Implementation is
pending V2-050 contract publication. E2E evidence must prove two stores
share the same two-level version, empty/deactivated categories remain visible,
cross-tenant reads are denied, and a failed taxonomy publish leaves no partial
category/listing state. Audit, idempotency, forced RLS, version checks, and
completion receipts remain mandatory.
