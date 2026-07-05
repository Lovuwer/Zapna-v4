# V2-004 Observability Rollout Rollback Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Produce the operational evidence, dashboards, alerts, staging smoke tests, runbook, and rollback controls required before V2-004 production enablement.
**Architecture:** Runtime telemetry is emitted from the Go service, dashboards and alert rules live under infra, smoke and release scripts become spec-aware, and rollback evidence is packaged for an independent production-readiness review.
**Tech Stack:** Go 1.26.4, Prometheus/OpenTelemetry, Grafana JSON, Alertmanager-compatible rules, Node.js 22.16.0, pnpm 10.12.1, TypeScript release tooling.

---

## Source Inputs

- Primary spec: `specs/V2-004-storefront-api-base-scaffold.md`
- Required spec sections: Non-Functional Requirements, Observability, Monitoring/Support/Admin Visibility, Testing Plan operational tests, Acceptance Criteria, Rollout Plan, Rollback and Runbook Controls
- Existing release tooling: `scripts/launch/smoke.ts`, `scripts/repo/observability-gate.ts`, `scripts/repo/release-dry-run.ts`, `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [ ] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [ ] Treat staging-only proof as incomplete unless it includes artifact paths and the exact staging environment, request ids, rule exports, dashboard exports, and smoke command output.
- [ ] Hand this slice to the independent production-readiness review in `V2-004-07-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/observability/logging.go`
- Create: `services/core/internal/observability/metrics.go`
- Create: `services/core/internal/observability/tracing.go`
- Create: `services/core/internal/observability/observability_test.go`
- Create: `infra/observability/alerts/storefront-api-base.yml`
- Create: `infra/observability/storefront-api-health-dashboard.grafana.json`
- Create: `infra/observability/storefront-api-tenant-isolation-dashboard.grafana.json`
- Create: `infra/observability/storefront-api-idempotency-dashboard.grafana.json`
- Create: `infra/observability/storefront-api-webhooks-dashboard.grafana.json`
- Create: `infra/observability/storefront-api-audit-dashboard.grafana.json`
- Create: `infra/observability/storefront-api-rate-limits-dashboard.grafana.json`
- Create: `infra/observability/storefront-api-generated-client-dashboard.grafana.json`
- Create: `ops/runbooks/storefront-api-base.md`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/launch/smoke.ts`
- Modify: `scripts/repo/release-dry-run.ts`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Create: `docs/release/production-readiness/v2-004/README.md`
- Create: `docs/release/production-readiness/v2-004/evidence/verification-commands.json`
- Create: `docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json`
- Create: `docs/release/production-readiness/v2-004/evidence/staging-smoke.fixture.json`

## Tasks

- [ ] Add structured request logs.
  - Emit `timestamp`, `level`, `service`, `environment`, `request_id`, `trace_id`, `method`, `route_pattern`, `operation_id`, `tenant_id_hash`, `actor_type`, `actor_id_hash`, `status`, `error_code`, `latency_ms`, `idempotency_scope`, `idempotency_key_hash`, `rate_limit_policy`, and `audit_event`.
  - Keep labels and log fields low-cardinality.
  - Scrub phone numbers, tokens, OTPs, payment identifiers beyond safe references, addresses, and raw provider secrets.

- [ ] Add required metrics.
  - Emit `storefront_api_http_requests_total{route,method,status_class,error_code,audience}`.
  - Emit `storefront_api_http_request_duration_seconds_bucket{route,method,audience}`.
  - Emit idempotency replay/conflict, RLS denial, authz denial, rate-limited, webhook receipt, webhook tenant-resolution, audit write failure, generated-client drift, rate-limit policy sync, and OpenAPI access metrics using the exact metric names from the spec.
  - Use hashed or capped tenant buckets when tenant grouping is needed.
  - Do not use raw tenant names, phone numbers, order ids, or object ids as metric labels.

- [ ] Add trace spans.
  - Add spans `api.ingress`, `api.schema_validate`, `api.authn`, `api.tenant_context`, `api.authz`, `api.idempotency`, `db.transaction`, `db.rls_query`, `api.audit_write`, `api.response`, `webhook.receipt`, `webhook.tenant_map`, and `worker.unit`.
  - Include `request_id` as a span attribute.
  - Propagate `traceparent` to downstream services and workers.

- [ ] Add dashboards.
  - Add API health dashboard with request rate, p95/p99 latency, status classes, and top stable error codes.
  - Add tenant isolation dashboard with RLS denials, tenant scope mismatches, and object auth denials.
  - Add idempotency dashboard with replay rate, in-progress conflicts, key reuse conflicts, and long-running in-progress rows.
  - Add webhook dashboard with receipt rate, signature failures, unresolved tenant mappings, and DLQ count.
  - Add audit dashboard with write latency/failures and high-risk event volume.
  - Add rate-limit dashboard with route policy overages and dependency health.
  - Add generated-client contract dashboard with OpenAPI drift and client generation status.

- [ ] Add alerts and fixtures.
  - Add P0 alert for high-risk `storefront_api_audit_write_failures_total > 0` over 5 minutes.
  - Add P0 alert when RLS enabled/forced checks fail for tenant-scoped tables.
  - Add P0 alert for production OpenAPI drift or generated-client compile failure on release branch.
  - Add P1 alert for 5xx rate above 1 percent for 5 minutes on any P0 route group.
  - Add P1 alert for unresolved or dead-lettered webhook rows older than 15 minutes for money/support/provider routes.
  - Add P1 alert for idempotency `in_progress` rows older than route SLA.
  - Add P2 alert for degraded rate-limit dependency on low-risk read traffic.
  - Provide fixture data that proves each alert query can fire without raw PII.

- [ ] Write the Storefront API base runbook.
  - Create `ops/runbooks/storefront-api-base.md`.
  - For every alert include owner team, paging severity, dashboard link, exact query/expression, first five triage checks, rollback/disable decision tree, preserved evidence tables, customer/support communication owner, and post-incident audit-retention note.
  - Include support search rules for request id, safe external reference, provider plus provider event id, and generated-client version.
  - State that support cannot search by raw bearer token, raw webhook body, OTP, or unmasked payment identifier.

- [ ] Make release and smoke scripts V2-004-aware.
  - Extend `repo:observability` to validate V2-004 dashboards, alert rules, runbook sections, fixture drill records, and no-PII labels.
  - Extend `launch:smoke` with V2-004 modes for health, readiness failure injection, RLS denial, safe read, idempotent mutation fixture, hidden-object denial with audit, provider-signature webhook, tenant-unresolved webhook, rate-limit 429, generated-client call, OpenAPI exposure matrix, dashboard proof, alert drill, and rollback drill.
  - Extend `repo:release-dry-run` to verify route-registration allowlist, generated-client publication hold, OpenAPI exposure policy, rate-limit policy version, webhook dispatch gate, and evidence preservation.
  - Extend production-readiness packet and gate scripts so `--spec V2-004` collects V2-004 evidence paths.

- [ ] Add rollback drill evidence.
  - Prove `api.route_registration.enabled_operation_ids` can be set to base-only or remove failed downstream operation IDs.
  - Prove `api.generated_client.publication_state` can be set to `held` and clients pin to last passing generated package.
  - Prove `api.openapi.exposure_policy` can revert public/internal listener exposure and public listener returns no schema bytes.
  - Prove `api.rate_limit_policy_version` can revert to last passing policy version or disable affected route registration.
  - Prove `api.webhook_dispatch_enabled.{provider}` can stop dispatch while signed receipt persistence continues.
  - Prove rollback does not delete or truncate `api_audit_log`, `idempotency_record`, `api_webhook_receipt`, or rate-limit policy evidence.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/observability -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm repo:observability -- --spec V2-004 --report json
corepack pnpm launch:smoke -- --spec V2-004 --window fixture-v2-004 --env staging --mode dashboard --actor-role role:sre_oncall --request-id fixture-v2-004-dashboard
corepack pnpm launch:smoke -- --spec V2-004 --window fixture-v2-004 --env staging --mode rollback --actor-role role:sre_oncall --request-id fixture-v2-004-rollback
corepack pnpm repo:release-dry-run -- --spec V2-004 --candidate fixture-v2-004 --env staging --report json
corepack pnpm production-readiness:pack -- --spec V2-004 --out docs/release/production-readiness/v2-004/reviewer-packet.md
```

Expected output:

- Go tests pass for log field scrubbing, metric labels, trace attributes, and request id propagation.
- Observability gate exits `0` only when required dashboards, alerts, runbook fields, fixture drill records, and no-PII label checks pass.
- Smoke commands emit artifact paths for dashboard proof and rollback drill proof.
- Release dry-run confirms rollback controls preserve V2-004 evidence tables and generated-client publication state.
- Production-readiness packet contains V2-004 spec, plan list, diffs, verification commands, smoke artifacts, rollback drill evidence, dashboard exports, alert exports, and runbook path.

## Acceptance Criteria

- [ ] Logs, metrics, and traces include the exact V2-004 required fields and avoid raw PII/secrets.
- [ ] `/metrics` is reachable only on the internal network/port.
- [ ] Required dashboards and alerts exist before production enablement.
- [ ] Alert runbook artifact includes owner, query, dashboard, rollback decision, preserved evidence, and staging drill proof for each required alert.
- [ ] Staging smoke proves the V2-004 rollout checks listed in the spec.
- [ ] Rollback/disable procedure is tested without deleting audit, idempotency, webhook receipt, or rate-limit evidence.

