# V2-048 Alerts Dashboards Runbooks CLI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add alert fixtures, dashboard fixtures, and the API-only `zapna-flags` CLI/runbooks required before V2-030 UI exists.
**Architecture:** CLI commands wrap protected admin APIs and never bypass authorization, idempotency, approval, audit, or step-up. Dashboards and alerts are declarative evidence validated by repo gates and staging drills.
**Tech Stack:** Node.js 22.16.0, TypeScript 5.8.3, Prometheus alert YAML, Grafana JSON fixtures.

---

## Source Inputs

- Primary spec sections: API-Only Admin and Support Runbooks, Observability Alerts and Dashboards, Failure Modes API-only runbook command fails, Acceptance Criteria items 12 and 13
- Existing files: `infra/observability`, `ops/runbooks`, `scripts/launch/smoke.ts`, `scripts/repo/observability-gate.ts`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for CLI mutation commands.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for CLI/runbook output fixtures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `tools/zapna-flags/src/cli.mjs`
- Create: `tools/zapna-flags/src/cli.test.mjs`
- Create: `tools/zapna-flags/package.json`
- Create: `ops/runbooks/feature-flags-kill-switches.md`
- Create: `infra/observability/alerts/feature-flags.yml`
- Create: `infra/observability/feature-flags-dashboard.grafana.json`
- Modify: `scripts/launch/smoke.ts`
- Modify: `scripts/repo/observability-gate.ts`

## Tasks

- [ ] Implement CLI commands `get`, `diff`, `approval request`, `approval decide`, `activate`, `propagation wait`, `telemetry summary`, `emergency-disable`, `evaluate`, `status`, and rollback helpers.
- [ ] Ensure CLI uses protected admin/evaluation APIs and generated clients where available; it must not connect directly to Postgres or Redis.
- [ ] Require idempotency key, expected revision, reason, ticket/incident, and step-up token on mutating commands named by the spec.
- [ ] Print equivalent curl command and request ID when an API-only command fails during incident workflows.
- [ ] Add runbook sections for release activation, emergency disable, support status lookup, and deterministic rollback order.
- [ ] Add alert fixtures for every V2-048 alert name and threshold in the spec: `FeatureFlagEvaluationErrorRateHigh`, `FeatureFlagEmergencyPropagationSlow`, `FeatureFlagAuditWriteFailure`, `FeatureFlagSdkParityMismatch`, `FeatureFlagComplianceReviewOverdue`, `FeatureFlagStaleBacklogHigh`, `FeatureExperimentRollupLag`, `FeatureExperimentRejectedEventSpike`, `FeatureFlagEventSchemaMismatch`, and `FeatureFlagSdkManifestStale`.
- [ ] Add dashboard fixture showing evaluation rate/latency, cache source mix, fallback reasons, invalidation lag, emergency history, stale findings, admin writes, parity status, manifest/salt status, runbook outcomes, event schema status, experiment estimates/conversions/rejections/guardrails, and rollup lag.
- [ ] Extend launch smoke modes for `api-only-runbook`, `emergency-disable`, and `flag-rollout`.

## Verification Commands

```powershell
node --test tools/zapna-flags/src/cli.test.mjs
corepack pnpm repo:observability -- --spec V2-048 --report json
corepack pnpm launch:smoke -- --spec V2-048 --window v2-048-staging-candidate-001 --env staging --mode api-only-runbook --actor-role role:sre_oncall --request-id req_v2_048_runbook_001
```

Expected output:

- CLI tests prove required arguments, idempotency headers, safe output, curl fallback, and no direct DB/Redis access.
- Observability gate reports alert/dashboard/runbook command evidence.
- Smoke drill passes in staging or blocks with explicit missing staging prerequisites.

## Acceptance Criteria

- [ ] API-only runbooks remain operable before V2-030 UI ships.
- [ ] Alerts and dashboards cover every V2-048 operational signal.
- [ ] Runbook command outcomes emit `feature_flag_runbook_command_total`.
