# V2-050 Observability Telemetry Sunset Gates Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement V2-050 metrics, logs, traces, compatibility aggregate jobs, sunset gate formulas, dashboards, alerts, smoke checks, and rollback evidence.
**Architecture:** Runtime guards emit bounded metrics and scrubbed log/trace context, background jobs aggregate transient raw mobile observations into privacy-safe HLL buckets, sunset gate evaluators persist pass/fail evidence, and observability gates verify dashboards and alerts before production enablement.
**Tech Stack:** Go 1.26.4, Prometheus/OpenTelemetry, Postgres 16.8, HLL aggregates, Grafana dashboards, alert rule YAML, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Required spec sections: Background Jobs and Async Work, Audit/Event/Analytics Contracts, Security and Privacy, Failure Modes, Observability, Testing Plan observability/security tests, Acceptance Criteria, Rollout Plan items 8, 9, 10, and 12, Rollback Plan
- Existing observability files: `services/core/internal/observability`, `infra/observability`, `infra/observability/alerts`, `scripts/repo/observability-gate.ts`
- Data dependency: `docs/plans/V2-050/V2-050-01-registry-data-model.md`
- Runtime dependency: `docs/plans/V2-050/V2-050-02-route-runtime-lifecycle.md`
- Mobile dependency: `docs/plans/V2-050/V2-050-04-mobile-version-policy-and-guards.md`

## Mandatory Worker Skills

- [x] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [x] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [x] If staging dashboard exports, alert exports, or telemetry fixtures are unavailable, mark the affected verification `blocked` with the exact missing artifact path or environment.
- [x] Hand this slice to the independent production-readiness review in `V2-050-08-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/internal/observability/metrics.go`
- Modify: `services/core/internal/observability/logging.go`
- Modify: `services/core/internal/observability/tracing.go`
- Modify: `services/core/internal/observability/observability_test.go`
- Create: `services/core/internal/apiversioning/telemetry.go`
- Create: `services/core/internal/apiversioning/telemetry_test.go`
- Create: `services/core/internal/apiversioning/sunset_gate.go`
- Create: `services/core/internal/apiversioning/sunset_gate_test.go`
- Create: `services/core/internal/jobs/mobile_compatibility_aggregate.go`
- Create: `services/core/internal/jobs/api_route_registry_reconcile.go`
- Create: `services/core/internal/jobs/api_contract_snapshot_generate.go`
- Create: `services/core/internal/jobs/api_deprecation_header_audit.go`
- Create: `services/core/internal/jobs/mobile_policy_deadline_enforcer.go`
- Modify: `services/core/internal/jobs/jobs_test.go`
- Create: `infra/observability/api-versioning-dashboard.grafana.json`
- Create: `infra/observability/alerts/api-versioning-alerts.yml`
- Modify: `scripts/repo/observability-gate.ts`
- Create: `docs/release/production-readiness/v2-050/evidence/sunset-gate.fixture.json`
- Create: `docs/release/production-readiness/v2-050/evidence/observability-smoke.fixture.json`
- Create: `docs/release/production-readiness/v2-050/evidence/rollback-drill.fixture.json`

## Tasks

- [x] Add V2-050 metrics.
  - Emit `api_version_route_requests_total` with `route_pattern`, `method`, `api_major`, `route_status`, `client_surface`, and `outcome`.
  - Emit `api_version_deprecation_headers_total` with `route_pattern`, `method`, and `api_major`.
  - Emit `api_version_sunset_responses_total` with `route_pattern`, `method`, and `client_surface`.
  - Emit `api_version_unsupported_route_requests_total` with `route_pattern`, `method`, `app`, `platform`, `native_version_bucket`, and `api_client_version_bucket`.
  - Emit `api_version_sunset_gate_pass` with `route_pattern`, `method`, `app`, `platform`, and `gate_type`.
  - Emit `api_version_registry_mismatch_total` with `environment` and `mismatch_type`.
  - Emit `api_contract_breaking_change_detected_total` with `change_type`.
  - Emit `api_client_compatibility_decisions_total` with `app`, `platform`, `decision`, `api_client_major`, and `native_version_bucket`.
  - Emit `mobile_active_installs` with `app`, `platform`, `native_version_bucket`, `runtime_version_bucket`, `api_client_version_bucket`, and `channel`.
  - Emit `mobile_force_upgrade_responses_total` with `app`, `platform`, and `reason_code`.
  - Emit `api_version_blocked_client_support_requests_total` with `app`, `platform`, `decision`, and `support_code`.
  - Emit `api_version_eas_rollout_decisions_total` with `app`, `platform`, `channel`, `runtime_version`, `decision`, and `to_state`.
  - Emit `eas_update_rollout_error_rate` with `app`, `platform`, `channel`, `runtime_version`, and `rollout_id`.
  - Emit `version_policy_latency_ms` with `decision`, `app`, and `platform`.

- [x] Enforce bounded labels and scrubbed structured logs.
  - Use registered route patterns, not raw URLs.
  - Bucket native, runtime, and API-client versions before emitting labels.
  - Include log fields from the spec: request id, route pattern, API major, schema version, route status, client surface, app, platform, native version bucket, runtime version bucket, API-client version bucket, compatibility decision, policy id, and actor id only for authenticated admin writes.
  - Exclude raw device identifiers, raw install IDs, phone numbers, email addresses, access tokens, refresh tokens, provider secrets, request bodies, response bodies, account IDs, tenant names, order IDs, and raw IP addresses.

- [x] Add required trace spans.
  - Add `api.versioning.route.match`.
  - Add `api.versioning.compatibility.decision`.
  - Add `api.versioning.deprecation.headers`.
  - Add `api.versioning.route.sunset`.
  - Add `api.versioning.openapi.diff`.
  - Add `api.versioning.ts_client.generate`.
  - Add `api.versioning.eas.rollout.monitor`.
  - Ensure spans include bounded route pattern and bucket labels only.

- [x] Implement compatibility aggregate job.
  - Run `mobile_compatibility_aggregate` every 15 minutes.
  - Read only transient raw metrics stream data with max 24-hour TTL.
  - Write `api_compatibility_observation` buckets with cohort type `active_install`, `route_request`, or `sunset_gate`.
  - Store HLL sketches for restricted evaluator use.
  - Persist rounded distinct install counts only when HLL cardinality is at least 50.
  - Set `privacy_threshold_met = false` for below-threshold buckets.
  - Raise alert when no telemetry arrives for an active mobile app for 30 minutes.
  - Keep the job idempotent by `(job_name, window_start, policy_or_route_id)`.

- [x] Implement sunset gate evaluator.
  - Use complete UTC days only; never count the current partial UTC day.
  - For each affected app/platform/day, compute active-install denominator from installs with version-policy or protected-route observations in `[D - 14 days, D)`.
  - Compute compatible-install numerator where `native_version >= min_compatible_native_version OR api_client_version >= min_compatible_api_client_version`.
  - Require `compatible_install_share >= 0.95` for every affected app/platform for 14 consecutive complete UTC days.
  - Compute unsupported-client request share for the route/day as unsupported mobile route requests divided by total mobile route requests.
  - Require `unsupported_client_request_share < 0.001` for 14 consecutive complete UTC days.
  - Treat zero route traffic as zero share only when active-install telemetry exists for every affected app/platform.
  - Block when telemetry is missing, `mobile_impact_matrix` is missing, dashboard cells are suppressed without a restricted pass record, or owner approvals are missing.
  - Persist only pass/fail, rounded counts, query window, dashboard query IDs, and evidence IDs in `sunset_gate_evidence`.

- [x] Implement background jobs from the spec.
  - `api_route_registry_reconcile` compares actual routes, OpenAPI, and registry in CI, startup, and hourly production runs.
  - `api_contract_snapshot_generate` generates schema snapshots and TypeScript client during CI.
  - `api_deprecation_header_audit` samples deprecated routes hourly and verifies headers/problem bodies.
  - `mobile_policy_deadline_enforcer` emits due-soon and force-upgrade-ready signals without activating policy by itself.
  - Ensure all jobs are idempotent by `(job_name, window_start, policy_or_route_id)` and write audit events for state changes.

- [x] Add dashboards.
  - Create route lifecycle and traffic dashboard from `api_version_route_requests_total` and `api_route_version`.
  - Create deprecated route migration dashboard from deprecation headers, `api_compatibility_observation`, and sunset gate queries.
  - Create mobile active installs and decisions dashboard from `mobile_active_installs` and `api_client_compatibility_decisions_total`.
  - Create force-upgrade decision rate panel.
  - Create EAS rollout health dashboard from `eas_rollout_record`, `eas_rollout_decision`, and rollout metrics.
  - Create CI contract mismatch/breaking change history dashboard from CI run id, OpenAPI SHA, generated-client diff result, and breaking-change metrics.
  - Show exact query window, rounded counts, pass/fail, and suppressed state for sunset gates.

- [x] Add alerts.
  - P1: `api_version_registry_mismatch_total > 0` in production for 5 minutes.
  - P1: deprecated route missing deprecation headers in audit.
  - P1: unsupported mobile client request share greater than 2 percent for one hour after grace start.
  - P0: force-upgrade decision rate greater than 20 percent of active app requests outside planned policy window.
  - P1: EAS production rollout error rate exceeds release threshold for 10 minutes.
  - P1: version-policy p95 latency greater than 500 ms for 15 minutes.
  - P0: compatibility decision service unavailable for 5 minutes.

- [x] Extend observability gate and smoke checks.
  - Verify dashboards include required panels and data sources.
  - Verify alerts exist with the exact severity and thresholds from V2-050.
  - Verify unsafe labels are absent from metrics and dashboard variables.
  - Verify sunset gate fixture reproduces persisted `sunset_gate_evidence`.
  - Verify staging dashboard smoke queries return data.
  - Verify rollback drills cover deprecation rollback, route sunset rollback, mobile policy rollback, force-upgrade rollback, EAS update revert/republish, persisted EAS rollout decision rollback evidence, and generated-client rollback.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/observability ./internal/apiversioning ./internal/jobs -run "TestMetrics|TestLogScrubbing|TestTraceSpans|TestTelemetry|TestSunsetGate|TestCompatibilityAggregate|TestDeprecationHeaderAudit" -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm repo:observability -- --spec V2-050 --report json
corepack pnpm launch:smoke -- --spec V2-050 --window v2-050-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_050_dashboard_001
corepack pnpm launch:smoke -- --spec V2-050 --window v2-050-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_050_rollback_001
```

Expected output:

- Go observability tests pass for bounded metrics, scrubbed logs, required spans, compatibility aggregate privacy thresholds, sunset gate formulas, and job idempotency.
- Full Go tests pass.
- Observability gate exits `0` only when dashboards, alerts, unsafe-label checks, sunset gate fixtures, and rollback evidence pass.
- Dashboard smoke writes `docs/release/production-readiness/v2-050/evidence/staging-smoke.v2-050-staging-candidate-001.json` or blocks with exact missing staging prerequisites.
- Rollback smoke writes `docs/release/production-readiness/v2-050/evidence/rollback-drill.v2-050-staging-candidate-001.json` or blocks with exact missing staging prerequisites.

## Acceptance Criteria

- [x] All metrics, logs, and traces listed in V2-050 exist with bounded labels and no raw PII/secrets/device identifiers.
- [x] Raw compatibility telemetry is transient with max 24-hour TTL; aggregate dashboards suppress buckets below 50 distinct installs.
- [x] Route sunset cannot activate until the 180-day window, active-install share formula, unsupported-client request-share formula, HLL privacy threshold, and 14 complete UTC-day telemetry gates pass unless emergency evidence is complete.
- [x] Dashboards and alerts listed in the spec exist and pass staging smoke.
- [x] Deprecated route header audit and registry reconcile jobs produce alertable evidence.
- [x] Rollback drills cover deprecation rollback, mobile policy rollback, force-upgrade rollback, EAS update revert/republish, persisted EAS rollout decision rollback evidence, and generated-client rollback.
