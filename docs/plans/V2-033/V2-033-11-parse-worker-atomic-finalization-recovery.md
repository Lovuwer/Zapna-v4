# V2-033 Parse Worker Atomic Finalization And Recovery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Execute CSV/XLSX parsing as one tenant-derived worker unit with idempotent retries and no visible partial rows.

**Architecture:** The River v0.39 worker reuses the single Plan 09 client and resolves exact authority from `parse_run_id` through a migration-owned forced-RLS scope resolver. It then enters one tenant transaction, starts durable idempotency with the existing `BeginTx` path, revalidates V2-029 readiness, drains the safe byte handle through one bounded `0600` seekable spool shared by CSV/XLSX, writes every physical row, and atomically finalizes rows/counts/state plus deterministic same-upload supersession. A failed or cancelled attempt rolls that transaction back before recording its terminal state in a separate bounded tenant transaction, so partial rows never become handoffable.

**Tech Stack:** Go 1.26.4, River, V2-004 worker context/idempotency/audit, Postgres transactions, CSV/XLSX parsers.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active V2-033 state machine controls. Supplemental retry/checkpoint mechanics may be adopted only where they use active states and do not introduce old buffers, certifications, events, or adapter concepts.

## Integration Status

The required `ReadyStockSheetSourceService.Open` boundary is present in merged
`main` at `ab7847b5c0e9926d768c8d34a4aea689a4a452af`. This plan must consume that
verified source directly and must not expose or recreate its storage authority.

Plan 09 already owns the one River v0.39 contract/client. Plan 11 owns worker
registration, start, and shutdown only. The official River schema is provisioned
by V2-004/release infrastructure; it is an explicit external prerequisite. The
runtime must fail closed and readiness must remain false when that schema is
absent. V2-033 must not copy River SQL, create a second client, or invent a queue.

## Files

- Create: `services/core/internal/importparser/worker.go`
- Create: `services/core/internal/importparser/worker_store.go`
- Create: `services/core/internal/importparser/worker_test.go`
- Create: `services/core/internal/importparser/worker_store_test.go`
- Create: `services/core/internal/importparser/worker_store_contract_test.go`
- Create: `services/core/internal/importparser/worker_postgres_integration_test.go`
- Create: `services/core/internal/importparser/seekable_spool.go`
- Create: `services/core/internal/jobs/import_parse.go`
- Create: `services/core/internal/jobs/import_parse_test.go`
- Create: `services/core/migrations/202607160033_v2_033_parse_worker.sql`
- Create: `services/core/cmd/core/parse_run_runtime_integration_test.go`
- Modify: `services/core/internal/db/queries/v2_033_import_parser.sql`
- Modify: `services/core/internal/db/queries_v2_033.go`
- Modify: `services/core/internal/importparser/csv_parser.go`
- Modify: `services/core/internal/importparser/decoder.go`
- Modify: `services/core/internal/importparser/enqueue_river.go`
- Modify: `services/core/internal/importparser/guards.go`
- Modify: `services/core/internal/importparser/xlsx_parser.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/upload_runtime.go`
- Modify: `services/core/cmd/core/parse_run_runtime_test.go`
- Modify: `services/core/go.mod`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-with-tenant`,
  `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`,
  `systematic-debugging`, `verification-before-completion`, and
  `requesting-code-review`; remain on the assigned isolated capsule worktree.

## Tasks

- [ ] Write failing tests for production runtime construction, tenant reload, spoofed payload denial, exact-run selection, checksum/type mismatch, spool EOF/read/close/cleanup/cancellation behavior, parser selection, CSV/XLSX disabled state, checkpoints, cancellation, emergency stop, crash before/after row inserts, retry replay, idempotency completion failure, finalization rollback, concurrent same-upload supersession, ignored blank rows, and handoff visibility.
- [ ] Register and start one River worker on the Plan 09 client; shut it down with the core runtime. Its payload contains only parse-run ID and opaque request/idempotency references. If the V2-004-provisioned River schema is absent, fail startup/readiness closed instead of copying River SQL or creating another queue.
- [ ] Add the smallest migration-owned server-side resolver that returns the exact parse-run tenant/store/outlet/upload/parser/checksum/source/state needed to enter `DBTenantRunner.WithTenant`. It must be forced-RLS/ACL gated, must reject spoofed payload scope, and must not use `ClaimImportParseRunForParsing`, whose selection can claim a different run.
- [ ] Transition `created -> upload_verified -> parsing` only after revalidating V2-029 clean readiness, exact checksum, scope, source format, guards, and emergency stop.
- [ ] Open bytes only through `uploads.ReadyStockSheetSourceService.Open` after worker-side readiness succeeds. Drain the verified stream to EOF into one shared bounded seekable-spool helper, check terminal read and `Close`, rewind the `0600` temporary file, always remove it, and never expose or log its path. CSV and XLSX execute from that helper. Early close, short read, checksum drift, cancellation, or provider failure rolls back the parsing transaction.
- [ ] Stream parser output into bounded caller-transaction inserts while keeping the run non-handoffable. Persist blank physical rows as `ignored_blank`; therefore total child rows equal inspected physical rows and ignored count is `total - staged - error` without a new column.
- [ ] Finalize staged/error/total counts and `staged` state in the same database boundary as the last row writes. That boundary deterministically serializes concurrent same-upload runs and supersedes prior eligible scoped runs without modifying their staged rows. Any abort leaves no final rows, completed counts, or supersede transition.
- [ ] Use durable worker idempotency keyed by parse run/parser version/checksum through the existing idempotency `BeginTx` path inside the tenant transaction. Exact retries become a staged no-op or retry cleanly; failed attempts cannot strand `in_progress`; conflicting parser/checksum identity fails closed. Deepen the shared jobs helper only if the behavior is broadly correct instead of copying parser-local idempotency logic.
- [ ] Add safe checkpoints at byte/row boundaries without raw values. Ordinary `import.parser.enabled` disablement blocks new starts only. An already leased worker stops at a checkpoint only for `import.parser.emergency_stop`, then rolls back rows and records `cancelled` with safe recovery metadata.
- [ ] Define exact retryable versus terminal failures. Retryable infrastructure failures return to River with no terminal state after rollback. Upload-not-ready and unsafe-file failures commit their existing safe terminal state in a separate bounded tenant transaction. Parser failures become `failed_parser_error` only after bounded worker retries are exhausted. Do not invent legacy retry states.
- [ ] Normalize runtime parser versions with `NewParserIdentity`; do not introduce a divergent database-only version grammar.
- [ ] Prove partial/failure states are excluded by every downstream query. Reparse creates a new parse run; it never mutates prior staged evidence.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/jobs -run "Test.*ImportParse.*Worker" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/importparser ./internal/jobs -run "Test.*ImportParse.*(Atomic|Retry|Tenant|ExactRun|Supersession|FailureState)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Worker authority is reloaded from the source record and scoped by V2-004 tenant transactions.
- [ ] The production runtime reuses one River client, registers the worker, shuts it down cleanly, and fails readiness closed when V2-004 River schema provisioning is absent.
- [ ] Final rows/counts/staged state become visible atomically or not at all.
- [ ] Retries, cancellation, emergency stop, checksum drift, and crashes preserve idempotency and audit.
- [ ] No parser success is committed unless the V2-029 byte stream reached terminal verification and `Close` succeeded.
- [ ] Every inspected physical row has staged evidence, including `ignored_blank`, and parser versions pass the shared `NewParserIdentity` contract.
- [ ] Only fully `staged` runs can be consumed downstream.
