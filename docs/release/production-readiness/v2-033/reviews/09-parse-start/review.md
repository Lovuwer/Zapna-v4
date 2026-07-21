# V2-033 Plans 09-10 Parse Start Review

Reviewed head: `44ddf7387728e959499ca36265a253e19ba13458`

Implementation commits:

- `9b5284ffb0390bc982ca919a099760c5f437eee7` — idempotent parse-start route and persistence boundary.
- `2842e43223ac7471ee03366e7697cd555f6e08c0` — production V2-029/Postgres/River wiring and integration evidence.
- `44ddf7387728e959499ca36265a253e19ba13458` — existence-hiding upload-not-found mapping.

## Independent review

- Spec compliance re-review: no P0-P2 findings; `APPROVE_SLICE_SCOPE`.
- Terra architecture/adjudication: no remaining P0-P2 findings; `APPROVE_SLICE_SCOPE`; `BLOCK_NOT_PRODUCTION_READY`.
- Luna auth/capability/object review: no remaining P0-P2 findings; `APPROVE_SLICE_SCOPE`; `BLOCK_NOT_PRODUCTION_READY`.
- Luna idempotency/concurrency/audit review: no P0-P2 findings; `APPROVE_SLICE_SCOPE`; `BLOCK_NOT_PRODUCTION_READY`.

Terra withdrew its initial outlet-authorization finding after adjudication against the accepted V2-004 authority model. V2-004 capabilities are tenant-scoped, no outlet-grant projection exists, and V2-029 returns the authoritative exact upload scope under tenant RLS before V2-033 creates side effects. Adding an outlet-grant system would create an unapproved parallel auth foundation.

## Verified boundary

The production route consumes only V2-029 `UploadReadinessService.ReadyForParse`, creates the parse run, writes its audit record, completes the stored idempotency response, and inserts the opaque River job in one tenant transaction. The job payload contains the parse-run ID and opaque references only. The handler does not open upload bytes.

Focused PostgreSQL evidence covers enqueue rollback, real V2-029 readiness, official River insertion, checksum normalization, RLS isolation, and identical idempotency keys in distinct tenants. Missing and cross-scope uploads return the existence-hiding `import_parser.wrong_store_or_outlet` response with no side effects.

## Remaining production gate

Official River v0.39 schema provisioning, worker startup/shutdown ownership, and worker registration remain Plan 11/release prerequisites. Plans 11-21 and the external production-readiness evidence remain incomplete, so this review does not approve production readiness.
