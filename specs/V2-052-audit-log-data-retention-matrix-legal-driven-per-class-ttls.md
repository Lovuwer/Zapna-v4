spec_id: V2-052
title: Audit Log and Data Retention Matrix - Legal-Driven Per-Class TTLs
contract_status: Blocked - implementation-ready subset only
delivery_status: PLANNED_DISABLED_FOUNDATION_SUBSET
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: Blocked - production enforcement disabled
source_v2_spec: specs_v2/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md
worker_source: blocked_unblock_work/V2-052
generated_at: 2026-06-13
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
  - source: https://www.rbi.org.in/CommonPerson/english/scripts/notification.aspx?id=2607
    access_date: 2026-06-16
  - source: https://www.rbi.org.in/commonperson/english/scripts/FAQs.aspx?Id=2995
    access_date: 2026-06-16

# V2-052 Resolved Spec: Audit Log and Data Retention Matrix

generated_at: 2026-06-13
target_spec: specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md

## Status

`contract_status`: Blocked - implementation-ready subset only

`production_enablement_status`: Blocked - DPO/legal/finance/security/SRE approvals, downstream bindings, V2-026 protected actions, V2-051 event schemas, V2-030 admin surfaces, staging smoke, dashboard/alert checks, and rollback drill evidence required

Implementation may begin only for expand-only schema, disabled configuration, safe audit logging, redaction fixtures, sealed evidence metadata, legal-hold workflow behind disabled production flags, structured query validators, authenticated download contracts, dry-run retention decisions, jobs, observability, and tests. Production use of exact TTL enforcement, active legal holds, Object Lock compliance mode, cold migration, cross-tenant compliance exports, sealed artifact downloads, and physical deletion remains disabled until every gate in this spec is evidenced.

Minimum ready version: implementation-ready only for schema/config/safe audit/redaction/sealed metadata/legal-hold workflow/structured queries/dry-run jobs behind disabled production flags. Production-ready minimum requires approved retention classes, complete downstream table bindings, concrete API contract fixtures, deterministic legal-calendar fixtures, Object Lock/KMS/IAM approval, V2-026 protected-action registry evidence, V2-051 event schema evidence, V2-027/V2-053/V2-030 integrations, staging smoke, dashboards, alerts, runbooks, and rollback drill evidence.

## Owner and Approvers

Primary owner: Privacy/compliance owner.

Required production approvers:

- DPO or named privacy lead for DPDP retention exceptions, erasure conflict behavior, and response SLAs.
- Finance/legal owner or CA for financial, tax, payment, refund, chargeback, and accounting retention.
- Legal/compliance owner for PMLA/RBI KYC applicability and restricted-SKU retention.
- Security owner for audit append-only controls, IAM separation, sealed evidence access, and key policy.
- SRE/data platform owner for object storage region, KMS ownership, Object Lock, backup retention, migration, and recovery.

## Goals

- Define a canonical retention class registry and table binding model.
- Implement append-only safe-field audit logging and PII redaction.
- Store full sensitive evidence only in sealed evidence cases/artifacts.
- Implement legal-hold request, approval, matching, release, and replay mechanics.
- Provide retention decisions for V2-027 erasure and V2-053 export interactions.
- Restrict compliance queries and exports to structured, case-bound, two-person-approved workflows.
- Define audit access permissions using capabilities, object predicates, fresh step-up, two-person approval, reason capture, and denied tests.
- Provide dry-run-first retention jobs, observability, staging smoke, and rollback controls.

## Source of Truth and Enforcement Boundaries

Canonical sources of truth:

- Retention policy source of truth: `retention_class` rows approved under the production approval evidence contract in this spec. Seed markdown, migrations, analytics dashboards, admin labels, and support notes are not policy sources of truth.
- Table-to-policy source of truth: `retention_table_binding` rows plus the generated production table inventory for every production table, event stream, log sink, and artifact class containing personal data or evidence.
- Audit source of truth: immutable `audit_event` rows for safe-field audit facts and sealed audit batch manifests for integrity verification. Logs, metrics, traces, webhooks, support comments, and warehouse replicas are not audit sources of truth.
- Full sensitive evidence source of truth: `sealed_evidence_case`, `sealed_evidence_artifact`, object metadata, object version ID, payload hash, KMS key ID, and Object Lock metadata. Raw object URLs are never a source of truth.
- Legal-hold source of truth: `legal_hold` rows in `approved`, `active`, `release_requested`, or `released` state plus the immutable `retention_decision` rows created by hold replay.
- Retention action source of truth: `retention_decision` rows written before any erasure, minimization, redaction, cold migration, dry run, legal-hold pause, or skip.
- Download source of truth: authenticated download grant rows bound to active case, actor, artifact, one-time nonce hash, step-up proof hash, expiry, result, and denial reason.

Enforcement boundaries:

- V2-052 decides retention class, retention action, legal-hold pause/resume, audit immutability, sealed artifact access, and compliance query safety.
- V2-052 does not own identity, session, OTP, or step-up behavior; it must consume V2-026 target-bound single-use protected-action proofs and fail closed when registry or proof evidence is missing.
- V2-052 does not own object storage primitives; it must consume V2-029 object metadata, KMS, Object Lock, scan, and streaming primitives and fail closed when WORM evidence is missing.
- V2-052 does not own erasure intake or export packaging; V2-027, V2-053, and V2-061 must call V2-052 and persist V2-052 decisions before destructive or disclosure work.
- V2-052 does not permit admin UI, support UI, metrics, analytics, or warehouse tables to mutate retention classes, legal holds, audit events, decisions, or sealed artifacts except through the APIs in this spec.

## Non-Goals

- This spec does not provide legal advice or approve final statutory interpretation.
- This spec does not activate production TTL enforcement without recorded approval.
- This spec does not implement V2-027 erasure intake or V2-053 customer export packaging.
- This spec does not implement V2-061 tenant export packaging.
- This spec does not enable restricted SKUs, wallet, tipping, subscription mandates, ONDC, or BYO-ERP.
- This spec does not allow broad interactive RLS bypass for support, admin, legal, or DPO users.

## Source-Based Retention Posture

Official sources were checked on 2026-06-13 and refreshed on 2026-06-16 for provisional engineering defaults. This section repeats the applicable engineering posture; notes, research packets, and support artifacts are not production approval records or product implementation specs.

- DPDP supports erasure unless retention is necessary for the specified purpose or law. V2-052 therefore records purpose, legal basis, policy version, and minimization behavior before retaining personal data.
- DPDP notice, consent, rights, processor, and grievance defaults require evidence rows for purpose, personal-data categories, notice version, consent or lawful-basis state, withdrawal path, access/correction/erasure path, grievance/contact route, processor register linkage, and audit id before production processing can rely on the class.
- DPDP Rules, 2025 support build-time defaults for clear notice content, consent withdrawal/right/complaint links, reasonable security safeguards, access logs/monitoring, processor security contracts, rights-request means, and grievance response publication. These are implementation evidence requirements, not production legal approvals.
- CERT-In supports a 180-day ICT security log retention candidate in India.
- CGST Section 36 supports a 72-month GST record floor from the annual return due date, with longer retention for proceedings or investigations.
- Companies Act Section 128 supports an eight-financial-year accounting record floor.
- RBI KYC/PMLA directions support five-year transaction and identity-record retention for RBI regulated entities, but Zapna's direct applicability is not decided here; payment records that are invoice/refund/settlement/tax evidence use the stricter financial/tax default until finance/legal approval replaces it.
- RBI payment-system data guidance supports treating end-to-end payment/settlement data, credentials, and transaction references as sensitive payment data and requires conservative storage/access handling where applicable; it does not by itself close Zapna's production payment-retention approval.
- S3 Object Lock supports retention periods and legal holds at object-version level, but production mode, region, KMS, IAM, and verification require SRE/security/legal approval.

## Conservative Default Retention Policy

User decision `PRIVACY-RETENTION-DEFAULTS-2026-06-16` is the interim engineering authority for default schema/config/dry-run work until superseded by named DPO/legal/finance/security/SRE approval records. It may be used to build class rows, table bindings, retention-decision jobs, dry-run reports, redaction/delete plans, export eligibility checks, legal-hold match queues, and evidence manifests behind disabled production flags.

It does not approve production destructive deletion, live legal-hold enforcement, Object Lock compliance mode, customer-facing legal claims, cold migration, sealed artifact downloads, cross-tenant compliance exports, or any class status change to `approved`.

Every default retention decision, class row, table binding, export class result, and legal-hold match must include these evidence fields when applicable: `purpose`, `data_category`, `legal_basis_code`, `consent_state`, `retention_class`, `ttl_rule`, `retain_until`, `deletion_or_redaction_behavior`, `export_behavior`, `support_admin_visibility`, `grievance_contact_route`, `processor_vendor_register_ref`, `audit_id`, `source_url`, `source_access_date`, and `decision_authority_ref`.

| Default class | Conservative TTL/default | Default behavior | Build status |
|---|---:|---|---|
| `privacy_generated_export_artifact` | 72 hours for V2-027 linked export; 7 days for V2-053 standalone access export unless a consuming spec is stricter | Authenticated broker only; no bearer links; delete/proof job after TTL; metadata retained separately | Buildable as disabled config and tests; production TTL still blocked. |
| `privacy_request_audit_6y` | 2190 days minimum candidate for privacy request/status/audit metadata | Redact in place, retain safe hashes/counts, no artifact content | Buildable pending DPO/legal approval. |
| `dpdp_consent_log` | 2555 days candidate unless the approved policy shortens or extends | Retain notice/consent/withdrawal proof, contact/grievance route, processor register ref, audit id | Buildable pending DPO/legal approval. |
| `financial_invoice` | Max of CGST 72 months from annual-return due date and Companies Act/accounting default where applicable; proceedings extend per CGST Section 36 | Minimize hot PII, sealed evidence where needed, no physical delete before floor | Buildable for dry-run/classification only; finance/legal approval required. |
| `payment_event` | Same as financial/tax evidence when tied to invoice/refund/settlement/chargeback/accounting; five-year RBI/PMLA candidate only if regulated-entity applicability is approved | Retain minimal transaction evidence; redact credentials/provider secrets; route payment-dependency ambiguity to review | Buildable for dry-run/classification only; payment/legal applicability remains blocked. |
| `financial_audit_event` | Same as financial/tax evidence | Safe-field audit only; WORM candidate but no production Object Lock without gate evidence | Buildable pending finance/legal/security/SRE approval. |
| `cert_in_security_log` | 180 days candidate, plus DPDP Rules one-year security-log default where the processing/log purpose falls under rule 6 security safeguards | Redact in place; keep safe logs/monitoring evidence; avoid raw identifiers in metrics | Buildable pending security/legal approval. |
| `ambiguous_tax_payment_legal_hold` | No TTL computed until reviewed | Fail closed to review queue with evidence gaps; continue dry-run/export/delete-redact planning for unaffected classes | Buildable as review state; not production-enforceable. |

## BLOCKED DECISIONS

The following decisions are intentionally unresolved. Engineering must not enable production enforcement, production legal holds, production Object Lock compliance mode, cold migration, cross-tenant compliance exports, sealed artifact downloads, or physical deletion until these gates are closed with recorded evidence.

| ID | Owner | Required decision | Engineering gate |
|---|---|---|---|
| BD-052-001 | DPO/privacy lead | Final DPDP retention exceptions, erasure conflict behavior, response SLAs, and minimization rules by class. | No class can move to `approved`; V2-027 must fail closed into DPO review for unapproved or ambiguous classes. |
| BD-052-002 | Finance/legal owner or CA | Final GST, Companies Act, payment/refund/chargeback/accounting retention floors, date basis, proceeding extension behavior, and approval records. | `financial_invoice`, `payment_event`, and `financial_audit_event` remain dry-run only. |
| BD-052-003 | Legal/compliance owner | Whether Zapna has direct PMLA/RBI KYC duties for merchant onboarding evidence and whether merchant-facing disclosure is required. | `merchant_kyc_document` remains `blocked_pending_approval`; merchant KYC retention UI/disclosure cannot launch. |
| BD-052-004 | Security owner and SRE/data platform owner | Production object storage region, KMS key ownership, Object Lock mode, IAM separation, backup retention, recovery runbook, and legal-hold authority. | WORM sealing, cold migration, sealed artifact download, and object legal-hold release remain disabled. |
| BD-052-005 | Data platform owner plus every source spec owner | Complete production table/event/log/artifact inventory and exactly one enabled binding for each personal/evidence source. | Automated delete/minimize/redact/cold-migrate jobs remain dry-run and must emit `retention.binding_missing` for gaps. |
| BD-052-006 | V2-026 identity owner | Protected-action registry rows, target-bound proof fields, route-diff tests, and audit proof for policy approval, legal holds, platform audit read, compliance query approval, artifact download, and retention job replay. | Protected admin routes fail closed with `retention.protected_action_missing`. |
| BD-052-007 | V2-051 event owner | Registered event schemas, PII classes, fixtures, validate-only pass, replay behavior, producers, and consumers for all V2-052 audit/analytics events. | Outbox publication remains validate-only; downstream consumers cannot rely on V2-052 production events. |
| BD-052-008 | V2-030 admin owner and support/compliance operations owner | Admin UI state contracts, support case-grant workflow, denial triage, escalation, replay, revocation, and operator runbooks. | Admin/support surfaces remain staging-only and production routes return safe blocked states. |
| BD-052-009 | SRE owner | Executed staging smoke, dashboard/alert checks, rollback drill, and recovery drill evidence. | No tenant/class production cohort may be enabled. |
| BD-052-010 | Catalog, upload, legal/compliance, DPO, support ops, and data platform owners | Catalog image enrichment retention approval for source manifests, Open Food Facts attribution manifests, GS1/DataKart or brand licensed media evidence, source fetch tickets, review decisions, materialization evidence, public media, takedown evidence, support projections, support-safe exports, events, logs, and upload artifacts. | Catalog image provider lookup, `external_provider_fetch` materialization, public CDN publication, takedown restore, and support-safe export remain disabled; missing, disabled, or duplicate bindings fail closed with `retention.binding_missing`. |

## Dependencies

Upstream implementation dependencies:

- V2-004: auth, tenant context, RLS helpers, service auth, request IDs, correlation IDs, problem+json errors.
- V2-026: fresh-factor step-up, protected action registry, route-diff tests, single-use proof.
- V2-029: encrypted object storage, object metadata, KMS, scanning, internal streaming primitives.
- V2-048: rollout flags for non-invariant routes/jobs.
- V2-050: `/v1` API conventions, cursor pagination, error envelope, generated clients.
- V2-051: event schema registry, PII classification, fixtures, outbox compatibility.

Hard production consumers:

- V2-027 must call V2-052 before destructive erasure or minimization.
- V2-053 must import V2-052 class keys and preserve no-bearer download semantics.
- V2-061 must import sealed tenant export artifact retention and no-bearer download semantics.
- V2-030 must build admin routes against this API and permission matrix.
- V2-023 must include V2-052 staging smoke as launch evidence.

## OSS/vendor research and build-vs-fork decision

| Field | Required content |
|---|---|
| Problem area | Safe-field audit authority, retention classification, legal hold, sealed evidence, PII redaction checks, WORM evidence, metrics, and trace/log scrubbing. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports: pgaudit, Microsoft Presidio, OpenTelemetry Go, Prometheus Go client, AWS SDK Go v2, MinIO Go SDK, and testcontainers-go. |
| Candidates | pgaudit may supplement DB-level evidence but cannot replace `audit_event`; Presidio may be evaluated as offline/sidecar PII detection; OpenTelemetry Go and Prometheus Go client may be used through observability wrappers; AWS SDK Go v2 may be used for S3/KMS/Object Lock evidence if AWS remains selected. |
| Fork/adapt/build decision | Build Zapna audit, retention, legal-hold, approval, and redaction policy internally. Use OSS/vendor tools only behind wrappers for supplemental DB audit, PII scan fixtures, observability, and object evidence operations. |
| Reason for rejecting candidates | No external tool can decide Zapna legal basis, retention class approval, erasure conflict, support access, audit authority, or production legal hold. |
| License/legal/security approval | Required before production use: license/legal review, security/provenance/SBOM/vulnerability scan, data/privacy review, Object Lock/KMS/IAM approval, and DPO/legal/finance/security/SRE approval records. |
| Abstraction boundary/wrapper requirement | `audit_event`, `retention_class`, `retention_table_binding`, `retention_decision`, `legal_hold`, and sealed evidence metadata remain source of truth. pgaudit logs, Presidio findings, traces, metrics, dashboards, and object-store metadata are supporting evidence only. |
| Rollback/replace plan | `retention_policy_admin_enabled`, `legal_hold_admin_enabled`, `compliance_query_enabled`, `compliance_query_exports_enabled`, `audit_worm_sealing_enabled`, `retention_cold_storage_migrate_enabled`, and `retention_physical_delete_enabled` stay default-off in production until gates close. Rollback disables mutating/admin workflows while leaving append-only audit, legal holds, decisions, and sealed evidence readable. |
| Test fixture/adaptation plan | Unsafe audit-field rejection, PII-heavy synthetic fixtures, no raw phone/OTP/token/address/object key/provider payload tests, Object Lock fake/proof tests, low-cardinality metrics tests, and dry-run retention reports with safe hashes/counts only. |
| Owner approval evidence | DPO/privacy, finance/legal/CA, legal/compliance, Security, SRE/data platform, V2-026 action owner, V2-051 event owner, and source spec owners for bindings. |

## Retention Class Registry

Retention class rows are seed candidates. Production approval requires legal basis citation, approver identity, approval date, next review date, and policy version. Until then, destructive jobs use dry-run only.

Status values:

- `disabled`: cannot be used by any production data source.
- `blocked_pending_approval`: implemented as schema/config only; no production enforcement or legal override.
- `proposed_pending_approval`: official source supports a candidate, but internal approval is still required.
- `approved`: allowed only with signed approval fixture or admin approval record.

Default status rule: classes populated from the conservative default policy remain `blocked_pending_approval` or `proposed_pending_approval`. That status is sufficient for migrations, generated clients, dry-run classifiers, evidence manifests, DPO review queues, export eligibility checks, and test fixtures. It is not sufficient for live destructive deletion, live legal-hold enforcement, physical purge, WORM sealing, customer-facing legal copy, or production retention overrides.

Production approval evidence contract:

- Every production gate and every `approved` retention class must have a `production_approval_record` row before production use.
- The row is append-only after approval; corrections require a superseding approval record and a new `policy_version`.
- Approval evidence is safe-field metadata only. Signed documents, opinions, or detailed legal reasoning are stored as sealed evidence artifacts and referenced by hash.
- Self-approval is forbidden. The proposer, approver, and security/SRE approver must be distinct where a gate requires multiple owners.
- Public-source defaults may prefill candidate evidence keys, but cannot mark a class `approved`. Real approval requires named approver roles, legal basis citation, source binding inventory, processor/vendor register references, retention/deletion/export/legal-hold behavior, grievance/contact evidence where applicable, verification command or artifact hash, and review date.
- The minimum class evidence shape is `purpose`, `data_category`, `legal_basis_code`, `consent_state`, `retention_class`, `ttl_rule`, `deletion_or_redaction_behavior`, `export_behavior`, `support_admin_visibility`, `grievance_contact_route`, `processor_vendor_register_ref`, `audit_id`, source citation, source access date, owner role, policy version, and review date. Missing evidence keeps the class out of `approved` and routes dependent records to review.

Shared payment/GST retention approval default: one V2-052 approval docket may cover `payment_event`, `financial_invoice`, `financial_audit_event`, Razorpay provider payload metadata, settlement, support, log, trace, export, legal-hold, deletion, raw-payload, and GST/tax evidence classes only if each class row declares source bindings, retention duration, redaction/deletion/legal-hold/export behavior, support-access rules, raw-payload allowance, approval scope, approver roles, artifact URI/hash, timestamp, and review date. The docket does not close Razorpay live-money evidence, finance/tax legal approval, launch approval, or smoke evidence. PhonePe payment-provider references are legacy/conflicting state and must not be used as production approval evidence.

- Approval record schema:

```json
{
  "approval_id": "apr_052_2026_000001",
  "gate_id": "GATE-052-002",
  "class_key": "financial_invoice",
  "policy_version": "2026.06.legal.v1",
  "approval_scope": "class_policy|production_gate|object_lock_design|table_inventory|runbook_drill",
  "decision": "approved|rejected|superseded",
  "legal_basis_type": "statutory|contract|legitimate_interest|consent|security|disabled",
  "legal_basis_citation": "safe citation string",
  "retention_floor_rule": "max(gst_annual_return_due_plus_72_months, financial_year_end_plus_8_fy)",
  "approver_actor_id_hash": "sha256:...",
  "approver_role": "dpo|legal|finance_ca|security|sre|data_owner",
  "approved_at": "2026-06-15T10:30:00+05:30",
  "next_review_due_at": "2027-06-15T00:00:00+05:30",
  "sealed_evidence_artifact_id": "sea_...",
  "sealed_evidence_payload_hash": "sha256:...",
  "reason_code": "legal_floor_confirmed",
  "created_by_actor_id_hash": "sha256:...",
  "created_at": "2026-06-15T10:00:00+05:30"
}
```

Required gate IDs:

| Gate | Required owners | Evidence shape | Blocks until approved |
|---|---|---|---|
| GATE-052-001 | DPO/privacy | DPDP retention exceptions, erasure conflict behavior, minimization, response SLA approval record. | Any class relying on DPDP exception or erasure conflict. |
| GATE-052-002 | Finance/legal/CA | Financial/tax/payment retention floor approval record and legal-calendar basis. | Financial/payment class approval and physical delete. |
| GATE-052-003 | Legal/compliance | PMLA/RBI KYC applicability decision and merchant disclosure decision. | Merchant KYC retention and merchant-facing KYC workflows. |
| GATE-052-004 | Security/SRE/legal | Object Lock mode, region, KMS, IAM, backup retention, and recovery runbook approval. | WORM sealing, cold migration, sealed downloads, object legal holds. |
| GATE-052-005 | Data platform plus source owners | Complete table/event/log/artifact inventory with exactly one binding per personal/evidence source. | Automated enforcement outside dry-run. |
| GATE-052-006 | V2-026 owner/security | Protected-action registry rows and target-bound proof contract. | Protected admin mutations and downloads. |
| GATE-052-007 | V2-051 owner/data governance | Event schemas, PII classifications, fixtures, validate-only pass, replay contract. | Production event emission to downstream consumers. |
| GATE-052-008 | V2-027 owner/privacy | Erasure integration tests and DPO-review fail-closed path. | Erasure worker production calls. |
| GATE-052-009 | V2-053/V2-061 owners/privacy | Export artifact class integration, no-bearer download tests, expiry tests. | Customer or tenant export downloads. |
| GATE-052-010 | V2-030 owner/support ops | Admin UI state contract, support grant, revocation, denial, and escalation runbooks. | Production admin/support surfaces. |
| GATE-052-011 | SRE | Staging smoke evidence for audit writer, legal holds, queries, jobs, and Object Lock fake/approved test config. | Any production cohort. |
| GATE-052-012 | SRE/security | Dashboard, alert, and on-call owner verification. | Any production cohort. |
| GATE-052-013 | SRE/data platform | Rollback, degraded-mode, and recovery drill evidence. | Any production cohort. |
| GATE-052-014 | Catalog, upload, legal/compliance, DPO, support ops, and data platform | Catalog image enrichment inventory and approval record covering Open Food Facts attribution/share-alike manifests, GS1/DataKart and brand licensed media evidence, `external_provider_fetch` upload artifacts, source fetch ticket evidence, takedown cases/denylists/CDN invalidation evidence, support-safe projections/exports, and event/log/artifact bindings. | Catalog image provider lookup, external materialization, public catalog CDN publication, takedown restore, support-safe exports, and retention cleanup outside dry-run. |

| Class key | Owner | Rule candidate | Provisional days | Warm days | Strategy | WORM | Seed status |
|---|---|---|---:|---:|---|---|---|
| `financial_invoice` | V2-040 | Max of GST 72-month rule and Companies Act eight-year accounting rule; proceedings can extend. | 2920 | 365 | `minimize_then_delete` | yes | blocked_pending_approval |
| `payment_event` | V2-012 | Payment/refund/chargeback/accounting evidence; final PMLA/RBI/provider status gated. | 2920 | 365 | `minimize_then_delete` | yes | blocked_pending_approval |
| `subscription_mandate` | V2-045 | Deferred subscription mandate evidence. | 0 | 0 | `disabled` | no | disabled |
| `general_audit_event` | V2-052 | Safe platform audit evidence, minimized and redacted in place. | 2555 | 365 | `redact_in_place` | yes | blocked_pending_approval |
| `financial_audit_event` | V2-052 | Audit evidence tied to invoice/payment/tax records. | 2920 | 365 | `redact_in_place` | yes | blocked_pending_approval |
| `cert_in_security_log` | V2-052 | CERT-In ICT security logs in India. | 180 | 180 | `redact_in_place` | yes | proposed_pending_approval |
| `dpdp_consent_log` | V2-027 | Consent, notice, withdrawal, and proof evidence. | 2555 | 730 | `redact_in_place` | yes | blocked_pending_approval |
| `dpdp_erasure_decision` | V2-027 | Erasure/retention conflict decision evidence. | 2555 | 730 | `redact_in_place` | yes | blocked_pending_approval |
| `privacy_request_metadata` | V2-027/V2-053 | Minimized request/status/class-result metadata for erasure and access export. | 2555 | 730 | `redact_in_place` | yes | blocked_pending_approval |
| `customer_access_export_artifact` | V2-053 | Generated customer access export artifact; short-lived content, metadata retained separately. | 3 | 3 | `physical_delete` | no | blocked_pending_approval |
| `support_ticket` | V2-042 | Support dispute and operational resolution evidence. | 1095 | 365 | `minimize_then_delete` | no | blocked_pending_approval |
| `support_redacted_summary` | V2-042 | Redacted/hash-only support summary. | 2555 | 730 | `retain_sealed_only` | yes | blocked_pending_approval |
| `catalog_image_source_manifest` | V2-066/V2-029 | Catalog image source registry, source records, license and rights snapshots, Open Food Facts attribution manifests, GS1/DataKart or brand contract-safe metadata, and source fetch ticket issuer evidence. | 2555 | 365 | `redact_in_place` | yes | blocked_pending_approval |
| `catalog_image_review_evidence` | V2-066/V2-029 | Catalog image enrichment runs, rows, candidates, generation attempts, autonomous decisions, candidate materialization, listing image application/removal, upload handoff evidence, and safe events. | 1095 | 365 | `minimize_then_delete` | no | blocked_pending_approval |
| `catalog_image_takedown_case` | V2-066/V2-042 | Image rights/privacy/security takedown cases, denylist rows, CDN invalidation evidence, hide/restore evidence, appeal state, and sealed case audit. | 2555 | 365 | `minimize_then_delete` | yes | blocked_pending_approval |
| `catalog_image_public_media` | V2-029/V2-066 | V2-029 `product_image` originals and immutable public catalog variants, including `external_provider_fetch` and `ai_generated_derivative` materializations, retained only while references, takedown state, and legal holds allow. | 0 | 0 | `physical_delete` | no | blocked_pending_approval |
| `catalog_image_support_projection` | V2-066/V2-042 | Case-bound support-safe image enrichment and takedown status projection with no raw provider locator, object key, support note, GTIN, barcode, or free text. | 1095 | 365 | `minimize_then_delete` | no | blocked_pending_approval |
| `catalog_image_support_export` | V2-066/V2-052 | Short-lived case-bound support-safe export artifacts generated from whitelisted projection fields for takedown, rights revocation, or DPDP erasure review. | 7 | 7 | `physical_delete` | no | blocked_pending_approval |
| `delivery_proof` | V2-038 | Delivery dispute evidence. | 365 | 90 | `physical_delete` | no | blocked_pending_approval |
| `rider_location_track` | V2-015 | Operational rider location history. | 90 | 30 | `physical_delete` | no | blocked_pending_approval |
| `customer_behavioral` | V2-010 | Behavioral analytics and minimization. | 180 | 90 | `physical_delete` | no | blocked_pending_approval |
| `customer_account_basic` | V2-004 | Account recovery and dispute metadata. | 1095 | 365 | `minimize_then_delete` | no | blocked_pending_approval |
| `vendor_incident` | V2-011 | Provider incident and notification evidence. | 1095 | 180 | `minimize_then_delete` | no | blocked_pending_approval |
| `merchant_kyc_document` | V2-006 | Merchant onboarding/KYC evidence if counsel confirms direct obligation. | 1825 | 365 | `minimize_then_delete` | yes | blocked_pending_approval |
| `restricted_sku_age_proof` | V2-046 | Disabled unless state/category rules are approved. | 0 | 0 | `disabled` | no | disabled |
| `sealed_compliance_artifact` | V2-052 | Compliance query payloads, manifests, cold-storage manifests, seal evidence. | 2555 | 365 | `retain_sealed_only` | yes | blocked_pending_approval |
| `tenant_export_artifact` | V2-061 | Tenant export artifact; V2-061 owns packaging and expiry. | 30 | 30 | `physical_delete` | yes | blocked_pending_approval |

Catalog image class rows are provisional engineering defaults only. They may be seeded, bound, dry-run classified, fixture-tested, and surfaced in DPO/legal review queues, but they are not production-approved until their class approval records, GATE-052-014, and the relevant DPO/legal/support/upload/data-platform approvals exist.

Calendar rules override simple day counts when a law uses financial years, annual return due dates, proceeding close dates, relationship end dates, or case close dates.

### Retention Strategy Semantics

All strategies first evaluate legal holds, approval state, and policy version. If an active legal hold matches, the worker records `blocked_by_legal_hold`, emits a denial audit event, and skips destructive work. If the class is not `approved`, the worker records `skip_unapproved_policy` or `dry_run_only` and makes no destructive change.

| Strategy | Source row behavior | Sealed evidence behavior | Completion criteria |
|---|---|---|---|
| `disabled` | Source must not bind to the class. Existing rows return `retention.class_disabled`. | No new artifact can be created for this class. | Binding validator denies production enablement. |
| `physical_delete` | Delete the source row only after retention floor, legal holds, object dependencies, and downstream references allow deletion. | Delete associated non-WORM generated artifacts after expiry; WORM artifacts wait for retain-until and legal hold release. | `retention_decision.completed_at` set after delete transaction commits and audit event writes. |
| `minimize_then_delete` | Redact or hash PII fields immediately when purpose ends or erasure is approved, preserve non-PII/legal evidence until floor, then physically delete. | Full payload, if legally required, must be sealed before source minimization and referenced by hash only. | Minimized fields match class redaction handler and scheduled delete timestamp is stored. |
| `redact_in_place` | Replace personal fields with deterministic redaction markers/hashes and retain safe audit/legal fields until approved floor. No later physical delete is required unless class approval says so. | Full sensitive payload is forbidden in general audit and must be sealed only when separate legal basis exists. | Redaction version, before/after hash, and audit event prove no forbidden fields remain. |
| `retain_sealed_only` | Remove or minimize non-sealed source rows after the sealed artifact is verified; retain only safe summary/hash pointers in warm tables. | Sealed artifact remains under approved Object Lock/legal-hold rules until expiry. | Source row contains no raw PII or payload, object lock is verified, and sealed payload hash is recorded. |

### Legal Calendar Rule Fixtures

These fixtures are deterministic engineering examples for tests. They are not legal advice; production values require approval records. Date math uses Asia/Kolkata local dates, inclusive start dates, exclusive delete eligibility after `retain_until_date`, and stores the computed timestamp as `retain_until_dateT23:59:59+05:30`.

| Fixture ID | Rule | Inputs | Expected retain-until date | Expected action |
|---|---|---|---|---|
| LC-052-001 | Fixed days from event | `class_key=cert_in_security_log`, `event_at=2026-01-10T12:00:00+05:30`, `days=180` | `2026-07-09` | Redact in place after floor unless legal hold active. |
| LC-052-002 | Financial year plus eight financial years | `class_key=financial_invoice`, `invoice_date=2025-07-20`, `financial_year_end=2026-03-31`, `floor=8 financial years` | `2034-03-31` | Keep minimized accounting evidence until this date or longer statutory floor. |
| LC-052-003 | GST annual return due date plus 72 months | `class_key=financial_invoice`, `gst_annual_return_due_at=2026-12-31`, `floor=72 months` | `2032-12-31` | Compare with LC-052-002 and retain until the later date. |
| LC-052-004 | Longest-floor selection | Inputs from LC-052-002 and LC-052-003 for same invoice | `2034-03-31` | Select max floor, record both candidate bases in `retention_decision`. |
| LC-052-005 | Proceeding extension | `base_retain_until=2034-03-31`, `proceeding_close_date=2035-08-15`, `extension_days=365` | `2036-08-15` | Extend floor, require approval record referencing proceeding case. |
| LC-052-006 | Relationship end plus fixed floor | `class_key=merchant_kyc_document`, `relationship_ended_at=2026-06-30`, `floor=1825 days` | `2031-06-29` | Blocked until KYC applicability decision; dry-run only. |
| LC-052-007 | Case close plus floor | `class_key=support_ticket`, `case_closed_at=2026-03-01`, `floor=1095 days` | `2029-02-28` | Minimize support text immediately; delete after floor if no hold. |
| LC-052-008 | Artifact expiry | `class_key=customer_access_export_artifact`, `artifact_created_at=2026-06-15T09:00:00+05:30`, `floor=72 hours` | `2026-06-18` | Delete within 24 hours after download or expiry unless object retention forbids. |
| LC-052-009 | Leap-day fixed floor | `event_at=2024-02-29T10:00:00+05:30`, `days=365` | `2025-02-28` | Calendar fixture prevents implementation drift. |
| LC-052-010 | Legal hold override | `base_retain_until=2026-07-09`, `active_hold=true`, `hold_released_at=null` | no delete eligibility | Record `blocked_by_legal_hold`; replay when hold releases. |

### Production Table Binding Inventory

The production table inventory is a release artifact generated from migrations and event/log/artifact registrations. It must include `source_kind`, `source_name`, `owner_spec_id`, `contains_personal_data`, `contains_evidence`, `tenant_scope_column`, `primary_key_columns`, `time_basis_columns`, and `expected_class_key`.

Acceptance rules:

- Every production source with `contains_personal_data=true` or `contains_evidence=true` must have exactly one enabled `retention_table_binding`.
- Sources with no personal/evidence data must have an explicit inventory row with `expected_class_key=null` and data governance approval.
- The validator fails production enablement when inventory source count and enabled binding count differ, when one source has multiple enabled bindings, when a binding references a disabled/unapproved class, or when owner spec approval is missing.
- The validator emits only counts, source names, owner spec IDs, class keys, policy versions, and safe hashes; it never samples raw rows.

Catalog image enrichment inventory expectations:

- Every catalog image enrichment table, event stream, log sink, support-safe export, and upload artifact below must have exactly one enabled `retention_table_binding` before production provider lookup, external materialization, public CDN publication, takedown restore, support-safe export, or retention cleanup can run.
- Zero enabled bindings, multiple enabled bindings, disabled class references, missing owner approval, missing class approval, or missing `production_approval_record` evidence fail closed with `retention.binding_missing`.
- Source fetch tickets and external materialization evidence store only ids, safe hashes, adapter keys, host allowlist keys, status, and audit metadata. Raw provider URLs, object keys, signed URLs, fetch-ticket secrets, provider headers, provider payloads, image bytes, GTIN, barcode, support notes, and arbitrary free text are forbidden in the bound source.

| Source kind | Source name | Owner spec | Expected class key | Binding/inventory expectation |
|---|---|---|---|---|
| `table` | `catalog_image_source_registry` | V2-066 | `catalog_image_source_manifest` | Registry, source taxonomy, provider key, rights state, lookup state, retention class, and safe display label; no provider locators. |
| `table` | `catalog_image_source_record` | V2-066 | `catalog_image_source_manifest` | Safe source record ids/hashes for tenant, platform, Open Food Facts, GS1/DataKart, brand, and licensed media sources. |
| `table` | `catalog_image_source_fetch_ticket` | V2-066/V2-029 | `catalog_image_source_manifest` | One-use ticket issuer evidence; no persisted raw URL, fetch-ticket secret, provider payload, provider headers, or object key. |
| `table` | `catalog_image_license_evidence` | V2-066 | `catalog_image_source_manifest` | License, terms, attribution, contract, rights scope, and expiry metadata; detailed agreements remain sealed artifacts by hash. |
| `table` | `catalog_image_enrichment_run` | V2-066 | `catalog_image_review_evidence` | Run limits, counters, state, and gate snapshots by tenant/outlet. |
| `table` | `catalog_image_enrichment_row` | V2-066 | `catalog_image_review_evidence` | Row identity state and safe hashes for item code, GTIN, barcode, and source row. |
| `table` | `catalog_image_enrichment_candidate` | V2-066 | `catalog_image_review_evidence` | Selected source record, upload readiness, takedown state, and safe risk flags. |
| `table` | `catalog_image_generation_job` | V2-066 | `catalog_image_review_evidence` | Source, prompt/model snapshot, state, attempt count, maximum attempts, cost refs, and safe error state. |
| `table` | `catalog_image_generation_attempt` | V2-066 | `catalog_image_review_evidence` | Attempt number, safe input/output hashes, prompt/model versions, cost refs, output upload id, and technical result. |
| `table` | `catalog_image_enrichment_decision` | V2-066 | `catalog_image_review_evidence` | Append-only autonomous decision evidence, expected versions, decision hash, service actor hash, and status. |
| `table` | `catalog_image_candidate_materialization` | V2-066/V2-029 | `catalog_image_review_evidence` | External/generated materialization state, source/result ticket reference, V2-029 upload id, ready/clean evidence, and safe error code. |
| `table` | `catalog_listing_image_application` | V2-024/V2-066/V2-018 | `catalog_image_review_evidence` | Listing image apply, clear, hide, restore, before/after hashes, V2-024 event id, and V2-018 outbox evidence. |
| `table` | `catalog_image_takedown_case` | V2-066/V2-042 | `catalog_image_takedown_case` | Claim, SLA, status, safe claimant/evidence hashes, CDN invalidation id hash, audit chain hash, and restore guards. |
| `table` | `catalog_image_takedown_denylist` | V2-066 | `catalog_image_takedown_case` | Source/listing/upload/provider denylist scope hashes, reason, origin case, and expiry/release state. |
| `table` | `catalog_image_takedown_support_projection` | V2-066/V2-042 | `catalog_image_support_projection` | Support-visible safe projection only; no raw provider/source URL, claimant contact, object key, product name, support note, or payload. |
| `artifact_class` | `catalog_image_support_export` | V2-066/V2-052 | `catalog_image_support_export` | Case-bound support-safe export artifact with whitelist version, redaction profile, expiry, and erasure state. |
| `artifact_class` | `catalog_image_source_manifest` | V2-066 | `catalog_image_source_manifest` | Open Food Facts attribution/share-alike manifest, GS1/DataKart contract-safe manifest, brand/license manifest, and provider terms snapshot by hash. |
| `artifact_class` | `external_provider_fetch_upload_artifact` | V2-029/V2-066 | `catalog_image_public_media` | V2-029 original/processed `product_image` objects created through `external_provider_fetch`; binding must cover object metadata, variants, references, legal hold, and delete eligibility. |
| `artifact_class` | `ai_generated_derivative_upload_artifact` | V2-029/V2-066 | `catalog_image_public_media` | Generated original/processed variants with parent source and generation-attempt lineage; normal scan, references, legal hold, and delete eligibility apply. |
| `event_stream` | `catalog.image-enrichment.*` | V2-066/V2-051 | `catalog_image_review_evidence` | Run, source, generation, autonomous decision, materialization, application, quarantine, emergency pause/resume, and support projection events registered through V2-051. |
| `event_stream` | `catalog.image-enrichment.takedown-status-changed` | V2-066/V2-051 | `catalog_image_takedown_case` | Takedown status, denylist, CDN invalidation, hide/restore, and support projection event evidence. |
| `event_stream` | `upload.external-materialization-accepted` | V2-029/V2-051 | `catalog_image_review_evidence` | Upload handoff event for external materialization; schema_version = 1; payload safe ids/hashes only. |
| `log_sink` | `catalog_image_enrichment_logs` | V2-066 | `cert_in_security_log` | Operational logs with bounded labels and no raw provider URL, object key, fetch-ticket value, GTIN, barcode, support note, or free text. |
| `metric_stream` | `catalog_image_enrichment_metrics` | V2-066 | `cert_in_security_log` | Bounded metric labels only; no tenant id, object key, row id, candidate id, GTIN, barcode, provider URL, or free-form error text. |

## Data Model

### `retention_class`

Required fields:

- `class_key`, `display_name`, `owner_spec_id`, `data_owner`
- `data_subject_types`
- `legal_basis_type`, `legal_basis_citation`
- `minimum_retention_rule`, `provisional_minimum_retention_days`, `warm_retention_days`
- `erasure_strategy`, `cold_storage_required`, `worm_required`, `default_object_lock_days`
- `legal_review_status`, `legal_reviewed_at`, `legal_reviewer_actor_id`, `next_legal_review_due_at`
- `policy_version`, `effective_from`, `effective_to`, `created_at`, `updated_at`

Constraints:

- `approved` requires citation, reviewer, review date, next review date, and policy version.
- Shortening a floor creates a new policy version and requires two-person approval.
- `disabled` classes cannot be bound to production tables.
- Destructive workers skip classes not `approved`.

### `production_approval_record`

Production approval records are the only source of truth for class approval and gate closure:

- `approval_id`, `gate_id`, `class_key`, `policy_version`, `approval_scope`
- `decision`, `legal_basis_type`, `legal_basis_citation`, `retention_floor_rule`
- approver actor hash, approver role, approval timestamp, next review timestamp
- sealed evidence artifact ID and payload hash
- reason code, creator actor hash, created timestamp

Constraints:

- INSERT only after route-level validation; UPDATE and DELETE are denied.
- One active approval per `(gate_id, class_key, policy_version, approval_scope)`.
- Superseded approvals remain queryable and must link to the superseding approval ID.
- Class status cannot become `approved` unless all required approval records exist for that class.

### `retention_table_binding`

Every production table that contains personal data or evidence must have exactly one enabled binding before automated enforcement:

- `source_table`, `source_primary_key_columns`, `class_key`
- tenant column or explicit platform scope
- subject type/id handler
- time basis column or handler
- PII field map
- redaction handler, delete handler, legal-hold matcher
- owner spec, enabled state, policy version

Unbound or disabled bindings return `retention.binding_missing` and cannot be auto-deleted.

### `retention_binding_inventory`

Generated release inventory rows record every source that could contain personal data or evidence:

- `source_kind`, `source_name`, `owner_spec_id`, `primary_key_columns`, `tenant_scope_column`
- `contains_personal_data`, `contains_evidence`, `expected_class_key`
- `migration_version`, `event_schema_version`, `log_sink_name`, or `artifact_type` as applicable
- data governance approval ID, generated timestamp, generator version

The inventory is immutable per release candidate. A production deploy cannot proceed unless the completeness test proves every required source has exactly one enabled binding.

### `audit_event`

Audit rows are append-only and safe-field only:

- tenant scope: `tenant`, `platform_control`, or `cross_tenant_case`
- actor type/id/hash, capability, action, target type, target hash
- request/correlation/trace IDs, idempotency key hash
- result, reason code, `safe_delta`, before/after hashes
- IP/user-agent/device hashes only
- redaction version, retention class key, policy version

Application roles have INSERT and capability-scoped SELECT only. UPDATE, DELETE, and TRUNCATE are denied by grants and triggers. Break-glass maintenance cannot originate from an interactive web request and requires incident ID, two-person approval, and sealed evidence.

### Safe Audit Fields

Allowed:

- state/status/action names, result, reason code, validation code, API/app version, route key
- amounts in integer paise when needed for legal evidence, without payment credentials
- counts, quantities, opaque or hashed IDs, provider event ID hashes
- booleans such as step-up used, two-person approval used, legal hold matched, export sealed, object lock verified
- redaction markers that say a field was redacted without storing the value

Forbidden:

- raw phone, email, address, precise GPS, name, PAN, Aadhaar, DOB, UPI ID, card data, OTP, token, private key, provider secret, raw webhook body, raw support text, raw compliance query payload, raw export manifest, raw document text, raw OCR text, and arbitrary free text

### Sealed Evidence

`sealed_evidence_case` records case type, reference, legal basis, safe scope summary, creator, separate approver, state, review due date, and timestamps.

`sealed_evidence_artifact` records case, type, class key, safe summary, payload hash, server-side object URI, KMS key ID, object version ID, Object Lock mode/until, legal-hold status, job ID, verification timestamp, and expiry.

Raw object URIs are never returned to clients and never written to notifications, logs, metrics, traces, or general audit rows.

### Object Lock, KMS, IAM, Backup, and Recovery Contract

Production WORM behavior is blocked until GATE-052-004 is approved. The implementation contract is still deterministic:

- Object storage must use versioned buckets, server-side encryption with approved KMS keys, Object Lock metadata where `worm_required=true`, object tags for `class_key`, `policy_version`, `case_id_hash`, and `retention_artifact_type`, and explicit deny policies for raw public/bearer access.
- Object Lock mode, region, bucket names, KMS key owner, key rotation policy, backup retention, and recovery procedure are recorded in `production_approval_record` and sealed evidence. The spec does not hard-code those values before approval.
- IAM is separated into writer, verifier, downloader, legal-hold-manager, recovery-operator, and break-glass roles. No interactive web role can remove legal holds, shorten retain-until dates, delete object versions, or read raw object keys.
- KMS decrypt permission is unavailable to support-only roles. Compliance downloads use short-lived server-side streaming and never expose object URIs.
- Backup retention must be at least as long as the maximum approved WORM class it protects, or the class cannot be approved. Backup deletion must honor active legal holds.
- Recovery drills must restore sealed artifact metadata, object version ID, payload hash, KMS key reference, Object Lock state, audit decision rows, and download-denial history into an isolated environment and verify hash-chain integrity before production gate closure.

Verification runbook requirements:

1. Create synthetic sealed artifact for each WORM-required class in staging.
2. Verify version ID, KMS key ID, Object Lock mode, retain-until timestamp, legal-hold status, object tags, payload hash, and deny-public policy.
3. Attempt forbidden actions with support-only, admin-only, downloader, and writer roles; each must fail and emit safe denial audit.
4. Verify allowed streaming download requires authenticated session, active case grant, fresh step-up, one-time nonce, and replay denial.
5. Restore synthetic artifacts from backup into isolated recovery environment and prove hashes, object metadata, and audit seals match.
6. Record evidence in `production_approval_record` with sealed artifact references; metrics and dashboards must expose only safe hashes/counts.

### Legal Hold

`legal_hold` records scope type, tenant or platform case scope, subject hash, class key, date range, case ID, reason code, requester, separate approver, state, review due date, release requester, release approver, release reason, and lifecycle timestamps.

Constraints:

- Creator and approver must differ.
- Release requester and release approver must differ.
- Active legal holds cannot be hard-deleted.
- Legal-hold release removes hold state only; Object Lock retention remains until the retain-until date.

### Retention Decision

Every erasure, scheduled delete, cold migration, legal-hold review, and dry run writes an immutable `retention_decision` row before destructive action:

- source table, row reference hash, tenant, class, policy version
- decision source
- action: `physical_delete`, `minimize_then_delete`, `redact_in_place`, `retain_sealed_only`, `blocked_by_legal_hold`, `skip_unapproved_policy`, `dry_run_only`
- legal basis citation when used
- legal hold ID when blocked
- scheduled delete timestamp, completion timestamp, job ID, error code

## API Contract

All routes are under `/v1`, use V2-050 errors and cursor pagination, require correlation IDs, and emit success and denial audit events. Mutating routes require `Idempotency-Key`.

| Method | Path | Purpose | Capability | Controls |
|---|---|---|---|---|
| GET | `/v1/admin/retention/classes` | List class metadata and review status. | `retention.class.read` | Safe fields only. |
| POST | `/v1/admin/retention/classes` | Propose class or policy version. | `retention.class.propose` | Step-up `retention_policy_write`, reason, idempotency. |
| POST | `/v1/admin/retention/classes/{class_key}/approve` | Approve policy version. | `retention.class.approve` | Separate actor, legal basis, step-up. |
| GET | `/v1/admin/retention/table-bindings` | List bindings. | `retention.binding.read` | No raw PII samples. |
| POST | `/v1/internal/retention/decisions:classify` | Classify row for erasure/retention. | `system.retention.classify` | Service auth/mTLS, reload tenant server-side. |
| GET | `/v1/admin/retention/decisions` | Review decisions. | `retention.decision.read` | Tenant/date/class filters. |
| POST | `/v1/admin/legal-holds` | Request legal hold. | `legal_hold.create` | Step-up `legal_hold_write`, active case, reason. |
| POST | `/v1/admin/legal-holds/{id}/approve` | Activate hold. | `legal_hold.approve` | Separate approver, step-up. |
| POST | `/v1/admin/legal-holds/{id}/release` | Request release. | `legal_hold.release_request` | Step-up, release reason. |
| POST | `/v1/admin/legal-holds/{id}/release-approve` | Approve release. | `legal_hold.release_approve` | Separate approver, no active linked case. |
| GET | `/v1/admin/audit-events` | Tenant-safe audit timeline. | `audit.event.read.tenant` | Tenant predicate, no export. |
| POST | `/v1/admin/compliance/cases` | Create compliance case. | `compliance.case.create` | Step-up, legal basis, reason. |
| POST | `/v1/admin/compliance/cases/{id}/approve` | Approve case. | `compliance.case.approve` | Separate approver, step-up. |
| POST | `/v1/admin/compliance/queries` | Request structured query. | `compliance.query.request` | Active case, dry-run first. |
| POST | `/v1/admin/compliance/queries/{id}/approve` | Approve query. | `compliance.query.approve` | Separate approver, step-up. |
| GET | `/v1/admin/compliance/queries/{id}` | Read query status. | `compliance.query.read` | Case-scoped grant. |
| POST | `/v1/admin/compliance/exports/{artifact_id}/download` | Download sealed artifact. | `compliance.artifact.download` | Step-up, case grant, one-time stream. |
| POST | `/v1/admin/audit-seals/{batch_id}/verify` | Verify seal batch. | `audit.seal.verify` | Security/SRE only, no payload return. |

Stable errors include `retention.policy_not_approved`, `retention.class_disabled`, `retention.binding_missing`, `retention.protected_action_missing`, `retention.legal_hold_active`, `retention.object_lock_required`, `retention.disabled_strategy_mismatch`, `audit.required_unavailable`, `audit.unsafe_field_rejected`, `audit.append_only_violation`, `audit.seal_hash_mismatch`, `compliance.case_required`, `compliance.platform_case_required`, `compliance.two_person_required`, `compliance.query_scope_denied`, `compliance.query_scope_changed`, `compliance.raw_sql_forbidden`, `compliance.bearer_download_forbidden`, `artifact.download_replay`, `artifact.grant_expired`, `idempotency.key_reuse`, `idempotency.in_flight`, `unsafe_filter_rejected`, and `legal_hold.release_denied_active_case`.

### API Schemas, Status Codes, and Idempotency

Common request requirements:

- All admin routes require authenticated admin session, tenant/platform context, correlation ID, capability check, object predicate check, and denial audit event on failure.
- All mutating admin routes require `Idempotency-Key`, target-bound V2-026 step-up proof where listed, `reason_code`, and safe `operator_note_code`; arbitrary free text is rejected.
- Internal routes require service auth/mTLS, server-side tenant reload, no human bearer token, and a correlation ID.
- Error bodies use V2-050 problem+json with `type`, `title`, `status`, `code`, `correlation_id`, `safe_detail`, and optional `retry_after_seconds`.
- Cursor responses use `{ "items": [], "next_cursor": "opaque-or-null" }`; offset pagination is forbidden.

Idempotency behavior:

- Mutating routes use the shared V2-004 `idempotency_record (tenant_id, scope, key)`: `key` is the `Idempotency-Key`, `scope` is a server-derived route/action/target string, and `request_body_hash` is a server-computed fingerprint stored in the record rather than scope/key authority.
- Exact replay returns the original `200` or `201` response with `Idempotency-Replayed: true`.
- Same `(tenant_id, scope, key)` with a different stored fingerprint returns V2-004 `409 idempotency.key_reuse`.
- In-flight duplicate returns `409 idempotency.in_flight` with `retry_after_seconds`.
- Failed validation responses are not cached; committed `4xx` business denials are cached when they wrote an audit/decision row.

Common schema fragments:

```json
{
  "StepUpProof": {
    "protected_action": "retention_policy_write|legal_hold_write|compliance_case_write|compliance_query_approve|artifact_download|platform_audit_read|retention_job_replay",
    "proof_id": "stp_...",
    "target_type": "retention_class|legal_hold|compliance_case|compliance_query|artifact|audit_scope|job",
    "target_id": "string",
    "issued_at": "ISO-8601",
    "expires_at": "ISO-8601"
  },
  "SafeScope": {
    "tenant_id": "tenant id or null for platform_control",
    "scope_type": "tenant|platform_control|cross_tenant_case",
    "case_id": "case id required for platform/cross-tenant",
    "subject_hash": "sha256 hash or null",
    "class_keys": ["retention class keys"],
    "from": "ISO-8601 or null",
    "to": "ISO-8601 or null"
  },
  "ApprovalEvidenceRef": {
    "approval_id": "apr_...",
    "sealed_evidence_artifact_id": "sea_...",
    "payload_hash": "sha256:...",
    "policy_version": "string"
  }
}
```

Route contract matrix:

| Route | Request schema | Success response schema | Success statuses | Required denials and validation examples |
|---|---|---|---|---|
| `GET /v1/admin/retention/classes` | Query: `status`, `class_key`, `owner_spec_id`, `cursor`, `limit<=100`. | `RetentionClassPage { items: RetentionClassSummary[], next_cursor }`. | `200` | `403 retention.class.read_denied`; `422 pagination.limit_invalid`. |
| `POST /v1/admin/retention/classes` | `RetentionClassProposal { class_key, display_name, owner_spec_id, data_owner, data_subject_types[], legal_basis_type, legal_basis_citation, minimum_retention_rule, provisional_minimum_retention_days, warm_retention_days, erasure_strategy, worm_required, reason_code, step_up_proof }`. | `RetentionClassSummary`. | `201`, `200` replay | `400 retention.invalid_rule`; `403 retention.protected_action_missing`; `409 idempotency.key_reuse`; `422 retention.disabled_strategy_mismatch` when `disabled` has non-zero days. |
| `POST /v1/admin/retention/classes/{class_key}/approve` | `RetentionClassApproval { policy_version, approval_evidence_ref, legal_basis_citation, next_review_due_at, reason_code, step_up_proof }`. | `RetentionClassSummary` with `legal_review_status=approved`. | `200` | `403 compliance.two_person_required` if approver is proposer; `409 retention.policy_version_conflict`; `422 retention.approval_evidence_missing`. |
| `GET /v1/admin/retention/table-bindings` | Query: `source_kind`, `owner_spec_id`, `class_key`, `enabled`, `cursor`, `limit<=100`. | `TableBindingPage { items: RetentionTableBindingSummary[], inventory_counts, next_cursor }`. | `200` | `403 retention.binding.read_denied`; `409 retention.binding_inventory_missing`; no raw field samples allowed. |
| `POST /v1/internal/retention/decisions:classify` | `RetentionClassifyRequest { source_table, source_primary_key_hash, tenant_id, subject_hash, class_key_hint, action_candidate, time_basis_at, dry_run, reason_code, caller_spec_id }`. | `RetentionDecision { decision_id, class_key, policy_version, action, retain_until_at, legal_hold_id, scheduled_delete_at, error_code }`. | `201`, `200` replay | `401 service_auth_required`; `403 human_actor_forbidden`; `409 retention.binding_missing`; `422 retention.source_mismatch`. |
| `GET /v1/admin/retention/decisions` | Query: `tenant_id`, `class_key`, `action`, `from`, `to`, `cursor`, `limit<=100`. | `RetentionDecisionPage`. | `200` | `403 retention.decision.read_denied`; `422 date_range_too_large` when range exceeds 31 days without platform case. |
| `POST /v1/admin/legal-holds` | `LegalHoldCreate { safe_scope, class_key, date_range, case_id, reason_code, review_due_at, step_up_proof }`. | `LegalHoldSummary { id, state=requested }`. | `201`, `200` replay | `403 legal_hold.case_required`; `409 idempotency.key_reuse`; `422 legal_hold.scope_invalid`. |
| `POST /v1/admin/legal-holds/{id}/approve` | `LegalHoldApprove { approval_evidence_ref, reason_code, step_up_proof }`. | `LegalHoldSummary { state=active }`. | `200` | `403 compliance.two_person_required`; `409 legal_hold.state_conflict`; `422 approval_evidence_missing`. |
| `POST /v1/admin/legal-holds/{id}/release` | `LegalHoldReleaseRequest { release_reason_code, step_up_proof }`. | `LegalHoldSummary { state=release_requested }`. | `200` | `403 legal_hold.release_denied_active_case`; `409 legal_hold.state_conflict`. |
| `POST /v1/admin/legal-holds/{id}/release-approve` | `LegalHoldReleaseApprove { approval_evidence_ref, reason_code, step_up_proof }`. | `LegalHoldSummary { state=released }`. | `200` | `403 compliance.two_person_required`; `409 legal_hold.state_conflict`; `422 object_lock_retain_until_active` for object hold removal attempts. |
| `GET /v1/admin/audit-events` | Query: `tenant_id`, `scope_type`, `case_id`, `target_type`, `action`, `from`, `to`, `cursor`, `limit<=100`. | `AuditEventPage { items: SafeAuditEvent[], next_cursor }`. | `200` | `403 platform_case_required`; `422 date_range_too_large`; `422 unsafe_filter_rejected` for raw identifiers. |
| `POST /v1/admin/compliance/cases` | `ComplianceCaseCreate { case_type, legal_basis_type, legal_basis_citation, safe_scope_summary, review_due_at, reason_code, step_up_proof }`. | `ComplianceCaseSummary { state=requested }`. | `201`, `200` replay | `403 compliance.case.create_denied`; `422 legal_basis_missing`. |
| `POST /v1/admin/compliance/cases/{id}/approve` | `ComplianceCaseApprove { approval_evidence_ref, reason_code, step_up_proof }`. | `ComplianceCaseSummary { state=approved }`. | `200` | `403 compliance.two_person_required`; `409 compliance.case_state_conflict`. |
| `POST /v1/admin/compliance/queries` | `ComplianceQueryRequest { case_id, query_template_id, parameters, dry_run=true, result_page_size<=10000, reason_code }`. | `ComplianceQuerySummary { state=dry_run_ready|requested, estimated_rows, denied_fields[] }`. | `201`, `200` replay | `403 compliance.case_required`; `422 compliance.raw_sql_forbidden`; `422 compliance.query_scope_denied`; dry-run must precede executable request. |
| `POST /v1/admin/compliance/queries/{id}/approve` | `ComplianceQueryApprove { approval_evidence_ref, approved_scope_hash, reason_code, step_up_proof }`. | `ComplianceQuerySummary { state=approved|queued }`. | `200` | `403 compliance.two_person_required`; `409 compliance.query_scope_changed`; `422 approval_evidence_missing`. |
| `GET /v1/admin/compliance/queries/{id}` | Query: `include_results=false|true`, `cursor`, `limit<=10000`. | `ComplianceQueryStatus` or `ComplianceQueryResultPage`. | `200` | `403 compliance.case_grant_required`; `409 compliance.query_not_complete`; raw payload never returned. |
| `POST /v1/admin/compliance/exports/{artifact_id}/download` | `ArtifactDownloadRequest { case_id, one_time_nonce_hash, reason_code, step_up_proof }`. | `ArtifactDownloadResponse { stream_token_id, expires_at, payload_hash, object_version_id }`. | `200` | `403 compliance.bearer_download_forbidden`; `403 artifact.grant_expired`; `409 artifact.download_replay`; `422 retention.object_lock_required`. |
| `POST /v1/admin/audit-seals/{batch_id}/verify` | `AuditSealVerifyRequest { verification_mode=metadata_only|full_hash_chain, reason_code, step_up_proof }`. | `AuditSealVerifyResponse { batch_id, result, checked_rows, root_hash, mismatch_count }`. | `200` | `403 audit.seal.verify_denied`; `409 audit.seal_hash_mismatch`; no payload return. |

Concrete validation examples:

- `POST /retention/classes` with `erasure_strategy=disabled` and `provisional_minimum_retention_days=180` returns `422 retention.disabled_strategy_mismatch`.
- `POST /compliance/queries` with `query_template_id=raw_sql` returns `422 compliance.raw_sql_forbidden`.
- `GET /audit-events` with `email=customer@example.com` returns `422 unsafe_filter_rejected`.
- `POST /compliance/exports/{artifact_id}/download` with a valid artifact ID but no authenticated session returns `403 compliance.bearer_download_forbidden`.
- `POST /legal-holds/{id}/approve` by the creator returns `403 compliance.two_person_required`.

## Compliance Query and Export Controls

Compliance queries must use:

- active approved case
- allowlisted `class_keys`
- tenant IDs unless cross-tenant scope is explicitly approved
- bounded date range, default max 31 days
- hashed or opaque subject filters only
- allowlisted fields and indexed sort keys
- max 10,000 rows per page/export chunk

Raw SQL, arbitrary JSON path filters, raw subject identifiers, unbounded dates, offset pagination on hot audit tables, and arbitrary column sorting are forbidden.

No export or sealed artifact can be completed by bearer URL possession alone. Downloads require authenticated session, fresh step-up, active grant, one-time stream or authenticated redirect, replay denial, and access audit.

### Compliance Query Allowlist

Only the following reviewed views/functions can be used by `compliance.query_execute`. Each must be implemented as a reviewed database function or view owned by the data platform owner, with row-level predicates inside the function and no caller-supplied SQL fragments.

| Template ID | Reviewed view/function | Allowed class keys | Allowlisted fields | Indexed sort keys | Result schema | Denial cases |
|---|---|---|---|---|---|---|
| `audit_timeline_safe_v1` | `fn_compliance_audit_timeline_safe` | `general_audit_event`, `financial_audit_event`, `cert_in_security_log` | `occurred_at`, `tenant_id`, `scope_type`, `actor_type`, `actor_hash`, `capability`, `action`, `target_type`, `target_hash`, `result`, `reason_code`, `request_id_hash`, `correlation_id`, `policy_version` | `occurred_at`, `tenant_id`, `action`, `target_type` | `SafeAuditEvent[]` | raw actor ID, raw subject ID, unapproved platform scope, range > 31 days without case. |
| `retention_decisions_v1` | `fn_compliance_retention_decisions` | all non-disabled classes | `decision_id`, `tenant_id`, `source_table`, `row_reference_hash`, `class_key`, `policy_version`, `action`, `retain_until_at`, `scheduled_delete_at`, `legal_hold_id`, `error_code`, `created_at`, `completed_at` | `created_at`, `tenant_id`, `class_key`, `action` | `RetentionDecision[]` | unbound table, disabled class, raw primary key request. |
| `legal_hold_summary_v1` | `fn_compliance_legal_hold_summary` | all non-disabled classes | `legal_hold_id`, `state`, `scope_type`, `tenant_id`, `subject_hash`, `class_key`, `date_range_start`, `date_range_end`, `case_id`, `review_due_at`, `created_at`, `released_at` | `created_at`, `review_due_at`, `tenant_id`, `class_key`, `state` | `LegalHoldSummary[]` | active case missing, subject raw ID, release approval absent. |
| `sealed_artifact_manifest_safe_v1` | `fn_compliance_sealed_artifact_manifest_safe` | `sealed_compliance_artifact`, `customer_access_export_artifact`, `tenant_export_artifact`, WORM classes | `artifact_id`, `case_id`, `artifact_type`, `class_key`, `safe_summary`, `payload_hash`, `object_version_id_hash`, `kms_key_id_hash`, `object_lock_mode`, `retain_until_at`, `legal_hold_status`, `expiry_at`, `verified_at` | `created_at`, `expiry_at`, `case_id`, `class_key` | `SealedArtifactManifestSafe[]` | raw object URI/key request, Object Lock missing for WORM class, expired grant. |
| `approval_records_v1` | `fn_compliance_approval_records` | policy/gate metadata only | `approval_id`, `gate_id`, `class_key`, `policy_version`, `approval_scope`, `decision`, `legal_basis_type`, `legal_basis_citation`, `retention_floor_rule`, `approver_role`, `approved_at`, `next_review_due_at`, `sealed_evidence_payload_hash` | `approved_at`, `gate_id`, `class_key`, `approval_scope` | `ApprovalRecordSafe[]` | approver raw ID request, sealed payload request. |

Result page envelope:

```json
{
  "query_id": "cq_...",
  "template_id": "audit_timeline_safe_v1",
  "case_id": "case_...",
  "scope_hash": "sha256:...",
  "items": [],
  "next_cursor": "opaque-or-null",
  "result_payload_hash": "sha256:...",
  "redaction_version": "2026.06.v1"
}
```

Expected denial outcomes:

- Missing active approved case returns `403 compliance.case_required`.
- Requester approving their own query returns `403 compliance.two_person_required`.
- Template parameter requesting raw phone, email, address, object URI, raw support text, raw SQL, or arbitrary JSON path returns `422 compliance.query_scope_denied`.
- Query execution when approved scope hash differs from current request hash returns `409 compliance.query_scope_changed`.
- Cross-tenant query without platform case approval returns `403 compliance.platform_case_required`.

## DPDP Erasure Interaction

V2-027 must call `POST /v1/internal/retention/decisions:classify` before deleting, minimizing, redacting, sealing, or retaining any bound row.

If a row is inside an approved retention floor, the worker minimizes/redacts personal fields now, records the basis, and schedules physical delete after the floor unless the class is `redact_in_place`.

If a row is under legal hold, the worker records `blocked_by_legal_hold`, pauses the held step, and emits a safe denial event.

If the retention policy cannot be loaded or the class is unapproved, V2-027 fails closed into DPO review and does not delete by default.

## V2-053 Export Interaction

V2-053 must use:

- `privacy_request_metadata` for minimized request/status/class-result rows.
- `customer_access_export_artifact` for short-lived generated customer export artifacts.
- V2-052 audit classes for safe request, grant, download, expiry, deletion, and denial events.

Generated customer export artifacts expire after 72 hours by default and are deleted within 24 hours after download or expiry. Legal holds do not keep generated artifacts alive beyond artifact expiry; they affect source records and manifest summaries only.

V2-053 must not store raw object keys or bearer URLs in request rows, artifact rows, notifications, support notes, logs, metrics, traces, or audit rows.

## Permissions Matrix

| Action | Allowed capability | Explicitly denied | Required controls | Audit event |
|---|---|---|---|---|
| View tenant audit timeline | `audit.event.read.tenant` | Customers, riders, pickers, cross-tenant staff | Tenant predicate, safe fields, support case for support actors | `audit.event.viewed` |
| View platform/cross-tenant audit | `audit.event.read.platform_case` | Actor without active case grant | Active case, fresh step-up, two-person approval | `audit.event.platform_viewed` |
| Propose retention policy | `retention.class.propose` | Store actors, support-only actors | Fresh step-up, reason, citation draft | `retention.class.proposed` |
| Approve retention policy | `retention.class.approve` | Proposer, non-approver actors | Fresh step-up, two-person, legal basis | `retention.class.approved` |
| Create legal hold | `legal_hold.create` | Store actors, support-only actors | Active case, fresh step-up, reason | `legal_hold.requested` |
| Approve legal hold | `legal_hold.approve` | Creator, actors outside legal/compliance | Separate actor, step-up | `legal_hold.approved` |
| Release legal hold | `legal_hold.release_request` and `legal_hold.release_approve` | Same release actor, active-case conflict | Two-person, release reason | `legal_hold.released` |
| Request compliance query | `compliance.query.request` | Tenant operators, support-only actors | Active case, structured query, dry-run | `compliance.query.requested` |
| Approve compliance query | `compliance.query.approve` | Requester | Separate actor, step-up, no scope expansion | `compliance.query.approved` |
| Download sealed artifact | `compliance.artifact.download` | Bearer URL holder, expired grant | Fresh step-up, active case grant, one-time stream | `compliance.artifact.downloaded` |
| Replay retention job | `retention.job.replay` | Store actors, support-only actors | SRE approval, reason, idempotency | `retention.job.replayed` |
| Classify erasure row | `system.retention.classify` | Human actors, arbitrary service token | Service auth/mTLS, server-side binding reload | `retention.decision.recorded` |

## Admin and Support Workflows

V2-030 must treat V2-052 APIs as the only mutation path. Admin/support screens must display these state contracts and cannot infer or locally override retention decisions.

| Workflow | UI/API states | Required operator path | Blocked/denial state |
|---|---|---|---|
| Retention class proposal | `draft`, `submitted`, `blocked_pending_approval`, `approved`, `rejected`, `superseded` | Proposer submits safe fields, citation, reason, and step-up; separate approver attaches approval evidence. | Show `blocked_pending_approval` with gate IDs; hide production-enable controls. |
| Legal hold | `requested`, `active`, `release_requested`, `released`, `denied`, `expired_review_due` | Creator selects approved case and safe scope; approver differs; release requires separate request and approval. | Show `legal_hold.release_denied_active_case`; do not expose raw subject data. |
| Compliance case and query | `case_requested`, `case_approved`, `query_dry_run_ready`, `query_requested`, `query_approved`, `queued`, `completed`, `denied`, `revoked` | Request dry-run, review estimated rows/denied fields, obtain separate approval, then execute. | Show exact problem code and safe reason; no partial raw result display. |
| Sealed artifact download | `grant_required`, `step_up_required`, `ready`, `streaming`, `downloaded`, `expired`, `replayed_denied`, `revoked` | Authenticated actor with active case grant performs fresh step-up and one-time stream. | Bearer-only access shows `compliance.bearer_download_forbidden`; replay shows `artifact.download_replay`. |
| Retention job replay | `dry_run`, `pending_sre_approval`, `queued`, `running`, `completed`, `dlq`, `rolled_back` | SRE uses job replay capability with reason and approval record; replay must be tenant/class/window scoped. | Missing approval shows `retention.job_replay_denied`; broad replay request is rejected. |
| Support case grant | `no_grant`, `grant_requested`, `grant_active`, `grant_expired`, `grant_revoked` | Support actor must link an active support/compliance case and receive a scoped, time-limited grant. | Without grant, support sees safe blocked state and escalation link only. |

Runbook requirements:

- Case-grant runbook: how to request, approve, expire, and revoke support/compliance grants; maximum grant duration is 24 hours unless DPO approval record says otherwise.
- Denial triage runbook: map every stable error code to owner, expected operator response, customer-safe wording owner, and escalation path.
- Debug runbook: use correlation ID, audit event hash, decision ID, case ID, and safe source name only; raw PII and raw object keys are forbidden in tickets.
- Escalation runbook: DPO/privacy for erasure conflicts, legal/finance for statutory floors, security for IAM/Object Lock, SRE for job/availability, data platform for binding inventory.
- Replay runbook: retention jobs can replay only by `(tenant_id, class_key, window_start, window_end, job_id)` and must write new decisions rather than mutating old decisions.
- Revocation runbook: support grants, compliance query approvals, artifact download grants, and legal-hold release requests can be revoked before completion; revocation writes safe audit and blocks queued jobs.

## Background Jobs

| Job | Trigger | Required behavior |
|---|---|---|
| `retention.policy_seed_validate` | Migration and daily | Reject invalid approval state and disabled production bindings. |
| `retention.legal_review_check` | Daily | Alert before/after review due dates. |
| `retention.physical_delete_due` | Schedule | Dry-run until class approved; skip legal holds; record decisions. |
| `retention.cold_storage_migrate` | Schedule | Copy, hash, manifest, Object Lock verify before warm delete. |
| `retention.legal_hold_match_replay` | Hold activation/release | Recompute blocked/resumed decisions. |
| `audit.seal_batches` | Hourly | Hash chain and seal safe audit rows. |
| `audit.integrity_verify` | Daily | P0 on mismatch, freeze affected exports. |
| `compliance.query_execute` | Approved query | Use reviewed functions/views only; no partial download. |
| `sealed_artifact.object_lock_verify` | Artifact created and daily | Verify mode, version, retain-until, legal hold status. |
| `sealed_artifact.expire` | Daily | Delete only after expiry, Object Lock, and legal holds allow. |

Worker rules:

- Reload tenant/object ownership from trusted rows.
- Process one tenant per unit and clear tenant context after each unit.
- Use leases per class/tenant/window.
- Record a decision before destructive changes.
- Dry-run output contains counts and hashes, not raw PII.

## Rollback and Degraded Mode Behavior

Fail-closed invariants:

- If audit write or audit seal prerequisites are unavailable for a required state-changing route, the route fails closed and returns `audit.required_unavailable`; no source mutation commits without required audit.
- If retention policy, table binding, legal hold matcher, or approval record cannot be loaded, destructive workers record `dry_run_only` or DLQ and make no destructive change.
- If V2-026 protected-action registry/proof verification is unavailable, protected admin mutations, platform audit reads, legal-hold approvals, compliance query approvals, artifact downloads, and retention job replays fail closed.
- If Object Lock/KMS verification is unavailable for a WORM-required class, cold migration, warm delete, artifact download, and object legal-hold release fail closed with `retention.object_lock_required`.
- If V2-051 event publication is unavailable, domain mutation may commit only when required audit rows are durably written and the outbox stores validate-only retry records; downstream analytics must treat the event stream as degraded.

Degraded read behavior:

- Tenant audit timeline reads may continue from immutable `audit_event` rows when safe-field filters and tenant predicates are available.
- Compliance queries, platform/cross-tenant audit reads, and sealed artifact downloads are disabled during degraded mode unless SRE and security approve a sealed break-glass case.
- Admin UI must show `degraded_mode=true`, disabled action controls, owner, incident ID, and next review time.

Rollback procedure:

1. Disable `compliance_query_exports_enabled`, `compliance_query_enabled`, `retention_physical_delete_enabled`, `retention_cold_storage_migrate_enabled`, `legal_hold_admin_enabled`, and `retention_policy_admin_enabled` for the affected tenant/class cohort.
2. Stop job leases by tenant/class/window; in-flight jobs complete current transaction or DLQ before the next unit.
3. Keep audit append-only enforcement, safe-field redaction, legal-hold checks, decisions, and sealed evidence metadata readable.
4. Run `audit.integrity_verify`, `retention.policy_seed_validate`, table-binding completeness validation, and dry-run retention report.
5. Revoke outstanding compliance query approvals and artifact download grants for the affected cohort unless incident owner records an exception.
6. Record rollback evidence, affected counts, safe hashes, incident ID, owner, and reopen gate IDs.

## Feature Flags

Default false:

- `retention_policy_admin_enabled`
- `legal_hold_admin_enabled`
- `compliance_query_enabled`
- `compliance_query_exports_enabled`
- `audit_worm_sealing_enabled`
- `retention_cold_storage_migrate_enabled`
- `retention_physical_delete_enabled`

Non-flagged invariants:

- audit append-only enforcement
- safe-field redaction
- RLS and object predicates
- legal-hold checks in classification
- denial audit events

## Event and Analytics Contracts

V2-052 events are operational compliance events, not customer behavior analytics. Production emission to downstream consumers is blocked until V2-051 schema registration, PII classification, fixtures, validate-only pass, replay contract, and consumer ownership are evidenced.

Common event envelope:

```json
{
  "event_id": "evt_...",
  "event_name": "retention.class.approved",
  "schema_version": "2026.06.v1",
  "occurred_at": "ISO-8601",
  "producer": "v2-052-api|v2-052-job|v2-052-audit-writer",
  "tenant_scope": "tenant|platform_control|cross_tenant_case",
  "tenant_id": "tenant id or null",
  "case_id": "case id or null",
  "correlation_id": "string",
  "idempotency_key_hash": "sha256 or null",
  "payload": {},
  "pii_class": "safe_operational_metadata",
  "redaction_version": "2026.06.v1"
}
```

| Event name | Producer | Consumers | Payload fields | Error/replay behavior | Owner | Privacy constraints |
|---|---|---|---|---|---|---|
| `retention.class.proposed` | V2-052 API | V2-030 admin, compliance ops, audit warehouse | `class_key`, `policy_version`, `owner_spec_id`, `legal_basis_type`, `status`, `reason_code` | Validate-only until V2-051 registration; replay by event ID. | Privacy/compliance owner | No legal opinion payload, no raw approver ID. |
| `retention.class.approved` | V2-052 API | V2-027, V2-053, V2-061, V2-030, SRE dashboards | `class_key`, `policy_version`, `approval_id`, `approved_at`, `next_review_due_at`, `worm_required`, `strategy` | If outbox publish fails, class approval commits only with durable outbox retry and audit row. | Privacy/compliance owner | Approval evidence only by sealed artifact hash. |
| `retention.binding.validation_failed` | V2-052 validator | Source spec owner, SRE, data governance | `source_kind`, `source_name`, `owner_spec_id`, `failure_code`, `class_key`, `policy_version` | P0/P1 alert depending on production cohort; replay after inventory change. | Data platform owner | No raw row data or sampled PII. |
| `retention.decision.recorded` | V2-052 internal API/job | V2-027, V2-053, compliance ops, audit warehouse | `decision_id`, `tenant_id`, `source_table`, `row_reference_hash`, `class_key`, `policy_version`, `action`, `retain_until_at`, `legal_hold_id`, `error_code` | Decision row is source of truth; event replay reads immutable decision. | Privacy/compliance owner | Hashes only for rows/subjects. |
| `legal_hold.requested` | V2-052 API | Legal/compliance ops, V2-030, SRE dashboards | `legal_hold_id`, `case_id`, `scope_type`, `tenant_id`, `subject_hash`, `class_key`, `review_due_at`, `state` | Failed publish retries; legal hold state not active until DB transaction commits. | Legal/compliance owner | Safe scope only. |
| `legal_hold.approved` | V2-052 API | V2-027, retention jobs, V2-030, compliance ops | `legal_hold_id`, `approval_id`, `case_id`, `class_key`, `state=active`, `review_due_at` | Triggers legal-hold replay job; replay idempotent by hold ID and policy version. | Legal/compliance owner | No raw subject identifiers. |
| `legal_hold.released` | V2-052 API | V2-027, retention jobs, V2-030, compliance ops | `legal_hold_id`, `release_approval_id`, `case_id`, `class_key`, `released_at` | Triggers replay; Object Lock retain-until remains independent. | Legal/compliance owner | Release reason code only. |
| `audit.event.viewed` | V2-052 API | Audit warehouse, security monitoring | `scope_type`, `tenant_id`, `case_id`, `filter_hash`, `row_count`, `result` | Denials are emitted even when read fails. | Security owner | No returned audit payload in event. |
| `compliance.query.requested` | V2-052 API | Compliance ops, V2-030, SRE dashboards | `query_id`, `case_id`, `template_id`, `scope_hash`, `dry_run`, `estimated_rows` | Execution blocked until approved; scope hash protects against changes. | Compliance ops owner | Denied fields listed by field key only. |
| `compliance.query.approved` | V2-052 API | Compliance job, V2-030, audit warehouse | `query_id`, `approval_id`, `approved_scope_hash`, `expires_at` | Scope mismatch returns `409` and emits denial audit. | Compliance ops owner | No query result payload. |
| `compliance.artifact.downloaded` | V2-052 API | Audit warehouse, compliance ops, security monitoring | `artifact_id`, `case_id`, `download_grant_id`, `actor_hash`, `payload_hash`, `result` | Replay denied event emitted for duplicate nonce. | Security owner | No object URI, no raw payload. |
| `audit.seal.verified` | V2-052 job/API | Security, SRE dashboards, audit warehouse | `batch_id`, `root_hash`, `checked_rows`, `mismatch_count`, `result` | Mismatch freezes affected exports and opens P0. | Security owner | Hashes/counts only. |
| `retention.job.replayed` | V2-052 job/API | SRE, compliance ops, audit warehouse | `job_id`, `tenant_id`, `class_key`, `window_start`, `window_end`, `approval_id`, `result_counts` | Replay writes new decisions; never mutates old decisions. | SRE/data platform owner | Counts and hashes only. |

Event validation requirements:

- V2-051 schema fixtures must include success and denial examples for every event above.
- Each payload field must be classified as `safe_operational_metadata`; any field reclassified as PII blocks production emission.
- Replay must be deterministic from source-of-truth tables and must not query logs, traces, or support notes.
- Consumers must treat missing V2-052 events as degraded and reconcile from source-of-truth APIs rather than inferring compliance state.

## Observability

Metrics:

- `zapna_audit_events_total`
- `zapna_audit_write_failures_total`
- `zapna_audit_unsafe_fields_rejected_total`
- `zapna_audit_seal_lag_seconds`
- `zapna_audit_seal_verification_failures_total`
- `zapna_retention_decisions_total`
- `zapna_retention_delete_lag_seconds`
- `zapna_retention_job_dlq_total`
- `zapna_retention_class_legal_review_overdue_total`
- `zapna_legal_holds_active`
- `zapna_compliance_queries_total`
- `zapna_compliance_export_bytes_total`
- `zapna_compliance_download_denials_total`
- `zapna_object_lock_failures_total`

Allowed metric labels:

- Low-cardinality labels only: `env`, `region`, `tenant_cohort`, `class_key`, `policy_version`, `job_name`, `route_key`, `result`, `error_code`, `scope_type`, `event_name`, `owner_team`.
- Forbidden labels: actor ID/hash, subject hash, row hash, object key, request ID, correlation ID, support ticket ID, case ID, phone, email, address, GPS, token, free text.
- `tenant_id` is forbidden as a metric label; use pre-approved `tenant_cohort` only.

Logs and traces must include correlation IDs and safe hashes only. Raw PII, raw query payloads, object URLs, tokens, secrets, and export contents are forbidden.

Alerts:

| Alert | Severity | Threshold | Owner | Required action |
|---|---|---:|---|---|
| Audit write failure for required source mutation | P0 | `zapna_audit_write_failures_total > 0` in 5 minutes for production cohort | Security and owning route team | Fail closed affected mutation routes, open incident, verify no unaudited commit. |
| Audit seal hash mismatch | P0 | `zapna_audit_seal_verification_failures_total > 0` | Security | Freeze affected exports, disable compliance downloads, run integrity verify. |
| WORM-required artifact missing verified Object Lock metadata | P0 | `zapna_object_lock_failures_total > 0` for WORM class | SRE/security | Disable cold migration/downloads for class, verify object metadata. |
| Successful cross-tenant query without approved case | P0 | any event where `scope_type=cross_tenant_case` and case approval missing | Compliance/security | Revoke query grants, audit access, incident review. |
| Protected-action registry/proof missing | P0 | protected admin route succeeds without V2-026 proof or registry row | Identity/security | Disable route flag and run route-diff tests. |
| Unsafe audit field rejection in production | P1 | `zapna_audit_unsafe_fields_rejected_total > 0` in 15 minutes | Security/data governance | Keep rejecting, page owning service if repeated. |
| Retention delete lag | P1 | approved class `zapna_retention_delete_lag_seconds > 604800` | SRE/data platform | Pause rollout expansion, inspect legal holds/DLQ. |
| Legal hold review overdue | P1 | `zapna_retention_class_legal_review_overdue_total > 0` or active hold past review date | Legal/compliance | Notify approver, block release/deletion expansion. |
| Retention job DLQ | P1 | `zapna_retention_job_dlq_total > 0` for production cohort | SRE/data platform | Stop new leases for affected class/window and triage. |

Dashboards:

| Dashboard | Owner | Panels | Production gate |
|---|---|---|---|
| Audit Integrity | Security | audit writes, unsafe-field rejections, seal lag, seal verification failures, append-only violations, denied reads | GATE-052-012 |
| Retention Enforcement | SRE/data platform | decisions by action/class/cohort, delete lag, DLQ, dry-run vs active counts, binding gaps | GATE-052-012 |
| Legal Holds | Legal/compliance | active holds, overdue reviews, release requests, hold replay lag, blocked delete counts | GATE-052-012 |
| Compliance Queries and Downloads | Compliance/security | cases, queries by state, denied fields, export bytes, download denials, replay denials | GATE-052-012 |
| Object Lock and Recovery | SRE/security | object lock verification failures, WORM artifact counts, backup age, recovery drill status | GATE-052-012 |

SLOs:

- Required audit write availability: 99.95 percent monthly for production mutation paths after production enablement.
- Audit seal lag: p95 under 15 minutes and max under 60 minutes for production cohorts.
- Retention dry-run report freshness: daily by 06:00 Asia/Kolkata.
- Approved retention delete lag: p95 under 7 days after retain-until date, excluding active legal holds.
- Compliance query dry-run latency: p95 under 5 minutes for <=10,000 estimated rows.
- Object Lock verification freshness: daily for WORM artifacts and immediately before sealed artifact download or warm-row delete.

## Testing Plan

Unit tests:

- retention rule resolution and longest-floor selection
- approval preconditions
- redaction allowlist/denylist fixtures
- structured query validator
- legal-hold matcher
- policy, hold, query, artifact state machines

API contract tests:

- Every route in the API contract matrix has success, auth denial, capability denial, validation denial, correlation ID, problem+json, and audit success/denial assertions.
- Every mutating route has exact idempotency replay, key conflict, in-flight duplicate, and missing `Idempotency-Key` tests.
- Cursor routes reject offset parameters, invalid cursors, and `limit>100` or `limit>10000` as defined by route.
- Protected admin routes fail closed when V2-026 proof is missing, expired, not target-bound, reused, or registry row is absent.
- Internal classify route rejects human sessions, arbitrary service tokens, tenant mismatch, and unbound sources.

Integration tests:

- audit append-only grants/triggers
- source mutation plus audit transaction boundary
- RLS predicates for tenant audit timeline
- sealed payload stored outside general audit
- Object Lock fake verifies mode/version/retain-until/legal-hold state
- retention delete skips unapproved classes and legal holds
- cold migration copy/hash/manifest/Object Lock before warm delete

Golden legal-calendar fixtures:

- LC-052-001 through LC-052-010 must be implemented as deterministic tests using fixed Asia/Kolkata local dates.
- Tests must assert selected floor basis, computed retain-until timestamp, action, legal-hold override, and recorded `retention_decision` fields.
- A test must prove `financial_invoice` uses the later of GST annual-return due date plus 72 months and financial-year-end plus eight financial years under provisional config.
- A test must prove leap-day fixed-day calculations match LC-052-009.

Permission tests:

- every matrix row has allow and deny coverage
- deny same-tenant actor without capability
- deny cross-tenant actor
- deny missing or expired step-up
- deny self-approval
- deny support without case
- deny bearer-only artifact download and replay

Compliance query allowlist tests:

- Every allowed template has valid parameter, denied raw SQL, denied arbitrary JSON path, denied raw subject identifier, denied unbounded date, denied non-index sort, cross-tenant-without-case denial, and result schema fixture tests.
- `approved_scope_hash` mismatch between request and approval returns `409 compliance.query_scope_changed`.
- Result pages never include raw object URI, raw support text, raw query payload, phone, email, address, GPS, PAN, Aadhaar, OTP, token, or private key.

Concurrency tests:

- legal hold racing physical delete
- policy approvals racing same class version
- query approval scope changed during approval
- crash after cold copy before manifest verify
- crash after manifest verify before warm delete
- object legal-hold release racing artifact expiry

Inventory, runbook, dashboard, and rollback verification tests:

- Production table inventory completeness test fails when a personal/evidence source is missing, has zero bindings, has multiple enabled bindings, references disabled/unapproved class, or lacks owner approval.
- Object Lock fake or approved staging test verifies mode, version ID, retain-until, legal-hold status, KMS key reference, deny-public policy, and recovery restore hash match.
- Catalog image enrichment binding tests fail when any required catalog image table, event stream, log sink, metric stream, support-safe export artifact, source manifest artifact, or `external_provider_fetch` upload artifact has zero enabled bindings, more than one enabled binding, or a class other than the expected V2-052 class key.
- Dashboard smoke verifies all required dashboard panels load from safe metrics and contain no forbidden labels.
- Alert smoke injects synthetic audit write failure, seal mismatch, Object Lock failure, binding gap, and DLQ signals and proves the correct owner/severity.
- Support/admin runbook smoke covers case grant, denial triage, escalation, replay, revocation, and blocked UI state display.
- Rollback drill starts a staged tenant/class cohort, disables flags, drains/DLQs jobs, revokes grants, runs integrity verification, and records safe evidence.

Acceptance criteria:

- All production personal/evidence tables have bindings before automated enforcement.
- No approved class lacks legal basis, reviewer, review date, next review date, and policy version.
- Audit append-only and safe-field redaction are enforced by tests.
- Sealed evidence contains full payloads; general audit contains only safe summaries/hashes.
- Cross-tenant compliance requires case, step-up, two-person approval, reason, scope, and access audit.
- Legal holds pause erasure, physical delete, cold purge, and object legal-hold removal.
- V2-027 erasure minimizes retained data now and schedules deletion at approved floor.
- Object Lock metadata is verified before WORM artifact download or warm row deletion.
- V2-026 actions and V2-051 events are registered before production use.
- Dashboards, alerts, runbooks, and rollback drills are exercised in staging.
- The spec is not production-ready until GATE-052-001 through GATE-052-014 have `approved` production approval records.
- Every API route has request/response fixtures, status-code assertions, validation examples, idempotency tests, and denial audit tests.
- Legal-calendar fixtures LC-052-001 through LC-052-010 pass exactly and are included in release evidence.
- Compliance queries execute only through allowlisted reviewed views/functions and denial outcomes match this spec.
- Object Lock/KMS/IAM/backup/recovery runbook evidence is sealed and referenced by approval records before WORM behavior is enabled.
- Admin/support surfaces show blocked states and cannot mutate policy, hold, query, artifact, or job state outside V2-052 APIs.
- Conservative default classes can be seeded and exercised in dry-run with the required evidence fields, while ambiguous tax/payment/legal-hold dependencies route to review and production enforcement remains blocked until the relevant approval gates close.

## Rollout Plan

1. Add expand-only migrations for V2-052 tables, indexes, grants, and triggers.
2. Seed retention classes as `blocked_pending_approval`, `proposed_pending_approval`, or `disabled`.
3. Enable safe audit writer in staging with synthetic data and unsafe-field denial tests.
4. Enable policy admin and legal hold admin in staging with disabled production flags.
5. Run retention classification dry-run across seed bindings.
6. Enable audit sealing in staging with fake or approved test Object Lock configuration.
7. Enable structured compliance query workflow in staging with synthetic data.
8. Run cold migration dry-run; do not warm-delete until Object Lock and legal gates pass.
9. Enable physical delete only for approved classes with signed dry-run evidence.
10. Run production smoke before tenant/class rollout.

Production cohort criteria:

- Cohort key is `(tenant_cohort, class_key, source_kind, source_name, policy_version)`.
- First production cohort can include only one tenant cohort, one approved class, and sources whose binding inventory, owner approval, V2-026 protected actions, V2-051 events, V2-030 UI states, dashboards, alerts, runbooks, staging smoke, rollback drill, and recovery drill are approved.
- Promotion from dry-run to active enforcement requires seven consecutive daily dry-runs with zero binding gaps, zero unsafe audit fields, zero Object Lock verification failures, zero unapproved-policy skips, and no P0/P1 open incidents for that cohort.
- Expansion requires DPO/privacy, SRE, and data platform approval records referencing the cohort dry-run report hash.
- Abort thresholds: any P0 alert, any audit write failure for required mutation, any Object Lock verification failure for WORM class, any cross-tenant query without approved case, binding completeness mismatch, delete lag above SLO for two consecutive days, or unsafe-field rejection repeated after owner notification.

Rollback:

- Disable `compliance_query_exports_enabled`, `compliance_query_enabled`, `retention_physical_delete_enabled`, and `retention_cold_storage_migrate_enabled`.
- Keep audit append-only, legal holds, decisions, and sealed evidence visible.
- Drain or DLQ in-flight jobs with checkpoint evidence.
- Run integrity verification and dry-run report after rollback.

## Remaining Production Gates

V2-052 remains blocked for production until each gate has an `approved` production approval record and sealed evidence reference:

- GATE-052-001: DPO/privacy DPDP retention exceptions, erasure conflict behavior, minimization, and SLA approval.
- GATE-052-002: Finance/legal/CA retention floor and legal-calendar basis approval.
- GATE-052-003: Legal/compliance PMLA/RBI KYC applicability and merchant disclosure decision.
- GATE-052-004: Security/SRE/legal Object Lock, KMS, IAM, backup retention, and recovery runbook approval.
- GATE-052-005: Complete production table/event/log/artifact inventory and exactly one enabled binding per personal/evidence source.
- GATE-052-006: V2-026 protected-action registry rows, route-diff tests, and target-bound proof evidence.
- GATE-052-007: V2-051 event schema rows, PII classifications, fixtures, validate-only pass, and replay contract.
- GATE-052-008: V2-027 erasure integration, fail-closed DPO review, and deterministic retention decision tests.
- GATE-052-009: V2-053/V2-061 export integration, artifact expiry, and no-bearer download tests.
- GATE-052-010: V2-030 admin UI state contract and support/compliance runbook evidence.
- GATE-052-011: Executed staging smoke for audit writer, policy admin, legal holds, compliance queries, retention jobs, and Object Lock fake/approved test config.
- GATE-052-012: Dashboard, metric-label privacy, alert owner, threshold, and on-call evidence.
- GATE-052-013: Rollback, degraded-mode, and recovery drill evidence.
- GATE-052-014: Catalog image enrichment source/license/review/takedown/support-export/event/log/artifact inventory, Open Food Facts and GS1/DataKart licensed-media evidence, `external_provider_fetch` upload artifact bindings, and exactly one enabled binding per required source.

No implementation or support artifact outside this spec is sufficient by itself to close a gate; the closure source of truth is the V2-052 `production_approval_record`.
