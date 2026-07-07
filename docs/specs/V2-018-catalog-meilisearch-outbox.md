spec_id: V2-018
title: Phase 1 Postgres-First Catalog Search
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-04

# V2-018: Phase 1 Postgres-First Catalog Search

## Status

V2-018 is rewritten for one-store Postgres-first catalog search. Meilisearch is
future-only and must not be implemented unless Postgres search fails pilot needs
with evidence.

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
- Query redaction and privacy-safe analytics.
- Checkout remains authoritative: search results are hints only.

## Out Of Scope

- Meilisearch service, search outbox, index shadow table, DLQ/rebuild/alias
  machinery, direct client search tokens, provider logging canaries, global
  catalog search, recommendations, personalization, velocity analytics, and
  marketplace search.

## Dependencies And Foundation

- V2-024/V2-025 and import/publish specs provide canonical published product,
  category, listing, price, and stock rows.
- V2-003 revalidates listing/price/stock during order creation.
- V2-004 provides API envelope, RLS, request IDs, and database access patterns.
- V2-026 provides customer/staff capabilities.
- V2-050 provides generated `/v1` clients.
- Search-owned degrade/pause behavior.

## Core Data Model

| Record | Purpose |
|---|---|
| `product` | Canonical product identity from approved import/publish. |
| `category` | Storefront grouping. |
| `listing` | Store/outlet-visible sellable item with status, price, MRP, and display fields. |
| `stock_snapshot` | Current online stock display/availability for the listing. |
| `listing_search_document` | Postgres-maintained generated/searchable fields or materialized view for published listings. |
| `catalog_search_query_log` | Privacy-safe query metadata: query hash, length bucket, result count bucket, route, actor class, and safe reason. |

Search document fields may include normalized product name, brand, category path,
pack size, UOM, SKU, barcode, visibility, active state, and outlet id. They must
not include customer data, raw import rows, supplier notes, or support notes.

## API Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/catalog/search?q=&cursor=&limit=` | Customer/staff search over active published listings for the active outlet. |
| `GET` | `/v1/catalog/categories` | Category tree with listing counts for the active outlet. |
| `GET` | `/v1/catalog/categories/{category_id}/listings` | Browse category listings. |
| `GET` | `/v1/catalog/lookup/{code}` | Staff/customer-safe exact SKU/barcode lookup where authorized. |

Search response metadata:

```json
{
  "items": [],
  "cursor": null,
  "search_mode": "postgres",
  "catalog_version": "published-version",
  "degraded": false
}
```

The backend always injects store/outlet/status/visibility predicates. Clients
cannot request arbitrary SQL filters.

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Customer | Search and browse customer-visible listings for the storefront outlet. |
| Operator | Search/browse active and operator-visible listings for the outlet. |
| Picker | Lookup/search assigned-outlet listings for picking support. |
| Owner | Same as operator plus catalog status visibility through V2-013. |
| System worker | Refresh search document/materialized view after publish. |

## Search Guards

| Guard | Default | Effect |
|---|---|---|
| `catalog.search.postgres.enabled` | on | Enables Postgres search routes. |
| `catalog.search.pg_trgm.enabled` | off | Enables trigram similarity if extension is installed and tested. |
| `catalog.search.query_logging.enabled` | on | Stores redacted query metadata only. |
| `catalog.search.meilisearch.future_enabled` | off | Reserved future control; no Phase 1 implementation. |

No search guard may disable tenant/outlet filtering, visibility predicates, RLS,
or query redaction.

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

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Search returns a hidden listing. | Backend predicates/tests block hidden listings; checkout revalidation also rejects. |
| Search result is stale after stock update. | Result can display stale metadata briefly, but order creation revalidates against canonical stock. |
| Customer searches by barcode. | Exact code lookup returns only active customer-visible listing for the active outlet. |
| Picker scans a code for another outlet. | Backend denies by outlet predicate unless explicit same-tenant cross-outlet capability exists later. |
| Query contains phone number or address text. | Raw query is not logged; only hash/length bucket and safe metadata persist. |
| Postgres search is slow for pilot catalog. | Add indexes, generated tsvector, trigram extension if approved; Meilisearch remains future until evidence shows Postgres cannot meet pilot needs. |

## Verification Evidence Required

- Unit tests for filter injection, query parsing, ranking, redaction, and cursor
  behavior.
- Migration tests for generated/searchable columns or materialized view and
  indexes.
- Integration tests for published listing search, hidden listing exclusion,
  out-of-stock/display policy, category browse, and exact code lookup.
- Permission tests for customer, operator, picker, owner, wrong outlet, and
  unauthenticated access.
- Checkout stale-search E2E test proving order creation revalidates canonical
  listing/price/stock.
- Performance evidence for the pilot catalog size using Postgres search.
- `pg_trgm` evidence only if the extension is enabled.
- Search query privacy tests for logs, metrics, analytics, and audit.

## Definition Of Done

- One-store catalog search works through Postgres-backed APIs.
- Customers, operators, and pickers receive only listings allowed for their
  active outlet and capability.
- Checkout treats search results as hints and revalidates canonical records.
- Query logging is privacy-safe.
- Meilisearch and indexing/outbox machinery remain deferred unless pilot
  evidence proves Postgres search is insufficient.
