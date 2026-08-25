# Zapna v5 migration plan

## Goal

Prove that a real supermarket can import a real inventory export, turn it into the customer catalog already represented by the v5 customer app, receive a customer COD order, fulfil it, mark it delivered, and see stock reflected — without rebuilding v4's production platform first.

## Migration rule

No whole-repository Go-to-TypeScript conversion. For each slice, use v4 handlers, tests, migrations, and golden-run operations as behavioral source material, then reimplement the behavior idiomatically behind the v5 HTTP seam.

Preserve proven customer and operator product behavior where it helps the pilot. Do not preserve v4 infrastructure merely because it exists.

## Phase 0 — foundation

- Create isolated `v5/` pnpm workspace.
- Clone customer app, operator dashboard, TypeScript API client, and TS config.
- Add minimal TypeScript Fastify backend with a health behavior tested at the HTTP seam.
- Record salvage decisions and scope exclusions.

Exit: v5 can be installed independently; the API seam has one behavior test; v4 is untouched.

## Phase 1 — real catalog tracer bullet

Phase 1 is complete only when one real supermarket export drives the existing customer-app catalog experience. The importer is not complete merely because spreadsheet rows reach a database.

### 1A — customer catalog contract

- Treat the existing customer app as the acceptance surface for catalog behavior.
- Expose customer products as product families with one or more sellable variants.
- Seed Zapna's Phase 1 department/subcategory taxonomy from the customer-app taxonomy.
- Preserve search, category/subcategory PLPs, sorting, price-drop behavior, PDP, variant selection, sold-out behavior, and cart selection of an exact variant.
- Keep optional PDP metadata optional; do not fabricate ratings, regulatory attributes, or seller claims.

### 1B — workbook understanding

- Accept table-oriented CSV/XLSX supermarket exports.
- Detect likely workbook sheet and header row; let the operator correct either when detection is wrong.
- Parse in-process.
- Deterministically propose column mappings using normalized headers, aliases, samples, and value-shape evidence.
- Use Gemini as an independent reviewer for a new or changed export shape.
- Require one human confirmation before a new Mapping Profile becomes trusted.
- Ask which source column uniquely identifies the same store item across uploads; prefer stable Item Code, then trustworthy barcode/GTIN, then another explicitly selected stable field.
- Save the confirmed Mapping Profile and reuse it on later matching exports without requiring Gemini again.

### 1C — source SKUs to customer catalog

- Preserve source item code, source barcode, source name, price, MRP, and stock as source facts.
- Validate GTINs before treating a barcode as globally reusable; store-local barcodes/PLUs remain store-scoped.
- Reuse existing Verified canonical metadata when a trustworthy GTIN already exists in Zapna.
- For unknown packaged products, use approved enrichment sources and Gemini to propose customer display name, brand, pack quantity/unit, Zapna category, and product-family grouping.
- Keep pack-size variants of substantially the same consumer product under one customer Product; flavors/formulations remain separate Products.
- Never let AI invent or alter price, MRP, stock, item code, GTIN, or regulatory attributes.
- Require human attention for identity conflicts and quarantine conflicting shared metadata.

### 1D — Open Food Facts and imagery

- Treat Open Food Facts as a provenance-tagged external enrichment dataset, not a commerce authority.
- Prefer locally downloaded/indexed Open Food Facts data for GTIN lookup rather than requiring a runtime API call per product.
- Preserve Open Food Facts database/image provenance and license metadata; do not silently mix third-party ODbL/CC BY-SA material into Zapna-owned canonical data without attribution and reuse controls.
- Prefer images in this order: Verified Zapna canonical image, semantically validated Open Food Facts image, operator-provided image, then Zapna placeholder.
- For products missing external imagery, let an operator take a real product photo.
- Image AI may isolate, crop, relight, clean, or replace the background around a real product photograph; it must not redesign the package, alter logos/text/quantity/flavor, or fabricate a branded packshot.
- Missing imagery does not block publication; the customer app uses a safe placeholder until a real image is available.

### 1E — review, apply, recurrence, rollback

- Preview customer-facing names, categories, variants, prices, stock, and problems before the first import is applied.
- Allow valid rows to import while bad rows remain unpublished on the first catalog import.
- Treat recurring pilot uploads as complete inventory snapshots.
- Reuse a trusted Mapping Profile when the export shape still matches.
- On recurring imports, update valid existing listings even if a few new/invalid rows need attention.
- Missing or invalid recurring rows retain their previous stock until explicitly resolved; never silently zero or overwrite from malformed data.
- Products missing from a complete snapshot are surfaced before becoming unavailable.
- Detect suspicious price/stock changes and require attention only for anomalies, not every normal change.
- Keep enough before/after state to preview and roll back an applied import batch.
- If Gemini is unavailable, known profiles and known products continue to update; only unknown mapping/enrichment work waits.

### Phase 1 exit contract

A real supermarket export must produce a customer-visible catalog through v5 where the existing customer app can demonstrate:

- Home department/category content backed by real catalog data.
- Categories and subcategory navigation.
- Product grids.
- Search.
- Sorting and supported filters/facets.
- Product detail.
- Correct multi-variant selection where multiple packs exist.
- Correct store-specific selling price and MRP.
- Correct store-specific stock and sold-out behavior.
- Cart addition of the exact selected variant.
- Safe placeholders for missing images.
- Reuse of a confirmed Mapping Profile on the next matching inventory snapshot.
- Reuse of Verified GTIN-backed canonical metadata across a second supermarket without rerunning product enrichment for that item.
- Quarantine rather than silent overwrite when a new source conflicts materially with Verified GTIN metadata.
- Rollback of one applied import.

The detailed authoritative behavior is in `docs/specs/V5-002-catalog-import-and-canonical-enrichment.md`, with workbook cases in `v5/docs/GOLDEN_WORKBOOK_CORPUS.md` and the acceptance gate in `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`.

## Phase 2 — cart and COD order

- Add/remove exact catalog variants from cart.
- Validate quantities against current Store Listing stock.
- Create a COD order transactionally.
- Show the order in the operator dashboard.

Exit: a customer can place a real local order without payment-gateway complexity.

## Phase 3 — fulfilment

- Accept order.
- Mark picking progress.
- Mark ready/out-for-delivery/delivered using the smallest workflow the pilot actually needs.
- Reflect committed/delivered quantities in stock.

Picker/rider apps remain deferred until operational testing proves dedicated surfaces are necessary.

## Phase 4 — pilot hardening

Add only failures observed or required by the pilot: authentication, idempotency for order submission, reconciliation, object storage, background work, notifications, serviceability, and payments. Each addition must have a real implementation or operational requirement before introducing a new seam.

## Review gates for every slice

1. Spec: does the behavior match the originating v5 spec and accepted design decisions?
2. Product: does the slice move a real supermarket closer to the customer commerce loop rather than reproducing infrastructure?
3. Standards: is the module deep, is the interface small, and did we avoid speculative seams?
4. Verification: focused behavior tests first, then the full v5 test command.
5. Scope: no production-readiness work unless required to prove or safely operate the pilot slice.
