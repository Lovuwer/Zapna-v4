spec_id: V2-018
title: Phase 1 Postgres Catalog Search
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires catalog journey evidence
updated_at: 2026-08-10

# V2-018: Phase 1 Postgres Catalog Search

Phase 1 serves deterministic search for the sole pilot outlet from current
V2-024 Postgres catalog facts. Results include only published, visible,
image-ready, orderable listings and return current integer-paise price and
stock. Empty, no-result, invalid, and provider/database failure states are
explicit.

A bounded normalized text query may match approved product name, category, and
source-backed aliases. Search input is scrubbed from routine logs. Stable
ordering and pagination must be testable; personalization is not required.

Meilisearch, Elasticsearch, indexing outboxes/workers, typo-learning systems,
vector/semantic search, voice search, ranking ML, click analytics, and
multi-store indexes are deferred. The legacy filename does not activate them.

The customer catalog journey must find the real uploaded product by its
approved name and return the same listing/price/stock as the PDP.
