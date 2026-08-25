# Phase 1 catalog acceptance contract

This document is the binding completion gate for the v5 catalog tracer bullet. Phase 1 is not complete because a parser succeeds, a mapping screen exists, or rows are present in Postgres. It is complete when a real supermarket export drives the existing customer experience safely and repeatably.

## Gate A — real source input

Use a sanitized real inventory export from the pilot supermarket.

Pass only if:

- the file is accepted as CSV/XLSX without manual preprocessing outside Zapna;
- the correct product table/sheet/header is detected or easily corrected by the operator;
- the operator can understand which table Zapna selected before trusting it;
- the original source facts remain inspectable for debugging/review.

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

## Gate J — first import UX

The operator completes this user-facing journey:

1. Upload inventory.
2. Confirm/correct detected table.
3. Choose Source Product Identity with understandable guidance.
4. Confirm/edit column mapping.
5. Review category/name/variant organization and known GTIN reuse.
6. Review exceptions.
7. Preview the actual customer-facing projection.
8. Import valid products.

The primary UI must not require the operator to understand parser runs, provider modes, queue stages, scan/stage jobs, or other backend lifecycle names.

## Gate K — partial first-import safety

Given a mostly valid real-like file with a few invalid rows:

- valid products can publish;
- invalid rows remain unpublished/reviewable;
- counts are honest and specific;
- no AI-generated identity/value is used to force the invalid rows through.

## Gate L — recurring snapshot

Upload a second same-shape complete inventory snapshot.

Pass only if:

- trusted Mapping Profile is reused;
- Gemini is not required to remap the known source shape;
- existing Source SKUs match stably;
- normal price/stock updates apply;
- known GTIN canonical metadata is reused;
- only genuinely new/unknown products need enrichment;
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

## Gate P — AI outage degradation

With Gemini deliberately unavailable:

- known Mapping Profiles still parse/map;
- known Source SKUs still update;
- Verified GTIN products still resolve;
- valid existing price/stock updates still apply;
- only unknown mapping/enrichment work remains pending;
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

## Gate S — test corpus

All applicable cases in `v5/docs/GOLDEN_WORKBOOK_CORPUS.md` pass at the highest useful seam.

A real-world pilot import bug that reveals a new failure class adds a minimal regression fixture before the bug is considered fixed.

## Gate T — scope discipline

Phase 1 must not require production platform machinery merely to satisfy the above behavior.

Pass only if the slice does not recreate v4 queue/service/deployment topology without a demonstrated need. Keep parsing/import work in-process where practical, use Postgres for initial persistence/search needs, and add new seams only after real variation or operational requirements exist.

## Definition of done

Phase 1 is done only when all applicable gates above pass together in one coherent v5 vertical slice using a real supermarket export shape and the existing customer application.
