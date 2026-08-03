# V2-029 Fresh-Produce Product Compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development`
> (recommended) or `executing-plans` to implement this plan task-by-task. Steps
> use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Extend the existing V2-029 upload module with the distinct
`fresh_produce_sheet` kind while reusing the accepted stock-sheet validation,
scan, processing, readiness, storage, and recovery behavior.

**Architecture:** `internal/uploads` remains the single deep upload module.
`fresh_produce_sheet` is a separate kind and guard, but both sheet kinds pass
through one private sheet-kind predicate and the same size, MIME, structural
safety, scanner, worker, readiness, exact-version source, and recovery seams.
This slice adds no route registration, migration, SQLC change, shared job
registration, OpenAPI artifact, generated client, or runtime composition.

**Tech Stack:** Go 1.26.4, existing V2-029 `internal/uploads` module, V2-004
idempotency/audit contracts, and the standard focused Go test runner.

---

## Source Inputs And Current Reality

- Normative spec: `docs/specs/V2-029-upload-service.md`.
- Coordinator program: `docs/plans/phase1-execution-program.md`.
- Accepted upload plans: `docs/plans/V2-029/V2-029-00-plan-index.md` through
  `V2-029-13-backup-restore-operations-evidence.md`.
- Audited base: `3280e261131257b0e436a6c62aea4bd5f9b6079f`.
- Current implementation has only `KindStockSheet` and `KindProductImage`;
  there is no `fresh_produce_sheet` production-code occurrence.
- The existing stock-sheet path already owns CSV/XLSX bounds, complete-content
  detection, post-scan workbook safety, worker transitions, ready-for-parse,
  bounded verified source reads, sealed storage references, recovery inventory,
  and bounded telemetry. This plan extends those seams and creates no parallel
  implementation.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 fresh-produce upload compatibility.
- API/runtime/RLS owner: V2-004; this slice changes no shared runtime or RLS
  persistence.
- Auth/capability/audit owner: V2-026; reuse `upload.request`,
  `upload.finalize.request`, `upload.finalize`,
  `upload.ready_for_parse.read`, `upload.worker.process`, and existing audit
  behavior without adding a role or capability.
- OpenAPI/generated-client owner: V2-050; Plan 16 owns those changes.
- Release evidence owner: V2-001 plus existing V2-029 Plans 08/09.
- Forbidden/deferred specs considered: V2-048, V2-025 approval/apply, generic
  file management, POS/ERP integration, and a second storage adapter remain
  outside this slice. V2-033 Plans 22-32 fresh-sheet compatibility has landed;
  this slice consumes it without editing parser behavior.
- Existing module deepened: `services/core/internal/uploads`.
- New foundation introduced: No.

## Dependencies, Concurrency, And Stop Boundary

- External prerequisite: the separately owned V2-004 idempotency retry/restart
  and stored-response-digest follow-up must be reviewed and merged. Rebase the
  assigned V2-029 implementation worktree on that accepted head and record its
  exact commit before any RED test. Its absence blocks execution; do not add or
  emulate that foundation in V2-029.
- Start from a clean worktree containing that accepted V2-004 head and this
  reviewed plan set.
- This plan is the first compatibility slice.
- Plan 15 depends on this plan's reviewed implementation commit.
- Plan 16 depends on reviewed Plans 14 and 15.
- V2-024 and V2-033 product-owned compatibility work may run in parallel in
  separate worktrees because those specifications own disjoint paths.
- Stop after focused product-module verification and independent review. Do not
  edit migrations, SQL sources/generated code, route records, HTTP server
  registration, `cmd/core`, shared jobs/observability, OpenAPI, generated
  clients, release evidence, or another specification.

## Mandatory Worker Skills

- [x] Use Ponytail at `full`, `test-driven-development`,
  `systematic-debugging`, `verification-before-completion`, and
  `requesting-code-review`.
- [x] Read `docs/agent-guides/model-orchestration.md` before dispatch or review,
  use `zapna-slice-review-verdict`, and use `zapna-cloud-worker` for every
  build/test/diagnostic command.
- [x] Apply the existing tenant and idempotency patterns; do not create a
  second scope resolver, transaction owner, or retry authority.

## Owned Files

Modify only the files that require behavior or direct regression coverage:

- `services/core/internal/uploads/types.go`
- `services/core/internal/uploads/policy.go`
- `services/core/internal/uploads/guards.go`
- `services/core/internal/uploads/content_detection.go`
- `services/core/internal/uploads/handlers.go`
- `services/core/internal/uploads/store.go`
- `services/core/internal/uploads/readiness.go`
- `services/core/internal/uploads/readiness_handlers.go`
- `services/core/internal/uploads/sheet_safety.go`
- `services/core/internal/uploads/stock_sheet_source.go`
- `services/core/internal/uploads/storage_ref.go`
- `services/core/internal/uploads/worker_processor.go`
- `services/core/internal/uploads/worker_store.go`
- `services/core/internal/uploads/worker_telemetry.go`
- `services/core/internal/uploads/observability.go`
- `services/core/internal/uploads/recovery_manifest.go`
- Direct `services/core/internal/uploads/*_test.go` unit tests for the changed
  behavior.

Do not modify in this slice:

- `services/core/internal/uploads/postgres_store.go`
- any integration-tag/Postgres test that requires the not-yet-landed migration
- `services/core/internal/uploadcontract/**`
- `services/core/internal/db/**`
- `services/core/migrations/**`
- `services/core/internal/api/**`
- `services/core/internal/httpserver/**`
- `services/core/cmd/**`
- `services/core/internal/jobs/**`
- `services/core/internal/observability/**`
- `packages/**`, `scripts/repo/**`, `ops/**`, or release evidence.

## Fixed Compatibility Contract

| Concern | Required behavior |
| --- | --- |
| Kind | Add exact `KindFreshProduceSheet = "fresh_produce_sheet"` and return the stable order `stock_sheet`, `fresh_produce_sheet`, `product_image`. |
| MIME and size | Reuse `text/csv`, XLSX, and `15_728_640` bytes exactly. No fresh-only parser or validator is added. |
| Guard | Add exact default-off `uploads.fresh_produce_sheet.enabled`. It independently gates fresh create and cannot enable ordinary stock uploads. |
| Idempotency | Add exact scope `upload.create.fresh_produce_sheet.v1`. Replays remain resource-refresh and cannot cross kind or scope. |
| Storage | Reuse the existing `UploadStorage` interface, pending/finalized AEAD envelope, S3 policy, checksum, KMS, and exact-version behavior. |
| Processing | Reuse the scanner and stock-sheet safety path. No row parsing, mapping, catalog decision, or publish behavior is added. |
| Readiness | The existing ready-for-parse service and verified byte source accept either sheet kind and return the actual kind. Route and DTO registration remain Plan 16 work. |
| Recovery | Recovery logical IDs, manifest validation, export, restore, and storage-reference inventory accept the new kind under the existing exact scope/version rules. |
| Telemetry | Existing bounded upload telemetry accepts the new kind and still rejects unbounded labels or identifiers. |

## Tasks

### Task 1: Add The Distinct Kind And Shared Sheet Policy

- [x] Add failing unit assertions for the exact three-kind order, immutable
  returned slices, fresh CSV/XLSX MIME values, the 15 MiB limit, lifecycle
  parity with ordinary stock sheets, and product-image-only
  `blocked_by_policy`.
- [x] Run the focused tests and require RED because the fresh kind does not
  exist:

```powershell
Push-Location services/core
go test ./internal/uploads -run "TestValidationContractConstants|TestFreshProducePolicy|TestPolicy" -count=1
$code = $LASTEXITCODE
Pop-Location
exit $code
```

- [x] Add `KindFreshProduceSheet` and one private `isSheetKind` predicate.
  Reuse that predicate in policy and validation decisions instead of copying
  stock-sheet branches throughout the module.
- [x] Add one `kindPolicies` entry reusing the accepted stock-sheet content
  types and byte limit. Do not add a new validator, parser, adapter, or
  configuration value.
- [x] Prove the fresh kind follows all ordinary sheet transitions and cannot
  enter product-image blocked-policy or variant behavior.

### Task 2: Add The Independent Guard And Idempotency Scope

- [x] Add failing tests for the exact six-key guard registry order, compiled
  default `false`, independent stock/fresh enablement, emergency pause,
  malformed/duplicate/unknown rows, scan-enforcement denial, and the zero-value
  fail-closed snapshot.
- [x] Extend the single guard registry with
  `uploads.fresh_produce_sheet.enabled`, one accessor, and the fresh create
  branch. Do not add V2-048, environment fallback, or a second resolver.
- [x] Add `upload.create.fresh_produce_sheet.v1` to the existing create-scope
  selector. Tests must prove a fresh replay returns only a fresh resource and a
  stock/fresh cross-kind replay fails closed.

### Task 3: Reuse Creation, Content Detection, And Sheet Processing

- [x] Add `CreateFreshProduceSheet` as the same three-line adapter shape as
  `CreateStockSheet`, delegating to the existing generic create handler with
  operation ID `createFreshProduceSheetUpload`.
- [x] Add adversarial fresh-kind content-detection tests by reusing the existing
  CSV/XLSX corpus: valid CSV/XLSX, NUL/binary signature, fake/trailing/prefixed
  ZIP, duplicate normalized entries, XML limits/directives/entities, alternate
  Office containers, oversized content, checksum mismatch, and declared MIME
  disagreement.
- [x] Route both sheet kinds through the same bounded detector and
  `InspectStockSheetSafety`: change the worker branch to the exact combined
  `case KindStockSheet, KindFreshProduceSheet`, and allow the safety inspector's
  detector assertion to accept exactly those two kinds. Keep product-image
  decode/variant behavior unchanged and reject every other kind.
- [x] Add direct `sheet_safety_test.go` coverage proving the fresh detector
  result is accepted, a stock/fresh declared-kind mismatch is rejected, and no
  fresh workbook bypasses the existing macro/formula/hidden-sheet/external-link
  checks.
- [x] Add worker tests proving clean fresh CSV/XLSX reaches `ready`, unsafe
  fresh content fails validation, scanner unavailable requeues with a new
  fence, infection quarantines, stale workers cannot commit, and no product
  variants are written.

### Task 4: Generalize Ready-For-Parse And The Safe Byte Source

- [x] Add unit tests where stock and fresh ready rows both pass the shared
  eligibility evaluator, while product image, wrong scope, pending, infected,
  quarantined, failed, cancelled, deleted, malformed storage authority,
  short/long bytes, checksum mismatch, early close, provider failure, and audit
  failure remain denied.
- [x] Generalize the private clean-sheet eligibility predicate to accept exactly
  the two sheet kinds and preserve the actual row kind in
  `StockSheetReadiness`.
- [x] Keep one `ReadyForParse` method and one
  `ReadyStockSheetSourceService.Open`; do not add a second readiness route,
  source interface, DTO, or storage client.
- [x] Preserve `Cache-Control: no-store`, the existing capability and generic
  problem behavior, full-stream size/SHA-256 verification, mandatory terminal
  read/close behavior, and the absence of storage authority.

### Task 5: Extend Sealed Authority, Recovery, And Bounded Telemetry

- [x] Add storage-reference tests proving pending/finalized envelopes accept the
  new kind and still reject cross-kind substitution between stock, fresh, and
  image contexts.
- [x] Add recovery-manifest/export/restore unit tests for fresh pending-no-object,
  pending-present, finalized CSV/XLSX, exact logical-ID separation from an
  otherwise identical stock upload, duplicate/collision denial, re-sealing, and
  privacy-safe reports.
- [x] Extend only the existing kind allowlists in recovery and telemetry. Keep
  variant rules product-image-only and keep raw identifiers, references,
  filenames, checksums, provider replies, and content out of telemetry.
- [x] Prove worker queue-age maps and worker/HTTP signals distinguish stock,
  fresh, and image without accepting unknown kinds.

### Task 6: Verify And Review The Product Slice

- [x] Run the exact focused commands through `zapna-cloud-worker`:

```powershell
Push-Location services/core
go test ./internal/uploads -run "Test.*FreshProduce|TestValidationContractConstants|TestGuard|TestPolicy|TestUploadContentDetection|TestSheetSafety|TestReadyStockSheet|TestRecoveryManifest|TestRecoveryExporter|TestRecoveryService|TestStorageReference|TestUploadObservability|TestUploadWorker" -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go test ./internal/uploads -count=1
$code = $LASTEXITCODE
Pop-Location
exit $code
```

Expected: exit `0`; every fresh-focused and complete
`internal/uploads` unit test passes. Integration tests that require the Plan 15
migration are intentionally excluded rather than skipped.

- [x] Run local `git diff --check` and inspect the scoped diff.
- [x] Record exact commands, exits, pass/fail summary, duration, and cloud
  artifact path in the implementation handoff.
- [x] Obtain independent Luna xhigh review for guard isolation, idempotency,
  storage-context binding, scanner/worker failure paths, readiness denial,
  recovery, and test executability.
- [x] Obtain independent Terra xhigh review for spec alignment, reuse of the
  existing upload module, and the Plan 15/16 ownership seams.
- [x] Prove or reproduce every proposed P0-P2 finding before repair; repair
  confirmed findings minimally, rerun affected focused verification, and obtain
  fresh review until no valid material finding remains.

## Acceptance Criteria

- [x] The product module exposes exactly three Phase 1 kinds and one distinct
  default-off fresh guard/idempotency scope.
- [x] Both sheet kinds share validation, scanning, processing, readiness,
  verified source, sealed storage, recovery, and telemetry behavior.
- [x] Cross-kind AEAD substitution, idempotency replay, guard leakage, wrong
  scope, non-clean state, stale fence, and recovery collisions fail closed.
- [x] Product-image variant behavior is unchanged and remains impossible for
  either sheet kind.
- [x] No production route, migration, SQLC output, shared runtime, OpenAPI,
  generated client, release evidence, V2-033 parser behavior, or V2-048
  dependency is added.
- [x] Slice verdict may be `APPROVE_SLICE_SCOPE`; production readiness remains
  `BLOCK_NOT_PRODUCTION_READY` pending Plans 15/16, existing Plan 08 live
  evidence, and Plan 09 independent readiness review. V2-033 Plans 22-32
  compatibility has landed and is not a remaining blocker.
