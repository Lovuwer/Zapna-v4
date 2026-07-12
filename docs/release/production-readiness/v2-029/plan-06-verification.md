# V2-029 Plan 06 Verification

**Slice:** `V2-029-06-safe-readiness-consumer-contracts`

**Verified at (UTC):** `2026-07-12T15:43:31.3173467Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Implementation commits:** `76d13c824de6d134f81771d62e2c4be3ab2603ab`, repair `8e2450bc73810b4afbfc73cd8d68c72609ed5bd1`, and sentinel repair `208161bda3c2e07351f449e77bb5d8968b19b47c`

## Foundation And Scope Evidence

- V2-004 remains the owner of tenant transactions, forced-RLS access, audit persistence, rate limiting, and internal HTTP composition.
- V2-026 remains the capability and service-authorization owner. The two consumers use distinct `upload.ready_for_parse.read` and `upload.ready_image.read` identities; their opaque credentials and actor references are disjoint from every configured privileged runtime consumer.
- V2-050 remains the route-version and OpenAPI lifecycle owner. Both readiness operations are hidden internal-listener routes with closed `X-Internal-API-Version: 1` contracts; Plan 07 owns the final generated-client filtering.
- V2-001 remains the release-evidence owner. No V2-048 rollout surface, POS/ERP/Tally/local agent, Frappe runtime, generic file manager, raw public bucket, approval, publish, or checkout authority was introduced.
- V2-033 receives only clean stock-sheet metadata. V2-025/V2-024 receive only clean processed image variants. Neither DTO contains raw storage references, signed transfers, raw rows, scanner payloads, EXIF, approval state, or publish authority.

## Maintainability And Failure-Invariant Evidence

- `internal/uploads/request_context.go` is the single upload read identity/scope boundary; canonical non-human actor references are owned by shared `internal/actorref` rather than route-local validation.
- `tenantscope.Scope.CanonicalUUIDs()` provides one fail-fast PostgreSQL scope predicate for runtime configuration instead of repeating UUID checks in each consumer; it rejects malformed, noncanonical, nil, and reserved platform-sentinel identities before startup.
- `cmd/core/scoped_service_token.go` is the shared opaque service-token resolver used by readiness, catalog publish, and checkout snapshot routes. Runtime startup rejects token or actor reuse across these privileged audiences.
- `internal/uploads/readiness.go` owns transactional readiness policy and audit behavior; HTTP handlers only adapt the versioned DTOs.
- Migration `202607100029_v2_029_uploads.sql` remains immutable. Migration `202607100032_v2_029_internal_route_registry.sql` additively upgrades the safe view and registers the two routes.
- The database gate now evaluates the effective final definition of an additively replaced owned view while separately preserving the historical base definition and rejecting noncanonical later drift.
- A real PostgreSQL regression installs the pre-Plan06 view, applies the actual forward migration, then executes both readiness services with canonical service actors.

## Fresh Verification

| Exact command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `go test ./internal/uploads ./internal/httpserver ./internal/sourcetruth -run "TestUploadReadiness|TestUploadInternalRoute|TestSourceTruth" -count=1` from `services/core` | 0 | Plan 06 focused readiness, listener, and source-authority tests passed. | Console output captured in the implementation session. |
| `go test ./internal/uploads ./internal/httpserver ./internal/sourcetruth ./internal/api ./cmd/core -count=1` from `services/core` | 0 | All Plan 06 affected packages passed. | Console output captured in the implementation session. |
| `go test ./internal/actorref ./internal/tenantscope ./internal/uploads ./internal/httpserver ./internal/sourcetruth ./internal/api ./internal/authz ./cmd/core -count=1` from `services/core` | 0 | Repair regressions and every affected package passed. | Console output captured in the implementation session. |
| `go test ./... -count=1` from `services/core` | 0 | Every Go package passed on repaired commit `208161b`; uploads 5.810s and all affected packages passed. | Console output captured in the implementation session. |
| `go vet ./...` from `services/core` | 0 | Go static analysis passed. | Console output captured in the implementation session. |
| `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs` | 0 | 126 tests passed, including exact additive-view acceptance and later-migration weakening rejection. | Console output captured in the implementation session. |
| `corepack pnpm db:migration:check --report json --spec V2-029` | 0 | 71 passed, 0 failed, 0 warnings. | JSON gate output captured in the implementation session. |
| `corepack pnpm db:v2-029:sqlc:verify` | 0 | Pinned `sqlc/sqlc:1.30.0` generation verified; four owned generated files matched. | Console output captured in the implementation session. |
| `corepack pnpm api:lint --report json --spec V2-029` | 0 | 1047 passed, 0 failed, 0 warnings. | JSON gate output captured in the implementation session. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml build --no-cache core-test` | 0 | Rebuilt the real-provider test image after a local BuildKit missing-parent snapshot was reproduced and bypassed non-destructively. | Local Docker image `zapna-v2-029-upload-evidence-core-test`. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads -run "TestV2029UploadReadiness|TestUploadReadinessPostgres" -count=1` | 0 | Real PostgreSQL RLS/audit/route-registry tests and the pre-Plan06-view forward-upgrade execution passed; uploads 5.971s. | Console output captured in the implementation session. |
| `git diff --check` | 0 | No whitespace errors; only Windows line-ending notices. | Git output captured in the implementation session. |
| `gh pr view 3 --json number,state,isDraft,headRefName,baseRefName,url,headRefOid` | 0 | PR #3 remained open/draft on `codex/v2-029-upload`, targeting `main`; no replacement PR was created. | [PR #3](https://github.com/Lovuwer/Zapna-v4/pull/3) |

## Test-First And Finding Disposition

- The initial `go test ./internal/uploads -run TestUploadReadiness -count=1` failed because readiness types and services did not exist, establishing the Plan 06 red state before implementation.
- Review regressions reproduced five material defects before repair: historical migration upgrade failure, rejection of canonical `service:*` actors, malformed static scope acceptance, reserved platform-tenant acceptance, and cross-domain opaque credential/actor reuse.
- The canonical-service-actor regression failed with `upload service configuration is invalid` before the shared actor-reference repair.
- The additive-view gate regression failed `DRIFT-DB-V2-029-MIGRATION-FINAL-STATE` before effective-final-view support and the forward migration were added.
- All five defects are covered by focused unit/gate tests; the migration and service-actor paths are additionally covered together by real PostgreSQL execution.

## Independent Review Loop

| Surface | Outcome |
| --- | --- |
| Auth/listener/runtime Luna xhigh | Initial review found the missing forward view upgrade and cross-domain token/actor collision. Both were reproduced, repaired, and independently rerun. Final: `REVIEW_CLEAN`, `APPROVE_SLICE_SCOPE`. |
| Data/RLS/privacy Luna xhigh | Initial review found the upgrade-path break, canonical service-actor rejection, credential collision, malformed scope acceptance, and the reserved platform-tenant sentinel. The repaired DTO, RLS, audit, variant, scope, and upgrade surfaces have no unresolved P0-P2 finding. Final: `REVIEW_CLEAN`, `APPROVE_SLICE_SCOPE`. |
| Terra architecture/source-authority adjudication | Confirmed shared actor-reference and tenant-scope modules, immutable historical migration plus additive replacement, effective-final-view gate, real upgrade execution, and no downstream authority or forbidden foundation. Final: no unresolved P0-P2 finding; `APPROVE_SLICE_SCOPE`. |

## Slice Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 06 is complete for its declared safe readiness consumer scope. Overall V2-029 production readiness remains blocked by Plan 07 Phase B, Plan 08 observability/rollback and real staging evidence, and Plan 09's frozen independent production-readiness review.
