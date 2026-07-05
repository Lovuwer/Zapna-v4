spec_id: V2-006
title: V2-006 Onboarding Act 0 - Are You Ready Preflight
contract_status: blocked_pending_decisions
production_enablement_status: gated_no_go
source_v2_spec: specs_v2/V2-006-onboarding-act-0-are-you-ready-preflight.md
generated_at: 2026-06-15

# V2-006 Onboarding Act 0 - Are You Ready Preflight

## Status

V2-006 is a repaired implementation contract for Onboarding Act 0, but it is not production-ready and engineering must not start until the `BLOCKED DECISION` gates in this spec are closed. Production enablement remains gated by V2-009 hardware evidence, V2-017/V2-023 downstream launch gates, V2-026 proof-path acceptance, foundation evidence, support roster approval, and executable rollout/rollback smoke evidence.

This spec preserves the fail-closed hardware/store-edge rule from the prior addendum and integrates it into a self-contained Act 0 contract. It does not claim readiness while accepted dependency versions, named owners, retention schedules, and executable smoke commands remain unresolved.

Current V2 scope note: V2 current direction is strictly BYO ERP. ERPNext/Frappe/POSNext native connector, ERPNext migrations, Frappe app, and POSNext cashier flows are paused future scope unless a later accepted spec/ADR reopens them. V2-006 remains active for Act 0 readiness, but POSNext/store-billing readiness is future-only and must not block the current BYO ERP pilot path.

## Owners And Personas

| Role | Required owner before implementation | Responsibility |
|---|---|---|
| Product owner | BLOCKED DECISION BD-V2-006-01 | Act 0 user problem, tenant launch profile policy, support-deferral policy, UI state language, and production go/no-go approval. |
| Engineering owner | BLOCKED DECISION BD-V2-006-01 | V2-006 service, data model, APIs, state machine, events, migrations, tests, and rollback implementation. |
| Security/privacy owner | BLOCKED DECISION BD-V2-006-01 | OTP proof constraints, step-up, tenant isolation, phone-hash handling, hardware profile redaction, audit access, and retention approval. |
| SRE/on-call owner | BLOCKED DECISION BD-V2-006-05 | Dashboards, alert thresholds, production rollout support, incident escalation, and rollback command ownership. |
| Support operations owner | BLOCKED DECISION BD-V2-006-05 | Case workflow, assisted exceptions, two-person approvals, store-hours coverage, and merchant communications. |

Primary persona: merchant owner or authorized merchant operator starting Act 0 for a single pilot tenant and one outlet.

Secondary personas:

- Support staff applying, revoking, or investigating case-scoped support exceptions.
- Support approvers reviewing two-person production approvals.
- SRE/on-call staff monitoring rollout health and rollback.
- Product and platform approvers accepting current BYO ERP launch paths and any future non-POS/non-store-billing exception if POSNext/store-billing scope is reopened.
- V2-009 gateway/edge producer submitting signed hardware evidence.
- V2-017/V2-023 downstream gate consumers enforcing Act 1-6 and pilot launch readiness.

## Problem And Outcome

Merchant onboarding must not advance from Act 0 into Act 1 unless the merchant has completed deterministic non-hardware readiness checks and, when hardware or store-edge capability is required, V2-006 has accepted signed V2-009 evidence or a valid time-bound support deferral. The user outcome is clear: a merchant can see whether Act 0 is ready, pending hardware, failed hardware, cancelled, or support-deferred, and has a deterministic retry/support path for each blocked state.

Expected terminal or handoff outcomes:

- `ready_for_act1`: all non-hardware gates passed and the hardware requirement is either `not_required`, `passed`, or `deferred_by_support` with an active valid exception.
- `hardware_pending`: hardware is required and no accepted pass or active valid exception exists.
- `hardware_failed`: accepted V2-009 evidence is failed or incomplete.
- `cancelled`: a case-scoped cancellation occurred before Act 1 handoff.
- `blocked_downstream`: a prior support deferral expired before hardware passed; V2-017/V2-023 must block POS/store-edge launch until hardware passes or a new approved exception exists.

## Scope

In scope:

- Act 0 session state machine and non-hardware gates.
- Single pilot tenant and one provisional outlet topology.
- Tenant launch profile capture and hardware requirement predicate.
- Signed hardware profile/evidence ingestion from V2-009.
- Support exception, cancellation, case read, audit read, and job replay operations.
- Public/admin V2-006 API contracts, event contracts, analytics, dashboards, monitoring, and deterministic tests.
- Rollout, rollback, support, and production enablement gates.

Out of scope:

- Multi-outlet launch behavior before a later accepted multi-outlet spec changes the boundary.
- Browser-submitted hardware results.
- Production desktop self-serve OTP unless V2-026 accepts an approved proof path.
- Support exceptions that bypass owner phone verification.
- Support exceptions longer than seven days.
- Any feature flag that disables tenant isolation, audit, idempotency, OTP proof, risk checks, hardware signature checks, nonce replay checks, or privacy redaction.

## Dependency Gates

| Dependency | Required gate before V2-006 implementation may start | Required gate before production enablement |
|---|---|---|
| V2-009 preflight interface subset | Accepted versioned contract for gateway identity, nonce/challenge, `/edge/v1/readiness`, `/edge/v1/hardware/status`, `/edge/v1/admin/devices/{device_id}/test`, evidence schema, and signature or mTLS-equivalent binding. | Hardware lab evidence for every launch device class and a compatibility matrix against the V2-006 evidence schema. |
| V2-017 Act 1-6 handoff | Contract proving Act 1 consumes `ready_for_act1`, support-deferral expiry, and `blocked_downstream` states without bypassing active hardware/store-edge readiness. Future POS/store-billing readiness applies only if reopened. | Integration evidence that expired deferrals block active hardware/store-edge launch gates and future POS/store-billing launch gates only if reopened. |
| V2-023 pilot launch readiness | Launch gate consumes V2-006/V2-017 state and can block or roll back pilot go-live. | Pilot go/no-go approval, rollback evidence, smoke evidence, and support readiness. |
| V2-026 proof path | Accepted production proof path for any self-serve OTP channel. | Proof-channel monitoring and failure-mode evidence accepted by security/privacy owner. |
| V2-004, V2-048, V2-050, V2-051, V2-052, V2-041 foundation evidence | Accepted API base, flags, versioning, events, audit/retention, upload/cost/localization foundations required by V2-006. | Evidence files and owner sign-offs linked in the release checklist. |

Compatibility rule: V2-006 accepts only V2-009 evidence where `contract_version` is on the V2-006 allowlist, `preflight_session_id`, `tenant_id`, `outlet_id`, `edge_device_id`, and nonce match the open session, the signature or mTLS-equivalent proof verifies, and the canonical body hash matches the submitted payload.

## Implementation Order

1. Accept the V2-009 preflight interface subset and compatibility matrix.
2. Implement V2-006 data model, migrations, state machine, idempotency, audit, and APIs.
3. Implement Act 0 UI states and recovery actions.
4. Implement V2-009 hardware-profile receiver and denial tests.
5. Implement V2-017 handoff and expired-deferral blocking.
6. Implement V2-023 pilot launch gate, smoke, rollback, monitoring, and support roster.

## Source Of Truth

V2-006 owns the authoritative Act 0 session state and hardware gate decision. Cached UI state, analytics events, support views, and downstream launch gates are consumers and cannot become source of truth.

### Canonical Records

`onboarding_preflight_sessions`

| Field | Type | Required | Rule |
|---|---|---|---|
| `preflight_session_id` | UUID | yes | Primary key. |
| `tenant_id` | UUID | yes after tenant creation | Provisional tenant created by Act 0; immutable after creation. |
| `outlet_id` | UUID | yes after tenant creation | Single provisional outlet for pilot. |
| `merchant_actor_id` | UUID | yes | Actor who started Act 0. |
| `state` | enum | yes | One of `not_started`, `documents_pending`, `network_pending`, `owner_verification_pending`, `tenant_creation_pending`, `tenant_created`, `hardware_pending`, `hardware_failed`, `ready_for_act1`, `cancelled`, `blocked_downstream`. |
| `hardware_required` | boolean | yes | Derived by the hardware requirement predicate. |
| `hardware_preflight_status` | enum | yes | One of `not_required`, `pending`, `passed`, `failed`, `deferred_by_support`, `expired_deferred`. |
| `tenant_launch_profile` | object | yes before tenant creation | Canonical launch profile snapshot used for hardware requirement and pilot gating. |
| `non_hardware_gates` | object | yes | Per-gate status for documents, network, owner verification, tenant creation, audit/legal basis, and idempotency. |
| `support_exception_id` | UUID/null | no | Active exception if hardware is deferred. |
| `state_version` | integer | yes | Optimistic concurrency token; every state mutation increments it. |
| `created_at`, `updated_at` | timestamp | yes | Server time only. |
| `ready_for_act1_at`, `cancelled_at` | timestamp/null | no | Set only by valid transition. |

`tenant_hardware_profiles`

| Field | Type | Required | Rule |
|---|---|---|---|
| `hardware_profile_id` | UUID | yes | Primary key. |
| `tenant_id`, `outlet_id`, `preflight_session_id` | UUID | yes | Must match an open V2-006 session. |
| `edge_device_id` | string | yes | From V2-009 gateway identity. |
| `contract_version` | string | yes | Must be on the V2-006 compatibility allowlist. |
| `nonce_id` | string | yes | Server-issued, unused, and bound to the session. |
| `canonical_body_hash` | string | yes | Hash verified against submitted payload. |
| `signature_kind` | enum | yes | `mtls`, `detached_signature`, or accepted equivalent from V2-009. |
| `result` | enum | yes | `passed`, `failed`, or `incomplete`. |
| `device_tests` | array | yes | Printer, scanner, scale/display if used, gateway identity, and network reachability outcomes. |
| `redacted_profile` | object | yes | Redacted model/profile data only; no secrets or raw credentials. |
| `evidence_hashes` | array | yes | Hashes of evidence artifacts. |
| `submitted_at`, `accepted_at` | timestamp | yes | Server accepted time is authoritative. |

`onboarding_support_exceptions`

| Field | Type | Required | Rule |
|---|---|---|---|
| `support_exception_id` | UUID | yes | Primary key. |
| `preflight_session_id`, `tenant_id`, `outlet_id` | UUID | yes | Must match V2-006 session. |
| `case_id` | string | yes | Required case-system reference. |
| `reason_code` | enum | yes | `hardware_lab_delay`, `device_replacement`, `temporary_gateway_issue`, or `approved_pilot_exception`. |
| `created_by_staff_actor_id` | UUID | yes | Must have `onboarding.preflight.assist`. |
| `approved_by_actor_ids` | array | yes in production | Two distinct eligible approvers in production; one may be enough only in non-production. |
| `step_up_token_id` | string | yes | Fresh, single-use, target-bound step-up token. |
| `phone_hash_binding` | string | yes | Must match verified owner phone hash; does not replace owner verification. |
| `starts_at`, `expires_at` | timestamp | yes | `expires_at <= starts_at + 7 days`. |
| `status` | enum | yes | `active`, `expired`, `revoked`. |
| `revoked_by`, `revoked_at`, `revocation_reason` | nullable | no | Required on revocation. |

`onboarding_preflight_audit`

| Field | Type | Required | Rule |
|---|---|---|---|
| `audit_id` | UUID | yes | Append-only. |
| `preflight_session_id`, `tenant_id`, `outlet_id` | UUID | yes | Tenant-scoped. |
| `actor_type`, `actor_id` | enum/string | yes | Merchant, support, service, or edge gateway. |
| `action` | string | yes | API, state transition, support operation, audit read, job replay, denial, or rollout action. |
| `before_state`, `after_state` | enum/null | no | Required for state changes. |
| `reason_code` | string/null | no | Required for support and cancellation actions. |
| `case_id` | string/null | no | Required for support reads and operations. |
| `request_id`, `idempotency_record_id` | UUID/null | no | `idempotency_record_id` references the shared V2-004 record when the audited action is a mutating HTTP request. |
| `privacy_redaction_applied` | boolean | yes | Must be true for phone/hardware/audit evidence views. |

### Write And Conflict Rules

- All state changes occur through V2-006 APIs or V2-006 internal workers; direct table writes are forbidden outside migrations.
- `state_version` is required on mutating requests after session creation. Mismatches return `409 CONFLICT`.
- `Idempotency-Key` is required for state-changing HTTP requests and is enforced by the shared V2-004 `idempotency_record (tenant_id, scope, key)` for the approved retention period in BD-V2-006-04.
- Duplicate keys with the same server canonical request hash return the V2-004 stored response. Duplicate keys with a different canonical request hash return `409 idempotency.key_reuse` before V2-006 handler side effects.
- V2-009 evidence nonce replay returns `409 NONCE_REPLAYED`, writes an audit denial, and emits no state-advance event.
- Tenant/outlet mismatch, session mismatch, invalid signature, unsupported `contract_version`, browser-origin hardware submissions, or unredacted secrets return denial errors and never change state.

## Non-Hardware Gates

`ready_for_act1` requires every non-hardware gate below to pass:

| Gate | Source of truth | Pass condition | Failure/recovery |
|---|---|---|---|
| Documents acknowledgement | V2-006 session `non_hardware_gates.documents_acknowledged` | Merchant accepts required Act 0 documents with timestamp and actor ID. | Stay in `documents_pending`; merchant can retry from UI. |
| Network check | V2-006 session `non_hardware_gates.network_checked` | Act 0 confirms API reachability for the merchant session. | Stay in `network_pending`; UI offers retry and support link. |
| Owner verification | V2-006 session plus proof path | Owner phone verification succeeds through accepted proof path; support cannot bypass this gate. | Stay in `owner_verification_pending`; UI offers retry and support. |
| Tenant launch profile | `tenant_launch_profile` snapshot | Single pilot tenant, one outlet, active hardware declarations recorded; future POS/store-billing declarations are recorded only if reopened. | Reject completion with field errors. |
| Tenant creation | V2-006 tenant/outlet references | Provisional tenant and one outlet persisted exactly once. | Stay in `tenant_creation_pending`; job replay may retry without duplicate side effects. |
| Audit/legal basis | V2-006 audit record | Required audit rows and legal-basis fields are written before state advance. | Fail closed with no state advance. |
| Idempotency | V2-004 shared `idempotency_record` | Opaque `Idempotency-Key` accepted with server canonical `request_hash`, or matching completed response replayed. | Reject missing key or V2-004 `idempotency.key_reuse` conflict. |

## Hardware Requirement Predicate

`hardware_required = true` when any current condition is true:

- Tenant declares a hardware-managed scanner, scale, receipt printer, label printer, cash drawer, or customer display.
- V2-017 Act 2 store setup declares hardware-managed store-edge readiness.
- Future only: a later accepted spec/ADR reopens POSNext/store-billing and explicitly declares POSNext/store-billing hardware readiness as an Act 0 gate for that tenant.

`hardware_required = false` for the current BYO ERP pilot path when the tenant does not declare hardware-managed devices and no active downstream spec requires store-edge readiness. POSNext/store-billing wording alone must not make `hardware_required=true` until a later accepted spec/ADR reopens that scope and records it in `tenant_launch_profile`.

## State Machine

| From | To | Allowed when | Rollback/enforcement |
|---|---|---|---|
| `not_started` | `documents_pending` | Merchant actor starts Act 0. | Audit start event; no tenant created yet. |
| `documents_pending` | `network_pending` | Documents gate passes. | Failed audit write blocks transition. |
| `network_pending` | `owner_verification_pending` | Network gate passes. | UI can retry network gate. |
| `owner_verification_pending` | `tenant_creation_pending` | Owner verification gate passes. | Support exception cannot bypass this gate. |
| `tenant_creation_pending` | `tenant_created` | Provisional tenant and one outlet are persisted once. | Job replay uses idempotency to prevent duplicate tenant/outlet. |
| `tenant_created` | `hardware_pending` | Hardware is required and no accepted pass exists. | Fail closed; Act 1 handoff blocked. |
| `tenant_created` | `ready_for_act1` | Hardware is not required and all non-hardware gates passed. | Product/platform acceptance for non-hardware path must be recorded. |
| `hardware_pending` | `ready_for_act1` | Accepted V2-009 hardware result is `passed`, or active valid support exception exists. | If due to support exception, downstream launch remains blockable until hardware passes. |
| `hardware_pending` | `hardware_failed` | Accepted V2-009 result is `failed` or `incomplete`. | UI shows retry and support path. |
| `hardware_failed` | `hardware_pending` | Rerun requested with fresh nonce/challenge. | Prior evidence retained; new nonce required. |
| `hardware_pending` | `cancelled` | Authorized case cancellation before Act 1 handoff. | Tenant/outlet stays provisional; audit cancellation. |
| `ready_for_act1` | `blocked_downstream` | Support deferral expires before accepted hardware pass. | V2-006 sets `hardware_preflight_status=expired_deferred`, emits expiry event, and V2-017/V2-023 block active hardware/store-edge launch. Future POS/store-billing launch is blocked only if reopened. |

Forbidden transitions:

- `tenant_created -> ready_for_act1` for a hardware-required tenant without `passed` or active `deferred_by_support`.
- Any browser-submitted hardware result.
- Any support exception that bypasses owner phone verification.
- Any support exception with `expires_at > starts_at + 7 days`.
- Any state advance when audit, idempotency, feature-flag, authz, signature, nonce, or tenant-isolation checks fail.

## User Interface States

| State | Merchant-visible behavior | Recovery action |
|---|---|---|
| `documents_pending` | Show required document acknowledgement step and current save status. | Continue after acknowledgement. |
| `network_pending` | Explain that connectivity must be checked before setup can continue. | Retry check; contact support if repeated failure. |
| `owner_verification_pending` | Explain that owner verification is required. | Retry approved proof channel; support cannot bypass verification. |
| `tenant_creation_pending` | Explain setup is being created and may be retried safely. | Automatic retry or support case. |
| `hardware_pending` | Explain hardware/store-edge readiness is required for this pilot path. | Start/retry V2-009 preflight or contact support. |
| `hardware_failed` | Show failed device categories without exposing secrets or raw hardware identifiers. | Rerun with fresh nonce after fixing device issue. |
| `ready_for_act1` | Show Act 0 complete and next step available. | Continue to Act 1. |
| `cancelled` | Show that onboarding was cancelled by support before handoff. | Start a new case/session if allowed. |
| `blocked_downstream` | Explain that hardware deferral expired and launch is blocked until hardware passes or a new approved exception exists. | Run hardware preflight or request new support review. |

## Roles And Permissions

| Operation | Actor | Required capability/scope | Additional controls |
|---|---|---|---|
| Start/complete own Act 0 | Merchant owner/operator | Authenticated merchant session bound to tenant setup | Tenant isolation, idempotency, audit. |
| Submit hardware profile | V2-009 edge gateway | Accepted gateway identity, signed or mTLS-bound evidence, unused nonce | No browser origin; version allowlist; tenant/session/outlet match. |
| Apply support exception | Support staff plus approvers | `onboarding.preflight.assist` | Case ID, fresh step-up, phone hash binding, two-person production approval, fraud checks, audit. |
| Read case-scoped session | Support staff | `onboarding.preflight.read_case` | Case ID and legal basis required; redacted view only. |
| Cancel case before Act 1 handoff | Support staff | `onboarding.preflight.cancel_case` | Case ID, reason code, audit, no cancellation after Act 1 handoff unless downstream owner accepts rollback. |
| Replay failed job | Support/SRE | `onboarding.preflight.job_replay` | Same idempotency key lineage; no duplicate tenant/event side effects. |
| Read audit evidence | Security/support/legal | `onboarding.preflight.audit.read` | Case/legal basis, redacted view, access audit. |
| Rollout/rollback flags | SRE/release owner | Release-admin permission plus product approval | Change ticket, audit, monitoring watch, kill-switch procedure. |

## Feature Flags

| Flag | Owner | Default | Effect |
|---|---|---|---|
| `onboarding.act0.enabled` | V2-006 owner | disabled | Allows new Act 0 starts for allowlisted tenants. |
| `onboarding.act0.self_serve_otp_enabled` | V2-006/V2-026 owners | disabled | Allows production self-serve OTP only on approved proof channels. |
| `onboarding.act0.hardware_preflight_required` | V2-006/V2-009 owners | enforced | Requires hardware pass or active support deferral before Act 1 handoff. |
| `onboarding.act0.support_assisted_exceptions_enabled` | V2-006/support owners | disabled | Allows time-bound support exceptions for allowlisted pilot cases. |

Security, audit, idempotency, tenant isolation, OTP proof, risk, and hardware signature checks cannot be disabled by feature flags.

## API Contracts

All V2-006 APIs require HTTPS, authenticated actor identity, tenant isolation, request correlation ID, redacted structured logging, and audit writes for state-changing or support/audit-read operations.

### Common Error Schema

```json
{
  "error": {
    "code": "STRING_ENUM",
    "message": "Safe user/support readable message",
    "request_id": "req_...",
    "field_errors": [
      {
        "field": "tenant_launch_profile.pos_enabled",
        "code": "REQUIRED"
      }
    ]
  }
}
```

Common statuses:

- `400 BAD_REQUEST`: malformed JSON or missing required fields.
- `401 UNAUTHENTICATED`: no valid actor/session/gateway identity.
- `403 FORBIDDEN`: actor lacks capability, tenant access, case access, or approved gateway identity.
- `404 NOT_FOUND`: session, tenant, outlet, or case not found within the actor boundary.
- `409 CONFLICT`: state version mismatch, idempotency conflict, nonce replay, duplicate tenant side effect, or invalid state transition.
- `422 UNPROCESSABLE_ENTITY`: valid payload that fails gate requirements, hardware schema validation, signature validation, or tenant/session match.
- `429 RATE_LIMITED`: support exception or retry rate limit exceeded.
- `500 INTERNAL`: unexpected service error; no state advance unless transaction commits.

### POST /v1/onboarding/preflight/complete

Purpose: advance Act 0 through non-hardware gates and determine whether the session reaches `hardware_pending`, `hardware_failed`, `ready_for_act1`, or remains at the current pending state.

Producer: V2-006 web/mobile onboarding client.

Consumer/owner: V2-006 onboarding service.

Auth: authenticated merchant owner/operator for the tenant setup.

Headers:

- `Idempotency-Key`: required for every state-changing call.
- `If-Match-State-Version`: required after session creation.

Request schema:

```json
{
  "preflight_session_id": "uuid",
  "tenant_id": "uuid-or-null-before-creation",
  "outlet_id": "uuid-or-null-before-creation",
  "tenant_launch_profile": {
    "pilot_scope": "single_tenant_single_outlet",
    "pos_enabled": true,
    "store_billing_or_posnext": true,
    "declared_hardware": ["receipt_printer", "scanner"],
    "non_hardware_path_approval_id": "string-or-null"
  },
  "gate_results": {
    "documents_acknowledged": {
      "accepted": true,
      "accepted_at": "timestamp"
    },
    "network_checked": {
      "passed": true,
      "checked_at": "timestamp"
    },
    "owner_verified": {
      "passed": true,
      "proof_id": "string",
      "phone_hash_binding": "string"
    }
  }
}
```

Success response `200 OK` or `201 CREATED`:

```json
{
  "preflight_session_id": "uuid",
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "state": "hardware_pending",
  "hardware_required": true,
  "hardware_preflight_status": "pending",
  "next_action": "run_hardware_preflight",
  "state_version": 4
}
```

Error behavior:

- Missing non-hardware gate returns `422 NON_HARDWARE_GATE_INCOMPLETE` and preserves state.
- Hardware-required tenant without pass/deferral returns success only if state becomes `hardware_pending`.
- Non-hardware path without product/platform approval returns `422 NON_HARDWARE_PATH_NOT_APPROVED`.
- Duplicate tenant creation attempt with same idempotency key returns original tenant/outlet IDs.

### PUT /v1/tenants/{tenant_id}/hardware-profile

Purpose: accept signed V2-009 hardware profile and evidence for an open Act 0 session.

Producer: V2-009 edge gateway evidence producer.

Consumer/owner: V2-006 onboarding service.

Auth: accepted gateway identity with signature or mTLS-equivalent binding to tenant, outlet, session, edge device, nonce, and canonical body hash.

Headers:

- `Idempotency-Key`: required.
- `X-Preflight-Nonce`: required and single-use.
- `X-Edge-Device-Id`: required.
- `X-Evidence-Signature` or mTLS-equivalent proof: required.

Request schema:

```json
{
  "contract_version": "v2-009-preflight-accepted-version",
  "preflight_session_id": "uuid",
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "edge_device_id": "string",
  "canonical_body_hash": "sha256:...",
  "readiness": {
    "api_reachability_60s": "passed",
    "gateway_identity": "passed"
  },
  "device_tests": [
    {
      "device_id": "string",
      "device_type": "receipt_printer",
      "result": "passed",
      "tested_at": "timestamp",
      "evidence_hash": "sha256:..."
    }
  ],
  "redacted_profile": {
    "models": ["redacted-model-family"],
    "serials": ["redacted-or-hashed"],
    "firmware_versions": ["redacted-or-major-version"]
  },
  "overall_result": "passed",
  "submitted_at": "timestamp"
}
```

Success response `200 OK`:

```json
{
  "hardware_profile_id": "uuid",
  "preflight_session_id": "uuid",
  "state": "ready_for_act1",
  "hardware_preflight_status": "passed",
  "state_version": 7
}
```

Error behavior:

- Invalid signature/body hash returns `422 HARDWARE_EVIDENCE_INVALID` and writes an audit denial.
- Browser-origin or merchant-client submissions return `403 HARDWARE_SUBMISSION_FORBIDDEN`.
- Nonce replay returns `409 NONCE_REPLAYED`.
- Tenant/session/outlet mismatch returns `422 HARDWARE_SESSION_MISMATCH`.
- Unsupported contract version returns `422 HARDWARE_CONTRACT_VERSION_UNSUPPORTED`.
- Failed or incomplete device tests may be accepted as evidence but transition the session to `hardware_failed`.

### POST /v1/onboarding/preflight/sessions/{id}/support-exceptions

Purpose: apply a time-bound support deferral for hardware evidence without bypassing owner verification.

Producer: support/admin console.

Consumer/owner: V2-006 onboarding service.

Auth: support actor with `onboarding.preflight.assist`, fresh target-bound step-up, case access, and production two-person approval when environment is production.

Headers:

- `Idempotency-Key`: required.
- `If-Match-State-Version`: required.

Request schema:

```json
{
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "case_id": "CASE-123",
  "reason_code": "temporary_gateway_issue",
  "requested_expires_at": "timestamp",
  "step_up_token_id": "string",
  "phone_hash_binding": "string",
  "approval_actor_ids": ["uuid", "uuid"],
  "support_note": "redacted support note"
}
```

Success response `201 CREATED`:

```json
{
  "support_exception_id": "uuid",
  "preflight_session_id": "uuid",
  "state": "ready_for_act1",
  "hardware_preflight_status": "deferred_by_support",
  "expires_at": "timestamp",
  "state_version": 8
}
```

Error behavior:

- Owner verification incomplete returns `422 OWNER_VERIFICATION_REQUIRED`.
- Expiry longer than seven days returns `422 SUPPORT_EXCEPTION_TTL_EXCEEDED`.
- Missing two-person production approval returns `403 SUPPORT_APPROVAL_REQUIRED`.
- Missing case ID or legal basis returns `422 CASE_REQUIRED`.
- Feature flag disabled returns `403 SUPPORT_EXCEPTIONS_DISABLED`.
- Rate-limit or anomaly denial returns `429 SUPPORT_EXCEPTION_RATE_LIMITED`.

### Support Read, Cancel, Audit Read, And Job Replay

These operations may be implemented as support/admin endpoints or console actions, but the contract is mandatory:

| Operation | Required inputs | Success behavior | Denial behavior |
|---|---|---|---|
| Case read | `preflight_session_id`, `case_id`, actor with `onboarding.preflight.read_case` | Return redacted session state, gate statuses, hardware status, and safe next actions. | `403` without case access/legal basis; audit denial. |
| Cancel case | `preflight_session_id`, `case_id`, reason, state version, actor with `onboarding.preflight.cancel_case` | If before Act 1 handoff, transition to `cancelled`, emit event, audit. | `409` after Act 1 handoff unless downstream owner accepts rollback. |
| Audit read | `preflight_session_id`, `case_id` or legal basis, actor with `onboarding.preflight.audit.read` | Return redacted audit evidence; write audit-read record. | `403` without legal basis; no raw phone or secrets ever returned. |
| Job replay | `preflight_session_id`, failed job id, actor with `onboarding.preflight.job_replay` | Retry idempotent failed job; no duplicate tenant/event side effects. | `409` if replay would duplicate tenant/outlet or violate state machine. |

## Events

All events use `event_version: 1`, include `event_id`, `occurred_at`, `producer: "v2-006-onboarding-preflight"`, `tenant_id`, `outlet_id`, `preflight_session_id`, `state`, `hardware_required`, `hardware_preflight_status`, `actor_type`, `actor_id_or_hash`, `request_id`, `correlation_id`, and `privacy_classification`. Events must not include raw phone numbers, secrets, raw serial numbers, or unredacted hardware payloads.

| Event | Producer | Consumers | Required additional payload | Error/privacy behavior |
|---|---|---|---|---|
| `onboarding.preflight.started` | V2-006 | Analytics, support dashboard, audit | `merchant_actor_id`, `entry_surface` | Emit after session start audit commit. |
| `onboarding.preflight.documents_acknowledged` | V2-006 | Analytics, audit | `accepted_at` | No document content in event. |
| `onboarding.preflight.network_checked` | V2-006 | Analytics, support dashboard | `result`, `failure_code` | Low-cardinality failure code only. |
| `onboarding.preflight.owner_verified` | V2-006 | Analytics, audit, support dashboard | `proof_id`, `phone_hash_binding` | Hash only; no raw phone. |
| `onboarding.preflight.tenant_created` | V2-006 | V2-017, V2-023, analytics, audit | `tenant_id`, `outlet_id`, `tenant_launch_profile_hash` | Profile details remain in source table, not event. |
| `onboarding.preflight.hardware_profile_recorded.v1` | V2-006 | V2-017, V2-023, analytics, support dashboard | `hardware_profile_id`, `contract_version`, `overall_result`, `device_test_summary`, `evidence_hashes` | Redacted summary only. |
| `onboarding.preflight.completed.v1` | V2-006 | V2-017, V2-023, analytics, support dashboard | `completion_path`: `hardware_passed`, `hardware_not_required`, or `support_deferred` | Support-deferred completion must include `support_exception_id`. |
| `onboarding.preflight.support_exception_applied` | V2-006 | Analytics, support dashboard, fraud monitor, audit | `support_exception_id`, `case_id_hash`, `reason_code`, `expires_at` | Case ID hashed for analytics. |
| `onboarding.preflight.support_exception_expired` | V2-006 expiry worker | V2-017, V2-023, analytics, support dashboard, fraud monitor | `support_exception_id`, `expired_at` | Triggers downstream block. |
| `onboarding.preflight.support_exception_revoked` | V2-006/support console | V2-017, V2-023, analytics, support dashboard, fraud monitor | `support_exception_id`, `revocation_reason` | Triggers downstream block if no hardware pass. |
| `onboarding.preflight.cancelled` | V2-006/support console | Analytics, support dashboard, audit | `case_id_hash`, `reason_code` | No state advance after cancel. |
| `onboarding.preflight.job_replayed` | V2-006/support console | Analytics, support dashboard, audit | `job_id`, `replay_result` | No duplicate side-effect events. |
| `onboarding.preflight.blocked_downstream` | V2-006 expiry worker | V2-017, V2-023, analytics, support dashboard | `blocked_reason`, `support_exception_id` | Required when deferral expires after handoff. |

Event delivery:

- Producer owns schema validation and emits only after the source-of-truth transaction commits.
- Consumers must treat events as notifications and read V2-006 source state before irreversible action.
- Duplicate events are deduped by `event_id`; consumers must tolerate at-least-once delivery.
- Event payloads are tenant-scoped and subject to the privacy constraints in this spec.

## Analytics, Metrics, Dashboards, And Alerts

Metrics owner: V2-006 engineering owner until BD-V2-006-01 assigns a named owner.

Allowed metric labels: `environment`, `result`, `state`, `gate`, `hardware_required`, `hardware_preflight_status`, `device_type`, `failure_code`, `exception_status`, `completion_path`, and `dependency`. Labels must not include tenant ID, outlet ID, actor ID, case ID, phone hash, edge device ID, serial number, idempotency key, or raw error text.

| Metric | Type | Producer | Labels | Alert/SLO use |
|---|---|---|---|---|
| `onboarding_preflight_sessions_started_total` | counter | V2-006 | `environment` | Funnel baseline. |
| `onboarding_preflight_gate_completed_total` | counter | V2-006 | `gate`, `result`, `failure_code` | Detect non-hardware gate failures. |
| `onboarding_preflight_completion_total` | counter | V2-006 | `completion_path`, `hardware_required` | Production success KPI. |
| `onboarding_preflight_state_transition_total` | counter | V2-006 | `state`, `result` | State machine health. |
| `onboarding_preflight_api_latency_seconds` | histogram | V2-006 | `route`, `result` | API SLO. |
| `onboarding_preflight_api_errors_total` | counter | V2-006 | `route`, `error_code` | Page on sustained errors. |
| `onboarding_preflight_hardware_evidence_total` | counter | V2-006 | `result`, `device_type`, `failure_code` | Hardware evidence health. |
| `onboarding_preflight_support_exception_total` | counter | V2-006 | `reason_code`, `exception_status` | Fraud/support anomaly detection. |
| `onboarding_preflight_deferral_expired_total` | counter | V2-006 expiry worker | `exception_status` | Downstream block health. |
| `onboarding_preflight_denied_security_total` | counter | V2-006 | `error_code` | Security monitoring. |
| `onboarding_preflight_audit_read_total` | counter | V2-006 | `actor_type`, `result` | Privacy access monitoring. |

Dashboards:

- Act 0 funnel: started, gate completion, tenant created, hardware pending/failed, ready_for_act1, cancelled, blocked_downstream.
- Hardware evidence: evidence submissions, failure codes, unsupported contract versions, nonce replay denials, invalid signatures, browser-submission denials.
- Support exceptions: active, expired, revoked, completion path, reason codes, approver denials, rate-limit denials.
- API health: latency, error rate, idempotency conflicts, state-version conflicts.
- Privacy/audit: audit reads, denied audit reads, redaction failures, access-review queue.

Alert thresholds:

- Page SRE when `onboarding_preflight_api_errors_total` for any V2-006 route exceeds 2% of requests for 10 minutes in production.
- Page SRE when p95 `onboarding_preflight_api_latency_seconds` exceeds 2 seconds for 15 minutes in production.
- Page support/SRE when hardware evidence invalid-signature or nonce-replay denials exceed 5 per hour for a pilot tenant.
- Page support operations when any active support exception expires within 24 hours and no accepted hardware pass exists.
- Page security/privacy when redaction failure count is greater than zero or an audit read occurs without case/legal basis.
- Block rollout when `hardware_failed` or `blocked_downstream` states exceed the pilot threshold accepted in the release checklist.

## Support, Fraud, And Admin Operations

Support exception workflow:

1. Support opens an existing case and confirms owner verification is already passed.
2. Support selects an allowed reason code and requests expiry no later than seven days.
3. Staff actor completes fresh target-bound step-up.
4. Production requires two distinct eligible approvers.
5. Production support access uses case-scoped, masked default views with approved reason codes, approver eligibility, access audit, incident communication path, and expiry or review date from BD-V2-006-05.
6. V2-006 writes support exception, audit record, analytics event, and fraud-monitor signal in one transaction.
7. V2-006 sets `hardware_preflight_status=deferred_by_support` and may move to `ready_for_act1`.
8. Expiry worker marks the exception expired, emits expiry/block events, and sets downstream launch block when no hardware pass exists.

Fraud/abuse controls:

- Rate-limit support exceptions per tenant/session/staff actor.
- Deny repeated support exceptions after anomaly thresholds defined by support/security owners in the release checklist.
- Require revocation path for mistaken or abusive exceptions.
- Include reason-code analytics and daily exception review during pilot.
- Deny exception creation when support actor is also an approver.
- Deny exception creation when phone hash binding does not match the verified owner proof.

Debugging runbook requirements:

- Support view must show current session state, gate statuses, hardware status, support exception status, next safe action, and redacted denial reason.
- SRE runbook must include how to find request ID, event ID, audit ID, idempotency decision, state version, evidence hash, and downstream block state.
- Support and SRE must never need raw phone numbers, secrets, raw serial numbers, or unredacted hardware payloads to debug Act 0.

## Security And Privacy

Privacy classifications:

- For Indian Data Principals, V2-006 uses the notified DPDP Act and Rules as the privacy readiness baseline; commencement phase-in timing cannot be used to mark this spec production-ready.
- Phone hashes, proof IDs, hardware profiles, support cases, idempotency records, audit evidence, case IDs, actor IDs, phone hash bindings, and related logs or diagnostics are personal data or personal-data-derived operational evidence when linkable to a Data Principal, device, account, tenant, outlet, support case, or provider transaction.
- Hashing, tokenization, and redaction reduce exposure but are not anonymization unless the privacy owner records irreversible unlinkability evidence.
- Hardware profiles are sensitive tenant/store-edge data and must be redacted before storage in events, logs, dashboards, and support views.
- Audit evidence is restricted and requires case/legal basis for access.

Controls:

- Tenant isolation is enforced on every API, event consumer, support view, and audit read.
- Hardware evidence accepts only gateway identity bound to tenant, outlet, session, edge device, nonce, and canonical body hash.
- Browser-origin hardware submissions are forbidden.
- Raw phone numbers, secrets, private keys, full raw serial numbers, credentials, and unredacted hardware payloads are never emitted to logs, analytics, or events.
- Support audit reads require `onboarding.preflight.audit.read`, case/legal basis, redaction, and an audit-read record.
- Step-up tokens for support exceptions are single-use, target-bound, short TTL, and fail closed if registry, provider, audit, or DB proof is unavailable.
- Retention and deletion must follow BD-V2-006-04 before production enablement.
- No V2-006 production data flow may enable without an approved purpose/basis, notice, rights, complaint, withdrawal, retention, deletion/export, legal-hold, processor-deletion, backup-deletion, and verification row in the shared privacy/security schedule.
- Security safeguards and breach-response evidence must cover encryption, least privilege, audit logging, monitoring, backups, key/secret handling, vulnerability handling, access review, Data Protection Board notification path, Data Principal notification path, evidence preservation, and processor coordination before production enablement.

Public-source-backed privacy evidence defaults:

- Act 0 notice/consent evidence must record purpose, personal-data categories, clear affirmative consent or applicable lawful basis, withdrawal path, rights path, complaint/grievance path, notice version, locale, actor, timestamp, and audit id.
- Retention/deletion evidence must prove the purpose-end or withdrawal trigger, law-required retention exception if any, processor deletion instruction, backup deletion behavior, legal-hold handling, and verification artifact before production enablement.
- Processor/vendor evidence must include a register row for every OTP, support, analytics, hosting, messaging, payment, crash, device-farm, and storage processor that can touch V2-006 data, with contract/DPA status, data classes, retention/deletion support, breach cooperation, region/transfer posture, owner, and review date.
- Grievance and escalation evidence must name the operational contact or DPO/contact role shown to Data Principals, SLA, escalation owner, support case path, and audit query proving requests and responses are tracked.
- These defaults do not close BD-V2-006-01, BD-V2-006-04, BD-V2-006-05, or BD-V2-006-06; named owners, legal approval, rosters, and executable smoke artifacts remain external evidence.

## Rollout, Rollback, Monitoring, And Support

Rollout procedure:

1. Keep all V2-006 flags disabled by default.
2. Close all `BLOCKED DECISION` gates and attach evidence to the release checklist.
3. Enable `onboarding.act0.enabled` in non-production and run contract, integration, privacy, analytics, and rollback verification.
4. Enable production for exactly one pilot tenant and one outlet on the allowlist.
5. Keep `onboarding.act0.support_assisted_exceptions_enabled` disabled until support roster, case workflow, two-person approval, fraud review, and expiry worker evidence are accepted.
6. Keep `onboarding.act0.self_serve_otp_enabled` disabled until V2-026 proof path is accepted.
7. Watch dashboards for at least one pilot business day before expanding the allowlist.

Kill switch and rollback:

- Disable `onboarding.act0.enabled` to stop new starts.
- Disable `onboarding.act0.support_assisted_exceptions_enabled` to stop new support deferrals.
- Existing sessions in pending states remain readable and recoverable; no direct data deletion is allowed.
- Sessions before Act 1 handoff may be cancelled through the case-scoped cancellation operation.
- Active support exceptions may be revoked; if no hardware pass exists, V2-006 emits block events and V2-017/V2-023 block downstream launch.
- Rollback must preserve audit records, idempotency decisions, and event history.
- Product, support, and SRE owners must review pilot tenant state before re-enabling flags.

Hardware lab evidence format:

| Evidence field | Required threshold |
|---|---|
| `contract_version` | Accepted version on V2-006 compatibility allowlist. |
| Gateway identity | Signature or mTLS-equivalent identity verifies against tenant, outlet, session, edge device, and nonce. |
| API reachability | `/edge/v1/readiness` demonstrates 60-second API reachability evidence. |
| Receipt printer, if declared | V2-009 device test returns `passed` with evidence hash. |
| Scanner HID decode, if declared | V2-009 device test returns `passed` with evidence hash. |
| Scale/display/other hardware, if declared | V2-009 device test returns `passed` with evidence hash. |
| Redaction | Evidence includes redacted model/profile data and no raw secrets. |
| Replay protection | Reusing the nonce fails with `409 NONCE_REPLAYED`. |

Smoke requirements:

- Start an Act 0 session for the pilot tenant and verify `onboarding.preflight.started`.
- Complete documents, network, owner verification, and tenant creation gates exactly once with idempotency replay.
- Verify hardware-declared tenant without V2-009 evidence remains `hardware_pending`.
- Submit failed printer/scanner evidence and verify `hardware_failed` plus support-safe UI recovery.
- Submit passed V2-009 evidence and verify `ready_for_act1`, `hardware_preflight_status=passed`, event emission, and V2-017/V2-023 handoff.
- Apply, expire, and revoke a support exception in non-production and verify downstream block events.
- Disable flags and verify rollback behavior for new starts and support exceptions.

Executable command names and CI job IDs are blocked by BD-V2-006-06 because they are not knowable from the allowed inputs.

## Acceptance Criteria

Functional:

- Act 0 can start, acknowledge documents, pass/fail network check, pass/fail owner verification, create one provisional tenant and one outlet, and present deterministic UI states for every pending/failure/completion state.
- `ready_for_act1` is impossible until all non-hardware gates pass.
- A hardware-declared tenant without accepted V2-009 evidence stays `hardware_pending`.
- A current BYO ERP tenant with no hardware-managed device declaration can reach `ready_for_act1` when all non-hardware gates pass; future POSNext/store-billing readiness may block only if reopened by a later accepted spec/ADR and recorded in `tenant_launch_profile`.
- A V2-009 failed or incomplete printer/scanner/device result moves the session to `hardware_failed` and blocks Act 1.
- A V2-009 passed result moves the session to `ready_for_act1`.
- Support deferral can move a hardware-required session to `ready_for_act1` only while active and valid, and only after owner verification.
- Support-deferral expiry after handoff sets `expired_deferred`/`blocked_downstream`, emits events, and requires V2-017/V2-023 to block active hardware/store-edge launch until hardware passes or a new approved exception exists. Future POS/store-billing launch remains blocked only if reopened.
- Case-scoped cancellation before Act 1 handoff transitions to `cancelled` and emits `onboarding.preflight.cancelled`.
- Job replay retries failed Act 0 jobs without duplicate tenant, outlet, audit, or event side effects.
- Audit reads return redacted evidence and write audit-read records.

API/security:

- Every mutating API requires auth, tenant isolation, idempotency key, state-version enforcement where applicable, audit write, and structured error behavior.
- Hardware result signature, payload digest, nonce replay, tenant mismatch, outlet mismatch, session mismatch, unsupported contract version, and browser-submitted payload tests are denied.
- Support exception tests prove max seven-day expiry, feature-flag enforcement, fresh step-up, two-person production approval, case requirement, phone hash binding, audit write, fraud signal, revocation, and no OTP bypass.
- Missing audit, provider, registry, DB proof, or step-up proof fails closed.

Analytics/operations:

- All events validate against the event schema and include required privacy-safe fields.
- Metrics use only the allowed low-cardinality label list.
- Dashboards exist for funnel, hardware evidence, support exceptions, API health, and privacy/audit.
- Alerts fire at the thresholds listed in this spec.
- Rollout and rollback evidence is captured before expanding beyond the single pilot tenant/outlet.

## Test Plan

Data/source-of-truth tests:

- State enum migration includes all states and rejects unknown states.
- State transition tests cover every allowed and forbidden transition.
- Hardware evidence persistence verifies version allowlist, nonce uniqueness, signature/body-hash validation, redaction, and retained evidence hashes.
- Support exception persistence verifies max TTL, active/expired/revoked states, approver distinctness, phone hash binding, and expiry worker behavior.
- Tenant/outlet topology test proves one provisional tenant and one outlet are created exactly once.

API tests:

- Contract tests for all V2-006 APIs validate request schemas, success schemas, error schemas, status codes, idempotency, state-version conflicts, and authz denial.
- Endpoint-to-capability matrix tests verify every role in the roles/permissions table.
- Browser-origin hardware submission is denied.
- Duplicate `Idempotency-Key` with matching V2-004 canonical `request_hash` replays the stored response; key reuse with a non-matching canonical hash returns V2-004 `idempotency.key_reuse`.

Integration tests:

- V2-009 passed/failed/incomplete evidence drives `ready_for_act1` or `hardware_failed`.
- V2-017/V2-023 consume completed, expired, revoked, and blocked-downstream events and enforce launch blocking.
- Support exception expiry after `ready_for_act1` blocks downstream launch when no hardware pass exists.

Observability and rollout tests:

- Metrics emit with only allowed labels.
- Events validate schemas and dedupe on `event_id`.
- Dashboards load the required panels.
- Alert rules trigger in synthetic error, latency, nonce replay, expiring deferral, and redaction-failure scenarios.
- Rollback disables new starts and new support exceptions while preserving reads and audit.

Privacy tests:

- Logs, events, dashboards, and support views never expose raw phone numbers, secrets, credentials, raw serial numbers, or unredacted hardware payloads.
- Audit reads require legal basis/case ID and write audit-read records.
- Retention/deletion behavior cannot ship until BD-V2-006-04 is closed.

## BLOCKED DECISIONS

### BD-V2-006-01 - Named Accountable Owners

Owner: product leadership and engineering leadership.

Required decision: name the accountable product owner, engineering owner, security/privacy owner, support operations owner, and SRE/on-call owner for V2-006.

Engineering gate: no implementation work starts and no rollout checklist is accepted until owners are named in this spec or in the release checklist.

### BD-V2-006-02 - Accepted V2-009 Contract Version

Owner: V2-006 engineering owner and V2-009 engineering owner.

Required decision: identify the accepted V2-009 preflight contract version, signature or mTLS-equivalent mechanism, nonce format, evidence schema version, and compatibility matrix.

Engineering gate: V2-006 hardware-profile ingestion and tests cannot be marked complete until the accepted V2-009 version is recorded.

### BD-V2-006-03 - Foundation Evidence Acceptance

Owner: platform foundation owners and V2-006 engineering owner.

Required decision: provide accepted evidence references for V2-004, V2-048, V2-050, V2-051, V2-052, and V2-041 foundations used by V2-006.

Engineering gate: production enablement remains no-go until foundation evidence and owner sign-offs are attached.

### BD-V2-006-04 - Retention And Legal Basis Schedule

Owner: security/privacy owner and legal/compliance owner.

Required decision: approve the shared `privacy_security_retention_and_redaction_approval_packet` for phone hashes, proof IDs, hardware profiles, support cases, idempotency records, audit evidence, and any linked operational logs or diagnostics. The packet must map each data class to purpose/basis, notice and rights path, retention period, erasure trigger, export eligibility, deletion eligibility, legal-hold exception, backup deletion behavior, processor deletion behavior, access-review cadence, redaction expectation, owner role, approval scope, expiry or review date, and verification command.

Engineering gate: production enablement is blocked until retention/deletion/export/redaction tests are derived from the approved schedule and linked to evidence; missing rows keep the affected flow blocked rather than retained indefinitely.

### BD-V2-006-05 - Named Support And SRE Roster

Owner: support operations owner and SRE/on-call owner.

Required decision: name store-hours support coverage, escalation targets, SRE on-call handoff, case-scoped support access rules, masked default fields, reason codes, approver eligibility, immutable audit events, incident communication path, and expiry or review date for the pilot.

Engineering gate: support-assisted exceptions, raw evidence review, and production pilot flags remain disabled until the roster, escalation schedule, access model, and review cadence are accepted.

### BD-V2-006-06 - Executable Smoke Commands And CI Jobs

Owner: V2-006 engineering owner and release owner.

Required decision: provide actual repository command names, CI job IDs, environment names, and release checklist links for the smoke requirements in this spec.

Engineering gate: pilot launch cannot be approved until the smoke commands are executable and their outputs are attached to the V2-023 go/no-go evidence.

### BD-V2-006-07 - Pilot Expansion Threshold

Owner: product owner and SRE/on-call owner.

Required decision: define the numeric pilot expansion/block threshold for `hardware_failed` and `blocked_downstream` rates beyond the single pilot tenant/outlet.

Engineering gate: no expansion beyond the first pilot tenant/outlet until this threshold is accepted.

## Final Readiness

V2-006 is no longer an addendum and now contains the required Act 0 contract surfaces, but it is not implementation-ready or production-ready until all `BLOCKED DECISION` gates are closed. The default production posture is no-go, with all state-changing onboarding/provisioning default-off until tenant launch profile, gate transitions, activation/rollback behavior, dependency evidence, support escalation, and V2-023 go/no-go handoff are concrete.
