# V2-048 Experiment Rollup Job Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the nightly experiment rollup job and metric integrity formulas as disabled future-contract scaffolding.
**Architecture:** The job reads safe exposure/conversion logs, applies metric contract filters, dedupe, attribution, sampling correction, and guardrail formulas, then writes aggregate rows only. It never writes business state or stores raw PII.
**Tech Stack:** Go 1.26.4, River jobs, Postgres 16.8, HyperLogLog helper.

---

## Source Inputs

- Primary spec sections: Background Jobs `flag_experiment_rollup`, Experiment Metric Integrity, Observability dashboards, Acceptance Criteria item 11
- Prior plans: `V2-048-18-experiment-metric-contract-gates.md`, `V2-048-19-exposure-conversion-ingestion.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/jobs/flag_experiment_rollup.go`
- Create: `services/core/internal/jobs/flag_experiment_rollup_test.go`
- Create: `services/core/internal/featureflags/experiment_rollup.go`
- Create: `services/core/internal/featureflags/experiment_rollup_test.go`
- Modify: `services/core/internal/observability/metrics.go`

## Tasks

- [ ] Schedule `flag_experiment_rollup` nightly at 02:00 IST with retry and DLQ after 5 attempts.
- [ ] Apply metric contract conversion allowlist, exposure dedupe window, conversion dedupe policy, attribution window, internal/test exclusion, bot filter, opt-out policy, and revision boundary rules.
- [ ] Compute `estimated_exposure_count = round(sampled_exposure_count * 100000 / sampling_rate_basis_points)` when sampling is enabled.
- [ ] Compute `conversion_rate = conversion_count / estimated_exposure_count` for dashboard fixtures, guarding zero denominators.
- [ ] Compute `unique_context_count_estimate` from deduped context hashes after exclusions.
- [ ] Store aggregate rollups by env, flag, revision, variant, date, conversion event, and metric contract only.
- [ ] Emit `feature_experiment.rollup_completed.v1` and metrics for rollup lag, rows processed, rejected conversions, estimated exposure, and guardrail status.
- [ ] Keep job disabled in production until experiment analytics readiness gate passes.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags ./internal/jobs -run "TestExperimentRollup" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-048 --report json
```

Expected output:

- Tests prove dedupe, attribution, sampling correction, bot/internal/test exclusion, revision-boundary behavior, opt-out handling, guardrail status, and aggregate-only output.
- Observability gate reports experiment rollup metrics and dashboard fixture hooks.

## Acceptance Criteria

- [ ] Rollups store aggregate counts without raw PII.
- [ ] Sampling and conversion formulas match V2-048 exactly.
- [ ] Guardrail breaches block further traffic increases until rollback or signed exception is recorded.
