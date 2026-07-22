spec_id: V2-069
title: Phase 1 Typed Storefront Product Experience
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-069: Phase 1 Typed Storefront Product Experience

## Purpose

Compose current V2-024 listing authority into the approved customer UI using a
small typed presentation contract. This is not a generic server-driven page
builder or another product/price/stock model.

## Phase 1 Scope

- Fixed allowlisted Home/category sections, banners, and rails with
  operator-configured order and listing IDs.
- One primary image per listing from V2-024/V2-066; no gallery.
- PDP facts:
  - name, approved brand, fixed pack, category, veg marker;
  - selling price and optional MRP;
  - primary image and short approved description; and
  - ingredients, allergens, nutrition, manufacturer, FSSAI, or storage only
    when approved source evidence exists.
- Related products from operator-curated same-outlet listing IDs, falling back
  to deterministic same-category current listings.
- Current V2-024 visibility, price, stock, and orderability rechecked on every
  response; V2-068 remains checkout authority.
- Listings without a ready clean primary image are omitted from Home, category,
  search, related results, and PDP customer reads.

## Deferred

Ratings/reviews, image galleries, wishlist, voice, reels, personalization/ML,
behavioral ranking, sponsored placements, customer media, dynamic arbitrary
components, and AI-authored regulatory/health/product facts.

## Deep Module Boundary

The `storefrontexperience` module exposes reads plus versioned operator commands
for allowlisted section order, source-backed detail, and related IDs. Unknown
section/fact types fail closed and are not sent to launch clients.

## Contract

`GET /v1/catalog/listings/{listing_id}` composes one typed `experience` block.
Operator routes configure:

- `/v1/operator/storefront/sections`;
- `/v1/operator/storefront/listings/{listing_id}/detail`; and
- `/v1/operator/storefront/listings/{listing_id}/relations`.

All referenced listings must belong to the one outlet and remain current/
visible. A hidden/archived/out-of-stock target disappears without mutating
configuration.

## Verification Evidence Required

- Allowlisted section schema/order and unknown-type fail-closed tests.
- One-primary/no-gallery/no-rating contract tests.
- Source-evidence tests proving unsupported PDP facts remain absent.
- Related-ID validation, same-category fallback, deterministic order, and
  current visibility tests.
- Checkout tests proving presentation never bypasses V2-024/V2-068.

## Definition Of Done

- The fixed approved UI receives typed ordered storefront content.
- PDP and related products remain source-backed and current.
- No ratings, gallery, generic page builder, personalization, or parallel
  catalog authority is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-069 storefront presentation.
- Uses V2-024 authority, V2-066 primary image, V2-018 Postgres search, V2-050
  generated clients.
- Forbidden/deferred: ratings, galleries, personalization, dynamic arbitrary
  UI, behavioral analytics, and V2-048.
- New foundation introduced: No.
