# V5-002 — Catalog import and canonical enrichment

## Problem Statement

Zapna v5 must prove that a real supermarket can turn its existing inventory export into the rich customer catalog already represented by the v5 customer app. A spreadsheet row is not necessarily a customer Product, deterministic header matching alone cannot safely understand every new supermarket export, and a per-store AI enrichment pass would waste work already learned from other stores.

Phase 1 therefore needs one bounded import system that separates source-of-truth commerce facts from customer-facing enrichment, remembers a supermarket's export format, reuses verified GTIN-backed product knowledge across supermarkets, and keeps AI unable to silently change commercial facts.

## Product Goal

For one real supermarket, complete this path:

`CSV/XLSX -> detect table -> map -> confirm -> source SKUs -> canonical product/variants -> Zapna taxonomy -> review -> import -> existing customer app`

Then prove the second matching inventory snapshot can reuse the confirmed mapping and that a second supermarket can reuse already Verified GTIN-backed product metadata without repeating product enrichment.

## Non-goals

This specification does not require:

- production queue/service topology;
- parser microservices;
- upload attestation infrastructure;
- full ERP/POS live synchronization;
- arbitrary PDFs or non-tabular reports;
- automatic cross-sheet joins;
- fresh-produce variable-weight commerce;
- dedicated search infrastructure such as Meilisearch;
- bulk copying of the entire Open Food Facts database into Zapna's canonical catalog;
- fake ratings, fake popularity, or fabricated product claims;
- image generation that invents or redesigns a branded package;
- autonomous AI writes to price, MRP, stock, item code, GTIN, or regulatory attributes.

## Governing Principles

1. **Commerce facts are deterministic.** Source item identity, barcode/GTIN, price, MRP, stock, and source availability come from the supermarket export or explicit operator correction.
2. **AI understands; it does not own commerce truth.** Gemini verifies new mappings and proposes presentation enrichment, but cannot silently change source facts.
3. **Human confirmation teaches Zapna once.** A new export shape and new shared canonical identity require review once; later matching work should be reused.
4. **The customer app is the acceptance surface.** The importer is not complete when rows reach storage; it is complete when real data drives the product/variant/category behaviors the customer app already supports.
5. **Global knowledge is separated from store-private commerce.** Reusable GTIN-backed product metadata may improve onboarding for future stores; prices, stock, source item codes, raw source names, mapping profiles, and import history never cross store boundaries.
6. **Partial failure must not destroy a working catalog.** Valid rows may progress while exceptions stay visible; recurring malformed rows retain previous state rather than being silently zeroed.
7. **Images are enrichment, not publication authority.** A missing packshot uses a safe placeholder and can be improved later.

## Domain Model

Canonical terminology is defined in `/CONTEXT.md`. This spec relies on these distinctions:

- **Source SKU** — the supermarket's own sellable item record.
- **Canonical Product** — customer-facing family, independent of pack size.
- **Canonical Variant** — one globally reusable pack/quantity, normally GTIN-backed when possible.
- **Store Listing** — one supermarket's offer for a canonical or store-local variant, carrying store price/stock/source identity.
- **Mapping Profile** — remembered interpretation of one store export shape.
- **Import Snapshot** — one complete submitted inventory snapshot and its proposed/applied changes.

## Customer Catalog Contract

The v5 customer catalog natively returns **Products with Variants**. It must not reproduce the current compatibility behavior where each backend listing is adapted into a fake Product containing exactly one variant.

Conceptually:

```ts
interface CustomerProduct {
  id: string;
  name: string;
  brand?: string;
  images: string[];
  categoryId: string;
  subcategoryId: string;
  isVeg?: boolean;
  tagline?: string;
  seller?: { name: string; fssai?: string };
  highlights?: Array<{ label: string; value: string }>;
  keyFeatures?: string[];
  returnsPolicy?: string;
  variants: CustomerVariant[];
}

interface CustomerVariant {
  id: string; // exact store sellable/checkout identity
  label: string;
  displayPrice: string;
  displayOriginalPrice?: string;
  displayDiscount?: string;
  unitLabel: string;
  inStock: boolean;
}
```

Search, category PLPs, PDP, home rails, and product cards operate on Product families. Cart and checkout select an exact Variant/Store Listing.

### Default variant

A Product must have a deliberate default variant. Phase 1 chooses:

1. smallest understood in-stock pack;
2. otherwise lowest-priced in-stock variant;
3. otherwise a stable fallback ordering.

A later operator-authored default may override this rule without changing variant identity.

## Canonical Taxonomy

Phase 1 uses the existing customer-app taxonomy as Zapna's canonical department/subcategory tree. Store source categories do not become customer taxonomy nodes.

Examples:

- `COOLDRINK`, `SOFT DRINKS`, `BEVERAGES` -> `Snacks & drinks / Cold Drinks and Juices`
- `BISCUIT` -> `Snacks & drinks / Biscuits and Cakes`

The importer first extracts unique source categories and maps those values to allowed Zapna taxonomy targets. Gemini may propose the mapping; the operator confirms ambiguous mappings once. Products without useful source categories may be classified individually. No confident fit becomes `Uncategorized` until resolved.

Store-specific seasonal or promotional groupings are future merchandising collections, not alternate taxonomies.

## Accepted Input

### File types

Phase 1 accepts table-oriented:

- `.xlsx`;
- `.csv`.

The file may contain:

- multiple worksheets;
- report/title rows before the table;
- different column order;
- variable but stable source header names;
- unused columns;
- ordinary packaged-goods rows.

Phase 1 does not promise to understand arbitrary PDFs, images, invoices, or reports that cannot be represented as a product table.

### Sheet detection

For XLSX, inspect candidate sheets independently and score their likelihood of containing the product table using evidence such as:

- known/likely product headers;
- non-empty column density;
- unique header-like cells;
- whether following rows resemble repeated records;
- type consistency below candidate columns.

If one sheet is clearly best, preselect it and show the operator the choice. If ambiguous, ask the operator which sheet contains products. Phase 1 interprets one source table per Import Snapshot and performs no automatic cross-sheet joins.

### Header-row detection

Inspect an initial bounded window of rows and score candidate header rows using the same evidence. Show the selected header row in a spreadsheet preview and allow the operator to choose another row.

The parser does not infer commerce meaning at this step.

## Parsing and Normalization

Parsing produces source sheets/headers/rows/cells. Mapping assigns meaning. Normalization cleans syntax after meaning is established.

Normalization must be deterministic and field-specific. Examples:

- money -> integer paise without floating-point authority;
- ordinary packaged stock `17` or `17.000` -> quantity 17;
- packaged stock `17.5` -> validation error, never silently round;
- negative packaged stock -> source value retained, online availability clamped to zero with warning;
- `N/A`, `--`, malformed money/quantity -> invalid rather than guessed.

## Mapping New Export Shapes

### Deterministic proposal

The first proposal uses deterministic evidence:

- normalized header aliases;
- known v4 header dictionary behavior;
- representative sample values;
- uniqueness/population statistics;
- numeric/text/value-shape evidence;
- contradictions between candidate meanings.

Deterministic confidence is evidence, not authority. A familiar header such as `RATE` can still mean the wrong commercial field for a particular POS.

### Gemini independent review

For a new or changed source shape, Gemini is required as a second reviewer of the proposed interpretation. Send a bounded representation, not the complete workbook unless a future requirement proves it necessary:

- selected sheet/header;
- source headers;
- representative rows;
- per-column statistics;
- deterministic proposal;
- allowed target-field schema.

Use structured output and validate semantics application-side.

Gemini may return:

- proposed target field;
- confidence;
- explanation/evidence;
- disagreement with deterministic proposal;
- uncertainty requiring operator attention.

Gemini may not write catalog/stock state from this call.

### Human confirmation

Every new Mapping Profile receives one operator confirmation before becoming trusted. The UX should summarize the mapping using source examples rather than requiring the operator to inspect every raw column.

Example:

```text
We think we understood your inventory file

ITEMCODE   -> Product identifier    100482, 100483
ITEMNAME   -> Product name          COCA COLA 750ML, PEPSI 1L
NRPRICE    -> Selling price         38.00, 72.00
BALQTY     -> Current stock         14, 32

[Confirm mapping] [Edit mapping]
```

Unknown/unused source columns can be explicitly ignored.

## Source Product Identity

The first Mapping Profile asks:

> Which column uniquely identifies a product in your software?
>
> Zapna uses this to recognize the same product the next time you upload inventory.
>
> Example: if Coca-Cola has item code `100482` every time your software exports it, choose Item Code.
>
> Recommended: Item Code.

Preferred order:

1. stable Item Code;
2. trustworthy barcode/GTIN when it is the store's stable identity;
3. another operator-selected stable field.

Item Code and barcode are retained separately when both exist.

Duplicate or missing chosen source identities are hard row-level exceptions. Gemini cannot decide which duplicate row is the real item.

## Mapping Profile Reuse and Drift

A Mapping Profile is fingerprinted to a source shape including the selected sheet/header strategy and relevant normalized headers.

A later matching snapshot reuses the profile without Gemini and without asking the operator to re-map columns.

Profile trust is invalidated or requires re-review when material shape drift occurs, for example:

- required column missing;
- mapped column renamed without safe deterministic equivalence;
- different header row/table;
- different selected sheet;
- duplicate normalized headers;
- strong type change in a commerce field;
- source identity field disappears or stops behaving as stable identity.

New irrelevant columns alone should not force full remapping.

## Global Catalog and GTIN Reuse

### GTIN validation

A source value named `barcode` is not automatically globally reusable. Validate syntax/check digit and classify whether it is eligible as a global trade-item identifier. Internal supermarket barcodes, PLUs, variable-measure labels, and other local identifiers remain store-scoped.

### Shared canonical metadata

A Verified GTIN-backed Canonical Variant may provide future stores with:

- canonical display name;
- brand;
- pack quantity/unit and label;
- Canonical Product family membership;
- Zapna category/subcategory;
- Verified canonical image;
- other safe presentation metadata explicitly accepted by the catalog model.

It never provides another store's:

- item code;
- raw source name;
- raw source category;
- selling price;
- MRP;
- stock;
- availability;
- Mapping Profile;
- import/errors/operator activity.

### Verification state

Shared canonical metadata uses:

- `Candidate` — proposed but not reusable automatically;
- `Verified` — may be reused automatically for matching trustworthy GTINs;
- `Quarantined` — conflicting evidence prevents automatic reuse.

A first operator-confirmed unknown GTIN may promote the accepted canonical metadata to Verified. Provenance is retained internally without exposing one store to another.

### Conflict handling

If a later source supplies the same GTIN but materially conflicts with Verified metadata, do not silently overwrite either side.

Example:

`Verified GTIN -> Coca-Cola 750 ml`

new source:

`same GTIN -> Surf Excel 1 kg`

Result: quarantine/conflict review. Gemini may explain the semantic conflict but cannot resolve identity autonomously.

### Products without GTIN

A Source SKU without a trustworthy GTIN remains store-local and is recognized by Source Product Identity. Gemini may still produce good display/category/pack metadata for the store. The item is not reused across supermarkets based on Item Code alone.

If trustworthy global identity is established later, the store-local variant may be linked to a Canonical Variant without changing historical source facts.

## Open Food Facts Enrichment

### Role

Open Food Facts (OFF) is a third-party enrichment source, not an authority for Zapna price, stock, identity conflicts, or regulatory truth.

OFF is useful because its product database can be downloaded and indexed locally. Phase 1 should prefer local GTIN lookup from an imported OFF dataset rather than one remote API request per product. Runtime API access can remain a fallback or development path, not a critical customer/import dependency.

### Ingestion boundary

The OFF ingestion/index must retain enough provenance to distinguish:

- OFF-provided data;
- operator-provided data;
- Gemini-derived presentation suggestions;
- Zapna Verified canonical corrections.

Do not bulk promote every OFF record into Canonical Products. OFF records become lookup candidates; Zapna creates/updates canonical metadata only through the verification rules in this spec.

### Licensing boundary

OFF database content is published under ODbL and product images under CC BY-SA. The implementation must retain source/license/attribution metadata and avoid accidentally merging third-party licensed content into a supposedly proprietary canonical dataset without a deliberate reuse policy.

Before any broader OFF bulk-data product strategy, perform a dedicated license review of how derived/adapted databases and image derivatives will be distributed.

## Product Naming and Enrichment

Preserve raw source text permanently as a Source SKU fact. Gemini may propose a cleaner customer display name from supported evidence.

Example:

`COLGATE MAXFRSH RED 150GM` -> `Colgate MaxFresh Red Gel`

A suggestion may normalize spelling, casing, known abbreviations, and pack presentation when supported. It must not invent claims, ingredients, certifications, health properties, or marketing descriptors unsupported by trusted evidence.

For the first import, show representative before/after examples and exception counts rather than forcing review of thousands of names individually.

## Product Families and Variants

### Family rule

Variants are narrowly defined as different pack size/count/quantity of substantially the same consumer product.

Variant examples:

- Coca-Cola Original 250 ml / 750 ml / 1.25 L;
- Maggi Masala 70 g / 140 g / 280 g.

Separate Product examples:

- Coca-Cola Original vs Coca-Cola Zero;
- Lays Classic Salted vs Lays Magic Masala;
- Colgate MaxFresh vs Colgate Total.

### AI grouping

Gemini may propose Source SKU -> Canonical Product family grouping. Grouping never merges source price, MRP, stock, GTIN, or item-code records.

Once a Canonical Variant -> Canonical Product relationship is confirmed, AI cannot silently move it later. It may raise a proposed correction requiring human approval.

## Categories and Other Presentation Metadata

### Category mapping

Map unique source-category values to the finite Zapna taxonomy first. Only classify individual products when source categories are unavailable or insufficient.

### Ratings and bestseller

Do not import or generate fake ratings. Bestseller/trending behavior becomes data-driven only when Zapna has real order/engagement evidence or deliberate operator merchandising.

### Veg/non-veg and regulatory attributes

Do not let Gemini guess regulatory/customer-safety attributes. Populate only from trusted source data, verified external evidence accepted by policy, or explicit operator input. Unknown means absent in the customer response.

### Seller and returns

Seller identity comes from supermarket/store configuration, not every product row. Returns policy may use store/category policy defaults where appropriate.

### Chilled badge

Category-derived presentation behavior may continue deterministically when the taxonomy semantics support it.

## Images

### Precedence

1. Verified Zapna canonical image.
2. Semantically validated Open Food Facts image for the trustworthy GTIN.
3. Operator-provided real product photo.
4. Zapna placeholder/category artwork.

Missing image never blocks Phase 1 publication.

### OFF image validation

An OFF image is a candidate, not automatic truth. Confirm that GTIN/source/product semantics do not materially conflict before assigning it to the canonical variant/product.

### Operator capture

For bakery, store-made, local, or missing-image products, the operator can capture a real image from the onboarding/import exception flow. The UX identifies exactly which item is being photographed and lets the operator retake or accept the processed result.

### AI image processing policy

Allowed:

- crop/straighten;
- isolate product from background;
- remove shelf clutter;
- correct lighting/contrast;
- improve framing/resolution;
- replace/add a neutral or category-appropriate background;
- add non-deceptive shadows/reflections around the real product.

Not allowed:

- redesign package;
- change logo/brand marks;
- change printed text;
- change flavor/size/quantity/container;
- add certifications/claims;
- fabricate a branded package when no genuine product photograph exists.

Store original and processed image provenance so the customer image can be traced to a genuine source image.

## First Import UX

The operator workflow is user-oriented, not backend-state-oriented:

1. **Upload inventory** — choose CSV/XLSX.
2. **We found your products** — show chosen sheet, header row, product-row count; allow correction.
3. **Tell us how your file works** — choose Source Product Identity with Item Code recommendation/example.
4. **Match your columns** — deterministic + Gemini-reviewed mapping with samples and confidence/attention states.
5. **Organize your products** — source category mappings, representative cleaned names, proposed product families/variants, known GTIN reuse.
6. **Review problems** — duplicates, missing IDs, malformed prices/stock, GTIN conflicts, uncertain grouping.
7. **Preview your store** — render customer-app-style product cards/PDP/category preview from the proposed projection.
8. **Import products** — apply valid changes and leave unresolved exceptions visible.

Do not expose internal labels such as `scan & stage`, `mapping run`, `provider mode`, or `apply job` as the primary employee experience.

## First Import Partial Success

A small number of bad rows does not block a good first catalog import.

Example:

- 2,831 ready;
- 7 missing source identities;
- 2 invalid prices;
- 1 duplicate.

The operator may import the 2,831 valid products while the 10 remain unpublished and reviewable.

Identity conflicts and invalid commercial values are never auto-fixed by AI.

## Recurring Inventory Snapshots

Phase 1 treats later uploads as complete inventory snapshots for the same store/outlet scope.

### Known rows

A valid row with stable Source Product Identity updates the matching Store Listing's current store-owned facts.

### New rows

- Known Verified GTIN -> reuse canonical metadata immediately.
- Unknown trustworthy GTIN -> OFF/local enrichment candidate + Gemini presentation proposal + verification flow.
- No trustworthy GTIN -> create/update store-local variant and enrich presentation only.

Existing valid rows continue updating even if some new products cannot finish enrichment.

### Missing rows

A product missing from a complete snapshot is not silently deleted. Surface the count and consequence before making those Store Listings unavailable.

### Invalid recurring rows

If a known row has malformed stock/price data, retain the last valid store state for the affected field/listing and mark it `Not updated`. Do not silently zero stock or replace price with a guessed value.

### Suspicious changes

Normal changes apply automatically. Flag anomalies such as:

- price falls by an extreme factor;
- price zero/negative;
- MRP below selling price where policy rejects it;
- impossible packaged quantity;
- unexpected mass disappearance of products;
- strong source-column type change.

Thresholds are product rules to calibrate from pilot data, not architecture seams.

## AI Failure Behavior

Gemini is mandatory to establish a new unknown Mapping Profile and to perform unknown presentation enrichment where the deterministic/global catalog paths are insufficient.

Gemini is not a daily operational dependency.

If Gemini is unavailable:

- trusted Mapping Profiles continue to parse/map;
- known Source SKUs continue to update;
- Verified GTIN-backed canonical products continue to resolve;
- valid existing catalog price/stock updates continue;
- unknown/new mapping or enrichment work remains pending/unpublished rather than blocking everything.

## Canonical Corrections and Store Overrides

Verified global presentation corrections propagate to stores that have not overridden the relevant presentation field.

Allowed store presentation overrides include:

- display name;
- category/subcategory;
- image.

A store override does not redefine GTIN or another canonical identity. Store price/stock are inherently store-owned, not overrides.

## Import Preview, Apply, and Rollback

An Import Snapshot produces a reviewable proposed diff before application, including counts for:

- created Store Listings;
- updated price/MRP;
- updated stock;
- newly unavailable listings;
- new products needing enrichment;
- row validation failures;
- quarantined GTIN conflicts.

Applying an import records enough before/after state to reverse that one applied batch without introducing event sourcing.

Rollback restores the previous affected store catalog facts and availability projection. It does not erase the audit/provenance that the bad import occurred.

## Minimal Persistent Domain Records

The vertical slice needs these domain records; exact SQL decomposition may remain implementation-driven:

- `catalog_categories`;
- `canonical_products`;
- `canonical_variants`;
- `store_listings`;
- optional store-local product/family association where no global variant exists;
- `mapping_profiles`;
- source-column decisions associated with a Mapping Profile;
- source-category mappings associated with a Mapping Profile/store;
- `imports`;
- `import_changes` sufficient for preview/audit/rollback;
- canonical metadata provenance/verification state;
- image provenance/license/source metadata where an external image is used.

Do not create a seam/table/service solely because v4 had one.

## Search and Browse

Phase 1 preserves the useful customer experience using the simplest backend implementation sufficient for pilot scale.

Search should match at least:

- customer display name;
- raw source name where appropriate;
- brand;
- barcode/GTIN;
- optionally store item code for operator/internal lookup.

Customer browse/filter behavior should support the fields the current customer app already exposes, including:

- category/subcategory;
- brand;
- in-stock state;
- price ordering;
- price-drop/discount ordering where server-authored money fields support it.

Postgres is sufficient initially; dedicated search infrastructure is deferred until measured need.

## Home and Merchandising

Preserve the customer's existing rail model, but populate only honest rails:

- department/category grids immediately;
- optional operator-configured heroes/collections;
- popularity/trending/buy-again only after real data exists.

Do not synthesize fake `Most shopped` behavior from demo fixture ratings.

## Privacy and Tenant Isolation

Store-private source data is never exposed to or inferred for another supermarket. Shared canonical reuse operates only on approved canonical metadata and trustworthy global identifiers.

A store must not be able to discover another store's participation, source filenames, prices, stock, item codes, raw names, category codes, import history, corrections, or operator activity through canonical provenance.

## Golden Workbook Requirement

Before the importer implementation is considered trustworthy, the corpus in `v5/docs/GOLDEN_WORKBOOK_CORPUS.md` must exercise clean files, table detection, mapping ambiguity, bad values, recurring snapshots, GTIN reuse/conflicts, profile drift, partial success, and a real pilot export.

The important assertion path is not `parser returned rows`; it is:

`file -> mapping -> source SKUs -> enrichment/canonicalization -> Store Listings -> customer Product+Variants response -> customer-app behavior`.

## Phase 1 Acceptance

The binding gate is `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`.

At minimum, one real supermarket export must:

- create the intended Zapna category/product/variant projection;
- preserve exact store price/MRP/stock/source identity;
- drive customer category browse, search, PDP, variant selection, sold-out state, and exact-variant cart addition;
- reuse the Mapping Profile on a second matching snapshot;
- update normal price/stock changes without re-running Gemini;
- surface missing/invalid rows safely;
- reuse a Verified GTIN-backed canonical product for another store;
- quarantine a material same-GTIN identity conflict;
- publish products without images using safe placeholders;
- accept later operator imagery;
- roll back one applied import.

## Implementation Sequence

Implement vertically in this order:

1. **Customer Product+Variants read contract** using a tiny seeded real-data-shaped backend so the existing app's variant capability is no longer lost by the one-listing adapter.
2. **Canonical taxonomy seed/read** from the existing customer-app taxonomy.
3. **CSV/XLSX table detection + deterministic parse/normalization** behind one import module.
4. **Mapping proposal + Gemini review + human Mapping Profile confirmation**.
5. **Source SKU validation and store identity recurrence**.
6. **Canonical Product/Variant + Store Listing write path**, initially with manual/fixture enrichment where necessary to prove the projection.
7. **Downloaded Open Food Facts index + GTIN candidate lookup**, with provenance and license handling.
8. **Gemini display/category/family enrichment for unknown products** and conflict quarantine.
9. **First-import review/preview/apply** wired to actual customer-product projection.
10. **Recurring snapshot update + missing/new/invalid row behavior**.
11. **Image candidate/operator capture workflow + constrained processing**.
12. **Import rollback**.
13. Run the golden workbook corpus and binding acceptance gate before Phase 2.

Each step must expose an externally testable behavior and avoid adding infrastructure that the next step does not need.
