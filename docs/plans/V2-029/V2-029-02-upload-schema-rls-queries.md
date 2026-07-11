# V2-029 Upload Schema RLS Queries Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add durable, forced-RLS persistence for V2-029 upload objects, processed image variants, and upload-domain guard policy.

**Architecture:** One expand-only migration creates scoped upload records and a small policy table. SQLC exposes only the writes and safe reads required by V2-029 handlers and workers. Storage references remain sealed internal data and are absent from externally shaped queries.

**Tech Stack:** Postgres 16.8, goose v3, pgx v5, sqlc, Go 1.26.4, existing V2-004 tenant transaction helpers.

---

## Source Inputs

- Primary spec sections: Core Data Model, Upload Guards, State Machine, Verification Evidence.
- Upstream data foundation: `docs/plans/V2-004/V2-004-01-data-rls-tenant-context.md`.
- Catalog scope records: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md`.
- Existing DB roots: `services/core/migrations`, `services/core/internal/db/queries`, `services/core/internal/db`, `services/core/sqlc.yaml`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/migrations/202607100029_v2_029_uploads.sql`
- Create: `services/core/migrations/202607100030_v2_029_api_namespaces.sql`
- Create: `services/core/internal/db/queries/v2_029_uploads.sql`
- Modify: `services/core/sqlc.yaml`
- Create or modify generated: `services/core/internal/db/queries_v2_029.go`
- Create: `services/core/internal/db/v2_029_upload_queries_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`
- Modify: `specs/_step_up_action_registry.md`
- Modify generated: `services/core/internal/authstepup/generated_actions.go`
- Modify: `services/core/internal/authstepup/generated_actions_test.go`
- Modify: `services/core/internal/authstepup/two_person_store.go`
- Modify: `services/core/internal/authstepup/two_person_store_test.go`
- Modify: `services/core/internal/authstepup/two_person_integration_test.go`
- Modify generated: `packages/api-client-ts/src/auth-step-up-actions.ts`
- Modify generated: `packages/api-client-ts/src/auth-step-up-actions.js`
- Modify: `packages/api-client-ts/src/auth-step-up-actions.test.mjs`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Create after completion: `docs/release/production-readiness/v2-029/plan-02-verification.md`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing DB-gate tests requiring `upload_object`, `product_image_variant`, `upload_guard_policy`, and `upload_support_case_scope`; tenant/store/outlet columns; forced RLS; constrained lifecycle fields; exact case-to-upload binding; and absence of public storage-reference columns in safe query output.
- [ ] Run `node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/db-gate.test.mjs` and confirm it fails because the migration and checks do not exist.
- [ ] Create `upload_object` with tenant, store, outlet, opaque upload ID, allowed kind, lifecycle state, display-only original filename, declared/detected type, final size, SHA-256, AEAD-sealed versioned storage reference (pending before finalize, finalized/version-pinned afterward), scan state, processing state, uploader, lifecycle timestamps, deletion timestamp, and durable worker scheduling fields (`work_version`, attempt count, lease owner/expiry, next-attempt time, bounded failure code).
- [ ] Constrain kind to `stock_sheet|product_image`; constrain state to `requested|uploaded|finalize_pending|scan_queued|scanning|processing|ready|cancelled|failed_validation|failed_processing|quarantined|deleted`; constrain scan state to `not_required|queued|clean|infected|failed`; constrain processing state to exactly `not_started|queued|in_progress|blocked_by_policy|complete|failed`.
- [ ] Create `product_image_variant` with opaque variant ID, parent upload ID, tenant/store/outlet scope, required variant name `thumbnail|listing|detail`, immutable content hash, dimensions, and safe public reference. Enforce same-scope lineage and parent kind in the database by including a constrained `product_image` discriminator in the composite foreign key; a stock-sheet parent must be impossible even when IDs and scope match.
- [ ] Create `upload_guard_policy` with tenant/store/outlet scope, guard key, enabled value, updater actor reference, and timestamps. Do not fabricate tenant/store/outlet seed IDs. A healthy missing row means the compiled spec default; provide an idempotent scoped provisioning upsert for real deployment identities.
- [ ] Extend the canonical V2-026 action registry additively with exactly one non-HTTP action: `v2_029_upload_support_case_bind`, owner `V2-029`, capability `upload.metadata_read`, actor `platform_member`, proof policy `staff_strong_plus_two_person`, TTL 120 seconds, target binding `resource`, two-person policy `required`, operation identity `CLI upload-access-provision bind`, canonical registry audit event `auth.step_up.consumed`, and row registry version 1. Keep the separate domain event `upload.support_case_bind_authorized` out of `auth_step_up_action.audit_event`; it is emitted by the binding transaction. Seed the action through the V2-029 migration using the V2-026 disabled/shadow deployment convention, then regenerate Go and TypeScript metadata. Update parity/drift/permission/target-binding tests to read additive registry migrations without rewriting V2-026 history; unknown, disabled, metadata-divergent, non-allowlisted registry-audit, or HTTP-route-attached variants fail closed. Plan 08 alone records controlled activation to enabled/enforce for real platform identities; this is a V2-026 registry extension, never a V2-048 dependency.
- [ ] Factor the existing V2-026 `ConsumeApprovedTwoPersonApproval` lifecycle into a transaction-aware primitive while preserving its public behavior and canonical execution audit (`auth.two_person.approved` with bounded result `executed`). It must lock one request, require `approved`, unexpired, exact action/requester/case/tenant/target hash, and CAS it once to `executed`; a caller-supplied transaction may then write its owned mutation and domain audit before one commit. The action registry's `auth.step_up.consumed` metadata value does not authorize a duplicate event from this primitive. No raw status update or parallel approval consumer is allowed. Unit and real-Postgres tests prove unknown action, disabled/shadow action, expired request, target mismatch, event/payload parity, double consume, concurrent consume, rollback of execution/domain audits, and existing V2-026 callers remain unchanged.
- [ ] Create `upload_support_case_scope` with support case ID, tenant/store/outlet/upload ID, `active|revoked|expired` status, expiry, binder actor, binding version, the consumed bind-request ID/target-hash reference, and timestamps. Its composite foreign key binds one exact `upload_object`; its case foreign key uses the accepted V2-026 case table; the consumed request is unique so one approval cannot authorize multiple bindings. Provisioning succeeds only under platform action `v2_029_upload_support_case_bind` through one transaction that joins the authoritative V2-026 case and actor-capability rows, verifies the binder has active case-bound `upload.metadata_read`, and requires the case approved/executed and not denied, rolled back, revoked, or expired. Recompute the V2-026 `TargetBindingResource` hash server-side with the registered action, authenticated binder actor, `target_type=upload_metadata`, `target_id=upload_id`, and `tenant_id=tenant_id`; then call the transaction-aware V2-026 consume primitive for the same requester/case/action/hash before writing the binding and bounded domain audit `upload.support_case_bind_authorized`. Any binding/domain-audit failure rolls back approval consumption. An exact retry may return idempotent success only for the already-active same case/upload/request/binder tuple; an executed request cannot create a second binding or recreate a revoked one. Derive store/outlet from upload lineage, never caller evidence; do not seed or infer bindings from ordinary membership, tenant-only access, or an untrusted evidence blob.
- [ ] Apply tenant forced RLS to upload, variant, and guard tables with the existing `app.tenant_id` context. Enforce store/outlet isolation through mandatory scoped predicates, composite keys, and composite foreign keys; do not claim nonexistent store/outlet session RLS. Force RLS on `upload_support_case_scope` with no ordinary tenant policy: only the narrowly allowlisted bind and `v2_029_upload_support_case_resolve` platform actions may write/read one exact case/upload pair, after which the actual metadata load runs under `db.WithTenant`. Do not give ordinary tenant reads access to sealed storage references, case bindings, raw scanner output, or signed transfer material.
- [ ] Add scoped indexes for upload lookup, upload state/scan work pickup, checksum lookup, uploader history, image parent/variant retrieval, and guard lookup. Do not add a global dedup uniqueness constraint.
- [ ] Add SQLC queries for scoped create, get-for-finalize, exact compare-and-swap transitions (`requested -> uploaded -> finalize_pending -> scan_queued` and later worker transitions), owner/uploader-bound pending cancel, safe metadata read, clean stock-sheet readiness, clean image readiness, atomic variant-set insert, guard snapshot lookup, scoped guard provisioning, exact support-case bind/revoke/resolve, and tenant-scoped live storage-reference inventory candidates. The support resolver query takes only authenticated actor ID, untrusted case ID, path upload ID, required capability, and current time; it joins the authoritative V2-026 case/capability records, durable exact binding, bound upload, and uniquely referenced consumed approval. Return authoritative tenant/store/outlet/upload scope only when the approval remains `executed` and exact action/requester/case/tenant/hash plus every case/binding/capability status/expiry predicate holds. It never accepts caller/request tenant, store, or outlet scope. The key inventory query may return sealed candidates only to the tenant-scoped internal verifier; attribution to a key ID happens after Plan 04 authenticates each envelope, never from an unauthenticated outer `kid`.
- [ ] Use `upload_object` state plus lease fields as the only durable queue. Discover `scan_queued`, `processing/queued`, due product images in `state=processing, processing_state=blocked_by_policy`, and expired leases in `scanning` or `processing/in_progress`. Claim with `FOR UPDATE SKIP LOCKED`, a new fencing `work_version`, and the narrowly allowlisted platform actions `v2_029_upload_worker_discover` and `v2_029_upload_worker_resolve`; after resolving authoritative tenant identity, all reads and writes run under `db.WithTenant`.
- [ ] Add tenant-scoped fenced recovery CAS operations. A scanner timeout must return `scanning -> scan_queued` with `scan_state=queued`, a bounded `next_attempt_at`, cleared lease, and incremented fence before retry; a crash may leave `scanning`, so expired-lease takeover performs the same repair or atomically claims it with a new fence. A handled processing-provider failure and an expired `processing/in_progress` lease must atomically become a newly fenced `processing/queued` candidate or be claimed directly under the new lease. Candidate discovery must consume every queued state; no recovery transition may strand an unclaimed row.
- [ ] Add a tenant-scoped recovery CAS for public-variant enablement: a claimed due blocked image that now sees the guard on changes `processing_state=blocked_by_policy -> in_progress` under the current fenced lease and resumes processing inline. If still off, release the lease and set a bounded later `next_attempt_at`. Every transition rejects the previous fence.
- [ ] Define guard dependency behavior: a healthy missing row uses the spec default; a DB error or malformed snapshot fails closed by disabling create/finalize/public variants, preserving scan enforcement, and applying effective emergency pause. Never interpret dependency failure as a disabled scan requirement.
- [ ] Extend V2-050 persistence additively with canonical `/v1/uploads` and the shared `/v1/internal` namespace. Add both `uploads` and `internal` to the allowed surface set, persist those exact surface values, retain V2-004/V2-050 ownership of the shared internal root, and defer the seven route-version rows to Plans 04 and 06.
- [ ] Add Go query and real Postgres RLS tests for no-context denial, cross-tenant denial, cross-outlet denial, sealed-reference omission from safe projections, pooled tenant-context isolation, and denial of ordinary access to support-case bindings.
- [ ] Extend `db:migration:check --spec V2-029` with all four tables, exact kind/lifecycle/scan/processing/case-status constraints, forced-RLS, scope, checksum, support-case composite lineage/unique consumed approval, the exact additive V2-026 action-registry row and generated-metadata parity, and non-public-storage evidence.
- [ ] Add real-Postgres tests for concurrent lease claims, stale-fence rejection, scanner-timeout requeue, expired `scanning` takeover, expired `processing/in_progress` takeover, queued-processing pickup, exact lifecycle CAS, product-image-only variant lineage, missing-row guard defaults, fail-closed guard dependency errors, scoped provisioning idempotence, namespace reconciliation, and support-case bind/resolve/revoke. Case tests must cover active exact upload success and hidden/denied spoofed header, unknown/disabled action, missing/inactive capability, missing/unapproved/expired bind request, target-hash/request mismatch, double/concurrent consume, exact committed retry, revoke-then-old-request rebind denial, binding/audit rollback leaving the approval unconsumed, empty or tenant-only target, wrong upload/store/outlet/tenant, unapproved/denied/rolled-back/expired case, expired/revoked binding, actor mismatch, caller-scope injection, and pooled-context isolation.

## Slice Completion Record

- [ ] Record every fresh command, exit code, summary, and artifact in `docs/release/production-readiness/v2-029/plan-02-verification.md`.
- [ ] Obtain an independent GPT-5.6 Luna high review with no valid blocking or material finding; fix findings and rerun verification when needed.
- [ ] Only then check verified task/acceptance boxes, update Plan 00's ledger with exact commits, commit the status/evidence delta, and push the existing draft PR branch.

## Verification Commands

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/db-gate.test.mjs }
Invoke-CheckedNative { node --test packages/api-client-ts/src/auth-step-up-actions.test.mjs }
Invoke-CheckedNative { corepack pnpm db:migration:check --report json --spec V2-029 }
Push-Location services/core; go test ./internal/db -run "TestV2029|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/authstepup -run "TestGeneratedActions|TestRegistry|TestTwoPerson|TestV2029UploadSupportBind" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-029 RLS evidence' }
Push-Location services/core; go test -tags=integration ./internal/db ./internal/authstepup -run "TestV2029UploadRLS|TestV2029UploadLease|TestV2029GuardProvisioning|TestV2029UploadSupportCase|TestV2029UploadSupportBind" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] All upload-domain records are tenant/store/outlet scoped and forced-RLS protected.
- [ ] Only the two V2-029 kinds and the exact declared lifecycle, scan, and processing-state enums can persist.
- [ ] Image variants can exist only for scoped product-image uploads.
- [ ] Safe projections cannot return sealed object references or signed transfer URLs.
- [ ] Guard policy is upload-owned, resolves healthy missing rows to spec defaults, and is independent of V2-048.
- [ ] Guard defaults are compiled and scoped provisioning is explicit; no migration invents tenant/store/outlet identities.
- [ ] The support-bind operation is an exact generated V2-026 registry action, and one approved request is consumed atomically with one binding and its audit; rollback, replay, or revocation cannot reuse it.
- [ ] Worker discovery and exact support-case resolution are the only V2-029 platform-global reads; both are action-allowlisted and audited. The support path resolves exactly one durable case/upload tuple and cannot be produced from a normal JWT or capability snapshot. All object processing and the resulting safe metadata load are tenant-scoped, worker writes use lease fencing, and scanner timeouts plus expired `scanning`/`processing/in_progress` leases are reclaimable without a stale commit or stranded queued state.
- [ ] Support resolution accepts one supplied `X-Zapna-Support-Case-ID` plus upload ID through an approved, unexpired, active exact binding; it cannot enumerate uploads and the metadata query itself runs tenant-scoped.
