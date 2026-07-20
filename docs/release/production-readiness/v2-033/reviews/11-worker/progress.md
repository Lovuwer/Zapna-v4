# V2-033 Plan 11 Progress

Implementation and the independent Plan 12 review are complete for the parse-worker slice. The slice verdict is `APPROVE_SLICE_SCOPE`; the production-readiness verdict remains `BLOCK_NOT_PRODUCTION_READY`.

Implemented:

- One registered River v0.39 worker and one production client shared with Plan 09 transactional enqueue.
- Startup failure when the V2-004-owned official River schema is absent, plus bounded worker shutdown before the shared database pool closes.
- Exact forced-RLS `parse_run_id` authority resolution followed by a tenant-scoped transaction and exact authority reload.
- Existing V2-004 `BeginTx` idempotency and required audit writes inside the same transaction as row insertion and finalization.
- Separate bounded terminal recovery transaction that atomically records legal terminal state, safe audit evidence, and completed worker idempotency after the failed main transaction rolls back.
- V2-029 `ReadyStockSheetSourceService.Open` as the only production byte source.
- One shared bounded seekable spool for CSV and XLSX that checks source reads and close, uses a `0600` temporary file, rewinds it, and always removes it without exposing its path.
- Physical blank-row evidence as `ignored_blank`, so child count equals inspected physical rows and ignored count remains derived.
- Atomic row counts, final state, and deterministic same-upload supersession under one advisory-locked tenant transaction.
- Emergency-only leased-worker checkpoints; ordinary parser disablement remains a parse-start control.
- Exact retry behavior: retryable failures roll back rows and idempotency, parser exhaustion records `failed_parser_error`, upload failures record `failed_upload_not_ready`, unsafe XLSX records `failed_unsafe_file`, and cancellation/emergency stop records `cancelled`.

Focused unit, runtime-construction, and disposable-Postgres integration checks passed. The first integration attempt correctly failed before migrations because no database was listening on `127.0.0.1:5432`; after the scoped PostgreSQL 16.8 test service was provisioned, the unchanged exact Plan 11 command passed.

The first Plan 12 review found seven material repair items. The bounded repair now uses a migration-owned ACL-gated exact resolver, current SQL-contract manifest evidence, a final emergency checkpoint, path-redacted spool errors, a safe `cancelled` result for a disabled leased XLSX worker, distinct migrator/runtime role evidence, and a real concurrent same-upload test. That test reproduced a production deadlock, so upload-level serialization now begins at the shared Postgres tenant-mutation boundary before either run is mutated. The newest run wins deterministically and both staged-row sets remain intact.

Fresh Terra rereview and Luna DB rereview found no P0-P2 issues. Luna runtime initially retained one evidence P2: the exact distinct-role production-runtime check failed closed with SQLSTATE `42501` because the disposable database does not contain the V2-004-owned official River runtime-role ACL provisioning. After that evidence was classified as a Plan 21 external prerequisite without granting local ACL or weakening runtime behavior, final Luna runtime rereview found no unresolved slice-owned P0-P2 issues. All three reviewers returned `APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`.

The official River schema and runtime-role ACL provisioning remain V2-004/release prerequisites. V2-033 does not copy River SQL or introduce a second queue. Plan 13 is the next authorized implementation plan; later production-readiness gates remain pending.
