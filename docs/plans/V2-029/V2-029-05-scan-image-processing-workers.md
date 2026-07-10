# V2-029 Scan Image Processing Workers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Process finalized uploads through fail-closed scanning, stock-sheet safety checks, and product-image normalization before any downstream consumer can use them.

**Architecture:** A V2-029 worker reloads the source upload from Postgres and runs through V2-004's tenant-derived, idempotent worker unit. Scanner and image-processor interfaces are narrow adapters behind `internal/uploads`; their raw provider results and storage details never leave the worker boundary.

**Tech Stack:** Go 1.26.4, existing V2-004 worker runtime, Go image codecs, Excelize safety inspection, Postgres, Prometheus/OpenTelemetry.

---

## Source Inputs

- Primary spec sections: Phase 1 Scope, State Machine, Thought Experiments, Verification Evidence.
- Worker foundation: `services/core/internal/jobs/worker_context.go`.
- Prerequisites: Plans 02 through 04.
- External package reference already accepted by the spec: `github.com/xuri/excelize/v2`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/uploads/scanner.go`
- Create: `services/core/internal/uploads/scanner_test.go`
- Create: `services/core/internal/uploads/sheet_safety.go`
- Create: `services/core/internal/uploads/sheet_safety_test.go`
- Create: `services/core/internal/uploads/image_processing.go`
- Create: `services/core/internal/uploads/image_processing_test.go`
- Create: `services/core/internal/jobs/upload_process.go`
- Create: `services/core/internal/jobs/upload_process_test.go`
- Modify: `services/core/internal/uploads/postgres_store.go`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing scanner tests for clean, infected, unavailable, malformed-result, retry, replay, and cross-scope outcomes. Scanner unavailability must leave the upload non-ready and downstream checks must fail closed.
- [ ] Add failing stock-sheet safety tests for CSV/XLSX content type confirmation and XLSX hidden sheets, macros, external links, and formula-bearing sheets. These tests may reject or quarantine unsafe files but must not parse rows, map columns, or make catalog decisions.
- [ ] Add failing product-image tests proving decode/re-encode strips metadata before variant creation, rejects unsafe images, records only safe dimensions/content hashes, and creates the required `thumbnail`, `listing`, and `detail` variants.
- [ ] Define scanner result values as clean, infected, failed, or unavailable without retaining raw provider response bodies.
- [ ] Implement a sheet-safety inspector that returns bounded safety reasons only. It must not expose cells, sheet names, formulas, or source rows in logs, events, metrics, test evidence, or readiness DTOs.
- [ ] Implement image normalization by decoding and re-encoding into safe variants, persisting only safe public references after scan clean and metadata stripping.
- [ ] Implement an upload worker source resolver that reloads `upload_object`, derives tenant context from the DB source, rejects a claimed tenant mismatch, and invokes `jobs.RunWorkerUnit` with a stable upload-process idempotency scope.
- [ ] Advance state atomically through queued/scanning/processing/ready or the appropriate failed/quarantined terminal state. Preserve audit and retry-safe idempotency evidence.
- [ ] Prove scanner, image, and worker telemetry contains bounded state/result/kind labels only.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/uploads ./internal/jobs -run "TestUploadScan|TestSheetSafety|TestImageProcessing|TestUploadProcess" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/uploads ./internal/jobs ./internal/idempotency -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Non-clean and non-ready objects cannot cross the V2-029 boundary.
- [ ] Stock-sheet handling remains safety-only; parsing and approval remain outside this slice.
- [ ] Processed image variants have no retained source metadata and no raw-object exposure.
- [ ] Worker ownership derives scope from the persisted upload and preserves V2-004 idempotency/audit behavior.
