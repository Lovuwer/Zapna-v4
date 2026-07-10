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

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing unit tests for the exact stable problem codes: `upload.kind_not_allowed`, `upload.content_type_not_allowed`, `upload.size_limit_exceeded`, `upload.checksum_mismatch`, `upload.not_finalized`, `upload.scan_pending`, `upload.quarantined`, `upload.deleted`, `upload.wrong_store_or_outlet`, and `upload.feature_disabled`.
- [ ] Add failing tests for allowed stock-sheet type families (CSV and XLSX), supported image type families, size limits, checksum shape, display filename sanitization, and detected-type disagreement.
- [ ] Add failing transition tests for requested through ready, cancellation, validation failure, processing failure, quarantine, and deletion. Prove only ready uploads with a clean scan can be handed downstream.
- [ ] Add failing guard tests for the five exact V2-029 keys and defaults. Prove scan enforcement, scope checks, capability checks, idempotency, audit, and quarantine cannot be bypassed by a guard value.
- [ ] Define typed upload kind, state, scan-state, processing-state, safe metadata, safe readiness DTO, and guard-snapshot values.
- [ ] Define owner/operator creation/read/cancel capabilities, service-worker finalize/scan/process capability, support safe-read capability, and security quarantine-review capability as V2-026 route capability strings. Add capability data only through the existing V2-026 contract; do not add roles, auth middleware, or step-up bypasses.
- [ ] Implement pure validators for creation input, finalize input, state transitions, store/outlet equality, downstream readiness, and support-safe response shaping.
- [ ] Implement guard evaluation from `upload_guard_policy` for create, finalize, public-variant, and emergency-pause decisions. Emergency pause blocks only new create/finalize work; ready metadata and recovery validation remain readable.
- [ ] Ensure all validation output is restricted to opaque IDs, enums, bounded counts, hashes, dimensions, and reason codes. It must never include file contents, raw rows, raw scanner responses, keys, signed URLs, or personal data.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/uploads -run "TestProblems|TestValidation|TestPolicy" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/uploads -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Domain behavior exposes the exact V2-029 problem codes, kinds, guard names, and lifecycle states.
- [ ] Workers and handlers share the same fail-closed state and scope checks.
- [ ] Existing V2-026 capabilities enforce access without a parallel role model.
- [ ] Upload guards remain domain-owned and cannot weaken V2-004/V2-026 invariants.
