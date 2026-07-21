# V2-033 Plan 09 Progress

Implementation verification is complete for the parse-start slice. Independent review remains required before the slice is review-clean, and Plan 11 still owns the concrete River job registration and worker byte-handle consumption.

Implemented:

- Public `POST /v1/imports/parse-runs` with V2-050 RouteRecord and registry seed.
- V2-026 `import.parser.parse.start` capability and tenant/object authorization before idempotency.
- Strict client body limited to `upload_id`, `store_id`, and `outlet_id`, cross-checked against trusted route scope.
- Narrow V2-029 `ReadyForParse` metadata dependency; parse start has no byte-handle or storage-reference API.
- Exact scope, stock-sheet kind, ready state, lowercase SHA-256, CSV/XLSX content type, and 50 MiB validation before side effects.
- V2-033 parser-enable and emergency-stop guard checks before creation.
- One tenant-transaction boundary for `created` run insertion, opaque enqueue, safe audit, and V2-004 stored-response completion.
- Production construction now builds the starter from the live V2-029 readiness service and shared Postgres pool, with official River v0.39 `InsertTx` on the same pgx transaction.
- The V2-029 lowercase 64-hex readiness checksum is normalized exactly once at the Postgres adapter boundary to the schema-owned `sha256:<64-hex>` form.
- Missing or malformed client `upload_id`, `store_id`, and `outlet_id` values return the registered `request.validation_failed` problem instead of `system.internal`.
- V2-029 nonexistent or cross-scope upload misses remain existence-hiding and return `import_parser.wrong_store_or_outlet` (404), while genuine non-ready lifecycle states retain `import_parser.upload_not_ready` (409).
- Exact replay, key-reuse conflict, and concurrent-duplicate coverage proving one run and one job.
- Opaque queue payload containing only `parse_run_id` and hashed request/idempotency references; the worker must reload authority from the database.

Verification evidence is recorded in `verification-commands.json`. No V2-048 platform dependency, generated client, upload/storage adapter, raw-byte access, object key, URL, path, checksum-bearing job payload, or River worker registration was added. Production enablement still requires the official River v0.39 schema through the V2-004/Plan 11 release path; Plan 09 intentionally does not copy River migrations or create another queue foundation.
