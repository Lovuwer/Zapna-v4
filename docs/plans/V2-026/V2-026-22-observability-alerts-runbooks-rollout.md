# V2-026 Observability Alerts Runbooks Rollout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add V2-026 metrics, structured logs, traces, dashboards, alerts, runbooks, rollout flags, disabled-row behavior evidence, and rollback drill evidence.
**Architecture:** OpenTelemetry is the operational telemetry surface, while `auth_security_event` remains the audit source of truth. Rollout flags are default off in production and can only disable entry points or rows; no flag may bypass step-up.
**Tech Stack:** Go 1.26.4, OpenTelemetry, Prometheus-compatible metrics, Grafana JSON dashboards, alert YAML, Node.js observability gates, V2-048 flag registry.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: Observability, Metrics, Structured Logs, Audit and Domain Events, Client Analytics, Traces, Dashboards, Alerts, Runbooks, Rollout Plan, Disabled registry row behavior, Rollback drill pass/fail criteria, Support readiness, Definition of Done
- Existing files: `services/core/internal/observability`, `infra/observability`, `infra/observability/alerts`, `scripts/repo/observability-gate.ts`, `specs/_feature_flag_registry.md`, `specs/_metric_alert_registry.md`
- Depends on: plans 04, 09, 11 through 21

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-with-tenant` where log/trace correlation touches tenant context.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/telemetry.go`
- Create: `services/core/internal/authstepup/telemetry_test.go`
- Modify: `services/core/internal/observability/metrics.go`
- Modify: `services/core/internal/observability/logging.go`
- Modify: `services/core/internal/observability/tracing.go`
- Modify: `services/core/internal/observability/observability_test.go`
- Create: `infra/observability/auth-step-up-dashboard.grafana.json`
- Create: `infra/observability/alerts/auth-step-up-alerts.yml`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Create: `ops/runbooks/auth-step-up-hardening.md`
- Create: `docs/release/production-readiness/v2-026/evidence/rollout-flags.fixture.json`
- Create: `docs/release/production-readiness/v2-026/evidence/rollback-drill.fixture.json`

## Tasks

- [ ] Emit required metrics: `auth_proof_send_total`, `auth_proof_handoff_total`, `auth_proof_provider_latency_seconds`, `auth_number_intelligence_check_total`, `auth_rate_limit_denied_total`, `auth_identity_adapter_context_total`, `auth_identity_adapter_latency_seconds`, `auth_kratos_session_evidence_total`, `auth_step_up_challenge_total`, `auth_step_up_token_consume_total`, `auth_step_up_denied_total`, `auth_device_risk_decision_total`, `auth_audit_write_failure_total`, `auth_two_person_approval_total`, `auth_support_recovery_total`, and `auth_raw_phone_access_total`.
- [ ] Restrict metric outcome values to the enum listed in V2-026.
- [ ] Restrict `risk_state` values to the `auth_phone_risk.risk_state` enum.
- [ ] Restrict `reason_code` values to the enum listed in V2-026.
- [ ] Emit structured logs with always-required fields `timestamp`, `schema_version`, `level`, `event_name`, `request_id`, `outcome`, `reason_code`, and `latency_ms`.
- [ ] Add conditional log fields only when known: `tenant_id`, `actor_id`, `session_id`, `device_binding_id`, `phone_hmac_prefix`, `ip_hash_prefix`, `action_key`, `target_hash`, `risk_state`, and `provider`.
- [ ] Add scrubber tests rejecting raw OTP, raw token, raw phone, full IP, provider secret, private key, full address, and full provider payload from logs/traces/metrics.
- [ ] Emit spans `auth.otp.send`, `auth.number_intelligence.check`, `auth.otp.dispatch.enqueue`, `auth.otp.verify`, `auth.identity_adapter.validate`, `auth.identity_adapter.context`, `auth.step_up.challenge.create`, `auth.step_up.proof.verify`, `auth.step_up.token.issue`, `auth.step_up.token.consume`, and `auth.audit.write`.
- [ ] Create dashboard panels for provider health, number-intelligence circuit state, proof send/handoff outcomes, Kratos denials, assurance downgrades, ambiguous mappings, step-up challenge funnel, denial reasons, device risk locks, provider fail-closed counts, exact rate-limit bucket spikes, Redis fallback/fail-closed state, route drift gate status, two-person approval aging, support recovery cases, raw-phone access counts, client step-up failure reasons, and audit write failures.
- [ ] Create alerts: P0 audit write failure, P0 ambiguous platform/admin identity, P0 unregistered route consume success, P0 support recovery unlock without two-person approval, P1 provider unavailable rate, P1 number-intelligence circuit open, P1 Kratos unavailable ratio, P1 target mismatch spike, P1 nonce mismatch, P1 Redis fallback/fail-closed threshold, and P2 OTP rate-limit spike.
- [ ] Write runbook sections for OTP provider outage, number-intelligence outage, Kratos outage, assurance downgrade, ambiguous mapping, registry drift, audit writer outage, phone-risk false positive, support recovery rollback, two-person approval expiry, and emergency action disable.
- [ ] Register rollout flag evidence for exact spec flags `auth_kratos_identity_adapter_v1`, `auth_proof_send_policy_v1`, `auth_number_intelligence_fail_closed_v1`, `auth_postgres_rate_limit_fallback_v1`, `auth_route_diff_gates_v1`, `auth_step_up_shadow_v1`, `auth_step_up_enforce_staff_v1`, `auth_support_recovery_case_v1`, `auth_step_up_enforce_pilot_tenant_v1`, and `auth_step_up_enforce_all_tenants_v1`.
- [ ] Add rollback drill evidence proving protected mutation returns `auth.step_up_required`, `auth.step_up_action_disabled`, or `auth.step_up_unavailable`, no downstream mutation occurs, audit and metrics are written, support dashboard shows disabled action within 5 minutes, and re-enable requires the same approval gate.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/observability ./internal/authstepup -run "TestMetrics|TestLogs|TestTrace|TestTelemetry|TestScrub" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-026 --report json
corepack pnpm repo:docs -- --spec V2-026 --report json
corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-provider-outage --actor-role role:sre_oncall --request-id req_v2_026_provider_outage_001
corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-rollback --actor-role role:sre_oncall --request-id req_v2_026_rollback_001
```

Expected output:

- Metrics/log/trace tests pass and reject forbidden fields.
- Observability gate validates dashboard and alert coverage.
- Staging smoke commands pass in staging or block with exact missing provider, dashboard, alert, runbook, or approval evidence.

## Acceptance Criteria

- [ ] Audit remains the source of truth; OTel cannot replace fail-closed audit writes.
- [ ] Metrics, logs, traces, dashboards, alerts, and runbooks named by V2-026 exist before production enablement.
- [ ] Rollout flags are default off in production and cannot bypass proof requirements.
- [ ] Rollback drills prove protected actions are disabled rather than allowed without step-up.
