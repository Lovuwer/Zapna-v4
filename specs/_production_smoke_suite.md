# Production Smoke Suite

Generated on 2026-06-13. V2-023 consumes this as the minimum smoke-evidence checklist. This file is not execution evidence, a production-ready assertion, or a substitute for artifacts captured by the owning specs.

## Buildable Smoke Evidence Defaults

Engineers may implement smoke commands, placeholders, result schemas, artifact capture, and rollback hooks before real production URLs, staffed rosters, or launch accounts exist. Placeholder commands must fail closed in production mode until real environment inputs are supplied.

Default smoke command shape:

```bash
corepack pnpm launch:smoke -- \
  --spec <spec_id> \
  --window <window_id> \
  --env <staging|production> \
  --mode <read|mutation|permission|idempotency|rollback|dashboard> \
  --actor-role <owner_role> \
  --request-id <request_id>
```

Default smoke result artifact:

```json
{
  "schema_version": "production_smoke_result.v1",
  "spec_id": "V2-023",
  "window_id": "pilot-2026-q3-001",
  "environment": "staging",
  "mode": "read",
  "status": "passed",
  "command": "corepack pnpm launch:smoke -- --spec V2-023 --window pilot-2026-q3-001 --env staging --mode read",
  "commit_sha": "<git_sha>",
  "started_at": "2026-06-15T00:00:00Z",
  "completed_at": "2026-06-15T00:01:00Z",
  "owner_role": "role:gate_owner:V2-023",
  "artifact_url_or_path": "docs/launch/pilot/pilot-2026-q3-001/evidence/V2-023-smoke-read.json",
  "sha256": "sha256:<hex>",
  "dashboard_url": "<required-before-production-go>",
  "alert_route": "<required-before-production-go>",
  "blocking_reason_code": null
}
```

Minimum smoke modes:

- `read`: non-mutating customer/operator/admin path for the enabled pilot scope.
- `mutation`: one reversible or isolated mutation path, using an idempotency key where applicable.
- `permission`: denied unauthorized actor or cross-tenant access.
- `idempotency`: replay-safe proof for mutating/provider/worker paths.
- `rollback`: kill switch, disable flag, worker pause, or equivalent safe-disable hook.
- `dashboard`: dashboard tile and alert route proof for the smoke result.

Default production blocking rules:

- Production smoke cannot pass with placeholder URLs, placeholder credentials, missing dashboard URLs, missing alert route IDs, missing staffed support hours, or missing artifact hashes.
- Production smoke after first-tenant enablement must abort the launch window on failure and produce rollback evidence.
- Staging smoke may use placeholder tenants and role aliases, but the artifact must clearly mark the environment as non-production.
- Production flag enablement, tenant allowlist enablement, or payment/compliance/regulated feature exposure fails unless the release manifest or launch-window evidence includes matching passed smoke artifacts for the spec ID, window ID, production environment, required modes, commit SHA, dashboard URL, alert route, and artifact hash.

| Spec | Integrator Class | Minimum smoke evidence |
| --- | --- | --- |
| V2-001 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-004 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-011 | conditionally_ready_but_gated | modes `read,mutation,permission,idempotency,rollback,dashboard`: notification template/consent read, no-live-customer-send provider dry run, consent/provider denial, outbox replay, provider/flag disable, delivery and blocked-live-send alert proof |
| V2-012 | conditionally_ready_but_gated | modes `read,mutation,permission,idempotency,rollback,dashboard`: Razorpay test/sandbox order/payment read, Checkout signature/capture path, webhook signature denial, idempotency-key replay, payments kill switch, payment p95/refund alert proof |
| V2-018 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-023 | conditionally_ready_but_gated | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-026 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-027 | conditionally_ready_but_gated | modes `read,mutation,permission,idempotency,rollback,dashboard`: DPDP erasure/export dry-run status read, plan-only request mutation, stale/cross-actor proof denial, job replay, pipeline halt/rollback, P-Reg route and SLA alert proof |
| V2-029 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-030 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-040 | conditionally_ready_but_gated | modes `read,mutation,permission,idempotency,rollback,dashboard`: GST invoice/tax artifact read, sandbox or fail-closed invoice generation, missing GST/IRP permission denial, invoice event replay, e-invoice disable/rollback, tax reconciliation alert proof |
| V2-043 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-046 | deferred_or_future_scope | modes `read,mutation,permission,rollback,dashboard`: restricted-rule registry read, default-deny sale attempt, underage/cross-state denial, restricted SKU kill switch, blocked-sale dashboard and alert proof |
| V2-048 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-049 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-050 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-051 | ready_for_immediate_implementation | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-052 | conditionally_ready_but_gated | modes `read,mutation,permission,idempotency,rollback,dashboard`: retention-class read, sealed audit/legal-hold write, unauthorized retention override denial, delete-proof replay, purge/hold rollback control, retention breach alert proof |
| V2-053 | conditionally_ready_but_gated | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-054 | deferred_or_future_scope | modes `read,mutation,permission,rollback,dashboard`: DR evidence bundle read, restore drill or failover rehearsal mutation, unauthorized runbook/action denial, rollback-to-primary evidence, RTO/RPO dashboard and PagerDuty route proof |
| V2-055 | conditionally_ready_but_gated | modes `read,mutation,permission,idempotency,rollback,dashboard`: phone-change request/status read, old/new factor commit path, recycled-number and stale-proof denial, commit replay, phone-change kill switch, abuse/privacy alert proof |
| V2-056 | conditionally_ready_but_gated | modes `read,mutation,permission,idempotency,rollback,dashboard`: GST slab/rate-pin read, migration dry run or re-slab rehearsal, unapproved tax actor denial, mid-saga replay, forward-fix/rollback path, tax migration dashboard proof |
| V2-059 | ready_for_review_not_integrator_approved | read path, mutation/path change, denied permission, idempotent replay where mutating, rollback/disable, dashboard/alert proof |
| V2-061 | conditionally_ready_but_gated | modes `read,mutation,permission,idempotency,rollback,dashboard`: tenant export safe-status read, Standard export dry-run/build grant, platform content-download denial, request/build/download replay, export kill switches, privacy/storage alert proof |
