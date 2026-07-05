# V2-024 Catalog Model Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:using-git-worktrees` before implementation, then use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the Phase 1 one-store catalog, listing, price, stock, snapshot, and publish-ledger model that becomes authoritative only after V2-025 approved publish.
**Architecture:** A narrow `internal/catalog` service owns validation and orchestration over Postgres records scoped by tenant, `store_id`, and `outlet_id`. Customer reads and checkout snapshots re-read published V2-024 records only; operator overlays can hide, unhide, or pause existing listings without changing product, price, or stock.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, sqlc, Postgres 16.8, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3.

---

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; each task below names its branch.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for `/v1/internal/catalog/publish`, `/v1/internal/catalog/listings/{listing_id}/snapshot`, and `/v1/operator/catalog/listings/{listing_id}/visibility`.
- [ ] Use `superpowers:zapna-paise-discipline` for `mrp_paise` and `selling_price_paise`.
- [ ] Use `superpowers:systematic-debugging` before fixing failed migration, RLS, route, or snapshot tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `zapna-slice-review-verdict` for independent review.

## Source Inputs

- Spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Guardrail plan: `docs/plans/V2-032`
- Foundation plan references: `docs/plans/V2-004`, `docs/plans/V2-026`, `docs/plans/V2-048-feature-flags-kill-switches`, and `docs/plans/V2-050`

## Task V2-024-01: Catalog Schema, RLS, And Core Queries

**Worktree:** `.worktrees/v2-024-schema` on branch `codex/v2-024-schema`

**Files:**
- Create: `services/core/migrations/202607050024_v2_024_catalog_core.sql`
- Create: `services/core/internal/db/queries/v2_024_catalog.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/db/queries_v2_024_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`

- [ ] Write failing migration and RLS tests for `store`, `outlet`, `category`, `product`, `listing`, `stock_snapshot`, and `catalog_publish_ledger`.
- [ ] Implement tables with `tenant_id`, `store_id`, and `outlet_id`; `tenant_id` supports RLS and never replaces store/outlet scope.
- [ ] Add enum/check constraints for all spec statuses, integer `*_paise` money fields, fixed-scale quantity strings or integer quantity, version columns, source import lineage, and `selling_price_paise <= mrp_paise` where MRP applies.
- [ ] Add SQLC queries for published categories/listings, listing detail, publish upsert, stock update, checkout snapshot read, visibility overlay, and ledger write.
- [ ] Verify no floats are used for money or quantity persistence.

Run:

```powershell
corepack pnpm db:migration:check --report json --spec V2-024
Push-Location services/core; go test ./internal/db -run 'TestV2024|TestRLS' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`; if `ZAPNA_TEST_DATABASE_URL` is missing, record that exact blocker and do not claim the slice complete.

## Task V2-024-02: Catalog Domain Validation

**Worktree:** `.worktrees/v2-024-domain` on branch `codex/v2-024-domain`

**Files:**
- Create: `services/core/internal/catalog/types.go`
- Create: `services/core/internal/catalog/validation.go`
- Create: `services/core/internal/catalog/validation_test.go`
- Create: `services/core/internal/catalog/store.go`

- [ ] Write failing tests for product/listing/stock state machines, required category for published listings, price above MRP rejection, wrong store/outlet rejection, duplicate barcode/local SKU publish warnings, and no global dedup behavior.
- [ ] Implement catalog value types and validators that keep price on `listing`; do not create a pricing engine.
- [ ] Add helper boundaries for fixed-scale quantity strings and integer paise fields using named conversions only.
- [ ] Return stable problem codes exactly from the spec: `catalog.listing_not_found`, `catalog.listing_not_published`, `catalog.price_above_mrp`, `catalog.stock_unavailable`, `catalog.stock_unknown`, `catalog.stale_version`, `catalog.wrong_store_or_outlet`, `catalog.publish_not_approved`, `catalog.feature_disabled`.

Run:

```powershell
Push-Location services/core; go test ./internal/catalog -run TestValidation -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-024-03: Published Read APIs

**Worktree:** `.worktrees/v2-024-published-reads` on branch `codex/v2-024-published-reads`

**Files:**
- Create: `services/core/internal/catalog/read_handlers.go`
- Create: `services/core/internal/catalog/read_handlers_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/openapi.go`

- [ ] Write failing handler tests for `GET /v1/catalog/categories`, `GET /v1/catalog/listings`, and `GET /v1/catalog/listings/{listing_id}`.
- [ ] Gate reads behind `catalog.published_reads.enabled`.
- [ ] Return only tenant/store/outlet-scoped published visible records; search text is DB filtering only.
- [ ] Prove pending uploads, staged rows, Gemini suggestions, source files, search projections, and client caches are never read authority.

Run:

```powershell
Push-Location services/core; go test ./internal/catalog ./internal/httpserver -run 'TestCatalogRead|TestV2024' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-024
```

Expected: exit `0`.

## Task V2-024-04: Approved Publish Apply

**Worktree:** `.worktrees/v2-024-publish-apply` on branch `codex/v2-024-publish-apply`

**Files:**
- Create: `services/core/internal/catalog/publish.go`
- Create: `services/core/internal/catalog/publish_test.go`
- Create: `services/core/internal/catalog/postgres_store.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/problem.go`

- [ ] Write failing tests for `POST /v1/internal/catalog/publish` requiring `catalog.publish_apply.enabled`, idempotency, tenant scope, and V2-025 approved apply evidence.
- [ ] Apply category/product/listing/price/stock changes atomically and write `catalog_publish_ledger` before/after hashes, actor, row counts, and rollback/repair classification.
- [ ] Reject missing approval with `catalog.publish_not_approved`.
- [ ] Block half-applied imports and prove source files, staged rows, and AI suggestions do not publish directly.

Run:

```powershell
Push-Location services/core; go test ./internal/catalog -run 'TestPublish|TestLedger|TestIdempotency' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-024-05: Checkout Snapshot Authority

**Worktree:** `.worktrees/v2-024-checkout-snapshot` on branch `codex/v2-024-checkout-snapshot`

**Files:**
- Create: `services/core/internal/catalog/snapshot.go`
- Create: `services/core/internal/catalog/snapshot_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`

- [ ] Write failing tests for `POST /v1/internal/catalog/listings/{listing_id}/snapshot`.
- [ ] Gate snapshots behind `catalog.ordering.enabled`; block new snapshots when `catalog.emergency_pause_new_orders` is active while preserving reads.
- [ ] Re-read V2-024 records and reject stale version, hidden listing, archived listing, wrong store/outlet, invalid price/MRP, unknown stock, out-of-stock, and quantity above available.
- [ ] Freeze listing, product, price, stock version, and source import refs only; do not add order lifecycle, payment, reservation, picker, or rider logic.

Run:

```powershell
Push-Location services/core; go test ./internal/catalog -run TestSnapshot -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-024-06: Operator Visibility Overlay

**Worktree:** `.worktrees/v2-024-visibility` on branch `codex/v2-024-visibility`

**Files:**
- Create: `services/core/internal/catalog/visibility.go`
- Create: `services/core/internal/catalog/visibility_test.go`
- Modify: `services/core/internal/audit/audit.go`
- Modify: `services/core/internal/httpserver/server.go`

- [ ] Write failing tests for `POST /v1/operator/catalog/listings/{listing_id}/visibility`.
- [ ] Gate with `catalog.operator_visibility.enabled`, capability checks, idempotency, reason code, and audit.
- [ ] Allow only hide, unhide, or pause of existing listings.
- [ ] Prove the overlay cannot create products, change price, change stock, or bypass V2-025 approved publish.

Run:

```powershell
Push-Location services/core; go test ./internal/catalog ./internal/audit -run 'TestVisibility|TestCatalogAudit' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-024-07: API Contracts, Flags, And Evidence

**Worktree:** `.worktrees/v2-024-contracts` on branch `codex/v2-024-contracts`

**Files:**
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`
- Modify: `packages/api-client-ts/openapi-client-manifest.json`
- Modify: feature flag registry file owned by V2-048; resolve through `docs/plans/V2-048-feature-flags-kill-switches` before editing.
- Modify: `scripts/repo/api-gate.ts`
- Create: `docs/release/production-readiness/v2-024/reviewer-packet.md`

- [ ] Add exact V2-024 routes, operation IDs, problem codes, idempotency headers, capability annotations, and generated client exports using existing V2-050 tooling.
- [ ] Register flags exactly: `catalog.published_reads.enabled`, `catalog.publish_apply.enabled`, `catalog.ordering.enabled`, `catalog.operator_visibility.enabled`, `catalog.emergency_pause_new_orders`.
- [ ] Add release evidence for publish fixtures, checkout snapshot failures, rollback/repair ledger smoke, and no forbidden Phase 1 scope.
- [ ] Request independent review using `zapna-slice-review-verdict`.

Run:

```powershell
corepack pnpm api:generate --report json --spec V2-024
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm api:check-drift --report json --spec V2-024
corepack pnpm api:compat --report json --spec V2-024
corepack pnpm flags:contract
corepack pnpm repo:test:unit --report json
corepack pnpm repo:typecheck --report json
```

Expected: exit `0`; production readiness remains blocked until independent review returns `APPROVE_PRODUCTION_READY`.

## Out Of Scope

- [ ] Do not implement marketplace/global catalog, global dedup platform, live POS/ERP/Tally/Frappe/POSNext, local agents, promotions, GST invoice automation, returns/RTO, wallet, loyalty, route optimization, 3PL, Meilisearch, AI direct publish, or POS writeback.
- [ ] Do not display product images except through clean V2-029 `image_upload_id` references approved for attachment.
