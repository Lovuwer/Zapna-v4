# V2-029 Upload Domain Policy Capabilities Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Define V2-029's pure domain rules for upload kinds, lifecycle transitions, guard decisions, capabilities, and privacy-safe problem responses.

**Architecture:** `internal/uploads` owns deterministic validation before storage, handlers, or workers perform side effects. It receives V2-004 tenant context and V2-026 route capability decisions; it never creates a role system, trusts client scope, or lets a guard weaken a foundation invariant.

**Tech Stack:** Go 1.26.4, V2-004 context/idempotency/audit, V2-026 capability enforcement, V2-032 authority assertions, Node test runner.

---

## Source Inputs

- Primary spec sections: Roles And Capabilities, Upload Guards, State Machine, Stable Problem Codes, Thought Experiments.
- Data dependency: `V2-029-02-upload-schema-rls-queries.md`.
- Existing extension points: `services/core/internal/authz/capability.go`, `services/core/internal/api/problem.go`, `services/core/internal/sourcetruth`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/uploads/types.go`
- Create: `services/core/internal/uploads/problems.go`
- Create: `services/core/internal/uploads/policy.go`
- Create: `services/core/internal/uploads/validation.go`
- Create: `services/core/internal/uploads/validation_test.go`
- Create: `services/core/internal/uploads/policy_test.go`
- Create: `services/core/internal/uploads/test_fixtures.go`
- Modify: `services/core/internal/authz/capability.go`
- Modify: `services/core/internal/authz/capability_test.go`
- Modify: `services/core/internal/authz/object_predicate.go`
- Modify: `services/core/internal/authz/object_predicate_test.go`
- Modify: `services/core/internal/api/problem.go`
- Modify: `services/core/internal/api/problem_test.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Create after completion: `docs/release/production-readiness/v2-029/plan-03-verification.md`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing unit/OpenAPI tests for the exact stable problem codes: `upload.kind_not_allowed`, `upload.content_type_not_allowed`, `upload.size_limit_exceeded`, `upload.checksum_mismatch`, `upload.not_finalized`, `upload.scan_pending`, `upload.quarantined`, `upload.deleted`, `upload.wrong_store_or_outlet`, and `upload.feature_disabled`.
- [ ] Register those wire codes in the existing central `internal/api` problem taxonomy with the Plan 00 status/retryability pairs and bounded generic details. Preserve package direction: `internal/api` must not import `internal/uploads`; use the existing central registry pattern and cross-contract tests rather than creating an import cycle. Prove `NewProblem`, route status discovery, ProblemEnvelope enum generation, and OpenAPI examples retain each exact upload code; an unknown `upload.*` code must still collapse to `system.internal` rather than becoming an unregistered response.
- [ ] Add failing tests for the fixed Plan 00 constants: exact CSV/XLSX and JPEG/PNG/WebP MIME values, 15 MiB/10 MiB size ceilings, lowercase 64-hex SHA-256, 255-byte UTF-8 display filename, image pixel/dimension limits, variant dimensions/output rules, and detected-type disagreement.
- [ ] Add failing transition tests for requested through ready, cancellation, validation failure, processing failure, quarantine, and deletion. Prove only ready uploads with a clean scan can be handed downstream.
- [ ] Add failing guard tests for the five exact V2-029 keys and defaults. Prove scan enforcement, scope checks, capability checks, idempotency, audit, and quarantine cannot be bypassed by a guard value.
- [ ] Define typed upload kind, lifecycle state, scan state, the exact `not_started|queued|in_progress|blocked_by_policy|complete|failed` processing states, safe metadata, safe readiness DTO, and guard-snapshot values.
- [ ] Add the exact V2-026 capability strings `upload.request`, `upload.finalize.request`, `upload.finalize`, `upload.metadata_read`, `upload.cancel`, `upload.ready_for_parse.read`, `upload.ready_image.read`, `upload.worker.process`, and `upload.quarantine_resolve` through the existing capability contract. Do not add roles, auth middleware, support bypasses, raw-download authority, or a quarantine-resolution HTTP route absent from the normative API.
- [ ] Extend the existing V2-026 object-predicate evaluator with exactly one composite `tenant_upload_scope_or_exact_support_case` predicate and a request-local `ExactUploadSupportGrant` value. It allows tenant membership or a server-resolved grant only when actor, case, tenant, store, outlet, upload, capability, approval, status, and expiry all match. The grant comes only from Plan 04's production resolver over Plan 02's durable exact binding; `X-Zapna-Support-Case-ID` is an untrusted lookup key, and normal capability snapshots/JWT claims never synthesize the grant. Add positive tenant/exact-case tests and hidden-object denials for cross-tenant access, empty/tenant-only bindings, wrong upload/store/outlet, revoked/expired/unapproved case, missing capability, actor mismatch, guessed IDs, and spoofed case context. Do not weaken the existing generic support predicates or make case grants generally visible.
- [ ] Implement pure validators for creation input, finalize input, state transitions, store/outlet equality, downstream readiness, and support-safe response shaping.
- [ ] Implement guard evaluation from `upload_guard_policy` for create, finalize, public-variant, scan-enforcement, and emergency-pause decisions. Emergency pause blocks only new create/finalize work; ready metadata and recovery validation remain readable. A disabled public-variant guard leaves product images non-ready with `blocked_by_policy`; enabling it makes the worker recovery CAS eligible without a new upload or manual state edit.
- [ ] Apply the exact provisioning matrix: owner tenant assignments receive request, finalize-request, metadata-read, and cancel; operator assignments receive request, finalize-request, and metadata-read but no cancel; the server finalizer identity alone receives authoritative `upload.finalize`; V2-033 service receives ready-for-parse read; V2-025/V2-024 service receives ready-image read; the upload worker receives worker-process; support receives only exact-case-object metadata read; security/admin receives exact-case-object metadata read plus `upload.quarantine_resolve` only under audited break-glass. Capability checks supplement, never replace, tenant/store/outlet predicates.
- [ ] Restrict cancellation to `upload.cancel`, provisioned only to Owner assignments, plus an object predicate requiring actor ID equals `uploaded_by_actor_id`, an allowed pending/non-ready state, and the same tenant/store/outlet. Never trust a display-role string. An Operator cannot cancel even an upload it created, and an Owner cannot cancel another actor's upload by guessing its ID.
- [ ] Define the boundary explicitly: `upload.finalize.request` authorizes a human to ask the server to inspect one owned/scoped object but never to supply detected metadata or lifecycle state. Only the server-owned finalizer component using `upload.finalize` may inspect provider truth and execute `requested -> uploaded -> finalize_pending -> scan_queued`.
- [ ] Preserve quarantine review and incident-disable ownership without broadening the HTTP API: security/admin can review safe exact-case-object metadata; `upload.quarantine_resolve` is reserved for the audited operational workflow, and Plan 08 owns the break-glass guard/quarantine evidence. It never permits raw download, direct ready state, or publish authority.
- [ ] Treat a healthy missing guard row as the compiled spec default. Treat DB error, malformed key, duplicate snapshot, or unknown guard as fail closed: no create/finalize/public variant, scan enforcement on, effective emergency pause on.
- [ ] Ensure all validation output is restricted to opaque IDs, enums, bounded counts, hashes, dimensions, and reason codes. It must never include file contents, raw rows, raw scanner responses, keys, signed URLs, or personal data.

## Slice Completion Record

- [ ] Record every fresh command, exit code, summary, and artifact in `docs/release/production-readiness/v2-029/plan-03-verification.md`.
- [ ] Obtain an independent GPT-5.6 Luna high review with no valid blocking or material finding; fix findings and rerun verification when needed.
- [ ] Only then check verified task/acceptance boxes, update Plan 00's ledger with exact commits, commit the status/evidence delta, and push the existing draft PR branch.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/uploads ./internal/authz ./internal/api -run "TestProblems|TestProblem|TestValidation|TestPolicy|TestUploadCapability|TestUploadObjectPredicate" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/uploads ./internal/authz ./internal/api -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Domain and central API behavior expose the exact V2-029 problem codes/status/retryability, kinds, guard names, and lifecycle states without `system.internal` substitution.
- [ ] Workers and handlers share the same fail-closed state and scope checks.
- [ ] Existing V2-026 capabilities enforce access without a parallel role model.
- [ ] Upload guards remain domain-owned and cannot weaken V2-004/V2-026 invariants.
- [ ] Capability strings and their actor/service grant matrix are explicit, least-privilege, and provisionable without creating roles in V2-029.
- [ ] Metadata authorization is tenant-scoped or bound to one exact approved support-case object; broad tenant-only support access remains impossible and hidden.
