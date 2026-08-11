spec_id: V2-024
title: Phase 1 Pilot Catalog And Stock Authority
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires import-to-customer journey
updated_for: single-supermarket pilot
updated_at: 2026-08-10

# V2-024: Phase 1 Pilot Catalog And Stock Authority

## Authority

V2-024 is the sole online authority for the pilot store's published product,
category, listing, integer-paise price, fixed-pack facts, safe primary image,
visibility, and available stock. Uploaded files, staged rows, mapping
suggestions, client caches, and search indexes are evidence or projections, not
commerce authority.

## Phase 1 Model

- Exactly one invited store and one outlet.
- A small stable category tree sufficient for the designed customer app.
- Products with approved source-backed identity and description.
- One outlet listing per sellable pack, with price in paise and integer stock.
- Exactly one safe approved primary image before customer visibility.
- Published/hidden status and an immutable publication ledger.
- Stock changes only through V2-025 atomic apply, V2-068 commitments/releases,
  V2-003 picker-unavailable zeroing, and a later accepted import.

No listing can be returned to the customer when hidden, image-pending,
non-positive stock, invalidly priced, or otherwise not orderable.

## Interfaces

Generated V2-050 contracts expose operator reads/visibility and customer
category/listing reads. V2-018 owns search. Internal snapshots used by cart and
orders must carry stable IDs and current authority versions.

## Deferred

Multi-store taxonomy governance, shared/global catalog merge, variants beyond
fixed packs, bundles, product graphs, per-channel pricing, promotions, weighted
items, substitution relationships, supplier portals, recommendation metadata,
and event-stream projections are deferred.

## Acceptance

Schema and service tests prove tenant scope, uniqueness, visibility/image/stock
gates, paise constraints, and legal writers. The golden journey proves that a
real workbook row and approved image become the same customer-visible listing.
