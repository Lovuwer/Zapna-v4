# V2-048 Evaluator Snapshot Runtime Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the authoritative Go evaluator runtime for active flag snapshots, deterministic rule matching, safe defaults, and fail-closed decisions.
**Architecture:** The runtime compiles active Postgres revisions into immutable in-memory snapshots and evaluates server-derived contexts without database reads on the hot path. It returns value metadata and fallback reasons that later API, SDK, metric, and audit layers consume.
**Tech Stack:** Go 1.26.4, pgx v5, Postgres 16.8, Redis-derived snapshots later, OpenTelemetry hooks later.

---

## Source Inputs

- Primary spec sections: Summary, Functional Requirements FR-001, FR-005, FR-006, FR-008, FR-009, NFR latency/availability, Domain Invariants, Implementation Notes, Failure Modes
- Prior plans: `V2-048-01-core-registry-schema.md`, `V2-048-04-rule-context-validation.md`, `V2-048-05-deterministic-bucketing-parity.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/evaluator.go`
- Create: `services/core/internal/featureflags/evaluator_test.go`
- Create: `services/core/internal/featureflags/snapshot.go`
- Create: `services/core/internal/featureflags/snapshot_test.go`
- Create: `services/core/internal/featureflags/fallback.go`
- Create: `services/core/internal/featureflags/fallback_test.go`
- Create: `services/core/internal/featureflags/store.go`
- Create: `services/core/internal/featureflags/store_integration_test.go`

## Tasks

- [ ] Define evaluator inputs and outputs including value, flag type, variant, revision number, salt version, matched rule ID, source, cache TTL, client exposure, exposure ID placeholder, and fallback reason.
- [ ] Compile active revisions and active rules ordered by lower priority first; reject equal priorities before activation through validation from earlier plans.
- [ ] Return the first matching active rule value; return the snapshot default when no rule matches.
- [ ] Return safe default and emit fallback reason for unknown key, archived flag, expired lifecycle date, inactive revision, malformed context, missing required bucketing key, unknown predicate clause, or evaluator load failure.
- [ ] Fail closed for money/auth/privacy/compliance/emergency flags when no fresh active snapshot can be loaded.
- [ ] Prevent client-safe evaluation from returning server-only flags, server-only predicates, or rule bodies.
- [ ] Add shadow-mode comparison hook for rollout plan item 3 that compares configured defaults to hardcoded behavior and emits mismatch metadata without changing behavior.
- [ ] Add store integration tests that load active revisions from Postgres and prove evaluation uses immutable snapshots after revision activation.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestEvaluator|TestSnapshot|TestFallback" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/featureflags -run TestStore -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Unit tests prove rule priority, default fallback, fail-closed high-risk behavior, and no server-only data in client-safe results.
- Integration tests prove active revision loading and immutable snapshot behavior against Postgres, or block with missing `ZAPNA_TEST_DATABASE_URL`.

## Acceptance Criteria

- [ ] Go evaluator is authoritative for backend decisions.
- [ ] Evaluation performs no database reads while matching compiled rule snapshots.
- [ ] Fallback metrics can distinguish all V2-048 fallback reasons.
- [ ] High-risk server decisions fail closed on stale or missing active revision.
