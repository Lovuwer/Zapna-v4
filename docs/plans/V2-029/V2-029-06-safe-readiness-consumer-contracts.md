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

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/uploads/readiness_handlers.go`
- Create: `services/core/internal/uploads/readiness_handlers_test.go`
- Modify: `services/core/internal/uploads/postgres_store.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing route tests for `GET /v1/internal/uploads/{upload_id}/ready-for-parse` and `GET /v1/internal/uploads/{upload_id}/ready-image`: missing internal-version header, missing service capability, kind mismatch, wrong tenant/store/outlet, non-ready state, non-clean scan, terminal state, and guard-pause recovery behavior.
- [ ] Define a stock-sheet readiness DTO containing only upload ID, tenant/store/outlet IDs, kind, checksum, detected type, final size, ready timestamp, and safe state. It must contain no object reference, transfer URL, raw filename authority, row data, or scan payload.
- [ ] Define an image readiness DTO containing only upload ID, tenant/store/outlet IDs, checksum, safe image dimensions, and named safe variant references. It must contain no raw object reference, transfer URL, EXIF, or scanner payload.
- [ ] Implement queries and handlers that return a DTO only when the row is ready and scan clean. All other states return the spec's stable upload problem without revealing whether a hidden object exists in another scope.
- [ ] Register both as V2-050 internal routes with `X-Internal-API-Version: 1`, service auth, route metadata, audit events, rate limits, and generated-contract coverage.
- [ ] Add source-truth contract tests proving an upload readiness result cannot create catalog records, approve a change, publish a listing, or become checkout authority without the V2-033/V2-025/V2-024-owned workflow.
- [ ] Keep the consumer boundary versioned and testable even if V2-033 or V2-025 handlers are not present in the same implementation cycle.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/uploads ./internal/httpserver ./internal/sourcetruth -run "TestUploadReadiness|TestUploadInternalRoute|TestSourceTruth" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-029
```

## Acceptance Criteria

- [ ] V2-033 can receive clean stock-sheet metadata only.
- [ ] V2-025/V2-024 can receive clean processed-image variants only.
- [ ] Every non-clean, terminal, wrong-kind, and wrong-scope request fails closed.
- [ ] Readiness routes are internal, service-authorized, versioned, audited, and cannot publish.
