# Phase 1 catalog acceptance addendum

This document is a **binding addendum** to `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`. Phase 1 is not complete until the original gates and every applicable gate below pass together.

The addendum enforces the grilling decisions clarified in `docs/specs/V5-002A-grilling-fidelity-clarifications.md`.

## Gate U — AI sample-data disclosure

Trigger first-time AI-assisted mapping for a new or materially changed export shape.

Pass only if:

- before the first provider request, the operator is told that Zapna uses AI to understand the inventory format;
- the operator is told that a bounded sample of column names and representative product data may be sent to the AI provider;
- the disclosure does not falsely imply that the complete workbook is routinely sent;
- the actual default provider request contains only the bounded mapping payload defined by V5-002/V5-002A;
- expanding beyond that bounded payload requires a separately justified and disclosed workflow;
- the disclosure is visible in the setup flow and is not hidden only in generic legal copy.

## Gate V — bulk cleaned-name review

Use a first import with enough ugly/abbreviated source names to exercise name cleanup at scale.

Pass only if:

- raw source names remain preserved;
- customer-facing cleaned names are shown through representative before/after examples;
- the UI reports how many name proposals are ready and how many require attention;
- the operator can accept the non-exception proposals in bulk rather than approving every product individually;
- uncertain/conflicting names remain individually reviewable;
- bulk acceptance cannot alter item code, GTIN, price, MRP, stock, or regulatory attributes.

## Gate W — confidence-based product-family organization

Use a source set containing obvious pack-size families and intentionally ambiguous grouping cases.

Pass only if:

- the UI reports Source SKU count, proposed Product-family count, additional pack-variant count, confident family count, and attention-required family count;
- representative grouped families are shown before import;
- obvious pack-size families can be accepted as a bulk proposal;
- ambiguous/conflicting groups are separated into an exception queue rather than silently accepted;
- flavors/formulations remain separate Products;
- a previously confirmed Canonical Variant -> Canonical Product relationship cannot be silently changed by a later AI run.

## Gate X — complete search/sort/filter contract

Using real imported catalog data, verify the current customer-app contract.

Pass only if the customer catalog/search surface supports, as applicable:

- relevance sort;
- price ascending;
- price descending;
- discount sort;
- brand filtering;
- maximum-price filtering;
- category/subcategory scoping;
- in-stock behavior where exposed by the surface;
- bestseller filtering without fake/demo evidence.

For bestseller specifically:

- the filter contract remains supported;
- a product qualifies only from real Zapna evidence or deliberate future policy backed by real data;
- if no legitimate bestseller evidence exists in Phase 1, zero matches is valid;
- demo rating counts must not cause a real product to satisfy the filter.

Money-derived ordering/filtering must be server-authored rather than recomputed as an authoritative value on-device.

## Gate Y — malformed-present row vs absent row

Run two recurring complete-snapshot scenarios from the same baseline.

### Y1 — row present but malformed

Pass only if:

- the Source SKU is present in the new snapshot;
- one mapped commerce value is malformed;
- the previous valid affected state is retained;
- the row is marked `Not updated`/attention required;
- the item is not made unavailable solely because the field failed validation;
- unrelated valid rows continue updating.

### Y2 — row genuinely absent

Pass only if:

- the Source SKU is absent from a snapshot confirmed to be complete;
- disappearance count/consequence is shown before apply;
- suspicious mass disappearance gets stronger protection;
- after confirmation, the missing Store Listing becomes unavailable according to complete-snapshot policy;
- canonical identity/history is not deleted.

The implementation fails this gate if it uses one generic "missing/invalid row" branch for both cases.

## Addendum definition of done

These gates are additive. Passing Gate U–Y does not waive any original Gate A–T, and passing Gate A–T without U–Y does not satisfy Phase 1.
