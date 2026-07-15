# V2-029 Safe Readiness Consumer Contracts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Provide the narrow internal readiness checks that V2-033, V2-025, and V2-024 may consume without receiving raw objects, upload authority, or publish authority.

**Architecture:** Internal service handlers read the scoped safe projections created by Plans 02 and 05. V2-033 receives only clean stock-sheet metadata. V2-025/V2-024 receive only clean processed image variants. The handlers use the established internal-route version, service-auth, audit, and tenant rules and do not invoke downstream business logic.

**Tech Stack:** Go 1.26.4, Huma v2, V2-004 tenant/idempotency/audit, V2-026 service authorization, V2-050 internal route lifecycle, V2-032 authority assertions.

---

## Source Inputs

- Primary spec sections: Purpose, API Contract, State Machine, Definition Of Done.
- Consumer specs: V2-033 parsing, V2-025 review/publish, V2-024 canonical catalog.
- Prerequisites: Plans 02 through 05.
- Existing internal-route example: `services/core/internal/sourcetruth/handlers.go` and `services/core/internal/api/route_record.go`.

## Mandatory Worker Skills

- [x] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/uploads/readiness_handlers.go`
- Create: `services/core/internal/uploads/readiness_handlers_test.go`
- Modify: `services/core/internal/uploads/postgres_store.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`
- Modify: `services/core/cmd/core/upload_runtime.go`
- Create: `services/core/migrations/202607100032_v2_029_internal_route_registry.sql`
- Create after completion: `docs/release/production-readiness/v2-029/plan-06-verification.md`

## Draft PR Continuity

- [x] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [x] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [x] Add failing route tests for `GET /v1/internal/uploads/{upload_id}/ready-for-parse` and `GET /v1/internal/uploads/{upload_id}/ready-image`: public-listener access, missing/invalid internal-version header, missing/wrong service capability, kind mismatch, wrong tenant/store/outlet, non-ready state, non-clean scan, terminal state, disabled public variants, and emergency-pause recovery behavior.
- [x] Define a stock-sheet readiness DTO containing only upload ID, tenant/store/outlet IDs, kind, checksum, detected type, final size, ready timestamp, and safe state. It must contain no object reference, transfer URL, raw filename authority, row data, or scan payload.
- [x] Define an image readiness DTO containing only upload ID, tenant/store/outlet IDs, checksum, safe image dimensions, and named safe variant references. It must contain no raw object reference, transfer URL, EXIF, or scanner payload.
- [x] Implement queries and handlers that return a DTO only when the row is ready and scan clean. All other states return the spec's stable upload problem without revealing whether a hidden object exists in another scope.
- [x] Register both as hidden V2-050 internal-listener routes with closed-enum `X-Internal-API-Version: 1`, service-token auth/audience, exact `upload.ready_for_parse.read` or `upload.ready_image.read` capability, tenant/store/outlet predicate, route metadata, audit events, rate limits, and generated-contract coverage. Seed the same two route-version rows idempotently.
- [x] Wire the handlers into the production internal listener only. Prove the public listener cannot dispatch them and public namespace discovery/client generation cannot advertise them, even when a caller supplies a service-looking token/header.
- [x] Reconcile route registry, runtime route records, and capability provisioning: V2-033 owns only ready-for-parse; V2-025/V2-024 owns only ready-image; neither service identity receives the other capability or raw-storage access.
- [x] Add source-truth contract tests proving an upload readiness result cannot create catalog records, approve a change, publish a listing, or become checkout authority without the V2-033/V2-025/V2-024-owned workflow.
- [x] Keep the consumer boundary versioned and testable even if V2-033 or V2-025 handlers are not present in the same implementation cycle.

## Slice Completion Record

- [x] Record every fresh command, exit code, summary, and artifact in `docs/release/production-readiness/v2-029/plan-06-verification.md`.
- [x] Obtain an independent GPT-5.6 Luna high review with no valid blocking or material finding; fix findings and rerun verification/review when needed.
- [x] Only then check verified task/acceptance boxes, update Plan 00's ledger with exact commits, commit the status/evidence delta, and push the existing draft PR branch.

## Verification Commands

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Push-Location services/core; go test ./internal/uploads ./internal/httpserver ./internal/sourcetruth -run "TestUploadReadiness|TestUploadInternalRoute|TestSourceTruth" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/uploads ./internal/httpserver ./internal/sourcetruth ./internal/api ./cmd/core -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-029 readiness query evidence' }
Push-Location services/core; go test -tags=integration ./internal/uploads -run "TestV2029UploadReadiness|TestUploadReadinessPostgres" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { corepack pnpm db:migration:check --report json --spec V2-029 }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { corepack pnpm api:lint --report json --spec V2-029 }
```

## Acceptance Criteria

- [x] V2-033 can receive clean stock-sheet metadata only.
- [x] V2-025/V2-024 can receive clean processed-image variants only.
- [x] Every non-clean, terminal, wrong-kind, and wrong-scope request fails closed.
- [x] Readiness routes are internal, service-authorized, versioned, audited, and cannot publish.
- [x] Route registry, internal listener, capability grants, and generated contracts agree on the two distinct consumer boundaries.
