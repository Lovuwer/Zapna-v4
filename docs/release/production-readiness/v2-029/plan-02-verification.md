# V2-029 Plan 02 Verification

**Slice:** `V2-029-02-upload-schema-rls-queries`

**Verified at (UTC):** `2026-07-11T18:18:52Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Reviewed range:** `b14d8dc504b303922dfe2e8a905c40309ae5ecd0..25bb1b972b6ef905e764b9437c58740d60b2d199`

**Implementation commits:** `cae44ad231a47942ebdf2fed7e54fdab548cf118` through `25bb1b972b6ef905e764b9437c58740d60b2d199` (inclusive)

## Foundation And Scope Evidence

- Owning slice: V2-029 Plan 02 upload persistence, forced RLS, generated queries, exact support authority, worker persistence primitives, guard-snapshot input semantics, and additive namespace persistence/runtime entries.
- Foundations extended: V2-004 tenant transactions/RLS, V2-026 action registry/two-person approval/audit, V2-050 namespace registry, and V2-001 release evidence conventions.
- No new foundation or parallel DB/query/auth/client stack was introduced. The shared handwritten `db.Queries` aggregate remains unchanged; V2-029 uses the typed `V2029QueryModule` boundary.
- Forbidden dependencies: no V2-048 rollout/flag/SDK dependency, POS/ERP adapter, local agent, Frappe-family runtime, PhonePe payment path, platform-admin product, or generated internal client.
- Privacy boundary: sealed storage references never enter safe metadata/readiness projections; support resolution returns scope only, and tests/fixtures use synthetic opaque identifiers and hashes.
- Fresh PostgreSQL evidence used disposable database `zapna_v2029_final_20260711b` owned by a non-superuser, non-`BYPASSRLS` test role. Credentials are intentionally omitted from this artifact.

## Test-First And Review-Driven Evidence

| Scenario | RED evidence | GREEN evidence |
| --- | --- | --- |
| Typed V2-029 query composition | `go test ./internal/db -run TestNewV2029QueriesRejectsNilDatabase -count=1` exited 1: `V2029QueryModule` and `NewV2029Queries` were undefined. | The same focused query-module/safe-projection/authoritative-input suite exited 0 in 4.2 seconds. |
| Canonical route grammar | Focused API test exited 1: empty routes, `/v0`, uppercase segments, double slashes, and malformed templates were accepted. | Shared `api-route-pattern.ts` is consumed by V2-050 path validation and V2-026 action metadata; focused and full API tests exited 0. |
| Established internal caller identity | `TestV2029NamespaceMigrationContract` exited 1 because `generated_service_client` was invented. | The migration retains only `internal_service`; the focused namespace test exited 0. |
| Database-authoritative binding expiry | The prior fake-clock expired-binding subtest failed after authority moved to `statement_timestamp()`. | `TestV2029UploadSupportBindingExpiresByDatabaseClock` binds to a short real capability window and proves retry/resolve denial after database expiry. |
| Active duplicate approval visibility | `TestV2029UploadSupportApprovalLifecycleReturnsExistingActiveDuplicate` exited 1 with `proof_request_context_mismatch`. | Row-bound lifecycle RLS now exposes the active approval for its lock; the focused test exited 0. |
| Premature direct expiry | The direct-SQL test exited 1 because an early expiry attempt returned no check violation. | The transition trigger rejects expiry before immutable database expiry; the focused test exited 0 with the expected `23514` denial. |
| Concurrent first request | `TestV2029UploadSupportApprovalLifecycleConcurrentDuplicateCommitsOnce` exited 1 with PostgreSQL `23505`. | One shared transaction-scoped advisory lock serializes the active action/target/requester key; the deterministic delayed-insert test passed three consecutive runs and the full auth suite. |

## Fresh Verification

| Exact command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs` | 0 | 125 passed, 0 failed; includes exhaustive V2-029 query classification, exact RLS/view/trigger inventories, temporal bounds, and drift mutations. | Console TAP captured in the implementation session. |
| `node --experimental-strip-types --test scripts/repo/api-gate.test.mjs` | 0 | 67 passed, 0 failed. | Console TAP captured in the implementation session. |
| `node --experimental-strip-types --test packages/api-client-ts/src/auth-step-up-actions.test.mjs` | 0 | 10 passed, 0 failed; exact V2-029 non-HTTP action parity passed. | Console TAP captured in the implementation session. |
| `node --test scripts/repo/verify-v2-029-sqlc.test.mjs` | 0 | 1 passed, 0 failed; structured YAML ownership and Go-AST facade mutations passed. | Console TAP captured in the implementation session. |
| `corepack pnpm db:migration:check --report json --spec V2-029` | 0 | 71 passed, 0 failed. | JSON gate output captured in the implementation session. |
| `docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc:1.30.0 vet -f sqlc.v2_029.yaml` from `services/core` | 0 | Pinned SQLC configuration vetted without findings. | Console output captured in the implementation session. |
| `corepack pnpm db:v2-029:sqlc:verify` | 0 | SQLC 1.30.0 regeneration matched all four committed generated files exactly. | `services/core/internal/db/v2029sqlc/` |
| `go test ./internal/uploads -run TestGuard -count=1` from `services/core` | 0 | Shared healthy-default/fail-closed guard resolver passed. | Console output captured in the implementation session. |
| `go test ./internal/db -run 'TestV2029|TestRLS' -count=1` with the fresh disposable DSN | 0 | DB/RLS package passed in 5.237 seconds. | Console output captured in the implementation session. |
| `go test ./internal/authstepup -run 'TestGeneratedActions|TestRegistry|TestTwoPerson|TestV2029UploadSupport' -count=1` with the fresh disposable DSN | 0 | Full action/registry/two-person/support suite passed in 97.104 seconds after the concurrency fix. | Console output captured in the implementation session. |
| `go test ./internal/apiversioning -run TestV2029Namespace -count=1` with the fresh disposable DSN | 0 | Namespace migration/reconciliation suite passed in 1.620 seconds. | Console output captured in the implementation session. |
| `go test -tags=integration ./internal/db ./internal/authstepup ./internal/apiversioning -run 'TestV2029UploadRLS|TestV2029UploadLeaseRecoveryAndFencing|TestV2029GuardProvisioning|TestV2029UploadSupport|TestV2029Namespace' -count=1` with the fresh disposable DSN | 0 | All three packages passed after the final concurrency fix; authstepup completed in 53.994 seconds. | Console output captured in the implementation session. |
| `go test ./... -count=1` from `services/core` with `ZAPNA_TEST_DATABASE_URL` and `ZAPNA_REQUIRE_INTEGRATION_DB` unset | 0 | Every Go package passed; no integration DSN leaked into the repository-wide suite. | Console output captured in the implementation session. |
| `git diff b14d8dc...HEAD --check` | 0 | No whitespace errors across the complete Plan 02 range. | Git output captured in the implementation session. |
| `gh pr view 3 --json number,title,state,isDraft,headRefName,baseRefName,url,headRefOid` | 0 | PR #3 is open/draft, head branch `codex/v2-029-upload`, base `main`. | [PR #3](https://github.com/Lovuwer/Zapna-v4/pull/3) |

## Independent GPT-5.6 Luna Review Loop

| Review | Exact command | Outcome |
| --- | --- | --- |
| Full-range xhigh review | `codex exec review --base b14d8dc --title "V2-029 Plan 02 auth and RLS review" --ephemeral -m gpt-5.6-luna -c 'model_reasoning_effort="xhigh"'` | One slice-owned P1: active duplicate approval requests were hidden by lifecycle RLS. One future Plan 07 finding: `--spec V2-029` API dispatch/route roots remain deferred by the explicit Plan 02/07 boundary. |
| Sequential retry remediation A | `codex exec review --commit 86a55fb --title "V2-029 active approval retry fix review A" --ephemeral -m gpt-5.6-luna -c 'model_reasoning_effort="xhigh"'` | Exit 0; retry visibility and expiry/transition safeguards were accepted. |
| Sequential retry remediation B | Same command with title `V2-029 active approval retry fix review B` | Exit 0; one P1 remained: concurrent first requests could collide on the active unique key. |
| Concurrent creation remediation A | `codex exec review --commit 25bb1b9 --title "V2-029 concurrent approval fix review A" --ephemeral -m gpt-5.6-luna -c 'model_reasoning_effort="xhigh"'` | Exit 0; no finding. Reviewer confirmed transaction-scoped serialization and passing relevant tests. |
| Concurrent creation remediation B | Same command with title `V2-029 concurrent approval fix review B` | Exit 0; no finding. Reviewer confirmed lock-before-lookup ordering and concurrent integration coverage. |

Two additional parallel full-range rerun attempts were not counted as review evidence because both processes exceeded the 15-minute command ceiling without a final message. The completed full-range review plus two clean reviews of each subsequent remediation commit cover the final change set without treating timeout as approval.

## Finding Disposition

- `slice_owned`: active sequential retry visibility — fixed in `86a55fba8806f7d48c3224be64de49b744ffbd65`, verified with real PostgreSQL and mutation gates.
- `slice_owned`: concurrent missing-row creation race — fixed in `25bb1b972b6ef905e764b9437c58740d60b2d199` with one shared transaction-scoped active-key lock and deterministic concurrent integration coverage.
- `future_full_spec_gate`: V2-029 API-gate dispatch and `/v1/uploads` route-root recognition — explicitly owned by Plan 07 Phase A after Plan 03. Plan 02 owns and verifies only additive namespace persistence/runtime truth, so this does not block the Plan 02 slice verdict.
- `inherited_global`: the pre-existing multi-language action-registry generation topology remains broader repository debt; exact V2-029 Go/TypeScript/fixture/migration parity is verified and no V2-029 drift remains.

## Slice Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 02 is complete for its declared persistence/auth/query/namespace scope. Overall V2-029 production readiness remains blocked by Plans 03 through 09, including Plan 07 contract routing/client gates and Plan 09 independent full-scope production review.
