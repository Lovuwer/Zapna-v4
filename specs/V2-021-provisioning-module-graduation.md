spec_id: V2-021
title: V2-021 Provisioning Module Graduation Contract
contract_status: blocked_pending_foundation_and_blocked_decisions
production_enablement_status: gated_default_off
source_v2_spec: specs_v2/V2-021-provisioning-module-graduation.md
repair_packet: specs_v2_readiness_review/repair_packets/numbered/V2-021.repair.json
generated_at: 2026-06-15

# V2-021 Provisioning Module Graduation Contract

## Status

This file is the canonical V2-021 implementation contract. It is not an addendum to apply somewhere else.

V2-021 is not production-ready. It remains default-off until the blocked decisions in this spec are closed, the shared foundation gates are approved, and V2-017/V2-023 approve live customer ordering. Provisioning may only create `trial_ready` and a redacted onboarding handoff; V2-021 must never write `launch_state = live`, activate customer ordering, or imply that a tenant is customer-orderable.

## Owners And Personas

| Role | Accountability |
|---|---|
| V2-021 Provisioning Platform Owner | Owns this spec, provisioning source of truth, migrations, APIs, events, flags, and implementation backlog. |
| V2-021 Release Owner | Owns rollout, safe-disable, production go/no-go evidence, and rollback execution. Must be named before production enablement. |
| Onboarding Operations Lead | Uses the support/admin console to review blocked runs, fake approvals in non-production, and merchant-facing setup status. |
| SRE On-Call Lead | Owns dashboards, alerts, paging routes, runbooks, and incident response for provisioning jobs. |
| Security/Compliance Approver | Owns privileged approval policy, step-up requirement, audit fields, redaction tests, legal hold, and retention decisions. |
| Support L2/L3 | Reads redacted run state, debug bundles, evidence references, and case workflow. Cannot mutate provisioning without explicit capability. |
| V2-006 Service | Produces the tenant seed consumed by V2-021. |
| V2-017, V2-007, V2-023 Services | Consume the redacted handoff as readiness input only. They do not consume raw provisioning internals. |
| Merchant owner | Sees setup/onboarding status only. Must not see "live", "open", or customer-ordering language from V2-021. |

Primary human persona: Onboarding Operations Lead. Secondary personas: SRE On-Call Lead, Support L2/L3, Security/Compliance Approver, and downstream launch-gate service owners.

## Problem And Outcome

V2-021 graduates a provisional tenant from an Act 0 seed into a sealed, auditable, non-live `trial_ready` provisioning state that downstream onboarding gates can inspect. The expected outcome is a tenant with verified infrastructure references, non-secret bootstrap config, redacted evidence, and an onboarding handoff record, while customer ordering remains disabled until downstream launch gates approve it.

## Scope

V2-021 owns:

- consuming exactly one active V2-006 tenant seed per tenant and seed evidence version;
- validating and recording idempotent provisioning runs and step jobs;
- creating or verifying ERP, Bridge, POS, store-edge, membership, secret-reference, and app-config prerequisites where required by the tenant launch profile;
- sealing redacted evidence before `trial_ready`;
- publishing and revoking a V2-017-readable onboarding handoff;
- preserving safe-disable, rollback, retry, DLQ, reconcile, and recovery behavior;
- producing APIs, events, metrics, traces, audit logs, support views, and test fixtures for this contract.

V2-021 does not own:

- live launch approval, customer ordering activation, payment activation, training completion, production inventory readiness, or rollback-to-not-live after launch;
- destructive production deprovisioning or offboarding;
- raw identity, OTP, session, step-up, or device-binding logic;
- canonical provider credential policy, KMS ownership, legal retention schedule, or cross-spec foundation approvals.

## Source Of Truth And State Ownership

### Authoritative Stores

| State | Source of truth | Owner | Allowed writer | Reader/consumer | Notes |
|---|---|---|---|---|---|
| Provisioning run status | `tenant_provisioning_run.provisioning_status` | V2-021 Provisioning Platform Owner | V2-021 provisioning service only | Support, SRE, V2-017, V2-007, V2-023 | Canonical for `act0_ready` through `trial_ready_revoked`. |
| Provisioning step status | `tenant_provisioning_step.status` | V2-021 Provisioning Platform Owner | V2-021 job workers only | Support, SRE, evidence sealer | One row per side-effect step before attempting the side effect. |
| Handoff status | `tenant_onboarding_handoff.handoff_status` | V2-021 Provisioning Platform Owner | V2-021 handoff publisher/revoker only | V2-017, V2-007, V2-023 | Read model. Not a launch state. |
| Launch state | `tenant_launch_profile.launch_state` | V2-017/V2-023 launch owners | V2-017/V2-023 only | V2-021 read-only guard | V2-021 must fail closed if this cannot be read. |
| Evidence bundle | `tenant_provisioning_evidence_bundle.bundle_id` and immutable manifest object | V2-021 Provisioning Platform Owner | V2-021 evidence sealer only | Support, V2-017, V2-007, V2-023 | References only; no secrets or raw PII. |
| Bootstrap config | `tenant_bootstrap_config.config_version` | V2-021 Provisioning Platform Owner | V2-021 config writer only | Authenticated onboarding/setup flows | Non-secret fields only. |
| Admin action request | `provisioning_admin_action_request` | Security/Compliance Approver | Admin action API only | Audit, Support, SRE | Required for fake approvals, replay, recovery, safe-disable exceptions, and demotion. |

Writer precedence is strict: V2-021 wins only for provisioning and handoff state; V2-017/V2-023 win for launch state. If V2-021 observes a `launch_state` that is missing, stale, unreadable, or inconsistent with `trial_ready`, it must stop side effects, emit `tenant.provisioning.recovery_required.v1`, create a support case, and return `PROVISIONING_LAUNCH_STATE_CONFLICT`.

### Provisioning Run States

`tenant_provisioning_run.provisioning_status` must be one of:

- `act0_ready`
- `provisioning_requested`
- `seed_validating`
- `secret_refs_creating`
- `bridge_registering`
- `store_edge_claim_bootstrapping`
- `app_config_writing`
- `membership_bootstrapping`
- `reconciling`
- `evidence_sealing`
- `trial_ready`
- `provisioning_failed_retryable`
- `provisioning_failed_terminal`
- `trial_ready_revoked`
- `suspended`
- `deprovision_pending`

`handoff_ready` is represented by `tenant_onboarding_handoff.handoff_status = active` and not by a launch state. A handoff can be `active`, `revoked`, or `expired`.

Native ERPNext/Frappe site creation, app installation, auto-update verification,
and POSNext cashier/POS bootstrap states are reserved future scope. They are not
valid current V2-021 launch-profile states and cannot block `trial_ready` unless
a future accepted numbered spec/ADR reopens them.

### Allowed Transitions

| From | To | Trigger | Required guard | Producer event |
|---|---|---|---|---|
| none | `act0_ready` | Seed accepted from V2-006 or approved non-production fake | Seed scope unique; launch state not live; fake governance passes | `tenant.provisioning.seed_validated.v1` |
| `act0_ready` | `provisioning_requested` | Run requested | No active run for tenant; V2-004 `Idempotency-Key` accepted into shared `idempotency_record` | `tenant.provisioning.run_requested.v1` |
| `provisioning_requested` | running step states in order | Worker claims next step | Lease and fencing token valid; prior step `succeeded` or `skipped_not_required` | `tenant.provisioning.step_started.v1` |
| any running step | `provisioning_failed_retryable` | Retryable dependency, timeout, or reconcile gap | Retry budget not exhausted; redacted error recorded | `tenant.provisioning.step_failed.v1` |
| `provisioning_failed_retryable` | `reconciling` | Retry or DLQ replay approved | `provisioning.run.dlq_replay`; reconcile first | `tenant.provisioning.step_started.v1` |
| any running step or `provisioning_failed_retryable` | `provisioning_failed_terminal` | Unsafe unknown state, ownership mismatch, audit failure, redaction failure, or retry budget exhausted | DLQ row and support case created | `tenant.provisioning.dead_lettered.v1` |
| `provisioning_failed_terminal` | `reconciling` | Terminal recovery approved | Two-person approval, step-up, input hash match, case reason | `tenant.provisioning.recovery_required.v1` |
| `reconciling` | `evidence_sealing` | All required dependencies verified | Latest reconcile has no blocking mismatch | `tenant.provisioning.step_succeeded.v1` |
| `evidence_sealing` | `trial_ready` | Evidence sealed | Redaction, audit, bootstrap config, membership, and launch-not-live checks pass | `tenant.provisioning.trial_ready.v1` |
| `trial_ready` | `trial_ready` plus handoff `active` | Handoff published | Handoff record contains current evidence ref and launch state is not live | `tenant.provisioning.handoff_ready.v1` |
| `trial_ready` | `trial_ready_revoked` | Evidence invalidation, dependency mismatch, redaction failure, audit invalidation, or security hold | Admin action request approved unless automatic security fail-closed applies | `tenant.provisioning.trial_ready_revoked.v1` |
| handoff `active` | handoff `revoked` | Trial ready revoked, downstream rejection, dependency withdrawal, stale handoff, or support/security action | Downstream consumers notified by event and API returns revoked status | `tenant.provisioning.handoff_revoked.v1` |
| any non-terminal state | `suspended` | Security hold, abuse rule, safe-disable, or release owner action | Audit write succeeds; support case reason recorded | `tenant.lifecycle.suspended.v1` |
| `suspended` | previous safe state or `reconciling` | Resume approved | Reason closed; fresh reconcile before side effects | `tenant.provisioning.step_started.v1` |
| any state | `deprovision_pending` | Dry-run deprovision requested | Preservation-only; no destructive provider calls | `platform.admin_action.requested.v1` |

Forbidden transitions:

- V2-021 to `launch_state = live`.
- V2-021 to customer ordering enabled.
- `trial_ready_revoked` directly to `trial_ready` without reconcile and evidence reseal.
- Handoff `revoked` directly to `active` without a new handoff version.
- Any destructive production deprovision.

### Conflict Handling

- If duplicate active run creation races occur, the database uniqueness constraint wins and the loser receives `409 PROVISIONING_RUN_ACTIVE`.
- If the same seed scope has the same seed hash, the existing run or terminal result is returned with `200` or `202`.
- If the same seed scope has a different seed hash, V2-021 returns `409 PROVISIONING_SEED_HASH_MISMATCH` and performs no side effect.
- If `tenant_launch_profile.launch_state` is `live`, missing, stale beyond the launch-state freshness budget, or owned by an unknown writer, V2-021 returns `409 PROVISIONING_LAUNCH_STATE_CONFLICT`.

## Data Model And Migrations

The minimum migration set is mandatory before implementation.

### MIG-021-001 `tenant_provisioning_run`

Required columns:

- `run_id` UUID primary key
- `tenant_id` canonical tenant ID
- `seed_scope` string, derived from `(tenant_id, act0_evidence_id, act0_evidence_version)`
- `seed_hash` keyed hash of the canonical seed payload
- `provisioning_status` enum from this spec
- `launch_state_snapshot` enum/string read from `tenant_launch_profile`
- `tenant_launch_profile_version` string or integer
- `adapter_mode` enum: `fake`, `test`, `real`
- `tenant_launch_profile_id`
- `requested_by_actor_id`
- `idempotency_record_scope`
- `idempotency_record_ref_hash`
- `active_run` boolean
- `current_step_key`
- `evidence_bundle_id`
- `handoff_id`
- `version` monotonic integer for optimistic concurrency
- `suspended_reason_code`
- `terminal_reason_code`
- `created_at`, `updated_at`, `terminal_at`

Required constraints:

- Unique active run per tenant while `active_run = true`.
- Unique `(tenant_id, act0_evidence_id, act0_evidence_version)`.
- Unique `(tenant_id, seed_scope, seed_hash)`.
- Check that `adapter_mode = fake` is not accepted in production.
- Check that `launch_state_snapshot != live` at `trial_ready` transition.

### MIG-021-002 `tenant_provisioning_step`

Required columns:

- `tenant_id`
- `run_id`
- `step_key`
- `status`: `pending`, `leased`, `started`, `succeeded`, `skipped_not_required`, `retry_scheduled`, `failed_retryable`, `dead_lettered`, `failed_terminal`
- `attempt_no`
- `worker_idempotency_scope`
- `intent_hash`
- `step_payload_hash`
- `external_ref_hash`
- `dependency_ref`
- `lease_owner`
- `lease_expires_at`
- `fencing_token`
- `next_retry_at`
- `step_deadline_at`
- `last_error_code`
- `dlq_reason`
- `redaction_scan_id`
- `audit_id`
- `created_at`, `updated_at`

Required constraints:

- Unique `(run_id, step_key)`.
- Unique `(worker_idempotency_scope, intent_hash)` for side-effecting worker steps. This is non-HTTP worker deduplication only; HTTP replay authority remains the shared V2-004 `idempotency_record`.
- Fencing token must increase for each lease claim.
- Secret values, raw command output, raw phone, PAN, GSTIN, document IDs, and stack traces are forbidden.

Required step keys:

1. `seed_validate`
2. `secret_refs_create`
3. `bridge_register`
4. `store_edge_claim_bootstrap`
5. `app_config_write`
6. `membership_bootstrap`
7. `tenant_reconcile`
8. `evidence_bundle_seal`
9. `onboarding_handoff_publish`

Reserved future native ERP/POS steps such as `erp_site_create`,
`erp_apps_install`, `erp_auto_update_disable_verify`, and `pos_bootstrap` must
not be added to the current required step list or treated as current launch
blockers.

`store_edge_claim_bootstrap` is always represented as a step row. Its status is `skipped_not_required` when `hardware_required = false` and the tenant launch profile says store-edge is not required. This resolves the conditional store-edge contradiction.

### MIG-021-003 `tenant_bootstrap_config`

Required columns: `tenant_id`, `config_version`, `api_base_url`, `websocket_base_url`, `tenant_slug`, `environment`, `feature_flag_context_key`, `support_channel_ref`, `minimum_app_versions`, `bridge_config_ref`, `store_edge_claim_ref`, `store_edge_not_required`, `created_by_run_id`, `created_at`.

Forbidden fields: ERP admin password, connector secret, mobile signing secret, store-edge client secret, KMS key material, provider token, raw phone, PAN, GSTIN, document identifiers, raw command output, and stack traces.

### MIG-021-004 `tenant_provisioning_evidence_bundle`

Required columns: `bundle_id`, `tenant_id`, `run_id`, `manifest_hash`, `manifest_storage_ref`, `redaction_scan_id`, `audit_ids`, `event_ids`, `sealed_by_actor_id`, `sealed_at`, `retention_class`, `legal_hold_status`, `version`.

The manifest is immutable after seal. A reseal requires a new `bundle_id` and invalidates active handoffs pointing at the old bundle.

### MIG-021-005 `tenant_onboarding_handoff`

Required columns: `handoff_id`, `tenant_id`, `run_id`, `handoff_status`, `handoff_version`, `provisioning_status`, `provisioning_evidence_bundle_ref`, `bootstrap_config_version`, `owner_membership_ref`, `bridge_config_ref`, `store_edge_claim_ref`, `store_edge_not_required`, `reconciliation_snapshot_ref`, `created_at`, `revoked_at`, `revocation_reason_code`, `consumer_ack_state`.

Required constraints:

- At most one active handoff per tenant.
- Active handoff requires `provisioning_status = trial_ready`.
- Active handoff requires launch state not live.
- Revoked handoff remains readable by support and downstream services.

### MIG-021-006 `provisioning_admin_action_request`

Required columns: `action_request_id`, `tenant_id`, `run_id`, `action_type`, `requested_by_actor_id`, `requested_at`, `reason_code`, `case_id`, `required_capability`, `step_up_token_ref`, `approver_actor_id`, `approved_at`, `approval_status`, `approval_expires_at`, `input_hash`, `execution_status`, `executed_at`, `audit_id`.

Separation of duties is mandatory: requester and approver must be distinct for terminal recovery, trial-ready revocation override, fake adapter approval, and safe-disable exception.

### MIG-021-007 `provisioning_dependency_gate`

Required columns: `gate_id`, `tenant_id`, `run_id`, `dependency_name`, `dependency_owner`, `adapter_contract_version`, `adapter_mode`, `readiness_status`, `evidence_ref`, `last_verified_at`, `failure_code`, `blocks_trial_ready`.

## Minimal Tenant Seed Contract

V2-006 owns the seed. V2-021 may consume a real seed from V2-006 or an approved local/CI/staging fake with identical shape.

Required seed fields:

| Field | Contract |
|---|---|
| `tenant_id` | Provisional tenant ID created by V2-006. |
| `tenant_slug` | Canonical slug, unique and valid for Zapna tenant routing. Native ERP site derivation is future-only. |
| `act0_preflight_session_id` | V2-006 preflight session that created the tenant. |
| `act0_evidence_id` | Immutable Act 0 evidence reference. |
| `act0_evidence_version` | Version used for idempotency and handoff verification. |
| `owner_actor_id` or `owner_identity_ref` | Owner identity reference; no raw phone or OTP data. |
| `owner_identity_hash` | Keyed phone or identity hash suitable for dedupe and audit. |
| `legal_entity_type` | Supported pilot values: `proprietorship`, `partnership`, `company`, `llp`. |
| `pilot_topology` | Default `single_tenant_single_outlet`. |
| `hardware_required` | Boolean from Act 0/store profile. If true, store-edge bootstrap remains required before launch evidence can pass. |
| `payment_bootstrap_ref` | Optional non-secret reference only; payment activation is not owned by V2-021. |
| `future_native_erp_scope_status` | Must be `future_only_not_required` for the current launch profile. Native ERP/POS provisioning evidence is not a `trial_ready` blocker. |
| `tenant_provisioning_log_ref` | Must point to `step = insert_tenant_row` and `status = done`. |

`trust` and `society` are unsupported for the pilot and must return `422 PROVISIONING_UNSUPPORTED_LEGAL_ENTITY` with no side effects.

Seed idempotency:

- Scope: `(tenant_id, act0_evidence_id, act0_evidence_version)`.
- Same seed hash returns the existing provisioning run or terminal result.
- Different seed hash for the same scope returns `409 PROVISIONING_SEED_HASH_MISMATCH`.
- Missing `insert_tenant_row` evidence returns `422 PROVISIONING_SEED_INCOMPLETE`.

Fake seed governance:

- `provisioning.contract_fakes.enabled` must be disabled in production.
- Fake seeds and fake adapters are allowed only in local, CI, and staging.
- Every fake approval must create `provisioning_admin_action_request(action_type = fake_adapter_approval)`.
- Fake seed payloads must have the same schema, idempotency, redaction, audit, event, metric, evidence, and test behavior as real seeds.
- Production requests with `adapter_mode = fake` return `403 PROVISIONING_FAKE_ADAPTER_FORBIDDEN`.

## Dependency Gate Matrix

All dependencies must be represented in `provisioning_dependency_gate` before a run can reach `trial_ready`.

| Dependency | Owner | Adapter contract | Mode | Required evidence | Failure behavior |
|---|---|---|---|---|---|
| V2-006 tenant seed | V2-006 owner | `tenant_seed.v1` | real or approved fake | Seed hash, Act 0 evidence ref, insert tenant row ref | `PROVISIONING_SEED_INCOMPLETE` or `PROVISIONING_SEED_HASH_MISMATCH`; no side effects. |
| V2-004 API base/versioning | V2-004 owner | `internal_api.v1` | real | API base URL and version compatibility evidence | Block run request with `PROVISIONING_DEPENDENCY_UNAVAILABLE`. |
| V2-026 auth/step-up | V2-026 owner | `step_up_token.v1` | real | Target-bound single-use step-up token for privileged actions | Fail closed with `PROVISIONING_STEP_UP_REQUIRED` or `PROVISIONING_STEP_UP_INVALID`. |
| V2-048 feature flags | V2-048 owner | `flag_registry.v1` | real | Registered flag refs and defaults | Block production enablement. |
| V2-050 events/outbox | V2-050 owner | `event_envelope.v1` | real | Outbox schema and consumer compatibility | Do not emit production events; block `trial_ready` if required event write fails. |
| V2-051 audit/retention | V2-051 owner | `audit_log.v1` | real | Audit sink, retention class, legal hold behavior | Privileged side effects fail closed if audit write fails. |
| V2-052 platform foundation | V2-052 owner | `platform_config.v1` | real | Config, environment, and operational baseline evidence | Block production enablement. |
| V2-001 release/migration | V2-001 release owner | `release_gate.v1` | real | Migration, rollback, smoke, and release artifact evidence | Block rollout phase promotion. |
| Future native ERP site | Future accepted spec/ADR owner | `provisioning_erp_adapter.v1` | reserved | Reserved placeholder only; no site/app/auto-update evidence is required for current V2-021. | Must not block `trial_ready` until a future accepted spec/ADR reopens native ERP provisioning. |
| Bridge connector | V2-021 adapter owner | `provisioning_bridge_adapter.v1` | fake, test, real | Bridge config ref hash and ownership proof | Retry or block `trial_ready`. |
| Future native POS bootstrap | Future accepted spec/ADR owner | `provisioning_pos_adapter.v1` | reserved | Reserved placeholder only; POSNext cashier/POS bootstrap evidence is not required for current V2-021. | Must not block `trial_ready` until a future accepted spec/ADR reopens native POS bootstrap. |
| Store-edge claim | V2-021 adapter owner | `provisioning_store_edge_adapter.v1` | fake, test, real | Claim ref hash when required; `skipped_not_required` when not required | Block `trial_ready` only when required. |
| Secret manager/KMS | Security/Platform owner | `secret_ref_adapter.v1` | test or real | Secret reference IDs and versions; no values | Block `trial_ready` and production enablement on missing owner or rotation evidence. |
| V2-017/V2-023 launch gates | V2-017/V2-023 owners | `onboarding_handoff.v1` | real | Handoff consumer compatibility and go/no-go contract | Handoff remains readiness input only; customer ordering still disabled. |

Real provider API versions, credential owners, and rotation readiness remain blocked decisions until BD-021-002 is closed.

## Idempotent Provisioning Jobs

Every external side-effect step must have a `tenant_provisioning_step` row before the side effect is attempted.

Job invariants:

- DB intent commits before external side effect.
- Reconcile runs before retry when external state may already exist.
- Same intent hash and external ref are a no-op success.
- Same worker idempotency scope with a different step payload hash is a stable conflict. This rule applies to background provisioning jobs and does not replay HTTP responses.
- Worker locks use lease renewal plus fencing tokens.
- Audit write failure blocks privileged side effects.
- Secret values never appear in step rows, job payloads, logs, metrics, traces, events, evidence, DLQ rows, or support bundles.
- A crash after any committed intent must resume from the persisted step row and must not duplicate ERP sites, secret refs, Bridge tenants, POS bootstraps, store-edge claims, memberships, app configs, or evidence bundles.

## Retry And Dead-Letter Contract

Retry policy:

- Initial retries use bounded backoff: 1 minute, 5 minutes, 15 minutes, 30 minutes, then every 30 minutes until the step deadline.
- A step deadline is per step and must be recorded in the run config. ERP app installation must tolerate at least 30 minutes without duplicate site creation.
- Retryable errors keep `provisioning_failed_retryable` or step-level `retry_scheduled`.
- Unsafe unknown state moves the run to `provisioning_failed_terminal`.

Dead-letter policy:

- A step moves to DLQ when retry budget expires, reconciliation cannot prove ownership, a dependency returns stable unsupported behavior, redaction/audit checks fail, or launch-state proof is unavailable.
- DLQ rows store only redacted error codes, dependency refs, intent hash, output hash, run ID, tenant ID hash, and recovery summary.
- DLQ replay requires `provisioning.run.dlq_replay`.
- Terminal recovery requires `provisioning.run.recover_terminal`, fresh V2-026 target-bound step-up, two-person approval, input-hash match, and a case/reason.
- DLQ replay and terminal recovery must start with `tenant_reconcile` before any new external side effect.

## Roles, Permissions, And Admin Actions

### Capability Registry

| Capability | Purpose | Actor types | Step-up | Approval |
|---|---|---|---|---|
| `provisioning.run.create` | Request a provisioning run from an accepted seed | V2-006 service, Onboarding Ops | No for service-to-service; yes for manual admin | None unless manual. |
| `provisioning.run.read` | Read redacted run and step state | Support L2/L3, SRE, Onboarding Ops | No | Tenant/case scope required. |
| `provisioning.run.dlq_replay` | Replay a dead-lettered retryable step after reconcile | SRE, Onboarding Ops | Yes | One approver for retryable DLQ. |
| `provisioning.run.recover_terminal` | Recover terminal unsafe state | SRE, Security/Compliance | Yes | Two-person approval, requester != approver. |
| `provisioning.run.suspend` | Pause side effects for a tenant/run | SRE, Security/Compliance, Release Owner | Yes | One approver unless automated abuse/security rule. |
| `provisioning.run.resume` | Resume after suspension | SRE, Security/Compliance | Yes | One approver plus reconcile. |
| `provisioning.trial_ready.revoke` | Revoke `trial_ready` and active handoff | Security/Compliance, Release Owner | Yes | Two-person approval unless automatic fail-closed redaction/audit failure. |
| `provisioning.evidence.read` | Read redacted provisioning evidence by tenant/case scope | Support L2/L3, SRE, V2-017/V2-023 service | No | Case scope for humans. |
| `provisioning.evidence.seal` | Seal a provisioning evidence bundle | V2-021 service | Service auth | Audit write required. |
| `tenant.bootstrap_config.read` | Read non-secret bootstrap config | Authenticated setup/onboarding flows | No | Tenant scope required. |
| `tenant.onboarding_handoff.read` | Read redacted handoff record | V2-017, V2-007, V2-023, Support | No | Tenant scope required. |
| `provisioning.fake_adapter.approve` | Approve fake adapter or seed in non-production | Release Owner, Security/Compliance | Yes | Two-person approval. |
| `provisioning.safe_disable.execute` | Disable new provisioning runs | Release Owner, SRE | Yes | Release owner approval. |

Denial behavior: missing capability, missing tenant/case scope, expired step-up, same requester/approver, or failed audit write returns a stable `403` error and performs no side effect.

### Admin Action Event Flow

1. `platform.admin_action.requested.v1` is emitted when an action request is created.
2. `platform.admin_action.approved.v1` is emitted when all approvals are present.
3. `platform.admin_action.executed.v1` is emitted after execution succeeds or fails with a redacted status.

Every admin action must write an audit record containing `actor_id`, `tenant_id_hash`, `run_id`, `action_type`, `capability`, `case_id`, `reason_code`, `input_hash`, `approval_status`, `step_up_token_ref`, `result_code`, and `correlation_id`.

## API Contracts

All APIs are internal, versioned, authenticated, tenant-scoped, and audited. Payloads must be JSON. Clients must send `Idempotency-Key` for state-changing requests. Privileged requests must include a V2-026 target-bound single-use step-up token.

### Common Error Payload

```json
{
  "error": {
    "code": "PROVISIONING_SEED_INCOMPLETE",
    "message": "Stable operator-safe summary.",
    "retryable": false,
    "correlation_id": "corr_...",
    "run_id": "run_...",
    "tenant_id_hash": "hash_...",
    "details": {
      "field": "tenant_provisioning_log_ref"
    }
  }
}
```

Error payloads must never include secret values, raw phone, OTP data, PAN, GSTIN, document IDs, provider tokens, raw command output, or stack traces.

### Stable Error Catalog

| HTTP | Code | Retryable | Meaning |
|---|---|---|---|
| 400 | `PROVISIONING_INVALID_REQUEST` | false | Request shape, `Idempotency-Key` header, or enum value is invalid. |
| 401 | `PROVISIONING_AUTH_REQUIRED` | false | Auth is missing or invalid. |
| 403 | `PROVISIONING_PERMISSION_DENIED` | false | Actor lacks required capability or tenant/case scope. |
| 403 | `PROVISIONING_STEP_UP_REQUIRED` | false | Privileged action lacks target-bound step-up. |
| 403 | `PROVISIONING_STEP_UP_INVALID` | false | Step-up token is expired, reused, or not target-bound. |
| 403 | `PROVISIONING_FAKE_ADAPTER_FORBIDDEN` | false | Fake seed/adapter requested in production or without approval. |
| 409 | `PROVISIONING_RUN_ACTIVE` | true | An active run already exists for the tenant. |
| 409 | `PROVISIONING_SEED_HASH_MISMATCH` | false | Seed scope exists with different seed hash. |
| 409 | `PROVISIONING_LAUNCH_STATE_CONFLICT` | false | Launch state is live, unreadable, stale, or owned by unknown writer. |
| 409 | `PROVISIONING_EXTERNAL_OWNERSHIP_MISMATCH` | false | External object exists but ownership proof does not match. |
| 422 | `PROVISIONING_SEED_INCOMPLETE` | false | Required seed evidence or fields are missing. |
| 422 | `PROVISIONING_UNSUPPORTED_LEGAL_ENTITY` | false | `trust` or `society` seed was submitted. |
| 423 | `PROVISIONING_RUN_SUSPENDED` | true | Run is suspended. |
| 429 | `PROVISIONING_RATE_LIMITED` | true | Actor, tenant, or operation rate limit exceeded. |
| 500 | `PROVISIONING_AUDIT_WRITE_FAILED` | true | Required audit write failed; side effect blocked. |
| 500 | `PROVISIONING_REDACTION_FAILED` | false | Redaction scan failed; trial ready blocked or revoked. |
| 502 | `PROVISIONING_DEPENDENCY_UNAVAILABLE` | true | Required dependency unavailable or incompatible. |
| 503 | `PROVISIONING_SAFE_DISABLED` | true | Module is disabled for new runs. |
| 504 | `PROVISIONING_STEP_RETRY_EXHAUSTED` | false | Retry budget expired and DLQ was written. |
| 500 | `PROVISIONING_UNSAFE_UNKNOWN_STATE` | false | Reconcile cannot prove safe ownership or next action. |

### Endpoint Matrix

| Method/path | Producer/owner | Consumer | Authz | Request schema | Success response | Errors/events |
|---|---|---|---|---|---|---|
| `POST /v1/internal/provisioning/runs` | V2-021 API | V2-006 service, Onboarding Ops | `provisioning.run.create` | `{ "tenant_seed": TenantSeedV1, "adapter_mode": "fake|test|real", "requested_by_actor_id": "...", "source": "v2_006|admin", "dry_run": false }` | `202 { "run_id", "tenant_id", "provisioning_status", "next_poll_after" }` | Seed errors, run active, fake forbidden; emits seed/run events. |
| `GET /v1/internal/provisioning/runs/{run_id}` | V2-021 API | Support, SRE, Onboarding Ops | `provisioning.run.read` | path `run_id`; optional `include_steps=true` | `200 ProvisioningRunViewV1` | Permission denied; redacted only. |
| `POST /v1/internal/provisioning/runs/{run_id}/dlq-replay` | V2-021 API | SRE, Onboarding Ops | `provisioning.run.dlq_replay` | `{ "case_id", "reason_code", "input_hash", "step_up_token_ref" }` | `202 { "run_id", "provisioning_status": "reconciling" }` | Admin action events; reconcile first. |
| `POST /v1/internal/provisioning/runs/{run_id}/recover-terminal` | V2-021 API | SRE, Security/Compliance | `provisioning.run.recover_terminal` | `{ "action_request_id", "case_id", "reason_code", "input_hash", "step_up_token_ref" }` | `202 { "run_id", "provisioning_status": "reconciling" }` | Requires approved admin request. |
| `POST /v1/internal/provisioning/runs/{run_id}/suspend` | V2-021 API | SRE, Security/Compliance, Release Owner | `provisioning.run.suspend` | `{ "case_id", "reason_code", "step_up_token_ref" }` | `200 { "run_id", "provisioning_status": "suspended" }` | Emits lifecycle suspended. |
| `POST /v1/internal/provisioning/runs/{run_id}/resume` | V2-021 API | SRE, Security/Compliance | `provisioning.run.resume` | `{ "case_id", "reason_code", "step_up_token_ref" }` | `202 { "run_id", "provisioning_status": "reconciling" }` | Reconcile before side effects. |
| `POST /v1/internal/provisioning/runs/{run_id}/revoke-trial-ready` | V2-021 API | Security/Compliance, Release Owner | `provisioning.trial_ready.revoke` | `{ "action_request_id", "case_id", "reason_code", "revocation_code", "step_up_token_ref" }` | `200 { "run_id", "provisioning_status": "trial_ready_revoked", "handoff_status": "revoked" }` | Emits revoked events and notifies consumers. |
| `GET /v1/internal/tenants/{tenant_id}/onboarding-handoff` | V2-021 API | V2-017, V2-007, V2-023, Support | `tenant.onboarding_handoff.read` | path `tenant_id`; optional `handoff_version` | `200 HandoffViewV1` or `409 revoked` | Never returns raw internals or secrets. |
| `POST /v1/internal/provisioning/module/safe-disable` | V2-021 API | Release Owner, SRE | `provisioning.safe_disable.execute` | `{ "scope": "global|tenant", "tenant_id": "...", "reason_code", "case_id", "step_up_token_ref" }` | `200 { "disabled": true, "scope", "effective_at" }` | Blocks new runs; in-flight pause rules apply. |

### View Schemas

`ProvisioningRunViewV1`:

```json
{
  "run_id": "run_...",
  "tenant_id": "tenant_...",
  "tenant_id_hash": "hash_...",
  "provisioning_status": "trial_ready",
  "adapter_mode": "real",
  "current_step_key": "onboarding_handoff_publish",
  "launch_state_snapshot": "not_live",
  "evidence_bundle_ref": "evidence_...",
  "handoff_id": "handoff_...",
  "last_error_code": null,
  "support_case_id": null,
  "updated_at": "2026-06-15T00:00:00Z"
}
```

`HandoffViewV1`:

```json
{
  "tenant_id": "tenant_...",
  "handoff_id": "handoff_...",
  "handoff_version": 1,
  "handoff_status": "active",
  "provisioning_status": "trial_ready",
  "provisioning_evidence_bundle_ref": "evidence_...",
  "bootstrap_config_version": "config_...",
  "owner_membership_ref": "membership_...",
  "bridge_config_ref": "bridge_...",
  "store_edge_claim_ref": null,
  "store_edge_not_required": true,
  "reconciliation_snapshot_ref": "reconcile_...",
  "customer_ordering_enabled": false
}
```

## Event Contracts

V2-021 produces events through the platform outbox. V2-017, V2-007, V2-023, Support, SRE dashboards, and analytics consume only privacy-safe payloads. Event writes required for `trial_ready`, handoff activation, revocation, DLQ, and admin actions must be atomic with the state change or block the transition.

### Common Event Envelope

```json
{
  "event_id": "evt_...",
  "event_name": "tenant.provisioning.trial_ready.v1",
  "version": 1,
  "producer": "V2-021",
  "aggregate_type": "tenant_provisioning_run",
  "aggregate_id": "run_...",
  "tenant_id_hash": "hash_...",
  "sequence_no": 17,
  "occurred_at": "2026-06-15T00:00:00Z",
  "idempotency_key_hash": "sha256:redacted",
  "correlation_id": "corr_...",
  "privacy_classification": "internal_redacted",
  "payload": {},
  "audit_id": "audit_..."
}
```

Deduplication key: `(event_name, aggregate_id, sequence_no)`. Consumers must ignore duplicate event IDs and must handle events in sequence order per run.

### Event Payload Registry

| Event | Producer | Consumers | Payload fields | Privacy/error behavior |
|---|---|---|---|---|
| `tenant.provisioning.seed_validated.v1` | V2-021 | SRE, analytics | `run_id`, `seed_scope_hash`, `adapter_mode`, `legal_entity_type`, `pilot_topology` | No raw seed or identity. Unsupported legal entity emits no event unless audit requires redacted failure event. |
| `tenant.provisioning.run_requested.v1` | V2-021 | SRE, Support | `run_id`, `adapter_mode`, `source`, `requested_by_actor_type` | No raw actor PII. |
| `tenant.provisioning.step_started.v1` | V2-021 | SRE | `run_id`, `step_key`, `attempt_no`, `dependency_name`, `fencing_token_hash` | Low-cardinality labels only. |
| `tenant.provisioning.step_succeeded.v1` | V2-021 | SRE, analytics | `run_id`, `step_key`, `duration_ms`, `dependency_name`, `result_ref_hash` | No external raw refs. |
| `tenant.provisioning.step_failed.v1` | V2-021 | SRE, Support | `run_id`, `step_key`, `error_code`, `retryable`, `next_retry_at` | Redacted error only. |
| `tenant.provisioning.dead_lettered.v1` | V2-021 | SRE, Support | `run_id`, `step_key`, `dlq_reason`, `case_id`, `error_code` | Paging event. |
| `tenant.provisioning.recovery_required.v1` | V2-021 | SRE, Security/Compliance | `run_id`, `reason_code`, `case_id`, `required_capability` | Requires admin action. |
| `tenant.provisioning.evidence_sealed.v1` | V2-021 | V2-017, V2-007, V2-023, Support | `run_id`, `bundle_id`, `manifest_hash`, `redaction_scan_id` | Bundle ref only. |
| `tenant.provisioning.trial_ready.v1` | V2-021 | V2-017, V2-007, V2-023, Support, analytics | `run_id`, `bundle_id`, `bootstrap_config_version`, `launch_state_snapshot = not_live` | Must include `customer_ordering_enabled=false`. |
| `tenant.provisioning.handoff_ready.v1` | V2-021 | V2-017, V2-007, V2-023 | `run_id`, `handoff_id`, `handoff_version`, `bundle_id` | Readiness input only. |
| `tenant.provisioning.trial_ready_revoked.v1` | V2-021 | V2-017, V2-007, V2-023, Support, SRE | `run_id`, `old_bundle_id`, `revocation_code`, `case_id` | Requires consumer invalidation. |
| `tenant.provisioning.handoff_revoked.v1` | V2-021 | V2-017, V2-007, V2-023, Support | `handoff_id`, `handoff_version`, `revocation_code`, `case_id` | Consumers must stop using the handoff. |
| `tenant.lifecycle.suspended.v1` | V2-021 | Support, SRE | `run_id`, `reason_code`, `case_id`, `suspended_by_actor_type` | No customer-visible launch claim. |
| `tenant.secret.rotation_started.v1` | V2-021 | Security, SRE | `run_id`, `secret_ref_type`, `rotation_reason_code` | Secret refs only, never values. |
| `tenant.secret.rotation_completed.v1` | V2-021 | Security, SRE | `run_id`, `secret_ref_type`, `new_secret_ref_version` | Secret refs only. |
| `tenant.membership.granted.v1` | V2-021 | V2-017, Support | `run_id`, `membership_ref`, `capability_hash` | No raw phone/OTP. |
| `platform.admin_action.requested.v1` | V2-021 | Audit, Security, SRE | `action_request_id`, `action_type`, `capability`, `case_id` | Redacted. |
| `platform.admin_action.approved.v1` | V2-021 | Audit, Security, SRE | `action_request_id`, `approver_actor_type`, `approval_expires_at` | Redacted. |
| `platform.admin_action.executed.v1` | V2-021 | Audit, Security, SRE | `action_request_id`, `execution_status`, `result_code` | Redacted. |

## Analytics, Metrics, Dashboards, And Alerts

Analytics owner: V2-021 Provisioning Platform Owner. Dashboard owner: SRE On-Call Lead. Privacy owner: Security/Compliance Approver.

### Provisioning Funnel

Funnel stages:

1. `seed_validated`
2. `run_requested`
3. `dependency_gate_passed`
4. `all_steps_succeeded_or_skipped`
5. `evidence_sealed`
6. `trial_ready`
7. `handoff_ready`

Failure outcome values:

- `unsupported_legal_entity`
- `seed_incomplete`
- `seed_conflict`
- `dependency_unavailable`
- `external_ownership_mismatch`
- `retry_exhausted`
- `unsafe_unknown_state`
- `audit_failed`
- `redaction_failed`
- `launch_state_conflict`
- `safe_disabled`
- `rate_limited`

### Metric Label Allowlist

Allowed labels only: `environment`, `adapter_mode`, `dependency_name`, `step_key`, `status`, `error_code`, `retryable`, `launch_profile`, `region`, `action_type`, `handoff_status`.

Forbidden labels: tenant name, raw tenant ID, merchant name, phone, PAN, GSTIN, document ID, provider token, secret ref value, raw command output, stack trace, actor name, email, and any high-cardinality external ref.

### Required Metrics

| Metric | Type | Labels | Window/dashboard | Alert threshold |
|---|---|---|---|---|
| `provisioning_run_total` | counter | `environment`, `adapter_mode`, `status`, `launch_profile` | Funnel daily/hourly | Failure rate above 5% over 30 minutes pages SRE in production. |
| `provisioning_run_duration_seconds` | histogram | `environment`, `adapter_mode`, `status` | Operations p50/p95/p99 | p95 above 60 minutes for real adapter blocks rollout promotion. |
| `provisioning_step_duration_seconds` | histogram | `environment`, `adapter_mode`, `step_key`, `dependency_name` | Dependency dashboard | Step p95 above step deadline pages SRE. |
| `provisioning_step_retry_total` | counter | `environment`, `step_key`, `dependency_name`, `error_code` | Dependency dashboard | More than 10 retries per dependency in 30 minutes pages SRE. |
| `provisioning_job_dlq_total` | counter | `environment`, `step_key`, `error_code` | SRE dashboard | Any production DLQ pages SRE and opens support case. |
| `provisioning_dlq_replay_total` | counter | `environment`, `step_key`, `status` | Admin action dashboard | Failed replay blocks canary promotion. |
| `provisioning_evidence_bundle_seal_total` | counter | `environment`, `status`, `error_code` | Privacy/security dashboard | Any redaction failure pages Security/Compliance. |
| `provisioning_handoff_total` | counter | `environment`, `handoff_status` | Launch-gate dashboard | Any revoked active handoff not acknowledged within 15 minutes pages SRE. |
| `provisioning_agent_command_total` | counter | `environment`, `dependency_name`, `status` | Operations dashboard | Unexpected command failure rate above 5% over 30 minutes pages SRE. |
| `provisioning_agent_arg_rejected_total` | counter | `environment`, `dependency_name`, `error_code` | Security dashboard | Any production occurrence pages Security/Compliance. |
| `provisioning_reconcile_mismatch_total` | counter | `environment`, `dependency_name`, `error_code` | Dependency dashboard | Any external ownership mismatch pages SRE and Security. |
| `provisioning_audit_write_failure_total` | counter | `environment`, `action_type` | Privacy/security dashboard | Any non-zero value safe-disables new privileged actions. |
| `provisioning_rate_limited_total` | counter | `environment`, `action_type`, `actor_type` | Abuse dashboard | Spike above baseline by 3x in 15 minutes pages SRE. |

Required dashboards:

- Provisioning funnel dashboard with success, failure, and revocation rates.
- Dependency health dashboard by step and dependency.
- DLQ/recovery dashboard with open cases and approvals.
- Privacy/security dashboard with redaction, audit, fake adapter, and rate-limit signals.
- Rollout gate dashboard showing canary status, SLOs, support staffing, runbook links, release artifact, and rollback readiness.

## Security, Privacy, Fraud, And Abuse

### Tenant Isolation And Object Authorization

- Every read/write path must enforce tenant scope and capability.
- Human support reads require a case ID unless a break-glass incident is active.
- Service reads by V2-017, V2-007, and V2-023 are limited to handoff/evidence references and cannot fetch raw provisioning internals.
- Cross-tenant run IDs, handoff IDs, evidence refs, and config versions must return `404` or `403` without revealing whether another tenant exists.

### Redaction And Forbidden Data

Forbidden in logs, metrics, traces, events, evidence, DLQ rows, support bundles, API error payloads, and analytics:

- ERP admin password
- connector API secret
- mobile signing secret
- store-edge client secret
- KMS key material
- provider token
- raw phone, OTP, PAN, GSTIN, document identifiers
- raw command output
- stack traces containing environment or secret material

Redaction scan failure blocks `trial_ready`. Post-seal redaction failure automatically revokes active handoff and moves the run to `trial_ready_revoked`.

### Retention, Deletion, And Legal Hold

V2-021 must tag every evidence bundle, DLQ row, audit record, support bundle, and debug export with a retention class and legal-hold status. Production retention periods, deletion windows, and legal hold overrides are blocked by BD-021-003. Until BD-021-003 is closed, production enablement is forbidden.

Non-production default cleanup:

- fake/test run rows: 30 days unless attached to a test evidence fixture;
- support debug bundles: 14 days;
- raw local adapter artifacts: delete at test teardown.

### Fraud And Abuse Controls

- `POST /provisioning/runs` defaults: max 5 requests per actor per minute, 20 requests per tenant per day, and 100 requests per source service per hour in non-production; production limits require SRE sign-off.
- DLQ replay and terminal recovery default: max 3 attempts per run per day.
- Fake adapter approvals expire after 24 hours and cannot be reused across tenants or runs.
- Repeated seed hash mismatches, fake adapter attempts in production, or recovery attempts without approval must create abuse signals and support/security cases.
- Automated lockout suspends new side effects for the tenant after 3 privileged denial events in 15 minutes.

## Merchant, Customer, And Support Visibility

V2-021 status language must avoid launch ambiguity.

Allowed merchant/onboarding text:

- `Setup in progress`
- `Setup ready for onboarding`
- `Setup paused for support review`
- `Setup evidence revoked; support review required`
- `Not open for customer orders`

Forbidden text from V2-021 surfaces:

- `Live`
- `Open for orders`
- `Customer ordering active`
- `Payments active`
- any message implying customer ordering can begin.

Customer-facing discovery, search, catalog, checkout, and ordering surfaces must not expose a V2-021 tenant based only on `trial_ready` or active handoff. Support console must show `customer_ordering_enabled = false` for every V2-021-owned status.

## Support Console, Debug Bundle, And Runbooks

Support console minimum fields:

- tenant ID and tenant ID hash
- run ID and current provisioning status
- launch state snapshot and freshness
- handoff status and version
- current step, attempt count, retry schedule, and DLQ status
- error code, reason code, and support-safe summary
- evidence bundle ref, redaction scan ID, audit IDs, and event IDs
- dependency gate statuses and last verified timestamps
- support case ID and escalation owner
- visible statement: `Customer ordering is disabled unless V2-017/V2-023 launch state is live.`

Redacted debug bundle minimum fields:

- run view, step summaries, dependency gate summaries, error codes, timing, audit IDs, event IDs, evidence manifest hash, handoff refs, config version, redaction scan report, and dashboard links.

Debug bundle forbidden fields are the same as the global forbidden data list.

Runbooks required before staging:

- seed conflict and duplicate run
- retry/DLQ replay
- terminal recovery
- external ownership mismatch
- redaction failure
- audit sink failure
- safe-disable and resume
- trial-ready revocation and handoff invalidation
- fake adapter approval in non-production
- support explanation for not-live status

Escalation:

- P0: audit failure, redaction failure, external ownership mismatch, fake adapter in production, or live launch conflict. Page SRE and Security/Compliance.
- P1: production DLQ, dependency outage, handoff revocation not acknowledged within 15 minutes. Page SRE and notify Onboarding Operations.
- P2: non-production fake approval failure, support bundle issue, metric label violation. Notify owning team during business hours.

## Evidence Bundle Contract

V2-021 must seal an evidence bundle before `trial_ready`.

Required evidence manifest fields:

- `spec_id = V2-021`
- `tenant_id_hash`
- `run_id`
- git SHA or release artifact ref when available
- Act 0 seed refs and seed hash
- step list with status, attempt count, intent hash, external ref hash, and duration
- dependency adapter modes: `fake`, `test`, or `real`
- dependency gate IDs and evidence refs
- native ERP/POS refs only if a future accepted spec/ADR reclassifies them into current scope
- secret reference IDs and versions, not values
- Bridge/store-edge/app config refs
- membership grant refs and capability hash
- audit IDs and outbox/event IDs
- DLQ/retry/recovery result if any
- redaction scan result
- rollback/safe-disable rehearsal result
- metric/dashboard/trace references when available
- V2-017 handoff record ref when published

Bundle rules:

- A redaction failure blocks `trial_ready`.
- Missing audit blocks `trial_ready`.
- Missing launch-not-live proof blocks `trial_ready`.
- Bundle sealing is idempotent for the same run hash.
- V2-017, V2-007, and V2-023 consume the bundle by reference and must not require raw provisioning internals.

## Handoff To Onboarding Gates

V2-021 publishes a V2-017 handoff only when:

- provisioning status is `trial_ready`;
- evidence bundle is sealed;
- non-secret bootstrap config exists;
- owner membership is active or invited exactly once;
- required Bridge/store-edge/app refs exist or are explicitly not required by the launch profile;
- latest reconciliation has no blocking mismatch;
- launch state is not live and freshness proof is present;
- required events and audit records are written.

V2-017 must use this handoff as a readiness input only. It still owns Acts 1-6, launch checks, payment readiness, training, inventory, go-live, and rollback-to-not-live. Native ERP/POS readiness remains future-only unless reclassified by a future accepted spec/ADR.

Handoff invalidation:

- Revoking `trial_ready` must revoke active handoff atomically.
- Handoff revocation must emit `tenant.provisioning.handoff_revoked.v1`.
- Downstream consumers must stop using revoked handoffs and return to their own blocked readiness state.
- Support must receive a case update with safe merchant-facing wording.

## Rollback, Safe-Disable, Demotion, And Communication

Rollback in V2-021 means safe-disable of provisioning, not live-tenant offboarding.

Safe-disable behavior:

- disabling `provisioning.module_graduation.enabled` blocks new runs;
- in-flight runs pause at the next safe step boundary unless release owner approves completion of an already-safe idempotent step;
- audit, idempotency, secret refs, external refs, run rows, DLQ rows, evidence bundles, and handoff history are preserved;
- no secret, Bridge config, membership, gateway material, audit, or evidence row is deleted during rollback; native ERP/POS side effects are not current V2-021 behavior;
- deprovision remains dry-run/preservation only by default;
- already handed-off `trial_ready` tenants remain not live until V2-017/V2-023 decide otherwise.

Automatic safe-disable triggers:

- any production audit write failure;
- any production redaction scan failure;
- fake adapter request in production;
- external ownership mismatch;
- launch-state conflict;
- p95 real-adapter run duration above 60 minutes during canary;
- production DLQ count greater than zero during canary;
- handoff revocation not acknowledged by downstream consumer within 15 minutes.

Demotion/revocation behavior:

- Evidence invalidation, dependency mismatch, redaction failure, or audit invalidation moves the run from `trial_ready` to `trial_ready_revoked`.
- Downstream rejection of a handoff revokes the handoff. It demotes `trial_ready` only if the rejection reason proves invalid provisioning evidence or dependency mismatch.
- Revocation creates a support case and emits revoked events.
- Merchant-facing communication must say "Setup evidence requires support review. Customer ordering is not enabled."
- No customer communication is sent by V2-021 because V2-021 tenants are not customer-orderable.

## Flags

All flags default to disabled in production until rollout approval.

| Flag | Owner | Default | Effect |
|---|---|---|---|
| `provisioning.module_graduation.enabled` | V2-021 Release Owner | disabled | Allows new provisioning runs when enabled. |
| `provisioning.agent_allowlist.enforced` | V2-021 Platform Owner | enabled | Restricts job workers and admin agents to approved commands/adapters. |
| `provisioning.erp_auto_update_audit.enabled` | Future native ERP owner | disabled/reserved | Reserved future-only; no current provisioning effect and no `trial_ready` blocker. |
| `provisioning.secret_rotation.enabled` | Security/Platform owner | disabled until credential gate | Enables managed secret reference rotation. |
| `provisioning.admin_action_requests.enabled` | Security/Compliance Approver | enabled | Requires admin action queue for privileged actions. |
| `provisioning.store_edge_bootstrap.enabled` | V2-021 Platform Owner | disabled until adapter gate | Enables store-edge claim bootstrap when required. |
| `provisioning.deprovision_dry_run.enabled` | V2-021 Release Owner | enabled | Allows preservation-only dry-run deprovision. |
| `provisioning.contract_fakes.enabled` | V2-021 Release Owner | disabled in production; allowed in local/CI/staging | Allows approved fake ERP, Bridge, POS, store-edge, and secret-manager adapters for harness runs. |
| `provisioning.handoff_publish.enabled` | V2-021 Release Owner | disabled until event/handoff contract tests pass | Allows handoff write after `trial_ready`. |
| `provisioning.trial_ready_revocation.enabled` | Security/Compliance Approver | enabled | Allows automatic or approved revocation of `trial_ready` and handoff. |

Feature flags cannot weaken audit, idempotency, tenant isolation, secret redaction, agent allowlist, evidence sealing, step-up, or launch gating.

## Rollout, Production Gates, And Monitoring

### Phase Sequence

1. Local contract mode with fake adapters and schema fixtures.
2. CI contract mode with fake adapters, API snapshots, event snapshots, redaction tests, and crash/retry harness.
3. Staging with approved fake/test adapters and support console validation.
4. Staging with real provider contracts only after BD-021-002 is closed.
5. Production canary: one tenant, one outlet, no live customer ordering, V2-017/V2-023 handoff read only.
6. Controlled production expansion only after canary SLOs, support staffing, runbooks, credentials, retention, and foundation evidence pass.

### Go/No-Go Checklist

Production enablement requires all of:

- named V2-021 Release Owner and SRE On-Call Lead;
- named support/onboarding/SRE staffing coverage and escalation route;
- V2-004, V2-026, V2-048, V2-050, V2-051, V2-052 foundation evidence;
- V2-001 migration, release, rollback, and smoke evidence;
- accepted real ERP/Bridge/POS/store-edge/secret-manager adapter contracts;
- production credential and KMS ownership, rotation, and break-glass procedure;
- retention, deletion, and legal hold decision;
- API/event/error/metric contract tests passing;
- support console and runbooks verified;
- safe-disable rehearsal and trial-ready revocation rehearsal passing;
- V2-023 launch go/no-go handoff accepted;
- V2-017 confirms customer ordering remains disabled until its own go-live gate.

Blocked decisions BD-021-001 through BD-021-004 are production gates.

## Acceptance Criteria

| ID | Given | When | Then |
|---|---|---|---|
| AC-021-001 | A V2-006 seed has complete required fields and launch state is not live | A run is requested | Exactly one active `tenant_provisioning_run` is created and `tenant.provisioning.run_requested.v1` is emitted. |
| AC-021-002 | The same seed scope and same seed hash are submitted again | A run is requested | The original run/result is returned; no duplicate side effect occurs. |
| AC-021-003 | The same seed scope has a different seed hash | A run is requested | API returns `409 PROVISIONING_SEED_HASH_MISMATCH`; no side effect occurs. |
| AC-021-004 | Two workers concurrently submit the same tenant seed | Both requests race | Database uniqueness allows one active run; the loser receives `PROVISIONING_RUN_ACTIVE`. |
| AC-021-005 | Worker lease expires or fencing token is stale | A stale worker attempts a side effect | The write is rejected and a fresh worker reconciles before continuing. |
| AC-021-006 | Seed has `legal_entity_type = trust` or `society` | A run is requested | API returns `422 PROVISIONING_UNSUPPORTED_LEGAL_ENTITY`; no side effect occurs. |
| AC-021-007 | `hardware_required = false` and launch profile says store-edge is not required | Step `store_edge_claim_bootstrap` executes | Step row is `skipped_not_required`; `trial_ready` can proceed. |
| AC-021-008 | Crash occurs after each step intent commit | Worker restarts | Reconcile resumes without duplicate ERP site, secret ref, Bridge tenant, POS bootstrap, store-edge claim, membership, app config, or evidence bundle. |
| AC-021-009 | Retry budget expires | Step cannot prove safe completion | Redacted DLQ row is written, run becomes terminal or retryable as specified, and stable event is emitted. |
| AC-021-010 | Terminal recovery is requested | Requester and approver are the same actor | API returns `403 PROVISIONING_PERMISSION_DENIED`; no recovery occurs. |
| AC-021-011 | Terminal recovery has two-person approval, fresh step-up, input hash match, and case reason | Recovery executes | Run moves to `reconciling`; no side effect occurs before reconcile. |
| AC-021-012 | A fake adapter is requested in production | API receives the request | API returns `403 PROVISIONING_FAKE_ADAPTER_FORBIDDEN`; abuse signal is recorded. |
| AC-021-013 | Bootstrap config is written | Config is stored/read | Only allowed non-secret fields are present. |
| AC-021-014 | Evidence bundle redaction fails before `trial_ready` | Evidence seal runs | `trial_ready` is blocked with `PROVISIONING_REDACTION_FAILED`. |
| AC-021-015 | Evidence bundle redaction fails after handoff active | Redaction failure is detected | Run moves to `trial_ready_revoked`, handoff becomes `revoked`, revoked events are emitted, and support case is created. |
| AC-021-016 | Handoff is active | V2-017 reads it | Response includes `customer_ordering_enabled = false`; V2-017 must still run its own launch gate. |
| AC-021-017 | Safe-disable is executed | New run is requested | API returns `503 PROVISIONING_SAFE_DISABLED`; existing evidence, audit, idempotency, external refs, and history remain. |
| AC-021-018 | A state-changing privileged action lacks audit write | Action is attempted | Action fails closed with `PROVISIONING_AUDIT_WRITE_FAILED`; no side effect occurs. |
| AC-021-019 | Support user reads a run without tenant/case scope | API is called | API returns `403` or `404` and leaks no cross-tenant information. |
| AC-021-020 | Metric or event payload contains a forbidden field | Contract tests run | Test fails and production event emission is blocked. |
| AC-021-021 | Launch state is `live`, stale, missing, or unreadable | V2-021 tries to transition to `trial_ready` | Transition fails with `PROVISIONING_LAUNCH_STATE_CONFLICT`, side effects stop, and support case is created. |
| AC-021-022 | Active handoff is revoked | Downstream consumer polls or receives event | Consumer sees revoked status and must not use the handoff as readiness evidence. |
| AC-021-023 | Production gate lacks credential/KMS owner, support staffing, retention approval, or foundation evidence | Release owner attempts phase promotion | Promotion is denied and production flag remains disabled. |

## Test Matrix

| Test class | Required coverage |
|---|---|
| Unit tests | State transition guards, seed canonicalization/hash, unsupported legal entity, error payload builder, metric label allowlist, redaction filters. |
| Database tests | Unique active run, seed scope uniqueness, fencing token conflict, handoff one-active constraint, migration rollback. |
| API contract tests | Snapshot request/response/error fixtures for every endpoint and stable error. |
| Event contract tests | Snapshot envelope and payload fixtures for every event; duplicate and out-of-order consumer behavior. |
| Concurrency tests | Duplicate seed submissions, active-run races, lease expiry, stale fencing token side effect rejection. |
| Crash/retry tests | Crash after each intent commit, retry backoff schedule, DLQ write, replay requiring reconcile. |
| Adapter tests | Fake/test/real adapter contract parity, ownership mismatch, dependency timeout, unsupported provider response. |
| Security tests | Capability denial, step-up target binding, requester/approver separation, audit fail-closed, fake forbidden in production. |
| Privacy tests | Forbidden-field scans across logs, metrics, traces, events, support bundles, DLQ rows, evidence, and error payloads. |
| Rollback/demotion tests | Safe-disable new-run block, in-flight pause, trial-ready revocation, handoff invalidation, downstream notification. |
| Support tests | Redacted support console, debug bundle schema, case workflow, merchant-facing not-live wording. |
| Rollout gate tests | Executable checklist for dependencies, staffing, credentials/KMS, retention, migration, rollback, smoke, SLO, dashboards. |

## BLOCKED DECISIONS

### BD-021-001 Foundation And Engineering Start Gate

- Owner: Product/Architecture readiness owner with V2-001, V2-004, V2-026, V2-048, V2-050, V2-051, and V2-052 owners.
- Required decision: Confirm the shared foundation readiness gate is cleared for V2-021 engineering and production-facing implementation.
- Engineering gate: Do not mark V2-021 implementation-ready or production-ready while the shared readiness contract says global go/no-go is `no_go` for V2-021.

### BD-021-002 Real Provider Versions, Credentials, KMS, And Rotation

- Owner: Security/Platform owner plus ERP, Bridge, POS, store-edge, and secret-manager adapter owners.
- Required decision: Name real provider API versions, credential owner, KMS owner, rotation cadence, break-glass process, sandbox behavior, timeout/limit rules, and production evidence format.
- Engineering gate: Real adapter rollout, production canary, and `provisioning.secret_rotation.enabled` remain blocked until this decision is approved and stored as dependency gate evidence.

### BD-021-003 Retention, Deletion, And Legal Hold Schedule

- Owner: Security/Compliance Approver with V2-051 audit/retention owner.
- Required decision: Approve retention periods, deletion windows, legal hold override behavior, support export expiry, and data-subject deletion constraints for evidence, audit, DLQ, debug bundles, traces, and admin action records.
- Engineering gate: Production enablement and support debug export are blocked until this schedule is approved. Non-production cleanup defaults in this spec may be implemented only for local/CI/staging.

### BD-021-004 Named Release, Support, Onboarding, And SRE Staffing

- Owner: V2-021 Release Owner candidate and Operations leadership.
- Required decision: Name the production release owner, support/onboarding coverage hours, SRE on-call route, escalation contacts, and support case SLA for canary and expansion phases.
- Engineering gate: Production canary and rollout promotion are blocked until staffing and runbook readiness are verified in the rollout gate dashboard.

## Final Readiness Statement

This repaired contract defines the missing V2-021 source of truth, state transitions, demotion and handoff invalidation, migrations, API/event/error/metric schemas, dependency gates, permissions, privacy/security controls, support visibility, rollout gates, and deterministic tests. It does not declare V2-021 production-ready. V2-021 remains blocked for production and must remain default-off until all BLOCKED DECISIONS and shared foundation gates are closed.
