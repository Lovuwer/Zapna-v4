# V2-029 Signed Upload Create Finalize APIs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Expose the scoped signed-upload creation, finalization, safe metadata, and cancellation APIs required by V2-029.

**Architecture:** Public handlers use existing route records, authorization middleware, idempotency middleware, audit, and request envelopes. A private upload storage interface produces short-lived transfer instructions and verifies finalized objects; it is limited to V2-029 and never becomes a general file client.

**Tech Stack:** Go 1.26.4, Huma v2, chi v5, V2-004 idempotency and audit, V2-026 route capabilities, V2-050 route records/OpenAPI.

---

## Source Inputs

- Primary spec sections: API Contract, Roles And Capabilities, Upload Guards, Verification Evidence.
- Prerequisites: Plans 02 and 03.
- Existing route enforcement: `services/core/internal/httpserver/route_authorization.go`, `services/core/internal/idempotency`, `services/core/internal/api/route_record.go`, `services/core/internal/httpserver/server.go`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/uploads/storage.go`
- Create: `services/core/internal/uploads/storage_test.go`
- Create: `services/core/internal/uploads/handlers.go`
- Create: `services/core/internal/uploads/handlers_test.go`
- Create: `services/core/internal/uploads/postgres_store.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing handler tests for `POST /v1/uploads/stock-sheets` and `POST /v1/uploads/product-images`: missing capability, wrong store/outlet, disabled guard, invalid kind/type/size, missing idempotency key, replay, and idempotency-key reuse all fail with stable problems.
- [ ] Add failing handler tests for `POST /v1/uploads/{upload_id}/finalize`, `GET /v1/uploads/{upload_id}`, and `POST /v1/uploads/{upload_id}/cancel`, including ready/cancelled/quarantined/deleted state behavior and audit-write failure.
- [ ] Define a private `UploadStorage` interface limited to create-transfer target, inspect-finalized-object, and delete-or-abandon operations. Its values may contain sealed references internally; the only signed URL leaves in the immediate authorized creation response and is never persisted or logged.
- [ ] Implement creation handlers that validate scope and policy, create a requested upload row idempotently, request a short-lived target, and return only transfer instructions plus safe upload metadata.
- [ ] Implement finalize handler that reloads the upload under tenant context, verifies detected type, final size, checksum, and object existence, moves it to scan queued, and enqueues only an opaque upload reference.
- [ ] Implement safe metadata read and cancellation through the same scoped store. Cancellation is allowed only before ready and never deletes audit/idempotency evidence.
- [ ] Register all five public routes through existing `/v1` records with required auth class, V2-026 capability, tenant source, object predicate, idempotency scope where mutating, rate policy, audit event, and exact error codes.
- [ ] Prove normal JSON bodies never carry large binary content and handlers never emit raw object keys, signed URLs after the creation response, scanner payloads, or filename-derived storage authority.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/uploads ./internal/idempotency ./internal/httpserver -run "TestUploadCreate|TestUploadFinalize|TestUploadMetadata|TestUploadCancel|TestIdempotency" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-029
```

## Acceptance Criteria

- [ ] Creation, finalize, read, and cancel behavior is authorized, scoped, audited, and idempotent.
- [ ] Only short-lived creation instructions expose a signed transfer URL; no durable safe payload contains it.
- [ ] Finalization cannot mark an object ready or usable before scanning and processing.
- [ ] The implementation extends the V2-004/V2-026/V2-050 route stack without a parallel router or API client.
