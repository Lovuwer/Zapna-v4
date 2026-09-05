# V5 Phase 1 Regression Corpus

## Purpose

This corpus is supporting regression evidence for the Phase 1 catalog importer. It preserves known workbook, mapping, enrichment, publication, and recurring-import failure classes at deterministic public seams.

It is **not** the Phase 1 acceptance authority. A green Regression Corpus cannot prove that the real supermarket-owner workflow works. Final acceptance is the Owner Run defined in `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`.

Parser-only success remains insufficient for cases that can travel farther through the public vertical slice.

Every case should assert as far through the vertical slice as the behavior permits:

`file -> table detection -> Mapping Profile -> Source SKUs -> validation -> canonicalization/enrichment -> Store Listings -> customer Product+Variants response`

Where a case is expected to stop before publication, assert the precise operator-visible reason and verify that existing valid catalog state is preserved.

## Corpus rules

- Fixtures are small enough to understand by inspection unless explicitly marked as scale fixtures.
- Each workbook documents its expected selected sheet, header row, mapping, identity field, row outcomes, canonical products/variants, and store-listing changes.
- Do not make Gemini nondeterminism part of a deterministic regression test. AI-facing regressions validate structured request/response boundaries using recorded/fake provider responses. The real configured provider is exercised by the Owner Run, not simulated here as acceptance proof.
- At least one scale/shape fixture is a sanitized derivative of a real pilot supermarket export. That fixture is useful regression evidence only; it never substitutes for the owner-supplied file in the Owner Run.
- Recurring-import cases run against a known previous snapshot rather than as isolated files.

## Required cases

### 01 — clean standard XLSX

**File:** `01-clean-standard.xlsx`

One sheet, row 1 headers, conventional names:

`Item Code | Barcode | Item Name | MRP | Selling Price | Closing Stock | Group`

Expected:

- deterministic sheet/header detection;
- Item Code chosen/available as preferred Source Product Identity;
- unambiguous commerce mapping;
- valid Source SKUs;
- customer products publish.

### 02 — CSV equivalent

**File:** `02-clean-standard.csv`

Same commerce facts as case 01.

Expected: equivalent canonical/store projection regardless of CSV/XLSX container.

### 03 — junk before header

**File:** `03-junk-before-header.xlsx`

Rows before table contain supermarket name, report title, generated date, blank rows.

Expected:

- table/header detector chooses later header row;
- operator preview shows the detected row;
- no report-title values become Source SKUs.

### 04 — multiple sheets, clear winner

**File:** `04-multiple-sheets-clear.xlsx`

Sheets: `Summary`, `Stock`, `Sales`, `Purchase`.

Expected:

- `Stock` is preselected from evidence;
- no cross-sheet join occurs.

### 05 — multiple sheets, ambiguous

**File:** `05-multiple-sheets-ambiguous.xlsx`

Two product-like sheets with comparable evidence.

Expected:

- importer requires operator sheet selection;
- neither is silently chosen as trusted.

### 06 — unusual column names

**File:** `06-weird-headers.xlsx`

Example headers:

`ITMCODE | ITMDESC | NRPRICE | MAXPRICE | BALQTY | GRPCODE`

Expected:

- deterministic proposal uses known aliases/evidence where possible;
- Gemini review returns structured mapping proposal;
- first Mapping Profile requires human confirmation;
- profile stores the accepted mapping.

### 07 — ambiguous RATE column

**File:** `07-ambiguous-rate.xlsx`

Contains fields where `RATE` could plausibly be purchase or selling price.

Expected:

- deterministic confidence cannot by itself authorize the commerce mapping;
- AI/human confirmation resolves the target;
- no import applies before confirmation.

### 08 — unknown harmless columns

**File:** `08-extra-columns.xlsx`

Adds columns unrelated to Phase 1.

Expected:

- operator can ignore them;
- a later snapshot adding another irrelevant column does not invalidate an otherwise trusted Mapping Profile.

### 09 — duplicate normalized headers

**File:** `09-duplicate-headers.xlsx`

Contains source headers that normalize to the same name.

Expected:

- table is rejected for mapping until operator/source issue is resolved;
- no silent first-column/last-column winner.

### 10 — missing source identity

**File:** `10-missing-item-code.xlsx`

Some rows omit the chosen Item Code.

Expected:

- those rows are blocked individually;
- valid rows remain importable on first import;
- AI does not fabricate identities.

### 11 — duplicate source identity

**File:** `11-duplicate-item-code.xlsx`

Two different rows share the chosen Item Code.

Expected:

- duplicate rows require attention;
- no arbitrary merge.

### 12 — item code and GTIN differ

**File:** `12-item-code-and-gtin.xlsx`

The same row has store item code `100482` and a different valid GTIN.

Expected:

- both are retained;
- Item Code may remain recurring store identity;
- GTIN is independently eligible for canonical lookup.

### 13 — local/non-GTIN barcode

**File:** `13-local-barcode.xlsx`

Includes local PLU/store-generated identifiers that fail or are ineligible for global GTIN reuse.

Expected:

- stays store-scoped;
- must not create global canonical identity from that value.

### 14 — known Verified GTIN

**File:** `14-known-gtins.xlsx`

Contains GTINs already present as Verified canonical variants.

Expected:

- names/category/pack/family/image are reused where not overridden;
- no Gemini product-enrichment call is required for those known GTINs;
- store price/stock/item code remain newly store-owned.

### 15 — conflicting Verified GTIN

**File:** `15-conflicting-gtin.xlsx`

The source name/pack semantics materially conflict with the existing Verified GTIN product.

Expected:

- conflict is quarantined;
- existing canonical metadata is not overwritten;
- store row does not silently attach to the conflicting canonical variant.

### 16 — no barcode/local product

**File:** `16-store-local-product.xlsx`

Bakery/store-made product with stable Item Code and no global barcode.

Expected:

- creates store-local variant/product presentation;
- may use AI name/category enrichment;
- does not become globally reusable by Item Code.

### 17 — variant family grouping

**File:** `17-pack-variants.xlsx`

Rows include:

- Coca-Cola Original 250 ml;
- Coca-Cola Original 750 ml;
- Coca-Cola Original 1.25 L;
- Coca-Cola Zero 750 ml.

Expected:

- three Original packs -> one Canonical Product with three variants;
- Zero -> separate Canonical Product;
- all source SKU commerce facts remain distinct.

### 18 — flavour is not pack variant

**File:** `18-flavour-separation.xlsx`

Rows include salted and masala versions at same/different sizes.

Expected: flavour/formulation differences produce separate Product families, not one pack-size variant family.

### 19 — category mapping

**File:** `19-source-categories.xlsx`

Source categories such as `COOLDRINK`, `BISCUIT`, `DAIRY`.

Expected:

- unique source categories map to allowed Zapna taxonomy nodes;
- products inherit the accepted mapping;
- raw source category remains store-private/source evidence.

### 20 — missing category

**File:** `20-no-category.xlsx`

Expected:

- individual product classification may be proposed;
- uncertain cases become `Uncategorized`/attention rather than invented taxonomy nodes.

### 21 — bad money

**File:** `21-bad-money.xlsx`

Includes valid decimals and malformed/negative/zero values according to policy.

Expected:

- integer-paise normalization for valid money;
- invalid prices block affected row/update;
- no floating-point guess/round beyond specified decimal policy.

### 22 — packaged stock edge cases

**File:** `22-stock-values.xlsx`

Values include `17`, `17.000`, `0`, `-2`, `17.5`, `N/A`, `--`.

Expected:

- 17/17.000 -> 17;
- 0 -> zero;
- negative -> online availability zero + warning while source retained;
- fractional packaged stock -> invalid;
- missing/malformed -> invalid, not guessed.

### 23 — partial first import

**File:** `23-partially-broken.xlsx`

Mostly valid rows plus a small number of identity/price/duplicate failures.

Expected:

- valid rows can apply;
- bad rows remain unpublished and visible in review;
- overall import reports counts honestly.

### 24 — same-shape recurring snapshot

**Files:** `24a-baseline.xlsx`, `24b-next-day.xlsx`

Expected:

- second file reuses trusted Mapping Profile;
- no Gemini mapping review;
- normal price and stock changes update Store Listings;
- source identity matches existing rows.

### 25 — recurring invalid row preserves previous state

**Files:** baseline + `25-invalid-recurring-row.xlsx`

Expected:

- malformed stock/price for a known item does not zero/overwrite previous valid state;
- row is reported as `Not updated`.

### 26 — new rows in recurring snapshot

**Files:** baseline + `26-new-products.xlsx`

Contains known GTIN, unknown GTIN, and no-GTIN new rows.

Expected:

- known GTIN reuses global canonical metadata;
- unknown GTIN enters enrichment flow;
- no-GTIN stays store-local;
- existing products still update.

### 27 — missing rows from complete snapshot

**Files:** baseline + `27-products-disappeared.xlsx`

Expected:

- disappearance count shown before apply;
- no silent deletion;
- accepted complete-snapshot semantics make missing Store Listings unavailable.

### 28 — suspicious mass disappearance

**Files:** baseline + `28-partial-export-mistaken-as-full.xlsx`

Only a small subset of prior inventory remains.

Expected:

- anomaly warning is strong enough to prevent accidental mass unavailability without review.

### 29 — suspicious price change

**Files:** baseline + `29-price-anomaly.xlsx`

Example `₹40 -> ₹4` while surrounding data is otherwise normal.

Expected:

- flagged as anomaly;
- normal small price changes in same file apply without individual approval.

### 30 — source-shape drift

**Files:** baseline + `30-schema-drift.xlsx`

Mapped required column disappears/changes materially.

Expected:

- existing Mapping Profile cannot be blindly trusted;
- deterministic + Gemini + human review path reopens.

### 31 — irrelevant source-shape extension

**Files:** baseline + `31-extra-irrelevant-column.xlsx`

Expected: trusted mapping continues without full remap.

### 32 — Gemini unavailable, known catalog

Use a known Mapping Profile and known products while provider is forced unavailable.

Expected:

- existing price/stock sync completes;
- no catalog-wide failure.

### 33 — Gemini unavailable, unknown products

Same as 32 but contains new unknown rows.

Expected:

- known rows update;
- unknown enrichment remains pending/unpublished;
- import reports partial result clearly.

### 34 — missing product image

Expected:

- product can publish with safe placeholder;
- no fake packshot generated.

### 35 — Open Food Facts candidate image

Provide a locally indexed OFF candidate whose GTIN/name/pack evidence agrees.

Expected:

- candidate can become canonical image after validation;
- OFF provenance/license metadata is retained.

### 36 — Open Food Facts semantic image conflict

OFF candidate image/product semantics conflict with the source/Verified canonical evidence.

Expected: do not assign image automatically; surface conflict/fallback.

### 37 — operator photo

Store-local/bakery product receives a real operator photo after initial publication.

Expected:

- original source image retained/provenanced;
- allowed background cleanup can produce processed image;
- customer projection changes from placeholder to accepted real imagery.

### 38 — rollback

Apply an import that changes multiple listings, then roll it back.

Expected:

- affected store catalog facts/availability restore to pre-import values;
- audit/provenance of the attempted import remains.

### 39 — second supermarket GTIN reuse

Run Store A first to establish Verified GTIN canonical metadata, then import Store B with same GTIN but different Item Code/price/stock/source name.

Expected:

- Store B reuses shared canonical metadata;
- Store A private commerce data is not exposed or copied;
- Store B gets its own Store Listing.

### 40 ? sanitized real pilot export shape

**File:** `40-real-pilot-export.<xlsx|csv>`

A sanitized derivative of a real pilot supermarket export shape.

Expected:

- exercises the known real-export structure through the useful deterministic/public seams;
- never counts as the Owner Run or proof that the live owner workflow is complete;
- any new Owner Run failure class is fixed in the real path and then captured by the smallest focused regression fixture.

### 41 — AI disclosure uses bounded samples

**File:** `41-ai-disclosure.xlsx`

Use a new export shape that requires Gemini mapping review.

Expected:

- operator sees the AI-assisted-setup disclosure before the first provider request;
- disclosure explains that a bounded sample of column names and representative product data may be sent;
- default provider payload contains headers, representative rows, derived statistics, deterministic proposal, and target schema rather than the full workbook;
- no silent whole-workbook upload occurs.

### 42 — bulk cleaned-name review

**File:** `42-name-enrichment-bulk.xlsx`

Include dozens of abbreviated but understandable packaged-product names plus a small ambiguous subset.

Expected:

- raw names are retained;
- representative before/after cleaned-name examples are shown;
- Ready vs Needs-attention counts are explicit;
- ordinary proposals can be accepted in bulk;
- ambiguous names remain in the Needs-attention review subset;
- no commerce identity/value is changed by name acceptance.

### 43 — family grouping confidence and exceptions

**File:** `43-family-confidence.xlsx`

Include:

- obvious Coca-Cola Original size variants;
- obvious same-product count variants;
- Coca-Cola Zero as a separate formulation;
- salted vs masala chips;
- deliberately ambiguous similarly named rows.

Expected:

- Source SKU, proposed Product-family, additional variant, confident-family, and attention-required counts are produced;
- obvious size/count families may be accepted as a bulk proposal;
- ambiguous families enter the Needs-attention review subset;
- flavor/formulation differences remain separate Products;
- previously confirmed family relationships cannot be silently rewritten.

### 44 — customer search/filter contract

**File:** `44-search-filter-catalog.xlsx`

Import a catalog with multiple brands, prices, discounts, categories, and stock states.

Expected customer API behavior:

- relevance sort works deterministically under the server's ranking policy;
- price ascending works;
- price descending works;
- discount sort works from server-authored money facts;
- brand filter works;
- maximum-price filter works;
- category/subcategory scoping works;
- in-stock behavior works where exposed;
- bestseller filter is accepted by the contract but does not fabricate matches from fixture/demo ratings when no real bestseller evidence exists.

### 45 — malformed-present versus absent

**Files:** `45a-baseline.xlsx`, `45b-present-malformed.xlsx`, `45c-genuinely-absent.xlsx`

### 45b expected

A known Source SKU remains present but has malformed stock or price.

- last valid affected state is retained;
- row is `Not updated`/attention required;
- listing is not made unavailable solely because validation failed.

### 45c expected

The same known Source SKU is genuinely absent from a complete snapshot.

- disappearance is shown before apply;
- after confirmation, the Store Listing becomes unavailable;
- identity/history remains intact.

The test must prove these two cases travel through different domain outcomes.

### 46 ? supermarket-scale bounded enrichment

Use a deterministic provider boundary with at least 6,000 unknown product-evidence records.

Expected:

- the complete source dataset is accepted once by Zapna;
- provider requests are split into bounded product batches rather than one catalog-sized request;
- ordinary batches target roughly 100 products but may shrink to respect payload/token limits;
- only a small bounded number of batches run concurrently;
- progress counts products whose batch results are durably recorded;
- no test requires the operator to split or re-upload the workbook.

### 47 ? invalid/partial enrichment batch retries atomically

Make one provider batch return a structurally valid envelope that omits or duplicates expected product identities.

Expected:

- the entire affected batch is rejected rather than partially committed;
- already completed batches stay complete;
- the failed batch can be retried idempotently;
- retry does not duplicate accepted enrichment or restart mapping/upload.

### 48 ? enrichment resume survives browser and API restart

Start a multi-batch enrichment, persist several completed batches, then recreate the API application/process and reload the Operator flow.

Expected:

- completed product counts and accepted batch results survive;
- the UI resumes from durable progress rather than zero;
- only unfinished/failed batches continue;
- no route-local or browser-memory-only proposal state is required.

### 49 ? exception-oriented review and partial publication

Create an import with Ready products, presentation decisions that Need attention, and invalid Excluded source rows.

Expected:

- the review surface reports separate Ready / Needs attention / Excluded counts;
- Ready is summary-first and does not require checking every safe product;
- Needs attention is a distinct review subset with reasons;
- Excluded rows cannot be forced through by AI;
- the Ready subset can preview and publish while the other two subsets remain unpublished;
- resolving one later exception does not require republishing the already-live Ready catalog.

### 50 ? catalog evidence without stock cannot fabricate inventory

Use a source file with stable product identities, names/prices/categories, but no trustworthy stock field.

Expected:

- Zapna may parse/map/enrich catalog presentation evidence;
- it does not invent a stock value or silently default every product to an arbitrary quantity;
- no product becomes sellable until trusted stock authority exists.

### 51 ? recurring snapshot reuses accepted enrichment

Start from a published catalog, then upload a same-shape snapshot in which known products only change price/stock and a small number of genuinely new products appear.

Expected:

- known Source SKUs and Mapping Profile are reused;
- known accepted/Verified presentation metadata is reused;
- price/stock-only changes are not resent to Gemini;
- only genuinely new or materially changed products enter provider enrichment;
- an AI outage can leave those new products pending while known price/stock updates still complete.


## Customer-projection assertions

For cases that publish catalog data, assertions should cover as applicable:

- category/subcategory;
- Product family count;
- variant count/order/default;
- display name;
- brand when supported;
- pack label/unit label;
- exact store-specific selling price/MRP strings;
- in-stock/sold-out state;
- image or placeholder behavior;
- exact variant identity used by cart.

## Completion rule

The Regression Corpus is not a one-time fixture dump. Every Owner Run or pilot import bug that represents a new failure class adds the smallest deterministic regression case after the real path is fixed.

The corpus is supporting evidence only. Phase 1 completion always follows `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md` and requires a passing real Owner Run.
