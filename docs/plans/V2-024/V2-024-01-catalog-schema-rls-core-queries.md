# V2-024 Catalog Schema RLS Core Queries Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the durable V2-024 catalog tables, forced RLS policies, constraints, sqlc query surface, and DB gates for Phase 1 one-store catalog authority.
**Architecture:** Goose migrations define tenant-aware `store`, `outlet`, `category`, `product`, `listing`, `stock_snapshot`, and `catalog_publish_ledger` tables. SQLC query files expose scoped reads and writes for later catalog domain code, while DB gates prove RLS, paise, quantity, and publish-lineage invariants.
**Tech Stack:** Postgres 16.8, goose v3, pgx v5, sqlc, Go 1.26.4, Node.js 22.16.0, pnpm 10.12.1.

---

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- All V2-024 implementation and review agents must work on PR #1 by attaching commits, verification evidence, and review notes there unless the user explicitly requests a separate PR.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Required sections: Core Data Model, Catalog Guards, State Machine, Verification Evidence, Definition Of Done
- Upstream foundation: `docs/plans/V2-004/V2-004-01-data-rls-tenant-context.md`
- Existing DB roots: `services/core/migrations`, `services/core/internal/db`, `services/core/internal/db/queries`, and `services/core/sqlc.yaml`
- Existing DB gate roots: `scripts/repo/db-gate.ts` and `scripts/repo/db-gate.test.mjs`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-paise-discipline`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for fixtures, gate output, and release evidence.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for failed migration, RLS, sqlc, or DB gate output.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/migrations/202607090024_v2_024_catalog_core.sql`
- Create: `services/core/internal/db/queries/v2_024_catalog.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/db/v2_024_catalog_queries_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Add failing DB gate tests that expect V2-024 tables, forced RLS, tenant/store/outlet scope, money as paise integers, quantity as integer or fixed-scale text, listing MRP checks, publish ledger lineage, and no float columns.
- [ ] Run `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-024"` and confirm the new V2-024 checks fail because the migration is absent.
- [ ] Create an expand-only migration for `store` with `tenant_id`, `store_id`, `name`, `status`, `created_at`, `updated_at`, status check `setup|active|paused|closed`, and forced RLS using transaction-local `app.tenant_id`.
- [ ] Create `outlet` with `tenant_id`, `store_id`, `outlet_id`, `name`, `status`, `created_at`, `updated_at`, a tenant/store foreign key to `store`, status check `setup|active|paused|closed`, and forced RLS.
- [ ] Create `category` with `tenant_id`, `store_id`, `outlet_id`, `category_id`, nullable `parent_category_id`, `display_name`, `sort_order`, `status`, timestamps, parent tree constraints scoped to the same tenant/store/outlet, status check `active|hidden`, and forced RLS.
- [ ] Create `product` with `tenant_id`, `store_id`, `outlet_id`, `product_id`, `display_name`, nullable `brand`, `pack_size`, `unit_of_measure`, nullable `barcode`, nullable `local_sku`, nullable `image_upload_id`, `status`, timestamps, status check `draft|published|hidden|archived`, V2-029 image reference column only, and forced RLS.
- [ ] Create `listing` with `tenant_id`, `store_id`, `outlet_id`, `listing_id`, `product_id`, `category_id`, nullable `mrp_paise`, nullable `selling_price_paise`, `is_orderable`, `status`, `source_import_run_id`, `version`, timestamps, status check `draft|published|hidden|out_of_stock|archived`, `selling_price_paise <= mrp_paise` when both are present, non-negative paise checks, same-scope product/category foreign keys, and forced RLS.
- [ ] Create `stock_snapshot` with `tenant_id`, `store_id`, `outlet_id`, `stock_snapshot_id`, `listing_id`, `quantity_available`, `stock_state`, `source_import_run_id`, `freshness_at`, `version`, timestamps, stock state check `in_stock|low_stock|out_of_stock|unknown|paused`, same-scope listing foreign key, and forced RLS.
- [ ] Store `stock_snapshot.quantity_available` as the chosen fixed-scale representation for Phase 1, either integer units or text decimal guarded by a fixed-scale regex; do not use `real`, `double precision`, or unconstrained numeric scale.
- [ ] Create `catalog_publish_ledger` with `tenant_id`, `store_id`, `outlet_id`, `publish_ledger_id`, `source_import_run_id`, `actor_id`, `approved_by_actor_id`, `approved_at`, `classification`, `before_hash`, `after_hash`, product/listing/stock/category row counts, `idempotency_key_hash`, `created_at`, classification check for `applied|failed|repair_required|rolled_forward|rolled_back`, and forced RLS.
- [ ] Add scoped indexes for category sort order, product barcode/local SKU lookup, published listings by category, stock by listing, source import lineage, and publish ledger by source import run.
- [ ] Add duplicate barcode/local SKU detection indexes scoped by tenant/store/outlet; keep duplicates reviewable by the publish domain rather than enforcing global uniqueness.
- [ ] Add SQLC queries for published category list, published listing list, listing detail, publish upsert of category/product/listing/stock, checkout snapshot read, visibility overlay update, publish ledger insert, and publish ledger lookup by source import run.
- [ ] Update `services/core/sqlc.yaml` so generated code includes `services/core/internal/db/queries/v2_024_catalog.sql`.
- [ ] Add Go query tests that compile the generated V2-024 query interface and exercise tenant-scoped fixture rows.
- [ ] Extend real Postgres RLS integration tests to prove no-context denial, tenant A cannot read tenant B catalog rows, outlet A cannot update outlet B listing rows, and tenant context does not leak across pooled transactions.
- [ ] Extend `db:migration:check --spec V2-024` so it reports V2-024 table presence, forced RLS, paise columns, quantity representation, MRP check, no float columns, and publish ledger lineage.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-024"
corepack pnpm db:migration:check --report json --spec V2-024
Push-Location services/core; go test ./internal/db -run "TestV2024|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/db -run "TestV2024CatalogRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- DB gate tests pass for the V2-024 schema checks and fail when any required table, forced RLS policy, paise check, quantity check, MRP check, or ledger lineage field is removed.
- `db:migration:check --spec V2-024` emits JSON evidence listing the V2-024 tables and invariants.
- Go query tests compile and pass against generated sqlc code.
- Real Postgres RLS tests prove tenant/outlet isolation and no pooled tenant-context leak.
- If Postgres is unavailable, integration verification is blocked with the exact missing `ZAPNA_TEST_DATABASE_URL` or service startup blocker.

## Acceptance Criteria

- [ ] The V2-024 schema contains `store`, `outlet`, `category`, `product`, `listing`, `stock_snapshot`, and `catalog_publish_ledger`.
- [ ] Every operational row that needs catalog authority carries `tenant_id`, `store_id`, and `outlet_id`.
- [ ] Forced RLS protects every tenant-scoped V2-024 table.
- [ ] Money is stored only as integer paise and quantity persistence uses only the chosen fixed-scale representation.
- [ ] Listing constraints reject selling price above MRP where MRP applies.
- [ ] SQLC exposes the minimal query surface needed by later V2-024 slices without adding global catalog or POS/ERP query surfaces.
