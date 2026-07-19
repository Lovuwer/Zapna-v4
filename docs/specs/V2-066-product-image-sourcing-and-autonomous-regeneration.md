spec_id: V2-066
title: Phase 1 Product Primary-Image Sourcing And Regeneration
status: Phase 1 reset contract
production_readiness: Not self-approved; requires image safety review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-066: Phase 1 Product Primary-Image Sourcing And Regeneration

## Purpose

Produce exactly one polished primary storefront image per published listing.
V2-035 maps structured stock-sheet facts; V2-066 owns image sourcing/
regeneration only.

## Image Decision

1. If a clean, identity-matching source image exists, regenerate a centered,
   front-facing catalogue presentation on a clean white/light background.
2. For allowlisted generic produce such as an unbranded whole fruit or
   vegetable, AI may generate the primary image from approved listing facts
   when identity confidence is high.
3. If variety, grade, ripeness, cut, pack, packaging, brand, or other appearance
   is specific or uncertain, require an operator source image, then regenerate
   from that image.
4. Technical/identity uncertainty never guesses; retain the existing safe image
   or mark `source_image_required`.

A new listing in `source_image_required`, generating, failed, or unsafe state
remains hidden and not orderable. Attaching the one ready clean primary image
atomically enables its V2-024 image-ready eligibility; V2-024 still owns final
visibility/orderability.

The image may improve lighting/background/composition but cannot add/remove
packaging, change quantity/colour/variety/brand, invent text, or imply facts not
in approved source data.

## Boundary

- V2-025 alone approves structured product/listing/price/stock facts.
- V2-029 owns upload scanning, EXIF removal, safe variants, and serving.
- AI output returns through V2-029 safety processing before attachment.
- One listing has at most one active primary image. No launch gallery.
- Ratings/reviews and customer image uploads are deferred.

## Data And State

Persist listing/version, approved fact hash, source kind/reference, identity
confidence/reasons, model/prompt versions, output upload reference, safety
result, state, retry count, and audit facts.

```text
queued -> source_selected -> generating -> safety_processing -> attached
queued|source_selected -> source_image_required
generating|safety_processing -> failed
```

Retries are bounded. Unknown/provider failure never removes a current safe
primary image.

## Routes

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/operator/catalog-image-runs` | Start/replay a listing image run. |
| `GET` | `/v1/operator/catalog-image-runs/{run_id}` | Read safe state and upload requirement. |
| `POST` | `/v1/operator/catalog-image-runs/{run_id}/source-image` | Bind a ready V2-029 operator image. |
| `POST` | `/v1/operator/catalog-image-runs/{run_id}/retry` | Retry a terminal technical failure. |

## Verification Evidence Required

- Generic-produce high-confidence and uncertain/specific source-required tests.
- Brand/pack/variety/quantity preservation tests.
- Prompt injection, unsafe output, EXIF, wrong-listing/version, and stale-run
  tests.
- One-primary uniqueness and old-safe-image preservation tests.
- Proof AI cannot write structured catalog/price/stock facts.

## Definition Of Done

- Each listing can receive one safe polished primary image.
- Generic produce may be generated; uncertain/specific appearance requires an
  operator image.
- No gallery, invented fact, direct AI publish, or second catalog authority is
  introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-066 primary images.
- Uses V2-025 approved facts and V2-029 media safety/serving.
- Forbidden/deferred: galleries, ratings, customer media, direct AI structured
  publish, and V2-048.
- New foundation introduced: No.
