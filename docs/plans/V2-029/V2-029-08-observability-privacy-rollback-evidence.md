# V2-029 Observability Privacy Rollback Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make V2-029 operable and recoverable with bounded telemetry, privacy-safe evidence, default-off upload policy, emergency pause, and documented rollback behavior.

**Architecture:** Upload handlers and workers emit only bounded outcome metrics and safe audit/log fields. Upload-domain guard policy controls creation/finalization and public variants; rollback stops new unsafe work while preserving safe metadata, audit, quarantine, and recovery paths.

**Tech Stack:** Go 1.26.4, Prometheus/OpenTelemetry, existing audit and observability packages, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec sections: Upload Guards, Thought Experiments, Verification Evidence, Definition Of Done.
- Prerequisites: Plans 02 through 07.
- Existing gate roots: `scripts/repo/observability-gate.ts`, `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/uploads/observability.go`
- Create: `services/core/internal/uploads/observability_test.go`
- Modify: `services/core/internal/uploads/handlers.go`
- Modify: `services/core/internal/jobs/upload_process.go`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Modify: `scripts/launch/smoke.ts`
- Modify: `scripts/launch/smoke.test.mjs`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`
- Create: `ops/runbooks/v2-029-upload-incident.md`
- Create: `docs/release/production-readiness/v2-029/rollback-drill.md`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing observability-gate tests for `upload_requests_total`, `upload_finalize_rejections_total`, `upload_scan_transitions_total`, `upload_processing_failures_total`, `upload_ready_checks_total`, and `upload_emergency_pause_active`.
- [ ] Require only bounded `kind`, `state`, `result`, `problem_code`, and `env` labels. Reject upload IDs, store/outlet IDs, actor IDs, filenames, checksums, variant refs, keys, URLs, and any customer data as metric labels.
- [ ] Add unit tests for log/audit/event shaping that reject raw storage details, signed transfer material, sheet rows, scanner/provider output, EXIF, and personal data.
- [ ] Emit safe counters and traces for create, finalize, scan, processing, readiness, cancellation, and quarantine outcomes with request/trace correlation handled by existing V2-004 helpers.
- [ ] Document emergency pause: block new creation and finalization, keep safe metadata/readiness recovery/audit visible, retain ready uploads for recovery, and leave already-published catalog, checkout, and orders under their owning specs.
- [ ] Document scanner outage handling: leave work non-ready, alert on bounded failure state, investigate provider/object-store configuration without exposing file contents, and resume only via idempotent worker retry.
- [ ] Document rollback: set upload-domain create/finalize/public-variant policy to safe values, preserve rows/audit/idempotency/quarantine state, validate no new consumer readiness, then restore only after fresh scanner and route evidence.
- [ ] Produce synthetic evidence fixtures for bad checksum, oversized type, unsupported type, scan pending, quarantine, wrong scope, metadata stripping, and no-storage-leak checks.
- [ ] Add `upload-scanner-outage` and `upload-rollback` V2-029 smoke modes to the existing launch CLI, with required artifact paths and bounded evidence fields; add direct smoke tests for missing staging proof and complete proof.
- [ ] Extend production-readiness packet and gate tests so `--spec V2-029` requires the upload schema/API/worker/observability evidence, both smoke modes, the rollback drill, and an independent verdict before it can pass.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs --test-name-pattern "V2-029"
corepack pnpm repo:observability -- --spec V2-029 --report json
corepack pnpm repo:security -- --spec V2-029 --report json
corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-scanner-outage --actor-role role:sre_oncall --request-id req_v2_029_scanner_outage_001
corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-rollback --actor-role role:sre_oncall --request-id req_v2_029_rollback_001
```

## Acceptance Criteria

- [ ] V2-029 telemetry is diagnosable without high-cardinality labels or private upload content.
- [ ] Emergency pause and rollback block new unsafe actions without erasing recovery evidence.
- [ ] Scanner/provider failure is fail closed and observable.
- [ ] Runbook and evidence describe exact recovery and rollback steps for the declared upload scope.
