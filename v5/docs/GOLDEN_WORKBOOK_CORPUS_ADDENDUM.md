# V5 golden workbook corpus addendum

This document adds required scenarios to `v5/docs/GOLDEN_WORKBOOK_CORPUS.md`. The original 40 cases and the cases below form one acceptance corpus.

## 41 — AI disclosure uses bounded samples

**File:** `41-ai-disclosure.xlsx`

Use a new export shape that requires Gemini mapping review.

Expected:

- operator sees the AI-assisted-setup disclosure before the first provider request;
- disclosure explains that a bounded sample of column names and representative product data may be sent;
- default provider payload contains headers, representative rows, derived statistics, deterministic proposal, and target schema rather than the full workbook;
- no silent whole-workbook upload occurs.

## 42 — bulk cleaned-name review

**File:** `42-name-enrichment-bulk.xlsx`

Include dozens of abbreviated but understandable packaged-product names plus a small ambiguous subset.

Expected:

- raw names are retained;
- representative before/after cleaned-name examples are shown;
- ready vs attention-required counts are explicit;
- ordinary proposals can be accepted in bulk;
- ambiguous names remain individually reviewable;
- no commerce identity/value is changed by name acceptance.

## 43 — family grouping confidence and exceptions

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
- ambiguous families require review;
- flavor/formulation differences remain separate Products;
- previously confirmed family relationships cannot be silently rewritten.

## 44 — customer search/filter contract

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

## 45 — malformed-present versus absent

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

## Completion rule

The importer corpus is incomplete if cases 01–40 pass but any applicable case 41–45 fails.
