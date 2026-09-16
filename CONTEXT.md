# Zapna v5 Domain Language

Zapna v5 uses one shared domain language across the catalog and commerce phases. Phase 1 establishes the real supermarket catalog import/publication path; later phases extend that same model into ordering, fulfilment, delivery, and payment status. The supermarket owns the commercial transaction; Zapna supplies the software that coordinates those capabilities.

## Language

**Supermarket**:
The legal seller, inventory owner, invoice issuer, refund-liability owner, and direct recipient of customer funds.
_Avoid_: Marketplace seller, Zapna merchant

**Outlet**:
One physical/operational location of a Supermarket. Phase 1 is intentionally one-outlet, but imports, stock, availability, publication, and customer projections remain bound to the exact server-owned outlet scope so future multi-outlet support cannot leak commerce state between locations.
_Avoid_: Store as an interchangeable stock scope

**Zapna**:
The software orchestrator. Zapna does not become the seller of record merely because it presents a catalog or coordinates ordering.
_Avoid_: Seller of record

**Owner**:
The supermarket actor who controls store configuration and workforce membership.
_Avoid_: Platform admin

**Operator**:
The supermarket actor who manages imports, catalog corrections, stock corrections, orders, windows, COD records, and operational exceptions.
_Avoid_: Support agent, finance admin

**Picker**:
The supermarket worker who self-claims eligible orders and resolves each line as Picked or Unavailable.
_Avoid_: Warehouse operator

**Rider**:
The supermarket worker who self-claims packed delivery tasks and records pickup, collection, delivery, or failure.
_Avoid_: Third-party logistics provider

**Source SKU**:
One stable sellable item identity from a supermarket's POS, ERP, or inventory export. A source SKU preserves the supermarket's own item code, barcode when present, source name, price, stock, and other source facts.
_Avoid_: Canonical product, customer product

**Source SKU materialization**:
The deterministic step after a Mapping Profile is confirmed that turns immutable parsed source evidence into snapshot-scoped Source SKU candidates with provenance and validation outcomes. Parsing rows are evidence, not Source SKUs; normalized commerce values remain derived from and traceable to the original source facts.
_Avoid_: Parsing, enrichment, raw-row transport

**Source product identity**:
The store-scoped identifier Zapna uses to recognize the same Source SKU across recurring imports. Item Code is preferred when stable; a barcode or another explicitly chosen stable source field may be used instead.
_Avoid_: Zapna product ID

**GTIN**:
A globally scoped trade-item identifier when the source barcode is validated as a GTIN. A GTIN may connect equivalent sellable packs across supermarkets; a store-local barcode or PLU does not.
_Avoid_: Any numeric barcode

**Canonical Product**:
Zapna's customer-facing product family: the substantially same consumer product independent of pack size. Example: "Coca-Cola Original Taste".
_Avoid_: Source row, store listing, pack size

**Canonical Variant**:
One globally reusable pack or quantity of a Canonical Product, usually identified by a GTIN when one exists. Example: the 750 ml pack of Coca-Cola Original Taste.
_Avoid_: Store price, store stock

**Store Listing**:
One supermarket's sellable offer for a Canonical Variant or store-local variant. It owns the supermarket-specific source identity, selling price, MRP, stock, availability, and optional presentation overrides.
_Avoid_: Canonical Variant, global product

**Store-local variant**:
A sellable pack that has no trustworthy global identifier and therefore remains scoped to one supermarket. It may later be linked to a Canonical Variant if a trustworthy GTIN or catalog match is established.
_Avoid_: Unverified global product

**Mapping Profile**:
A supermarket-scoped remembered interpretation of one stable export shape: selected sheet/header strategy, source identity field, source-column mappings, and source-category mappings. In one-outlet Phase 1 it is persisted and applied under the exact server-owned supermarket/store/outlet import scope; cross-outlet reuse is not implied by the current contract.
_Avoid_: One import run

**Import Snapshot**:
One submitted inventory export interpreted as a complete inventory snapshot for the selected supermarket/outlet scope. It produces a reviewable set of proposed catalog, price, stock, and availability changes before application.
_Avoid_: Incremental event stream

**Parsing**:
Turning CSV/XLSX bytes into sheets, rows, headers, and cell values without deciding what those values mean.
_Avoid_: Mapping, enrichment

**Mapping**:
Relating source columns to Zapna commerce fields such as item code, barcode, display-name source, selling price, MRP, and stock.
_Avoid_: Product naming, category classification

**Normalization**:
Converting source values into canonical syntactic forms without inventing meaning, such as money to integer paise or pack text into normalized quantity/unit values when the source supports it.
_Avoid_: Enrichment

**Enrichment**:
Producing customer-presentation metadata from trusted source facts or approved external catalog evidence, such as cleaned display names, category suggestions, pack labels, product-family grouping, and imagery. Enrichment never changes source price, stock, item code, or GTIN.
_Avoid_: Source-of-truth commerce data

**Canonical taxonomy**:
Zapna's customer-facing department and subcategory tree shared by Phase 1 supermarkets. Store source categories map into this taxonomy; store-specific campaigns remain merchandising collections rather than new taxonomies.
_Avoid_: Raw POS category tree

**Catalog verification state**:
The trust state of shared canonical metadata: Candidate, Verified, or Quarantined. Only Verified metadata may be reused automatically across supermarkets.
_Avoid_: Store listing availability

**Store presentation override**:
A supermarket-scoped override to canonical presentation such as display name, category, or image. It never changes the canonical GTIN and never turns store price or stock into global metadata.
_Avoid_: Canonical correction

**Fresh-produce import**:
A separate operator workflow for store-defined produce and fixed-pack items that can publish through the same customer catalog while remaining store-local when no trustworthy global identity exists.
_Avoid_: Separate produce inventory system


**Import review outcome**:
The operator-facing result of validating and enriching one Source SKU for an Import Snapshot. `Ready` means the proposed customer presentation is safe to include in preview/publication without item-by-item approval; `Needs attention` means a human decision is still required and the item stays unpublished; `Excluded` means invalid source evidence prevents publication until the source problem is corrected.
_Avoid_: Catalog verification state, Gemini confidence

**Owner Run**:
The Phase 1 acceptance exercise in which a human supermarket operator uses an owner-supplied CSV/XLSX through the real Operator UI, API, Postgres state, configured Gemini provider, publication path, and Customer app without fixture-only shortcuts, mocked provider success, or manual database repair.
_Avoid_: Regression fixture, demo run, parser test

**Regression Corpus**:
The deterministic set of small workbook and contract scenarios that preserves known import/catalog failure classes. It supports implementation confidence but never substitutes for a passing Owner Run.
_Avoid_: Phase 1 acceptance authority, Golden Run

**Order-bound stock commitment**:
Stock deducted atomically when an order is created in Awaiting payment or COD/pay-at-pickup state and released only by a legal cancellation, payment expiry/failure, or verified recovery transition.
_Avoid_: Cart reservation

**Delivery window**:
An operator-configured scheduled-delivery interval with its own order-count capacity.
_Avoid_: Instant-delivery promise

**Pickup window**:
An operator-configured store-pickup interval with capacity independent from delivery capacity.
_Avoid_: Delivery slot

**Customer-visible status**:
A simple projection of canonical payment, order, fulfilment, and delivery state; it is never an independent state authority.
_Avoid_: Client order state
