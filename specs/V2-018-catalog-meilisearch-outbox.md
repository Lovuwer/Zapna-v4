spec_id: V2-018
title: V2-018: Catalog Search and Meilisearch Indexing Contract
contract_status: Not Eligible for Engineering Start
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-018-catalog-meilisearch-outbox.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-018: Catalog Search and Meilisearch Indexing Contract

## Status

Not eligible for engineering start. V2-018 may proceed only after the upstream contract gate and the `BLOCKED DECISION` items in this file are resolved with evidence. Production enablement remains blocked until the rollout gates, privacy logging proof, and acceptance criteria below pass.

This file is the repaired implementation contract for the storefront catalog search mirror. It replaces the generic V2-018 scaffold. Old spec 18 is evidence only. Do not label this spec production-ready while the blocked decisions remain open.

## Owner

Commerce platform owner, with implementation ownership split across Storefront API, catalog data model, platform SRE, and QA.

## Summary

V2-018 defines how catalog source rows become tenant and outlet scoped search documents in Meilisearch, how storefront and staff clients query those documents through the Storefront API, and how the platform detects and repairs indexing lag or document divergence.

The source of truth remains Postgres catalog and inventory tables owned by V2-024 and checkout contracts owned by V2-003, V2-039, and V2-012. Meilisearch is a search and browse accelerator only. It cannot authorize checkout, reserve stock, price a cart, select a fulfillment outlet, or decide tax.

## Problem

Customers, pickers, and POS users need fast catalog search, category browsing, and barcode lookup. The previous spec contained useful details, but it left important production questions unresolved:

- Whether customer search could expose global documents or cross-tenant listings.
- How outlet filtering works when the MVP starts with one outlet but later supports multi-outlet tenants.
- Whether stale Meilisearch data can influence checkout.
- How index event schemas, replay, compaction, rebuilds, and DLQ recovery are versioned.
- How raw search queries, catalog payloads, and diagnostic logs avoid becoming a PII sink.
- What tests, metrics, alerts, flags, and rollback steps prove the mirror is safe.

## Goals

- Index only sellable listing projections that are scoped by `tenant_id` and `outlet_id`.
- Provide API-proxied search, category browse, GTIN lookup, index status, rebuild, and DLQ replay contracts.
- Enforce tenant and outlet filters on every search request before calling Meilisearch.
- Make search freshness measurable and repairable without blocking checkout.
- Make outbox events versioned, idempotent, replayable, and compatible with V2-051.
- Define privacy-safe logs, traces, metrics, and search analytics.
- Provide migration, rebuild, rollout, and rollback plans that do not lose source changes.

## Non-Goals

- Catalog source data ownership. V2-024 owns `master_product`, `master_product_gtin`, `brand`, `category`, `store_listing`, stock/listing version fields, and tenant catalog constraints.
- Catalog ingestion, moderation, deduplication, and global merge approval. V2-025 owns those flows.
- Checkout pricing, stock reservation, tax, discounts, and order confirmation. V2-003, V2-012, V2-039, V2-040, and V2-056 own those flows.
- ONDC catalog behavior. V2-031 remains legally and commercially gated.
- Direct client access to Meilisearch tenant tokens. This spec defaults to API-proxied search. Direct-to-Meilisearch can be added only by a separate security-approved change.
- Full recommendation, personalization, velocity analytics, and reorder hints. V2-047 owns analytics and recommendations.

## Users and Personas

| Persona | Need | Scope in this spec |
|---|---|---|
| Customer | Search and browse products for the selected storefront outlet. | `GET /v1/catalog/search` and category browse. |
| Picker | Scan GTIN or barcode evidence for an assigned outlet. | `GET /v1/catalog/gtin/{gtin}` with outlet-scoped permission. |
| POS/cashier operator | Look up sellable catalog listing by GTIN for the active outlet. | Same GTIN contract, staff token only. |
| Store operator or owner | Verify index health for their tenant/outlet and know when search is stale. | Read-only index status for own tenant/outlet. |
| Platform SRE/catalog admin | Rebuild, replay, pause, or repair indexing. | Admin endpoints with reason, audit, and step-up. |
| System worker | Drain outbox rows, rebuild indexes, compact backlog, and reconcile document divergence. | Worker contracts and service permissions. |

## Assumptions

- V2-004 provides Storefront API auth, OpenAPI 3.1 generation, error envelope, request IDs, RLS, `withTenant()`, background queue infrastructure, and idempotency storage.
- V2-024 provides canonical catalog tables and source version columns. This spec standardizes on `master_product`, `master_product_gtin`, `brand`, `category`, and `store_listing`.
- Each sellable listing has exactly one `tenant_id` and one `outlet_id`. In single-outlet MVP tenants, `outlet_id` is the primary outlet id seeded by the catalog model or compatibility migration.
- Meilisearch is reachable only from backend services and platform operations tooling. Customer, Expo, web, picker, POS, and operator clients call the Storefront API.
- Search relevance, synonyms, and language coverage are versioned configuration. V2-041 may later expand locale content, but this spec must support English and Malayalam fields from day one if the source rows contain them.

## Dependencies

### Upstream

| Spec/system | Required contract |
|---|---|
| V2-004 Storefront API base | Auth, RLS, `withTenant()`, OpenAPI, error envelope, idempotency, queues, Redis, and service tokens. |
| V2-024 Universal catalog data model | Canonical catalog tables, listing status, price display fields, active GTINs, category path fields, source version columns, and `outlet_id` compatibility. |
| V2-048 Feature flags | Server-side flag evaluation and audited flag changes for rollout and rollback. |
| V2-050 API versioning | Stable `/v1` namespace, cursor contract, generated TypeScript clients, and problem-code compatibility. |
| V2-051 Outbox event schema registry | Event type/version registry, schema compatibility checks, and event PII classification. |
| V2-052 Audit retention | Retention class and immutable audit rows for admin rebuild/replay actions. |
| Meilisearch | Provisioned index host, admin key only in backend secret store, task API access, and tenant token capability disabled unless separately approved. |

Implementation gate:

- Each upstream contract above is `required_unverified` for this repaired spec until its owner publishes an engineering-start-eligible contract and fixture set.
- Engineering may prepare local schema drafts and test fixtures, but must not merge V2-018 implementation code that depends on upstream behavior until the owning spec or platform owner supplies evidence for the required contract.
- The release owner must record the evidence links in the V2-018 launch checklist before any rollout flag can be enabled outside a developer environment.

### Downstream

| Consumer | Uses |
|---|---|
| V2-010 Customer Expo app | Generated search/category API hooks and stale-search metadata. |
| V2-016 Picker Expo app | GTIN lookup and barcode validation handoff. |
| V2-025 Catalog ingestion/moderation | Outbox source-change production and global merge fan-out. |
| V2-039 Pricing/promotions | Search price display is a hint only; checkout pricing revalidates. |
| V2-041 Localization | Locale fields and synonym configuration. |
| V2-046 Restricted SKUs | Future filters for restricted visibility; default v1 hides unsupported restricted items. |
| V2-047 SKU velocity/reorder hints | Uses catalog versions and search projection, but not customer search logs with raw query text. |
| V2-056 GST rate change | Tax/slab catalog changes enqueue reindex events but checkout tax remains authoritative outside search. |
| V2-059 Substitution/cold chain | Search can expose substitution-family hints only after V2-059 owns policy. |
| V2-062 Multi-outlet routing | May expand outlet model; this spec already requires outlet-scoped index documents. |

## OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | Tenant/outlet-scoped catalog search projection, indexing worker, task polling, rebuild/reconcile, DLQ replay, and fallback search. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports reviewed Meilisearch, meilisearch-go, instant-meilisearch, and Bleve. |
| Candidates | Use Meilisearch CE as a default-off sidecar/service after version and logging evidence. Use meilisearch-go only inside a Zapna `SearchProvider` adapter. Reject/defer instant-meilisearch because MVP search is API-proxied only. Keep Bleve test-only/deferred; production fallback remains Postgres. |
| Fork/adapt/build decision | Build Zapna-owned outbox, shadow table, document builder, API routes, fallback semantics, and reconciliation internally. Use Meilisearch CE as a non-authoritative projection engine only. |
| Reason for rejecting candidates | Direct client-to-Meilisearch, tenant tokens, raw query logging, and search-result authority conflict with MVP privacy and checkout/canonical authority boundaries. |
| License/legal/security approval | Required before staging/production enablement: CE/version selection, license review, provider/logging review, security review, privacy review, secret handling, backup/snapshot policy, support-bundle policy, and SRE approval. |
| Provenance/dependency/SBOM scan requirements | Meilisearch deployment artifact and meilisearch-go dependency must be pinned, SBOM-scanned, vulnerability-scanned, license-scanned, and recorded in release evidence. |
| Abstraction boundary/wrapper requirement | SDK calls are allowed only through `catalog/search/provider`. Storefront, operator, picker, POS, and customer clients call Zapna APIs only. |
| Rollback/replace plan | Disable `catalog.search.meilisearch_enabled`, keep Postgres fallback enabled, pause drain if necessary, preserve outbox/shadow rows, and rebuild or swap provider behind `SearchProvider`. |
| Test fixture/adaptation plan | Tests must cover tenant/outlet filter injection, source-version rebuilds, alias swap, task polling, DLQ replay, Postgres fallback, stale-search checkout revalidation, raw query redaction, provider-log canary, and Meilisearch outage. |
| Owner approval evidence | Commerce platform owner, Storefront API owner, V2-024/V2-025/V2-051 owners, security, privacy, SRE/release, and support owner approval are required before production use. |

## Domain Invariants

- A customer-facing search document must contain `tenant_id` and `outlet_id`. Documents with either field missing are never inserted into the customer search index.
- The active Meilisearch index stores sellable listing documents, not global master-only products.
- Meilisearch result sets are not checkout authority. Checkout preview and confirm must reload listing, stock, price, tax, MRP, substitution policy, and outlet state from authoritative services.
- Search filters are server-built. Clients may request filters, but the API always adds tenant, outlet, visibility, status, and capability predicates.
- Staff from outlet A cannot search or GTIN-lookup outlet B unless their token carries an explicit cross-outlet capability for the same tenant.
- Outbox payloads carry source identifiers and versions. Workers rebuild documents by reloading source rows; they do not trust stale full documents embedded in queue payloads.
- All event schemas are versioned and additive-only except through an explicit new event version.
- Worker replay is safe after a crash between a Meilisearch task submission and Postgres marking an outbox row processed.
- Index lag is observable per tenant and outlet. A lagging index degrades browse quality but cannot authorize money, stock, or fulfillment decisions.
- Search query text is treated as user-provided potentially sensitive data and is not logged raw.
- Feature flags can pause capture, drain, API-backed Meilisearch search, rebuilds, and DLQ replay. No flag can disable tenant/outlet filtering, RLS, audit, or PII redaction.

## Data Model

### `catalog_index_outbox`

Transactional source-change queue for indexing.

| Column | Type | Required | Notes |
|---|---|---:|---|
| `id` | `BIGSERIAL` | yes | Worker claim order. |
| `event_id` | `UUID` | yes | UUIDv7, unique. |
| `event_type` | `TEXT` | yes | One of the event names in Event Versioning. |
| `schema_version` | `INT` | yes | V2-051 event schema version. Starts at `1`. |
| `tenant_id` | `UUID` | conditional | Required for `store_listing`, `stock_level`, tenant rebuild, and outlet rebuild events. Null only for global source changes that fan out to tenant listings. |
| `outlet_id` | `UUID` | conditional | Required when `tenant_id` is required, except tenant-wide rebuild markers. |
| `entity_type` | `TEXT` | yes | `master_product`, `brand`, `category`, `master_product_gtin`, `store_listing`, `stock_level`, `index_settings`, `rebuild_marker`. |
| `entity_id` | `TEXT` | yes | Source primary key or deterministic marker id. |
| `operation` | `TEXT` | yes | `upsert`, `delete`, `settings_update`, `rebuild_requested`, `compact_marker`. |
| `source_version` | `BIGINT` | yes | Monotonic version from the source row or rebuild generation. |
| `dedupe_key` | `TEXT` | yes | Stable logical key: `<event_type>:<schema_version>:<tenant_id>:<outlet_id>:<entity_type>:<entity_id>:<source_version>:<operation>`. |
| `payload` | `JSONB` | yes | Minimal identifiers only. Product names, prices, raw query strings, customer data, and internal notes are forbidden. |
| `state` | `TEXT` | yes | State machine below. |
| `available_at` | `TIMESTAMPTZ` | yes | Retry scheduling. |
| `attempts` | `INT` | yes | Starts at `0`. |
| `locked_by` | `TEXT` | no | Worker identity. |
| `locked_until` | `TIMESTAMPTZ` | no | Claim lease. |
| `meilisearch_task_uid` | `TEXT` | no | Last submitted task. |
| `last_error_code` | `TEXT` | no | Stable safe code. |
| `last_error_safe` | `TEXT` | no | Redacted message, max 512 bytes. |
| `created_at` | `TIMESTAMPTZ` | yes | Source transaction time. |
| `processed_at` | `TIMESTAMPTZ` | no | Set only after Meilisearch task success is confirmed or row is superseded by a newer source version. |

Constraints and indexes:

- `UNIQUE(event_id)`.
- `UNIQUE(dedupe_key)`.
- `CHECK(state IN ('pending','claimed','waiting_task','retry_wait','processed','superseded','dlq'))`.
- `CHECK(attempts >= 0 AND attempts <= 12)`.
- Partial worker index: `(available_at, id) WHERE state IN ('pending','retry_wait')`.
- Backlog index: `(tenant_id, outlet_id, state, created_at)`.
- Entity compaction index: `(tenant_id, outlet_id, entity_type, entity_id, source_version DESC)`.

### `catalog_index_outbox_dlq`

Dead-letter copy for poison rows. It contains every column from `catalog_index_outbox` plus:

| Column | Type | Notes |
|---|---|---|
| `routed_at` | `TIMESTAMPTZ` | Time row entered DLQ. |
| `route_reason` | `TEXT` | `max_attempts`, `unknown_version`, `document_build_failed`, `meilisearch_rejected`, `tenant_scope_invalid`, `operator_replay_failed`. |
| `replay_count` | `INT` | Starts at `0`. |
| `last_replayed_by` | `UUID` | Admin actor, null for automated replay. |
| `last_replay_reason` | `TEXT` | Required for manual replay. |

### `catalog_index_document_shadow`

Backend-owned record of what should exist in Meilisearch.

| Column | Type | Notes |
|---|---|
| `document_id` | `TEXT` | Primary key: `<tenant_id>:<outlet_id>:<listing_id>`. |
| `tenant_id` | `UUID` | Required. |
| `outlet_id` | `UUID` | Required. |
| `listing_id` | `UUID` | Required. |
| `master_product_id` | `UUID` | Required. |
| `source_versions` | `JSONB` | Required version vector confirmed in the index. Keys exactly match the Meilisearch document: `master_product`, `brand`, `category`, `gtin`, `store_listing`, and `stock_level`; values are non-negative `BIGINT` source versions. |
| `source_version_hash` | `TEXT` | SHA-256 of canonical sorted `source_versions`; used for fast equality checks and cursor-safe reconcile comparisons. |
| `document_hash` | `TEXT` | SHA-256 of canonical Meilisearch document JSON. |
| `meilisearch_task_uid` | `TEXT` | Last successful task. |
| `last_indexed_at` | `TIMESTAMPTZ` | Used for freshness metrics. |
| `last_seen_in_rebuild_run_id` | `UUID` | Used to delete discontinued docs safely. |
| `deleted_at` | `TIMESTAMPTZ` | Tombstone for deleted or hidden listings. |

Constraints:

- Primary key `(document_id)`.
- `UNIQUE(tenant_id, outlet_id, listing_id)`.
- `CHECK(source_versions ? 'master_product' AND source_versions ? 'brand' AND source_versions ? 'category' AND source_versions ? 'gtin' AND source_versions ? 'store_listing' AND source_versions ? 'stock_level')`.
- Index `(tenant_id, outlet_id, last_indexed_at DESC)`.
- Index `(tenant_id, outlet_id, deleted_at)`.
- Index `(tenant_id, outlet_id, source_version_hash)`.

Version-vector comparison:

- The document builder computes `source_versions` by reloading canonical source rows in one tenant context and writes the identical object to Meilisearch and `catalog_index_document_shadow`.
- A shadow row is current only when every source key equals the current source version and `document_hash` equals the rebuilt canonical document hash.
- A source key greater than the shadow value means stale; a source key lower than shadow means the source row was deleted, hidden, or rewound and must be handled as a delete/rebuild anomaly.
- Rebuild, reconcile, freshness, and DLQ replay must compare the full `source_versions` vector. A single scalar source version is forbidden for multi-source search documents.

### `catalog_index_rebuild_run`

Tracks rebuilds and schema migrations.

| Column | Type | Notes |
|---|---|
| `rebuild_run_id` | `UUID` | Primary key. |
| `scope` | `TEXT` | `outlet`, `tenant`, `all_tenants`, `schema`, `settings`. |
| `tenant_id` | `UUID` | Required for `outlet` and `tenant`. |
| `outlet_id` | `UUID` | Required for `outlet`. |
| `target_index_name` | `TEXT` | Concrete index for blue/green schema rebuilds. |
| `state` | `TEXT` | State machine below. |
| `cursor` | `JSONB` | Stable pagination cursor; offset pagination is forbidden for source rebuilds. |
| `reason` | `TEXT` | Required for manual runs. |
| `initiated_by_actor_id` | `UUID` | Null for automated repair. |
| `source_schema_version` | `INT` | Expected source projection version. |
| `documents_seen` | `BIGINT` | Count. |
| `documents_upserted` | `BIGINT` | Count. |
| `documents_deleted` | `BIGINT` | Count. |
| `documents_failed` | `BIGINT` | Count. |
| `expected_source_count` | `BIGINT` | Deterministic source count for the rebuild scope. |
| `expected_shadow_count` | `BIGINT` | Count of non-deleted shadow rows expected after validation. |
| `meilisearch_document_count` | `BIGINT` | Count returned from the target Meilisearch index for the same scope. |
| `orphan_count` | `BIGINT` | Count of indexed documents that fail source lookup. Must be `0` before alias swap or run completion. |
| `sample_checked` | `BIGINT` | Number of deterministic sample documents hash-compared to source. |
| `validation_report` | `JSONB` | Count queries, Meilisearch filters, sample seed, mismatch ids hashed, task ids, and pass/fail evidence. |
| `abort_reason` | `TEXT` | Safe code when validation aborts. |
| `started_at` | `TIMESTAMPTZ` | Start time. |
| `completed_at` | `TIMESTAMPTZ` | End time. |

### `catalog_search_synonym_set`

Versioned synonym settings applied to Meilisearch.

| Column | Type | Notes |
|---|---|
| `synonym_set_id` | `UUID` | Primary key. |
| `version` | `INT` | Monotonic. |
| `locale` | `TEXT` | `en`, `ml`, or future V2-041 locale code. |
| `synonyms_json` | `JSONB` | Meilisearch-compatible synonym map. |
| `source` | `TEXT` | `repository`, `admin_import`, `localization_publish`. |
| `approved_by_actor_id` | `UUID` | Required for admin imports. |
| `created_at` | `TIMESTAMPTZ` | Time. |
| `applied_at` | `TIMESTAMPTZ` | Time settings task succeeded. |

## Meilisearch Index Contract

### Indexes and aliases

- Concrete index naming: `catalog_listings_v<schema_version>_<yyyymmddhhmm>`.
- Active alias: `catalog_listings_active`.
- API code reads only from `catalog_listings_active`.
- Blue/green schema rebuilds write a new concrete index, validate it, then atomically move the alias.
- Tenant or outlet repairs update documents in the active index. They must never change index settings.

### Rebuild, reconcile, and alias validation

Every rebuild, reconcile repair, alias swap, and orphan delete records its validation evidence in `catalog_index_rebuild_run.validation_report` or the corresponding audit row. Validation is deterministic and fail-closed.

Source count query:

```sql
SELECT count(*) AS expected_source_count
FROM store_listing sl
JOIN master_product mp ON mp.id = sl.master_product_id
LEFT JOIN brand b ON b.id = mp.brand_id
LEFT JOIN category c ON c.id = sl.category_id
WHERE sl.tenant_id = :tenant_id
  AND (:outlet_id IS NULL OR sl.outlet_id = :outlet_id)
  AND sl.status = 'active'
  AND sl.is_visible = true
  AND sl.is_sellable = true
  AND sl.restricted_sale_state <> 'blocked';
```

For `all_tenants` schema rebuilds, the same predicate is run without tenant/outlet bind values by a service account that is authorized for catalog projection reads only; the validation report stores the query name, not raw SQL with secrets.

Shadow count query:

```sql
SELECT count(*) AS expected_shadow_count
FROM catalog_index_document_shadow
WHERE (:tenant_id IS NULL OR tenant_id = :tenant_id)
  AND (:outlet_id IS NULL OR outlet_id = :outlet_id)
  AND deleted_at IS NULL;
```

Meilisearch count query:

- Query the target concrete index with `limit=0` and the exact server-built filter for the rebuild scope.
- For a tenant rebuild the filter is `tenant_id = <tenant_id>`.
- For an outlet rebuild the filter is `tenant_id = <tenant_id> AND outlet_id = <outlet_id>`.
- For a schema rebuild the filter is empty only on the new concrete index before it is aliased; active-index delete operations must never use an empty filter.

Pass/fail criteria:

- `expected_source_count`, `expected_shadow_count`, and `meilisearch_document_count` must match exactly for the validated scope.
- `documents_failed` must be `0`.
- `orphan_count` must be `0`.
- Every Meilisearch task submitted by the run must be `succeeded`; any `failed`, `canceled`, unknown, or timed-out task aborts validation.
- The active alias must remain unchanged on any validation failure.
- Tenant/outlet rebuild completion must not delete documents unless each delete filter includes both `tenant_id` and `outlet_id` and the expected delete count equals the actual delete count.

Deterministic sample diff:

- If `expected_source_count <= 500`, compare every document.
- If larger, sample `min(5000, max(500, ceil(expected_source_count * 0.01)))` documents.
- Sample order is `ORDER BY sha256(document_id || ':' || rebuild_run_id)` and is stable for the run.
- For every sampled row, rebuild the canonical document from source, compare `document_hash`, `source_version_hash`, and required filter fields with the target Meilisearch document, and abort on the first mismatch after recording the hashed `document_id`.

Full orphan detection:

- Reconcile pages Meilisearch documents by `document_id` in batches of 1,000 using the same scope filter until no documents remain.
- For every Meilisearch document, parse `tenant_id`, `outlet_id`, and `listing_id` from both fields and primary key, require they match, then perform a source lookup in that tenant context.
- A document is an orphan when the source listing is missing, deleted, hidden, not sellable, blocked by restricted SKU policy, or belongs to a different tenant/outlet.
- Orphan deletion requires a dry-run count first. The subsequent delete must use the exact document IDs found in the dry run plus tenant/outlet filters; if the expected and actual delete counts differ, the job aborts and opens a P1 incident for cross-tenant risk.

Alias-swap gate:

- Only schema rebuilds may move `catalog_listings_active`.
- The new concrete index must pass count equality, full orphan detection, deterministic sample diff, settings snapshot equality, and provider log privacy verification for the canary query defined below.
- The alias move is one atomic operation. If the operation fails or the post-swap `limit=0` count differs from the pre-swap validated count, rollback immediately moves the alias back to the previous concrete index and records `alias_swap_validation_failed`.

### Primary key

`document_id = "<tenant_id>:<outlet_id>:<listing_id>"`.

Global master-only documents are forbidden in `catalog_listings_active`.

### Searchable attributes

Ordered priority:

1. `canonical_name`
2. `canonical_name_ml`
3. `brand_name`
4. `brand_aliases`
5. `category_path_names`
6. `colloquial_names_en`
7. `colloquial_names_ml`
8. `gtin_codes`
9. `normalized_pack_label`

### Filterable attributes

- `tenant_id`
- `outlet_id`
- `listing_id`
- `master_product_id`
- `category_id`
- `category_slug`
- `brand_id`
- `status`
- `is_visible`
- `is_sellable`
- `is_available`
- `stock_state`
- `price_band`
- `locale_available`
- `restricted_sale_state`

`restricted_sale_state` is `not_applicable` until V2-046 enables restricted SKU handling. Customer search filters must exclude unsupported restricted items by default.

### Sortable attributes

- `availability_rank`
- `display_price_paise`
- `canonical_name_sort`
- `updated_at`

### Ranking rules

Default ranking order:

1. `words`
2. `typo`
3. `proximity`
4. `attribute`
5. `exactness`
6. `sort`

If real query logs are later used to tune ranking, raw query retention and analysis must be approved through the privacy rules in this spec.

### Document shape

```json
{
  "document_id": "tenant-uuid:outlet-uuid:listing-uuid",
  "tenant_id": "tenant-uuid",
  "outlet_id": "outlet-uuid",
  "listing_id": "listing-uuid",
  "master_product_id": "master-product-uuid",
  "catalog_schema_version": 1,
  "listing_version": 42,
  "source_versions": {
    "master_product": 17,
    "brand": 5,
    "category": 11,
    "gtin": 8,
    "store_listing": 42,
    "stock_level": 101
  },
  "canonical_name": "Aashirvaad Atta 5 kg",
  "canonical_name_ml": "localized-name-if-present",
  "brand_name": "Aashirvaad",
  "brand_aliases": ["Aashirvad"],
  "category_id": "category-uuid",
  "category_slug": "staples-atta",
  "category_path_names": ["Food", "Staples", "Atta"],
  "colloquial_names_en": ["wheat flour"],
  "colloquial_names_ml": ["localized-colloquial-if-present"],
  "gtin_codes": ["8901234567890"],
  "normalized_pack_label": "5 kg",
  "display_price_paise": 49000,
  "mrp_paise": 55000,
  "price_band": "40000_59999",
  "is_visible": true,
  "is_sellable": true,
  "is_available": true,
  "stock_state": "in_stock",
  "availability_rank": 100,
  "primary_image_url": "https://cdn.example/catalog/image.webp",
  "restricted_sale_state": "not_applicable",
  "updated_at": "2026-06-13T00:00:00Z",
  "indexed_at": "2026-06-13T00:00:10Z"
}
```

Forbidden document fields:

- Customer names, phone numbers, addresses, emails, device IDs, support ticket text, or order IDs.
- Supplier cost, margin, private tenant notes, internal moderation comments, ERP credentials, and raw ERP responses.
- Exact on-hand quantity for customer search. Use `is_available`, `stock_state`, and `availability_rank`.
- Raw search queries or clickstream data.

## Event Versioning

Events are internal outbox events, but they are still registered in V2-051 because workers, rebuild tools, and future services consume them.

| Event | Schema version | Producer | Consumer | Payload fields | PII class |
|---|---:|---|---|---|---|
| `catalog.index.source-changed` | 1 | Catalog write path or DB trigger | `catalog-search-sync` | `entity_type`, `entity_id`, `tenant_id`, `outlet_id`, `source_version`, `operation`, `changed_columns` | non-PII catalog metadata |
| `catalog.index.source-deleted` | 1 | Catalog write path or DB trigger | `catalog-search-sync` | `entity_type`, `entity_id`, `tenant_id`, `outlet_id`, `source_version` | non-PII catalog metadata |
| `catalog.index.rebuild-requested` | 1 | Admin API or reconciliation worker | `catalog-index-rebuild` | `scope`, `tenant_id`, `outlet_id`, `source_schema_version`, `reason_code`, `requested_by` | actor id only |
| `catalog.index.compaction-requested` | 1 | Backlog monitor | `catalog-index-compactor` | `tenant_id`, `outlet_id`, `threshold`, `oldest_event_id` | non-PII operational |
| `catalog.index.document-repaired` | 1 | Reconciliation worker | Audit/metrics | `tenant_id`, `outlet_id`, `document_id_hash`, `old_source_version_hash`, `new_source_version_hash`, `changed_source_keys`, `repair_reason` | hashed document id |
| `catalog.index.dlq-routed` | 1 | Worker | Alerting/audit | `tenant_id`, `outlet_id`, `event_id`, `event_type`, `error_code`, `attempts` | non-PII operational |

Compatibility rules:

- Consumers must reject unknown `schema_version` into DLQ with V2-051 `route_reason = 'unknown_version'`; they must not silently skip poison rows.
- Version 1 payloads contain identifiers only. Document builders reload source rows in the current transaction context.
- Additive fields require schema registry update and tests. Removing or changing field meaning requires a new version.
- `dedupe_key` is stable across retries and worker restarts.

## State Machines

### Outbox row states

| State | Entered when | Allowed transitions | Notes |
|---|---|---|---|
| `pending` | Source transaction commits an outbox row. | `claimed`, `superseded` | Worker-visible. |
| `claimed` | Worker leases row with `FOR UPDATE SKIP LOCKED`. | `waiting_task`, `retry_wait`, `processed`, `dlq` | Lease includes `locked_until`. |
| `waiting_task` | Meilisearch task was submitted and task status is not terminal. | `processed`, `retry_wait`, `dlq` | Poll task by `meilisearch_task_uid`. |
| `retry_wait` | Retryable failure occurred. | `claimed`, `superseded`, `dlq` | Backoff: 1m, 5m, 15m, 30m, then 60m capped. |
| `processed` | Meilisearch task succeeded or delete was confirmed. | terminal | `processed_at` set. |
| `superseded` | A newer source version makes this row unnecessary before processing. | terminal | Used by compaction. |
| `dlq` | Max attempts or non-retryable poison row. | terminal in outbox, replay creates a new row | Original copied to DLQ table. |

Forbidden transitions:

- `pending` directly to `processed` without worker or compactor evidence.
- `retry_wait` to `processed` without a Meilisearch task success or supersession.
- Any state to `pending` by manual update. Replay inserts a new outbox row with a new `event_id` and linked `replayed_from_event_id`.

### Rebuild run states

| State | Allowed transitions | Meaning |
|---|---|---|
| `queued` | `running`, `cancelled` | Accepted but not started. |
| `running` | `paused`, `validating`, `failed`, `cancelled` | Pages source rows and writes documents. |
| `paused` | `running`, `cancelled` | Operator pause or backpressure. |
| `validating` | `completed`, `failed` | Counts, sample diffs, and tenant/outlet filters checked. |
| `completed` | terminal | Rebuild passed. |
| `failed` | terminal | Requires reason and runbook result. |
| `cancelled` | terminal | Manual cancellation with reason. |

## Background Jobs and Async Work

| Job | Trigger | Scope | Behavior | Idempotency | Alerts |
|---|---|---|---|---|---|
| `catalog-search-sync` | Due outbox rows | All tenants, one tenant/outlet per batch | Claims rows, builds documents, submits Meilisearch tasks, polls task status, updates shadow rows. | `event_id` and `dedupe_key`; Meilisearch document primary key. | Lag, DLQ, task failure. |
| `catalog-index-compactor` | Backlog above 40,000 unprocessed rows per tenant/outlet or many versions for same entity | Tenant/outlet | Supersedes older entity-level source events and can insert one rebuild marker. | Latest `source_version` per entity event. | Compaction failure, backlog > 50,000. |
| `catalog-index-rebuild` | Admin request, schema/settings change, document repair, backlog cap | Outlet, tenant, or all tenants | Rebuilds using stable keyset cursor, updates shadow version vectors, validates counts and samples. | `rebuild_run_id`; document `source_version_hash`. | Rebuild failed or slow. |
| `catalog-index-reconcile` | Every 15 minutes and after deployments | Tenant/outlet pages | Compares canonical `source_versions` and document hash to shadow and Meilisearch, then repairs stale/missing/orphaned docs. | `tenant_id:outlet_id:cursor:run_started_at`. | Document divergence above threshold. |
| `catalog-index-cleanup` | Nightly | Processed outbox and old shadows | Deletes processed outbox rows older than 7 days and tombstones older than retention, after audit and metrics export. | Date and tenant/outlet. | Cleanup failure. |
| `catalog-search-settings-sync` | Synonym/settings version change | Whole index | Applies Meilisearch settings and records task success. | `settings_version`. | Settings task failure. |

Worker rules:

- Workers that touch tenant-scoped source tables enter `withTenant(tenantId, fn)` per tenant/outlet unit.
- Workers do not trust tenant or outlet IDs from queue payloads for source reads. They reload the source object and verify the tenant/outlet match the event before building a document.
- Global source changes fan out by querying affected `store_listing` rows through controlled service queries. Interactive admin web pools must not use `BYPASSRLS` for tenant listing reads.
- Source rebuild pagination uses keyset ordering by `(updated_at, listing_id)` or a stable monotonic listing id. Offset pagination is forbidden for rebuilds.
- Meilisearch failures are classified into retryable network/task errors, non-retryable schema/document errors, and operator errors.

Backlog policy:

- Warning threshold: 40,000 unprocessed rows per tenant/outlet.
- Hard threshold: 50,000 unprocessed rows per tenant/outlet.
- At warning threshold, compaction runs and low-priority catalog maintenance jobs pause for that tenant/outlet.
- At hard threshold, the system inserts a tenant/outlet rebuild marker, supersedes redundant older rows, and keeps accepting new source events. New source events must not be dropped.
- DLQ is for poison rows only, not capacity overflow.

## API Contract

All routes are generated from OpenAPI 3.1 under V2-050. Route owner is Storefront API for public/staff/operator reads and Platform Catalog Admin for admin writes. All responses include `request_id`. All errors use the V2-050 problem envelope:

```json
{
  "type": "https://api.zapna.example/problems/catalog.problem_code",
  "title": "Safe human-readable summary",
  "status": 400,
  "code": "catalog.problem_code",
  "request_id": "req_01h...",
  "details": {}
}
```

Common error/status rules:

| HTTP | Code | Applies to | Condition |
|---:|---|---|---|
| 400 | `catalog.request_invalid` | all routes | Malformed JSON, malformed UUID, invalid enum, or invalid path parameter. |
| 401 | `auth.required` | non-public routes | Missing or invalid bearer token. |
| 403 | `catalog.outlet_scope_denied` | scoped routes | Actor lacks tenant/outlet capability or object predicate fails. |
| 404 | `catalog.resource_not_found` | all routes | Resource not found or hidden; response must not leak cross-tenant existence. |
| 409 | `idempotency.key_reuse` | mutating admin routes | Same `Idempotency-Key` reused with a different canonical `request_hash`. |
| 422 | `catalog.filter_invalid` | search/category routes | Supported field with unsupported value combination. |
| 429 | `rate_limit.exceeded` | all routes | Per-actor, per-IP, per-outlet, or admin write bucket exceeded. Response includes `retry_after_seconds`. |
| 503 | `catalog.search_unavailable` | read routes | Meilisearch unavailable and fallback unavailable or unsupported. |

Mutating admin idempotency:

- `Idempotency-Key` is required for rebuild creation, DLQ replay, and settings apply. Keys expire after 24 hours.
- Idempotency authority is the shared V2-004 `idempotency_record (tenant_id, scope, key)`: `key` is the `Idempotency-Key`, `scope` is server-derived for the admin action/resource, and `request_hash` is a server-computed field in that record.
- First successful request returns `201` for created rebuild/replay rows and `202` for asynchronous settings apply.
- A repeat for the same `(tenant_id, scope, key)` with the same `request_hash` is handled by the shared V2-004 replay path and reports `idempotency_replayed: true`; this spec does not define a catalog-local response store.
- A repeat for the same `(tenant_id, scope, key)` with a different canonical `request_hash` returns V2-004 `409 idempotency.key_reuse` and does not mutate state.
- Failed validation before mutation is not recorded for replay; failures after mutation use the shared V2-004 outcome record with the original problem code.

### Shared response objects

`IndexFreshness`:

| Field | Type | Required | Notes |
|---|---|---:|---|
| `state` | enum | yes | `fresh`, `stale`, `fallback`, `rebuilding`, `unknown`. |
| `tenant_outlet_lag_seconds` | integer | yes | Oldest unprocessed lag for the resolved scope, capped at `86400`. |
| `measured_at` | datetime | yes | UTC timestamp. |
| `degraded_capabilities` | array string | yes | Empty unless fallback or stale state limits features. |

`CatalogSearchItem`:

| Field | Type | Required | Privacy |
|---|---|---:|---|
| `listing_id`, `master_product_id` | UUID | yes | Source identifiers only. |
| `canonical_name`, `canonical_name_ml`, `brand_name`, `category_slug`, `category_path_names`, `pack_label` | string/array | yes where source exists | Public catalog fields. |
| `primary_image_url` | string/null | yes | CDN URL only. |
| `display_price_paise`, `mrp_paise` | integer/null | yes | Display hint, not checkout authority. |
| `is_available`, `stock_state` | boolean/string | yes | No exact stock quantity. |
| `highlight.name`, `highlight.name_ml` | string/null | yes | Generated from result text; no raw query echo. |
| `source_versions` | object | yes | `catalog_schema_version`, `source_versions`, `indexed_at`. |

### `GET /v1/catalog/search`

Searches sellable listings for one storefront outlet.

Auth:

- Optional customer bearer token.
- Anonymous public storefront traffic is allowed only when `tenant_slug` and `outlet_id` resolve to an active public storefront.
- Staff tokens are allowed only for tenant/outlet scopes in their membership.

Query parameters:

| Name | Required | Rules |
|---|---:|---|
| `tenant_slug` | yes for public customer | Server resolves to `tenant_id`; rejected if inactive. Staff may omit when token has one tenant context. |
| `outlet_id` | yes | Must belong to resolved tenant and be visible to actor. |
| `q` | yes | Trimmed UTF-8 string, 1 to 120 code points. Raw value is never logged or returned. |
| `locale` | no | `en` or `ml`, default from storefront context. |
| `category` | no | `category_slug` allowlist. |
| `brand_id` | no | UUID. |
| `available_only` | no | Default `true` for customers, optional for staff. |
| `price_min_paise` | no | Integer paise, requires `price_max_paise` if used. |
| `price_max_paise` | no | Integer paise. |
| `sort` | no | `relevance`, `price_asc`, `price_desc`, `name_asc`, `availability`. Default `relevance`. |
| `cursor` | no | Opaque cursor issued by this endpoint. |
| `limit` | no | 1 to 50, default 20. Fallback caps to 20. |

Server-added Meilisearch filter:

```text
tenant_id = <resolved tenant_id>
AND outlet_id = <resolved outlet_id>
AND status = "active"
AND is_visible = true
AND is_sellable = true
AND restricted_sale_state != "blocked"
```

If `available_only` is true, add `AND is_available = true`.

`200 CatalogSearchResponse`:

```json
{
  "request_id": "req_01h...",
  "items": [
    {
      "listing_id": "uuid",
      "master_product_id": "uuid",
      "canonical_name": "Aashirvaad Atta 5 kg",
      "canonical_name_ml": "localized-name-if-present",
      "brand_name": "Aashirvaad",
      "category_slug": "staples-atta",
      "category_path_names": ["Food", "Staples", "Atta"],
      "primary_image_url": "https://cdn.example/catalog/image.webp",
      "display_price_paise": 49000,
      "mrp_paise": 55000,
      "is_available": true,
      "stock_state": "in_stock",
      "pack_label": "5 kg",
      "highlight": {
        "name": "Aashirvaad Atta 5 kg",
        "name_ml": null
      },
      "source_versions": {
        "catalog_schema_version": 1,
        "source_versions": {
          "master_product": 17,
          "brand": 5,
          "category": 11,
          "gtin": 8,
          "store_listing": 42,
          "stock_level": 101
        },
        "indexed_at": "2026-06-13T00:00:10Z"
      }
    }
  ],
  "next_cursor": "opaque-or-null",
  "total_hits_relation": "estimated",
  "processing_time_ms": 12,
  "index_freshness": {
    "state": "fresh",
    "tenant_outlet_lag_seconds": 8,
    "measured_at": "2026-06-13T00:00:12Z",
    "degraded_capabilities": []
  }
}
```

Status codes:

| HTTP | Code | Condition |
|---:|---|---|
| 200 | none | Search succeeded through Meilisearch or allowed fallback. |
| 400 | `catalog.search_query_invalid` | Missing, empty, too long, or unsupported query. |
| 403 | `catalog.outlet_scope_denied` | Actor is not allowed to search the outlet. |
| 404 | `catalog.storefront_not_found` | Tenant slug or outlet is inactive or hidden. |
| 409 | `catalog.cursor_mismatch` | Cursor does not match current query/filter/scope. |
| 422 | `catalog.filter_invalid` | Filter combination is not allowed. |
| 429 | `rate_limit.exceeded` | Search rate limit exceeded. |
| 503 | `catalog.search_unavailable` | Meilisearch unavailable and fallback disabled or cannot satisfy request. |

Cursor rules:

- Cursor encodes normalized query hash, filter hash, sort, provider mode, page state, expiry, and tenant/outlet.
- Cursor expiry is 15 minutes.
- The API rejects a cursor whose tenant/outlet, provider mode, filter hash, or query hash differs from the current request.
- Deep browse beyond Meilisearch offset 1,000 returns `catalog.search_window_exceeded`.

Deterministic Postgres fallback:

- Fallback is used only when `catalog.search.postgres_fallback_enabled` is true and Meilisearch search fails before returning partial results.
- Fallback queries canonical source tables through `withTenant()` and applies the same tenant, outlet, active, visible, sellable, restricted-state, `category`, `brand_id`, `available_only`, and price filters.
- Fallback supports `sort = relevance`, `name_asc`, `price_asc`, `price_desc`, and `availability`. Relevance order is exact GTIN match, exact normalized name match, prefix name match, `pg_trgm` similarity descending, availability rank descending, `canonical_name_sort` ascending, then `listing_id` ascending.
- Fallback pagination is keyset only and capped to 20 items. It returns `total_hits_relation = "lower_bound"`, `index_freshness.state = "fallback"`, no highlights, and `degraded_capabilities = ["no_highlight","capped_page_size","lower_bound_total"]`.
- If a requested filter or cursor cannot be represented by fallback, return `503 catalog.search_unavailable` with `details.unsupported_fallback_feature`.

Audit side effect: emits `catalog.search.requested` or `catalog.search.staff_requested` using the analytics/audit schemas below.

### `GET /v1/catalog/categories`

Returns a visible category tree for one tenant/outlet.

Query parameters:

| Name | Required | Rules |
|---|---:|---|
| `tenant_slug` | yes for public customer | Same resolution rules as search. |
| `outlet_id` | yes | Must belong to resolved tenant and actor scope. |
| `parent_slug` | no | If omitted, returns roots. |
| `locale` | no | `en` or `ml`. |
| `include_empty` | no | Default `false`; staff may set `true`, customers may not. |

`200 CategoryTreeResponse`:

```json
{
  "request_id": "req_01h...",
  "categories": [
    {
      "category_id": "uuid",
      "slug": "staples",
      "display_name": "Staples",
      "display_name_ml": null,
      "parent_slug": null,
      "depth": 0,
      "child_count": 4,
      "visible_listing_count": 128,
      "count_state": "fresh"
    }
  ],
  "index_freshness": {
    "state": "fresh",
    "tenant_outlet_lag_seconds": 8,
    "measured_at": "2026-06-13T00:00:12Z",
    "degraded_capabilities": []
  }
}
```

Counts are based on source listing visibility joined to `catalog_index_document_shadow` for freshness, not live Meilisearch hit counts.

Status codes:

| HTTP | Code | Condition |
|---:|---|---|
| 200 | none | Category tree returned. |
| 403 | `catalog.outlet_scope_denied` | Actor cannot read the outlet. |
| 404 | `catalog.storefront_not_found` | Tenant/outlet hidden or inactive. |
| 404 | `catalog.category_not_found` | `parent_slug` does not exist in the scoped catalog. |
| 422 | `catalog.filter_invalid` | Customer requested `include_empty=true` or invalid locale. |
| 429 | `rate_limit.exceeded` | Category browse rate limit exceeded. |

### `GET /v1/catalog/categories/{slug}`

Returns one category node, one level of children, and visible item counts for the tenant/outlet.

Path/query parameters:

| Name | Required | Rules |
|---|---:|---|
| `slug` | yes | Path slug, 1 to 120 chars, scoped to tenant/outlet. |
| `tenant_slug` | yes for public customer | Same resolution rules as search. |
| `outlet_id` | yes | Must belong to resolved tenant and actor scope. |
| `locale` | no | `en` or `ml`. |

`200 CategoryNodeResponse`:

```json
{
  "request_id": "req_01h...",
  "category": {
    "category_id": "uuid",
    "slug": "staples",
    "display_name": "Staples",
    "display_name_ml": null,
    "parent_slug": null,
    "depth": 0,
    "visible_listing_count": 128,
    "count_state": "fresh"
  },
  "children": [],
  "breadcrumbs": [
    {"slug": "staples", "display_name": "Staples"}
  ],
  "index_freshness": {
    "state": "fresh",
    "tenant_outlet_lag_seconds": 8,
    "measured_at": "2026-06-13T00:00:12Z",
    "degraded_capabilities": []
  }
}
```

Status codes: same as category tree, with `404 catalog.category_not_found` for missing `slug`.

### `GET /v1/catalog/categories/by-id/{category_id}`

Returns the same `CategoryNodeResponse` shape as `GET /v1/catalog/categories/{slug}` for clients that already hold the opaque category id. This route exists to keep the slug route non-overlapping; new browse/deep-link flows should prefer slugs when they are available, while V2-010 generated clients may use this route to resolve a typed mobile `categoryId`.

Path/query parameters:

| Name | Required | Rules |
|---|---:|---|
| `category_id` | yes | Path UUID, scoped to tenant/outlet. |
| `tenant_slug` | yes for public customer | Same resolution rules as search. |
| `outlet_id` | yes | Must belong to resolved tenant and actor scope. |
| `locale` | no | `en` or `ml`. |

Status codes: same as category tree, with `404 catalog.category_not_found` for missing `category_id`.

### `GET /v1/catalog/gtin/{gtin}`

Staff-only GTIN lookup for picker and POS/cashier workflows.

Auth:

- Bearer token required.
- Allowed capabilities: `catalog.gtin.lookup` scoped to tenant/outlet, or `catalog.gtin.lookup.cross_outlet` for supervisors.

Path/query parameters:

| Name | Required | Rules |
|---|---:|---|
| `gtin` | yes | Path, 8, 12, 13, or 14 digits. |
| `tenant_id` | conditional | Required when token has multiple tenant scopes. |
| `outlet_id` | yes | Must match actor scope unless cross-outlet capability is present. |

`200 GtinLookupResponse`:

```json
{
  "request_id": "req_01h...",
  "gtin": "8901234567890",
  "gtin_state": "active",
  "listing": {
    "listing_id": "uuid",
    "master_product_id": "uuid",
    "canonical_name": "Aashirvaad Atta 5 kg",
    "brand_name": "Aashirvaad",
    "category_slug": "staples-atta",
    "display_price_paise": 49000,
    "mrp_paise": 55000,
    "is_available": true,
    "stock_state": "in_stock",
    "pack_label": "5 kg",
    "source_versions": {
      "master_product": 17,
      "brand": 5,
      "category": 11,
      "gtin": 8,
      "store_listing": 42,
      "stock_level": 101
    }
  },
  "index_freshness": {
    "state": "fresh",
    "tenant_outlet_lag_seconds": 8,
    "measured_at": "2026-06-13T00:00:12Z",
    "degraded_capabilities": []
  }
}
```

Status codes:

| HTTP | Code | Condition |
|---:|---|---|
| 200 | none | Active GTIN maps to a visible listing in the scoped outlet. |
| 400 | `catalog.gtin_invalid` | Path is not 8, 12, 13, or 14 digits. |
| 403 | `catalog.outlet_scope_denied` | Actor lacks scoped GTIN permission. |
| 404 | `catalog.gtin_not_found` | No active visible listing in this outlet, including global-only GTINs. |
| 410 | `catalog.gtin_retired` | GTIN exists in scope but is retired or past `valid_to`. |
| 429 | `rate_limit.exceeded` | Staff lookup bucket exceeded. |

Behavior:

- Query active `master_product_gtin` where `status = 'active'` and `valid_to IS NULL OR valid_to >= CURRENT_DATE`.
- Join only visible `store_listing` rows for the resolved tenant/outlet through `withTenant()`.
- Do not reveal global GTIN existence to unauthorized actors.
- Embedded-price barcode validation belongs to picker/POS validation flows, not this endpoint.

Audit side effect: emits `catalog.gtin.lookup` with GTIN hash only.

### `GET /v1/operator/catalog/index/status`

Returns index health for the actor's tenant/outlet.

Auth:

- Bearer token required.
- Capability `catalog.index.status.read`.

Query parameters:

| Name | Required | Rules |
|---|---:|---|
| `tenant_id` | conditional | Required when token has multiple tenant scopes. |
| `outlet_id` | conditional | Required unless actor requests a tenant aggregate and has tenant-wide status capability. |

`200 IndexStatusResponse`:

```json
{
  "request_id": "req_01h...",
  "scope": {"tenant_id": "uuid", "outlet_id": "uuid"},
  "freshness": {
    "state": "fresh",
    "p95_seconds": 18,
    "p99_seconds": 42,
    "oldest_unprocessed_seconds": 12,
    "measured_at": "2026-06-13T00:00:12Z"
  },
  "outbox": {
    "pending_rows": 12,
    "retry_rows": 0,
    "waiting_task_rows": 2,
    "oldest_available_at": "2026-06-13T00:00:01Z"
  },
  "dlq": {"rows": 0, "route_reasons": []},
  "last_rebuild": {
    "rebuild_run_id": "uuid",
    "scope": "outlet",
    "state": "completed",
    "completed_at": "2026-06-13T00:00:10Z",
    "validation_state": "passed"
  },
  "fallback": {
    "postgres_fallback_enabled": true,
    "meilisearch_enabled": true
  }
}
```

Status codes:

| HTTP | Code | Condition |
|---:|---|---|
| 200 | none | Status returned. |
| 401 | `auth.required` | Missing token. |
| 403 | `catalog.outlet_scope_denied` | Actor cannot read this scope. |
| 404 | `catalog.resource_not_found` | Tenant/outlet hidden or outside membership. |
| 429 | `rate_limit.exceeded` | Operator status rate limit exceeded. |

Privacy: response never returns raw documents, raw queries, raw Meilisearch errors, task payloads, or cross-tenant object existence.

### `POST /v1/admin/catalog/index/rebuilds`

Creates a rebuild run.

Auth:

- Bearer token required.
- Capability `catalog.index.rebuild.write`.
- Fresh target-bound step-up required.
- `reason` and `change_ticket` required.

`RebuildCreateRequest`:

```json
{
  "scope": "outlet",
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "source_schema_version": 1,
  "reason": "repair stale listing versions after migration",
  "change_ticket": "CHG-1234",
  "dry_run": false
}
```

Validation:

- `scope` is `outlet`, `tenant`, `all_tenants`, `schema`, or `settings`.
- `outlet_id` is required for `outlet` and forbidden for `all_tenants` and `schema`.
- `tenant_id` is required for `outlet` and `tenant`.
- `all_tenants` and `schema` require incident or release-manager approval in `change_ticket`.
- Production non-dry-run requires `catalog.index.rebuild_enabled = true`.

`201 RebuildRunResponse`:

```json
{
  "request_id": "req_01h...",
  "rebuild_run_id": "uuid",
  "state": "queued",
  "scope": "outlet",
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "dry_run": false,
  "validation_state": "not_started",
  "created_at": "2026-06-13T00:00:00Z",
  "idempotency_replayed": false
}
```

Status codes:

| HTTP | Code | Condition |
|---:|---|---|
| 201 | none | Rebuild queued. |
| 400 | `catalog.rebuild_request_invalid` | Invalid scope or missing required field. |
| 401 | `auth.required` | Missing token. |
| 403 | `catalog.admin_step_up_required` | Missing, expired, or target-mismatched step-up. |
| 403 | `catalog.admin_capability_denied` | Actor lacks rebuild capability. |
| 404 | `catalog.resource_not_found` | Tenant/outlet does not exist or is inaccessible. |
| 409 | `idempotency.key_reuse` | Same `Idempotency-Key` reused with a different canonical `request_hash`. |
| 409 | `catalog.rebuild_conflict` | Existing active rebuild overlaps the same scope. |
| 422 | `catalog.rebuild_flag_disabled` | Production non-dry-run requested while flag is disabled. |
| 429 | `rate_limit.exceeded` | Admin write limit exceeded. |

Audit side effect: emits `catalog.index.rebuild.requested`.

### `GET /v1/admin/catalog/index/rebuilds/{rebuild_run_id}`

Reads rebuild status. Same capability as rebuild creation, but no step-up is required for read.

`200 RebuildRunResponse`:

```json
{
  "request_id": "req_01h...",
  "rebuild_run_id": "uuid",
  "scope": "outlet",
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "state": "validating",
  "cursor": {"last_listing_id": "uuid"},
  "documents_seen": 1000,
  "documents_upserted": 998,
  "documents_deleted": 2,
  "documents_failed": 0,
  "expected_source_count": 1000,
  "expected_shadow_count": 1000,
  "meilisearch_document_count": 1000,
  "orphan_count": 0,
  "sample_checked": 500,
  "validation_state": "running",
  "abort_reason": null,
  "started_at": "2026-06-13T00:00:00Z",
  "completed_at": null
}
```

Status codes:

| HTTP | Code | Condition |
|---:|---|---|
| 200 | none | Rebuild status returned. |
| 401 | `auth.required` | Missing token. |
| 403 | `catalog.admin_capability_denied` | Actor lacks read capability. |
| 404 | `catalog.rebuild_not_found` | Run not found or not visible to actor. |
| 429 | `rate_limit.exceeded` | Admin read limit exceeded. |

### `POST /v1/admin/catalog/index/dlq/{event_id}/replay`

Replays one DLQ event by creating a new outbox row. The original DLQ row is retained.

Auth:

- Capability `catalog.index.dlq.replay`.
- Fresh target-bound step-up required.
- `reason`, `change_ticket`, and expected `route_reason` required.
- Production replay requires `catalog.index.dlq_replay_enabled = true`.

`DlqReplayRequest`:

```json
{
  "expected_route_reason": "unknown_version",
  "reason": "codec deployed for v1 malformed optional field",
  "change_ticket": "INC-1234",
  "dry_run": false
}
```

`201 DlqReplayResponse`:

```json
{
  "request_id": "req_01h...",
  "event_id": "uuid",
  "new_outbox_event_id": "uuid",
  "replay_count": 2,
  "state": "queued",
  "dry_run": false,
  "idempotency_replayed": false
}
```

Status codes:

| HTTP | Code | Condition |
|---:|---|---|
| 201 | none | Replay row queued or dry-run validated. |
| 400 | `catalog.dlq_replay_invalid` | Missing reason, change ticket, or expected reason. |
| 401 | `auth.required` | Missing token. |
| 403 | `catalog.admin_step_up_required` | Missing, expired, or target-mismatched step-up. |
| 403 | `catalog.admin_capability_denied` | Actor lacks replay capability. |
| 404 | `catalog.dlq_event_not_found` | DLQ row not found. |
| 409 | `catalog.dlq_route_reason_mismatch` | Current route reason differs from request. |
| 409 | `idempotency.key_reuse` | Same `Idempotency-Key` reused with a different canonical `request_hash`. |
| 422 | `catalog.dlq_replay_flag_disabled` | Production replay requested while flag is disabled. |
| 429 | `rate_limit.exceeded` | Admin write limit exceeded. |

Replay payload requirements:

- New outbox `payload` includes only `replayed_from_event_id`, original `event_type`, `schema_version`, `entity_type`, `entity_id`, tenant/outlet ids, and `replay_reason_code`.
- Product names, prices, raw query strings, customer fields, and raw error text remain forbidden.
- `catalog_index_outbox_dlq.replay_count`, `last_replayed_by`, and `last_replay_reason` update in the same transaction as the new outbox row.

Audit side effect: emits `catalog.index.dlq.replayed`.

### `POST /v1/admin/catalog/index/settings/apply`

Applies a repository-approved Meilisearch settings version or synonym set.

Auth:

- Capability `catalog.index.settings.write`.
- Fresh target-bound step-up required.
- Two-person approval required for production.
- Production apply requires `catalog.index.settings_apply_enabled = true`.

`SettingsApplyRequest`:

```json
{
  "settings_version": 12,
  "synonym_set_id": "uuid",
  "locale": "en",
  "change_ticket": "CHG-1234",
  "approval_id": "approval-uuid",
  "dry_run": false
}
```

`202 SettingsApplyResponse`:

```json
{
  "request_id": "req_01h...",
  "settings_apply_id": "uuid",
  "settings_version": 12,
  "synonym_set_id": "uuid",
  "state": "queued",
  "target_index_name": "catalog_listings_active",
  "dry_run": false,
  "idempotency_replayed": false
}
```

Status codes:

| HTTP | Code | Condition |
|---:|---|---|
| 202 | none | Settings apply queued. |
| 400 | `catalog.settings_request_invalid` | Missing settings version, malformed synonym id, or invalid locale. |
| 401 | `auth.required` | Missing token. |
| 403 | `catalog.admin_step_up_required` | Missing, expired, or target-mismatched step-up. |
| 403 | `catalog.two_person_approval_required` | Production request lacks separate approver. |
| 404 | `catalog.settings_version_not_found` | Settings version or synonym set does not exist. |
| 409 | `catalog.settings_apply_conflict` | Another settings apply is active. |
| 409 | `idempotency.key_reuse` | Same `Idempotency-Key` reused with a different canonical `request_hash`. |
| 422 | `catalog.settings_apply_flag_disabled` | Production apply requested while flag is disabled. |
| 429 | `rate_limit.exceeded` | Admin write limit exceeded. |

Settings apply validation:

- Dry-run computes settings diff and submits no Meilisearch task.
- Real apply must validate the settings JSON snapshot against the expected searchable, filterable, sortable, ranking, typo, and synonym schema before submitting.
- If the Meilisearch task fails or times out, active alias/settings remain unchanged where supported; otherwise the run records `settings_task_failed` and the rollout is blocked until a manual rollback plan is approved.
- Audit side effect emits `catalog.index.settings.applied`.

## Permissions Matrix

| Action | Allowed actor/capability | Tenant source | Object predicate | Denied actors | High-risk control | Audit event | Required tests |
|---|---|---|---|---|---|---|---|
| Customer search | Public storefront or customer with `catalog.search.read` | Resolved from `tenant_slug` and `outlet_id` | Outlet active, public, belongs to tenant | Cross-tenant slug/outlet mismatch, hidden outlet, suspended tenant | Rate limit per IP/user; no raw q logs | `catalog.search.requested` with query hash only | Public allowed, hidden denied, tenant/outlet mismatch denied |
| Staff search | Staff token with `catalog.search.read` | JWT tenant membership | Membership includes outlet or cross-outlet capability | Customer for staff-only filters, staff from another outlet | Rate limit per actor | `catalog.search.staff_requested` | Same-tenant wrong outlet denied |
| GTIN lookup | Picker/POS/operator with `catalog.gtin.lookup` | JWT membership | Listing belongs to tenant/outlet; assignment check if picker token is assignment-scoped | Customer, unassigned picker, cross-tenant staff | Rate limit, no global existence leak | `catalog.gtin.lookup` | Active hit, retired miss, global-only hidden |
| View index status | Operator/owner with `catalog.index.status.read` | JWT membership | Status limited to tenant/outlet membership | Customer, picker, rider, cross-tenant operator | None beyond auth | `catalog.index.status.viewed` | Own outlet allowed, other outlet denied |
| Rebuild index | Platform SRE/catalog admin with `catalog.index.rebuild.write` | Admin request plus server tenant lookup | Scope exists and tenant/outlet not suspended unless repair mode | Tenant operator, support without capability, platform admin without capability | Fresh step-up, reason, change ticket, idempotency | `catalog.index.rebuild.requested` | Missing step-up denied, invalid outlet denied |
| Replay DLQ | Platform SRE/catalog admin with `catalog.index.dlq.replay` | DLQ row server lookup | Replay scoped to row tenant/outlet | Tenant operator, support, wrong capability | Fresh step-up, reason, idempotency | `catalog.index.dlq.replayed` | Duplicate replay idempotent, reason required |
| Apply settings | Platform catalog admin with `catalog.index.settings.write` | Global index | Settings version exists and approval present | All tenant actors, single admin in production | Fresh step-up, two-person approval, feature flag | `catalog.index.settings.applied` | Two-person missing denied |
| Drain outbox | System worker `catalog-indexer` | Source row reload | Worker processes one tenant/outlet context at a time | Interactive users, spoofed queue payload | Service token, `withTenant()` for tenant reads | `catalog.index.worker.batch` | Payload tenant spoof rejected |
| Read raw Meilisearch documents | No customer/operator route | Not applicable | Admin diagnostic only through redacted status endpoints | Customers, operators, support | Break-glass case required for raw backend inspection | `catalog.index.raw_access_denied` or sealed case audit | Raw document API not exposed |

Rate limits:

- Customer search: 60/minute per user or IP plus tenant/outlet bucket.
- Staff search and GTIN: 120/minute per actor, 300/minute per outlet.
- Admin rebuild/replay/settings: 10/hour per actor and 30/hour platform-wide unless incident override with two-person approval.

## Analytics and Audit Event Schemas

Analytics ownership:

- Producer: Storefront API for search, category, GTIN, and operator status events; catalog workers/admin APIs for index events.
- Consumers: Product analytics may consume aggregate search/category events; SRE consumes worker/admin operational events; Security consumes denied-scope and high-risk admin events.
- Source of truth: analytics events are derived observations only. They never authorize checkout, catalog mutation, rebuild state, or support claims.
- Privacy: raw `q`, raw GTIN for denied requests, product names typed by the user, customer contact fields, device ids, order ids, and raw Meilisearch request bodies are prohibited.

Search analytics event schema:

| Event | Producer | Required fields | Prohibited fields | Retention |
|---|---|---|---|---|
| `catalog.search.requested` | Storefront API | `event_id`, `occurred_at`, `request_id`, `actor_class`, `actor_id_hash` when authenticated, `tenant_id`, `outlet_id`, `query_hash`, `query_hash_salt_version`, `query_length_bucket`, `locale`, `requested_filters_hash`, `sort`, `result_count_bucket`, `latency_ms_bucket`, `provider_mode`, `freshness_state`, `problem_code` when failed | raw `q`, raw result names, listing ids, customer identifiers, IP address, device id | Product analytics 90 days; aggregate counters 400 days |
| `catalog.search.staff_requested` | Storefront API | Same as customer search plus `capability`, `staff_role`, `assignment_scope`, `denied_reason` when denied | raw `q`, raw GTIN, employee notes | Security/audit 400 days |

GTIN and operator read audit schemas:

| Event | Required fields | Redaction | Retention |
|---|---|---|---|
| `catalog.gtin.lookup` | `event_id`, `occurred_at`, `request_id`, `actor_id_hash`, `tenant_id`, `outlet_id`, `gtin_hash`, `gtin_length`, `result`, `problem_code`, `capability` | Hash GTIN with the audit salt; never log raw GTIN for denied or not-found responses. | Security/audit 400 days |
| `catalog.index.status.viewed` | `event_id`, `occurred_at`, `request_id`, `actor_id_hash`, `tenant_id`, `outlet_id`, `result`, `problem_code` | No raw documents, no task payloads, no raw Meilisearch errors. | Security/audit 400 days |

Admin and worker audit schemas:

| Event | Required fields | Redaction | Retention |
|---|---|---|---|
| `catalog.index.rebuild.requested` | `event_id`, `occurred_at`, `request_id`, `actor_id_hash`, `tenant_id`, `outlet_id`, `scope`, `rebuild_run_id`, `dry_run`, `source_schema_version`, `change_ticket`, `reason_code`, `step_up_id`, `idempotency_key_hash`, `result` | Free-text reason is stored in admin audit only, redacted from logs. | Immutable audit per V2-052 |
| `catalog.index.dlq.replayed` | `event_id`, `occurred_at`, `request_id`, `actor_id_hash`, `tenant_id`, `outlet_id`, `original_event_id`, `new_outbox_event_id`, `expected_route_reason`, `replay_count`, `change_ticket`, `step_up_id`, `idempotency_key_hash`, `result` | No original payload dump. | Immutable audit per V2-052 |
| `catalog.index.settings.applied` | `event_id`, `occurred_at`, `request_id`, `actor_id_hash`, `settings_version`, `synonym_set_id`, `locale`, `change_ticket`, `approval_id`, `step_up_id`, `idempotency_key_hash`, `dry_run`, `result` | No full synonym JSON in audit event; link to approved artifact id. | Immutable audit per V2-052 |
| `catalog.index.worker.batch` | `event_id`, `occurred_at`, `worker_id`, `batch_id`, `event_type`, `schema_version`, `tenant_id`, `outlet_id`, `rows_claimed`, `rows_processed`, `rows_failed`, `rows_dlq`, `safe_error_code`, `meilisearch_task_uid`, `duration_ms_bucket` | No raw payload JSON, product names, or raw provider errors. | Ops 90 days; aggregates 400 days |

Salt operation:

- `query_hash = HMAC-SHA256(active_search_salt, normalized_q || ':' || tenant_id || ':' || outlet_id)`.
- `gtin_hash = HMAC-SHA256(active_audit_salt, gtin || ':' || tenant_id || ':' || outlet_id)`.
- Salts live only in the approved secret manager and are referenced by `query_hash_salt_version` or `audit_salt_version`.
- Search hash salts rotate every 30 days. The previous two salt versions are retained for 60 days for abuse correlation, then destroyed.
- Audit salts rotate every 180 days or immediately after suspected exposure. Destroyed salt versions make old hashes non-reversible by design.
- Salt values, raw normalized queries, and raw GTINs are forbidden in logs, metrics, traces, support exports, and analytics tables.

Required analytics fixtures:

- Valid and denied search event with phone-like query text proving raw text is absent.
- Staff search event proving capability and assignment scope are present.
- GTIN lookup event proving raw GTIN is absent.
- Each admin event proving `change_ticket`, `step_up_id`, `idempotency_key_hash`, and result are present.
- Worker event proving payload redaction and safe error code behavior.

## Security and Privacy

- Direct public Meilisearch API keys are forbidden. Backend services hold the Meilisearch admin/search keys in the approved secret store.
- If a future direct tenant-token mode is approved, tokens must restrict `tenant_id`, `outlet_id`, visible status, and sellable predicates. That mode must ship behind a separate flag and security review.
- Search API must construct mandatory tenant/outlet filters server-side. The client never supplies raw Meilisearch filter text.
- Query text is potentially sensitive. Do not log raw `q` in application logs, traces, metrics, analytics, audit logs, error reports, or support tools.
- Search analytics and audit payloads must use only the schemas above.
- Production Meilisearch must be configured so HTTP access logs, task logs, dumps, snapshots, and support bundles exclude raw request bodies, raw `q`, raw document payloads for search requests, and raw provider errors. Access logs may retain method, path template, status, latency bucket, task uid, and safe error code only.
- Meilisearch operational logs retain for at most 7 days in production and 24 hours in staging. Longer retention requires a sealed security incident case and raw query leakage review.
- Before any staging or production enablement, SRE must run a canary query containing `zapna-log-canary-<date>-do-not-store`, inspect application logs, traces, metrics, Meilisearch process logs, task logs, support bundles, crash reports, and provider log sinks, and record evidence that the raw canary string appears nowhere outside the redacted request test harness.
- Index documents must not include customer data, supplier cost, tenant private notes, exact stock count, ERP credentials, raw ERP responses, moderation comments, or support text.
- Admin rebuild/replay/status logs include tenant and outlet IDs only when the actor is authorized for that scope or operating under a sealed platform incident/change ticket.
- Cross-tenant denial logs record hashed target ids and safe reason codes, not raw object detail.
- `catalog_index_outbox.payload` is non-PII by schema. A unit test must fail if document-builder payload fixtures include names, prices, notes, query strings, or customer fields in outbox payloads.

## Search vs Checkout Authority

Search response fields are display hints. The checkout path must revalidate:

- Listing exists and belongs to tenant/outlet.
- Listing status, visibility, sellability, and store operational state.
- Latest display price, MRP, pack size, UOM, tax/HSN/GST snapshot, and discounts.
- Current stock and reservation availability through the reservation contract.
- Substitution, restricted SKU, and cold-chain policies where applicable.

Required checkout guard:

- Checkout preview and confirm requests must reject any payload that attempts to use Meilisearch `document_id`, `listing_version`, or `indexed_at` as authority.
- Checkout may accept `listing_id` and optional displayed version for conflict messaging, but it must reload authoritative state.
- If search says an item is available but checkout says unavailable, checkout wins and returns the relevant catalog/inventory conflict code.

## Freshness, Lag, and Divergence

Freshness SLOs:

- p95 source commit to searchable document visibility <= 30 seconds per tenant/outlet over 5-minute windows.
- p99 source commit to searchable document visibility <= 60 seconds per tenant/outlet over 5-minute windows.
- Admin settings/schema rebuilds have separate SLOs and are not included in stock/listing freshness.

Freshness measurement:

- Source transaction writes `created_at` in `catalog_index_outbox`.
- Worker records `last_indexed_at` in `catalog_index_document_shadow` only after Meilisearch task success.
- Metric value is `last_indexed_at - created_at` for the processed event that updated the document.
- Search responses include tenant/outlet lag state from the lag gauge, not per-query Meilisearch internals.

Document divergence detection:

- Every 15 minutes, `catalog-index-reconcile` pages source listings by tenant/outlet using keyset cursors and computes the current canonical `source_versions`, `source_version_hash`, and `document_hash`.
- A document is stale if any key in source `source_versions` differs from `catalog_index_document_shadow.source_versions` or if `document_hash` differs from the rebuilt canonical document.
- A document is missing if the source listing is visible/sellable but no non-deleted shadow row exists or Meilisearch cannot return the exact `document_id` under the server-built tenant/outlet filter.
- A document is orphaned if the full Meilisearch orphan sweep finds a document whose source listing is missing, deleted, hidden, unavailable by policy, blocked by restricted SKU policy, or belongs to another tenant/outlet.
- Reconcile repairs stale/missing docs automatically. Orphan deletion requires the deterministic dry-run, expected-count, tenant/outlet-filter, and audit evidence defined in Rebuild, reconcile, and alias validation.
- Reconcile completion requires `orphan_count = 0`, `documents_failed = 0`, and no source/shadow/Meilisearch count mismatch for the validated scope.

## Failure Modes

| Failure | Expected behavior | Recovery | Required test |
|---|---|---|---|
| Worker crashes after submitting Meilisearch task before marking processed | Row remains `waiting_task`; next worker polls task and marks processed or retries. | Replay by task uid. | Crash injection test. |
| Meilisearch unavailable | Search API uses Postgres fallback if enabled; indexing rows enter retry with backoff. | Alert, drain after recovery. | Provider outage integration test. |
| Source row deleted before worker reloads | Worker builds delete document event if tenant/outlet can be derived; otherwise DLQ with `tenant_scope_invalid`. | Reconcile catches orphan. | Delete-before-drain test. |
| Global category/brand update affects many listings | Worker fans out affected tenant/outlet listing docs in bounded pages. | Rebuild marker inserted if fan-out exceeds page budget. | Category rename fan-out test. |
| Tenant/outlet filter omitted by bug | API rejects before Meilisearch call; test double asserts filter string contains tenant and outlet. | Release blocked. | Contract and unit filter-builder tests. |
| Same event delivered twice | `dedupe_key` unique constraint and document primary key make replay a no-op. | Return stored result or processed state. | Duplicate event test. |
| Unknown event version | Route to DLQ with safe reason; do not skip batch. | Add codec or replay with migration. | Unknown version contract test. |
| Backlog exceeds 50,000 | Compaction and rebuild marker; no source changes dropped. | Rebuild tenant/outlet, then resume drain. | Backlog cap test. |
| Rebuild deletes another tenant's documents | Delete operation requires tenant/outlet filter and expected count; missing filter aborts. | Incident, restore from shadow/source. | Cross-tenant delete guard test. |
| Raw query appears in logs | Log scrubber blocks or redacts field; test fails CI. | Patch, rotate log access if leaked. | PII logging fixture test. |
| Search shows stale available item | Response marks stale if lag threshold crossed; checkout revalidates and blocks unavailable item. | Reconcile/repair index. | E2E stale-search checkout test. |
| Meilisearch settings update incompatible | Settings task fails, active alias unchanged. | Roll back settings version and rebuild dry-run. | Settings validation test. |

## Edge Cases

- Empty or whitespace query.
- Malayalam query when Malayalam source field is missing.
- Query with phone number or email-like text.
- Tenant slug resolves but outlet is hidden or inactive.
- Staff actor has tenant membership but no outlet membership.
- Category rename with descendants and active listings in multiple tenants.
- Product merge changes `master_product_id` for many listings.
- GTIN is globally active but outlet does not sell the product.
- GTIN is retired with `valid_to` before current date.
- Listing is visible but stock status changes while search request is in flight.
- Rebuild run starts while incremental outbox rows are still draining.
- Cursor request arrives after index alias swap.
- Meilisearch task succeeds but task API response is delayed.
- Tenant suspended while rebuild is running.

## UI and Client Requirements

This spec does not own full UI screens, but it owns client-visible API state:

- Customer catalog screens must show normal, empty, filtered empty, stale/fallback, error, and permission-denied states using the API response fields and error codes.
- Picker/POS GTIN flows must distinguish `not_found`, `retired`, `wrong_outlet`, and permission-denied outcomes.
- Operator index status UI must show backlog, lag, DLQ count, and last rebuild without exposing raw documents.
- Generated TypeScript API clients are the only supported Expo/web integration path.
- Search clients must not cache results as checkout authority. Cache invalidation from push/websocket events is an optimization only.

## Observability

### Metrics

Primary metrics are low-cardinality. Labels must not include query text, product names, GTINs, listing IDs, raw error text, raw `tenant_id`, or raw `outlet_id`.

Cardinality budget:

- No primary metric may exceed 1,000 active series per environment.
- The complete V2-018 metric set may not exceed 5,000 active series per environment at launch.
- Raw tenant/outlet dimensions are stored in `catalog_index_tenant_outlet_health` and structured logs, not metric labels.
- A temporary debug metric with tenant/outlet labels is allowed only in non-production or for a sealed production incident, must be allowlisted to at most 25 tenant/outlet pairs, and must auto-expire within 24 hours.
- CI must fail if metric definitions add `tenant_id`, `outlet_id`, `listing_id`, `gtin`, `query`, or unbounded `error` labels to primary metrics.

| Metric | Type | Labels | SLO/usage |
|---|---|---|---|
| `catalog_search_requests_total` | counter | `environment`, `cohort`, `auth_class`, `provider_mode`, `result` | Search volume and errors. |
| `catalog_search_latency_seconds` | histogram | `environment`, `cohort`, `auth_class`, `provider_mode` | p95 API latency. |
| `catalog_search_tenant_filter_denied_total` | counter | `reason` | Security abuse or bug detection. |
| `catalog_index_outbox_backlog_rows` | gauge | `environment`, `cohort`, `state`, `scope_type` | Aggregate warning/hard action; tenant/outlet details live in health table. |
| `catalog_index_outbox_lag_seconds` | gauge | `environment`, `cohort`, `scope_type` | Aggregate oldest unprocessed row age. |
| `catalog_index_freshness_seconds` | histogram | `environment`, `cohort`, `source`, `scope_type` | p95 <= 30, p99 <= 60. |
| `catalog_index_events_processed_total` | counter | `entity_type`, `operation`, `result` | Worker throughput. |
| `catalog_index_dlq_rows` | gauge | `environment`, `cohort`, `route_reason` | DLQ alerting; event audit stores scoped ids. |
| `catalog_index_rebuild_duration_seconds` | histogram | `scope`, `result` | Rebuild health. |
| `catalog_index_document_divergence_total` | counter | `environment`, `cohort`, `divergence_type` | Reconcile findings. |
| `catalog_meilisearch_task_failures_total` | counter | `task_type`, `error_code` | Meilisearch task failures. |

`catalog_index_tenant_outlet_health` support table:

| Field | Notes |
|---|---|
| `tenant_id`, `outlet_id` | Scoped ids for support/admin visibility; not exported as primary metric labels. |
| `cohort` | Rollout cohort or `unassigned`. |
| `freshness_p95_seconds`, `freshness_p99_seconds` | Last 5-minute window. |
| `outbox_backlog_rows`, `oldest_unprocessed_seconds`, `dlq_rows` | Tenant/outlet operational state. |
| `last_rebuild_run_id`, `last_reconcile_at`, `fallback_active` | Support diagnostics. |
| `updated_at` | Health row freshness. |

### Logs

Structured log fields:

- `request_id`, `trace_id`, `actor_id_hash`, `tenant_id`, `outlet_id`, `route`, `capability`, `result`, `error_code`.
- For search: `query_hash`, `query_length_bucket`, `locale`, `result_count_bucket`, `fallback`.
- For workers: `event_id`, `event_type`, `schema_version`, `entity_type`, `operation`, `source_version`, `worker_id`, `state_from`, `state_to`, `attempts`, `meilisearch_task_uid`.
- For admin actions: `change_ticket`, `reason_code`, `step_up_id`, `approval_id`.

Forbidden log fields: raw `q`, product names from query text, raw GTIN for denied requests, customer identifiers, raw Meilisearch request body, raw payload JSON beyond redacted debug in non-production.

### Traces

Required spans:

- `catalog.search.http`
- `catalog.search.filter_build`
- `catalog.search.meilisearch_query`
- `catalog.search.postgres_fallback`
- `catalog.gtin.lookup`
- `catalog.index.outbox_claim`
- `catalog.index.document_build`
- `catalog.index.meilisearch_task_submit`
- `catalog.index.meilisearch_task_poll`
- `catalog.index.shadow_update`
- `catalog.index.rebuild_page`
- `catalog.index.reconcile_page`

Trace attributes follow the same redaction rules as logs.

### Dashboards

Dashboard ownership and privacy:

- Producer: metrics pipeline, `catalog_index_tenant_outlet_health`, and immutable audit/event streams.
- Consumers: Platform SRE, Commerce platform owner, support leads with scoped access, and Security for denial/leakage panels.
- Owner: Platform SRE owns dashboard availability and alert routing; Commerce platform owns business interpretation of search health.
- Privacy: dashboards must not expose raw `q`, raw GTIN, product names typed by users, raw Meilisearch request bodies, or unredacted actor/customer identifiers. Tenant/outlet drilldowns read from the support health table with RBAC and audit.

Launch dashboard panels:

- Search request rate and p95 latency by environment, cohort, auth class, and provider mode.
- Search error rate by problem code.
- Index freshness p50/p95/p99.
- Outbox backlog and lag aggregate by cohort, plus top 25 tenant/outlet rows from `catalog_index_tenant_outlet_health`.
- Worker throughput and retry rate.
- DLQ count and route reasons, plus scoped drilldown from audit/support tables.
- Rebuild status and duration.
- Reconcile document-divergence repairs.
- Fallback mode active count.
- Tenant/outlet filter denial rate.
- Metric cardinality panel showing active series by metric, total active V2-018 series, and any debug metric allowlist expiry.

### Alerts

| Alert | Severity | Expression | Runbook |
|---|---|---|---|
| Catalog freshness p95 breach | P2 | cohort p95 `catalog_index_freshness_seconds` > 30s for 10m or any health row p95 > 30s for 10m | Pause low-priority jobs, inspect worker lag, repair/rebuild tenant. |
| Catalog freshness p99 breach | P3 | cohort p99 > 60s for 5m or any health row p99 > 60s for 5m | Inspect Meilisearch tasks and outbox lag. |
| DLQ nonzero | P2 | aggregate `catalog_index_dlq_rows > 0` for 15m or any health row `dlq_rows > 0` | Inspect safe error code, replay or patch codec. |
| Backlog warning | P3 | any health row backlog rows >= 40,000 for 10m | Compaction and tenant/outlet rebuild check. |
| Backlog hard cap | P1 | any health row backlog rows >= 50,000 for 5m | Incident: force compaction marker, pause low-priority catalog jobs. |
| Tenant filter denial spike | P1 | denial rate > baseline + threshold for 5m | Security investigation. |
| Meilisearch unavailable | P2 | task/query failures above threshold for 5m | Enable/verify fallback, restart or fail over Meilisearch. |
| Rebuild failed | P2 | rebuild state `failed` | Inspect run, keep active alias unchanged, rerun dry-run. |
| Metric cardinality budget breach | P2 | any primary metric > 1,000 active series or V2-018 total > 5,000 for 15m | Disable offending debug metric, roll back metric change, and open observability review. |

## Testing Plan

### Unit tests

- Filter builder always injects tenant, outlet, active, visible, sellable, and restricted-state predicates.
- Search query validator rejects empty, too long, unsupported filter, cursor mismatch, and deep browse cases.
- Document builder omits forbidden fields and exact stock quantities.
- Document id builder is stable and includes tenant/outlet/listing.
- Event codecs validate all V1 event payloads and reject unknown versions.
- Outbox state machine rejects forbidden transitions.
- Backoff schedule and DLQ routing after attempt 12.
- Query log scrubber redacts raw `q`.
- Price display fields are serialized as integer paise and never used by checkout APIs as authority.
- Metric registry test rejects forbidden labels: `tenant_id`, `outlet_id`, `listing_id`, `gtin`, `query`, and unbounded `error`.
- Source version vector comparator detects stale, missing, deleted, and rewind cases across every key in `source_versions`.

### Integration tests

- Source `store_listing` insert/update/delete writes `catalog_index_outbox` in the same transaction.
- Category, brand, product, and GTIN changes fan out to affected listing documents.
- Worker drains with `FOR UPDATE SKIP LOCKED` and two concurrent workers do not process the same row.
- Crash after Meilisearch submit before processed marking recovers by polling task uid.
- Test Postgres plus test Meilisearch validates upsert, delete, settings, alias swap, and shadow updates.
- RLS/`withTenant()` tests prove tenant listing reads occur only inside tenant context.
- Global source reads by service account cannot expose tenant rows to interactive admin routes.
- Tenant/outlet rebuild deletes only documents matching both tenant and outlet.
- Postgres fallback returns scoped results when Meilisearch is down.
- Postgres fallback ranking fixture proves exact GTIN, exact normalized name, prefix name, trigram similarity, availability rank, name sort, and listing id tie-break order.
- Full Meilisearch orphan sweep finds a document that exists only in Meilisearch and deletes it only after exact dry-run and actual delete counts match.
- Meilisearch provider log canary test proves raw `q` is absent from process logs, task logs, support bundles, crash reports, and provider sinks.
- `catalog_index_tenant_outlet_health` updates tenant/outlet backlog, lag, DLQ, fallback, and rebuild fields without exporting raw tenant/outlet ids as primary metric labels.

### E2E tests

- Customer searches a seeded tenant/outlet and sees only that outlet's sellable listings.
- Same query against another tenant/outlet returns only that tenant/outlet data.
- Cross-tenant outlet id spoof returns 403 or 404 without existence leak.
- Stale search result cannot be checked out after authoritative listing/stock changes.
- Picker GTIN lookup hits active listing, misses retired GTIN, and denies wrong outlet.
- Admin requests tenant/outlet rebuild with step-up and sees status progress.
- DLQ replay is idempotent and audited.
- Rollback flag disables Meilisearch-backed search and uses Postgres fallback.
- Fallback search returns deterministic degraded metadata and rejects an unsupported fallback cursor with `503 catalog.search_unavailable`.

### Contract tests

- OpenAPI schemas for all routes, errors, cursors, and response metadata.
- Route contract tests cover status codes and response bodies for category tree, category node, GTIN lookup, operator status, rebuild create/read, DLQ replay, and settings apply.
- Admin mutating route contract tests cover missing idempotency key, same key/same hash replay, same key/different hash conflict, 429 throttling, missing step-up, and disabled production flag.
- Generated TypeScript client compiles for web and Expo consumers.
- V2-051 event schemas have fixtures for valid, malformed, missing-field, duplicate, and unknown-version events.
- Meilisearch settings JSON snapshot matches expected searchable/filterable/sortable/ranking attributes.
- Problem codes remain stable across old/new client compatibility tests.
- Analytics and audit schemas have fixtures proving allowed fields, prohibited field rejection, retention class, and salt-version fields.

### Permission tests

- Every row in the permissions matrix has allow and deny coverage.
- Missing tenant/outlet scope denies before Meilisearch call.
- Staff from another outlet denied.
- Customer denied GTIN lookup.
- Operator denied admin rebuild/replay/settings.
- Admin missing step-up denied for rebuild/replay/settings.
- Worker payload tenant spoof rejected after source reload.

### Concurrency and recovery tests

- Duplicate outbox event insert returns unique violation or idempotent existing row.
- Two workers claim disjoint rows.
- Rebuild and incremental drain running together converge to latest source version.
- Alias swap during paginated search does not leak cross-tenant documents.
- Backlog compaction preserves latest source versions and inserts rebuild marker.
- Meilisearch task success with delayed poll does not duplicate document.
- Alias swap aborts when source, shadow, and Meilisearch counts differ by one; active alias remains unchanged.
- Deterministic sample diff aborts on a source hash mismatch and records only hashed document id evidence.

### Migration and rollout tests

- Forward migration creates tables, indexes, constraints, and flags idempotently.
- Rollback or safe-disable keeps source tables untouched and stops new Meilisearch-backed search.
- Backfill is resumable by keyset cursor.
- Large-tenant sampling proves no unbounded offset scans.
- Staging smoke covers one read, one denied permission, one outbox drain, one rebuild dry-run, one DLQ replay dry-run, one fallback search, and one dashboard/alert check.
- Rollout gate test fails when any required upstream contract evidence link is missing.
- Metric cardinality review test fails when active series exceed 1,000 per primary metric or 5,000 total V2-018 series per environment.
- Meilisearch logging rollout test runs the canary query and fails if the raw canary string is found in any configured log sink or support bundle.

## Acceptance Criteria

- API contract is generated from OpenAPI and all catalog search, category, GTIN, status, rebuild, settings, and replay routes have request/response/error schemas.
- Meilisearch active index contains only documents with non-null `tenant_id` and `outlet_id`.
- Customer and staff search calls always include server-built tenant/outlet filters.
- Search results cannot be used as checkout authority, and an E2E test proves stale search availability is blocked by checkout revalidation.
- Outbox events are registered in V2-051 with versioned fixtures and PII classification.
- Worker crash, duplicate event, unknown event version, Meilisearch outage, and DLQ replay tests pass.
- `catalog_index_document_shadow` stores and compares the full `source_versions` vector and `source_version_hash`; no stale-detection path uses a single scalar source version.
- Rebuild, reconcile, alias swap, and orphan delete require exact count equality, deterministic sample diff, full orphan sweep, abort-on-mismatch behavior, and audit evidence.
- Analytics and audit fixtures prove required payload fields, prohibited fields, salt version, retention class, and consumers for each event named in this spec.
- Raw query text is absent from logs, traces, metrics, analytics, audit rows, crash/error reports, Meilisearch server logs, task logs, support bundles, and provider log sinks.
- The Meilisearch canary log verification passes in staging and production before enabling Meilisearch-backed search.
- Metric cardinality checks prove no primary metric exports raw tenant/outlet ids and active series remain within the per-metric and total V2-018 budgets.
- Postgres fallback semantics, supported filters, sort order, cursor behavior, degraded metadata, and unsupported-feature errors pass contract and E2E tests.
- Dashboards and alerts listed above exist before production enablement.
- Rollback to Postgres fallback search is exercised in staging.
- All `BLOCKED DECISION` items are resolved with linked evidence before engineering start eligibility is granted.

## Rollout Plan

0. Resolve all `BLOCKED DECISION` items and record upstream evidence for V2-004, V2-024, V2-048, V2-050, V2-051, V2-052, and Meilisearch platform logging. No implementation merge or rollout flag enablement may bypass this gate.
1. Add schema migrations for outbox, DLQ, shadow version vector, rebuild run validation fields, tenant/outlet health table, and synonym set tables. Flags default off.
2. Deploy document builder, event codecs, worker code, OpenAPI-generated API routes, analytics/audit schemas, and cardinality-safe metrics with Meilisearch-backed search disabled.
3. Configure Meilisearch concrete index and settings in staging. Verify settings snapshot, task success, version compatibility, and raw-query logging canary.
4. Run metric cardinality review in staging. Gate fails if any primary metric has forbidden labels or exceeds the active-series budget.
5. Enable `catalog.index.capture_enabled` in staging and one internal tenant/outlet. Confirm outbox rows are produced and analytics/audit fixtures are redaction-clean.
6. Enable `catalog.index.drain_enabled` in staging. Drain, inspect freshness, shadow version vectors, tenant/outlet health rows, and DLQ.
7. Run tenant/outlet rebuild dry-run, full orphan sweep, deterministic sample diff, then real rebuild for staging seed data.
8. Enable `catalog.search.meilisearch_enabled` for internal tenant/outlet. Run search, category, GTIN, permission, stale-checkout, fallback, idempotency, throttle, and dashboard/alert smoke tests.
9. Enable one pilot tenant/outlet in production during staffed hours only after production Meilisearch logging canary and metric cardinality gates pass. Monitor freshness, backlog, DLQ, latency, denial rate, fallback state, and cardinality for one business day.
10. Expand by tenant/outlet cohorts only after no P1/P2 catalog incidents, no raw-query leakage, no cardinality breach, and p95 freshness passes for the prior cohort.
11. Keep Postgres fallback enabled until two weeks after production stability.

## Rollback Plan

Rollback is a safe disable, not data deletion.

1. Disable `catalog.search.meilisearch_enabled`; API uses Postgres fallback.
2. If indexing is causing load or bad documents, disable `catalog.index.drain_enabled`. Keep `catalog.index.capture_enabled` on unless outbox writes are causing database pressure.
3. If capture itself is unsafe, disable `catalog.index.capture_enabled`; record gap start time and schedule rebuild after fix.
4. Do not drop outbox, shadow, or rebuild tables during rollback.
5. Preserve Meilisearch concrete indexes for incident analysis unless security requires deletion.
6. After fix, run reconcile for the affected tenant/outlet and then rebuild if any capture gap occurred.
7. Re-enable in staging, then production cohort by cohort.

## Feature Flags

| Flag | Default | Owner | Behavior |
|---|---|---|---|
| `catalog.index.capture_enabled` | false | Commerce platform | Controls source transaction outbox writes where application code owns writes. DB triggers must honor equivalent platform setting. |
| `catalog.index.drain_enabled` | false | SRE/catalog | Allows workers to submit Meilisearch tasks. |
| `catalog.search.meilisearch_enabled` | false | Commerce platform | Uses Meilisearch for customer/staff search. Off means Postgres fallback or unavailable response. |
| `catalog.search.postgres_fallback_enabled` | true | Commerce platform | Allows limited fallback search during outage/rollback. |
| `catalog.index.rebuild_enabled` | false | SRE/catalog | Allows rebuild jobs outside dry-run. |
| `catalog.index.dlq_replay_enabled` | false | SRE/catalog | Allows manual DLQ replay in production. |
| `catalog.index.settings_apply_enabled` | false | SRE/catalog | Allows settings/synonym apply endpoint in production. |

No flag may disable tenant/outlet filtering, permission checks, RLS, audit logging, or query redaction.

## Release-Cut Build-Start Patch - 2026-06-16

Build-start is unblocked only for default-off indexing and API-proxied search scaffolding that treats Meilisearch as non-authoritative. Meilisearch documents, QR/barcode/search lookup results, and Postgres fallback search results are hints only; checkout preview and confirm must re-read V2-024 canonical product, listing, inventory, MRP, tax hint, visibility, outlet, and version fields inside the checkout transaction before accepting any line.

BYO import projections and search documents must be built from V2-024 canonical rows after approved import, must carry the V2-024 `source_version` or full `source_versions` vector, and must be emitted or reconciled through V2-051-registered events. Queue payloads, QR payloads, barcode strings, and search results cannot substitute for V2-024 source rows or V2-051 event evidence.

Raw query and provider logging is denied by default. Application logs, traces, metrics, analytics, audit rows, Meilisearch request/task logs, provider logs, crash reports, and support bundles must redact raw `q`, raw barcode/QR payloads when denied or unauthoritative, raw provider request/response bodies, product names typed by users, and customer identifiers; only hashes, length buckets, safe reason codes, task ids, and tenant/outlet-safe operational fields may be retained.

## Implementation Notes

- Prefer application-level outbox writes through catalog mutation helpers. DB triggers are allowed only for source tables that can be safely versioned and tested. Either path must be transactional with the source change.
- Do not embed full documents in outbox payloads. Rebuild from source rows.
- Do not use offset pagination for source rebuilds.
- Do not expose Meilisearch task details or raw errors to customers.
- Keep Meilisearch settings in repository-controlled JSON with tests.
- Use `document_hash` to skip no-op upserts and to detect divergence from source.
- Treat Meilisearch delete operations as high-risk: every delete filter must include tenant and outlet unless running a whole-index blue/green alias swap.

## Open Questions

Blocking implementation questions remain and are tracked as explicit blocked decisions.

## BLOCKED DECISION

### BD-018-1: Upstream Contract Readiness

- Owner: Architecture lead with V2-004, V2-024, V2-048, V2-050, V2-051, and V2-052 spec owners.
- Required decision: Confirm that the upstream contracts named in Dependencies are engineering-start-eligible, including auth/RLS/idempotency, catalog source version columns, feature flag audit, API versioning, outbox event registry, and audit retention fixtures.
- Engineering gate: V2-018 implementation code that depends on those contracts must not merge until evidence links are attached to the launch checklist. If any upstream contract changes the required source fields, API envelope, event schema, or audit retention behavior, V2-018 must be revised before implementation.

### BD-018-2: Meilisearch Logging and Provider Evidence

- Owner: Platform SRE with Security.
- Required decision: Select and document the deployed Meilisearch version, process configuration, hosting/provider log configuration, task-log behavior, support-bundle behavior, and retention policy that prove raw search bodies and raw `q` are not persisted.
- Engineering gate: Meilisearch-backed search must remain disabled in staging and production until the canary query verification passes for every configured log sink and support bundle path. If the selected Meilisearch deployment cannot suppress or prove absence of raw query persistence, production enablement is blocked and the platform must choose a different deployment or provider configuration.

Resolved old-spec decisions:

- The canonical outbox table is `catalog_index_outbox`, not `master_product_outbox` or `catalog_outbox`. If migration compatibility is required, create read-only compatibility views with deprecation dates.
- The Meilisearch document primary key is `<tenant_id>:<outlet_id>:<listing_id>`. Customer search indexes tenant/outlet listing documents only.
- Freshness is measured with `catalog_index_document_shadow.last_indexed_at` plus histogram metrics. `processed_at` alone is not precise enough.

Non-blocking follow-ups:

- V2-041 owns long-term synonym governance and additional launch languages.
- V2-062 may expand outlet routing; this spec already reserves `outlet_id` as a first-class search filter.
- Direct-to-Meilisearch tenant tokens remain disabled unless a later security review approves them.

## Definition of Done

- All `BLOCKED DECISION` items are resolved with dated owner approval and evidence links.
- All acceptance criteria pass in CI or staged rollout evidence.
- The OpenAPI and event schemas are merged before implementation code uses the routes/events.
- The shadow/source-version vector migration is live and reconcile proves no stale, missing, or orphaned documents for the pilot scope.
- Meilisearch raw-query logging canary verification passes for application, provider, task, crash, and support-bundle logs.
- Metric cardinality review passes and dashboards use the tenant/outlet health table for scoped drilldowns.
- The production dashboard and alerts exist with owners.
- Staging rollback to Postgres fallback has been exercised.
- A pilot tenant/outlet has completed one business-day soak without P1/P2 catalog indexing incidents.
