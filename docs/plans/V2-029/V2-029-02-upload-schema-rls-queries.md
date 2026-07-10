# V2-029 Upload Schema RLS Queries Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add durable, forced-RLS persistence for V2-029 upload objects, processed image variants, and upload-domain guard policy.

**Architecture:** One expand-only migration creates scoped upload records and a small policy table. SQLC exposes only the writes and safe reads required by V2-029 handlers and workers. Storage references remain sealed internal data and are absent from externally shaped queries.

**Tech Stack:** Postgres 16.8, goose v3, pgx v5, sqlc, Go 1.26.4, existing V2-004 tenant transaction helpers.

---

## Source Inputs

- Primary spec sections: Core Data Model, Upload Guards, State Machine, Verification Evidence.
- Upstream data foundation: `docs/plans/V2-004/V2-004-01-data-rls-tenant-context.md`.
- Catalog scope records: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md`.
- Existing DB roots: `services/core/migrations`, `services/core/internal/db/queries`, `services/core/internal/db`, `services/core/sqlc.yaml`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/migrations/202607100029_v2_029_uploads.sql`
- Create: `services/core/internal/db/queries/v2_029_uploads.sql`
- Modify: `services/core/sqlc.yaml`
- Create or modify generated: `services/core/internal/db/queries_v2_029.go`
- Create: `services/core/internal/db/v2_029_upload_queries_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing DB-gate tests requiring `upload_object`, `product_image_variant`, and `upload_guard_policy`; tenant/store/outlet columns; forced RLS; constrained lifecycle fields; and absence of public storage-reference columns in safe query output.
- [ ] Run `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-029"` and confirm it fails because the migration and checks do not exist.
- [ ] Create `upload_object` with tenant, store, outlet, opaque upload ID, allowed kind, lifecycle state, display-only original filename, declared/detected type, final size, SHA-256, sealed storage reference, scan state, processing state, uploader, lifecycle timestamps, and deletion timestamp.
- [ ] Constrain kind to `stock_sheet|product_image`; constrain state to `requested|uploaded|finalize_pending|scan_queued|scanning|processing|ready|cancelled|failed_validation|failed_processing|quarantined|deleted`; constrain scan state to `not_required|queued|clean|infected|failed`.
- [ ] Create `product_image_variant` with opaque variant ID, parent upload ID, tenant/store/outlet scope, required variant name `thumbnail|listing|detail`, immutable content hash, dimensions, and safe public reference. Add same-scope foreign-key enforcement to the parent image upload.
- [ ] Create `upload_guard_policy` with tenant/store/outlet scope, guard key, enabled value, updater actor reference, and timestamps. Seed only the V2-029 keys with spec defaults: stock-sheet and product-image create off, scan enforcement on, public variants off, emergency pause off.
- [ ] Apply forced RLS and tenant/store/outlet checks to all three tables. Do not give ordinary tenant reads access to sealed storage references, raw scanner output, or signed transfer material.
- [ ] Add scoped indexes for upload lookup, upload state/scan work pickup, checksum lookup, uploader history, image parent/variant retrieval, and guard lookup. Do not add a global dedup uniqueness constraint.
- [ ] Add SQLC queries for scoped create, get-for-finalize, guarded state transition, worker pickup, safe metadata read, cancel, clean stock-sheet readiness, clean image readiness, variant insert, and guard snapshot lookup.
- [ ] Add Go query and real Postgres RLS tests for no-context denial, cross-tenant denial, cross-outlet denial, sealed-reference omission from safe projections, and pooled tenant-context isolation.
- [ ] Extend `db:migration:check --spec V2-029` with table, constraint, forced-RLS, scope, checksum, and non-public-storage evidence.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-029"
corepack pnpm db:migration:check --report json --spec V2-029
Push-Location services/core; go test ./internal/db -run "TestV2029|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/db -run "TestV2029UploadRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] All upload-domain records are tenant/store/outlet scoped and forced-RLS protected.
- [ ] Only the two V2-029 kinds and their declared states can persist.
- [ ] Image variants can exist only for scoped product-image uploads.
- [ ] Safe projections cannot return sealed object references or signed transfer URLs.
- [ ] Guard policy is upload-owned, seeded to spec defaults, and independent of V2-048.
