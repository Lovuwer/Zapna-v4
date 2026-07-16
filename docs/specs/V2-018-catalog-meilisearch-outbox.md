spec_id: V2-018
title: Phase 1 Postgres-First Catalog Search
status: Phase 1 reset contract with additive rich-search extension
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 reset and rich storefront search
updated_at: 2026-07-13

# V2-018: Phase 1 Postgres-First Catalog Search

## Status

V2-018 is rewritten for one-store Postgres-first catalog search. Meilisearch is
future-only and must not be implemented unless Postgres search fails pilot needs
with evidence.

The 2026-07-13 additive extension covers typed suggestions, an allowlisted
facet/filter schema, and deterministic pagination. Search remains a browsing
hint over published records and does not become catalog, price, stock, cart, or
checkout authority.

Official docs checked on 2026-07-04:

- PostgreSQL full text search: https://www.postgresql.org/docs/current/textsearch.html
- PostgreSQL `pg_trgm`: https://www.postgresql.org/docs/current/pgtrgm.html

## Purpose

Let customers and store staff find products in the published one-store catalog
using Postgres indexes and backend-enforced outlet/listing filters.

## Phase 1 Scope

- API-proxied search over published one-store listings.
- Category browse from published category/listing records.
- Exact barcode/GTIN/SKU lookup for staff and checkout helpers.
- Postgres full-text search and optional `pg_trgm` similarity for names,
  brands, categories, pack size, and SKU/barcode fields.
- Backend filtering for store, outlet, active listing, visible listing, and
  stock/display policy.
- Typed suggestions derived from published listing/category/brand dictionaries.
- Allowlisted facets, filters, and sort modes over fields present in published
  catalog projections.
- Deterministic cursor pagination bound to query, filters, sort, outlet,
  catalog version, and ranking version.
- Query redaction and privacy-safe analytics.
- Checkout remains authoritative: search results are hints only.

## Out Of Scope

- Meilisearch service, search outbox, index shadow table, DLQ/rebuild/alias
  machinery, direct client search tokens, provider logging canaries, global
  catalog search, recommendations, personalization, velocity analytics, and
  marketplace search.
- Arbitrary client-supplied SQL fields or operators, raw query retention,
  customer search profiles, personalized recent searches, sponsored ranking,
  semantic/vector search, server-side voice transcription, and filters whose
  source facts do not exist in an accepted published projection.

## Dependencies And Foundation

- V2-024/V2-025 and import/publish specs provide canonical published product,
  category, listing, price, and stock rows.
- V2-068 provides the rebuildable transactional available-to-sell projection
  once stock commitments are enabled. Search must fail availability closed when
  that projection is stale or unavailable; it cannot fall back to imported
  on-hand as if committed units were sellable.
- V2-003 revalidates listing/price/stock during order creation.
- V2-004 provides API envelope, RLS, request IDs, and database access patterns.
- V2-026 provides customer/staff capabilities.
- V2-050 provides generated `/v1` clients.
- V2-069 may optionally provide published rating aggregates for an allowlisted
  rating facet. Absence or staleness disables that facet rather than inventing
  values or changing base search availability.
- Search-owned degrade/pause behavior.

## Core Data Model

| Record | Purpose |
|---|---|
| `product` | Canonical product identity from approved import/publish. |
| `category` | Storefront grouping. |
| `listing` | Store/outlet-visible sellable item with status, price, MRP, and display fields. |
| `stock_snapshot` | V2-024 canonical published stock row and version. |
| `available_to_sell_search_projection` | Rebuildable V2-068 quantity/state/version/freshness used only for search display and facets. |
| `listing_search_document` | Postgres-maintained generated/searchable fields or materialized view for published listings. |
| `catalog_search_dictionary_entry` | Rebuildable typed suggestion entry for a published query completion, category, brand, or listing. |
| `catalog_search_schema_version` | Versioned allowlist of filter keys, value types, operators, sort modes, and facet presentation metadata. |
| `catalog_search_query_log` | Privacy-safe query metadata: query hash, length bucket, result count bucket, route, actor class, and safe reason. |

Search document fields may include normalized product name, brand, category path,
pack size, UOM, SKU, barcode, visibility, active state, and outlet id. They must
not include customer data, raw import rows, supplier notes, or support notes.

Suggestion dictionary entries are projections, not authored catalog facts.
They must point to current published entities and are removed when their source
is hidden, archived, or no longer visible in the outlet.

## API Contract

V2-024 remains the route and response authority for its existing
`GET /v1/catalog/categories` contract. The row below is an additive browse
projection amendment consumed by V2-018 filtering; it does not register a
second handler or transfer category authority.

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/catalog/search?q=&cursor=&limit=` | Customer/staff search over active published listings for the active outlet. |
| `GET` | `/v1/catalog/search/suggestions?q=&limit=` | Ordered typed suggestions from the active outlet's published catalog. |
| `GET` | `/v1/catalog/categories` | Category tree with listing counts for the active outlet. |
| `GET` | `/v1/catalog/categories/{category_id}/listings?cursor=&limit=` | Browse category listings with the same allowlisted sort/filter/facet contract. |
| `POST` | `/v1/catalog/lookup` | Bounded authenticated exact SKU/barcode lookup with the code in the request body. |

Search response metadata:

```json
{
  "items": [],
  "cursor": null,
  "has_more": false,
  "facets": [],
  "applied_filters": {},
  "filter_schema_version": "search-filter-v1",
  "ranking_version": "postgres-rank-v1",
  "availability_version": "stock-account-version",
  "availability_as_of": "server-timestamp",
  "search_mode": "postgres",
  "catalog_version": "published-version",
  "degraded": false
}
```

The backend always injects store/outlet/status/visibility predicates. Clients
cannot request arbitrary SQL filters.

### Typed Suggestions

The suggestions response contains an ordered list with these allowlisted kinds:

| Kind | Required reference | Rule |
|---|---|---|
| `query_completion` | Normalized completion text | Derived from current published catalog vocabulary or a reviewed safe dictionary. |
| `category` | `category_id` | Category must be active and visible in the current outlet. |
| `brand` | Normalized brand value | Must occur on at least one visible published listing in the current outlet. |
| `listing` | `listing_id` | Listing must pass the same visibility predicates as search results. |

Each item returns `kind`, customer-safe display text, optional completion text,
the typed reference, and a bounded reason code. Suggestions never return a raw
provider value, raw historical query, another customer's term, or a hidden
entity. Customer-local recent searches remain on device and are not uploaded.
Exact SKU/barcode suggestions are returned only to actor classes allowed to use
that exact-code field.

Suggestion ordering is deterministic for a fixed outlet, normalized query,
catalog version, and ranking version. Prefix/name similarity is followed by
normalized display text and the typed entity id as stable tie-breakers.

### Allowlisted Facets, Filters, And Sort

The server publishes a versioned filter schema. Unknown keys, operators, value
types, or stale schema versions fail with a stable error; they are never ignored
silently or interpolated into SQL.

| Filter/facet | Accepted form | Source authority |
|---|---|---|
| `category_id` | One or more opaque ids | Visible V2-024 category/listing projection. |
| `brand` | One or more exact normalized values returned by the schema | Published product projection. |
| `unit_of_measure` | One or more controlled unit codes | Published product projection. |
| `in_stock` | Boolean | Current rebuildable V2-068 available-to-sell projection mirrored against the V2-024 stock row; stale/absent is unavailable and checkout still revalidates. |
| `min_price_paise`, `max_price_paise` | Bounded non-negative integers | Current published selling price in integer paise. |
| `discounted` | Boolean | Derived only from current `selling_price_paise < mrp_paise`; not a promotion claim. |
| `minimum_rating` | Registered fixed-scale threshold | Optional current V2-069 published aggregate; unavailable when that projection is absent/stale. |

Initial sort modes are `relevance`, `price_asc`, `price_desc`, and `name_asc`.
`relevance` requires a non-empty query. Every mode ends with normalized listing
name and `listing_id` tie-breakers. Facet counts are computed only from the same
tenant/outlet/visibility-constrained result set; they never count hidden or
wrong-outlet rows. Expensive combinations have bounded values, result windows,
execution time, and response sizes.

### Deterministic Cursor Contract

The opaque authenticated cursor binds:

- tenant/store/outlet and actor visibility class;
- normalized query hash, canonical filter values, and sort mode;
- filter schema, ranking, and published catalog versions;
- last sort/rank values and `listing_id` tie-breaker;
- expiry and key version.

Changing any bound request input rejects the cursor. A catalog/ranking/filter
version change returns `catalog_search.cursor_stale` with a safe restart action.
The server does not silently continue against a different snapshot or accept a
caller-edited cursor. A replay with unchanged inputs returns the same next page
while the bound versions remain available.

### Stable Problem Codes

- `catalog_search.query_invalid`
- `catalog_search.query_too_long`
- `catalog_search.filter_unsupported`
- `catalog_search.filter_value_invalid`
- `catalog_search.filter_schema_stale`
- `catalog_search.sort_unsupported`
- `catalog_search.cursor_invalid`
- `catalog_search.cursor_stale`
- `catalog_search.suggestions_disabled`
- `catalog_search.facets_disabled`
- `catalog_search.availability_stale`
- `catalog_search.feature_disabled`

### Privacy-Safe Query Handling

- Normalize and execute the bounded raw query in request memory only.
- Do not place raw queries, completions, barcode/SKU values, or filter values in
  logs, traces, metrics, audit records, events, crash reports, or support ids.
- Access logs and edge diagnostics record route templates without query strings
  or request bodies. Exact code lookup uses the bounded POST body so a raw code
  never appears in a URL path; route-specific redaction is verified before
  enablement.
- If aggregate analytics are enabled, persist only a rotating-key HMAC,
  length/result buckets, route, actor class, safe reason, and coarse time
  bucket. An unkeyed hash is forbidden because common queries are guessable.
- Reject control characters, invalid encoding, and overlong input before query
  construction; parameterized SQL and an allowlisted parser are mandatory.
- Never train, personalize, or produce suggestions from customer query logs
  under this spec.

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Customer | Search and browse customer-visible listings for the storefront outlet. |
| Operator | Search/browse active and operator-visible listings for the outlet. |
| Picker | Lookup/search assigned-outlet listings for picking support. |
| Owner | Same as operator plus catalog status visibility through V2-013. |
| System worker | Refresh search document/materialized view after publish. |

Customers may use public storefront search where the accepted storefront
session contract permits it. Staff-only fields, suggestion kinds, and hidden
records remain capability-filtered. Support has no raw-query access.

## Search Guards

These are V2-018 domain-owned guards, not V2-048 dependencies.

| Guard | Default | Effect |
|---|---|---|
| `catalog.search.postgres.enabled` | on | Enables Postgres search routes. |
| `catalog.search.pg_trgm.enabled` | off | Enables trigram similarity if extension is installed and tested. |
| `catalog.search.query_logging.enabled` | on | Stores redacted query metadata only. |
| `catalog.search.suggestions.enabled` | off | Enables typed suggestion reads. |
| `catalog.search.facets.enabled` | off | Enables allowlisted facet counts and schema metadata. |
| `catalog.search.advanced_filters.enabled` | off | Enables advanced allowlisted filter combinations. |
| `catalog.search.meilisearch.future_enabled` | off | Reserved future control; no Phase 1 implementation. |

No search guard may disable tenant/outlet filtering, visibility predicates, RLS,
query redaction, cursor authentication, filter allowlisting, or checkout
revalidation. Unknown or unreadable guard state fails closed for the guarded
capability while base published catalog reads remain independently controlled.

## State Machine

Search document lifecycle:

```text
not_built
-> current
-> stale
-> refreshing
-> current
```

Rules:

- Published catalog changes mark search document stale or refresh it in the same
  publish transaction when practical.
- Search may serve stale-but-published listing data only as a browsing hint.
- Checkout revalidates listing, price, stock, and visibility from canonical
  records before order creation.

Suggestion dictionary lifecycle follows the same source publication:

```text
not_built -> current -> stale -> rebuilding -> current
```

A stale dictionary may serve only references that pass a fresh V2-024
visibility recheck. If that cannot be guaranteed, suggestions fail closed while
normal search remains available.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Search returns a hidden listing. | Backend predicates/tests block hidden listings; checkout revalidation also rejects. |
| All imported units are committed to active orders. | V2-068 available-to-sell reports unavailable, so search result/facet cannot claim in stock. |
| Availability projection is stale after stock update. | Search hides the in-stock claim and returns `catalog_search.availability_stale`; checkout still revalidates. |
| Customer searches by barcode. | Bounded POST-body lookup returns only an active customer-visible listing for the active outlet; access logs contain no code. |
| Picker scans a code for another outlet. | Backend denies by outlet predicate unless explicit same-tenant cross-outlet capability exists later. |
| Query contains phone number or address text. | Raw query is not logged; only hash/length bucket and safe metadata persist. |
| Postgres search is slow for pilot catalog. | Add indexes, generated tsvector, trigram extension if approved; Meilisearch remains future until evidence shows Postgres cannot meet pilot needs. |
| A customer edits a cursor or reuses it with different filters. | Cursor authentication/binding fails with `catalog_search.cursor_invalid`; no page is returned. |
| Catalog publish occurs between result pages. | The old cursor returns `catalog_search.cursor_stale` and a restart action rather than mixing versions. |
| A facet would count a hidden listing. | Facets use the same injected visibility predicates as results, so the listing contributes neither an item nor a count. |
| A caller sends an unknown filter/operator. | The request fails with `catalog_search.filter_unsupported`; SQL is never built from the caller's key. |
| Rating projection is unavailable. | Rating filter/facet is omitted from the schema and attempts to use it fail; base search remains available. |
| A suggestion dictionary is stale after a listing is hidden. | Fresh visibility recheck omits the listing; if recheck is unavailable, suggestions fail closed. |
| Two listings have identical rank and name. | `listing_id` is the final stable tie-breaker, preventing nondeterministic page boundaries. |

## Verification Evidence Required

- Unit tests for filter injection, query parsing, ranking, redaction, and cursor
  behavior.
- Unit/property tests for canonical filter serialization, cursor signing and
  binding, stable tie-breakers, tampering, expiry, stale versions, and replay.
- Migration tests for generated/searchable columns or materialized view and
  indexes.
- Integration tests for published listing search, hidden listing exclusion,
  V2-068 committed-stock/out-of-stock/stale-projection policy, category browse,
  and POST-body exact code lookup with edge/access-log redaction.
- Suggestion tests for every kind, minimum query length, deterministic order,
  stale/hidden source removal, staff-only code fields, and degraded fallback.
- Facet/filter tests for allowlisted combinations, schema-version mismatch,
  unknown keys/operators, value bounds, visibility-safe counts, optional rating
  projection absence, and query cost/response limits.
- Permission tests for customer, operator, picker, owner, wrong outlet, and
  unauthenticated access.
- Checkout stale-search E2E test proving order creation revalidates canonical
  listing/price/stock.
- Performance evidence for the pilot catalog size using Postgres search.
- `pg_trgm` evidence only if the extension is enabled.
- Search query privacy tests for logs, metrics, analytics, and audit.
- Hostile-query evidence for invalid encoding, control characters, overlong
  input, SQL metacharacters, HMAC rotation, and absence of raw values from
  telemetry/support artifacts.
- OpenAPI/generated-client and compatibility evidence for suggestions,
  facets, filters, sorts, cursors, and stable problem codes.
- Domain-guard tests proving suggestions/facets/advanced filters can fail
  closed independently without enabling Meilisearch or weakening base search.

## Definition Of Done

- One-store catalog search works through Postgres-backed APIs.
- Customers, operators, and pickers receive only listings allowed for their
  active outlet and capability.
- Checkout treats search results as hints and revalidates canonical records.
- Query logging is privacy-safe.
- Typed suggestions expose only current authorized published entities and use
  deterministic ordering.
- Facets, filters, and sort modes are versioned, allowlisted, bounded, and use
  the same tenant/outlet/visibility predicates as result rows.
- Cursors are opaque, authenticated, request-bound, version-bound, and
  deterministic for the retained catalog snapshot.
- Meilisearch and indexing/outbox machinery remain deferred unless pilot
  evidence proves Postgres search is insufficient.

## Foundation Usage Evidence

- Owning product/spec slice: `V2-018` Postgres-first search and rich-search
  extension.
- Foundation dependencies read: `V2-001`, `V2-004`, `V2-026`, `V2-050`, plus
  V2-024/V2-025 catalog authority and optional V2-069 rating projection.
- Foundation owner for API/runtime/RLS: `V2-004`.
- Foundation owner for auth/capability/audit: `V2-026`.
- Foundation owner for OpenAPI/generated clients: `V2-050`.
- Foundation owner for release evidence/gates: `V2-001`.
- Forbidden or deferred specs considered: V2-048 is not a dependency;
  Meilisearch, personalization, arbitrary filters, raw-query retention, and
  direct client search remain excluded.
- Existing files/routes/gates extended: V2-018 Postgres search routes and
  projection lifecycle, V2-004 runtime/RLS patterns, V2-026 capabilities, and
  V2-050 route/client compatibility gates.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not
  applicable.
