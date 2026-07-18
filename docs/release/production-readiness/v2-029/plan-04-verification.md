# V2-029 Plan 04 Verification

**Slice:** `V2-029-04-signed-upload-create-finalize-apis`

**Verified at (UTC):** `2026-07-12T12:13:36.6462378Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Implementation commit:** `51385dada452a517ef3849a5227d2d197e1454e6`

**Orchestration workflow commit:** `f5d410d0c426aa8d53f1c3ad88a32594aa81659b`

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 Plan 04 public signed creation, finalize, safe metadata, cancellation, storage-reference, provider, and transactional-response boundary.
- V2-004 was extended additively for resource-refresh creation, exact BYTEA stored responses, legacy JSONB dual-write/fallback, compare-and-set outer completion, tenant transactions, RLS, and audit. Generic completion remains backward compatible.
- V2-026 remains the capability/object/support-case authority. The implementation uses exact request-local support grants and a narrow audit-free authorization projection; it adds no role or parallel auth stack.
- V2-050 remains the route-record/OpenAPI owner. The five routes use the existing router and route metadata; final generated-contract work remains Plan 07 Phase B.
- V2-001 remains the release-evidence owner. No V2-048 flag, POS/ERP/Tally/local-agent/Frappe runtime, generic file manager, raw public bucket, or downstream catalog authority was introduced.

## Maintainability Evidence

- One private `UploadStorage` boundary owns provider authority. One versioned AES-256-GCM keyring/AAD implementation owns pending/finalized reference authentication and rotation inventory.
- One bounded detector owns CSV, XLSX, JPEG, PNG, and WebP classification. ZIP central/local parity, strict XML limits, Office-main media-type normalization, and exact image-container termination are shared invariants, not handler-local patches.
- One mutable stored-response execution protocol owns prepared/committed artifacts across domain transactions and middleware. Route-configured replay headers restore privacy/media semantics without duplicating response logic in each handler.
- One two-column authorization projection supplies route predicate facts; the audited metadata read remains a distinct operation.
- Rejected pre-scan verdicts are durable row state. Retries recover from persisted facts and cannot infer success, repeat provider work, or enqueue rejected content.
- The integration database helper uses a schema-specific Goose version table, so isolated schemas cannot inherit a public-schema migration version accidentally.

## Test-First And Review-Driven Evidence

| Finding/invariant | RED evidence | GREEN evidence |
| --- | --- | --- |
| Durable rejected verdict | Luna reproduced `finalize_pending` rejection retries that could queue after audit/idempotency interruption. | Failure code is persisted before recovery; SQL excludes rejected rows from enqueue; real Postgres retries reach only `failed_validation` without another provider read. |
| Authorization audit boundary | Luna reproduced route authorization calling the audited safe metadata operation. | A dedicated two-column RLS projection is audit-free; public metadata produces exactly one target audit and 429 never records `upload.metadata.read`. |
| Exact transactional response | Luna reproduced completion overwrite/rollback/byte divergence risks. | Exact BYTEA is preferred, JSONB is retained for rollback, middleware verifies committed bytes, prepared-only state fails closed, and outer completion is CAS. |
| Replay HTTP envelope | New regression failed because replay lost `Cache-Control: no-store` and JSON/problem content type. | Shared route replay-header policy restores both on exact and historical replay. |
| Legacy empty completion | PostgreSQL reproduction of `convert_from(''::bytea,'UTF8')::jsonb` failed. | Empty bodies dual-write SQL JSON `NULL` plus exact empty BYTEA; the V2-004 query integration test passes. |
| Alternate Office/WebP/ZIP ambiguity | Regressions proved default-mapped uppercase/parameterized XLSB, duplicate simple WebP image chunks, and local/central ZIP flag mismatch were accepted. | Parsed media types, exact canonical workbook declaration, one simple WebP image payload, and exact ZIP flags all fail closed. |
| Provider evidence seams | XML byte/token fixtures were rejected by the earlier ratio guard, not their named limiter. | Stored metadata entries stay below 20:1; unit and MinIO tests assert the exact byte/token internal failure before provider roundtrip. |
| Public composition | Initial evidence split memory HTTP from direct Postgres tests. | One Docker suite crosses registered public routes, production auth resolution, RLS, audit, idempotency, and Postgres for rejection, projection, commit-before-replay, historical fallback, mismatch, and rollback. |

## Fresh Verification

| Exact command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `go test ./internal/uploads ./internal/idempotency ./internal/httpserver -run "TestUploadCreate|TestUploadFinalize|TestUploadMetadata|TestUploadSupportAccess|TestUploadCancel|TestUploadContentDetection|TestStorageReference|TestIdempotency|TestExactUploadSupportRateLimit" -count=1` from `services/core` | 0 | uploads 1.272s, idempotency 1.712s, httpserver 2.429s. | Console output captured in the implementation session. |
| `go test ./internal/uploads ./internal/idempotency ./internal/httpserver ./internal/api ./cmd/core -count=1` from `services/core` | 0 | All five owned/affected package suites passed; slowest was httpserver 4.806s. | Console output captured in the implementation session. |
| `go test ./... -count=1` from `services/core` | 0 | Every Go package passed on implementation commit `51385da`; authstepup 10.501s and all V2-029 packages passed. | Console output captured in the implementation session. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet` | 0 | Pinned isolated MinIO/Postgres/core-test composition is valid. | `infra/v2-029-upload-evidence/compose.yaml` |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml build core-test` | 0 | Final reviewed core-test image rebuilt successfully. | Local Docker image `zapna-v2-029-upload-evidence-core-test`. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads -run "TestS3StorageIntegration" -count=1` | 0 | Real MinIO POST policy, provider authority, AEAD rotation, and the hostile full-container corpus passed. | Console output captured in the implementation session. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./cmd/core -run "TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres" -count=1` | 0 | All seven public/real-Postgres adversarial subtests passed. | `services/core/cmd/core/upload_public_postgres_integration_test.go` |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./cmd/core ./internal/db -run "TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres|TestRLSV2004QueryMethods" -count=1` | 0 | Public promoted suite and V2-004 empty-body compatibility query passed. | Console output captured in the implementation session. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/idempotency -run "TestUploadCreateResourceRefresh|TestV2029UploadCreateConcurrent|TestUploadSupportAccess|TestStorageReferenceKeyInventory|TestUploadFinalizeRejectedVerdict|TestUploadCancelCommitsTerminal|TestPostgresIdempotencyStore" -count=1` | 0 | uploads 19.249s and idempotency 0.083s; required concurrency, support, inventory, rejection, cancellation, and exact-response paths passed. | Console output captured in the implementation session. |
| `corepack pnpm db:migration:check --report json --spec V2-029` | 0 | 71 passed, 0 failed, 0 warnings. | JSON gate output captured in the implementation session. |
| `corepack pnpm api:lint --report json --spec V2-029` | 0 | 1047 passed, 0 failed, 0 warnings. | JSON gate output captured in the implementation session. |
| `git diff --check` before implementation commit | 0 | No whitespace errors; only Windows line-ending notices. | Git output captured in the implementation session. |
| `gh pr view 3 --json number,state,isDraft,headRefName,baseRefName,url,headRefOid` | 0 | PR #3 remained open/draft, head `codex/v2-029-upload`, base `main`; no replacement PR was created. | [PR #3](https://github.com/Lovuwer/Zapna-v4/pull/3) |

Reviewer probe `go test -race` could not run because the local Go environment reported `-race requires cgo; enable cgo by setting CGO_ENABLED=1`. It is not a declared Plan 04 completion gate; all required unit, real-Postgres, and provider gates ran fresh and passed.

## Independent GPT-5.6 Luna Review Loop

| Surface | Outcome |
| --- | --- |
| Transaction/idempotency/RLS xhigh review | Initial review found rejected-verdict recovery, audited authorization projection, exact-response representation, replay-header, legacy empty-body, and promoted public/Postgres verifier gaps. Each was reproduced, repaired at the shared boundary, and re-reviewed. Final verdict: no material P0-P2 findings; `APPROVE_SLICE_SCOPE`. |
| Content/provider/privacy xhigh review | Initial review found default-mapped XLSB, shadowed XML limiter fixtures, duplicate simple WebP payloads, ZIP flag mismatch, and case/parameter-sensitive Office classification. Each was reproduced and repaired. Final verdict: no material P0-P2 findings; `APPROVE_SLICE_SCOPE`. |

## Terra Adjudication And Finding Disposition

- `slice_owned`: durable rejected verdict, narrow authorization projection, exact stored-response identity, replay headers, legacy empty completion, hostile container gaps, and verifier seams are fixed and verified.
- `foundation_owned_non_material`: support resolution before the authoritative actor/tenant limiter is intentional V2-004 ordering. The Plan 04 regression proves a 429 emits resolution/rate evidence but no handler call or business metadata-read audit.
- `future_full_spec_gate`: scanner/workers and deep post-scan safety (Plan 05), consumer readiness contracts (Plan 06), generated contracts/clients (Plan 07B), observability/rollback/AWS staging (Plan 08), and frozen full-scope review (Plan 09).
- Final Terra Plan 04 adjudication found no unresolved P0-P2 slice-owned blocker and approved the slice scope.

## Slice Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 04 is complete for its declared signed-upload/public-API boundary. Overall V2-029 production readiness remains blocked by Plans 05, 06, 07 Phase B, 08, and 09, including scanner/worker behavior, consumer contracts, generated artifacts, observability/rollback/runbooks, real AWS staging, and the frozen independent production review.
