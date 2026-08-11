spec_id: V2-069
title: Phase 1 Donor-Derived Storefront Product Experience
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires customer journey evidence
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-069: Phase 1 Donor-Derived Storefront Product Experience

## Purpose

Compose current V2-024 catalog facts into the customer experience already
designed at `C:\Users\Joel\Downloads\UI designs V2\zapna`. This is a typed
adapter, not a server-driven page builder or a second catalog.

## Phase 1 Scope

- Preserve the donor's intentional home, bottom navigation, categories,
  search, product-card, product-sheet/PDP, loading, empty, retry, and
  unavailable-state design for active surfaces.
- Use a fixed application-owned composition for home and category views.
- Return only published, visible, image-ready listings from the sole pilot
  outlet.
- Every list and PDP response carries current listing identity, approved name
  and description, category, fixed-pack quantity/unit, integer-paise price,
  primary image, visibility, stock, and orderability.
- Opening a product from a card refreshes authoritative listing facts; it does
  not trust an old card or bundled fixture.
- Search uses the bounded Postgres implementation owned by V2-018.

## Image Rule

A listing without one safe approved primary image cannot be customer-visible.
Phase 1 does not use generic placeholder artwork to make a product appear
sellable. Existing manual/operator image sourcing is sufficient; autonomous
image generation is not required.

## Deferred But Preserved

Operator-configurable rails/banners, recommendation engines, related-product
graphs, personalization, ratings/reviews, galleries, wishlist, bank offers,
memberships, coupons, voice search, rich seller stories, and invented marketing
copy are deferred and hidden in the canonical app. Donor components may be
preserved for later wiring.

## Contract And Acceptance

V2-024 remains authority for product/listing/price/stock and V2-025 for
publication. The client uses generated V2-050 contracts and never computes
availability or price. The terminal catalog assertion proves that a product
uploaded in the real workbook appears with the same approved identity, image,
price, and available stock in the customer API and donor-derived UI.
