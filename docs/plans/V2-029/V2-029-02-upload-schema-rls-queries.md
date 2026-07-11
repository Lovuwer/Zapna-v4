# V2-029 Upload Schema RLS Queries Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add durable, forced-RLS persistence for V2-029 upload objects, processed image variants, and upload-domain guard policy.

**Architecture:** Expand-only upload and namespace migrations extend the accepted V2-004, V2-026, and V2-050 foundations. One canonical query file is generated through a dedicated pinned SQLC configuration into `v2029sqlc`; `internal/db` exposes aliases plus a separate typed, fail-fast `V2029QueryModule` without changing the shared handwritten query aggregate. Storage references remain sealed internal data, support lookup returns scope rather than an upload row, and the shared guard resolver centralizes persistence dependency semantics for later domain/runtime slices.

**Tech Stack:** Postgres 16.8, goose v3, pgx v5, sqlc, Go 1.26.4, existing V2-004 tenant transaction helpers.

---

## Source Inputs

- Primary spec sections: Core Data Model, Upload Guards, State Machine, Verification Evidence.
- Upstream data foundation: `docs/plans/V2-004/V2-004-01-data-rls-tenant-context.md`.
- Catalog scope records: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md`.
- Existing DB roots: `services/core/migrations`, `services/core/internal/db/queries`, `services/core/internal/db`, and the established sqlc configurations.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 Plan 02, upload persistence, RLS, generated query contracts, and exact support-binding persistence.
- Foundation dependencies read: V2-004 tenant/RLS/worker transaction patterns, V2-026 capability/step-up/two-person/audit contracts, and V2-050 API namespace registry contracts.
- Foundation owner for API/runtime/RLS: V2-004, with V2-050 retaining `/v1` namespace and route-version ownership.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050; this slice adds no public upload route or OpenAPI operation.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048 remains non-foundational for Phase 1; no V2-048 flag, SDK, rollout API, experiment scaffold, or kill-switch dependency is introduced. No POS/ERP adapter, local agent, platform-admin product, parallel auth system, parallel DB/query foundation, parallel worker runtime, or parallel generated-client stack is introduced.
- Existing files/routes/gates extended: V2-004 tenant transactions and DB gates, V2-026 action metadata/two-person lifecycle, V2-050 namespace reconciliation, and the existing TypeScript action metadata generator surface.
- New foundation introduced: No.

## Slice Boundary

Plan 02 owns durable schema invariants, forced-RLS policy, canonical SQLC source and generated contracts, exact support-case binding/lookup persistence, durable worker eligibility and fencing primitives, and the fail-closed guard-snapshot input resolver in `internal/uploads`. Plan 03 owns the upload domain state machine, capability decisions, and pure guard decisions layered over that resolver. Plan 04 owns HTTP header-to-grant resolution, public handlers, finalization, storage, tenant-scoped safe metadata delivery, and handler invocation of guard policy. Plan 05 owns scheduler/scanner/image runtime behavior, worker guard-policy invocation, audit emission, platform discovery orchestration, tenant re-entry, retries, and recovery execution. Persistence primitives created here are prerequisites for those slices, not evidence that their runtime behavior is complete.

## Failure And Maintainability Invariants

- Parallel truth is forbidden: one database-owned safe upload projection supplies safe metadata plus stock-sheet and product-image readiness queries; those consumers may add readiness predicates but may not copy or widen the projection column list.
- One invoker-rights support-authority relation/predicate owns the post-consume case, capability, approval, binding, actor, status, and expiry checks. Exact retry and support resolution may add request-specific filters but may not copy the authority join graph.
- Every canonical `-- name:` query is discovered from the SQL source and classified exactly once by the static verifier. Adding an unclassified query, classifying one twice, widening a safe projection, using a wildcard, omitting tenant/store/outlet scope, or omitting a required fence must fail the gate.
- HTTP step-up route validation reuses the canonical V2-050 route grammar. The exact `v2_029_upload_support_case_bind` plus `CLI upload-access-provision bind` pair is the sole non-HTTP exception; a second permissive route parser is forbidden.
- Worker time is database-authoritative. Caller-observed time must be within five seconds of the statement clock before it can authorize work; a new lease is exactly two minutes, while retry/policy rechecks are from five seconds through five minutes. Tests create expired/due fixtures explicitly rather than issuing production claims with invalid windows.
- V2-029 queries use one separate namespaced, typed, fail-fast module boundary. The shared handwritten `db.Queries` aggregate remains unchanged; a partially initialized anonymous generated interface that can panic at first use is forbidden.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Modify: `docs/plans/V2-029/V2-029-00-plan-index.md`, `docs/plans/V2-029/V2-029-02-upload-schema-rls-queries.md`, `docs/plans/V2-029/V2-029-04-signed-upload-create-finalize-apis.md`, and `docs/plans/V2-029/V2-029-07-openapi-generated-client-contract-gates.md` to track exact resolver/namespace/gate ownership and the verified slice contract without checking completion early.
- Create: `services/core/migrations/202607100029_v2_029_uploads.sql`
- Create: `services/core/migrations/202607100030_v2_029_api_namespaces.sql`
- Create: `services/core/internal/db/queries/v2_029_uploads.sql` as the single canonical V2-029 SQLC query source.
- Create: `services/core/sqlc.v2_029.yaml` as the sole generator owner for that query source.
- Verify unchanged: `services/core/sqlc.yaml` remains free of duplicate V2-029 ownership.
- Create generated directory: `services/core/internal/db/v2029sqlc/`.
- Create: `services/core/internal/db/queries_v2_029.go` as an alias-only compatibility facade with no executable SQL.
- Verify unchanged: `services/core/internal/db/queries.go` remains the shared handwritten query aggregate and does not embed a nullable generated interface.
- Create: `services/core/internal/db/v2_029_query_module.go` as the typed, fail-fast V2-029 query composition boundary.
- Create: `services/core/internal/db/v2_029_upload_queries_test.go`.
- Create: `services/core/internal/db/v2_029_upload_integration_test.go`.
- Modify: `services/core/internal/db/tenant_context.go`.
- Modify: `services/core/internal/db/tenant_context_test.go`.
- Create: `services/core/internal/uploads/guards.go` as the shared persistence-input resolver that Plan 03 extends with domain policy.
- Create: `services/core/internal/uploads/guards_test.go`.
- Create: `services/core/internal/authstepup/v2_029_upload_support_bind.go`.
- Create: `services/core/internal/authstepup/v2_029_upload_support_bind_test.go`.
- Create: `services/core/internal/authstepup/v2_029_upload_support_bind_integration_test.go`.
- Modify: `services/core/internal/authstepup/generated_actions.go`.
- Modify: `services/core/internal/authstepup/generated_actions_test.go`.
- Modify: `services/core/internal/authstepup/protected_route_guard.go`.
- Modify: `services/core/internal/authstepup/registry.go`.
- Modify: `services/core/internal/authstepup/registry_seed_test.go`.
- Modify: `services/core/internal/authstepup/registry_test.go`.
- Modify: `services/core/internal/authstepup/target_guard.go`.
- Modify: `services/core/internal/authstepup/target_guard_test.go`.
- Modify: `services/core/internal/authstepup/two_person.go`.
- Modify: `services/core/internal/authstepup/two_person_store.go`.
- Modify: `services/core/internal/authstepup/two_person_test.go`.
- Modify: `services/core/internal/authstepup/two_person_integration_test.go`.
- Modify: `specs/_step_up_action_registry.md`.
- Modify generated: `packages/api-client-ts/src/auth-step-up-actions.ts`.
- Modify: `packages/api-client-ts/src/auth-step-up-actions.test.mjs`.
- Modify: `packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json`.
- Modify: `services/core/internal/apiversioning/namespace.go`.
- Create: `services/core/internal/apiversioning/v2_029_namespace_integration_test.go`.
- Modify: `scripts/repo/api-gate.ts`.
- Modify: `scripts/repo/api-gate.test.mjs`.
- Create: `scripts/repo/api-route-pattern.ts` as the shared canonical HTTP method/path-template grammar consumed by V2-050 route roots and V2-026 action metadata.
- Modify: `scripts/repo/db-gate.ts`.
- Modify: `scripts/repo/db-gate.test.mjs`.
- Create: `scripts/repo/verify-v2-029-sqlc.mjs`.
- Create: `scripts/repo/verify-v2-029-sqlc.test.mjs`.
- Create: `scripts/repo/verify-v2-029-facade.go`.
- Modify: `package.json` and `pnpm-lock.yaml` to expose the deterministic structured SQLC verification command and pin its YAML parser dependency.
- Create after completion: `docs/release/production-readiness/v2-029/plan-02-verification.md`.

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing DB-gate tests requiring `upload_object`, `product_image_variant`, `upload_guard_policy`, and `upload_support_case_scope`; tenant/store/outlet columns; forced RLS; constrained lifecycle fields; exact case-to-upload binding; and absence of public storage-reference columns in safe query output.
- [ ] Run `node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/db-gate.test.mjs` and confirm it fails because the migration and checks do not exist.
- [ ] Create `upload_object` with tenant, store, outlet, opaque upload ID, allowed kind, lifecycle state, display-only original filename, declared/detected type, final size, SHA-256, AEAD-sealed versioned storage reference (pending before finalize, finalized/version-pinned afterward), scan state, processing state, uploader, lifecycle timestamps, deletion timestamp, and durable worker scheduling fields (`work_version`, attempt count, lease owner/expiry, next-attempt time, bounded failure code).
- [ ] Constrain kind to `stock_sheet|product_image`; constrain state to `requested|uploaded|finalize_pending|scan_queued|scanning|processing|ready|cancelled|failed_validation|failed_processing|quarantined|deleted`; constrain scan state to `not_required|queued|clean|infected|failed`; constrain processing state to exactly `not_started|queued|in_progress|blocked_by_policy|complete|failed`. Add cross-column worker-state consistency constraints so scan-queued, scanning, processing-queued, processing-in-progress, and blocked-product-image rows have claimable state/lease combinations rather than merely valid independent enum values.
- [ ] Create `product_image_variant` with opaque variant ID, parent upload ID, tenant/store/outlet scope, required variant name `thumbnail|listing|detail`, immutable content hash, dimensions, and safe public reference. Enforce same-scope lineage and parent kind in the database by including a constrained `product_image` discriminator in the composite foreign key; a stock-sheet parent must be impossible even when IDs and scope match.
- [ ] Create `upload_guard_policy` with tenant/store/outlet scope, guard key, enabled value, updater actor reference, and timestamps. Do not fabricate tenant/store/outlet seed IDs. A healthy missing row means the compiled spec default; provide an idempotent scoped provisioning upsert for real deployment identities.
- [ ] Extend the canonical V2-026 action registry additively with exactly one non-HTTP action: `v2_029_upload_support_case_bind`, owner `V2-029`, capability `upload.metadata_read`, actor `platform_member`, proof policy `staff_strong_plus_two_person`, TTL 120 seconds, target binding `resource`, two-person policy `required`, operation identity `CLI upload-access-provision bind`, canonical registry audit event `auth.step_up.consumed`, and row registry version 1. Keep the separate domain event `upload.support_case_bind_authorized` out of `auth_step_up_action.audit_event`; it is emitted by the binding transaction. Seed the action through the V2-029 migration using the V2-026 disabled/shadow deployment convention, then regenerate Go and TypeScript metadata. Update parity/drift/permission/target-binding tests to read additive registry migrations without rewriting V2-026 history; unknown, disabled, metadata-divergent, non-allowlisted registry-audit, or HTTP-route-attached variants fail closed. Plan 08 alone records controlled activation to enabled/enforce for real platform identities; this is a V2-026 registry extension, never a V2-048 dependency.
- [ ] Factor the existing V2-026 `ConsumeApprovedTwoPersonApproval` lifecycle into a transaction-aware primitive while preserving its public behavior and canonical execution audit (`auth.two_person.approved` with bounded result `executed`). It must lock one request, require `approved`, unexpired, exact action/requester/case/tenant/target hash, and CAS it once to `executed`; a caller-supplied transaction may then write its owned mutation and domain audit before one commit. The action registry's `auth.step_up.consumed` metadata value does not authorize a duplicate event from this primitive. Sequential or concurrent same-action/target/requester duplicate requests must serialize on one shared transaction-scoped active key and return the existing approval rather than consume a new proof or collide with the active unique index, while a request operation cannot expire that row before the database clock reaches its immutable expiry. No raw status update or parallel approval consumer is allowed. Unit and real-Postgres tests prove unknown action, disabled/shadow action, expired request, sequential/concurrent active duplicate request, premature direct expiry denial, target mismatch, event/payload parity, double consume, concurrent consume, rollback of execution/domain audits, and existing V2-026 callers remain unchanged.
- [ ] Create `upload_support_case_scope` with support case ID, tenant/store/outlet/upload ID, `active|revoked|expired` status, expiry, binder actor, binding version, the consumed bind-request ID/target-hash reference, and timestamps. Its composite foreign key binds one exact `upload_object`; its case foreign key uses the accepted V2-026 case table; the consumed request is unique so one approval cannot authorize multiple bindings. Provisioning succeeds only under platform action `v2_029_upload_support_case_bind` through one transaction that joins the authoritative V2-026 case and actor-capability rows, verifies the binder has active case-bound `upload.metadata_read`, and requires the case approved/executed and not denied, rolled back, revoked, or expired. Recompute the V2-026 `TargetBindingResource` hash server-side with the registered action, authenticated binder actor, `target_type=upload_metadata`, `target_id=upload_id`, and `tenant_id=tenant_id`; then call the transaction-aware V2-026 consume primitive for the same requester/case/action/hash before writing the binding and bounded domain audit `upload.support_case_bind_authorized`. Any binding/domain-audit failure rolls back approval consumption. An exact retry may return idempotent success only for the already-active same case/upload/request/binder tuple; an executed request cannot create a second binding or recreate a revoked one. Derive store/outlet from upload lineage, never caller evidence; do not seed or infer bindings from ordinary membership, tenant-only access, or an untrusted evidence blob.
- [ ] Apply tenant forced RLS to upload, variant, and guard tables with the existing `app.tenant_id` context. Enforce store/outlet isolation through mandatory scoped predicates, composite keys, and composite foreign keys; do not claim nonexistent store/outlet session RLS. Force RLS on `upload_support_case_scope` with no ordinary tenant policy: only the narrowly allowlisted bind and `v2_029_upload_support_case_resolve` platform actions may mutate/read one exact binding. The support context has no `upload_object` policy and therefore cannot select the sealed row; Plan 04 must use the returned scope to perform a separate tenant-scoped safe metadata load. Do not give ordinary tenant reads access to sealed storage references, case bindings, raw scanner output, or signed transfer material.
- [ ] Add only nonredundant scoped indexes for state/scan work pickup, checksum lookup, uploader history, and image retrieval. Reuse primary-key and unique-constraint indexes for exact upload, variant-parent, and guard-key lookup; do not duplicate them or add a global dedup uniqueness constraint.
- [ ] Add SQLC queries for scoped create, get-for-finalize, exact compare-and-swap transitions (`requested -> uploaded -> finalize_pending -> scan_queued`, scan-clean/quarantine, processing block/resume/release/complete/fail, retry, and expired-lease takeover), owner/uploader-bound pending cancel, safe metadata read, clean stock-sheet readiness, clean image readiness, atomic variant-set insert, guard snapshot lookup, scoped guard provisioning, exact support-case bind/revoke/resolve, and tenant-scoped live storage-reference inventory candidates. The support resolver accepts only authenticated actor ID, untrusted case ID, and path upload ID. One invoker-rights `v2029_upload_support_authority` view fixes capability to `upload.metadata_read`, evaluates expiry against the database statement clock, and joins the authoritative V2-026 case/capability records, durable exact binding, and uniquely referenced consumed approval without selecting or joining the `upload_object` row. The resolver returns only authoritative tenant/store/outlet/upload scope when approval, action, requester, case, target hash, capability, binding status, and expiry predicates all match. Plan 04 must re-enter tenant scope and use the safe upload projection before shaping metadata. The key inventory query may return sealed candidates only to the tenant-scoped internal verifier; attribution to a key ID happens after Plan 04 authenticates each envelope, never from an unauthenticated outer `kid`.
- [ ] Keep `services/core/internal/db/queries/v2_029_uploads.sql` as the only canonical SQL source. Generate it only through `services/core/sqlc.v2_029.yaml` into `internal/db/v2029sqlc`; keep `queries_v2_029.go` alias-only and compose generated queries through the separate typed `V2029QueryModule`/`NewV2029Queries` boundary while leaving the shared `db.Queries` aggregate unchanged. Add a pinned SQLC 1.30.0 verifier that regenerates in a temporary directory, compares the exact committed file inventory/content, rejects multiple config owners, and rejects executable SQL in the facade. Make the recurring DB-gate tests prove those ownership invariants.
- [ ] Use `upload_object` state plus lease fields as the only durable queue and define one canonical `v2029_upload_work_discoverable` predicate shared by discovery, claim, and expired-lease takeover SQL. Persistence discovery covers `scan_queued`, `processing/queued`, due product images in `state=processing, processing_state=blocked_by_policy`, and expired leases in `scanning` or `processing/in_progress`; tenant-scoped claim/takeover queries use `FOR UPDATE SKIP LOCKED` and a new fencing `work_version`. Plan 05 owns the scheduler's audited platform call, authoritative tenant resolution, `db.WithTenant` re-entry, and execution of these primitives.
- [ ] Add tenant-scoped fenced recovery CAS primitives. Scanner retry can return `scanning -> scan_queued` with `scan_state=queued`, bounded `next_attempt_at`, cleared lease, and an incremented fence; expired `scanning` takeover can perform the same repair or claim under a new fence. Processing retry and expired `processing/in_progress` takeover can return to or claim `processing/queued` under a new fence. Static and real-Postgres tests must prove every discoverable state is claimable and every stale fence is rejected; Plan 05 owns the runtime decision to invoke each transition.
- [ ] Add tenant-scoped public-variant recovery CAS primitives: a due blocked product image may move `processing_state=blocked_by_policy -> in_progress` only under its current fenced lease, while a still-disabled result releases the lease with bounded `next_attempt_at`. Every transition rejects the previous fence; Plan 03 owns the guard decision and Plan 05 owns inline processing/retry orchestration.
- [ ] Implement one shared guard-snapshot resolver in `internal/uploads`: a healthy missing row uses the five compiled spec defaults; duplicate, unknown, malformed, dependency-error, or scan-disabled input returns the fail-closed snapshot. Fail closed disables create/finalize/public variants, keeps scan enforcement on, and applies effective emergency pause. Emergency pause itself blocks new create/finalize work without blocking public-variant recovery. This slice owns persistence-input semantics only; Plan 03 owns the complete domain policy/state-machine decisions that consume the snapshot.
- [ ] Extend V2-050 persistence/runtime namespace truth additively with canonical `/v1/uploads` and the shared `/v1/internal` namespace. Add both `uploads` and `internal` to the allowed surface set, persist those exact surface values, retain V2-004/V2-050 ownership of the shared internal root and its established `internal_service` caller, and defer the seven route-version rows to Plans 04 and 06. Plan 07 Phase A verifies/reuses these records and owns V2-029 API-gate dispatch/route-root recognition; it does not create a parallel namespace source.
- [ ] Add Go query and real Postgres RLS tests for no-context denial, cross-tenant denial, cross-outlet denial, sealed-reference omission from safe projections, pooled tenant-context isolation, denial of ordinary access to support-case bindings, and denial of base-table upload/sealed-reference reads in the narrow platform support context.
- [ ] Extend `db:migration:check --spec V2-029` and its mutation tests with all four tables; exact kind/lifecycle/scan/processing/case-status and cross-column worker consistency constraints; forced-RLS policy/function inventories; UUID-setting and canonical worker-eligibility helpers; scope/checksum/support-case composite lineage; unique consumed approval; the exact additive V2-026 action-registry row and generated-metadata parity; non-public-storage evidence; nonredundant indexes; and the single-owner SQLC/facade invariants.
- [ ] Add real-Postgres tests for concurrent lease claims, stale-fence rejection, scanner-timeout requeue, expired `scanning` takeover, expired `processing/in_progress` takeover, queued-processing pickup, exact lifecycle CAS, product-image-only variant lineage, missing-row guard defaults, fail-closed guard dependency errors, scoped provisioning idempotence, namespace reconciliation, and support-case bind/resolve/revoke. Case tests cover active exact lookup success; ordinary-tenant binding denial; platform base-table upload denial; canonical UUID v7 and malformed setting behavior; unknown/disabled action; missing/inactive capability; missing/unapproved/expired bind request; target-hash/request mismatch; direct SQL authority rewrite; double/concurrent consume; retry after prior request expiry; exact committed retry; revoke-then-old-request rebind denial; binding/audit rollback leaving approval unconsumed; empty or tenant-only target; wrong upload/store/outlet/tenant; unapproved/denied/rolled-back/expired case; expired/revoked binding; actor mismatch; caller-scope injection; resolve/revoke audit parity; and pooled-context isolation. Header parsing and conversion of this lookup into an exact request-local support grant remain Plan 04 work.

## Slice Completion Record

- [ ] Record every fresh command, exit code, summary, and artifact in `docs/release/production-readiness/v2-029/plan-02-verification.md`.
- [ ] Obtain an independent GPT-5.6 Luna high review with no valid blocking or material finding; fix findings and rerun verification when needed.
- [ ] Only then check verified task/acceptance boxes, update Plan 00's ledger with exact commits, commit the status/evidence delta, and push the existing draft PR branch.

## Verification Commands

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/db-gate.test.mjs }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029|route-pattern validation" scripts/repo/api-gate.test.mjs }
Invoke-CheckedNative { node --experimental-strip-types --test packages/api-client-ts/src/auth-step-up-actions.test.mjs }
Invoke-CheckedNative { node --test scripts/repo/verify-v2-029-sqlc.test.mjs }
Invoke-CheckedNative { corepack pnpm db:migration:check --report json --spec V2-029 }
Push-Location services/core
Invoke-CheckedNative { docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc:1.30.0 vet -f sqlc.v2_029.yaml }
Pop-Location
Invoke-CheckedNative { corepack pnpm db:v2-029:sqlc:verify }
Push-Location services/core; go test ./internal/uploads -run "TestGuard" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }

# Use a fresh disposable Postgres database for the targeted persistence/RLS commands.
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL must name a fresh disposable Postgres database for V2-029 evidence' }
Push-Location services/core; go test ./internal/db -run "TestV2029|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/authstepup -run "TestGeneratedActions|TestRegistry|TestTwoPerson|TestV2029UploadSupport" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/apiversioning -run "TestV2029Namespace" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test -tags=integration ./internal/db ./internal/authstepup ./internal/apiversioning -run "TestV2029UploadRLS|TestV2029UploadLeaseRecoveryAndFencing|TestV2029GuardProvisioning|TestV2029UploadSupport|TestV2029Namespace" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }

# The repository-wide unit/compile suite must not inherit the optional integration DSN.
$v2029TargetedDatabaseURL = $env:ZAPNA_TEST_DATABASE_URL
$v2029RequireIntegrationDB = $env:ZAPNA_REQUIRE_INTEGRATION_DB
$env:ZAPNA_TEST_DATABASE_URL = $null
$env:ZAPNA_REQUIRE_INTEGRATION_DB = $null
$v2029AllGoCode = 1
Push-Location services/core
try {
  go test ./... -count=1
  $v2029AllGoCode = $LASTEXITCODE
} finally {
  Pop-Location
  $env:ZAPNA_TEST_DATABASE_URL = $v2029TargetedDatabaseURL
  $env:ZAPNA_REQUIRE_INTEGRATION_DB = $v2029RequireIntegrationDB
}
if ($v2029AllGoCode -ne 0) { exit $v2029AllGoCode }
Invoke-CheckedNative { git diff --check }
```

## Acceptance Criteria

- [ ] All upload-domain records are tenant/store/outlet scoped and forced-RLS protected.
- [ ] Only the two V2-029 kinds and the exact declared lifecycle, scan, and processing-state enums can persist.
- [ ] Image variants can exist only for scoped product-image uploads.
- [ ] Safe projections cannot return sealed object references or signed transfer URLs.
- [ ] Guard policy is upload-owned, and one shared resolver converts persistence rows into healthy defaults or a fail-closed snapshot without a V2-048 dependency; Plan 03 remains the owner of complete upload-domain policy and state-machine decisions.
- [ ] Guard defaults are compiled and scoped provisioning is explicit; no migration invents tenant/store/outlet identities, and emergency pause does not disable recovery reads or public-variant recovery.
- [ ] The support-bind operation is an exact generated V2-026 registry action, and one approved request is consumed atomically with one binding and its audit; rollback, replay, or revocation cannot reuse it.
- [ ] One canonical SQLC source has one pinned generator owner; regenerated output exactly matches the committed `v2029sqlc` package, and the compatibility facade contains aliases rather than duplicate SQL.
- [ ] Worker discovery and claim/takeover queries share one durable eligibility predicate, expose only bounded identity/scope required for later tenant resolution, and reject stale fences. Plan 05 remains responsible for audited platform discovery, tenant re-entry, scanner/processor execution, retry scheduling, and proving end-to-end recovery.
- [ ] Support persistence resolves only one approved, unexpired, active exact case/upload binding to authoritative scope and cannot enumerate or select the sealed upload row. Plan 04 remains responsible for treating `X-Zapna-Support-Case-ID` as untrusted input, creating the exact request-local grant, and performing the tenant-scoped safe metadata query.
- [ ] `/v1/uploads` and shared `/v1/internal` namespace records reconcile through the existing V2-050 registry; public and internal upload route-version rows remain deferred to Plans 04 and 06.
