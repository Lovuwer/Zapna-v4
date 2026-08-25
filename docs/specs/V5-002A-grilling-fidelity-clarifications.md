# V5-002A — Grilling fidelity clarifications

This document is a **normative amendment** to `docs/specs/V5-002-catalog-import-and-canonical-enrichment.md`. V5-002 and V5-002A together form the authoritative Phase 1 catalog/import behavior. Where this amendment is more specific, it wins.

It captures decisions from the design grilling that were only implied or under-specified in V5-002.

## 1. AI sample-data disclosure is required

When Zapna needs Gemini to understand a new or changed export shape, the operator must be told before the first AI-assisted analysis that a bounded sample of inventory data may be sent to the configured AI provider.

The disclosure must be understandable to a supermarket operator, for example:

> **AI-assisted setup**
>
> Zapna uses AI to help understand new inventory formats. A small sample of column names and representative product data may be securely sent to our AI provider for analysis. Your complete inventory file is not sent unless explicitly required and disclosed.

The default AI payload remains bounded to:

- selected sheet/header metadata;
- source column names;
- representative sample rows;
- derived per-column statistics;
- deterministic mapping proposal;
- allowed target schema.

Do not silently send the entire workbook merely because the provider supports file upload. If a future workflow genuinely requires more source data, the broader transfer must be separately justified and disclosed.

The disclosure is a product requirement, not optional legal/footer copy.

## 2. Cleaned customer names use bulk acceptance with exception review

Gemini may propose customer-facing display names from trusted source evidence while the raw source name is retained permanently.

The operator must **not** be forced to approve thousands of ordinary cleaned names one-by-one.

For the first import, show:

- representative before/after examples;
- how many names are accepted by the normal proposal path;
- how many names are uncertain or conflicting;
- direct review for the uncertain/conflicting subset.

Example:

```text
Product names

2,744 look ready
17 need attention

Examples
COCACOLA PET 750ML    -> Coca-Cola 750 ml
MAGGI MASALA 70G      -> Maggi Masala Noodles 70 g
COLGATE MAXFRSH 150GM -> Colgate MaxFresh 150 g

[Looks good] [Review 17]
```

Confirming the representative review authorizes the non-exception name proposals for that import. Identity, price, MRP, stock, GTIN, and regulatory facts remain outside this bulk AI authority.

## 3. Product-family grouping is confidence-driven and exception-oriented

Gemini may propose Source SKU -> Product-family grouping only under the narrow Phase 1 variant rule: different pack size/count/quantity of substantially the same consumer product may be variants; flavor, formulation, or materially different consumer products remain separate Products.

Initial family organization must be presented as a bulk proposal with explicit exception handling rather than a required manual review of every family.

The operator experience must expose at least:

- Source SKU count;
- proposed Product-family count;
- additional pack-variant count;
- confidently organized family count;
- ambiguous/conflicting family count requiring attention;
- representative examples of grouped families.

Example:

```text
We organized 2,841 sellable items

2,237 customer products
604 additional pack sizes

2,191 product families look ready
46 need attention

Coca-Cola Original
250 ml · 750 ml · 1.25 L

Maggi Masala Noodles
70 g · 140 g · 280 g
```

Only the ambiguous/conflicting subset requires item-level review. A confirmed Canonical Variant -> Canonical Product relationship remains stable and cannot later be silently moved by AI.

## 4. Preserve the complete current customer search/filter contract

Phase 1 must preserve the existing customer-app search/sort/filter capabilities where real data exists.

Search should support at least:

- customer display name;
- raw source name where appropriate;
- brand;
- barcode/GTIN.

The customer API must support the existing sort/filter vocabulary:

- relevance sort;
- price ascending;
- price descending;
- discount sort;
- brand filter;
- maximum-price filter;
- bestseller filter when genuine bestseller evidence exists;
- category/subcategory scoping;
- in-stock behavior where exposed by the product surface.

`bestseller` remains a real-data-only capability. The filter contract stays available, but no product may satisfy it from fake ratings or demo fixture counts. Until Zapna has legitimate bestseller evidence, it may correctly return no bestseller matches.

Money-derived sorting/filtering is server-authored; the customer device does not invent price, discount, or threshold arithmetic.

Postgres remains sufficient for Phase 1 unless measured pilot behavior proves otherwise.

## 5. Malformed recurring rows and genuinely missing rows are different states

The recurring complete-snapshot rules must distinguish these cases explicitly:

### Present row, malformed value

If a known Source SKU is present in the new snapshot but a mapped commerce value is malformed or invalid:

- keep the last valid affected store state;
- mark the row/listing as `Not updated` or attention required;
- do not silently zero, guess, or make it unavailable solely because parsing failed;
- allow unrelated valid rows to continue updating.

### Row absent from a confirmed complete snapshot

If a previously known Source SKU is genuinely absent from a snapshot the operator has confirmed is complete:

- show disappearance counts/consequences before apply;
- protect against suspicious mass disappearance;
- after confirmation, make the missing Store Listing unavailable according to snapshot policy;
- do not delete canonical or historical identity.

A missing row is therefore **not** treated as the same thing as a malformed row.

## Binding verification

These clarifications are complete only when the corresponding gates in `v5/docs/PHASE1_CATALOG_ACCEPTANCE_ADDENDUM.md` and fixtures/scenarios in `v5/docs/GOLDEN_WORKBOOK_CORPUS_ADDENDUM.md` pass alongside the original Phase 1 acceptance contract and golden corpus.
