spec_id: V2-053
title: DPDP Section 11 Access Information and Customer Data Export
contract_status: implementation_contract_repaired_for_disabled_flag_build
production_enablement_status: blocked_pending_named_dpo_support_privacy_and_operational_gate_evidence
readiness_label: not_production_ready
source_v2_spec: specs_v2/V2-053-dpdp-11-right-to-access-data-portability-export.md
worker_source: blocked_unblock_work/V2-053
generated_at: 2026-06-13
official_source_access_date: 2026-06-16
autonomous_decisions:
  - Split implementation-contract completeness from production enablement.
  - Treat Section 11 as an access-information summary; row-level archive is Zapna voluntary/product behavior unless counsel approves different wording.
  - Require authenticated session plus fresh V2-026 target-bound step-up for request creation, on-behalf approval, DPO review approval, rebuild, and download grant issue.
  - Forbid bearer download links and raw signed URLs in every client, notification, support, audit, log, metric, trace, fixture, and dashboard surface.
  - Scope every request to exactly one customer in one tenant; V2-027 erasure and V2-061 tenant export remain separate products.
  - Support may collect and link the ticket only; DPO/privacy operators own on-behalf creation and second-person approval.
  - DPO review is conditional and entered only when deterministic rules require it.
  - Keep all production customer traffic disabled until the blocked decisions and gate evidence in this spec close.
official_sources_used:
  - source: https://www.meity.gov.in/static/uploads/2024/06/2bf1f0e9f04e6fb4f8fef35e82c42aa5.pdf
    access_date: 2026-06-13
  - source: https://www.indiacode.nic.in/handle/123456789/22037?view_type=browse
    access_date: 2026-06-13
  - source: https://www.meity.gov.in/static/uploads/2025/11/53450e6e5dc0bfa85ebd78686cadad39.pdf
    access_date: 2026-06-13
  - source: https://www.meity.gov.in/static/uploads/2025/11/c56ceae6c383460ca69577428d36828b.pdf
    access_date: 2026-06-13
  - source: https://www.meity.gov.in/static/uploads/2025/12/3c7ebbae0e5456f493f486e6845df86b.pdf
    access_date: 2026-06-13
  - source: https://egazette.gov.in/WriteReadData/2025/267647.pdf
    access_date: 2026-06-16
  - source: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/acts/2017_CGST_act/active/chapter8/section36_v1.00.html
    access_date: 2026-06-16
  - source: https://www.rbi.org.in/CommonPerson/english/scripts/notification.aspx?id=2607
    access_date: 2026-06-16
feature_flags:
  - dpdp_access_export.enabled
  - dpdp_access_export.self_serve_enabled
  - dpdp_access_export.operator_on_behalf_enabled
  - dpdp_access_export.download_stream_enabled
  - dpdp_access_export.include_optional_classes_enabled
  - dpdp_access_export.cost_guard_enforced
  - dpdp_access_export.notifications_enabled
  - dpdp_access_export.legacy_endpoint_disabled
---

## Summary

V2-053 defines a customer-level DPDP access-information request and secure voluntary customer archive workflow. A customer can request a Section 11-style access summary for one tenant account and may also request a machine-readable archive as Zapna product behavior. The implementation verifies identity with fresh target-bound step-up, packages only registered customer-scoped data classes, redacts unsafe data, delivers artifacts only through authenticated server-streamed grants, deletes generated content within deterministic windows, and retains only audit-safe metadata.

This spec is not production-ready. It is an implementation contract that may be built only behind disabled production flags. Production customer traffic remains blocked until the named DPO/support/privacy/compliance decisions and operational evidence listed under BLOCKED DECISIONS and Production Enablement Gates are closed.

## MVP / Phase Classification

Wave 6 compliance/legal-gated. Not a pilot MVP blocker unless the privacy/compliance owner explicitly reclassifies it. Engineering must not interpret this document as production approval.

## Goals

- Provide one tenant-scoped customer access-information request workflow.
- Generate a mandatory access summary covering personal-data categories, processing purposes, sharing recipients/processors, and safe exclusion explanations.
- Generate a machine-readable archive as voluntary product behavior without claiming Section 11 independently mandates a full row-level export.
- Define the source of truth, legal/product basis, identity verification, permissions, data package scope, retention, deletion, auditability, support/admin workflows, APIs, events, analytics, monitoring, rollback, degraded mode, rollout, and deterministic tests.
- Keep V2-053 separate from V2-027 erasure/account deletion and V2-061 tenant/offboarding export.

## Non-goals

- Erasure, consent withdrawal, provider redaction, phone lock, or account deletion from V2-027.
- Tenant/offboarding export, full PII tenant bundle, or owner-initiated tenant archive from V2-061.
- Cross-tenant customer consolidation.
- Direct transfer to another grocery platform.
- Synchronous large export generation.
- Exporting other customers, riders, pickers, operators, tenant staff, internal notes, secrets, payment secrets, raw fraud-model internals, or security internals except as minimized registered summaries.
- Support-agent artifact access.
- Legal advice or autonomous DPDP/legal approval.
- AI/RAG/LLM use. No AI system may classify, summarize, redact, or package V2-053 data without a separate approved spec.

## Legal and Product Posture

- Access summary: implemented as a Section 11-style access-information response for the authenticated Data Principal.
- Row-level archive: voluntary Zapna product behavior, not described as a standalone Section 11 full-copy mandate unless counsel approves revised wording.
- Purpose limitation: generated artifacts exist only to fulfill the customer request; they are not reused for analytics, training, support convenience, or merchant reporting.
- Production copy, help-center text, notification copy, and operator macros require dated counsel/privacy approval before customer enablement.
- If official DPDP commencement, rules, or Section 11 interpretation changes after the source access date above, production enablement is blocked until counsel refreshes the posture.
- Conservative default authority: until named DPO/legal approval replaces it, user decision `PRIVACY-RETENTION-DEFAULTS-2026-06-16` authorizes implementation of disabled-flag schemas, export registry rows, packaging jobs, dry-run deletion/proof jobs, retention eligibility checks, review queues, and no-bearer secure delivery using official DPDP/GST/RBI-backed defaults.
- The conservative default does not approve production customer traffic, production statutory wording, destructive deletion, live legal-hold enforcement, or final financial/payment retention floors.
- Each access summary, export class result, manifest, and artifact deletion decision must include the default evidence fields from V2-052 where applicable: `purpose`, `data_category`, `legal_basis_code`, `consent_state`, `retention_class`, `ttl_rule`, `deletion_or_redaction_behavior`, `export_behavior`, `support_admin_visibility`, `grievance_contact_route`, `processor_vendor_register_ref`, and `audit_id`.

## Dependencies

Hard upstream:

- V2-004 for API envelope, auth context, tenant context, RLS, idempotency, cursor pagination, non-disclosing errors, and RFC7807-style problem details.
- V2-026 for canonical identity/session/device binding, fresh proof, action registry, single-use target-bound step-up tokens, rate limits, and route-diff tests.
- V2-029 for encrypted object storage, malware scanning, KMS, lifecycle expiry, deletion proof, and storage reconciliation.
- V2-042 for support ticket linkage, DPO/support case handling, safe support messaging, and support workflow evidence.
- V2-048 for feature flags and kill switches.
- V2-051 for event/schema registry, event outbox, audit/event privacy validation, and archive schema versioning.
- V2-052 for retention classes, legal holds, sealed evidence, audit-safe metadata, source-record eligibility, and deletion evidence.

Export-source owner dependencies:

- V2-003/V2-024 for order, cart, catalog-line, fulfillment, and inventory-derived customer records.
- V2-011 for customer notification delivery metadata.
- V2-012/V2-040 for payment, refund, invoice, and tax-document summaries.
- V2-014 for customer address/geocode records.
- V2-027 for consent, erasure, and account-deletion state interaction.
- V2-038 for returns/refunds data.
- V2-043 for minimized risk/security decision summaries.
- V2-044 for wallet ledger summaries.
- V2-046 for restricted-SKU customer proof summaries.
- V2-055 for phone-change history.
- V2-061 for tenant/offboarding export exclusion boundaries.

If an owner spec does not expose a V2-053-safe export view, the class result is `excluded` with reason `source_contract_not_ready`; the packager must not query implementation tables directly.

## Source of Truth

| Domain | Source of truth | Read/write owner | V2-053 rule |
|---|---|---|---|
| Request workflow | `dpdp_access_export_request` | V2-053 privacy service | Sole source for request status, active request uniqueness, SLA, review routing, and active artifact pointer. |
| Generated artifact metadata | `dpdp_access_export_artifact` | V2-053 privacy service + V2-029 storage proof | Sole source for artifact generation, scan, availability, expiry, hash, deletion state, and storage-key hash. |
| Export class eligibility | `dpdp_access_export_class_registry` | Platform privacy admin with DPO/security approval | Sole V2-053 registry for class enablement, schema version, retention class, predicate, redaction, fixture, and DPO-review requirement. |
| Source records | Owner specs listed in the export class registry | Owner spec services | V2-053 reads only approved export views by `(tenant_id, customer_id)` and never treats analytics/cache/search as source of truth. |
| Identity/session/step-up | V2-026 | Identity service | V2-053 consumes target-bound proof only; it never stores OTPs, passwords, raw device identifiers, or step-up secrets. |
| Retention/legal hold | V2-052 | Retention/evidence service | V2-053 calls V2-052 before packaging each class and before deleting generated artifacts. Conservative default classes may drive dry-run/build behavior; ambiguous tax/payment/legal-hold dependencies route the class/request to DPO review. |
| Artifact bytes | V2-029 encrypted object storage | Storage service | V2-053 stores only storage-key hashes and proof IDs; no raw object key is persisted in ordinary DB rows, logs, or events. |
| Events/audit | V2-051 event outbox and audit ledger | Event/audit platform | Every state-changing action writes audit and emits registered events after DB commit. |

## Deterministic Constants

All stored deadlines use UTC ISO-8601 timestamps. UI may display the customer's locale, but comparisons, tests, metrics, and audit use UTC.

| Constant | Value | Enforcement |
|---|---:|---|
| Request SLA | 30 calendar days from `created_at` | `sla_deadline_at = created_at + 30d`; P1 on any breach. |
| Target ready warning | 27 calendar days from `created_at` | `target_ready_at = created_at + 27d`; P2 if not ready/reviewed by then. |
| Artifact availability TTL | 7 calendar days from `ready_at` | `expires_at = ready_at + 7d`. |
| Post-download deletion due | 24 hours from first successful download | `delete_due_at = downloaded_at + 24h`; if not downloaded, `delete_due_at = expires_at + 24h`. |
| Deletion retry cadence | Every 15 minutes for first 4 hours, then hourly until deleted | P1 if generated bytes still exist at `delete_due_at`. |
| Download grant TTL | 15 minutes from issue | Header grant cannot be used after `expires_at`. |
| Download grant attempt limit | 3 stream starts per grant | Fourth attempt returns `privacy.access_export.grant_exhausted`. |
| Active grants | 1 active grant per `(tenant_id, request_id, artifact_id, customer_id)` | Issuing a new grant revokes the previous active grant. |
| Idempotency replay retention | 24 hours for create/cancel/review/rebuild routes | Same key returns original response with `Idempotency-Replayed: true`. |
| Customer request limit | 1 active request and 2 completed requests per rolling 30 days per `(tenant_id, customer_id)` | Exceeding limit routes to DPO review, not silent denial. |
| Create attempt rate limit | 5 failed create attempts per customer per hour | Sixth returns `rate_limited` with `retry_after_seconds`. |
| Grant issue rate limit | 5 grant requests per ready artifact per 24 hours | Sixth routes to DPO review. |
| High-volume threshold | More than 100,000 source rows before redaction | Routes to DPO review. |
| High-size threshold | Estimated archive greater than 250 MiB compressed | Routes to DPO review. |
| High-cost threshold | Estimated packaging CPU greater than 30 worker-minutes | Routes to DPO review. |
| Suspicious-account threshold | Phone/email changed within previous 7 days, 3 denied auth/download attempts in 1 hour, or device/session mismatch on download | Routes to DPO review or denial depending on V2-026 proof. |
| Optional sensitive class rule | `risk_decisions`, `restricted_sku_proofs`, `support_cases`, or any class marked `sensitive` | Routes to DPO review before packaging. |
| Event outbox retry | 10 attempts over 24 hours with exponential backoff capped at 30 minutes | DLQ creates P1 if production. |
| Metrics cardinality | No metric label may contain customer ID, request ID, object key, grant ID, phone, email, address, raw IP, or free text | CI forbidden-field scan blocks release. |

## Users / Actors

- Customer/Data Principal: creates, tracks, cancels, and downloads own request.
- Support agent: creates or links support ticket, views status-only timeline, and escalates to DPO; cannot create the export row, approve, download, preview, regenerate, or receive artifacts.
- DPO/privacy operator: creates on-behalf request from a support ticket, approves second-person on-behalf requests, approves/rejects manual review, cancels, rebuilds, and escalates.
- Platform privacy admin: manages export-class registry changes with two-person approval and security review.
- System worker: estimates, packages, scans, publishes, expires, reconciles, and deletes artifacts.
- SRE/security: operates jobs, storage, dashboards, and incidents without artifact content access.

## Identity Verification

Self-serve creation:

- Requires authenticated customer session under V2-004/V2-026.
- Requires fresh V2-026 proof with action ID `dpdp_access_export.create`, target `{tenant_id, customer_id}`, max age 5 minutes, single use, and route-diff coverage.
- The customer must acknowledge the package type and availability/deletion window.

Download grant issue:

- Requires authenticated customer session.
- Requires fresh V2-026 proof with action ID `dpdp_access_export.download_grant`, target `{tenant_id, customer_id, request_id, artifact_id}`, max age 5 minutes, single use, and same-customer/session/device binding where V2-026 provides device proof.
- The stream endpoint separately validates the grant header, session, tenant, customer, request, artifact, grant hash, expiry, attempt count, and artifact status.

On-behalf creation:

- Support may open/link the support ticket only.
- DPO operator A creates the request with action ID `dpdp_access_export.operator_create_on_behalf`.
- Distinct DPO operator B approves with action ID `dpdp_access_export.operator_approve_on_behalf`.
- Both operators require fresh step-up, capability `privacy.access_export.dpo_operator`, support ticket reference, reason code, and audit.
- Same actor cannot create and approve. The API rejects this with `privacy.access_export.same_approver_denied`.

Support-safe identity proof:

- `identity_proof_id` references `privacy_identity_proof` and never stores images, document scans, OTPs, raw government ID, raw phone, raw email, or free text.
- Allowed `proof_type` values are `in_app_step_up`, `registered_contact_callback`, and `support_ticket_customer_authenticated`.
- Stored fields are `id`, `tenant_id`, `customer_id`, `support_ticket_id`, `proof_type`, `proof_ref_hash`, `collected_by_actor_id_hash`, `collected_at`, `expires_at`, `retention_class`, and `sealed_evidence_ref`.
- `proof_ref_hash` is an HMAC of the upstream proof reference. Proof detail expires after 180 days, then only the sealed audit tombstone remains for 6 years.

## User/System Journeys

1. Self-serve request: customer opens privacy surface, completes fresh step-up, creates request, sees status, `target_ready_at`, `sla_deadline_at`, package type, and support path.
2. Support-assisted request: support opens/links a ticket and captures a safe request note; DPO operator A creates on behalf; DPO operator B approves; customer receives status-only notification.
3. Estimation: system estimates rows/bytes/cost/sensitivity. If no review rule triggers, the request proceeds directly to packaging. If a rule triggers, it enters `dpo_review_required`.
4. Packaging: worker reloads the request under tenant context, reads registry rows, calls owner export views, writes manifest, hashes files, stores encrypted artifact through V2-029, and waits for clean malware scan.
5. Download: customer completes fresh download step-up, receives a one-time grant response, sends the grant in `X-Download-Grant`, streams through the authenticated endpoint, and download completion is audited.
6. Expiry/deletion: artifact expires 7 days after ready or is scheduled for deletion 24 hours after first download, whichever is earlier; generated bytes are deleted and deletion proof is recorded.

## Functional Requirements

- FR-053-001: All requests are scoped to exactly one `(tenant_id, customer_id)`.
- FR-053-002: Every successful export includes `access_summary`.
- FR-053-003: Row-level archive copy is described separately from statutory Section 11 access summary.
- FR-053-004: Request creation, on-behalf creation, on-behalf approval, DPO review approval/rejection, rebuild, and download grant issuance require fresh target-bound step-up.
- FR-053-005: Download requires a separate fresh step-up and a server-generated bound grant.
- FR-053-006: On-behalf flow requires support ticket, two distinct DPO operators, fresh proof, capability, reason, identity proof reference, and audit.
- FR-053-007: No raw artifact URL, signed URL, object key, passphrase, grant secret, token, archive secret, manifest content, or artifact content appears outside server-controlled storage/download boundaries.
- FR-053-008: Only one active request per customer/tenant is allowed unless DPO rebuild creates a superseding generation for the same request.
- FR-053-009: Queue payloads never grant authority; workers reload request rows and registry rows under tenant context.
- FR-053-010: Every export class has owner spec, schema version, retention class, inclusion predicate, redaction rule, fixture, DPO review rule, and class-result row.
- FR-053-011: Any class without provable tenant/customer ownership, retention eligibility, or registered export view fails closed with an exclusion reason.
- FR-053-012: Legal holds, law-enforcement sharing, fraud/security internals, support notes, secrets, and other-person data are omitted or summarized by safe reason codes.
- FR-053-013: Generated artifacts are encrypted, scanned, hashed, availability-limited, and deletion-proven.
- FR-053-014: Suspicious, high-volume, high-size, high-cost, repeated, support-on-behalf, legal-hold, or sensitive-class requests enter manual DPO review.
- FR-053-015: Support agents never download, preview, regenerate, or receive artifacts.
- FR-053-016: Legacy `GET /v1/users/me/export` is disabled by default and cannot bypass V2-053; if compatibility is temporarily enabled, it returns `410 privacy.access_export.legacy_disabled` unless explicitly mapped to the V2-053 create flow behind `dpdp_access_export.legacy_endpoint_disabled=false`.
- FR-053-017: V2-027 erasure/account deletion supersedes archive completeness. If erasure completed first, V2-053 exports only currently retained eligible data and includes safe exclusion reasons. If erasure is pending, V2-053 routes to DPO review.
- FR-053-018: V2-061 tenant export is never used as a source for customer archives. Tenant-owner bundles must not contain V2-053 artifacts or grants.
- FR-053-019: V2-053 may build and test against V2-052 conservative default retention classes while production flags remain disabled; final production retention, copy, artifact TTL, and sensitive-class posture still require the blocked DPO/legal/finance approvals.
- FR-053-020: If a source record has ambiguous legal-hold, tax, GST, payment, refund, chargeback, provider, or support-dispute dependency, only that class/result fails closed to `dpo_review_required` or `failed_closed`; the packager must continue buildable schema, manifest, secure-delivery, deletion-proof, and export-result flows for unaffected classes.

## Data Model

All tables use tenant RLS, immutable audit timestamps, optimistic `version`, and safe IDs. `tenant_id` is mandatory for every row and every unique index.

### `dpdp_access_export_request`

- Columns: `id`, `tenant_id`, `customer_id`, `origin`, `package_type`, `status`, `requested_by_actor_type`, `requested_by_actor_id_hash`, `created_by_actor_id_hash`, `approved_by_actor_id_hash`, `support_ticket_id`, `identity_proof_id`, `dpo_review_required`, `dpo_review_reason`, `manual_review_decision`, `manual_review_decided_by_hash`, `target_ready_at`, `sla_deadline_at`, `active_artifact_id`, `idempotency_key_hash`, `supersedes_request_id`, `failure_code`, `safe_customer_message_code`, `created_at`, `updated_at`, `version`.
- Unique active index: `(tenant_id, customer_id)` where `status in ('created','identity_verified','on_behalf_pending_approval','queued','estimating','dpo_review_required','packaging','scan_pending','ready','failed_retryable')`.
- `origin` enum: `self_serve`, `dpo_on_behalf`, `legacy_compat`.
- `package_type` enum: `access_summary_only`, `summary_and_archive`.

### `dpdp_access_export_artifact`

- Columns: `id`, `tenant_id`, `request_id`, `generation_no`, `status`, `storage_key_hash`, `kms_key_ref`, `sha256`, `manifest_sha256`, `schema_version`, `bytes_total`, `scan_status`, `available_at`, `ready_at`, `expires_at`, `first_downloaded_at`, `delete_due_at`, `deleted_at`, `deletion_proof_id`, `created_at`, `updated_at`, `version`.
- Unique generation index: `(tenant_id, request_id, generation_no)`.
- `storage_key_hash` is HMAC only; raw object keys remain in V2-029 sealed storage metadata.

### `dpdp_access_export_class_result`

- Columns: `id`, `tenant_id`, `request_id`, `artifact_id`, `class_key`, `owner_spec`, `schema_version`, `result`, `row_count_safe`, `bytes_safe`, `purpose`, `data_category`, `legal_basis_code`, `consent_state`, `retention_class`, `ttl_rule`, `deletion_or_redaction_behavior`, `export_behavior`, `support_admin_visibility`, `grievance_contact_route`, `processor_vendor_register_ref`, `audit_id`, `redaction_profile`, `exclusion_reason`, `source_query_fingerprint`, `fixture_ref`, `created_at`.
- Unique index: `(tenant_id, artifact_id, class_key, schema_version)`.
- `result` enum: `included`, `empty`, `excluded`, `failed_closed`, `redacted_summary`.

### `dpdp_access_export_download_grant`

- Columns: `id`, `tenant_id`, `request_id`, `artifact_id`, `customer_id`, `session_id_hash`, `device_id_hash`, `grant_hash`, `status`, `expires_at`, `attempt_count`, `consumed_at`, `revoked_at`, `created_at`.
- Unique active index: `(tenant_id, request_id, artifact_id, customer_id)` where `status='active'`.
- Raw grant secret is returned once and never stored.

### `dpdp_access_export_class_registry`

- Columns: `class_key`, `owner_spec`, `schema_version`, `retention_class`, `enabled_state`, `sensitivity`, `requires_dpo_review`, `inclusion_rule_ref`, `redaction_rule_ref`, `fixture_ref`, `export_view_contract_ref`, `approved_by_hash`, `approved_at`, `security_review_ref`, `version`.
- Unique index: `(class_key, schema_version)`.
- Registry changes require two-person approval by DPO/privacy operator and platform privacy admin.

### `privacy_identity_proof`

- Columns: `id`, `tenant_id`, `customer_id`, `support_ticket_id`, `proof_type`, `proof_ref_hash`, `collected_by_actor_id_hash`, `collected_at`, `expires_at`, `retention_class`, `sealed_evidence_ref`, `created_at`.
- No raw identity document, image, OTP, phone, email, address, free text, or artifact content is allowed.

## Export-Class Registry

The initial registry is fixed to the rows below. Each row must appear in every manifest and in `dpdp_access_export_class_result` as `included`, `empty`, `excluded`, `failed_closed`, or `redacted_summary`.

| class_key | owner_spec | schema_version | retention_class | inclusion predicate | redaction rule | fixture_ref | DPO review |
|---|---|---|---|---|---|---|---|
| `access_summary` | V2-053 | `access_summary.v1` | `privacy_request_audit_6y` | Always generated for request `(tenant_id, customer_id)` | Safe category/purpose/recipient/exclusion summary only; no row payloads | `fixtures/v2_053/access_summary_v1.json` | No |
| `identity_profile` | V2-026 | `identity_profile.v1` | `customer_profile_current` | Current customer identity row for exact tenant/customer | Remove password, OTP, session, token, device fingerprint, provider secret; phone/email masked in manifest but full value may be in archive payload for the requesting customer | `fixtures/v2_053/identity_profile_v1.json` | No |
| `addresses` | V2-014 | `customer_addresses.v1` | `customer_address_current` | Active and retained historical addresses owned by exact tenant/customer | Remove delivery-agent notes, geofence internals, fraud labels, raw precision fields not shown to customer | `fixtures/v2_053/addresses_v1.json` | No |
| `orders` | V2-003 | `customer_orders.v1` | `order_customer_record` | Retained order headers and customer-visible line summaries for exact tenant/customer | Remove picker/rider/operator IDs, internal notes, inventory cost, merchant private notes, fraud internals | `fixtures/v2_053/orders_v1.json` | No |
| `payments_refunds_tax` | V2-012/V2-040 | `payments_refunds_tax.v1` | `payment_customer_record` | Customer-visible payment attempts, refunds, invoices, and tax documents for exact tenant/customer | Remove PAN/UPI/card tokens, gateway payloads, settlement internals, risk scores; include safe processor/reference summaries | `fixtures/v2_053/payments_refunds_tax_v1.json` | No |
| `notifications` | V2-011 | `notifications.v1` | `notification_delivery_metadata` | Customer notification delivery metadata for exact tenant/customer | Remove message provider payloads, raw template secrets, bounce internals; include template code and delivery status only | `fixtures/v2_053/notifications_v1.json` | No |
| `support_cases` | V2-042 | `support_cases.v1` | `support_customer_visible` | Customer-visible support case metadata and customer-authored messages for exact tenant/customer | Remove support internal notes, macros, agent private comments, other-person data, security instructions | `fixtures/v2_053/support_cases_v1.json` | Yes |
| `returns` | V2-038 | `returns.v1` | `return_customer_record` | Customer-visible returns/refunds for exact tenant/customer | Remove store loss notes, operator notes, fraud flags; include customer-facing reason/status | `fixtures/v2_053/returns_v1.json` | No |
| `wallet` | V2-044 | `wallet_ledger.v1` | `wallet_customer_record` | Customer-visible wallet ledger entries for exact tenant/customer | Remove provider payloads, anti-abuse labels, internal reconciliation notes | `fixtures/v2_053/wallet_ledger_v1.json` | No |
| `restricted_sku_proofs` | V2-046 | `restricted_sku_proofs.v1` | `restricted_sku_customer_proof` | Retained customer-submitted proof metadata for exact tenant/customer | Exclude document images by default; include proof type, status, submitted/expiry dates, and safe reason codes | `fixtures/v2_053/restricted_sku_proofs_v1.json` | Yes |
| `phone_change_history` | V2-055 | `phone_change_history.v1` | `account_security_history` | Retained customer phone-change events for exact tenant/customer | Mask old/new phone except last 4; remove OTP, provider payload, device fingerprint | `fixtures/v2_053/phone_change_history_v1.json` | No |
| `risk_decisions` | V2-043 | `risk_decision_summary.v1` | `security_decision_summary` | Customer-visible security/fraud decision summaries for exact tenant/customer where disclosure is allowed by policy | Redacted summary only; never export model inputs, rules, scores, features, investigator notes, or abuse-detection internals | `fixtures/v2_053/risk_decision_summary_v1.json` | Yes |
| `privacy_request_history` | V2-053/V2-027 | `privacy_request_history.v1` | `privacy_request_audit_6y` | Customer's retained privacy request metadata for exact tenant/customer | Include request type/status/date only; exclude internal review notes and operator IDs | `fixtures/v2_053/privacy_request_history_v1.json` | No |

### Release-Cut Build-Start Patch - 2026-06-16

QR and BYO-ERP release-cut export classes are mandatory registry bindings before those features merge to the release branch. Build-start readiness allows disabled-flag registry rows, synthetic fixtures, contract tests, and owner export views only; it does not approve production customer export enablement.

V2-064 must register QR export class rows for `qr_campaigns`, `qr_touches`, `qr_suggestions`, `qr_confirmations`, `qr_metrics`, and `qr_audit_events`. Each export class must declare a V2-052 retention class, owner export view contract, tenant/customer inclusion predicate, redaction rule, fixture, DPO review setting, and fail-closed omission reason for missing ownership or retention proof.

BYO-ERP export classes must be registered by owner spec: V2-032 for `byo_erp_profiles`, V2-033 for `byo_erp_sources` and `byo_erp_snapshots`, V2-035 for `byo_erp_mappings`, V2-036 for `byo_erp_reconciliations`, and V2-037 for `byo_erp_onboarding_audit`. Each class must declare a V2-052 retention class, owner export view contract, tenant/customer inclusion predicate, redaction rule, fixture, DPO review setting, and fail-closed omission reason for missing ownership, source eligibility, or retention proof.

QR/BYO export class payloads must never leak raw ERP rows, provider payloads, upload object keys, signed URLs, customer identity values belonging to another person, operator-only notes, model prompts, OCR text, or internal reconciliation internals. Owner export views must expose only customer-scoped, redacted, schema-versioned rows; if the packager cannot prove `(tenant_id, customer_id)` ownership through the registered predicate, the class result is `failed_closed` or `excluded` and the unsafe source rows are omitted.

Manifest structure:

- Root files: `manifest.json`, `access_summary.json`, `classes/<class_key>.json` for included/redacted classes, `exclusions.json`, `README.txt`.
- `manifest.json` fields: `schema_version`, `tenant_id_hash`, `customer_id_hash`, `request_id`, `artifact_id`, `generated_at`, `expires_at`, `source_access_date`, `class_results[]`, `sha256_by_file`, `redaction_profiles[]`, `safe_exclusion_reasons[]`.
- `exclusions.json` contains only safe reason codes: `source_contract_not_ready`, `feature_not_enabled_for_tenant`, `no_retained_data`, `legal_hold`, `erasure_completed`, `pending_erasure_review`, `other_person_data`, `security_internal`, `support_internal`, `retention_not_approved`, `dpo_rejected`.

## Retention and Deletion

- Source records are never deleted or altered by V2-053.
- Generated archive bytes use retention class `privacy_generated_artifact_7d`: available for 7 calendar days after ready, or until 24 hours after first successful download, whichever deletion due date comes first.
- Artifact deletion is executed through V2-029. Deletion proof is required before `artifact_deleted`.
- Request, class-result, artifact metadata, and audit rows use `privacy_request_audit_6y` unless V2-052 approves a stricter legally required class before production.
- Download grant hashes use `privacy_download_grant_30d` and are deleted or tombstoned after 30 days; raw grant secrets are never stored.
- Identity proof safe detail expires after 180 days; sealed tombstone metadata remains under `privacy_request_audit_6y`.
- If V2-052 legal hold applies to source records, V2-053 omits or summarizes the held class and records safe reason `legal_hold`.
- If V2-027 erasure completed first, the archive contains only currently retained eligible data and safe reason `erasure_completed` for removed classes.
- If V2-027 erasure is pending when a V2-053 request is created, the request enters `dpo_review_required` with reason `pending_erasure_review`.

## API Contract

All routes use the V2-004 envelope, tenant context, auth context, idempotency, cursor pagination, and non-disclosing errors. Request and response JSON uses snake_case. Timestamps are UTC ISO-8601. `request_id`, `artifact_id`, `grant_id`, and `event_id` are UUIDv7. No API response contains raw object keys, signed URLs, grant hashes, storage paths, or artifact contents except the authenticated download stream body.

### Common Schemas

`AccessExportRequestView`:

```json
{
  "request_id": "uuidv7",
  "tenant_id": "tenant_public_id_or_hash",
  "customer_id": "customer_public_id_or_hash",
  "origin": "self_serve|dpo_on_behalf|legacy_compat",
  "package_type": "access_summary_only|summary_and_archive",
  "status": "created|identity_verified|on_behalf_pending_approval|queued|estimating|dpo_review_required|packaging|scan_pending|ready|downloaded|expired|artifact_deleted|cancelled|failed_retryable|failed_terminal|rejected|superseded",
  "dpo_review_required": false,
  "dpo_review_reason": null,
  "target_ready_at": "2026-07-12T10:00:00Z",
  "sla_deadline_at": "2026-07-15T10:00:00Z",
  "active_artifact": null,
  "class_results": [],
  "safe_customer_message_code": "privacy.access_export.queued",
  "created_at": "2026-06-15T10:00:00Z",
  "updated_at": "2026-06-15T10:00:00Z"
}
```

`ActiveArtifactView`:

```json
{
  "artifact_id": "uuidv7",
  "schema_version": "dpdp_access_export_archive.v1",
  "bytes_total": 1048576,
  "sha256": "hex_sha256",
  "manifest_sha256": "hex_sha256",
  "ready_at": "2026-06-15T12:00:00Z",
  "expires_at": "2026-06-22T12:00:00Z",
  "download_grant_available": true
}
```

`ClassResultView`:

```json
{
  "class_key": "orders",
  "schema_version": "customer_orders.v1",
  "result": "included|empty|excluded|failed_closed|redacted_summary",
  "row_count_safe": 2,
  "redaction_profile": "customer_visible_v1",
  "exclusion_reason": null
}
```

`ProblemDetail` example:

```json
{
  "type": "https://api.zapna.example/problems/privacy.access_export.step_up_required",
  "title": "Fresh identity verification required",
  "status": 403,
  "code": "auth.step_up_required",
  "request_id": "api_request_id",
  "retry_after_seconds": 300
}
```

### V2-026 Action IDs

| Route/action | Action ID | Target binding |
|---|---|---|
| Customer create | `dpdp_access_export.create` | `{tenant_id, customer_id, package_type}` |
| Customer cancel | `dpdp_access_export.cancel` | `{tenant_id, customer_id, request_id}` |
| Download grant issue | `dpdp_access_export.download_grant` | `{tenant_id, customer_id, request_id, artifact_id}` |
| Operator create on behalf | `dpdp_access_export.operator_create_on_behalf` | `{tenant_id, customer_id, support_ticket_id}` |
| Operator approve on behalf | `dpdp_access_export.operator_approve_on_behalf` | `{tenant_id, customer_id, request_id, support_ticket_id}` |
| Operator approve/reject manual review | `dpdp_access_export.operator_review_decision` | `{tenant_id, customer_id, request_id, decision}` |
| Operator cancel | `dpdp_access_export.operator_cancel` | `{tenant_id, customer_id, request_id}` |
| Operator rebuild | `dpdp_access_export.operator_rebuild` | `{tenant_id, customer_id, request_id, generation_no}` |
| Registry change | `dpdp_access_export.registry_change` | `{class_key, schema_version, change_request_id}` |

### Customer Routes

`POST /v1/customer/privacy/access-exports`

- Requires: `Authorization`, `Idempotency-Key`, fresh proof `dpdp_access_export.create`.
- Body:

```json
{
  "package_type": "access_summary_only|summary_and_archive",
  "include_optional_classes": ["support_cases", "restricted_sku_proofs", "risk_decisions"],
  "client_timezone": "Asia/Kolkata",
  "acknowledged_artifact_expires_after_days": 7
}
```

- `include_optional_classes` may include only registry rows enabled for the tenant. Unknown values return `privacy.access_export.class_unknown`.
- Success: `202 Accepted` with `AccessExportRequestView`.
- Same `Idempotency-Key` plus same canonical `request_hash` in the shared V2-004 `idempotency_record`: replay the stored V2-004 response with header `Idempotency-Replayed: true`.
- Different key while active request exists: `409 privacy.access_export.active_exists`.
- Feature disabled: `404 privacy.access_export.not_available`.

`GET /v1/customer/privacy/access-exports`

- Lists own requests only.
- Query: `status`, `created_after`, `created_before`, `limit` max 50, `cursor`.
- Response: `{ "items": [AccessExportRequestView], "next_cursor": "opaque_or_null" }`.

`GET /v1/customer/privacy/access-exports/{request_id}`

- Returns own `AccessExportRequestView`.
- Cross-tenant/wrong-customer returns non-disclosing `404 privacy.access_export.not_found`.

`POST /v1/customer/privacy/access-exports/{request_id}/cancel`

- Requires `Idempotency-Key` and fresh proof `dpdp_access_export.cancel` when status is not terminal.
- Body:

```json
{
  "reason_code": "customer_changed_mind|duplicate_request|other",
  "client_timezone": "Asia/Kolkata"
}
```

- Success: `200 OK` with updated `AccessExportRequestView`.
- Ready/downloaded/deleted requests return `409 privacy.access_export.not_cancellable`.

`POST /v1/customer/privacy/access-exports/{request_id}/download-grants`

- Requires fresh proof `dpdp_access_export.download_grant`.
- Body:

```json
{
  "artifact_id": "uuidv7",
  "acknowledged_expires_at": "2026-06-22T12:00:00Z"
}
```

- Success:

```json
{
  "grant_id": "uuidv7",
  "grant_token": "v1.uuidv7.base64url_secret",
  "header_name": "X-Download-Grant",
  "expires_at": "2026-06-15T12:15:00Z",
  "max_stream_starts": 3
}
```

- `grant_token` is displayed once in this response, must be held in client memory only, and must never be logged or persisted by clients.

`GET /v1/customer/privacy/access-exports/{request_id}/download`

- Requires header `X-Download-Grant: v1.<grant_id>.<grant_secret>`.
- Validates authenticated customer, tenant, request, artifact, grant hash, grant expiry, attempt count, artifact status, session/device binding, and flag state.
- Success: `200 application/zip` stream with `Content-Disposition: attachment; filename="zapna-access-export-<request_id>.zip"`.
- No range resume after grant expiry. Interrupted download may restart while grant is active and attempt count remains.

### Operator/DPO Routes

`POST /v1/operator/privacy/access-exports`

- DPO operator A creates on behalf from a support ticket.
- Requires capability `privacy.access_export.dpo_operator`, `Idempotency-Key`, fresh proof `dpdp_access_export.operator_create_on_behalf`, and `dpdp_access_export.operator_on_behalf_enabled=true`.
- Body:

```json
{
  "tenant_id": "tenant_public_id",
  "customer_id": "customer_public_id",
  "support_ticket_id": "ticket_public_id",
  "identity_proof_id": "uuidv7",
  "package_type": "access_summary_only|summary_and_archive",
  "reason_code": "customer_requested_via_support"
}
```

- Success: `202 Accepted`, status `on_behalf_pending_approval`.

`GET /v1/operator/privacy/access-exports`

- DPO queue. Support agents receive ticket-scoped status-only items.
- Query: `tenant_id`, `status`, `review_reason`, `sla_bucket`, `origin`, `limit` max 100, `cursor`.
- Response: `{ "items": [AccessExportRequestView], "next_cursor": "opaque_or_null" }`.

`GET /v1/operator/privacy/access-exports/{request_id}`

- DPO sees queue detail without artifact contents.
- Support sees status-only detail only when linked to `support_ticket_id`.

`POST /v1/operator/privacy/access-exports/{request_id}/approve-on-behalf`

- DPO operator B approves on-behalf request.
- Requires distinct actor from creator, capability, fresh proof `dpdp_access_export.operator_approve_on_behalf`, and body:

```json
{
  "decision": "approve|reject",
  "reason_code": "identity_verified|identity_not_verified|policy_reject",
  "customer_notification": "send_status_only"
}
```

`POST /v1/operator/privacy/access-exports/{request_id}/review-decision`

- Replaces ambiguous `approve-cost`; handles high-volume, high-size, high-cost, suspicious, sensitive, legal-hold, and pending-erasure review.
- Requires fresh proof `dpdp_access_export.operator_review_decision`.
- Body:

```json
{
  "decision": "approve|reject|exclude_class|request_more_information",
  "review_reason": "high_volume|high_size|high_cost|suspicious_account|sensitive_class|legal_hold|pending_erasure_review|support_on_behalf",
  "class_keys_to_exclude": ["risk_decisions"],
  "safe_customer_message_code": "privacy.access_export.review_approved",
  "operator_note_code": "policy_approved_no_free_text"
}
```

`POST /v1/operator/privacy/access-exports/{request_id}/cancel`

- DPO cancellation with fresh proof, reason code, and status-only customer notification.

`POST /v1/operator/privacy/access-exports/{request_id}/escalate`

- Creates or links a V2-042 privacy escalation; no artifact content attached.

`POST /v1/operator/privacy/access-exports/{request_id}/rebuild`

- DPO rebuild creates a superseding generation, revokes grants for the old artifact, and records reason.

### Error Codes

Required codes: `auth.step_up_required`, `auth.step_up_stale`, `privacy.access_export.not_available`, `privacy.access_export.not_found`, `privacy.access_export.active_exists`, `privacy.access_export.rate_limited`, `privacy.access_export.manual_review_required`, `privacy.access_export.same_approver_denied`, `privacy.access_export.class_unknown`, `privacy.access_export.class_not_enabled`, `privacy.access_export.source_contract_not_ready`, `privacy.access_export.grant_unavailable`, `privacy.access_export.grant_expired`, `privacy.access_export.grant_exhausted`, `privacy.access_export.artifact_not_ready`, `privacy.access_export.not_cancellable`, `privacy.access_export.legacy_disabled`, `privacy.access_export.storage_unavailable`, `privacy.access_export.scan_failed`.

## State Machines

Self-serve happy path:

`created -> identity_verified -> queued -> estimating -> packaging -> scan_pending -> ready -> downloaded -> artifact_deleted`

Self-serve with conditional review:

`created -> identity_verified -> queued -> estimating -> dpo_review_required -> queued -> packaging -> scan_pending -> ready`

On-behalf path:

`created -> on_behalf_pending_approval -> identity_verified -> queued -> estimating -> packaging|dpo_review_required`

Terminal states:

`cancelled`, `expired`, `failed_terminal`, `rejected`, `artifact_deleted`, `superseded`.

Retry and special transitions:

- `packaging -> failed_retryable -> queued` for idempotent retry, max 3 worker attempts.
- `ready -> expired -> artifact_deleted` when no successful download occurs before expiry.
- `ready -> downloaded -> artifact_deleted` after first successful download and deletion due.
- `ready -> superseded` when DPO rebuild starts; old grants are revoked immediately.
- `queued|estimating|dpo_review_required|packaging -> cancelled` when customer/DPO cancels before ready. If cancellation races with packaging, worker checks request `version` before publish and fails closed.
- `dpo_review_required -> rejected` when DPO denies.

DPO review is not a mandatory state for every request. It is entered only when a deterministic review rule triggers.

Artifact states:

`building -> scan_pending -> available -> expired|superseded|deleted|failed`

Download grant states:

`issued -> active -> consumed|expired|revoked|denied`

## Background Jobs

- `dpdp_access_export_estimate`: computes rows, bytes, cost, sensitive classes, erasure/legal-hold state, and review triggers.
- `dpdp_access_export_package`: streams registered classes under tenant/customer predicates, writes deterministic files, and records class results.
- `dpdp_access_export_scan_publish`: waits for V2-029 scan and publishes only clean artifacts.
- `dpdp_access_export_notify`: sends status-only notifications through V2-011; notifications never include URLs, grant tokens, object keys, or artifact contents.
- `dpdp_access_export_expire`: expires ready artifacts and grants.
- `dpdp_access_export_gc`: deletes generated artifacts, retries by the fixed cadence, and records deletion proof.
- `dpdp_access_export_reconcile`: compares request/artifact/grant DB state with V2-029 storage proof and V2-051 events; pages on mismatch.
- `dpdp_access_export_sla_monitor`: warns/escalates without exposing contents.
- `dpdp_access_export_outbox_relay`: publishes V2-051 events after DB commit and DLQs after retry exhaustion.

Queue payloads include only `tenant_id`, `request_id`, `artifact_id` when applicable, `generation_no`, and `job_attempt`. Workers must reload all authority, status, class registry, retention, and storage data.

## Permissions Matrix

| Action | Customer | Support | DPO/privacy operator | Platform privacy admin | SRE/security | System |
|---|---|---|---|---|---|---|
| Create own request | Own account + fresh proof | Denied | Denied | Denied | Denied | Denied |
| Open/link support ticket | Own ticket | Allowed | Allowed | Denied | Denied | Denied |
| Create on behalf | Denied | Denied | Operator A with ticket, identity proof, capability, fresh proof | Denied unless holding DPO role | Denied | Denied |
| Approve on behalf | Denied | Denied | Operator B distinct from creator, capability, fresh proof | Denied unless holding DPO role and distinct | Denied | Denied |
| Read customer status | Own request | Ticket-safe status only | Queue detail without contents | Queue detail without contents | Operational safe status | Service scope |
| Download artifact | Own request + fresh proof + active grant | Denied | Denied | Denied | Denied | Stream service only |
| Cancel request | Own active request + fresh proof | Denied | Allowed with reason + fresh proof | Allowed only through DPO role | Denied | Expiry only |
| Approve/reject manual review | Denied | Denied | Fresh proof + capability | Two-person if policy requires | Denied | Denied |
| Rebuild | Denied | Denied | Fresh proof + reason | Two-person if policy requires | Infra replay only, no contents | Retry only |
| Registry change | Denied | Denied | Propose/approve as DPO | Approve with security review | Review only | Denied |
| Artifact delete override | Denied | Denied | Case-bound, no contents | Two-person, no contents | Storage repair, no contents | GC |
| View artifact contents in tools | Own downloaded archive only | Denied | Denied | Denied | Denied | Denied |

## Security and Privacy Controls

- Fail closed for missing auth, registry, retention, storage, scan, audit, event, or tenant-context proof.
- No bearer links or raw signed URLs are client-visible.
- Download grants are server-generated, hashed at rest, short-lived, single-purpose, and bound to request/artifact/customer/tenant/session/device where available.
- Export contents are inaccessible to support, DPO, platform admin, SRE, analytics, dashboards, logs, and ordinary admin tools.
- Break-glass content access is outside V2-053 and must use V2-052 sealed evidence.
- Logs, metrics, traces, audits, support notes, notifications, and manifests use safe IDs, hashes, bounded enums, and no raw PII/content/object keys.
- Sensitive optional classes require DPO/security approval; default is disabled or redacted summary.
- Artifact exposure, grant leakage, deletion SLA breach, or cross-tenant access denial bug is a privacy incident.
- Forbidden-field scans cover phone, email, address, raw IP, object key, token, grant secret, grant hash, step-up code, OTP, password, archive content, manifest content, provider payload, support free text, and payment secret.

## Support and Admin Workflows

Support:

- May authenticate the customer through existing support process, open/link a ticket, select reason code `customer_requested_privacy_access`, and escalate to DPO.
- Sees only request status, safe customer message code, SLA bucket, and whether DPO action is pending.
- Cannot create export rows, approve, download, receive, preview, regenerate, or attach artifacts.
- Must use approved macros only. Free-text support notes are never exported by V2-053.

DPO/privacy operator:

- Owns manual review queue, on-behalf creation/approval, cancellation, rebuild, customer-safe denial reason, and privacy escalation.
- Must use coded reasons. Free-text notes are internal and excluded from archive/events/analytics.
- Must verify identity proof policy before on-behalf approval.

Platform privacy admin:

- Owns registry change workflow with DPO approval, security review reference, versioning, fixture update, and contract test update.
- Cannot enable a class without owner export view, retention class, redaction rule, fixture, and DPO review flag.

SRE/security:

- Owns dashboards, alerts, storage reconciliation, deletion proof incidents, DLQ recovery, and rollback drills.
- Does not access artifact contents.

## Events and Audit Contracts

All V2-053 events are produced by the V2-053 privacy service or worker through V2-051 outbox after DB commit. Consumers are audit ledger, DPO queue, support timeline, customer notification orchestration, metrics, and incident automation. Events contain no raw PII, artifact content, grant secrets, object keys, support free text, or provider payloads.

Common event envelope:

```json
{
  "event_id": "uuidv7",
  "event_name": "dpdp_access_export.request_created.v1",
  "occurred_at": "2026-06-15T10:00:00Z",
  "producer": "v2_053_privacy_service",
  "tenant_id": "tenant_public_id_or_hash",
  "request_id": "uuidv7",
  "customer_ref_hash": "hmac_sha256",
  "actor_type": "customer|support|dpo|admin|system|sre",
  "actor_ref_hash": "hmac_sha256_or_null",
  "schema_version": "1",
  "payload": {}
}
```

| Event | Producer | Consumers | Payload | Error behavior | Privacy constraints |
|---|---|---|---|---|---|
| `dpdp_access_export.request_created.v1` | API service | Audit, DPO queue, metrics, notifications | `origin`, `package_type`, `target_ready_at`, `sla_deadline_at`, `support_ticket_ref_hash?` | Outbox retry; if publish fails request remains valid and relay retries | No customer PII; no support text |
| `dpdp_access_export.state_changed.v1` | API/worker | Audit, DPO queue, support timeline, metrics | `from_status`, `to_status`, `reason_code`, `generation_no?` | Retry/DLQ; reconciliation detects missing state event | Safe enum reason only |
| `dpdp_access_export.manual_review_required.v1` | Estimate worker | DPO queue, audit, metrics | `review_reason`, `estimated_rows_bucket`, `estimated_bytes_bucket`, `sensitive_class_keys` | Retry/DLQ; request remains in review | Buckets only, no exact rows as labels |
| `dpdp_access_export.manual_review_resolved.v1` | API service | Audit, DPO queue, notifications, metrics | `decision`, `review_reason`, `excluded_class_keys`, `safe_customer_message_code` | Retry/DLQ | No operator notes |
| `dpdp_access_export.artifact_ready.v1` | Scan/publish worker | Audit, notifications, metrics | `artifact_id`, `schema_version`, `bytes_bucket`, `expires_at`, `manifest_sha256` | If event fails, status remains ready and relay retries | Hashes only; no object key |
| `dpdp_access_export.download_grant_issued.v1` | API service | Audit, metrics | `artifact_id`, `grant_id`, `expires_at`, `max_stream_starts` | Grant is usable only after DB commit; event retry independent | No grant token/hash |
| `dpdp_access_export.download_completed.v1` | Stream service | Audit, metrics, GC scheduler | `artifact_id`, `grant_id`, `download_completed_at`, `delete_due_at`, `bytes_bucket` | If event fails, DB `first_downloaded_at` drives GC | No IP/device raw values |
| `dpdp_access_export.artifact_deleted.v1` | GC worker | Audit, metrics, DPO queue | `artifact_id`, `deletion_proof_id`, `deleted_at`, `delete_lag_seconds_bucket` | P1 if deletion proof missing | No storage key |
| `dpdp_access_export.denied.v1` | API/worker | Audit, security metrics | `action_id`, `denial_code`, `safe_reason_code` | Best-effort outbox; auth failures still counted | No entered secrets |
| `dpdp_access_export.rebuild_requested.v1` | API service | Audit, DPO queue, metrics | `old_artifact_id`, `new_generation_no`, `reason_code` | Old grants revoked before event | No artifact contents |
| `dpdp_access_export.incident_opened.v1` | Incident automation/SRE | Audit, incident system, DPO queue | `incident_type`, `severity`, `started_at`, `affected_request_count_bucket`, `runbook_id` | Incident page is source of operational action; event retry for analytics | No affected customer list |

Audit row schema:

```json
{
  "audit_id": "uuidv7",
  "tenant_id": "tenant_public_id_or_hash",
  "request_id": "uuidv7",
  "artifact_id": "uuidv7_or_null",
  "actor_type": "customer|support|dpo|admin|system|sre",
  "actor_ref_hash": "hmac_sha256_or_null",
  "action_id": "dpdp_access_export.download_grant",
  "outcome": "allowed|denied|failed|succeeded",
  "reason_code": "safe_enum",
  "ip_hash": "hmac_sha256_or_null",
  "session_id_hash": "hmac_sha256_or_null",
  "device_id_hash": "hmac_sha256_or_null",
  "created_at": "2026-06-15T10:00:00Z"
}
```

Audit writes are required in the same transaction as state changes when the state change is API-driven. Worker state changes write audit before event outbox publish. If audit is unavailable, state-changing routes and workers fail closed.

## Analytics and Monitoring

Analytics is operational and compliance-focused only. It must not expose customer-level data to merchants or ordinary analytics users.

Metric labels allowed: `env`, `tenant_cohort`, `origin`, `package_type`, `status`, `from_status`, `to_status`, `review_reason`, `decision`, `class_key`, `schema_version`, `result`, `error_code`, `job_name`, `flag_state`, `sla_bucket`, `bytes_bucket`, `rows_bucket`. Cardinality budgets: `tenant_cohort <= 10`, `class_key <= 20`, `error_code <= 50`, `job_name <= 20`, `status <= 25`. No IDs or raw PII in labels.

Metrics:

- `dpdp_access_export_requests_total{origin,package_type,status,tenant_cohort}`
- `dpdp_access_export_active{status,tenant_cohort}`
- `dpdp_access_export_state_transition_total{from_status,to_status,reason_code}`
- `dpdp_access_export_packaging_duration_seconds_bucket{package_type,tenant_cohort}`
- `dpdp_access_export_class_duration_seconds_bucket{class_key,result}`
- `dpdp_access_export_artifact_bytes_bucket{bytes_bucket,package_type}`
- `dpdp_access_export_download_attempts_total{result,error_code}`
- `dpdp_access_export_grant_active{tenant_cohort}`
- `dpdp_access_export_sla_seconds_remaining_bucket{sla_bucket,status}`
- `dpdp_access_export_job_lag_seconds_bucket{job_name}`
- `dpdp_access_export_dlq_total{job_name,error_code}`
- `dpdp_access_export_artifact_delete_lag_seconds_bucket{tenant_cohort}`
- `dpdp_access_export_create_to_ready_seconds_bucket{origin,package_type}`
- `dpdp_access_export_ready_to_download_seconds_bucket{origin,package_type}`
- `dpdp_access_export_rebuild_total{reason_code}`
- `dpdp_access_export_support_escalation_total{review_reason}`

Dashboards:

| Dashboard | Owner | Panels | Alert thresholds |
|---|---|---|---|
| DPDP Access Export Compliance | DPO + SRE | Active by state, SLA buckets, manual review age, production flag state | P1 if any production SLA breach; P2 if any target-ready breach. |
| DPDP Artifact Retention | SRE + Privacy admin | Ready artifacts, deletion due, deletion lag, deletion proof failures | P1 if delete lag > 24h or proof missing. |
| DPDP Pipeline Health | SRE | Job lag, packaging duration, scan failures, DLQ, event outbox retries | P1 if DLQ > 0 for 15m; P2 if packaging failure rate > 5% for 15m or >= 3 failures. |
| DPDP Download Security | Security + DPO | Grant issue count, denied downloads, exhausted grants, suspicious thresholds | P1 if denial spike > 20 denials/10m or cross-tenant denial bug suspected. |
| DPDP Schema and Fixture Quality | Platform privacy admin | Class schema validation, fixture drift, forbidden-field scan | P2 if any class schema failure; release blocker in CI. |
| DPDP User Trust Funnel | Product privacy owner | Create-to-ready, ready-to-download, failed/rebuilt, support escalation | Weekly review; no merchant/customer-level drilldown. |

## Failure Modes and Degraded Mode

| Failure | Behavior |
|---|---|
| Duplicate request | Same `Idempotency-Key` plus same canonical `request_hash` replays through the shared V2-004 `idempotency_record`; a different active request with another key returns safe 409. |
| Stale/missing step-up | Deny and rechallenge with `auth.step_up_required`. |
| Cross-tenant request ID | Return non-disclosing 404 and audit denial. |
| Class ownership predicate missing | Class result `failed_closed`; artifact not marked ready until DPO review resolves. |
| Owner export view unavailable | Class result `excluded` with `source_contract_not_ready`; if mandatory `access_summary` unavailable, request fails terminal. |
| Large/high-risk export | Move to `dpo_review_required`. |
| Malware scan failed | No ready state; DPO may rebuild or reject with safe customer message. |
| Notification outage | Export remains visible in app; notification retries without links. |
| Grant leaked | Useless without same authenticated customer/session/device checks; revoke grants and open incident. |
| Download interrupted | Safe restart within grant TTL and attempt limit. |
| Artifact deletion failed | P1 alert, retry by fixed cadence, incident if still present at due time. |
| Event outbox DLQ | P1 in production; reconciliation rebuilds missing derived projections from DB/audit. |
| V2-029 storage unavailable | Create/list/status remain available; packaging, grant issue, and download return safe unavailable errors. |
| V2-052 retention unavailable | Packaging fails closed; no artifact ready. |
| Erasure completed first | Export only currently retained eligible data with safe exclusions. |
| Erasure pending | DPO review required before packaging. |
| Tenant feature not enabled | Customer route returns `404 privacy.access_export.not_available`; operator route shows disabled flag. |

Degraded modes:

- `dpdp_access_export.enabled=false`: create, on-behalf, package, and grant issue are disabled; status reads and GC continue.
- `dpdp_access_export.self_serve_enabled=false`: customer create disabled; existing status, cancellation, and GC continue.
- `dpdp_access_export.operator_on_behalf_enabled=false`: on-behalf create/approve disabled; self-serve unaffected.
- `dpdp_access_export.download_stream_enabled=false`: new grants denied, active grants revoked, status remains visible, GC continues.
- `dpdp_access_export.include_optional_classes_enabled=false`: optional/sensitive rows are excluded with `feature_not_enabled_for_tenant`; mandatory access summary still runs.
- `dpdp_access_export.cost_guard_enforced=false` is forbidden in production; CI and flag policy must block production enablement if false.

## Rollout and Rollback

Rollout sequence:

1. Ship schema, OpenAPI, registry rows, events, workers, dashboards, runbooks, and tests with all production flags disabled.
2. Add V2-026 route-diff and step-up registry tests for every action ID in this spec.
3. Run local/CI/staging synthetic packaging, no-bearer scans, forbidden-field scans, event schema validation, and golden fixture validation.
4. Enable internal staging tenant with synthetic data only.
5. Enable internal staff production tenant only after privacy/counsel approval and DPO/support coverage are named.
6. Enable DPO queue before self-serve only if support/manual review gates pass.
7. Enable customer self-serve per tenant/cohort only after all production gates close.
8. Expand cohort by cohort with daily DPO/SRE review for first 14 production days.

Per-tenant/cohort enablement criteria:

- Zero open P1/P2 V2-053 incidents.
- 14 consecutive days of staging synthetic jobs with no forbidden-field scan failure.
- 100% V2-051 event delivery or reconciled replay in staging.
- 100% artifact deletion proof in staging, including post-download and expiry cases.
- DPO/support queue staffed for the rollout cohort's business hours with escalation recipient on call.
- Rollback drill completed within previous 30 days.

Rollback:

- Disable `self_serve_enabled`, `operator_on_behalf_enabled`, `download_stream_enabled`, and packaging workers first.
- Revoke active grants.
- Preserve request rows, state, audit, and support-visible status.
- Continue `expire`, `gc`, `reconcile`, and `outbox_relay` jobs until all generated artifacts are deleted or proof is recorded.
- Notify customers with status-only copy if ready/download is temporarily unavailable; never send links.
- Roll forward only after incident owner, DPO, SRE, and privacy owner sign off.

## Incident Runbooks

Incident types and minimum actions:

| Incident | Severity | Owner | Immediate action | Recovery gate |
|---|---|---|---|---|
| Artifact exposure or suspected cross-customer access | P1 | Security incident commander + DPO | Disable download stream, revoke grants, preserve audit, open privacy incident, identify affected request count bucket | DPO/security approval, root cause fixed, regression tests added, customer/legal notification decision recorded. |
| Raw URL/object key/grant secret observed in logs/events/support | P1 | Security + SRE | Stop affected producer, rotate grant/object access where applicable, scrub logs under approved evidence process | Forbidden-field scan updated and clean, incident record closed. |
| Deletion lag > 24h | P1 | SRE + Privacy admin | Keep create/download disabled for affected cohort, run deletion repair, record proof | V2-029 deletion proof for every affected artifact. |
| Event outbox DLQ > 15m production | P1 | SRE | Pause state-changing routes if audit/event projection is affected, replay outbox | No DLQ, reconciliation clean. |
| Packaging/schema failure spike | P2 | Platform privacy admin + SRE | Disable affected class or optional classes, keep mandatory summary if safe | Fixture/schema test fixed and registry version approved. |
| Support/DPO escalation backlog | P2, P1 if SLA breach likely | DPO operations owner | Pause new creates for affected cohort if coverage is unavailable | Coverage restored and backlog within target-ready window. |

## UI/UX Contract

V2-053 owns API states and required message codes, not final screen design. Consuming UI must implement these states without exposing implementation details or artifact links:

- Customer states: `not_available`, `no_request`, `identity_required`, `active`, `queued`, `manual_review`, `packaging`, `ready`, `download_grant_required`, `download_in_progress`, `downloaded_delete_pending`, `expired`, `failed`, `cancelled`, `permission_denied`, `rate_limited`, `support_available`.
- Operator/DPO states: `queue_empty`, `sla_approaching`, `sla_breached`, `manual_review`, `on_behalf_pending_approval`, `high_cost`, `failed_retryable`, `failed_terminal`, `rebuild`, `cancelled`, `expired`, `artifact_deleted`.
- Support states: `not_linked`, `linked_status_only`, `dpo_action_pending`, `customer_action_required`, `closed`.

Required safe customer message codes: `privacy.access_export.queued`, `privacy.access_export.manual_review`, `privacy.access_export.ready`, `privacy.access_export.downloaded_delete_pending`, `privacy.access_export.expired`, `privacy.access_export.cancelled`, `privacy.access_export.failed_retryable`, `privacy.access_export.failed_terminal`, `privacy.access_export.not_available`, `privacy.access_export.review_rejected`, `privacy.access_export.pending_erasure_review`.

Production copy for these codes is blocked pending counsel/privacy approval.

## Testing Plan

Deterministic tests are required before the implementation contract can be considered complete.

Golden fixture `dpdp_access_export_fixture_v1`:

| class_key | Fixture customer A expected result | Expected safe row count | Required assertion |
|---|---|---:|---|
| `access_summary` | `included` | 1 | Contains categories, purposes, recipients/processors, exclusions, source access date. |
| `identity_profile` | `included` | 1 | Contains customer-visible profile; excludes password/OTP/session/token/device secret. |
| `addresses` | `included` | 2 | Excludes delivery-agent notes and raw precision internals. |
| `orders` | `included` | 2 | Excludes picker/rider/operator IDs and internal notes. |
| `payments_refunds_tax` | `included` | 3 | Excludes card/UPI tokens and gateway payloads. |
| `notifications` | `included` | 3 | Excludes provider payloads and template secrets. |
| `support_cases` | `redacted_summary` | 1 | DPO review required; excludes internal notes/free text. |
| `returns` | `included` | 1 | Excludes store loss notes and fraud flags. |
| `wallet` | `included` | 2 | Excludes provider payloads and anti-abuse labels. |
| `restricted_sku_proofs` | `redacted_summary` | 1 | DPO review required; no document image. |
| `phone_change_history` | `included` | 1 | Masks old/new phone except last 4. |
| `risk_decisions` | `redacted_summary` | 1 | DPO review required; no scores/rules/features. |
| `privacy_request_history` | `included` | 1 | Excludes operator notes. |

Unit tests:

- State guards for every transition above, including conditional DPO review.
- Registry validation rejects missing owner spec, predicate, redaction, retention class, fixture, DPO review flag, or schema version.
- Retention math with fixed clock `2026-06-15T00:00:00Z`: ready expiry is `2026-06-22T00:00:00Z`; grant issued at `2026-06-15T00:05:00Z` expires at `2026-06-15T00:20:00Z`; successful download at `2026-06-15T00:10:00Z` sets delete due `2026-06-16T00:10:00Z`.
- Threshold boundaries: exactly 100,000 rows does not trigger high-volume; 100,001 does. Exactly 250 MiB does not trigger high-size; 250 MiB + 1 byte does. Exactly 30 worker-minutes does not trigger high-cost; 30 minutes + 1 second does.
- Idempotency replay returns the original body and `Idempotency-Replayed: true` for 24 hours.

Integration tests:

- DB/RLS active request uniqueness, wrong-customer denial, cross-tenant denial, support-ticket scoping, DPO two-person approval, same-approver denial.
- Packaging reads only registered export views and fails closed when a view, predicate, retention class, or source proof is absent.
- V2-029 lifecycle: encrypted store, scan clean before ready, no ready on scan fail, deletion proof before `artifact_deleted`.
- V2-052 retention/legal hold and V2-027 erasure interactions.
- V2-051 outbox retries, DLQ, and reconciliation.

Contract tests:

- OpenAPI schemas for every route, including examples above, error codes, pagination, grant response, and stream header semantics.
- Generated clients must not log or persist `grant_token`.
- V2-026 route-diff tests prove every action ID maps only to intended routes and targets.
- V2-051 event schemas and audit schema validate against forbidden-field fixtures.

Security/privacy tests:

- No-bearer and no-raw-signed-URL scans across clients, notifications, support, logs, metrics, traces, events, fixtures, and docs.
- Forbidden-field scans for phone, email, address, raw IP, object key, token, grant secret/hash, OTP, step-up code, archive content, manifest content, provider payload, and payment secret.
- Grant replay, grant expiry, grant attempt exhaustion, wrong session/device, wrong customer, wrong tenant, revoked grant.

E2E tests:

- Self-serve request to ready/download/delete.
- Access-summary-only request with no archive classes.
- DPO on-behalf request with two operators.
- Manual review triggered by high volume, sensitive class, pending erasure, and suspicious account.
- Failed scan/rebuild path.
- Expired artifact path.
- Rollback path with status reads and GC still running.
- Incident drill for deletion lag and grant leakage.

## Acceptance Criteria

- AC-053-001: Official DPDP sources and per-source access dates are recorded in frontmatter.
- AC-053-002: Section 11-style access summary is generated for every successful request.
- AC-053-003: Row-level archive copy is not described as a standalone Section 11 full-copy mandate.
- AC-053-004: Request creation, download grant issue, on-behalf creation/approval, review decision, cancel, and rebuild use exact V2-026 action IDs and fresh target-bound step-up.
- AC-053-005: No bearer/raw signed download link or object key is emitted by any surface.
- AC-053-006: Export class registry rows match the table in this spec and every row has owner, schema, retention class, predicate, redaction, fixture, and DPO review setting.
- AC-053-007: Packager fails closed if tenant/customer predicate proof, owner export view, retention approval, or registry row is missing.
- AC-053-008: Support/DPO/admin/SRE cannot view artifact contents through normal tooling.
- AC-053-009: Artifacts are scan-clean before ready, expire after 7 days, and generated bytes are deleted within 24 hours after download or expiry with deletion proof.
- AC-053-010: Grant TTL is 15 minutes, grant attempt limit is 3, and active grants are single per request/artifact/customer.
- AC-053-011: SLA, review thresholds, rate limits, alert thresholds, and timezone rules equal the constants in this spec.
- AC-053-012: Every route has request/response schema, idempotency behavior, pagination if list route, and non-disclosing error examples.
- AC-053-013: V2-051 event and audit schemas validate, contain only privacy-safe fields, and have forbidden-field tests.
- AC-053-014: Golden archive and manifest fixtures pass for every export class, including expected row counts and redaction assertions.
- AC-053-015: Production flags cannot be enabled without the gate evidence format and approvals in this spec.
- AC-053-016: V2-052 conservative default evidence fields appear in access summaries, class results, manifests, and deletion decisions; ambiguous tax/payment/legal-hold/provider dependencies fail closed to review without blocking buildable export flows for unaffected classes.

## Production Enablement Gates

Production traffic remains disabled until all of the following are true:

- BLOCKED DECISION BD-053-001 is closed with named DPO/compliance owner, deputy, escalation recipient, and support coverage schedule.
- BLOCKED DECISION BD-053-002 is closed with dated counsel/privacy approval of production copy and statutory/voluntary posture.
- BLOCKED DECISION BD-053-003 is closed with V2-052-approved retention classes, legal-hold behavior, and sensitive export-class policy.
- V2-026 route/action registry includes every V2-053 action ID and route-diff tests pass.
- V2-029 storage, scanning, KMS, lifecycle expiry, and deletion proof are exercised in staging and recorded.
- V2-042 DPO/support workflow is exercised with support-safe identity proof policy.
- V2-051 event/audit schemas are registered and forbidden-field validation passes.
- Staging evidence proves no bearer links, RLS isolation, class packaging, DPO review, download, expiry, deletion, observability, rollback, and incident runbooks.
- Rollback drill evidence is dated within 30 days of enablement.
- Per-tenant/cohort enablement record is approved by DPO, privacy/counsel, SRE, and support owner.

Gate evidence format:

```json
{
  "spec_id": "V2-053",
  "gate_id": "production_enablement",
  "tenant_or_cohort": "internal_staff|tenant_public_id|cohort_name",
  "evidence_date": "YYYY-MM-DD",
  "approvers": {
    "dpo_owner": "name_or_id",
    "privacy_counsel": "name_or_id",
    "support_owner": "name_or_id",
    "sre_owner": "name_or_id"
  },
  "artifacts": [
    "openapi_contract_test_run_id",
    "v2_026_route_diff_run_id",
    "v2_029_deletion_proof_run_id",
    "v2_051_event_schema_run_id",
    "forbidden_field_scan_run_id",
    "rollback_drill_run_id",
    "incident_runbook_drill_id"
  ],
  "decision": "approved|rejected",
  "notes_ref": "safe_ticket_or_evidence_ref"
}
```

## BLOCKED DECISIONS

### BD-053-001: Named DPO/support operating model

- Owner: Head of Privacy/Compliance with Support Operations.
- Required decision: Name the DPO/compliance owner, deputy, escalation recipient, support coverage hours, DPO queue staffing model, and P1/P2 incident contacts.
- Engineering gate: Production flags remain disabled. Internal/staff rollout is also blocked if no DPO/support coverage exists for that cohort.

### BD-053-002: Legal/privacy production posture and copy

- Owner: Privacy counsel and DPO.
- Required decision: Approve customer-facing wording for Section 11 access summary, voluntary archive posture, source access refresh process, help-center text, notification text, denial/review copy, and pre/post-commencement wording.
- Engineering gate: No customer-facing production copy, notifications, or self-serve enablement until dated approval exists.

### BD-053-003: Retention, legal hold, and sensitive class policy approval

- Owner: DPO, privacy counsel, platform privacy admin, and V2-052 owner.
- Required decision: Approve `privacy_generated_artifact_7d`, `privacy_request_audit_6y`, `privacy_download_grant_30d`, identity proof 180-day detail expiry, legal-hold exclusion behavior, and DPO review rules for sensitive classes.
- Engineering gate: Packaging can run only in synthetic staging until V2-052 approves these classes and policies.

### BD-053-004: Upstream operational evidence

- Owner: V2-026, V2-029, V2-042, V2-051, and SRE owners.
- Required decision: Provide dated evidence that step-up registry/route-diff, storage scanning/deletion proof, support/DPO workflow, event/audit registry, dashboards, rollback, and incident drills pass for V2-053.
- Engineering gate: Production enablement blocked; implementation may only be exercised with synthetic or explicitly approved internal data behind disabled customer flags.

## Definition of Done

- Schema, APIs, jobs, permissions, export registry, secure download, retention handling, audit/events, analytics, support/DPO workflow, observability, tests, rollout, rollback, and incident runbooks implement this contract.
- Golden fixtures and contract tests pass deterministically.
- Shared registry alignments are applied by their owners.
- Staging proves self-serve, DPO on-behalf, manual review, no-bearer delivery, cross-tenant denial, failed rebuild, expiry, deletion proof, observability, rollback, and incident drills.
- Production enablement remains refused until all BLOCKED DECISIONS and Production Enablement Gates are closed with dated evidence.
