# V2-033 Parse Start API And Upload Readiness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add an idempotent, capability-protected parse-start route that consumes only V2-029 clean stock-sheet readiness and enqueues one scoped parse run.

**Architecture:** The handler resolves trusted actor/tenant context through V2-004/V2-026, requests only the accepted V2-029 safe readiness metadata, persists a `created` run, and enqueues an opaque run ID. The worker in Plan 11 exclusively opens and consumes the V2-029 safe byte handle. The handler never accepts object keys, URLs, file paths, raw bytes, parser states, or scope authority from the client.

**Tech Stack:** Go 1.26.4, Huma v2, V2-004 route/idempotency/audit, V2-026 capabilities, V2-029 readiness interface, River jobs.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority And Hard Dependency

The active V2-033 spec controls. Before editing, prove the accepted V2-029 implementation exposes a clean `stock_sheet` readiness DTO with upload ID, tenant/store/outlet, checksum, detected type, final size, safe state, and an internal byte-handle abstraction. If absent, mark this plan blocked; do not create a parallel upload table, object-store client, signed-URL flow, or V2-033 stub that can ship independently.

## Integration Status

PR #3 merged the accepted V2-029 consumer boundary into `main` at
`ab7847b5c0e9926d768c8d34a4aea689a4a452af`. `UploadReadinessService.ReadyForParse`
provides the safe `StockSheetReadiness` metadata, and
`ReadyStockSheetSourceService.Open` provides the verified stock-sheet byte
source for Plan 11. Plans 09-16 are therefore unblocked; Plan 17 remains gated
on the remaining V2-029 production-readiness completion.

## Files

- Create: `services/core/internal/importparser/upload_reader.go`
- Create: `services/core/internal/importparser/handlers_start.go`
- Create: `services/core/internal/importparser/handlers_start_test.go`
- Create: `services/core/internal/importparser/enqueue.go`
- Create: `services/core/migrations/202607110034_v2_033_parse_route_seed.sql`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/cmd/core/main.go`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; remain on the single V2-033 draft PR.

## Tasks

- [ ] Write failing handler tests for missing capability, wrong tenant/store/outlet, missing idempotency key, disabled parser, emergency stop, V2-029 pending/quarantined/deleted/wrong-kind upload, unsupported type, oversize upload, exact replay, conflicting replay, concurrent duplicate, audit failure, enqueue failure, and success.
- [ ] Define `POST /v1/imports/parse-runs` with client input limited to opaque `upload_id`, `store_id`, and `outlet_id`; scope remains server-verified, and parser version/source format/checksum come from server dependencies.
- [ ] Define a narrow `UploadReadinessReader` interface backed by the accepted V2-029 internal package/service contract. Validate `kind=stock_sheet`, `state=ready`, exact scope, checksum, content type, and 50 MiB before side effects. The V2-029 ready result is the authority that its internal scan/state/guard predicates passed; its DTO intentionally has no `scan_state`, so V2-033 must not invent or duplicate that field/policy. Parse-start must not open the byte handle, because an intentionally unconsumed/early-closed handle fails verification.
- [ ] Apply `import.parser.enabled` and `import.parser.emergency_stop` after authorization and scope resolution but before run creation. Guard values cannot bypass readiness, RLS, capability, idempotency, or audit.
- [ ] Register the route through V2-050 `RouteRecord` metadata with capability, tenant/object binding, idempotency scope `import_parser.parse_run.create`, audit event, stable errors, rate-limit policy, and generated-client tag.
- [ ] Use the shared V2-004 idempotency record for canonical request hashing. Same key/same request returns the original run response; same key/different request returns `idempotency.key_reuse`; concurrent duplicates produce one run and one job.
- [ ] Persist the run as `created`, copy the V2-029 checksum, and enqueue only `parse_run_id` plus safe idempotency/source references. The worker must reload tenant/store/outlet/upload authority from the database.
- [ ] Model operator retry through the same POST with a new idempotency key, producing a new parse run linked to the same upload. Do not add an unlisted retry route or mutate prior staged rows.
- [ ] Make enqueue/audit failure atomic with creation or leave a deterministic recoverable state that cannot be picked up or handed off. Never report success before durable creation and enqueue evidence exist.
- [ ] Seed the route/capability metadata through existing V2-026/V2-050 registries without creating a new role, guard platform, or admin surface.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Start|Create|Route)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -run "TestParseRunCreate.*(Replay|Conflict|Concurrent)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Parse creation consumes only accepted V2-029 clean readiness and trusted server scope.
- [ ] Parse creation never opens upload bytes; the worker is the sole byte-handle consumer.
- [ ] Idempotency, capability, audit, guard, and enqueue behavior fail closed and are concurrency tested.
- [ ] Queue payloads cannot spoof tenant/store/outlet, object key, checksum, or file location.
- [ ] No substitute V2-029 implementation or parallel route/auth/flag foundation is added.
