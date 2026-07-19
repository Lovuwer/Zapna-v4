spec_id: V2-018
title: Phase 1 PostgreSQL Catalog Search
status: Phase 1 reset contract
production_readiness: Not self-approved; requires verification
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-018: Phase 1 PostgreSQL Catalog Search

## Scope

Use the existing Postgres catalog/read projection for one-outlet customer search
by approved name, brand, category, pack, and safe aliases. Only active,
customer-visible, in-scope listings are returned.

Search results consume V2-024 listing/price/stock/image facts and never become a
checkout authority. V2-068 revalidates everything.

## Deferred

Meilisearch service, search outbox/indexer, voice search, barcode scanning,
behavioral ranking, personalization, sponsored ranking, recommendations ML,
multi-outlet sharding, and raw-query analytics.

## Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/customer/catalog/search?q=&category=&cursor=` | Bounded one-outlet search. |

- Query length/character/rate limits apply.
- Ranking is deterministic: exact/prefix approved text, availability, then
  operator/catalog order and stable ID tie-break.
- Raw queries are absent from logs/metrics/analytics.

## Verification Evidence Required

- Visibility/outlet/category/availability and deterministic ranking tests.
- Query abuse/rate and PII-log-scrub tests.
- Proof no Meilisearch runtime/outbox dependency is required.

## Definition Of Done

- Postgres search supports the launch catalog.
- No external search service, voice, or personalization system is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-018 catalog search.
- Uses V2-024 published projection and V2-004 query/RLS patterns.
- Forbidden/deferred: Meilisearch service, voice, barcode customer search,
  personalization, behavioral analytics, and V2-048.
- New foundation introduced: No.
