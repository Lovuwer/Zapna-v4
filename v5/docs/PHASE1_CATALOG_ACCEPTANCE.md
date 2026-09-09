# Phase 1 catalog acceptance contract

This document is the binding completion gate for the v5 catalog tracer bullet. Phase 1 is not complete because a parser succeeds, a mapping screen exists, rows are present in Postgres, or the Regression Corpus is green. It is complete only when the real Owner Run succeeds and the applicable supporting gates below remain satisfied.

The current V5-003 pilot milestone is intentionally narrower than this full completion contract: it first proves the real **first catalog publication** path for an already-created pilot supermarket. Passing that milestone does not by itself mark every recurring-snapshot gate below complete; recurring inventory remains a later slice until its dedicated issue is reactivated.

## Acceptance authority

The **Owner Run** is the primary Phase 1 acceptance authority. A human supermarket operator uses an owner-supplied CSV/XLSX through the real Operator UI, real v5 API and Postgres state, the configured real Gemini provider where AI is required, the real publication path, and the real Customer app.

The Owner Run must not depend on:

- mocked Gemini success or recorded provider output;
- fixture-only browser routes or demo catalog fallbacks;
- direct API shortcuts that bypass the normal Operator flow;
- manual database edits or repair between steps;
- acceptance-only state that does not survive the real runtime boundary.

The complete owner file is uploaded once. Provider-facing mapping uses bounded samples; product enrichment uses bounded durable batches. A browser refresh, navigation away, or API process restart must not erase completed import/enrichment progress.

The Regression Corpus and unit/contract/browser tests are supporting evidence only. They protect known behavior and make failures reproducible, but they can never substitute for a passing Owner Run.

## Gate A - real source input

The Owner Run uses an actual owner-supplied supermarket inventory/catalog export as produced by the store's POS/ERP workflow, not a hand-built test workbook and not the sanitized Regression Corpus fixture.

Pass only if:

- the full file is accepted as CSV/XLSX without manual preprocessing outside Zapna;
- the operator is never asked to split the file into AI-sized chunks;
- the correct product table/sheet/header is detected or easily corrected by the operator;
- the operator can understand which table Zapna selected before trusting it;
- the original source facts remain inspectable for debugging/review;
- a file that lacks trustworthy stock may be catalogued/enriched but cannot silently create sellable inventory or a fabricated stock quantity.

A sanitized derivative of the same real export may be retained in the Regression Corpus, but that fixture is not Owner Run evidence.

## Gate B — first mapping

Pass only if:

- deterministic mapping proposes likely commerce fields;
- Gemini independently reviews the new mapping shape using bounded samples/statistics;
- the operator sees source examples, not backend jargon;
- the operator explicitly confirms the first Mapping Profile;
- the chosen Source Product Identity is explained with an example and retained;
- duplicate/missing identities cannot be silently invented or merged;
- a confirmed profile can be identified as the profile used by the import.

## Gate C — source truth safety

Pass only if:

- Item Code and barcode/GTIN remain distinct when both exist;
- price and MRP are normalized without floating-point authority or AI invention;
- packaged stock is deterministic and malformed/fractional values are surfaced;
- AI cannot write or alter item code, GTIN, price, MRP, or stock;
- invalid rows do not corrupt valid rows;
- identity conflicts are explicit operator-visible exceptions.

## Gate D — canonical catalog projection

Pass only if the import can produce:

- Canonical Products representing customer product families;
- Canonical Variants representing pack-size/count variants when globally reusable;
- store-local products/variants when no trustworthy global identity exists;
- Store Listings carrying store-specific price/MRP/stock/source identity;
- the seeded Zapna Phase 1 taxonomy;
- product-family grouping that keeps flavors/formulations separate from pack-size variants;
- a deliberate default variant.

## Gate E — GTIN network reuse

Prove with two store scopes.

Pass only if:

1. Store A establishes/uses a Verified GTIN-backed canonical item.
2. Store B later imports the same trustworthy GTIN with a different Item Code/source name/price/stock.
3. Store B reuses Verified canonical name/brand/pack/category/image where applicable without requiring product enrichment again.
4. Store B receives its own Store Listing and its own store-owned commerce facts.
5. Store B cannot observe Store A's Item Code, source name/category, price, stock, import history, operator activity, or participation through the shared catalog.

## Gate F — canonical conflict safety

Pass only if a same-GTIN source with materially contradictory semantics is quarantined rather than silently attached to or overwriting Verified canonical metadata.

Gemini may identify/explain the conflict. Human review remains required to change canonical identity relationships.

## Gate G — Open Food Facts enrichment

Pass only if:

- Zapna can perform GTIN candidate lookup from a locally imported/indexed Open Food Facts dataset rather than requiring one live API request per product;
- OFF records are lookup candidates, not automatically promoted canonical truth;
- source/license/provenance are retained for reused structured data/images;
- a matching OFF image can be used only after semantic validation;
- a conflicting OFF candidate does not replace Verified/internal evidence;
- the system can operate if the OFF remote service is unavailable after local data is prepared.

## Gate H — imagery

Pass only if:

- missing image does not block publication;
- the existing customer product-art fallback renders safely;
- a known Verified canonical image can be reused;
- an operator can attach a genuine photo for a missing/local/store-made product;
- AI image processing is constrained to presentation cleanup/background work and cannot redesign the package or alter product-defining text/logo/size/flavor;
- original/provenance is retained for externally sourced or processed imagery.

## Gate I — existing customer app

Using the real imported catalog, the existing v5 customer app must demonstrate all applicable behaviors without fixture fallback:

- Home department/category content backed by real catalog data;
- Categories screen;
- subcategory navigation/PLP;
- product grids;
- search;
- supported sorting/price-drop/filter behavior;
- product card price/stock state;
- sold-out presentation;
- Product Detail Page;
- multi-variant selector for a real grouped product;
- correct display of selling price/MRP/discount/unit label from server-authored commerce facts;
- ADD/stepper targeting the exact selected variant/Store Listing;
- safe optional handling of absent rating/tagline/highlights/regulatory metadata;
- placeholder-to-real-image transition when imagery is later added.

The real customer catalog API returns Products with Variants natively. Passing through a compatibility adapter that turns every listing into a one-variant Product does not satisfy this gate.

## Gate J - first import UX

The operator completes this user-facing journey:

1. Upload the complete inventory file once.
2. Confirm/correct the detected table.
3. Choose Source Product Identity with understandable guidance.
4. Confirm/edit column mapping.
5. Watch persisted catalog preparation/enrichment progress.
6. Review a summary with explicit `Ready`, `Needs attention`, and `Excluded` counts.
7. Resolve only the exception subset that actually needs a human decision.
8. Preview the actual customer-facing projection.
9. Explicitly publish the Ready subset while unresolved items remain unpublished.

Pass only if:

- long-running enrichment is server-owned and resumes after browser refresh/navigation away;
- progress is based on durably processed products/stages rather than a fake time animation;
- the default review is summary-first with representative examples rather than thousands of rows requiring manual approval;
- `Needs attention` is a separate persistent exception workspace and can be filtered by reason where useful;
- `Excluded` distinguishes invalid/unpublishable source evidence from reviewable presentation uncertainty;
- calls to action state the consequence, such as `Preview customer catalog` and `Publish 6,184 products`, rather than a vague `Continue`;
- the primary UI does not require the operator to understand parser runs, provider modes, queue stages, scan/stage jobs, or other backend lifecycle names.

## Gate K - partial first-import safety

Given a mostly valid real-like file with a few invalid or unresolved rows:

- valid Ready products can preview and publish without resolving every exception;
- Needs-attention products remain unpublished/reviewable;
- Excluded rows remain unpublished until valid source evidence exists;
- counts are honest and specific;
- no AI-generated identity/value is used to force invalid rows through;
- resolving a later exception can publish the affected safe product/change without rerunning or republishing the entire already-accepted catalog.

## Gate L - recurring snapshot

Upload a second same-shape complete inventory snapshot.

Pass only if:

- the trusted Mapping Profile is reused;
- Gemini is not required to remap the known source shape;
- existing Source SKUs match stably;
- normal price/stock updates apply;
- known GTIN canonical metadata is reused;
- previously accepted/Verified presentation metadata is reused when source meaning has not materially changed;
- price/stock changes alone do not resend known products to Gemini;
- only genuinely new or materially changed products enter enrichment;
- unresolved attention items remain visible without blocking valid existing updates;
- a few unknown/enrichment failures do not block valid existing updates.

## Gate M — recurring malformed-row safety

Given a known Source SKU with malformed price or stock in the next snapshot:

- the affected invalid field/listing does not silently become zero or a guessed value;
- previous valid state is retained where required;
- the row is shown as `Not updated`/attention required;
- other valid rows continue.

## Gate N — complete-snapshot disappearance

Given a next snapshot with known products missing:

- Zapna shows how many prior Store Listings disappeared before applying availability consequences;
- a suspicious mass disappearance is treated as an anomaly rather than silently taking most of the store offline;
- confirmed complete-snapshot semantics can make genuinely absent products unavailable without deleting catalog history.

## Gate O — mapping/profile drift

Given a later export where a required mapped column or table shape changes materially:

- the old Mapping Profile is not blindly trusted;
- the new/changed shape re-enters deterministic + Gemini + human confirmation;
- adding an irrelevant column alone does not unnecessarily invalidate the profile.

## Gate P - AI outage degradation

With Gemini deliberately unavailable or one enrichment batch returning a provider failure/invalid structured response:

- known Mapping Profiles still parse/map;
- known Source SKUs still update;
- Verified GTIN products still resolve;
- valid existing price/stock updates still apply;
- only unknown mapping/enrichment work remains pending;
- already completed enrichment batches remain durably complete;
- the failed batch has a safe retry path and does not force re-upload/remapping;
- the store's existing customer catalog does not become unavailable merely because AI is down.

## Gate Q — anomalies

Pass only if obvious commercial anomalies are surfaced without requiring approval for every normal change.

Examples include:

- extreme price collapse/spike;
- zero/negative invalid price;
- MRP/selling-price contradiction according to policy;
- unexpected packaged fractional stock;
- mass disappearance;
- strong source type drift.

## Gate R — rollback

Apply a known import that changes multiple Store Listings, then roll it back.

Pass only if:

- affected store catalog facts/availability return to pre-import values;
- rollback is store-scoped;
- the audit/provenance that the bad import occurred is retained;
- no unrelated canonical/store data is reverted.

## Gate S - Regression Corpus

All applicable cases in `v5/docs/PHASE1_REGRESSION_CORPUS.md` pass at the highest useful public seam.

A real-world Owner Run or pilot import bug that reveals a new failure class adds the smallest deterministic regression fixture/contract case that preserves the lesson before the bug is considered fixed.

Passing this gate is necessary supporting evidence but is never sufficient Phase 1 acceptance.

## Gate T — scope discipline

Phase 1 must not require production platform machinery merely to satisfy the above behavior.

Pass only if the slice does not recreate v4 queue/service/deployment topology without a demonstrated need. Keep parsing/import work in-process where practical, use Postgres for initial persistence/search needs, and add new seams only after real variation or operational requirements exist. Durable enrichment progress/retry is a demonstrated Owner Run requirement, but it does not by itself justify recreating v4 worker/service topology.

## Gate U — AI sample-data disclosure

Trigger first-time AI-assisted mapping for a new or materially changed export shape.

Pass only if:

- before the first provider request, the operator is told that Zapna uses AI to understand the inventory format;
- the operator is told that a bounded sample of column names and representative product data may be sent to the AI provider;
- the disclosure does not falsely imply that the complete workbook is routinely sent;
- the actual default provider request contains only the bounded mapping payload defined by V5-002;
- expanding beyond that bounded payload requires a separately justified and disclosed workflow;
- the disclosure is visible in the setup flow and is not hidden only in generic legal copy.

## Gate V — bulk cleaned-name review

Use a first import with enough ugly/abbreviated source names to exercise name cleanup at scale.

Pass only if:

- raw source names remain preserved;
- customer-facing cleaned names are shown through representative before/after examples;
- the UI reports how many name proposals are ready and how many require attention;
- the operator can accept the non-exception proposals in bulk rather than approving every product individually, and the default Ready view does not imply every product needs manual inspection;
- uncertain/conflicting names remain individually reviewable;
- bulk acceptance cannot alter item code, GTIN, price, MRP, stock, or regulatory attributes.

## Gate W — confidence-based product-family organization

Use a source set containing obvious pack-size families and intentionally ambiguous grouping cases.

Pass only if:

- the UI reports Source SKU count, proposed Product-family count, additional pack-variant count, confident family count, and attention-required family count;
- representative grouped families are shown before import;
- obvious pack-size families can be accepted as a bulk proposal;
- ambiguous/conflicting groups are separated into the `Needs attention` queue rather than silently accepted;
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

## Owner Run evidence

A passing Owner Run records a concise, non-secret report containing at least:

- source file identity/reference without committing the private workbook;
- detected row count and valid Source SKU count;
- confirmed Mapping Profile identifier/version;
- enrichment candidate count, durable completed count, failed/retried batch count, and final completion state;
- Ready / Needs attention / Excluded counts;
- published Ready count;
- proof that browser refresh and API-process restart/resume preserve completed work;
- sampled source identities from the beginning, middle, and end of the owner file, with source Item Code/GTIN/price/stock compared to the live customer projection where those facts exist;
- a final PASS/FAIL and any real-world failure class discovered.

The report may include screenshots or safe logs, but it must not copy private workbook contents, secrets, OTPs, or unnecessary customer/store PII into the repository.

## Definition of done

Phase 1 is done only when:

1. all applicable gates in this document pass;
2. the supporting Regression Corpus is green at the useful seams;
3. the real Owner Run passes through the real Operator and Customer applications with the configured real Gemini provider where required; and
4. any failure class discovered by that Owner Run has been fixed in the real path and captured by a minimal regression before the Owner Run is repeated to PASS.

A green Regression Corpus, mocked browser acceptance, API-only test, sanitized workbook, or direct database inspection can never by itself declare Phase 1 complete. Phase 2 implementation remains blocked until this definition of done is satisfied.
