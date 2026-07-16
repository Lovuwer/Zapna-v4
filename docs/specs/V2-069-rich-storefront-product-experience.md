spec_id: V2-069
title: V2-069: Rich Storefront Product Experience
status: Proposed post-foundation expansion; implementation disabled by default
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review
updated_at: 2026-07-13

# V2-069: Rich Storefront Product Experience

## Status

V2-069 adds a rich quick-commerce product-detail presentation layer around the
completed V2-024 one-store catalog. It does not reopen, replace, or migrate the
V2-024 product, listing, price, or stock model.

Every selectable variant and related-product reference resolves to an existing
V2-024 `listing_id`. Every price, MRP, visibility, orderability, and stock fact
is read from V2-024 at request time and revalidated by checkout. Presentation
records, ratings, search documents, and client caches are never order authority.

Implementation may begin behind V2-069-owned disabled guards after its routes,
capabilities, retention bindings, and generated-client changes are accepted.
Customer-visible enablement remains a separate release decision.

## Purpose

Support a rich product page without copying another company's trademarks,
proprietary assets, copy, source code, or trade dress:

```text
published V2-024 listing
-> V2-069 variant and presentation projection
-> scan-clean V2-029 gallery references
-> verified-purchase rating aggregate
-> safe related-listing references
-> customer product detail
-> checkout revalidates V2-024
```

## Scope

- Group already-published V2-024 listings as customer-selectable variants.
- Return an ordered, accessible image gallery using only ready, scan-clean,
  metadata-stripped V2-029 public variants.
- Return typed product-detail facts such as highlights, ingredients,
  allergens, nutrition, storage, usage, manufacturer/marketer, country of
  origin, seller, FSSAI facts, and return-policy summary where approved source
  evidence exists.
- Accept one product rating per eligible delivered order line and customer.
- Publish only moderated rating text and maintain a versioned aggregate.
- Return operator-curated or deterministic same-catalog related listings.
- Compose an additive `experience` block into the existing V2-024 listing
  detail response without changing V2-024 authority.

## Out Of Scope

- A second product, listing, price, stock, category, or checkout model.
- Creating a sellable variant that does not resolve to a V2-024 `listing_id`.
- Direct provider URLs, raw upload keys, unscanned media, arbitrary remote
  media, customer image/video reviews, or customer media uploads.
- V2-066 generation of a gallery. V2-066 remains limited to exactly one
  generated primary image; V2-069 can display that primary reference.
- AI-authored regulatory, ingredient, nutrition, health, or safety claims.
- Personalized recommendations, behavioral profiling, sponsored ranking,
  marketplace sellers, review incentives, or imported third-party ratings.
- Promotions, coupons, substitutions, returns/refunds, subscriptions, or
  delivery promises; their owning specs may contribute typed presentation
  summaries through separately accepted contracts.

## Dependencies And Authority

| Dependency | Use and boundary |
|---|---|
| V2-024 | Sole authority for product/listing identity, price, MRP, visibility, orderability, and stock. It remains unchanged. |
| V2-025 | Approved publish/correction source for structured catalog facts. V2-069 cannot bypass its lane. |
| V2-029 | Owns source bytes, scanning, metadata removal, image processing, and safe public variants. |
| V2-066 | May supply one attached primary image only; it does not own V2-069 galleries or product facts. |
| V2-003 | Supplies delivered order-line eligibility and frozen listing snapshots for verified-purchase ratings. |
| V2-004 | Supplies Postgres, RLS, tenant/outlet context, idempotency, API envelopes, workers, and audit/outbox patterns. |
| V2-026 | Supplies authenticated actors, capabilities, protected moderation, and audit discipline. |
| V2-050 | Owns `/v1` route registration, OpenAPI, generated clients, and compatibility gates. |
| V2-018 | May index published V2-069 presentation text and rating aggregates as non-authoritative search hints. |

Source uploads, provider payloads, product presentation records, ratings,
relations, and aggregates cannot override V2-024 catalog facts.

## Module Design

The `storefrontexperience` module has one interface: compose a visible listing
experience, execute a versioned presentation command, submit or edit an eligible
rating, moderate a rating, and read rating pages. The existing V2-024 listing
handler, customer/operator HTTP handlers, and search projection consumers are
adapters; none may assemble variant, gallery, PDP, rating, or relation rules.

Postgres is local-substitutable. V2-024 catalog reads, V2-029 media readiness,
and V2-003 delivered-line eligibility are owned-module ports with production and
in-memory adapters when not in-process. V2-069 reads the primary image reference
already attached to V2-024 and verifies its V2-029 readiness; V2-066 has no
separate inbound seam or adapter. Tests cross the module interface and assert
composed experiences, publication validation, rating eligibility/moderation,
and durable projection facts without testing individual assemblers or
repositories.

## Core Data Contracts

Every tenant-scoped record includes `tenant_id`, `store_id`, `outlet_id`,
timestamps, a positive `version`, RLS, and safe audit lineage.

### `storefront_variant_group`

| Field | Rule |
|---|---|
| `variant_group_id` | Stable opaque group id. |
| `product_family_key` | Store-scoped opaque family identity; never a sellable id. |
| `dimension_schema` | Ordered allowlisted dimensions such as `size`, `flavour`, `form`, or `pack_count`. |
| `display_name` | Optional customer-safe group label. |
| `state` | `draft`, `published`, `hidden`, or `archived`. |
| `version` | Optimistic concurrency and projection version. |

### `storefront_variant_member`

| Field | Rule |
|---|---|
| `variant_group_id` | Parent group. |
| `listing_id` | Required existing V2-024 listing in the same tenant/store/outlet. |
| `dimension_values` | Values matching the group's allowlisted dimensions. |
| `sort_order` | Deterministic presentation order. |
| `is_default` | At most one default per published group. |

A listing belongs to at most one published group for the same storefront
context. Duplicate dimension combinations are rejected. Hidden, archived, or
unpublished members are omitted from customer responses; their disappearance
does not make another member orderable. Dimension values are presentation
labels only; a value that conflicts with the member's approved V2-024 pack/UOM
or identity evidence blocks publication rather than overriding that fact.

### `storefront_media_gallery` and `storefront_media_item`

| Field | Rule |
|---|---|
| `gallery_id`, `listing_id` | One versioned gallery per V2-024 listing. |
| `media_item_id` | Stable item id. |
| `upload_id` | Required V2-029 `product_image` source. |
| `image_variant_ref` | Opaque ready/clean V2-029 public variant reference. |
| `content_hash` | Immutable image identity returned by V2-029. |
| `role` | `primary`, `front`, `back`, `side`, `nutrition`, `ingredients`, or `detail`. |
| `alt_text` | Required bounded accessible description; no promotional or medical claim. |
| `sort_order` | Unique deterministic order within the gallery. |
| `source_class` | Safe class only: `operator_upload`, `approved_provider`, or `v2_066_primary`. |
| `state` | `draft`, `published`, `hidden`, `takedown`, or `archived`. |

V2-069 stores no bytes, object keys, signed URLs, provider URLs, or raw provider
payloads. Publication rechecks V2-029 readiness and licensing/provenance
evidence. A later quarantine, takedown, or readiness revocation removes the item
from customer reads. The existing clean primary image may remain while other
gallery items are unavailable. A V2-066 provider source candidate does not
become gallery-eligible merely because its scan is clean: direct gallery use
requires a separately accepted serving/license grant and V2-069 publication.
Otherwise only the ready V2-066 generated primary may be displayed.

### `storefront_product_detail`

| Field | Rule |
|---|---|
| `listing_id` | Required V2-024 listing. |
| `summary` | Bounded plain text derived from approved store/manufacturer evidence. |
| `highlights` | Ordered bounded label/value facts. |
| `fact_sections` | Ordered typed sections with a registered schema version. |
| `seller_facts` | Safe seller/store display facts; no private contact data. |
| `regulatory_facts` | Source-backed identifiers and labels such as FSSAI facts where applicable. |
| `return_policy_ref` | Versioned presentation reference owned by the returns policy contract. |
| `source_evidence_refs` | Opaque evidence ids/hashes; raw supplier files are not returned. |
| `state` | `draft`, `published`, `hidden`, or `archived`. |

Allowed fact types are registered and rendered fail-safe. Unknown types are
ignored by old clients. Facts with expired, withdrawn, or conflicting evidence
are hidden until corrected; the backend never invents a replacement value.

### `catalog_product_rating`

| Field | Rule |
|---|---|
| `rating_id` | Stable opaque id. |
| `customer_id` | Authenticated author; never exposed publicly. |
| `order_id`, `order_line_id` | Required delivered V2-003 order-line proof. |
| `listing_id`, `product_id` | Copied from the immutable order-line snapshot. |
| `score` | Integer `1` through `5`. |
| `tags` | Optional bounded allowlisted tags. |
| `comment` | Optional bounded text, private until moderation publishes it. |
| `state` | Rating state machine below. |
| `moderation_reason` | Required bounded reason code for non-published outcomes. |
| `version` | Optimistic concurrency version. |

One active rating is allowed per customer and delivered order line. The author
may update it within the configured edit window. Staff cannot author customer
ratings, change scores, or fabricate verified-purchase status. Public responses
show a non-identifying author label and `verified_purchase = true`, never
`customer_id`, order ids, or private profile data. Comments are excluded from
logs/events and pass bounded-content, PII, spam, abuse, and prohibited-content
moderation. Allowed non-public reasons are policy-coded; low score alone is
never a moderation reason.

### `catalog_product_rating_aggregate`

Stores published score count, integer score histogram, and a fixed-scale
average for a product/listing scope. It is a rebuildable projection, never a
checkout fact. Empty aggregates return `rating_count = 0` and no average.

### `storefront_listing_relation`

| Field | Rule |
|---|---|
| `source_listing_id`, `target_listing_id` | Distinct existing V2-024 listings in the same store/outlet. |
| `relation_kind` | `related` or `alternative`. |
| `source` | `operator_curated` or `deterministic_catalog_rule`. |
| `reason_code` | Safe bounded reason such as same category or brand. |
| `sort_order`, `state`, `version` | Deterministic order and lifecycle. |

Customer responses re-read each target's V2-024 visibility/orderability. A
missing or hidden target is omitted, never replaced by an unregistered item.

## HTTP Adapter Contract

All routes use V2-004 envelopes and V2-050 registration/generated clients.
Mutations require `Idempotency-Key`; version-sensitive mutations also require
`If-Match` or `expected_version`.

The existing `GET /v1/catalog/listings/{listing_id}` route remains owned and
registered by V2-024. Its row below is only an additive response-schema
amendment; V2-069 must not create a parallel handler or listing authority.

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/catalog/listings/{listing_id}` | Additively compose an optional versioned `experience` block into the existing V2-024 detail response. |
| `GET` | `/v1/catalog/listings/{listing_id}/ratings?cursor=&limit=` | Return published verified-purchase ratings and aggregate for the visible listing. |
| `POST` | `/v1/customer/orders/{order_id}/lines/{order_line_id}/rating` | Create the authenticated customer's eligible product rating. |
| `PATCH` | `/v1/customer/orders/{order_id}/lines/{order_line_id}/rating` | Update the author's rating within the edit window. |
| `PUT` | `/v1/operator/storefront/variant-groups/{variant_group_id}` | Create or replace a versioned group using existing listing ids. |
| `PUT` | `/v1/operator/storefront/listings/{listing_id}/gallery` | Publish an ordered gallery of ready/clean V2-029 references. |
| `PUT` | `/v1/operator/storefront/listings/{listing_id}/detail` | Publish versioned source-backed PDP facts. |
| `PUT` | `/v1/operator/storefront/listings/{listing_id}/relations` | Publish ordered same-store related-listing references. |
| `POST` | `/v1/operator/catalog/ratings/{rating_id}/moderation` | Publish, hide, reject, or redact rating text under audit. |

The `experience` block contains `presentation_version`, selected
`listing_id`, variant members, gallery items, detail sections, rating aggregate,
and related listing summaries. Variant/related summaries contain current
V2-024 facts and their versions; the selected listing remains the only cart
identity.

### Stable Problem Codes

- `storefront_experience.listing_not_found`
- `storefront_experience.listing_not_visible`
- `storefront_experience.variant_member_invalid`
- `storefront_experience.variant_combination_duplicate`
- `storefront_experience.media_not_ready`
- `storefront_experience.media_wrong_scope`
- `storefront_experience.media_takedown`
- `storefront_experience.fact_evidence_invalid`
- `storefront_experience.rating_not_eligible`
- `storefront_experience.rating_window_closed`
- `storefront_experience.rating_already_exists`
- `storefront_experience.rating_content_rejected`
- `storefront_experience.related_listing_invalid`
- `storefront_experience.stale_version`
- `storefront_experience.feature_disabled`

## Roles And Capabilities

| Actor | Allowed behavior |
|---|---|
| Anonymous/customer | Read published experience for customer-visible listings. |
| Authenticated customer | Submit/update only their eligible delivered order-line rating. |
| Operator | Curate groups, galleries, details, and relations for the assigned outlet under explicit capabilities. |
| Owner | Same as operator; approve source-backed regulatory presentation under protected capability. |
| Rating moderator | Moderate comment visibility; cannot alter score, author, order proof, or aggregate directly. |
| Projection worker | Rebuild rating aggregates and experience/search projections with tenant context. |
| Support | Case-bound safe diagnostics; no raw upload, provider, evidence, or private author data. |

## Domain-Owned Guards

These are V2-069 controls, not V2-048 dependencies.

| Guard | Default | Effect |
|---|---|---|
| `storefront.product_experience.reads.enabled` | Off | Enables the additive customer experience block. |
| `storefront.product_experience.authoring.enabled` | Off | Enables operator presentation mutations. |
| `storefront.product_experience.galleries.enabled` | Off | Enables published scan-clean galleries. |
| `storefront.product_experience.ratings.write_enabled` | Off | Enables eligible customer rating mutations. |
| `storefront.product_experience.ratings.public_enabled` | Off | Enables published rating text and aggregates. |
| `storefront.product_experience.related.enabled` | Off | Enables related-listing responses. |
| `storefront.product_experience.emergency_pause_writes` | Off | Stops new authoring/rating writes while preserving safe reads and recovery. |

Unknown or unreadable guard state fails closed. No guard may weaken RLS,
capabilities, evidence, media readiness, moderation, audit, idempotency, or
V2-024 revalidation.

## State Machines

Presentation aggregate:

```text
draft -> published -> hidden -> published -> archived
```

Media item safety overlay:

```text
draft -> published -> hidden
                   -> takedown
                   -> archived
```

Rating:

```text
submitted -> moderation_pending -> published
                                -> published_score_only
                                -> rejected
published -> hidden
```

Score aggregates include `published` and `published_score_only`; public comment
feeds include only `published`. Moderation never changes the submitted score.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| A group member becomes hidden or out of stock. | It is omitted or marked unavailable from fresh V2-024 facts; selecting another member cannot bypass its own checks. |
| Two listings have the same variant dimensions. | Publish rejects the duplicate combination rather than choosing nondeterministically. |
| A gallery item still points to a valid CDN path after quarantine. | V2-029 readiness/takedown state wins; V2-069 stops returning it. |
| V2-066 generates a new primary image. | The primary may update after its committed event; V2-066 still generates exactly one image and does not overwrite the rest of the gallery. |
| A nutrition claim has no approved evidence. | The fact remains absent/hidden; an AI or operator guess is forbidden. |
| A customer rates an undelivered or another customer's order line. | Eligibility fails closed and no rating is stored. |
| A moderator dislikes a low score. | The score cannot be changed or suppressed without a policy reason; all moderation is reasoned and audited. |
| A related target becomes archived. | It disappears from the response after the V2-024 visibility recheck. |
| PDP stock is stale by checkout. | PDP is a hint; cart/order creation revalidates V2-024 and may reject or cap quantity. |
| A client receives an unknown detail section. | It ignores that typed section and renders the remaining known content. |

## Verification Evidence Required

- Contract/OpenAPI/generated-client tests for the additive detail block and all
  new routes, stable errors, idempotency, and version conflicts.
- Migration, RLS, wrong-tenant/outlet, capability, audit, and worker
  tenant-context tests for every V2-069 record.
- Variant tests for duplicate dimensions, wrong scope, hidden/unpublished
  members, deterministic order, and current V2-024 price/stock projection.
- Gallery tests for scan pending, quarantined/takedown media, EXIF-safe public
  refs, wrong scope, ordering, fallback, and no raw storage/provider leakage.
- Fact-schema tests for source evidence, unsafe/unknown types, regulatory
  protection, bounded content, and old-client compatibility.
- Rating tests for delivered-order eligibility, ownership, one-per-line,
  idempotent replay, edit window, moderation, score immutability, aggregates,
  redaction, abuse limits, and privacy-safe logs.
- Relation tests for cycles, duplicates, wrong store/outlet, hidden targets,
  deterministic ordering, and non-authoritative behavior.
- Checkout E2E evidence that variant, related, rating, media, and detail data
  never bypass V2-024 listing/price/stock revalidation.
- Domain-guard and emergency-write-pause tests with safe reads and recovery.

## Definition Of Done

- One `storefrontexperience` module interface is the caller and test surface; listing, customer, operator, and search adapters contain no presentation decisions.
- Every variant member and related target resolves to a current V2-024
  `listing_id`; no parallel sellable model exists.
- Product detail composes current V2-024 authority with versioned V2-069
  presentation facts.
- Customer media uses only ready, scan-clean, metadata-stripped V2-029 public
  variants, and gallery publication preserves V2-066's one-primary boundary.
- Ratings are delivered-order verified, privacy-safe, abuse-limited, moderated,
  auditable, and aggregate-rebuildable.
- Related products are same-store, deterministic, visibility-filtered, and not
  personalized.
- Routes, capabilities, RLS, idempotency, audit, retention, OpenAPI, generated
  clients, verification evidence, and release controls are complete before any
  customer-visible guard is enabled.
- V2-024 remains unchanged and checkout continues to revalidate it.

## Foundation Usage Evidence

- Owning product/spec slice: `V2-069` rich storefront presentation.
- Foundation dependencies read: `V2-001`, `V2-004`, `V2-026`, `V2-050`, plus
  V2-024, V2-025, V2-029, V2-066, V2-003, and V2-018 boundaries.
- Foundation owner for API/runtime/RLS: `V2-004`.
- Foundation owner for auth/capability/audit: `V2-026`.
- Foundation owner for OpenAPI/generated clients: `V2-050`.
- Foundation owner for release evidence/gates: `V2-001`.
- Forbidden or deferred specs considered: V2-048 is not a dependency;
  marketplace, personalization, unscanned media, direct provider access, and
  parallel catalog authority remain excluded.
- Existing files/routes/gates extended: V2-024 listing-detail read contract,
  V2-029 safe media references, V2-004 runtime/RLS patterns, V2-026
  capabilities, and V2-050 route/client gates.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not
  applicable.
