spec_id: V2-027
title: V2-027 Resolved Spec: DPDP Erasure Pipeline and Data Portability
contract_status: Limited implementation-ready for plan_only and dry_run only
production_enablement_status: Blocked until BLOCKED DECISION items are closed
source_v2_spec: specs_v2/V2-027-dpdp-erasure-pipeline-and-data-portability.md
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-027.repair.json
generated_at: 2026-06-15
official_source_access_date: 2026-06-16
official_sources_used:
  - source: https://www.meity.gov.in/static/uploads/2024/06/2bf1f0e9f04e6fb4f8fef35e82c42aa5.pdf
    access_date: 2026-06-16
  - source: https://www.meity.gov.in/static/uploads/2025/11/53450e6e5dc0bfa85ebd78686cadad39.pdf
    access_date: 2026-06-16
  - source: https://egazette.gov.in/WriteReadData/2025/267647.pdf
    access_date: 2026-06-16
  - source: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/acts/2017_CGST_act/active/chapter8/section36_v1.00.html
    access_date: 2026-06-16

# V2-027 Resolved Spec: DPDP Erasure Pipeline and Data Portability

generated_at: 2026-06-15
spec_id: V2-027

## Status

Implementation contract status: limited implementation-ready for `plan_only` and `dry_run` only, behind default-off flags, strict local/CI fakes for step-up and retention, and no production legal claims.

Production enablement status: blocked. Customer-facing production self-service erasure/export, support-on-behalf erasure, `sandbox_execute` outside synthetic/internal test tenants, `production_execute`, production destructive execution, and production DPDP claims remain disabled until every BLOCKED DECISION and production gate in this spec is closed with dated evidence.

This spec is not production-ready. It defines the engineering contract, source-of-truth model, APIs, events, state machines, audit, support, monitoring, test coverage, and rollout gates required before production can be considered.

## Owner

Primary implementation owner: privacy/compliance engineering owner with Identity/Security, Platform API, SRE, DPO workflow, Support Operations, Analytics, and Data Platform owners.

Production approval owners required before enablement: named DPO/compliance owner, named DPO deputy, privacy/legal counsel, finance/legal owner for retention exceptions, security owner, SRE owner, support hours owner, escalation recipient, and launch readiness owner. Names and approval dates are production-blocking and must be captured in `privacy_production_gate_snapshot`.

## Summary

V2-027 defines Zapna's privacy request orchestration for customer erasure and baseline export-before-erasure. It includes self-service intake, fresh identity proof, step-up action registration, retention classification, legal-hold checks, delete/anonymize/pseudonymize/redact/retain decisions, dry-run execution planning, vendor redaction requests, secure export delivery, manifests, audit, DPO approvals, observability, tests, and rollout gates.

The resolved contract separates non-destructive engineering readiness from production enablement. Engineering may implement schema, API contracts, workers, manifests, events, analytics, and test fakes for `plan_only` and `dry_run`. Destructive execution and production-facing claims are blocked until legal, DPO, retention, storage, notification, support, owner roster, runbook, recovery drill, and launch evidence is signed.

## Problem

The prior readiness state conflated production legal gates with implementation readiness. It also left deterministic gaps for DPO/admin APIs, data model ownership, production gate snapshots, retention/action matrices, export-before-erasure behavior, legal-hold/fraud collisions, event analytics, runbooks, and `production_execute` transitions.

The old unsafe behavior remains forbidden: bearer signed export links, access-token-only step-up, ad hoc table deletion, Redis-only alert dedupe, inconsistent target counts, raw phone blocklists, unmanifested provider deletion, provider callback trust without server-owned mapping, and support/admin access to export contents.

## Goals

- Build privacy request schema, APIs, workers, manifests, permissions, audit, tests, events, analytics, and observability behind disabled flags.
- Require fresh target-bound step-up for erasure request, export request, export download, DPO approval, and job replay.
- Provide execution modes `plan_only`, `dry_run`, `sandbox_execute`, and `production_execute`, while allowing implementation readiness only for `plan_only` and `dry_run`.
- Forbid raw bearer export/download links in every customer, support, provider, audit, log, metric, trace, event, fixture, notification, and generated-client example.
- Resolve every target through a registry entry, retention decision, legal-hold check, and source query fingerprint before mutation.
- Execute only explicit actions: `delete`, `anonymize`, `pseudonymize`, `redact_in_place`, `retain_minimal_until`, `sealed_retain_until`, `provider_redaction_requested`, `blocked_by_legal_hold`, or `manual_dpo_review`.
- Produce deterministic manifests for planning, dry-run, execution, export packaging, vendor redaction, legal holds, reconciliation, and integrity checks.
- Define source of truth, consent/legal basis capture, retention, deletion, auditability, admin/support access, tenant isolation, state machines, user communications, degraded behavior, rollback, monitoring, and test coverage.

## Non-Goals

- No production customer-facing DPDP launch in this repair.
- No legal advice or final legal interpretation.
- No full V2-053 customer access/export product replacement.
- No V2-061 tenant/offboarding export.
- No support/operator/admin access to export contents outside a separately approved sealed evidence process.
- No broad RLS bypass, role-string-only authorization, or provider-dashboard-as-truth behavior.
- No restoration of erased PII after destructive execution.
- No production support-on-behalf erasure until the BLOCKED DECISION on support authority is closed.

## Users and Personas

- Customer/data principal requesting own erasure or export.
- DPO/compliance operator reviewing retention conflicts, failed steps, export exceptions, approval queues, legal-hold release, and non-download escalations.
- Support agent creating a DPO ticket and reading safe status/instructions only.
- Platform privacy admin managing registry, policy snapshot links, and approval workflow under two-person controls.
- Privacy worker service principal executing one tenant and one request at a time.
- SRE/security responder handling DLQ, manifest integrity, storage, redaction, queue-drain, and SLA alerts without viewing export contents.
- Analytics owner consuming privacy-safe operational events and dashboards without raw PII or high-cardinality identifiers.

## Dependencies and Gates

Hard upstream for limited implementation:

- V2-004 for API hosting, tenant context, RLS, idempotency, error envelope, and generated-client discipline.
- V2-026 for final DPDP step-up action registry. Until it lands, local/CI fakes must enforce action, freshness, expiry, target binding, single use, and negative tests.
- V2-048 for flags and safe-disable behavior.
- V2-050 for route/versioning/generated-client discipline.
- V2-051 for event schema registration. Local event contracts in this spec are authoritative until the registry imports them.

Production enablement gates:

- V2-011 notification templates and no-bearer validation.
- V2-029 privacy artifact KMS/Object Lock/lifecycle proof.
- V2-030 DPO/admin approval workflow.
- V2-042 support/DPO ticket routing and PII-scrubbed notes.
- V2-052 approved retention/legal-hold/legal-basis matrix.
- V2-023 launch gate evidence.
- A dated `privacy_production_gate_snapshot` row with every owner, approval, artifact, drill, and effective-date communication field present.

## Source of Truth and Trust Boundaries

| Area | Source of truth | Read path | Write path | Failure behavior |
|---|---|---|---|---|
| Privacy request lifecycle | `privacy_request` | Customer same-subject API, DPO case-scoped API, support safe-status API | Customer intake, DPO/admin actions, workers with row claims | Missing row, tenant mismatch, or stale version returns safe 404/409 and audits denial. |
| Target registry | `privacy_target_registry` | Worker registry loader and DPO detail summary | Two-person admin registry migration only | Unknown target class pauses in `paused_dpo_review`; never deletes. |
| Retention/legal basis | `privacy_retention_decision` plus V2-052 policy snapshot id | Worker, DPO detail, safe status reason | Planning worker only, then DPO approval for exceptions | Policy unavailable, stale, ambiguous, or unapproved means `manual_dpo_review`. |
| Legal hold | `privacy_legal_hold_match` plus V2-052 hold source | Worker recheck at plan, dry-run, and before step execution | Legal-hold matcher and DPO resume workflow | Active/new hold sets `blocked_by_legal_hold`; stale plan invalidated. |
| Export artifact | `privacy_export_artifact` metadata and storage object hash | Authenticated stream broker only | Export package worker and GC worker | Artifact storage unavailable pauses request; no URL returned. |
| Download authority | `privacy_download_session` | Stream broker validates session, auth session, device/session binding, artifact hash | Customer download-session route; DPO replacement route | Replay, expiry, or mismatch denied and audited. |
| Vendor redaction | `privacy_vendor_redaction_event` | Worker reconciliation and DPO detail | Adapter worker and authenticated callback handler | Unconfirmed or divergent provider state blocks completion. |
| Audit | Append-only privacy audit stream and manifest rows | DPO/SRE case-scoped safe audit views | Every route, worker, denial, approval, and state change | Audit write failure fails closed before state change. |
| Production gate | `privacy_production_gate_snapshot` | Release gate, workers, API create validation | Launch readiness workflow only | Missing/changed/incomplete snapshot rejects `production_execute`. |

Provider dashboards, callback payloads, storage URLs, support notes, analytics dashboards, caches, logs, and metrics are never source of truth for privacy state.

## Consent, Legal Basis, Retention, and Deletion Rules

- A customer erasure or export request records `request_basis_code=principal_request` and captures explicit confirmation text, step-up proof id, request hash, subject user id, tenant id, locale, and timestamp.
- Retention overrides use explicit basis codes only: `tax_invoice_retention`, `payment_dispute_retention`, `fraud_prevention_retention`, `chargeback_retention`, `return_window_retention`, `support_dispute_retention`, `security_audit_retention`, `legal_hold`, or `manual_dpo_review_required`.
- These basis codes are engineering identifiers, not legal advice. Production cannot enable until V2-052 and privacy/legal approve the code list and retention windows.
- Every retained target must store `retain_until`, `basis_code`, `policy_snapshot_id`, `decision_owner`, and `safe_reason_code`. If any value is missing, the action is `manual_dpo_review`.
- Conservative default authority: until a named DPO/legal approval record replaces it, the user decision recorded in `PRIVACY-RETENTION-DEFAULTS.research_patch.json` is the interim engineering authority for building schema, jobs, classifiers, manifests, dry-run plans, delete/redact/export simulations, and review queues behind disabled production/destructive flags.
- Conservative default evidence fields: every V2-027 target decision and manifest must carry `purpose`, `data_category`, `legal_basis_code`, `consent_state`, `retention_class`, `ttl_rule`, `retain_until`, `deletion_or_redaction_behavior`, `export_behavior`, `support_admin_visibility`, `grievance_contact_route`, `processor_vendor_register_ref`, and `audit_id`. Missing or contradictory evidence sets `selected_action=manual_dpo_review`.
- `delete` is allowed only for targets whose registry row says destructive deletion is safe, no legal hold matches, no retention basis applies, the plan is fresh, and the step has DPO approval when required.
- `anonymize` is allowed only when Zapna cannot reasonably relink the value through hashes, keys, cases, provider references, table joins, logs, or export manifests.
- `pseudonymize` remains personal data for retention, audit, access control, and export purposes.
- `sealed_retain_until` moves required evidence to sealed storage with narrow access, object hash, KMS key id, and retain-until date; hot-table PII must still be redacted where the target registry permits.
- Deletion is irreversible after a step reaches `succeeded`. Rollback can pause, revoke grants, drain queues, replay incomplete steps, or mark divergence for DPO review; it must not recreate erased PII.

Conservative default class handling for buildability:

| Default class | Buildable behavior | Production/destructive behavior |
|---|---|---|
| `dpdp_request_and_consent_evidence` | Capture notice, consent/lawful-basis state, request proof, grievance/contact route, processor/vendor register ref, and audit id; dry-run redaction only. | Retention TTL, production minimization, and legal copy require V2-052/DPO approval. |
| `privacy_generated_export_artifact` | Package through authenticated broker, default 72-hour linked-erasure TTL for limited implementation, then simulated delete/proof. | Production artifact TTL, non-download handling, replacement limits, and copy remain blocked. |
| `financial_invoice_payment_evidence` | Classify and retain-minimal in plans when GST/payment/refund/chargeback/tax dependency is detected; redact hot-table PII in dry-run where safe. | Any physical delete, live legal-hold enforcement, or final retain-until date requires validated source bindings and V2-052 finance/legal approval. |
| `security_audit_log` | Plan one-year security/audit log minimum where DPDP Rules security-log defaults apply; store safe hashes/counts only. | Production WORM, Object Lock, and alert routing require V2-052/V2-029/SRE evidence. |
| `ambiguous_hold_tax_payment_dependency` | Fail closed to `paused_dpo_review` with safe reason and evidence gap fields; do not block implementation of schemas, dry-run jobs, exports, or queues. | Destructive execution remains disabled until DPO/legal/finance resolve the dependency. |

## User Journeys

1. Self-service erasure in limited implementation:
   - Customer or synthetic user completes fresh `dpdp_erasure_request` step-up.
   - API creates `privacy_request` in `plan_only` or `dry_run` only unless a stricter test gate explicitly allows synthetic `sandbox_execute`.
   - Worker computes target registry matches, retention decisions, legal-hold matches, and manifests.
   - `dry_run` never mutates real customer data. It returns `would_*` results and safe counts only.

2. Export before erasure:
   - Customer requests linked export with `dpdp_export_request`.
   - Export artifact is built before irreversible actions.
   - Notification states only that export is ready and requires sign-in.
   - Customer authenticates, completes fresh `dpdp_export_download` step-up, creates a one-time download session, and streams through an authenticated endpoint.
   - The erasure request remains `awaiting_linked_export` until a successful download is recorded, the artifact expires and DPO records non-download handling, or the customer cancels before processing.

3. Retention, legal-hold, or dispute conflict:
   - Worker calls retention classification and legal-hold/dispute matchers.
   - Ambiguous, unapproved, held, fraud, chargeback, return, payment dispute, or support-dispute classes enter `paused_dpo_review` or `paused_legal_hold`.
   - Customer status shows safe reason codes only; support sees instructions only.

4. Vendor redaction:
   - Adapter sends provider-specific redaction/deletion request with server-owned tenant mapping and idempotency hash.
   - Provider callback is authenticated, replay-checked, mapped to the server ledger, retried, reconciled, and reflected in the manifest.
   - Request cannot complete until confirmed, legally retained, or DPO-reviewed.

5. Lost phone or unavailable device binding:
   - Customer cannot continue a destructive or download action with only possession of a notification or stale session.
   - If the normal step-up factor is unavailable, support may create a DPO ticket with safe notes. Support cannot approve erasure, view exports, or bypass step-up.
   - DPO may approve an identity-recovery route only after the BLOCKED DECISION on recovery evidence and support authority is closed; until then the request is paused with safe customer copy.

## Functional Requirements

- FR-001: Canonical erasure intake is `POST /v1/users/me/privacy/erasure-requests`; `DELETE /v1/users/me` is only a compatibility alias with identical controls.
- FR-002: Baseline export route is `POST /v1/users/me/privacy/export-requests`; V2-053 may supersede content packaging but not secure delivery semantics.
- FR-003: Every mutating route requires `Idempotency-Key`, current auth, fresh target-bound step-up, V2-004 `idempotency_record` replay/fingerprint handling, and audit write before state change. Request and correlation ids are optional client inputs, generated when absent, returned in responses, and excluded from idempotency scope and fingerprinting.
- FR-004: Customer self-service production flags default false until all production gates pass.
- FR-005: `privacy_request.execution_mode` is selected at request creation and immutable after creation.
- FR-006: `production_execute` is accepted only on new request creation with a complete immutable gate snapshot; it cannot be reached by promoting `plan_only`, `dry_run`, or `sandbox_execute`.
- FR-007: Workers must create `privacy_retention_decision` rows before any target mutation.
- FR-008: Retention policy unavailable, unapproved, ambiguous, stale, or missing means pause/DPO review, not delete.
- FR-009: Legal holds pause delete, purge, redaction that would destroy held evidence, object lifecycle delete, and provider redaction where applicable.
- FR-010: Export artifacts cannot expose raw object keys, signed URLs, passphrases, or grant tokens to clients, providers, support, logs, events, metrics, or notifications.
- FR-011: Download requires `dpdp_export_download` step-up and one-time `privacy_download_session` bound to tenant, subject, request, artifact, auth session, and device binding where available.
- FR-012: Server-side storage fetch URLs may exist only internally with TTL <= 60 seconds and must never be returned to clients or providers.
- FR-013: Manifests must include source query fingerprint, code version, policy snapshot, target key, row counts, selected action, legal basis, object hash, and result without raw exported data.
- FR-014: Vendor adapters must derive provider tenant/account from server-owned mappings, never from request or callback payload alone.
- FR-015: Completed erasure is irreversible. Rollback may pause new work, drain queues, revoke grants, and replay incomplete steps only.
- FR-016: Phone locks store no raw phone; use KMS-peppered deterministic lookup hash plus Argon2id slow verification hash.
- FR-017: DPO/admin/internal routes must use the route contracts in this spec, including capabilities, case scope, reason capture, fresh staff step-up, two-person approval where specified, and safe error envelopes.
- FR-018: Fraud, chargeback, return, payment dispute, and support-dispute matches must produce retention decisions and cannot be treated as generic edge cases.
- FR-019: Metrics and analytics must use the event schemas and metric label allowlist in this spec; high-cardinality identifiers and raw PII are forbidden.
- FR-020: User communications must be status-only, no-link/no-token, locale-aware, and approved before production.
- FR-021: A GST, payment, tax, legal-hold, provider, or dispute dependency that cannot be deterministically classified with the conservative defaults routes only the affected record/class to DPO review and does not block implementation of request schema, dry-run plans, export packaging, delete/redact simulations, or queue mechanics.

## Non-Functional Requirements

- Intake API p95 <= 700 ms excluding step-up challenge time.
- Status API p95 <= 300 ms for customer and DPO list/detail.
- Packaging is async and streamed; no synchronous full archive generation in request/response.
- Workers process one tenant per job execution and reload tenant/request rows server-side.
- Logs, traces, metrics labels, audit rows, manifests, events, support notes, and notification payloads must exclude raw phone, email, address, OTP, access token, step-up token, signed URL, grant token, passphrase, archive key, object key, provider secret, raw support body, and raw export content.
- Metrics labels are low-cardinality and contain no tenant/customer/request IDs.
- Dry-run must produce the same target list, retention decisions, legal-hold decisions, row counts, and manifests as execution would, except mutation result fields are `would_*`.
- Every route and worker must fail closed when audit, policy, step-up, RLS, provider mapping, storage proof, or manifest write is unavailable.

## Domain Invariants

- A privacy request belongs to exactly one tenant and one subject user.
- Tenant id and subject user id are loaded server-side; clients cannot provide cross-tenant or alternate-subject targets.
- Retention decisions precede destructive actions.
- Legal hold and statutory retention override immediate delete but do not permit unnecessary PII to stay in hot tables.
- Export is a disclosure event and requires fresh proof at download time.
- Notification possession is never authorization.
- If Zapna can relink a value through a hash, key, case, provider reference, or table join, it is not anonymous.
- Manifests are evidence artifacts, not raw data dumps.
- Provider dashboards and callbacks are not source of truth.
- Feature flags may pause intake/workers/downloads but cannot hide existing audit, status, legal hold, manifest, or recovery records.
- Support can create tickets and read safe status only unless a production-approved two-person support-on-behalf workflow exists.

## Data Model Contract

All tables include `created_at`, `updated_at`, `tenant_id`, append-only audit references, and RLS scoped by tenant. Cross-tenant DPO/SRE access is only through case-bound security-definer views/functions that write audit rows and return safe fields.

| Table | Required columns | Indexes and uniqueness | RLS and audit retention |
|---|---|---|---|
| `privacy_request` | `id`, `tenant_id`, `subject_user_id`, `request_type` enum `erasure/export/linked_export`, `status`, `execution_mode`, `production_gate_snapshot_id`, `linked_export_request_id`, `requested_by_actor_type`, `requested_by_actor_id`, `step_up_proof_id`, `confirmation_hash`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `policy_snapshot_id`, `plan_version`, `stale_after_policy_version`, `export_wait_deadline_at`, `cancelled_before_processing_at`, `completed_at` | Primary business identity `(tenant_id,id)`, support lookup index `(tenant_id,idempotency_record_ref_hash)`, index `(tenant_id,subject_user_id,status)`, index `(status,export_wait_deadline_at)` | Customer same subject can read safe status. DPO/support use case-scoped views. Audit metadata retained per V2-052; production blocked if retention not approved. |
| `privacy_contact_snapshot` | `id`, `tenant_id`, `privacy_request_id`, `subject_user_id`, `contact_channel`, `contact_hash`, `locale`, `notification_allowed`, `snapshot_reason` | Unique `(tenant_id,privacy_request_id,contact_channel)`, index `(tenant_id,subject_user_id)` | No raw phone/email. Used only for status notifications and audit proof. |
| `privacy_target_registry` | `target_key`, `target_class`, `owner_service`, `source_table_or_adapter`, `tenant_column`, `subject_column`, `source_query_fingerprint`, `default_action`, `redaction_profile`, `export_renderer`, `handler_version`, `requires_dpo_approval`, `supports_dry_run`, `enabled_from_policy_snapshot_id`, `disabled_at` | Primary key `(target_key,handler_version)`, unique active `(target_key)`, index `(target_class,default_action)` | Admin registry updates require two-person migration approval and audit. Unknown target key blocks execution. |
| `privacy_retention_decision` | `id`, `tenant_id`, `privacy_request_id`, `target_key`, `target_ref_hash`, `target_class`, `purpose`, `data_category`, `retention_class`, `selected_action`, `basis_code`, `legal_basis_code`, `consent_state`, `ttl_rule`, `policy_snapshot_id`, `retain_until`, `sealed_storage_required`, `legal_hold_match_id`, `deletion_or_redaction_behavior`, `export_behavior`, `support_admin_visibility`, `grievance_contact_route`, `processor_vendor_register_ref`, `decision_source`, `decision_owner_actor_id`, `audit_id`, `safe_reason_code`, `decision_hash` | Unique `(tenant_id,privacy_request_id,target_key,target_ref_hash)`, index `(tenant_id,privacy_request_id,selected_action)`, index `(retain_until)` | Written before steps. DPO can read safe fields and basis; support sees safe reason only. |
| `privacy_erasure_step` | `id`, `tenant_id`, `privacy_request_id`, `retention_decision_id`, `target_key`, `action`, `status` enum `pending/running/succeeded/failed_retryable/failed_terminal/paused`, `attempt_count`, `worker_claim_id`, `dry_run_result`, `mutation_receipt_hash`, `provider_redaction_event_id`, `started_at`, `finished_at`, `replay_approval_id` | Unique `(tenant_id,privacy_request_id,retention_decision_id)`, index `(status,updated_at)`, index `(worker_claim_id)` | No raw data in result. Completed steps are not replayable. Every transition writes audit. |
| `privacy_job_manifest` | `id`, `tenant_id`, `privacy_request_id`, `manifest_kind`, `manifest_version`, `code_version`, `policy_snapshot_id`, `source_query_fingerprint`, `target_counts`, `action_counts`, `object_hash`, `canonical_json_hash`, `storage_object_ref_hash`, `integrity_status`, `signed_at` | Unique `(tenant_id,privacy_request_id,manifest_kind,manifest_version)`, index `(integrity_status)` | Safe manifest only. Storage object ref hash is not a client URL or object key. Manifest retention follows audit retention. |
| `privacy_export_artifact` | `id`, `tenant_id`, `privacy_request_id`, `artifact_status` enum `packaging/ready/expired/destroyed/failed`, `artifact_hash`, `storage_object_ref_hash`, `kms_key_id_hash`, `object_lock_until`, `expires_at`, `download_count`, `replacement_count`, `destroyed_at`, `manifest_id` | Unique `(tenant_id,privacy_request_id,id)`, index `(artifact_status,expires_at)` | Contents accessible only through stream broker after customer step-up. Support/DPO never receive raw content. |
| `privacy_download_session` | `id`, `tenant_id`, `privacy_request_id`, `artifact_id`, `subject_user_id`, `auth_session_hash`, `device_binding_hash`, `step_up_proof_id`, `status` enum `created/streaming/completed/expired/denied`, `expires_at`, `first_byte_at`, `completed_at`, `denial_code` | Unique `(tenant_id,id)`, unique active `(tenant_id,artifact_id,subject_user_id,status)` where status in `created/streaming`, index `(expires_at)` | One-time or bounded resume only. Replay writes denial audit. |
| `privacy_dpo_approval` | `id`, `tenant_id`, `privacy_request_id`, `approval_type`, `decision` enum `approve/deny/needs_more_info`, `reason_code`, `safe_notes_hash`, `approver_actor_id`, `second_approver_actor_id`, `step_up_proof_id`, `applies_to_step_id`, `expires_at` | Unique `(tenant_id,privacy_request_id,approval_type,applies_to_step_id,approver_actor_id)`, index `(approval_type,decision)` | DPO self-approval denied where two-person is required. Notes are scrubbed and hash-referenced. |
| `privacy_alert_state` | `id`, `tenant_id`, `alert_key`, `severity`, `dedupe_hash`, `status`, `first_seen_at`, `last_seen_at`, `last_notified_at`, `owner_team`, `runbook_slug` | Unique `(tenant_id,dedupe_hash)`, index `(severity,status,last_seen_at)` | DB row is dedupe source. Redis may cache only. |
| `privacy_phone_lock` | `id`, `tenant_id`, `subject_user_id`, `phone_lookup_hash`, `phone_slow_hash`, `lock_reason`, `policy_snapshot_id`, `created_by_request_id`, `expires_at` | Unique `(tenant_id,phone_lookup_hash,lock_reason)`, index `(subject_user_id)` | No raw phone. Lookup only through service API. |
| `privacy_vendor_redaction_event` | `id`, `tenant_id`, `privacy_request_id`, `provider`, `provider_tenant_mapping_id`, `provider_object_id_hash`, `adapter_version`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `callback_signature_hash`, `status`, `retry_count`, `next_retry_at`, `reconciled_at`, `dpo_review_id` | Unique business key `(tenant_id,privacy_request_id,provider,provider_object_id_hash,adapter_version)`, index `(status,next_retry_at)`, index `(provider_object_id_hash)` | Provider payload never drives tenant mapping alone. Callback body stored only as scrubbed hash/receipt. The business key prevents duplicate redaction work and is not an HTTP replay substitute. |
| `privacy_legal_hold_match` | `id`, `tenant_id`, `privacy_request_id`, `target_key`, `target_ref_hash`, `hold_source`, `hold_id_hash`, `safe_reason_code`, `matched_at`, `released_at`, `resume_cursor`, `policy_snapshot_id` | Unique `(tenant_id,privacy_request_id,target_key,target_ref_hash,hold_id_hash)`, index `(released_at)` | Active match blocks destructive action. Release requires DPO/legal evidence and audit. |
| `privacy_production_gate_snapshot` | `id`, `snapshot_version`, `created_by_actor_id`, `created_at`, `dpo_owner_name`, `dpo_deputy_name`, `privacy_legal_approver_name`, `finance_legal_owner_name`, `security_owner_name`, `sre_owner_name`, `support_hours_owner_name`, `escalation_recipient_name`, `launch_readiness_owner_name`, `approval_dates`, `retention_policy_snapshot_id`, `step_up_registry_version`, `notification_template_version`, `storage_kms_evidence_hash`, `object_lock_evidence_hash`, `support_runbook_version`, `recovery_drill_evidence_hash`, `customer_copy_version`, `legal_effective_date_copy_version`, `gate_hash`, `sealed` | Unique `(snapshot_version)`, unique `(gate_hash)`, index `(sealed,created_at)` | Immutable once sealed. Any missing field rejects production create. Production workers re-read by id and gate hash before each destructive job. |

## Target Registry and Retention Action Matrix

Each production target must have an explicit `privacy_target_registry` row. The table below is the minimum action matrix for handler implementation; product teams must add concrete table/adapter rows before any real target can execute.

| Target class | Default action | Retention/legal-hold override | Export behavior | Notes |
|---|---|---|---|---|
| `account_profile` | `anonymize` or `redact_in_place` | `blocked_by_legal_hold` or `manual_dpo_review` if identity is linked to open dispute/hold | Include current safe profile fields before erasure | Delete only if no dependent retained records and registry permits. |
| `auth_session_device` | `delete` | `retain_minimal_until` for security audit retention | Export active device/session summary only, no tokens | Session revocation allowed after request creation where policy permits. |
| `contact_phone_email_address` | `redact_in_place` plus `privacy_phone_lock` where needed | `sealed_retain_until` for legal hold/dispute | Export contact values before redaction when allowed | Raw phone/email/address forbidden in manifests/logs. |
| `order_invoice_payment` | `retain_minimal_until` | `sealed_retain_until` for tax, chargeback, refund, return, or legal hold | Export order/payment summary allowed, no raw provider secrets | Hot-table unnecessary PII must be redacted even when invoice/payment record retained. |
| `support_ticket_free_text` | `redact_in_place` | `sealed_retain_until` or `manual_dpo_review` for active support dispute | Export scrubbed ticket metadata and allowed messages | Free text needs strict PII scrub; raw support body forbidden in logs/events. |
| `fraud_chargeback_return_dispute` | `retain_minimal_until` | `sealed_retain_until` or `blocked_by_legal_hold` | Export safe status/reason where legally allowed | This is a first-class retention workflow, not an edge case. |
| `notification_delivery` | `redact_in_place` | `retain_minimal_until` for security/audit proof | Export delivery metadata only | Notification bodies must contain no bearer URL or token. |
| `analytics_event` | `anonymize` or `pseudonymize` | `manual_dpo_review` if event cannot be safely relink-classified | Export only privacy-safe projection | If Zapna can relink hash, classify as pseudonymous. |
| `privacy_audit_manifest` | `retain_minimal_until` | `sealed_retain_until` for legal hold | Export safe audit summary only | Audit/manifest rows are evidence, not raw data dumps. |
| `export_artifact` | `delete` after expiry/destroy | `blocked_by_legal_hold` if artifact is legal evidence | Stream through broker only | Object keys, URLs, passphrases, and grants never exposed. |
| `provider_customer_mapping` | `provider_redaction_requested` plus local `redact_in_place` | `blocked_by_legal_hold` or `manual_dpo_review` | Export provider-safe mapping summary only | Provider redaction completion is required before local completion unless retained/DPO-reviewed. |

Action semantics:

- `delete`: hard delete or irreversible tombstone of the target selected by registry handler; requires no active hold, no retention basis, fresh plan, and audit prewrite.
- `anonymize`: irreversible transform that removes all reasonable Zapna relink paths, including hashes, joins, provider references, and lookup keys.
- `pseudonymize`: replace direct identifiers with scoped pseudonyms while treating the row as personal data for retention/export/access.
- `redact_in_place`: remove or replace PII fields while preserving required operational/legal record.
- `retain_minimal_until`: keep only approved minimal fields until `retain_until`; requeue review before expiry.
- `sealed_retain_until`: move or mark evidence under sealed storage/access and keep hot-table PII minimized.
- `provider_redaction_requested`: create provider event and block completion until confirmed, retained, or DPO-reviewed.
- `blocked_by_legal_hold`: pause destructive/local/provider actions until legal hold release evidence is captured.
- `manual_dpo_review`: pause because policy, ownership, legal basis, handler, or source-of-truth is ambiguous.

## API Contract

All APIs use V2-004 error envelope and V2-050 versioning. Every state-changing route requires `Idempotency-Key` and uses shared `idempotency_record (tenant_id, scope, key)` for replay authority; every response includes a generated `request_id`, `status`, `safe_reason_code` when applicable, and no raw PII/token/link/object key.

Common error envelope:

```json
{
  "error": {
    "code": "privacy_step_up_required",
    "message": "Additional verification is required.",
    "retryable": false,
    "safe_reason_code": "step_up_missing",
    "correlation_id": "server-generated-id"
  }
}
```

Allowed error codes: `privacy_step_up_required`, `privacy_step_up_stale`, `privacy_wrong_subject`, `privacy_cross_tenant_denied`, `privacy_idempotency_conflict`, `privacy_flag_disabled`, `privacy_mode_not_allowed`, `privacy_gate_snapshot_required`, `privacy_gate_snapshot_invalid`, `privacy_policy_unavailable`, `privacy_legal_hold_active`, `privacy_retention_ambiguous`, `privacy_export_not_ready`, `privacy_download_session_expired`, `privacy_download_replay_denied`, `privacy_provider_callback_invalid`, `privacy_provider_mapping_mismatch`, `privacy_manifest_integrity_failed`, `privacy_rate_limited`, `privacy_support_on_behalf_disabled`, `privacy_dpo_approval_required`, `privacy_audit_unavailable`.

### Customer Routes

| Method | Path | Request schema | Response schema | Permissions and errors |
|---|---|---|---|---|
| POST | `/v1/users/me/privacy/erasure-requests` | `confirmation_phrase`, `execution_mode`, optional `linked_export_requested`, optional `client_request_context`; server loads tenant/subject | `request_id`, `status`, `execution_mode`, `linked_export_request_id`, `safe_reason_code`, `next_action` | Requires `privacy.erasure.request_self`, `dpdp_erasure_request`, same subject, flags. `production_execute` rejected without complete gate snapshot. |
| DELETE | `/v1/users/me` | Same as erasure route | Same as erasure route | Compatibility alias only; same handler, audit, errors, and no broader semantics. |
| GET | `/v1/users/me/privacy/erasure-requests/{request_id}` | Path only | `request_id`, `status`, `execution_mode`, safe target counts, safe reason codes, linked export state, no raw manifest | Same subject only. DPO/support use internal routes. Wrong subject/cross tenant returns safe 404/403. |
| POST | `/v1/users/me/privacy/export-requests` | `request_scope` enum `baseline_before_erasure/baseline_export`, optional `linked_erasure_request_id`, `client_request_context` | `request_id`, `status`, `artifact_status`, `expires_at` if ready, no URL | Requires `privacy.export.request_self`, `dpdp_export_request`, same subject. |
| GET | `/v1/users/me/privacy/export-requests/{request_id}` | Path only | `request_id`, `status`, `artifact_status`, `expires_at`, `download_state`, safe manifest summary | No URL/object key. |
| POST | `/v1/users/me/privacy/export-requests/{request_id}/download-sessions` | `artifact_id`, `client_download_context` | `session_id`, `stream_path`, `expires_at`, `resume_allowed` | Requires `dpdp_export_download`, same auth session/device where available. `stream_path` is an authenticated API path, not a bearer grant. |
| GET | `/v1/users/me/privacy/export-requests/{request_id}/download-sessions/{session_id}/stream` | Path and authenticated session only | Stream body with server-controlled headers | Denies query grants. One-time or bounded resume; replay audited. |

### DPO, Admin, Support, and Internal Routes

| Method | Path | Producer/consumer | Request schema | Response schema | Permission checks |
|---|---|---|---|---|---|
| GET | `/v1/internal/privacy/dpo/requests` | DPO UI consumes API | Filters: `status`, `safe_reason_code`, `sla_bucket`, `target_class`, `provider`, `created_before`, pagination | List of safe request summaries, counts, SLA deadline, no export content | `privacy.request.read`, DPO role, case-scope or queue assignment, audit reason. |
| GET | `/v1/internal/privacy/dpo/requests/{request_id}` | DPO UI consumes API | Path and `access_reason_code` | Detail: safe subject hash, statuses, retention decisions, manifests safe fields, vendor ledger summaries, approvals | `privacy.request.read_detail`, fresh staff auth, case scope, audit reason. |
| POST | `/v1/internal/privacy/dpo/requests/{request_id}/approvals` | DPO UI writes approval | `approval_type`, `decision`, `reason_code`, `safe_notes`, optional `applies_to_step_id`, `second_approver_id` | `approval_id`, `request_status`, `approval_state` | `privacy.retention.approve`, `dpdp_dpo_approve`, no self-approval for two-person cases, audit prewrite. |
| POST | `/v1/internal/privacy/dpo/requests/{request_id}/legal-holds/{hold_id}/resume` | DPO/legal resumes held work | `release_evidence_hash`, `reason_code`, `resume_cursor` | `request_status`, resumed target count, skipped target count | `privacy.legal_hold.resume`, fresh staff auth, V2-052 release evidence, two-person when destructive work resumes. |
| POST | `/v1/internal/privacy/dpo/requests/{request_id}/jobs/{step_id}/replay` | DPO/SRE replays failed step | `replay_reason_code`, `expected_step_version`, optional `second_approver_id` | `step_id`, `new_status`, `replay_job_id` | `privacy.job.replay`, `dpdp_job_replay`, completed step denied, destructive replay requires two-person. |
| POST | `/v1/internal/privacy/dpo/requests/{request_id}/exports/{artifact_id}/replacement` | DPO handles lost/expired export | `reason_code`, `customer_contact_ticket_id`, `replacement_scope` | `artifact_id`, `artifact_status`, `customer_next_action` | `privacy.export.replacement`, fresh staff auth, no raw content, replacement count incremented. |
| POST | `/v1/internal/privacy/dpo/requests/{request_id}/cancel-before-processing` | DPO cancels safe pre-processing request | `reason_code` | `request_id`, `status=cancelled_before_processing` | Only before any destructive/provider step. Audit and customer status event required. |
| POST | `/v1/internal/privacy/support/tickets` | Support creates DPO ticket | `subject_lookup`, `safe_issue_type`, `customer_contact_allowed`, `safe_notes` | `ticket_id`, `safe_status`, `instructions` | `privacy.request.create_ticket`, no erasure/export action, notes scrubbed, rate-limited. |
| GET | `/v1/internal/privacy/support/requests/{request_id}/status` | Support reads safe status | Path and reason code | Safe status, next instructions, escalation route | `privacy.support.status_read`, case/ticket scope, no manifests/artifacts/content. |
| GET | `/v1/internal/privacy/admin/target-registry` | Privacy admin reads registry | Filters/pagination | Registry rows excluding secrets | `privacy.registry.read`, staff auth, audit reason. |
| POST | `/v1/internal/privacy/admin/target-registry/changes` | Privacy admin proposes change | `target_key`, `handler_version`, `change_hash`, `reason_code`, `second_approver_id` | `change_id`, `approval_state` | `privacy.registry.write`, two-person, migration-only in production. |
| POST | `/v1/internal/privacy/provider-callbacks/{provider}/redactions` | Provider callback handler writes ledger | Provider signed body; server extracts provider object id and status | `accepted=true`, `callback_event_id` | mTLS/signature, replay nonce, server-owned tenant mapping, idempotency; bad signature/mapping is quarantined and audited. |

Rate limits:

- Customer create routes: per subject/tenant low-volume DPDP limit with safe `privacy_rate_limited` response and no enumeration.
- Download-session create: repeated attempts after success or denial require DPO replacement.
- Support ticket/status: per support actor and subject hash limits; suspicious support-on-behalf attempts generate security event and DPO alert.
- Provider callbacks: per provider mapping limits with replay nonce and idempotency key.

## State Machines

`privacy_request.status` values:

`received`, `planning`, `awaiting_linked_export`, `queued`, `running`, `paused_legal_hold`, `paused_dpo_review`, `failed_retryable`, `failed_terminal`, `completed`, `cancelled_before_processing`.

Request status transitions:

| From | To | Guard |
|---|---|---|
| none | `received` | Valid intake, current auth, step-up, idempotency, flags, audit prewrite. |
| `received` | `planning` | Worker claim acquired for same tenant/request. |
| `planning` | `awaiting_linked_export` | Linked export requested and artifact not successfully downloaded or DPO non-download handling not recorded. |
| `planning` | `queued` | Plan and dry-run manifest complete, no linked export wait, no holds/review. |
| `planning` | `paused_legal_hold` | Active legal hold match. |
| `planning` | `paused_dpo_review` | Ambiguous/unknown policy, target, dispute, provider, or retention basis. |
| `awaiting_linked_export` | `queued` | Successful download recorded, or DPO-approved non-download handling after expiry. |
| `queued` | `running` | Execution mode permits execution and worker revalidates policy/holds/gate snapshot. |
| `running` | `paused_legal_hold` | Hold appears during execution; incomplete steps pause. |
| `running` | `paused_dpo_review` | Provider divergence, manifest mismatch, dispute, stale plan, or approval required. |
| any non-terminal | `failed_retryable` | Retryable worker/storage/provider failure with bounded retry policy. |
| `failed_retryable` | previous safe state | DPO/SRE-approved replay or worker retry succeeds. |
| any non-terminal | `failed_terminal` | Non-retryable corruption, invalid gate, or repeated provider failure requiring terminal DPO decision. |
| `received/planning/awaiting_linked_export` | `cancelled_before_processing` | Customer/DPO cancellation before destructive/provider step. |
| `running/queued/paused_*` | `completed` | Every target step succeeded, retained with basis, legally held, provider-reconciled, and manifest-integrity passed. |

Execution-mode rules:

| Requested mode | Creation guard | Mutations allowed | Production status |
|---|---|---|---|
| `plan_only` | Local/CI/staging flag and step-up | None | Limited implementation-ready. |
| `dry_run` | Local/CI/staging flag and step-up | None; writes dry-run rows/manifests only | Limited implementation-ready. |
| `sandbox_execute` | Synthetic/staging tenant or approved internal DPO case, sandbox flag, no real customer data | Synthetic/internal approved data only | Not part of minimum implementation-ready; blocked for production. |
| `production_execute` | New request only, complete immutable `privacy_production_gate_snapshot`, destructive production flags, DPO/legal/support/SRE gates | Real customer targets according to matrix | Blocked until every BLOCKED DECISION closes. |

There is no transition from `plan_only`, `dry_run`, or `sandbox_execute` to `production_execute`. Production requires a new request created in `production_execute` with the gate snapshot id and gate hash captured at creation. Workers re-read the sealed snapshot before each destructive job and fail closed if it changed, is incomplete, or is missing.

Export state machine:

| State | Transition guard |
|---|---|
| `requested` | Export intake accepted with `dpdp_export_request`. |
| `packaging` | Worker writes manifest and artifact metadata; no URL generated. |
| `ready` | Artifact hash and manifest integrity pass; status-only notification sent. |
| `download_session_created` | Customer completes `dpdp_export_download`; session TTL is 15 minutes for limited implementation. |
| `downloaded` | Stream completes and hash is verified; linked erasure may leave `awaiting_linked_export`. |
| `expired` | Artifact TTL expires. Limited implementation TTL is 72 hours; production TTL is a BLOCKED DECISION. |
| `replacement_requested` | DPO-approved replacement after expiry/lost device/non-download; no automatic replacement. |
| `destroyed` | GC destroys artifact after expiry/retention rules while retaining safe audit/manifest. |

If a linked export is not downloaded before expiry, limited implementation moves the erasure request to `paused_dpo_review`. Production non-download handling, wait duration, customer copy, and whether DPO may proceed without download are BLOCKED DECISION items.

## Background Jobs and Async Work

| Job | Purpose | Mode behavior | Error/degraded behavior |
|---|---|---|---|
| `privacy.plan_request` | Build target plan, retention decisions, legal-hold matches, dispute matches, and plan manifest. | Runs in all modes; fail closed if policy unavailable. | Stale policy or unknown target pauses DPO review. |
| `privacy.dry_run_erasure` | Produce safe counts and `would_*` manifest without mutation. | Required before sandbox or production execution. | Count mismatch or manifest mismatch blocks execution. |
| `privacy.execute_erasure_step` | Execute target action. | Disabled in `plan_only`/`dry_run`; synthetic/internal only in `sandbox_execute`; gated in `production_execute`. | Rechecks hold/policy/gate before step; pauses at boundary on rollback flag. |
| `privacy.export_package` | Build export artifact and manifest. | No bearer links; storage fake allowed in local/CI. | Storage/KMS/Object Lock proof missing blocks production and pauses request. |
| `privacy.secure_download_gc` | Expire sessions and artifacts. | Always safe to run; never deletes request/audit metadata. | Lifecycle divergence pages SRE and pauses new downloads. |
| `privacy.vendor_redaction_request` | Send provider redaction/deletion requests. | Real providers disabled outside approved staging/production; fakes allowed. | Retries with idempotency; divergence enters DPO review. |
| `privacy.vendor_redaction_reconcile` | Reconcile provider events and stale redaction jobs. | Required before completion. | Stuck over 24 hours alerts P1; spoof/replay alerts security. |
| `privacy.legal_hold_resume` | Resume paused target work after hold release. | Requires V2-052 legal-hold release evidence. | Missing release evidence denies replay. |
| `privacy.sla_monitor` | Generate durable P-Reg alerts. | DB `privacy_alert_state` is source of dedupe. | Audit/alert write failure pages SRE and blocks status claim. |
| `privacy.manifest_integrity_check` | Verify manifest and artifact hashes. | Any mismatch blocks completion. | P0 alert, download disabled, DPO/SRE incident required. |

## Permissions Matrix

| Action | Capability | Actors | Step-up | Two-person | Admin/support visibility | Production note |
|---|---|---|---|---|---|---|
| Create own erasure request | `privacy.erasure.request_self` | Customer subject | `dpdp_erasure_request`, TTL 180s, target-bound | No | Support sees safe ticket only | Customer production flag off until gates pass. |
| Create own export request | `privacy.export.request_self` | Customer subject | `dpdp_export_request`, TTL 180s | No | Support sees safe status only | V2-053 may supersede content packaging. |
| Create download session | `privacy.export.download_self` | Customer subject | `dpdp_export_download`, TTL 120s | No | No admin/support export-content access | No bearer links; session bound to artifact/request/session/device. |
| DPO queue read | `privacy.request.read` | DPO/compliance | Staff fresh auth for detail | No | Safe fields plus manifests without raw content | Case/reason required for detail. |
| Support ticket only | `privacy.request.create_ticket` | Support | Support auth | No | Safe status/instructions only | No erasure/export on behalf. |
| Support on-behalf erasure | `privacy.request.create_on_behalf` | Support plus DPO | Staff strong plus customer recovery evidence | Yes | Disabled | BLOCKED DECISION; deny in implementation. |
| Approve retention conflict | `privacy.retention.approve` | DPO plus approver | `dpdp_dpo_approve`, TTL 120s | Yes when full PII retained, destructive override, non-download release, or sealed retain | Safe decision fields only | Production requires named DPO roster. |
| Replay failed step | `privacy.job.replay` | DPO/SRE | `dpdp_job_replay`, TTL 120s | Required for destructive replay | Manifest/step safe fields only | Completed-step replay denied. |
| Read manifests | `privacy.manifest.read` | DPO/SRE case only | Staff fresh auth | Conditional | Safe manifest fields only | Raw data and storage object keys hidden. |
| Destroy export artifact | `privacy.export_artifact.destroy` | System/DPO/SRE | Staff strong for manual | Conditional | Artifact contents never exposed | Audit metadata retained. |
| Change target registry | `privacy.registry.write` | Privacy admin plus approver | Staff strong | Yes | Change hash and safe diff | Production migration-only. |
| Seal production gate snapshot | `privacy.gate_snapshot.seal` | Launch readiness plus approvers | Staff strong | Yes | Gate evidence metadata | Required for `production_execute`; blocked until named owners exist. |

## Security and Privacy

- Privacy-by-default, fail-closed posture.
- Tenant isolation uses RLS on every privacy table plus server-loaded tenant context; clients never supply authoritative tenant or subject.
- Object-level authorization checks `(tenant_id, subject_user_id, request_id, case_scope, capability, step_up_proof_id)` on every read/write path.
- No bearer export/download links.
- No raw object key, passphrase, grant token, or signed URL in any client-visible, support-visible, provider-visible, event, metric, trace, audit, or notification surface.
- No broad admin `BYPASSRLS`; DPO cross-tenant access uses case-bound functions/views and audit.
- Redaction runs at producer, worker, manifest, audit, notification, support, event, metric, and export-render boundaries.
- Strict anonymization: call a value anonymous only when Zapna cannot reasonably relink it. Otherwise classify it as personal or pseudonymous.
- Phone lock uses KMS pepper plus Argon2id slow hash and stores no raw phone.
- Provider redaction secrets are environment-scoped only; callback verification requires mTLS or provider signature, replay nonce, timestamp tolerance, server-owned mapping, and idempotency hash.
- Admin/support access to export contents is prohibited. A separate sealed evidence process must be approved before any exception; absent that approval, APIs must not expose content.
- Audit logs contain actor id, capability, case scope, reason code, route/job, state transition, decision hashes, and safe reason codes; they never contain raw exported content or secrets.

## Fraud, Chargeback, Return, and Support-Dispute Workflow

Fraud, chargeback, return, payment dispute, and support-dispute collisions are retention workflows.

| Conflict source | Detection input | Required action | Completion rule |
|---|---|---|---|
| Fraud investigation | Fraud/dispute matcher returns active case hash | `retain_minimal_until` or `sealed_retain_until`; DPO review if full PII needed | Cannot complete erasure until decision has basis and retain-until or DPO terminal decision. |
| Chargeback/payment dispute | Payment/chargeback active case hash | `retain_minimal_until` for payment/order evidence; redact unrelated PII | Provider/payment records reconciled or retained with basis. |
| Return/refund window | Open return/refund state | `retain_minimal_until` until window/case closes | Replan after expiry or case closure. |
| Support dispute | Active escalated support case hash | `sealed_retain_until` for evidence, redact hot support notes where possible | DPO/support owner records safe reason and release criteria. |
| Unknown dispute matcher state | Matcher unavailable or ambiguous | `manual_dpo_review` | No destructive action until matcher recovers or DPO records basis. |

## User Communications

- Notifications are status-only and must not include URLs, object keys, grants, passphrases, tokens, raw target names, raw provider ids, or raw PII.
- Customer copy must distinguish `received`, `planning`, `awaiting_linked_export`, `paused_legal_hold`, `paused_dpo_review`, `completed`, `failed_retryable`, and `failed_terminal` with safe reason text.
- Export-ready copy says: "Your export is ready. Sign in to continue." It never embeds a link granting access.
- Linked export wait copy in limited implementation says destructive erasure is paused until the export is downloaded or DPO review completes after expiry.
- Lost phone/device copy routes to support/DPO escalation and states that extra verification is required; it must not promise manual approval.
- Support copy shows only safe status, next instruction, escalation owner/team, and prohibited actions.
- Production customer/support/DPO copy, legal effective-date language before Sections 11 to 17 commence on 2027-05-13, export TTL text, and non-download text are BLOCKED DECISION items.

## Observability, Events, Analytics, and Dashboards

Event common fields: `event_id`, `event_name`, `event_version`, `occurred_at`, `producer`, `tenant_id` for internal routing only, `privacy_request_id`, `request_type`, `execution_mode`, `status`, `actor_type`, `safe_reason_code`, `policy_snapshot_id`, `gate_snapshot_id`, `correlation_id`. Public analytics projections must drop `tenant_id`, `privacy_request_id`, actor ids, and any subject/provider ids.

Forbidden event fields: raw phone, email, address, OTP, access token, step-up token, signed URL, grant token, passphrase, archive key, object key, provider secret, raw support body, raw export content, raw provider object id.

| Event name | Version | Producer | Consumers | Required payload additions | Error/privacy behavior |
|---|---|---|---|---|---|
| `privacy.request.created` | 1 | Intake API | DPO queue, audit projection, analytics projection | `request_type`, `execution_mode`, `linked_export_requested` | Emit after audit prewrite; no raw subject fields. |
| `privacy.request.status_changed` | 1 | API/workers | DPO/support status, analytics, alerts | `from_status`, `to_status`, `safe_reason_code` | Missing event blocks user-visible status update in production. |
| `privacy.plan.completed` | 1 | `privacy.plan_request` | DPO queue, dry-run worker, dashboard | `target_class_counts`, `action_counts`, `manifest_id` | Counts only; no target refs. |
| `privacy.retention_conflict.detected` | 1 | Planning worker | DPO queue, alerts | `target_class`, `basis_code`, `safe_reason_code` | No raw case/provider ids. |
| `privacy.export.packaged` | 1 | Export worker | Notification orchestrator, dashboard | `artifact_id`, `artifact_status`, `expires_at`, `manifest_id` | Artifact id is internal only; notification receives status only. |
| `privacy.download_session.created` | 1 | Customer API | Audit, dashboard | `session_status`, `expires_in_seconds`, `resume_allowed` | No stream token or URL grant. |
| `privacy.download.completed` | 1 | Stream broker | Erasure coordinator, dashboard | `artifact_id`, `byte_count_bucket`, `integrity_status` | Bucketed size only in analytics. |
| `privacy.download.denied` | 1 | Stream broker | Security, dashboard | `denial_code`, `attempt_count_bucket` | No enumeration details. |
| `privacy.erasure_step.completed` | 1 | Step worker | DPO queue, completion guard, dashboard | `target_class`, `action`, `step_status`, `attempt_count_bucket` | No target id. |
| `privacy.dpo_approval.recorded` | 1 | DPO API | Audit, worker coordinator | `approval_type`, `decision`, `two_person_required` | Safe notes stored as hash only. |
| `privacy.vendor_redaction.requested` | 1 | Provider adapter | Reconciler, dashboard | `provider`, `adapter_version`, `target_class` | Provider object id hashed only in ledger, not analytics. |
| `privacy.vendor_redaction.reconciled` | 1 | Reconciler/callback | Completion guard, dashboard | `provider`, `provider_status`, `reconciled` | Spoof/replay emits security event, not success. |
| `privacy.support_escalation.created` | 1 | Support API/DPO API | DPO queue, support dashboard | `safe_issue_type`, `escalation_team`, `sla_bucket` | Support notes scrubbed before event. |
| `privacy.gate_snapshot.sealed` | 1 | Launch readiness workflow | Release gate, audit | `snapshot_version`, `gate_hash`, `approval_count` | No personal data. |
| `privacy.rollback_pause.activated` | 1 | Flag/runbook action | Workers, SRE, DPO queue | `pause_scope`, `reason_code`, `queue_depth_bucket` | Pauses intake/workers/downloads according to scope. |

Metrics:

- Counters: `privacy_requests_total`, `privacy_request_state_transitions_total`, `privacy_download_sessions_total`, `privacy_download_denied_total`, `privacy_bearer_url_blocked_total`, `privacy_manifest_integrity_failures_total`, `privacy_vendor_redaction_failures_total`, `privacy_job_dlq_total`, `privacy_support_escalations_total`, `privacy_gate_denials_total`.
- Histograms/gauges: `privacy_erasure_step_duration_seconds`, `privacy_dpo_approval_pending_seconds`, `privacy_export_artifact_bytes_bucketed`, `privacy_sla_seconds_until_deadline`, `privacy_queue_depth`, `privacy_vendor_redaction_age_seconds`, `privacy_rollback_queue_drain_seconds`.
- Allowed labels only: `env`, `region`, `request_type`, `execution_mode`, `status`, `from_status`, `to_status`, `target_class`, `action`, `provider`, `safe_reason_code`, `error_code`, `severity`, `pause_scope`, `sla_bucket`.
- Forbidden labels: tenant id, user id, request id, artifact id, session id, provider object id, phone/email/address, order id, support ticket id, raw reason text.

Dashboard panels:

- Intake funnel: created -> planned -> awaiting export -> queued -> completed/paused/failed.
- Export funnel: requested -> packaged -> ready -> session created -> downloaded -> expired/replacement.
- Erasure execution: step durations by target class/action, retry counts, failed terminal.
- DPO operations: pending approvals, retention conflicts, non-download reviews, legal holds, support escalations.
- Vendor reconciliation: requested, confirmed, stale > 24h, mapping mismatches, callback denials.
- Security/privacy: bearer URL blocked, forbidden-field scanner failures, cross-tenant denials, suspicious support attempts.
- Rollback/recovery: pause scope, queue depth, queue drain time, stuck jobs, manifest integrity failures.

Alerts:

- P0: manifest integrity failure.
- P0: raw bearer export URL detected.
- P0: erasure SLA breach for non-legally-paused production request.
- P0: audit write unavailable on a state-changing route.
- P1: request <= 7 days from internal deadline and non-terminal.
- P1: vendor redaction failure older than 24 hours.
- P1: queue drain exceeds 30 minutes during rollback/pause.
- P1: provider callback mapping mismatch or replay spike.
- P2: DPO approval pending over 2 business days.

Production alert routing requires the named SRE owner, support hours owner, DPO owner/deputy, and escalation recipient in the sealed gate snapshot.

## Failure Modes, Rollback, and Degraded Behavior

| Failure | Expected behavior |
|---|---|
| Retention policy unavailable/stale | Pause in `paused_dpo_review`; no deletion; emit `privacy.retention_conflict.detected`. |
| Legal hold begins during planning/dry-run/execution | Invalidate stale plan, write `privacy_legal_hold_match`, pause incomplete steps, and require DPO/legal resume. |
| Stale or missing step-up | Deny with safe problem code and audit denial. |
| Bearer URL detected | Block build/release; P0 alert in staging/production; fail affected test fixture. |
| Vendor callback spoof/replay/mapping mismatch | Quarantine callback, audit denial, alert security/DPO, do not update success state. |
| Vendor redaction failure/stuck job | Retry with idempotency; stale > 24h P1; DPO review before terminal completion. |
| Manifest hash mismatch | Disable download/completion, P0 alert, incident runbook. |
| Download session replay | Deny and audit; no second download except DPO-reviewed replacement. |
| Lost phone/device | Pause destructive/download action; support creates ticket; DPO recovery path blocked until approved. |
| Artifact storage/KMS/Object Lock unavailable | Pause export packaging/download; no fallback bearer link; production blocked. |
| Audit unavailable | Fail closed before state change; P0/P1 according to environment. |
| Rollback during execution | Activate pause flag, stop intake/download/session creation as scoped, let running step finish only if atomic and safer than abort, preserve audit/manifests, drain queues, replay only incomplete DPO-approved steps. |
| Partial destructive completion | Do not restore erased PII; compute divergence manifest, pause remaining steps, DPO/SRE incident, customer safe status. |

Emergency stop scopes:

- `intake_only`: rejects new create routes; status remains readable.
- `download_only`: rejects new download sessions and streams; artifact metadata/status remains readable.
- `workers_non_destructive`: pauses planning/dry-run/package jobs.
- `workers_destructive`: pauses execute/provider-redaction jobs at step boundaries.
- `all_privacy_mutations`: rejects all state-changing privacy routes except safe status and incident audit.

Manual replay requires `privacy.job.replay`, fresh step-up, current step version, non-completed status, replay reason, and two-person approval for destructive/provider steps. Recovery drills must prove queue drain < 30 minutes for non-destructive queues and document RTO/RPO before production.

## UI/UX Requirements

V2-027 owns backend/API states. Consuming UI specs must support:

- Customer privacy status with irreversible-action copy, confirmation phrase, retention notices, and no displayed download URL.
- Export ready state with authenticated download button only.
- DPO queue filters for SLA risk, legal hold, failed target, DPO approval, vendor redaction failure, dry-run result, non-download review, and support ticket.
- Support view that shows ticket/status/instructions only and never artifact contents, links, manifests with target refs, or raw PII.
- Lost phone/device flow that creates support/DPO escalation without promising approval.

## Testing Plan

- Unit: request and export state transitions, immutable execution mode, `production_execute` creation guard, retention decision selection, target action matrix, strict anonymization classification, phone lock hashing, notification URL/token rejection, manifest hash/signature, error envelope safety.
- API contract: customer, DPO, admin, support, provider-callback, and stream routes with exact request/response schemas, generated-client examples, error codes, idempotency, and no forbidden fields.
- Integration: RLS and `withTenant`; intake/session revocation; legal-hold pause/resume; dispute matcher pause; dry-run counts; export artifact with no signed URL column; vendor ledgers; storage lifecycle; gate snapshot sealing.
- Permission: same subject allowed; wrong customer denied; cross-tenant denied; stale step-up denied; support-on-behalf disabled; DPO self-approval denied; bearer URL possession denied; case-scope missing denied; admin registry two-person required.
- Race/concurrency: legal hold begins during planning, dry-run, queued execution, and provider redaction; stale-plan invalidation; policy snapshot changes; concurrent DPO approvals; duplicate idempotency keys.
- Identity recovery: lost phone/device and unavailable device binding positive/negative tests; support can create ticket only; DPO recovery path denied until production decision is approved.
- Abuse/rate limit: repeated export/download, session replay, enumeration attempts, suspicious support-on-behalf attempts, provider callback replay/spoofing, tenant-mapping mismatch.
- Provider: provider-specific redaction schema, signature/mTLS validation, idempotency, replay nonce, reconciliation expected outputs, stale > 24h alert, provider divergence DPO pause.
- Recovery: rollback pause scopes, queue-drain thresholds, RTO/RPO evidence, partial destructive completion, manifest corruption, artifact lifecycle divergence, incomplete-step replay.
- E2E: export-before-erasure, non-download expiry -> DPO review, dry-run, sandbox synthetic execution, retained statutory records, legal-hold pause/resume, provider redaction failure/replay, rollback/pause drill.
- Contract: V2-051 events in this spec, V2-026 step-up registry/fakes, V2-048 flags, V2-052 classification response/fake, V2-011 notification fixtures, V2-029 storage evidence fake.
- Migration: expand-only tables, RLS policies, indexes, unique constraints, dry-run backfill of legacy export history without re-exposing signed URLs, registry migration two-person audit.
- Observability: safe log scan, forbidden event/metric label scan, no forbidden PII fields, alert firing, dashboard panels, runbook smoke, on-call routing proof.
- Production gate: denial when any gate snapshot field is missing, approval when complete in staging fake, immutability after sealing, worker re-read/gate hash mismatch denial.

## Acceptance Criteria

- AC-001: Implementation supports `plan_only` and `dry_run` without mutating real customer data.
- AC-002: No DPDP route, notification, support note, audit row, event, log, fixture, provider payload, or generated-client example can produce a bearer export/download link.
- AC-003: Fresh target-bound step-up is required for erasure request, export request, export download, DPO approval, and job replay.
- AC-004: Erasure worker cannot mutate a target without registry row, retention decision, legal-hold check, policy snapshot, audit prewrite, and manifest write.
- AC-005: Ambiguous/unapproved retention classes, unknown targets, stale policies, and unavailable matchers pause for DPO review.
- AC-006: Vendor redaction jobs are authenticated, ledgered, idempotent, retryable, reconcilable, spoof-resistant, and completion-blocking until resolved.
- AC-007: Every plan, dry-run, execution, export, vendor redaction, legal-hold, reconciliation, and integrity result writes a safe manifest.
- AC-008: Strict anonymization/redaction tests prove no raw phone/email/address/free text remains in erased classes unless sealed retention is approved.
- AC-009: Phone lock stores no raw phone and is consumed by V2-055 lookup only through service API.
- AC-010: `production_execute` remains impossible unless a new request is created with sealed gate snapshot and destructive flags enabled; no existing request can transition into production mode.
- AC-011: DPO/admin/internal routes implement the schemas, permissions, error envelopes, state changes, and audit behavior in this spec.
- AC-012: Export-before-erasure uses authenticated download sessions only; limited implementation uses 72-hour artifact TTL and 15-minute download sessions, and non-download pauses for DPO review.
- AC-013: Lost phone/device or unavailable device binding cannot bypass step-up; support can create only safe DPO tickets until production recovery is approved.
- AC-014: Fraud, chargeback, return, payment dispute, and support-dispute collisions produce enforceable retention/legal-hold decisions.
- AC-015: Event schemas, metric label allowlist, dashboard panels, and alert routes are implemented and tested with forbidden-field scans.
- AC-016: Production gate snapshot denial/approval, immutability, owner/date evidence, and worker gate-hash revalidation are covered by tests.
- AC-017: Rollback/pause runbook proves emergency stop scopes, queue drain metrics, stuck-job thresholds, and manual replay approval.
- AC-018: Support/DPO/SRE runbook acceptance criteria are met in staging: safe status, escalation routing, on-call routing, non-download handling, provider divergence, manifest incident, and recovery drill.
- AC-019: Conservative default evidence fields are present in retention decisions and manifests; ambiguous legal-hold/tax/payment/provider dependencies fail closed to DPO review without disabling buildable dry-run/export/delete-redact flows for unaffected classes.

## Rollout, Rollback, Monitoring, and Support

1. Add schema, RLS, indexes, unique constraints, events, flags, and step-up action contracts with all production/customer/destructive flags default false.
2. Implement `plan_only` and `dry_run` in local/CI/staging with synthetic data and strict fakes.
3. Add no-bearer and forbidden-field validators for notifications, logs, audit fixtures, support fixtures, OpenAPI examples, events, metrics, and provider payloads.
4. Implement DPO/admin/support/internal APIs with safe schemas and route contract tests.
5. Implement vendor redaction fake adapters, callback security, and reconciliation expected outputs.
6. Implement secure download broker against storage fake, then staging KMS/Object Lock evidence.
7. Enable `sandbox_execute` only for synthetic tenants after sandbox exit criteria pass: dry-run parity, no-forbidden-field scan, provider fake reconciliation, rollback drill, DPO approval simulation, and manifest integrity proof.
8. Enable internal staff-test requests only with DPO case, support routing, explicit approval, and no production claims.
9. Keep production customer self-service, production destructive workers, support-on-behalf erasure, and production legal copy disabled until every BLOCKED DECISION is closed and `privacy_production_gate_snapshot` is sealed.
10. Rollback/pause by disabling scoped flags, draining jobs, preserving manifests/audit/status, revoking download sessions, and replaying only DPO-approved incomplete steps.
11. Production monitoring cannot be declared live until alert routing includes named DPO owner/deputy, SRE owner, support hours owner, escalation recipient, security owner, runbook version, and recovery drill evidence.

Production gate evidence schema is `privacy_production_gate_snapshot`. It must be immutable once sealed, include named owners and approval dates, reference exact policy/registry/template/storage/runbook versions, and be revalidated by create routes and workers. If any required field is missing, production APIs return `privacy_gate_snapshot_invalid` and workers fail closed.

## Implementation Notes

- Do not extend old V2-027 export endpoint semantics.
- Do not call V2-053 row-level export a statutory Section 11 requirement unless counsel approves.
- Use structured retention classification and typed target handlers, not ad hoc SQL deletion.
- Use canonical JSON hashing for manifests.
- Use DB rows for alert dedupe, idempotency, worker claims, queue drain evidence, and gate snapshots; Redis may cache only.
- Any release candidate must include forbidden-field/no-bearer scans for API examples, fixtures, events, metrics, logs, notifications, support notes, and provider payloads.
- Support/reference files are not product implementation specs. This file's contracts and gate snapshots are the implementation authority for V2-027 until upstream registries import them.

## BLOCKED DECISION

BD-001: Named production owner roster.

- Owner: launch readiness owner with privacy/compliance engineering.
- Required decision: record named DPO/compliance owner, DPO deputy, support hours owner, escalation recipient, privacy/legal counsel, finance/legal owner, security owner, SRE owner, and launch readiness owner.
- Engineering gate: no production flag, `production_execute`, production alert routing, support-on-behalf, or production legal claim may enable until the sealed gate snapshot includes names and approval dates.

BD-002: Approved retention exceptions, legal basis codes, and windows.

- Owner: privacy/legal counsel, DPO owner, and finance/legal owner.
- Required decision: approve basis codes, retention classes, `retain_until` windows, legal-hold release evidence, and sealed-retain rules for all target classes including fraud, chargeback, return, payment dispute, and support dispute.
- Engineering gate: production destructive execution, hot-table redaction of retained records, and completion of legally retained requests remain blocked without V2-052-approved policy snapshot.

BD-003: Production export TTL, linked-export wait, non-download handling, replacement limits, and customer copy.

- Owner: DPO owner with product/legal/support.
- Required decision: approve production artifact TTL, download-session TTL if different from 15 minutes, linked export wait duration, whether DPO can proceed after non-download, replacement count/process, support escalation copy, and customer status copy.
- Engineering gate: production export-before-erasure and production erasure release from `awaiting_linked_export` remain blocked. Limited implementation uses 72-hour artifact TTL and DPO review on non-download.

BD-004: Lost phone/device identity recovery and support-on-behalf authority.

- Owner: Identity/Security owner, DPO owner, and support owner.
- Required decision: approve alternate identity evidence, denial/appeal flow, support verification steps, two-person approval rules, and whether support-on-behalf erasure is allowed at all.
- Engineering gate: support-on-behalf erasure and DPO recovery approval routes deny by default; support can create tickets only.

BD-005: Production privacy artifact storage evidence.

- Owner: storage/platform owner with SRE/security.
- Required decision: approve KMS key ownership, Object Lock mode, lifecycle retention, artifact destroy process, sealed evidence access, recovery drill, and storage incident routing.
- Engineering gate: production export packaging, download, and artifact retention/destroy are blocked without evidence hashes in `privacy_production_gate_snapshot`.

BD-006: Final production target registry coverage.

- Owner: Data Platform owner with each domain service owner and privacy/compliance engineering.
- Required decision: enumerate every production PII store/adapter/table, target owner, source query fingerprint, export renderer, handler version, redaction profile, retention class, and action.
- Engineering gate: production completion is blocked for any request whose target coverage is incomplete or whose registry row is missing/ambiguous.

BD-007: Production legal effective-date communication.

- Owner: privacy/legal counsel with product/support.
- Required decision: approve production copy and timeline before Sections 11 to 17 commence on 2027-05-13, including customer-facing DPDP claims and support/DPO scripts.
- Engineering gate: production customer-facing DPDP copy and legal claims remain disabled.

## Definition of Done

Limited implementation done:

- Schema, API contracts, route tests, workers, permissions, manifests, events, metrics, dashboards, support-safe status, and tests implement `plan_only` and `dry_run`.
- Step-up, retention, event, storage, notification, and flag dependencies have strict local/CI fakes with negative tests.
- Forbidden-field/no-bearer scans pass across API examples, fixtures, logs, events, metrics, notifications, support notes, provider payloads, and generated clients.
- Staging proves dry-run parity, legal-hold pause, DPO review pause, provider fake reconcile, manifest integrity, rollback/pause, gate denial, and safe support/DPO views.

Production done:

- Every BLOCKED DECISION is closed with owner, decision, approval date, and evidence hash.
- `privacy_production_gate_snapshot` is sealed and immutable.
- Production runbook, support hours, on-call routing, DPO/SRE/security escalation, recovery drill, queue-drain thresholds, and approved customer/support/DPO copy are validated.
- Production enablement remains refused until these conditions are met; this spec must not be labeled production-ready before then.
