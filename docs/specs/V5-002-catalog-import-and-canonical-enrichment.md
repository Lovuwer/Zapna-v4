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
4. **The Owner Run is the acceptance authority.** Automated tests and the Regression Corpus protect known behavior, but Phase 1 is complete only after a human supermarket operator succeeds through the real runtime and Customer app with an owner-supplied export.
5. **The customer app is the product acceptance surface.** Rows in storage, API-only success, or a dashboard-only preview are insufficient; the exact published products must drive the real customer Product/Variant/category behaviors.
6. **Global knowledge is separated from store-private commerce.** Reusable GTIN-backed product metadata may improve onboarding for future stores; prices, stock, source item codes, raw source names, mapping profiles, and import history never cross store boundaries.
7. **Partial failure must not destroy a working catalog.** Valid rows may progress while exceptions stay visible; recurring malformed rows retain previous state rather than being silently zeroed.
8. **AI work is bounded and resumable.** The Owner uploads the full export once, while provider-facing semantic work is split into bounded durable units with structured output, safe retry, and persisted progress.
9. **Images are enrichment, not publication authority.** A missing packshot uses a safe placeholder and can be improved later.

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

The operator uploads the complete source file once. Zapna owns internal paging/batching; the operator is never asked to split a supermarket export into AI-sized files.

A source file may contain useful catalog evidence without a trustworthy stock field. Zapna may parse, map, and enrich those products, but it must not make them sellable until a trusted inventory source provides stock. Missing stock is never replaced with a fabricated quantity such as `100`.

If a source file already contains cleaned names, categories, or subcategories, those values are source evidence rather than proof of canonical truth. They may reduce unnecessary enrichment when they map safely to the Zapna taxonomy, but source commerce fields still pass the same deterministic validation and authority rules.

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

Use provider-enforced structured output where supported and always validate the response semantically application-side.

Before the first provider request for a new or materially changed Mapping Profile, the Operator UI must explain that Zapna uses AI to understand new inventory formats and that a bounded sample of column names and representative product data may be sent to the configured AI provider. The default mapping payload does not contain the whole workbook. Any future workflow that sends broader source data requires a separately justified and disclosed product decision.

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

For the first import, show representative before/after examples and exception counts rather than forcing review of thousands of names individually. Ordinary high-confidence cleanup can be accepted in bulk only when the proposed name preserves product-defining meaning. A change to brand, flavor, formulation, size, quantity, or another defining fact requires stronger evidence or `Needs attention`.

### Bounded durable enrichment

Unknown products that still require Gemini presentation enrichment are processed in bounded batches. A batch-size target around 100 products is appropriate for ordinary evidence, but it is not a fixed public contract: Zapna may shrink a batch to stay within provider/token limits.

- The normal first-import worker may run a small bounded number of batches concurrently, initially about 2-3, rather than serializing thousands of products or flooding the provider.
- Progress is measured from products whose enrichment result is durably recorded, not from elapsed time or animated client state.
- The UI may show both product counts and batch counts, but batch boundaries are transport boundaries only.
- A completed batch remains complete across browser refresh, navigation away, and API process restart.
- A provider response must cover the exact expected batch and pass structured semantic validation. A malformed, partial, duplicated, or mismatched response rejects that batch atomically; Zapna does not save 83 answers and guess the missing 17.
- Retrying a failed batch is idempotent and does not duplicate already accepted work. Completed batches are not rerun merely because a later batch fails.
- Known Verified GTIN metadata and still-valid previously accepted enrichment are reused before Gemini is called. Recurring snapshots must not resend the entire known catalog just because price or stock changed.

The Owner does not choose batch size or manually advance batches. Zapna owns continuation and resume.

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

Enrichment batch boundaries are not Product-family boundaries. After individual product evidence has been enriched, Zapna reconciles family membership against Verified canonical relationships and the wider Import Snapshot so products processed in different provider batches can still join the same Product family safely.

Once a Canonical Variant -> Canonical Product relationship is confirmed, AI cannot silently move it later. It may raise a proposed correction requiring human approval.

## Categories and Other Presentation Metadata

### Category mapping

Map unique source-category values to the finite Zapna taxonomy first. Only classify individual products when source categories are unavailable or insufficient.

Gemini may select only from Zapna's finite category/subcategory taxonomy; it cannot invent new taxonomy nodes. Prefer the most specific supported category/subcategory. A generic `General` node is a fallback only when that node genuinely belongs to the chosen taxonomy branch and evidence cannot safely support a more specific fit; it must not become the default classification for the catalog. When no safe fit exists, use `Uncategorized`/`Needs attention` rather than inventing certainty.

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

1. **Upload inventory** - choose the complete CSV/XLSX once.
2. **We found your products** - show chosen sheet, header row, product-row count; allow correction.
3. **Tell us how your file works** - choose Source Product Identity with Item Code recommendation/example.
4. **Match your columns** - deterministic + Gemini-reviewed mapping with samples and confidence/attention states.
5. **Prepare customer presentation** - reuse known catalog knowledge and run bounded enrichment with real persisted progress.
6. **Review summary** - default to counts and representative examples, not thousands of rows.
7. **Resolve exceptions** - separate `Needs attention` work from safe products and invalid/excluded source rows.
8. **Preview your store** - render the actual proposed customer projection using the same server-authored product data/components as the live customer experience.
9. **Publish ready products** - explicitly publish the safe subset while unresolved exceptions remain available for later work.

Long-running enrichment is server-owned. The Operator may refresh, navigate away, or close the browser and later return to the persisted import state. The UI reports honest stage progress such as rows read, products validated, known catalog items reused, and `n / total` enrichment candidates durably processed. It must not present a fake time-based progress animation as evidence of work.

The review workspace separates at least:

- **Ready** - safe products that do not require item-by-item review;
- **Needs attention** - unresolved name/category/family/conflict decisions, with filters by reason where useful;
- **Excluded** - invalid/unpublishable source rows that require corrected source evidence.

The default view is a summary with counts and representative samples. A supermarket operator can search/browse Ready items if desired, but is not expected to approve thousands individually. `Needs attention` is a persistent queue that can be returned to after the Ready subset is published.

Calls to action state the consequence, for example `Preview customer catalog` and `Publish 6,184 products`, rather than a vague `Continue`.

Do not expose internal labels such as `scan & stage`, `mapping run`, `provider mode`, or `apply job` as the primary employee experience.

## First Import Partial Success

A small number of bad rows does not block a good first catalog import.

Example:

- 2,831 ready;
- 7 missing source identities;
- 2 invalid prices;
- 1 duplicate.

The operator may preview and publish the 2,831 valid products while the 10 remain unpublished and reviewable. Resolving one of those 10 later publishes only the affected safe change; the operator does not need to rerun or republish the entire accepted catalog.

Identity conflicts and invalid commercial values are never auto-fixed by AI.

## Recurring Inventory Snapshots

Phase 1 treats later uploads as complete inventory snapshots for the same store/outlet scope.

### Known rows

A valid row with stable Source Product Identity updates the matching Store Listing's current store-owned facts. A recurring snapshot reuses the trusted Mapping Profile, Verified canonical metadata, accepted store presentation decisions, and still-valid prior enrichment. Price/stock changes alone do not cause the product to be sent to Gemini again.

### New rows

- Known Verified GTIN -> reuse canonical metadata immediately.
- Unknown trustworthy GTIN -> OFF/local enrichment candidate + Gemini presentation proposal + verification flow.
- No trustworthy GTIN -> create/update store-local variant and enrich presentation only.

Existing valid rows continue updating even if some new products cannot finish enrichment. Only genuinely new or materially changed presentation evidence enters the Gemini enrichment queue.

### Missing rows

A product missing from a complete snapshot is not silently deleted. Surface the count and consequence before making those Store Listings unavailable.

### Invalid recurring rows

If a known row has malformed stock/price data, retain the last valid store state for the affected field/listing and mark it `Not updated`. Do not silently zero stock or replace price with a guessed value.

A malformed-present row and a genuinely absent row are distinct outcomes: malformed source evidence preserves the last valid affected state, while confirmed absence from a complete snapshot may make the listing unavailable after review.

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
- unknown/new mapping or enrichment work remains pending/unpublished rather than blocking everything;
- already completed enrichment batches and the store's existing customer catalog remain intact.

A provider failure or invalid response is recorded against the affected enrichment batch with a safe retry path. The Owner is not sent back to upload/mapping merely because one later AI batch failed.

## Canonical Corrections and Store Overrides

Verified global presentation corrections propagate to stores that have not overridden the relevant presentation field.

Allowed store presentation overrides include:

- display name;
- category/subcategory;
- image.

A store override does not redefine GTIN or another canonical identity. Store price/stock are inherently store-owned, not overrides.

## Import Preview, Apply, and Rollback

Preview is read-only: viewing the proposed customer catalog never changes live customer state. Publication is a separate explicit mutation for the Ready subset.

An Import Snapshot produces a reviewable proposed diff before application, including counts for:

- created Store Listings;
- updated price/MRP;
- updated stock;
- newly unavailable listings;
- new products needing enrichment;
- row validation failures;
- quarantined GTIN conflicts.

Applying an import records enough before/after state to reverse that one applied batch without introducing event sourcing. Human-confirmed presentation corrections have higher authority than later AI proposals; changed source evidence may raise a new proposal, but Gemini cannot silently overwrite an accepted Operator correction.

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

## Regression Corpus Requirement

The supporting Regression Corpus in `v5/docs/PHASE1_REGRESSION_CORPUS.md` exercises clean files, table detection, mapping ambiguity, bad values, bounded AI behavior, recurring snapshots, GTIN reuse/conflicts, profile drift, partial success, and representative real-export shapes.

The important assertion path is not `parser returned rows`; it is:

`file -> mapping -> source SKUs -> enrichment/canonicalization -> Store Listings -> customer Product+Variants response -> customer-app behavior`.

Passing the Regression Corpus never proves Phase 1 complete. It protects known behavior so that bugs discovered by a real Owner Run do not recur.

## Phase 1 Acceptance

The binding gate is `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`. Its primary acceptance authority is the **Owner Run**: a human operator uses an owner-supplied supermarket export through the real Operator UI, API/Postgres runtime, configured real Gemini provider, publication path, and Customer app without mocked provider success, fixture-only browser routes, demo-catalog fallback, manual database edits, or acceptance-only shortcuts.

At minimum, one real supermarket export must:

- create the intended Zapna category/product/variant projection;
- preserve exact store price/MRP/stock/source identity;
- drive customer category browse, search, PDP, variant selection, sold-out state, and exact-variant cart addition;
- reuse the Mapping Profile on a second matching snapshot;
- update normal price/stock changes without re-running Gemini for known unchanged product presentation;
- surface missing/invalid rows safely;
- reuse a Verified GTIN-backed canonical product for another store;
- quarantine a material same-GTIN identity conflict;
- publish products without images using safe placeholders;
- accept later operator imagery;
- show durable enrichment progress and resume after browser refresh/API restart;
- let Ready products publish while Needs-attention/Excluded products remain out of live customer state;
- roll back one applied import.

The Owner Run records concise evidence: source file identity without committing private data, detected/valid row counts, Mapping Profile confirmation, enrichment candidate/completion/retry counts, Ready/Needs attention/Excluded counts, published count, restart/resume result, and sampled beginning/middle/end source identities whose price/stock/customer projection were verified. A successful Regression Corpus or mocked browser run cannot substitute for this evidence.

## Implementation Sequence

Implement vertically in this order:

1. **Customer Product+Variants read contract** using a tiny seeded real-data-shaped backend so the existing app's variant capability is no longer lost by the one-listing adapter.
2. **Canonical taxonomy seed/read** from the existing customer-app taxonomy.
3. **CSV/XLSX table detection + deterministic parse/normalization** behind one import module.
4. **Mapping proposal + Gemini review + human Mapping Profile confirmation**.
5. **Source SKU validation and store identity recurrence**.
6. **Canonical Product/Variant + Store Listing write path**, initially with manual/fixture enrichment where necessary to prove the projection.
7. **Downloaded Open Food Facts index + GTIN candidate lookup**, with provenance and license handling.
8. **Gemini display/category/family enrichment for unknown products** with structured bounded durable batching, retry/resume, and conflict quarantine.
9. **Exception-oriented first-import review/preview/publish** wired to the actual customer-product projection with Ready/Needs attention/Excluded separation.
10. **Recurring snapshot update + missing/new/invalid row behavior**, including reuse that avoids unnecessary Gemini calls.
11. **Image candidate/operator capture workflow + constrained processing**.
12. **Import rollback**.
13. Run the Regression Corpus as supporting evidence and complete a passing real Owner Run before Phase 2 implementation begins.

Each step must expose an externally testable behavior and avoid adding infrastructure that the next step does not need.
