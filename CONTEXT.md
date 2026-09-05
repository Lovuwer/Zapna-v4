# Zapna Phase 1 Domain Language

Zapna Phase 1 is a one-outlet supermarket ordering system. The supermarket owns the commercial transaction; Zapna supplies the software that coordinates catalog, ordering, fulfilment, delivery, payment status, and customer-facing projections.

## Language

**Supermarket**:
The legal seller, inventory owner, invoice issuer, refund-liability owner, and direct recipient of customer funds.
_Avoid_: Marketplace seller, Zapna merchant

**Zapna**:
The software orchestrator. Zapna does not become the seller of record merely because it presents a catalog or coordinates ordering.
_Avoid_: Seller of record

**Outlet address**:
The human-readable structured postal address for one supermarket outlet. It may be suggested from a map/place provider and corrected by the Owner, but it is distinct from the outlet's confirmed geographic point.
_Avoid_: Outlet pin, coordinates

**Outlet pin**:
The Owner-confirmed geographic point for one supermarket outlet. It is the centre used for delivery serviceability and the store pickup/navigation destination for Riders. The Owner's current device location is never assumed to be the Outlet pin.
_Avoid_: Owner location, Google place result, typed latitude/longitude

**Serviceability policy**:
The Owner-controlled rule that combines the confirmed Outlet pin with a positive Delivery radius to decide whether a confirmed Customer delivery pin is eligible for new delivery admission. Changes apply to future admission; an already admitted Order keeps its frozen serviceability promise.
_Avoid_: Visual map circle, current device location, route-optimization result

**Delivery radius**:
The maximum geographic distance from the confirmed Outlet pin within which a confirmed Customer delivery pin may be serviceable for new Orders.
_Avoid_: Driving distance, polygon zone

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
The supermarket worker who self-claims one released Delivery Run and executes its ordered Delivery stops, recording pickup, COD collection, delivery, or failure for each stop.
_Avoid_: Third-party logistics provider

**Source SKU**:
One stable sellable item identity from a supermarket's POS, ERP, or inventory export. A source SKU preserves the supermarket's own item code, barcode when present, source name, price, stock, and other source facts.
_Avoid_: Canonical product, customer product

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
A supermarket-scoped remembered interpretation of one stable export shape: selected sheet/header strategy, source identity field, source-column mappings, and source-category mappings.
_Avoid_: One import run

**Import Snapshot**:
One submitted inventory export interpreted as a complete inventory snapshot for the selected supermarket scope. It produces a reviewable set of proposed catalog, price, stock, and availability changes before application.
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

**Order-bound stock commitment**:
Stock deducted atomically when an Order is created in Awaiting payment or COD/pay-at-pickup state. A legal pre-fulfilment cancellation/recovery may release it; successful fulfilment converts it into a Fulfilled stock movement rather than making the quantity sellable again.
_Avoid_: Cart reservation

**Fulfilled stock movement**:
A Zapna-owned record that quantity physically left supermarket inventory through a fulfilled Order. It continues reducing Sellable stock after delivery until an explicit verified reconciliation establishes that the supermarket's source inventory now accounts for that movement.
_Avoid_: Released commitment, inferred POS sale

**Sellable stock**:
The quantity Zapna may admit into new customer Orders after combining the supermarket's latest imported source stock with active Order-bound stock commitments, unreconciled Fulfilled stock movements, Stock discrepancies, and verified stock corrections. A recurring stock import never silently resurrects quantity already committed, fulfilled but unreconciled, or physically disproven.
_Avoid_: Raw imported stock, cart stock

**Stock discrepancy**:
An operator-visible fact that physical picking disproved the currently sellable quantity for a Store Listing. An Unavailable picker decision may reduce the Order and COD amount, but the missing quantity is not returned to Sellable stock until a verified stock correction or later trusted source snapshot supports it.
_Avoid_: Automatic restock

**Delivery window**:
An operator-configured scheduled-delivery interval with its own order-count capacity.
_Avoid_: Instant-delivery promise

**Delivery Run**:
A supermarket delivery workload containing one or more packed Orders for the same Delivery window. Zapna proposes Delivery Runs, an Operator may review or rearrange them, the Operator releases them, and one Rider self-claims the whole run.
_Avoid_: Individual rider order, route optimization result

**Delivery stop**:
One Order within a Delivery Run, with its own destination, COD obligation, delivery outcome, and failure state.
_Avoid_: Delivery Run

**Dispatch**:
The supermarket operation of grouping packed Orders into Delivery Runs, reviewing readiness, releasing runs to Riders, and handling failed Delivery stops.
_Avoid_: Third-party logistics marketplace

**Ordering mode**:
The supermarket's admission control for new Orders: Open admits eligible Orders, Busy protects the nearest/current Delivery window while later capacity may remain available, and Pause admits no new Orders while customers may continue browsing.
_Avoid_: Store open hours

**Pickup window**:
An operator-configured store-pickup interval with capacity independent from delivery capacity.
_Avoid_: Delivery slot

**Customer-visible status**:
A simple projection of canonical payment, order, fulfilment, and delivery state; it is never an independent state authority.
_Avoid_: Client order state
