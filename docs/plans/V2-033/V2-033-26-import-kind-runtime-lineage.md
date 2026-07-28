# V2-033 Import Kind Runtime And Downstream Lineage Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Propagate the immutable V2-029-owned `stock_sheet | fresh_produce_sheet` kind through parse start, exact-run worker execution, safe reads, samples, and handoffs without accepting kind from a client or queue payload.

**Architecture:** Plan 22 supplies the closed `ImportKind` domain and kind-specific parser validation; Plan 24 persists it on the parse run and returns it from the existing SQL authority. This slice serially joins those contracts to the existing start/worker/read/handoff services, revalidates the V2-029 kind before and after opening verified bytes, and binds kind into every parser, idempotency, sample, and handoff lineage identity that could otherwise collide across kinds.

**Tech Stack:** Go 1.26.4, Huma v2, V2-004 idempotency/tenant worker runtime, V2-029 readiness/source services, Postgres/sqlc projections from Plan 24.

---

> **Spec precedence:** The active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md` controls. `import_kind` changes template validation only; it never selects another upload, catalog, stock, approval, or checkout authority.

## Foundation Usage Evidence And Dependencies

- Owning product slice: V2-033 parser/staging compatibility.
- Runtime, tenant transactions, idempotency, jobs, and audit: extend V2-004.
- Upload kind/readiness/verified bytes: consume V2-029 only.
- Auth/capability semantics: reuse V2-026 unchanged.
- Routes and generated contracts: V2-050 remains unchanged in this slice; Plan 28 owns shared contract generation.
- Required reviewed ancestors: Plans 22-25, in order.
- Forbidden: client or River payload `import_kind`, duplicate upload/storage readers, direct object storage, new routes, new guards, V2-048, catalog/stock writes, or edits to Plan 24's migration/query/generated SQL authority.
- New foundation introduced: No.

## Files

- Modify: `services/core/internal/importparser/upload_reader.go`
- Modify: `services/core/internal/importparser/handlers_start.go`
- Modify: `services/core/internal/importparser/handlers_start_test.go`
- Modify: `services/core/internal/importparser/enqueue.go`
- Modify: `services/core/internal/importparser/enqueue_postgres_integration_test.go`
- Modify: `services/core/internal/importparser/worker.go`
- Modify: `services/core/internal/importparser/worker_store.go`
- Modify: `services/core/internal/importparser/worker_test.go`
- Modify: `services/core/internal/importparser/worker_store_test.go`
- Modify: `services/core/internal/importparser/worker_store_contract_test.go`
- Modify: `services/core/internal/importparser/worker_postgres_integration_test.go`
- Modify: `services/core/internal/importparser/handlers_read.go`
- Modify: `services/core/internal/importparser/handlers_read_test.go`
- Modify: `services/core/internal/importparser/read_store.go`
- Modify: `services/core/internal/importparser/read_store_integration_test.go`
- Modify: `services/core/internal/importparser/scrub.go`
- Modify: `services/core/internal/importparser/scrub_test.go`
- Modify: `services/core/internal/importparser/handlers_handoff.go`
- Modify: `services/core/internal/importparser/handlers_handoff_test.go`
- Modify: `services/core/internal/jobs/import_parse.go`
- Modify: `services/core/internal/jobs/import_parse_test.go`
- Modify: `services/core/cmd/core/parse_run_runtime_test.go`
- Modify: `services/core/cmd/core/parse_run_runtime_integration_test.go`

Plan 24 owns the additive migration, SQL source, generated SQL, manifest, and database-gate edits. If a missing projection is discovered here, repair Plan 24's established authority in the same worktree, verify it, and have the repaired Plan 24 surface freshly reviewed before resuming.

## Mandatory Skills And Execution Order

- [ ] Use Ponytail `full`, `executing-plans`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `zapna-paise-discipline`, `systematic-debugging`, and `verification-before-completion`.
- [ ] Execute after Plan 25 records `APPROVE_SLICE_SCOPE`. Keep this slice serialized because start, worker, reads, and downstream hashes share types and fixtures.
- [ ] Run builds, tests, database work, and diagnostics only through `zapna-cloud-worker`; local execution is limited to editing, Git inspection, and `git diff --check`.

## Tasks

### Task 1: Join V2-029 Readiness To Parse Creation

- [ ] Add failing start tests proving both closed kinds are accepted from `uploads.StockSheetReadiness`, unknown/image kinds fail before side effects, and an `import_kind` member in the client JSON body is rejected by the existing unknown-field decoder.
- [ ] Replace the stock-only readiness check with one shared validator returning the Plan 22 `ImportKind` plus `SourceFormat`. It must require exact tenant/store/outlet/upload, ready state, checksum, size, and content type exactly as today.
- [ ] Add `ImportKind` to `ParseRunCreateResult` and `ParseRunRecord`; copy it only from the validated readiness result. Preserve the client input as exactly `upload_id`, `store_id`, and `outlet_id`.
- [ ] Switch parse start atomically from Plan 24's preserved v1 insert/query
  shape to its additive v2 create/get queries. Require the database-returned
  trigger-verified kind to equal the readiness kind before completing audit or
  idempotency; mismatch rolls back every side effect. Return the verified kind
  on exact replay.
- [ ] Prove queue payloads remain exactly parse-run ID plus opaque request/idempotency references; no kind, scope, checksum, object reference, or source location is trusted from River.

### Task 2: Bind Exact Worker Authority And Revalidation

- [ ] Add `ImportKind` to `ParseRunWorkerAuthority`, Plan 24 resolver/reload mappings, `validFor`, and `sameIdentity`. Reject empty, unknown, or changed kind before parsing or terminal-state mutation.
- [ ] Revalidate exact kind twice: once from `ReadyForParse` before state transition and again from `ReadyStockSheetSourceService.Open` before spooling. Either readiness result differing from the immutable parse-run kind fails as `import_parser.upload_not_ready`, rolls back the worker transaction, and exposes no partial rows.
- [ ] Pass the stored kind into the Plan 22 CSV/XLSX parse options so required-header and row validation use the immutable run kind, never a file heuristic.
- [ ] Switch every production worker/parser call site to Plan 22's kind-aware
  identity and CSV/XLSX entry points. Prove no production path calls the
  historical unkinded compatibility bridge; retain or remove that bridge only
  as required for source compatibility outside production.
- [ ] Bind kind into the existing parser identity/fingerprint and worker idempotency key/request hash using the Plan 22 domain helper. Identical upload/checksum/parser inputs under different kinds must not replay or conflict as the same worker identity.
- [ ] Keep terminal retry/restart behavior kind-stable. A retry reloads and rechecks the same kind; no retry path may overwrite it or reinterpret prior staged evidence.
- [ ] Add focused unit and Postgres tests for readiness mismatch, opened-source mismatch, resolver/reload mismatch, exact replay, cross-kind non-aliasing, crash/retry, cancellation, supersession, and zero partial visibility.

### Task 3: Carry Kind Through Safe Reads

- [ ] Add `ImportKind` to `ParseRunSummary` and to `ParseRunRowsResult`/`ParseRunRowsData`; obtain it from the summary already loaded before row paging, without a second persistence read.
- [ ] Map only a valid Plan 24 database value. Unknown or absent data is a fail-closed dependency error, never a stock-sheet default.
- [ ] Include kind in safe summary and row-list audit metadata only as the bounded closed enum. Raw-value authorization, cursor scope, page ordering, and dedicated raw-executor behavior remain unchanged.
- [ ] Add tests covering both kinds, invalid database values, cross-scope reads, raw guard/capability permutations, cursor replay, and rows responses whose kind always matches the parent run.

### Task 4: Bind Sample And Handoff Lineage

- [ ] Add `ImportKind` to `ParseRunDownstreamLineage`, `ParseRunSample`, and `ParseRunHandoff`; map it from Plan 24's staged-only lineage projection.
- [ ] Require a valid kind in downstream lineage validation and include it in the typed payloads used for `input_snapshot_hash`, `sample_hash`, and `handoff_hash`. Identical rows under different kinds must produce different lineage hashes.
- [ ] Keep row hashes as immutable source-row evidence. Do not rewrite historical row evidence or put kind into opaque staged-row IDs.
- [ ] Add sample/handoff tests for both kinds, invalid/missing kind, deterministic same-kind hashes, cross-kind hash separation, staged-only access, count integrity, scrubber behavior, and absence of upload/object/publish authority.

### Task 5: Preserve Runtime And Job Boundaries

- [ ] Prove production construction uses the existing V2-029 readiness and verified-source services and the existing single River client.
- [ ] Keep route paths, operation IDs, capabilities, service identities, guards, and job JSON unchanged. Plan 28 owns additive OpenAPI and generated-client exposure after this runtime is review-clean.
- [ ] Update focused runtime integration fixtures to seed both kinds through the Plan 24 database contract and prove exact-kind revalidation reaches the Plan 22 parser behavior.
- [ ] Add a rolling-cutover integration case: current v1-shape parse creation
  remains successful immediately after Plan 24 through the DB-derived bridge;
  after Plan 26, v2 creation verifies the same kind/checksum, completes
  idempotency only after equality, and all production reads/workers use v2
  projections.

## Focused Cloud Verification

Run only the following commands through `C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1 run -RemoteCommand` against a fresh snapshot of the exact source head:

```powershell
Push-Location services/core
go test ./internal/importparser ./internal/jobs ./cmd/core -run "Test.*ImportKind|Test.*ParseRun.*(Start|Create|Worker|Summary|Rows|Sample|Handoff|Runtime|Replay|Retry)" -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
if (!$env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required; focused integration tests must not skip' }
$env:ZAPNA_REQUIRE_INTEGRATION_DB = '1'
Push-Location services/core
go test -tags=integration ./internal/importparser ./cmd/core -run "Test.*ImportKind|Test.*ParseRun.*(Postgres|Atomic|Retry|Tenant|ExactRun|Summary|Sample|Handoff|Runtime)" -count=1
$code = $LASTEXITCODE
Pop-Location
exit $code
```

Expected: both commands exit `0`; integration tests run rather than skip; kind comes only from V2-029, persists unchanged, is revalidated twice by the worker, separates idempotency/downstream hashes, and no partial or cross-scope data is visible.

Run local `git diff --check`, inspect the scoped diff, and record exact command text, exits, summaries, snapshot/source SHA, database fixture identity in bounded form, and cloud artifact paths.

## Acceptance Criteria

- [ ] `import_kind` is copied only from V2-029 readiness, remains immutable, and is restricted to `stock_sheet | fresh_produce_sheet`.
- [ ] Client requests and River jobs cannot supply or override kind.
- [ ] Worker authority, readiness, opened source, parser identity, and idempotency all agree on the same kind before any rows become visible.
- [ ] The Plan 24 v1 rolling bridge is no longer used by any production
  start/read/worker path, and both pre- and post-cutover parse creation are
  verified.
- [ ] Summary, rows, sample, and handoff responses preserve kind; sample/handoff hashes bind it.
- [ ] Existing tenant/RLS, raw-value privacy, audit, retry, atomic-finalization, and downstream-authority boundaries remain intact.
- [ ] No route/OpenAPI/client, migration/query authority, upload/storage authority, catalog/stock apply, or V2-048 behavior is introduced.
