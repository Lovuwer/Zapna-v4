# V2-033 Parse Worker Atomic Finalization And Recovery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Execute CSV/XLSX parsing as one tenant-derived worker unit with idempotent retries and no visible partial rows.

**Architecture:** The worker resolves authority from `parse_run_id`, opens the V2-029 safe byte handle, verifies checksum/format again, parses into bounded transaction-local batches, and atomically finalizes rows/counts/state. Failed, cancelled, or superseded runs never hand off partial output.

**Tech Stack:** Go 1.26.4, River, V2-004 worker context/idempotency/audit, Postgres transactions, CSV/XLSX parsers.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active V2-033 state machine controls. Supplemental retry/checkpoint mechanics may be adopted only where they use active states and do not introduce old buffers, certifications, events, or adapter concepts.

## Integration Status

The required `ReadyStockSheetSourceService.Open` boundary is present in merged
`main` at `ab7847b5c0e9926d768c8d34a4aea689a4a452af`. This plan must consume that
verified source directly and must not expose or recreate its storage authority.

## Files

- Create: `services/core/internal/importparser/worker.go`
- Create: `services/core/internal/importparser/worker_store.go`
- Create: `services/core/internal/importparser/worker_test.go`
- Create: `services/core/internal/jobs/import_parse.go`
- Create: `services/core/internal/jobs/import_parse_test.go`
- Modify: `services/core/internal/jobs/worker_context.go`
- Modify: `services/core/internal/jobs/jobs_test.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; remain on the single draft PR.

## Tasks

- [ ] Write failing tests for tenant reload, spoofed payload denial, checksum/type mismatch, parser selection, CSV/XLSX disabled state, checkpoints, cancellation, emergency stop, crash before/after row inserts, retry replay, idempotency completion failure, finalization rollback, superseded run, and handoff visibility.
- [ ] Register a River job whose payload contains only parse-run ID and opaque request/idempotency references. Resolve tenant/store/outlet/upload/parser version/state from the run before entering `DBTenantRunner.WithTenant`.
- [ ] Transition `created -> upload_verified -> parsing` only after revalidating V2-029 clean readiness, exact checksum, scope, source format, guards, and emergency stop.
- [ ] Open the V2-029 safe byte handle only after that worker-side readiness check. Drain it through the terminal checksum/size verification result and check `Close`; never ignore a deferred close error. Early close, short read, checksum mismatch, or provider failure rolls the parsing transaction back and maps to the existing safe failure state.
- [ ] Stream parser output into the caller transaction in bounded insert batches while keeping the run non-handoffable. Do not hold all rows in memory and do not commit visible rows in independent transactions.
- [ ] Finalize staged/error/ignored counts and `staged` state in the same transaction as the last row writes. In that transaction, mark any prior eligible run for the same scoped upload `superseded` without modifying its staged rows. Any transaction abort leaves no final rows, completed counts, or supersede transition.
- [ ] Use durable worker idempotency keyed by parse run/parser version/checksum. Exact retries clean or replace uncommitted work deterministically; a completed staged run becomes a no-op replay; conflicting parser/checksum identity fails closed.
- [ ] Add safe checkpoints at byte/row boundaries without raw values. Emergency stop cancels at the next checkpoint, rolls back rows, records `cancelled`, and preserves audit/recovery metadata. Ordinary disable blocks new runs but lets an already leased unit finish.
- [ ] Map upload-not-ready, unsafe file, and parser failures to the exact active terminal states and safe problem summaries. After bounded worker retries are exhausted, use `failed_parser_error`; do not invent legacy retry states.
- [ ] Prove partial/failure states are excluded by every downstream query. Reparse creates a new parse run; it never mutates prior staged evidence.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/jobs -run "Test.*ImportParse.*Worker" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/importparser ./internal/jobs -run "Test.*ImportParse.*(Atomic|Retry|Tenant)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Worker authority is reloaded from the source record and scoped by V2-004 tenant transactions.
- [ ] Final rows/counts/staged state become visible atomically or not at all.
- [ ] Retries, cancellation, emergency stop, checksum drift, and crashes preserve idempotency and audit.
- [ ] No parser success is committed unless the V2-029 byte stream reached terminal verification and `Close` succeeded.
- [ ] Only fully `staged` runs can be consumed downstream.
