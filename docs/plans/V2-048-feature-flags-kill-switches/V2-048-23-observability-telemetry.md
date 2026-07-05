# V2-048 Observability Telemetry Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement V2-048 metrics, logs, traces, bounded labels, and privacy-safe telemetry evidence.
**Architecture:** Feature flag runtime, APIs, jobs, and SDK gates emit a small bounded telemetry vocabulary. Observability gates validate metric/alert registry coverage and reject unbounded labels or raw identifiers.
**Tech Stack:** Go 1.26.4, Prometheus/OpenTelemetry, Node.js observability gate.

---

## Source Inputs

- Primary spec sections: Observability Metrics, Logs, Traces, Observability Tests, NFR latency/labels, Acceptance Criteria item 12
- Existing files: `services/core/internal/observability/metrics.go`, `services/core/internal/observability/tracing.go`, `scripts/repo/observability-gate.ts`, `infra/observability`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/observability/feature_flags.go`
- Create: `services/core/internal/observability/feature_flags_test.go`
- Modify: `services/core/internal/observability/metrics.go`
- Modify: `services/core/internal/observability/tracing.go`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Modify: `specs/_metric_alert_registry.md`

## Tasks

- [ ] Add counters/histograms/gauges from the V2-048 Metrics table with bounded labels: `feature_flag_evaluation_total`, `feature_flag_evaluation_latency_ms`, `feature_flag_default_fallback_total`, `feature_flag_cache_hit_total`, `feature_flag_cache_invalidation_lag_seconds`, `feature_flag_admin_write_total`, `feature_flag_emergency_disable_total`, `feature_flag_stale_open_total`, `feature_flag_sdk_parity_mismatch_total`, `feature_experiment_exposure_total`, `feature_experiment_estimated_exposure_total`, `feature_experiment_conversion_total`, `feature_experiment_event_rejected_total`, `feature_flag_event_schema_lint_total`, and `feature_flag_runbook_command_total`.
- [ ] Allow `flag_key` labels only for active flags registered in `feature_flag` or seed fixture.
- [ ] Add structured log fields: request ID, actor hash, lawful tenant ID, env, flag key, revision, source, result, fallback reason, config etag, latency, and safe diff digests.
- [ ] Reject raw context, raw bucketing key, raw customer ID, phone, email, address, GPS, payment, or free-form text in log fixtures.
- [ ] Add trace spans `flags.evaluate`, `flags.load_snapshot`, `flags.rule_match`, `flags.cache_get`, `flags.cache_invalidate`, `flags.admin_write`, `flags.approval_decide`, `flags.stale_audit`, and `flags.experiment_rollup`.
- [ ] Link admin write, audit, invalidation, and evaluation paths by `request_id`.
- [ ] Extend observability gate to validate metrics, bounded labels, trace span names, privacy-safe log fixtures, and dashboard/alert references for V2-048.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/observability ./internal/featureflags -run "TestFeatureFlagObservability|TestTraceSpans" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-048 --report json
node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs
```

Expected output:

- Go tests prove metrics and spans are registered and logs use safe fields.
- Observability gate reports no unbounded labels and all V2-048 telemetry entries present.

## Acceptance Criteria

- [ ] Metrics, logs, and traces match V2-048 names and privacy rules.
- [ ] Telemetry labels are bounded.
- [ ] Request IDs link admin writes, audit, invalidation, and evaluation evidence.
