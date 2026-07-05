# V2-029 Upload Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:using-git-worktrees` before implementation, then use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement Phase 1 stock sheet and product image upload metadata, signed upload creation, finalize, scan/processing state, and safe readiness references.
**Architecture:** `internal/uploads` owns upload lifecycle state and safe metadata. Clients receive signed upload instructions and never send large binary JSON bodies; downstream V2-033/V2-025/V2-024 consumers only receive clean, scan-approved references.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, sqlc, Postgres 16.8, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3.

---

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; each task below names its branch.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for all mutating APIs.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for filenames, object keys, signed URLs, logs, events, support output, scanner payloads, and evidence.
- [ ] Use `superpowers:systematic-debugging` before fixing failed upload, scanner, image, or contract tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `zapna-slice-review-verdict` for independent review.

## Task V2-029-01: Upload Schema, RLS, And Queries

**Worktree:** `.worktrees/v2-029-schema` on branch `codex/v2-029-schema`

**Files:**
- Create: `services/core/migrations/202607050029_v2_029_upload_objects.sql`
- Create: `services/core/internal/db/queries/v2_029_uploads.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/db/queries_v2_029_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`

- [ ] Write failing tests for `upload_object` and `product_image_variant` constraints, RLS, wrong store/outlet denial, and clean-readiness queries.
- [ ] Implement only `stock_sheet` and `product_image` upload kinds.
- [ ] Add lifecycle states, scan states, processing states, checksum, sealed `storage_ref`, timestamps, uploader, and clean product image variants.
- [ ] Ensure quarantined, failed, deleted, and non-clean uploads are unavailable to parser, publish, catalog, and storefront queries.

Run:

```powershell
corepack pnpm db:migration:check --report json --spec V2-029
Push-Location services/core; go test ./internal/db -run 'TestV2029|TestRLS' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0` or a documented missing `ZAPNA_TEST_DATABASE_URL` blocker.

## Task V2-029-02: Upload Domain Rules

**Worktree:** `.worktrees/v2-029-domain` on branch `codex/v2-029-domain`

**Files:**
- Create: `services/core/internal/uploads/types.go`
- Create: `services/core/internal/uploads/validation.go`
- Create: `services/core/internal/uploads/validation_test.go`
- Create: `services/core/internal/uploads/store.go`

- [ ] Write failing tests for allowed kinds, allowed CSV/XLSX/image content types, size limits, SHA-256 format, lifecycle transitions, safe metadata shaping, and disabled raw object-key exposure.
- [ ] Implement validators for declared content type, detected content type, size, checksum, original filename display value, and state transitions.
- [ ] Return exact problem codes: `upload.kind_not_allowed`, `upload.content_type_not_allowed`, `upload.size_limit_exceeded`, `upload.checksum_mismatch`, `upload.not_finalized`, `upload.scan_pending`, `upload.quarantined`, `upload.deleted`, `upload.wrong_store_or_outlet`, `upload.feature_disabled`.

Run:

```powershell
Push-Location services/core; go test ./internal/uploads -run TestValidation -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-029-03: Signed Upload Creation APIs

**Worktree:** `.worktrees/v2-029-signed-create` on branch `codex/v2-029-signed-create`

**Files:**
- Create: `services/core/internal/uploads/create_handlers.go`
- Create: `services/core/internal/uploads/create_handlers_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/route_record.go`

- [ ] Write failing tests for `POST /v1/uploads/stock-sheets` and `POST /v1/uploads/product-images`.
- [ ] Require auth context, capability, `store_id`, `outlet_id`, `Idempotency-Key`, and disabled-by-default flags `uploads.stock_sheet.enabled` and `uploads.product_image.enabled`.
- [ ] Return signed upload instructions and safe metadata only; do not accept large binary bodies in JSON APIs.
- [ ] Ensure signed URLs and object-store keys are never logged, emitted in events, exposed to support views, or stored in downstream payloads.

Run:

```powershell
Push-Location services/core; go test ./internal/uploads ./internal/httpserver -run 'TestCreateUpload|TestUploadRoutes' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-029-04: Finalize And Scanner Queue

**Worktree:** `.worktrees/v2-029-finalize` on branch `codex/v2-029-finalize`

**Files:**
- Create: `services/core/internal/uploads/finalize.go`
- Create: `services/core/internal/uploads/finalize_test.go`
- Create: `services/core/internal/uploads/postgres_store.go`
- Modify: `services/core/internal/api/problem.go`

- [ ] Write failing tests for `POST /v1/uploads/{upload_id}/finalize`.
- [ ] Verify object metadata, checksum, size, detected content type, and tenant/store/outlet ownership.
- [ ] Move cleanable uploads through `uploaded`, `finalize_pending`, and `scan_queued`; fail closed on mismatches.
- [ ] Keep scanner-unavailable uploads in `scan_queued` or `scanning`; downstream readiness endpoints must fail closed.

Run:

```powershell
Push-Location services/core; go test ./internal/uploads -run 'TestFinalize|TestScannerQueue' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-029-05: Scan And Product Image Processing

**Worktree:** `.worktrees/v2-029-scan-images` on branch `codex/v2-029-scan-images`

**Files:**
- Create: `services/core/internal/uploads/scanner.go`
- Create: `services/core/internal/uploads/scanner_test.go`
- Create: `services/core/internal/uploads/image_processing.go`
- Create: `services/core/internal/uploads/image_processing_test.go`
- Create: `services/core/internal/jobs/upload_scan.go`

- [ ] Write failing tests for scanner clean, infected, failed, unavailable, and retry-safe state transitions.
- [ ] For stock sheets, perform safety checks only; do not parse rows, map columns, approve catalog changes, or publish listings.
- [ ] For product images, strip metadata before creating `thumbnail`, `listing`, and `detail` variants with safe public refs.
- [ ] Prove EXIF/location metadata, raw scanner payloads, object keys, and signed URLs are scrubbed from logs and evidence.

Run:

```powershell
Push-Location services/core; go test ./internal/uploads ./internal/jobs -run 'TestScan|TestImageProcessing' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-029-06: Metadata, Cancel, And Readiness APIs

**Worktree:** `.worktrees/v2-029-readiness` on branch `codex/v2-029-readiness`

**Files:**
- Create: `services/core/internal/uploads/readiness_handlers.go`
- Create: `services/core/internal/uploads/readiness_handlers_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`

- [ ] Write failing tests for `GET /v1/uploads/{upload_id}`, `POST /v1/uploads/{upload_id}/cancel`, `GET /v1/internal/uploads/{upload_id}/ready-for-parse`, and `GET /v1/internal/uploads/{upload_id}/ready-image`.
- [ ] Return safe metadata and state for authorized reads.
- [ ] Cancel only non-ready uploads owned by the scoped tenant/store/outlet.
- [ ] Make internal readiness return clean stock-sheet metadata and clean image variants only.

Run:

```powershell
Push-Location services/core; go test ./internal/uploads -run 'TestReadiness|TestCancel|TestMetadata' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-029-07: Contracts, Flags, Evidence, And Review

**Worktree:** `.worktrees/v2-029-contracts` on branch `codex/v2-029-contracts`

**Files:**
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`
- Modify: feature flag registry file owned by V2-048; resolve through `docs/plans/V2-048-feature-flags-kill-switches` before editing.
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/observability-gate.ts`
- Create: `docs/release/production-readiness/v2-029/reviewer-packet.md`

- [ ] Add exact V2-029 routes, problem codes, operation IDs, generated client surface, and flags.
- [ ] Register flags: `uploads.stock_sheet.enabled`, `uploads.product_image.enabled`, `uploads.scan.enforce`, `uploads.product_image.public_variants.enabled`, `uploads.emergency_pause`.
- [ ] Add evidence for bad checksum, oversized file, unsupported type, scan pending, quarantined file, disabled flag, wrong tenant/outlet, EXIF strip, no raw key leakage, and safe readiness.
- [ ] Request independent review using `zapna-slice-review-verdict`.

Run:

```powershell
corepack pnpm api:generate --report json --spec V2-029
corepack pnpm api:lint --report json --spec V2-029
corepack pnpm api:check-drift --report json --spec V2-029
corepack pnpm api:compat --report json --spec V2-029
corepack pnpm flags:contract
corepack pnpm repo:test:unit --report json
corepack pnpm repo:typecheck --report json
```

Expected: exit `0`; production readiness remains blocked until independent review returns `APPROVE_PRODUCTION_READY`.

## Out Of Scope

- [ ] Do not implement a generic upload platform, file manager, support attachments, customer uploads, public raw bucket, OCR, parsing, mapping, publish decisions, duplicate catalog logic, POS writeback, live POS/ERP, Frappe, ERPNext, POSNext, live Tally, ODBC, or local-agent behavior.
