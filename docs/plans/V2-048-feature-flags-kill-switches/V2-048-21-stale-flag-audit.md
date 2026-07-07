# V2-048 Stale Flag Audit Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement monthly stale-flag audit and stale-finding resolution/extension behavior.
**Architecture:** A River job scans active flags and rollup/evaluation evidence, opens deterministic findings, and blocks new production promotions for stale owner teams until resolution or approved extension.
**Tech Stack:** Go 1.26.4, River jobs, Postgres 16.8, V2-052 audit.

---

## Source Inputs

- Primary spec sections: Functional Requirement FR-013, Data Model `feature_flag_stale_finding`, Background Jobs `flag_stale_audit`, User Journey 5, Acceptance Criteria item 10
- Prior plans: `V2-048-02-manifest-experiment-stale-schema.md`, `V2-048-10-approval-activation-pause-archive-api.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/jobs/flag_stale_audit.go`
- Create: `services/core/internal/jobs/flag_stale_audit_test.go`
- Create: `services/core/internal/featureflags/stale_audit.go`
- Create: `services/core/internal/featureflags/stale_audit_test.go`
- Create: `services/core/internal/featureflags/stale_handlers.go`
- Create: `services/core/internal/featureflags/stale_handlers_test.go`

## Tasks

- [ ] Schedule `flag_stale_audit` monthly on the first day at 06:00 IST and retry daily until complete.
- [ ] Confirm operational job ownership for `feature_flag_cache_invalidator`, `flag_experiment_rollup`, `flag_stale_audit`, `flag_registry_lint`, `sdk_parity_vector_check`, `flag_event_schema_lint`, and `sdk_manifest_publisher`; keep `flag_experiment_rollup` disabled in production unless the analytics readiness gate passes.
- [ ] Open findings for `remove_by_expired`, `experiment_ended`, `compliance_review_overdue`, `owner_missing`, and `no_evaluation_30d`.
- [ ] Set severity P1 for compliance-critical overdue findings, P2/P3 according to spec policy for other findings.
- [ ] Make worker crash recovery idempotent so retries do not create duplicate open findings.
- [ ] Block new production flag promotions for an owner team with unresolved stale findings unless explicit extension policy permits it.
- [ ] Implement stale finding resolution/extension API requiring owner or release manager capability, reason, and max 30-day extension for non-compliance findings.
- [ ] Emit `feature_flag.stale_detected.v1` and `feature_flag.stale_resolved.v1`.
- [ ] Add stale backlog metrics by env, owner team, and severity.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags ./internal/jobs -run "TestStale" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-048 --report json
```

Expected output:

- Tests prove finding creation, duplicate suppression after crash, owner-missing escalation, compliance P1 severity, extension bounds, production promotion block, and resolution audit.
- Observability gate reports stale-open metric and stale backlog alert fixture.

## Acceptance Criteria

- [ ] Monthly stale audit records active flags past removal/review dates and ended experiments.
- [ ] Stale findings block unsafe promotion until resolved or extended.
- [ ] Compliance overdue findings page with P1 severity.
