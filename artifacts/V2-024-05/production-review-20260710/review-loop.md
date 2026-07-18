# V2-024-05 Production Review Loop

Slice: `V2-024-05`
Review stance: production readiness for declared slice scope only.
Reviewer model policy: independent `gpt-5.4` reviewers with `xhigh` reasoning for auth, tenant, idempotency, API contract, audit, and checkout-authority surfaces.

## Round 1

Reviewer focus: route/security/audit/idempotency/API contract.

Valid material findings:

- P1: Production runtime advertised `/v1/internal/catalog/listings/{listing_id}/snapshot` but did not wire `CatalogSnapshotDataSource`, `CatalogSnapshotRouteSecurityResolver`, or checkout-specific guard fields.
- P1: Route declared `catalog.checkout.snapshot.created` and `audit.write_unavailable`, but handler had no audit writer and no fail-closed audit path.

Fixes:

- Wired production snapshot datasource and dedicated checkout snapshot service-token resolver in `services/core/cmd/core/main.go`.
- Added runtime config/env validation for `ZAPNA_CORE_CATALOG_ORDERING_ENABLED` requiring durable catalog DB and snapshot service-token auth.
- Populated `CatalogGuardSnapshot.OrderingEnabled`, `EmergencyPauseNewOrders`, and `CheckoutRevalidationNeeded`.
- Passed audit writer through `services/core/internal/httpserver/server.go` and implemented fail-closed snapshot creation/rejection audit writes in `services/core/internal/catalog/snapshot.go`.

Reviewer focus: catalog domain/source authority/stock correctness.

Valid material finding:

- P1: Published listing with missing `stock_snapshot` row could classify as `catalog.publish_not_approved`, an undeclared and wrong checkout stock failure.

Fix:

- Updated checkout eligibility validation so missing listing authority maps to `catalog.listing_not_published` and missing stock authority maps to `catalog.stock_unavailable`; added regression coverage.

## Round 2

Reviewer focus: data/domain re-review after fixes.

Outcome:

- `APPROVE_SLICE_SCOPE`

Reviewer focus: route/security/audit/API contract re-review after fixes.

Valid material finding:

- P1: `CatalogSnapshotRequest.source_authority` enum lacked `x-zapna-enum-mode`; `corepack pnpm api:compat --report json --spec V2-024` failed with `missing enum mode: openapi.components.schemas.CatalogSnapshotRequest.properties.source_authority`.

Fix:

- Added closed enum-mode metadata for `CatalogSnapshotRequest.source_authority` in `services/core/internal/api/openapi.go`.
- Added OpenAPI regression assertion in `services/core/internal/api/openapi_test.go`.
- Regenerated OpenAPI/client artifacts and reran `api:compat`.

## Round 3

Reviewers:

- Curie, `gpt-5.4`, `xhigh`
- Maxwell, `gpt-5.4`, `xhigh`

Scope:

- Re-review final diff for V2-024-05 only.
- Confirm prior P1 findings are fixed: production wiring, fail-closed audit, missing-stock classification, and `source_authority` enum mode.

Outcomes:

- Curie: `APPROVE_SLICE_SCOPE`
- Maxwell: blocked on two P1 production findings.

Valid material findings:

- P1: Production runtime required checkout snapshot service-token auth whenever catalog ordering was enabled, even on public listeners where `/v1/internal/catalog/listings/{listing_id}/snapshot` is hidden.
- P1: The snapshot OpenAPI/generated client contract omitted required `X-Internal-API-Version` and `api.internal_version_unsupported`; the new header enum also needed `x-zapna-enum-mode`.

Fixes:

- Scoped `validateRuntimeCatalogSnapshotConfig` DB/token requirements to internal listeners when ordering is enabled; added public-listener and internal-listener regression coverage in `services/core/cmd/core/main_test.go`.
- Added required `X-Internal-API-Version` to `catalogSnapshotInput`, added `api.internal_version_unsupported` to the snapshot route record, added closed enum-mode metadata for the header, and added OpenAPI regression assertions.
- Regenerated OpenAPI and TypeScript client artifacts; reran `api:generate`, `api:compat`, and `api:lint`.

## Round 4

Reviewers:

- Epicurus, `gpt-5.4`, `xhigh`
- McClintock, `gpt-5.4`, `xhigh`

Outcome:

- Epicurus: `APPROVE_SLICE_SCOPE`
- McClintock: blocked on one P2 production verifier finding.

Valid material finding:

- P2: `TestRuntimeStorefrontMetricRecorderStoresSamplesAndExportsPrometheus` still expected 13 storefront samples after adding `storefront_api_catalog_snapshot_total`, so the focused observability verifier failed with `StorefrontMetricSamples len = 14, want 13`.

Fix:

- Replaced the stale hard-coded sample count with a count derived from the exact counter and histogram names recorded in the test.
- Reran the focused observability regression and the full slice verification set.

## Final Round

Reviewer:

- Herschel, `gpt-5.4`, `xhigh`

Outcome:

- `APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` for future full-spec gate only; no remaining slice-owned P1/P2 material production findings.
