spec_id: V2-061
title: Tenant Data Export and Portability
contract_status: repaired_standard_export_contract_defined
production_enablement_status: disabled_by_default_standard_gated_full_pii_fail_closed
review_status: blocked_for_production_enablement_until_blocked_decisions_and_global_go_no_go_close
source_v2_spec: specs_v2/V2-061-tenant-data-export-and-portability.md
worker_source:
  - blocked_unblock_work/V2-061
  - spec_hardening_work/V2-061
generated_at: 2026-06-13
repaired_at: 2026-06-15

# Summary

V2-061 defines tenant-owned data export and offboarding portability for verified tenant owners/admins. The only implementable tenant-facing default is a Standard export containing versioned, allowlisted, tenant-owned commercial/offboarding datasets with PII minimized or redacted by dataset class.

All behavior is disabled by default. Standard export may be implemented behind disabled flags after the dependency contracts are available, but production enablement remains gated. Full PII export is fail-closed and must not be enabled until the explicit blocked decisions in this spec are resolved and approved.

This spec is not V2-053 customer/Data Principal access export. V2-061 may reuse artifact, manifest, audit, purge, and support primitives, but it has separate actors, eligibility, datasets, and legal semantics.

# Readiness posture

- Engineering posture: Standard export contract is defined for implementation behind disabled flags, subject to V2-004, V2-026, V2-029, V2-051, and V2-052 integration readiness.
- Production posture: no tenant-facing rollout until all production enablement gates, blocked decisions, registry reconciliation, support runbooks, observability, and staging evidence pass.
- Full PII posture: disabled and fail-closed. Only the denial path, validation shell, audit rows, and DPO review scaffolding may be implemented until Full PII blocked decisions close.
- Shared contract posture: the broader V2 program no-go remains outside this spec and prevents production launch until resolved.

# Goals

- Let verified tenant owners/admins request tenant-owned Standard export for portability and offboarding.
- Enforce tenant isolation, object authorization, fresh step-up, two-person approval, auditability, retention, and deletion evidence.
- Provide a deterministic, versioned Standard export schema that avoids direct PII wherever a redacted projection exists.
- Produce manifests, checksums, storage metadata, audit rows, events, metrics, alerts, and purge proof.
- Keep Full PII unavailable until legal/DPO, key-management, country-transfer, retention, storage, and disclosure gates are approved.

# Non-goals

- Customer/Data Principal access export under V2-053.
- Raw database dump, backup restore, migration dump, analytics warehouse dump, or ad hoc SQL export.
- Export of secrets, API keys, provider credentials, platform internals, fraud models, moderation notes, raw provider payloads, private support notes, or cross-tenant aggregates.
- Bearer download links in email, SMS, push, logs, API responses, analytics events, or audit payloads.
- Single-owner fallback, support approval fallback, finance-manager fallback, or platform DPO fallback for tenant-owner approval.
- Provider-specific storage product selection. This spec defines the accepted storage/KMS/delete-proof interface and blocks production until a provider-backed implementation satisfies it.

# Dependencies

| Dependency | Purpose | Gate |
| --- | --- | --- |
| V2-004 | API envelope, tenant context, RLS, idempotency, object authorization, worker tenant isolation, audit baseline | Required before any route or worker writes. |
| V2-026 | Fresh step-up, target-bound proof, replay denial, two-person approval, staff-grade proof | Required before request, approval, cancellation, DPO decision, grant creation, or download redirect. |
| V2-029 | Private artifact storage, artifact registry, short-lived URL minting, deletion proof hooks | Required before bundle finalization or production rollout. |
| V2-030 | DPO/admin review surface and audit visibility | Required before Full PII review or exceptional Standard case review. |
| V2-048 | Feature flag registry and rollout controls | Required before code merge and rollout. |
| V2-049 | Notification primitives for status-page links only | Required before status notifications. |
| V2-051 | Event schema registry and outbox semantics | Required before state-changing routes/workers. |
| V2-052 | Retention classes, legal holds, sealed evidence, deletion proof | Required before artifact storage, audit retention, purge, or legal hold. |
| V2-053 | Boundary with customer/Data Principal export | Required to keep customer export out of V2-061 scope. |
| V2-024 | Catalog/listing/inventory source boundaries | Required for catalog and inventory dataset projections. |
| V2-040 | Invoice/tax artifact boundary | Required for tax and invoice dataset projections. |

# Actors

- Tenant owner/admin requester: starts Standard export and, if ever enabled, Full PII request.
- Secondary tenant owner/admin approver: approves or rejects another actor's request.
- Platform DPO/compliance reviewer: reviews Full PII and exceptional Standard cases.
- Platform support: views safe metadata only when case-scoped; cannot approve, build, purge, or download exports.
- SRE/storage operator: reviews storage failures, thresholds, purge, and reconcile metadata; cannot download contents.
- System worker: builds datasets, signs manifests, creates bundles, expires artifacts, purges artifacts, and reconciles storage.

# Source of truth

| Domain | Source of truth | Derived/export copy rules |
| --- | --- | --- |
| Tenant lifecycle and status | V2-004 tenant registry plus lifecycle fields listed in this spec | Export request stores a snapshot of lifecycle state and eligibility decision at request time. It is not the authority. |
| Tenant membership and capabilities | V2-004/V2-026 identity, membership, role, device-binding, and capability registries | Absence, staleness, provider error, or registry mismatch fails closed. |
| Step-up and two-person approval proof | V2-026 step-up proof store and approval primitives | Step-up proof must be single-use, target-bound, action-bound, tenant-bound, actor-bound, session-bound, device-bound, nonce-bound, and TTL-bound. |
| Export lifecycle | `tenant_export_request` row plus compare-and-swap state transition table | Queue payloads are hints only. Workers reload persisted state before every state change. |
| Dataset facts | The domain-owned table/API named in the Standard dataset matrix | Export files and manifests are immutable derived artifacts and never become source of truth. |
| Artifact object | V2-029 artifact registry plus `tenant_export_bundle` metadata | Raw object keys remain private to artifact services. URLs are minted only after grant validation. |
| Retention, legal hold, deletion proof | V2-052 retention/legal-hold/deletion-proof registry | If the registry or proof write is unavailable, purge and state transition fail closed. |
| Audit/events | Transactional audit ledger and V2-051 outbox | State changes commit only when audit/outbox rows commit in the same transaction. |
| Support visibility | Case system plus safe metadata view defined here | Support cannot infer, view, or download export contents. |
| Analytics and monitoring | V2-051 events, metrics emitted by export service/workers, and dashboards defined here | Product analytics use aggregate safe fields only and suppress low-count tenant cohorts. |

# Feature flags and registries

Expected V2-048 flag entries:

| Flag | Default | Scope | Owner | Kill-switch effect |
| --- | --- | --- | --- | --- |
| `tenant_export.enabled` | off | global and tenant allowlist | Privacy Platform PM | Hides UI entry and blocks new tenant export requests. |
| `tenant_export.standard.enabled` | off | tenant allowlist | Privacy Platform PM | Blocks Standard request creation. Existing non-terminal Standard requests move to `cancelled_by_rollback` only through rollback procedure. |
| `tenant_export.full_pii.enabled` | off | global and tenant allowlist | DPO/compliance | Always returns `full_pii_disabled` until BD-001 closes. |
| `tenant_export.offboarding_window.enabled` | off | tenant allowlist | Privacy Platform PM | Blocks offboarding eligibility path. Normal active-tenant eligibility unchanged. |
| `tenant_export.download.enabled` | off | global and tenant allowlist | SRE/storage | Blocks new download grants and redirects; does not delete artifacts. |
| `tenant_export.worker.enabled` | off | global | SRE/storage | Stops new queue claims; expiry, purge, and reconcile jobs continue unless storage incident owner pauses them. |

Expected capability registry entries:

- `tenant_export.request`
- `tenant_export.read`
- `tenant_export.approve`
- `tenant_export.cancel`
- `tenant_export.download`
- `tenant_export.support_read_safe_metadata`
- `tenant_export.dpo_decide`
- `tenant_export.sre_reconcile`
- `tenant_export.sre_override_storage_block`

Registry reconciliation must prove route names, event names, metric names, retention classes, capabilities, and flags match this spec before pilot rollout.

# Role and permission contract

The capability source of truth is the V2-004/V2-026 registry. This table is the required V2-061 mapping; registry drift fails closed.

| Actor/capability source | Request | Read status | Approve | Cancel | DPO decide | Build | Download | Purge/reconcile | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Tenant owner with active membership and `tenant_export.request` | Yes with fresh step-up | Own tenant only | Yes for another actor with fresh step-up and `tenant_export.approve` | Pending/cooling-off only | No | No | Yes when approved actor and `tenant_export.download` | No | Must have active session and device binding. |
| Tenant admin with active membership and export capabilities | Yes with fresh step-up | Own tenant only | Yes for another actor | Pending/cooling-off only | No | No | Yes when approved actor | No | Same rules as owner unless registry withholds capability. |
| Secondary owner/admin | No special fallback | Own tenant only | Yes only if distinct actor/session/device from requester | Pending/cooling-off only | No | No | Yes when approved actor | No | Cannot be the requester. |
| Finance manager | No | No by default | No | No | No | No | No | No | Explicitly denied unless future spec changes registry. |
| Platform DPO/compliance | No tenant-owner request | Safe review metadata only | No tenant-owner approval | No | Yes with staff-grade proof | No | No | No | Reviews Full PII and exceptions only. |
| Platform support | No | Safe case-scoped metadata only | No | No | No | No | No | No | Must have active case id and reason code. |
| SRE/storage operator | No | Safe storage metadata only | No | No | No | No | No | Retry/reconcile/override metadata only | No content download permission. |
| System worker service principal | No | Job-scoped persisted request only | No | No | No | Yes | No | Yes | Must set tenant context from persisted request before any data access. |

# Standard export dataset contract

Standard export schema version: `tenant_export_standard.v1.0.0`.

File format: UTF-8 JSON Lines (`.jsonl`) for row datasets, plus one `manifest.json`. Timestamps are RFC 3339 UTC. Money amounts are integer minor units plus ISO currency. All files are sorted by the stable key listed in the dataset row scope so golden-file tests are deterministic.

Required datasets fail the export if unavailable. Optional datasets record `dataset_state=skipped_optional` or `dataset_state=failed_optional` in the manifest and do not fail the export.

## Redaction profiles

| Profile | Rule |
| --- | --- |
| `R0_NONE_COMMERCIAL` | No direct PII expected. Commercial identifiers and public tenant data may be included. |
| `R1_CONTACT_MASKED` | Phone becomes `country_code` plus `last4`; email becomes first character plus domain; names become initials where needed; exact private address lines are excluded. |
| `R2_CUSTOMER_PSEUDONYMIZED` | Customer/account ids become HMAC-SHA256 with tenant-scoped export salt; names, full phone, email, exact address, notes, delivery instructions, and free text are excluded. |
| `R3_FINANCIAL_MASKED` | Bank/UPI/card/payment references are tokenized or last4 only; no full account numbers, PAN, CVV, raw provider payloads, or mandate tokens. |
| `R4_FREE_TEXT_MINIMIZED` | Free text is excluded unless the field is an enum/code. If required for a commercial reason, replace with deterministic marker `redacted_free_text_present=true`. |
| `R5_TAX_COUNTERPARTY_REDACTED` | Tax and invoice data retains tenant-owned invoice facts but redacts customer direct identifiers and any customer address below district/state. |

## Dataset matrix

| dataset_key | Owner | Source table/API | Required | Row scope and stable sort | Column schema | Redaction/PII class | Expected file | Golden fixture |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `tenant_profile` | Tenant platform | `tenant_registry.current_profile` | Required | One row for `tenant_id`; sort `tenant_id` | `tenant_public_id`, `legal_name`, `display_name`, `business_category`, `gstin_last4`, `created_at`, `status_snapshot`, `country`, `state`, `district`, `timezone` | `R1_CONTACT_MASKED`; direct tenant contacts masked | `tenant_profile.v1.jsonl` | `fixtures/tenant_export/standard_v1/tenant_profile.golden.jsonl` |
| `tenant_members_redacted` | Identity/platform | `tenant_membership.export_safe_view` | Required | Active and inactive tenant members tied to tenant; sort `member_public_id` | `member_public_id`, `role`, `capability_codes`, `membership_state`, `created_at`, `last_active_at`, `email_masked`, `phone_last4`, `device_count` | `R1_CONTACT_MASKED`; no session ids or device ids | `tenant_members_redacted.v1.jsonl` | `fixtures/tenant_export/standard_v1/tenant_members_redacted.golden.jsonl` |
| `outlets` | Merchant/store platform | `store_profile.export_safe_view` | Required | Stores/outlets owned by tenant; sort `outlet_public_id` | `outlet_public_id`, `display_name`, `outlet_state`, `service_mode`, `published_address_line1`, `district`, `state`, `postal_code_prefix`, `published_phone_last4`, `created_at`, `updated_at` | `R1_CONTACT_MASKED`; only published commercial address line allowed | `outlets.v1.jsonl` | `fixtures/tenant_export/standard_v1/outlets.golden.jsonl` |
| `catalog_items` | Catalog/inventory (V2-024) | `catalog_items.export_api.v1` | Required | Current and archived tenant catalog items; sort `catalog_item_public_id` | `catalog_item_public_id`, `sku`, `name`, `brand`, `category_path`, `unit`, `tax_category_code`, `listing_state`, `created_at`, `updated_at` | `R0_NONE_COMMERCIAL`; no supplier private contact | `catalog_items.v1.jsonl` | `fixtures/tenant_export/standard_v1/catalog_items.golden.jsonl` |
| `inventory_snapshot` | Catalog/inventory (V2-024) | `inventory_snapshot.export_api.v1` | Optional | Latest export-safe inventory per outlet/SKU; sort `outlet_public_id`, `sku` | `outlet_public_id`, `sku`, `available_quantity`, `reserved_quantity`, `snapshot_at`, `source_version` | `R0_NONE_COMMERCIAL`; stock facts only | `inventory_snapshot.v1.jsonl` | `fixtures/tenant_export/standard_v1/inventory_snapshot.golden.jsonl` |
| `order_headers_redacted` | Order lifecycle | `orders.export_safe_header_view` | Required | Orders where tenant is merchant of record in retention window; sort `order_public_id` | `order_public_id`, `order_created_at`, `order_state`, `fulfillment_mode`, `currency`, `subtotal_minor`, `tax_minor`, `discount_minor`, `total_minor`, `customer_ref_hash`, `payment_state`, `refund_state` | `R2_CUSTOMER_PSEUDONYMIZED`; no customer name/contact/address | `order_headers_redacted.v1.jsonl` | `fixtures/tenant_export/standard_v1/order_headers_redacted.golden.jsonl` |
| `order_lines` | Order lifecycle/catalog | `order_lines.export_safe_view` | Required | Lines for exported orders; sort `order_public_id`, `line_number` | `order_public_id`, `line_number`, `sku`, `catalog_item_public_id`, `item_name_snapshot`, `quantity`, `unit_price_minor`, `tax_minor`, `discount_minor`, `line_total_minor`, `substitution_state` | `R0_NONE_COMMERCIAL`; no customer fields | `order_lines.v1.jsonl` | `fixtures/tenant_export/standard_v1/order_lines.golden.jsonl` |
| `invoice_tax_redacted` | Tax/invoice (V2-040) | `invoice_artifact.export_safe_index_v1` | Required when V2-040 enabled; otherwise optional with manifest reason | Invoices issued to/from tenant in retention window; sort `invoice_public_id` | `invoice_public_id`, `order_public_id`, `invoice_type`, `issued_at`, `currency`, `taxable_value_minor`, `tax_minor`, `gross_minor`, `seller_gstin_last4`, `buyer_tax_id_last4`, `buyer_district`, `buyer_state`, `artifact_digest` | `R5_TAX_COUNTERPARTY_REDACTED`; no raw invoice PDF in Standard bundle | `invoice_tax_redacted.v1.jsonl` | `fixtures/tenant_export/standard_v1/invoice_tax_redacted.golden.jsonl` |
| `settlement_payouts` | Payments/settlement | `settlement_ledger.export_safe_view` | Optional | Tenant settlement records in retention window; sort `settlement_public_id` | `settlement_public_id`, `period_start`, `period_end`, `currency`, `gross_minor`, `fees_minor`, `tax_withheld_minor`, `net_minor`, `payout_state`, `payout_reference_hash`, `bank_account_last4`, `created_at` | `R3_FINANCIAL_MASKED`; no raw provider payloads | `settlement_payouts.v1.jsonl` | `fixtures/tenant_export/standard_v1/settlement_payouts.golden.jsonl` |
| `merchant_settings` | Tenant settings | `tenant_settings.export_safe_view` | Optional | Current export-safe tenant settings; sort `setting_key` | `setting_key`, `setting_value_code`, `setting_state`, `updated_at` | `R4_FREE_TEXT_MINIMIZED`; no secrets, tokens, credentials, webhooks, or free-text notes | `merchant_settings.v1.jsonl` | `fixtures/tenant_export/standard_v1/merchant_settings.golden.jsonl` |
| `support_case_metadata` | Support | `support_case.export_safe_index_v1` | Optional | Support cases linked to tenant; sort `case_public_id` | `case_public_id`, `case_type`, `case_state`, `opened_at`, `closed_at`, `public_resolution_code`, `redacted_free_text_present` | `R4_FREE_TEXT_MINIMIZED`; no private support notes or attachments | `support_case_metadata.v1.jsonl` | `fixtures/tenant_export/standard_v1/support_case_metadata.golden.jsonl` |
| `export_manifest` | Tenant export service | `tenant_export_manifest_builder.v1` | Required | One manifest for the bundle; sort datasets by `dataset_key` | `schema_version`, `export_request_id`, `tenant_public_id`, `tier`, `created_at`, `expires_at`, `dataset_scope_hash`, `datasets[]`, `bundle_sha256`, `manifest_sha256`, `signature_key_id`, `redaction_profiles[]`, `retention_class`, `delete_after` | Safe metadata only; no raw storage key | `manifest.json` | `fixtures/tenant_export/standard_v1/manifest.golden.json` |

Dataset extraction must use the source table/API named above. If a source view/API is unavailable, no alternate table or ad hoc query may be substituted without a schema-version update and new golden fixtures.

# Full PII contract

Full PII request handling is restricted to validation, fail-closed response, audit, and DPO review scaffolding while `tenant_export.full_pii.enabled=false`.

If BD-001 is resolved in a future revision, Full PII must require:

- Purpose, lawful basis, intended recipient, recipient country, retention plan, security contact, and legal disclosure version.
- Reviewed recipient public-key fingerprint bound to the export request before DPO approval.
- Primary and secondary approvers who are distinct owner/admin actors with fresh step-up.
- DPO/compliance approval with staff-grade proof and approved dataset scope hash.
- Recipient-key encryption in addition to artifact-at-rest encryption.
- Country/transfer rule evaluation before queueing.
- Separate retention class and disclosure text approval.

Until every Full PII gate is complete, all Full PII create attempts return `full_pii_disabled` or `dpo_review_required` without creating a buildable export.

# Offboarding eligibility

Eligibility source of truth:

- Tenant lifecycle state: V2-004 tenant registry.
- Actor membership/capability/device state: V2-004/V2-026 identity and membership registries.
- Legal hold and deletion/anonymization state: V2-052.
- Dispute/security restriction state: tenant lifecycle registry fields `dispute_state`, `security_hold_state`, and `manual_recovery_state`.

Precedence is deny-first. The first matching deny row below wins before any allow row.

| Tenant condition | Eligibility | Error/state | Notes |
| --- | --- | --- | --- |
| `deleted_at` set | Deny | `tenant_deleted` | No new export can be requested. Existing artifacts proceed only to expiry/purge unless legal hold applies. |
| `anonymized_at` set | Deny | `tenant_anonymized` | Source facts are no longer available for portability. |
| No active owner/admin with required capability | Deny | `secondary_approver_missing` or `owner_verification_failed` | Support cannot substitute an owner/admin. |
| `ownerless=true` | Deny | `owner_verification_failed` | Requires separate ownership recovery outside V2-061. |
| `dispute_state in [ownership_dispute, court_order_pending]` | Deny | `tenant_disputed` | DPO/support may view safe metadata only. |
| `security_hold_state in [fraud_hold, account_compromise_hold, legal_preservation_hold]` | Deny for self-service | `security_review_required` | No build or download until the hold clears. |
| `manual_recovery_state != none` | Deny | `tenant_recovery_pending` | Eligible only after recovery state returns to `none` and membership registry is current. |
| `lifecycle_state=active` | Allow if flags, permissions, two-person approval, and rate limits pass | Normal Standard path | Active commerce state is not modified by export. |
| `lifecycle_state=cancellation_pending` | Allow if flags, permissions, two-person approval, and rate limits pass | Normal Standard path | Offboarding flag not required until tenant is no longer active. |
| `lifecycle_state=cancelled` and `cancelled_at <= 30 calendar days ago` | Allow only when `tenant_export.offboarding_window.enabled=true` | Offboarding Standard path | Normal commerce remains disabled. |
| `lifecycle_state=terminated` and `terminated_at <= 30 calendar days ago` and `termination_reason not in [fraud, security, legal_order]` | Allow only when `tenant_export.offboarding_window.enabled=true` | Offboarding Standard path | Termination reasons are safe enum codes only. |
| `lifecycle_state=suspended` | Deny self-service | `tenant_suspended` | Suspended tenants must return to active/cancelled/terminated eligible state first. |
| `cancelled_at` or `terminated_at` older than 30 calendar days | Deny | `offboarding_window_expired` | Existing ready artifacts still expire/purge by TTL. |

Offboarding eligibility is evaluated at request creation, approval, queue claim, grant creation, and redirect. If eligibility changes to deny, the current state transition fails closed and emits `tenant_export.denied.v1`.

# User/system journeys

## Standard export

1. Tenant owner/admin opens the tenant export page in an active session.
2. Requester completes fresh V2-026 step-up and submits a Standard request with an `Idempotency-Key` header.
3. System validates flags, tenant lifecycle, actor permission, registry freshness, two-owner availability, abuse thresholds, request uniqueness, dataset allowlist, and idempotency.
4. Secondary tenant owner/admin receives a status-page notification, opens the authenticated page, completes fresh step-up, and approves or rejects.
5. Approved requests enter a 5 minute cooling-off period. Either approving actor can cancel during cooling-off.
6. Worker claims the queued request, reloads persisted state, sets tenant context, and extracts allowlisted datasets using Standard redaction profiles.
7. Worker signs the manifest, creates an encrypted artifact bundle, stores metadata, emits events, and marks the export ready.
8. Approved actors use active session plus fresh step-up to create a one-time download grant.
9. Download endpoint validates grant, actor, session, tenant, object authorization, artifact status, expiry, and download flag, then mints a short-lived object URL.
10. Artifact expires after 72 hours and purge/reconcile jobs remove content and record deletion proof.

## Full PII export

1. Request path returns `full_pii_disabled` while `tenant_export.full_pii.enabled` is off or BD-001 is open.
2. If enabled later, requester provides the Full PII fields listed in this spec.
3. Primary and secondary approvers must be distinct owner/admin actors with fresh step-up.
4. DPO/compliance must approve the request and dataset scope hash before cooling-off starts.
5. Worker encrypts the bundle for the approved recipient key and includes only DPO-approved datasets.

## Offboarding window

1. Verified owners/admins can request Standard export for 30 calendar days after cancellation or eligible termination only when `tenant_export.offboarding_window.enabled` is enabled.
2. Normal commerce remains disabled.
3. Deleted, anonymized, ownerless, disputed, suspended, security-held, or manually recovered tenants are denied by precedence table.

# Functional requirements

- FR-001: All routes require authenticated session and V2-004 tenant context.
- FR-002: All tenant-scoped reads and writes run under forced RLS with `app.tenant_id`, `app.actor_id`, `app.request_id`, and `app.capability_set_version`.
- FR-003: State-changing routes require the `Idempotency-Key` request header and the shared V2-004 `idempotency_record` authority keyed by `(tenant_id, scope, key)`. The server computes the V2-004 `request_hash`; matching replays return the stored deterministic response and hash mismatches fail closed.
- FR-004: Request, approval, cancellation, DPO decision, download grant creation, and download redirect require fresh V2-026 step-up.
- FR-005: Two-person approval requires distinct active actors, sessions, device bindings, and step-up proof ids.
- FR-006: The requester cannot approve their own export.
- FR-007: Tenants without two active owner/admin actors with required capabilities are denied by default.
- FR-008: Only one active export per tenant/tier is allowed.
- FR-009: Standard export uses the exact dataset matrix and redaction profiles in this spec.
- FR-010: Standard worker must not load unmasked direct identifiers into general buffers when a redacted projection exists.
- FR-011: Full PII request returns fail-closed error while `tenant_export.full_pii.enabled` is disabled or BD-001 is open.
- FR-012: Full PII requires DPO decision, legal disclosure version, lawful basis, recipient metadata, approved dataset hash, country/transfer evaluation, and recipient public-key fingerprint.
- FR-013: Dataset scope hash is immutable after approval.
- FR-014: Worker must reload export request by id and derive tenant from persisted state, never from queue payload alone.
- FR-015: Bundle manifest includes schema version, dataset files, row counts, byte counts, checksums, redaction profile, signature key id, encryption mode, retention class, and expiry.
- FR-016: Export artifacts are private and encrypted at rest through the V2-029 accepted interface.
- FR-017: No API response, event, notification, analytics row, log, or audit row may include raw storage key, reusable bearer URL, signed object URL, or unredacted export content.
- FR-018: Download grants are one-time, actor-bound, session-bound, tenant-bound, object-bound, nonce-bound, and expire within 15 minutes.
- FR-019: Object URL TTL is at most 5 minutes and minted only after grant validation.
- FR-020: Ready artifacts expire after 72 hours by default.
- FR-021: Purge creates deletion evidence and emits audit/event rows.
- FR-022: Legal hold prevents artifact purge only through V2-052 accepted retention/legal-hold class.
- FR-023: Large exports over threshold move to `blocked_storage`.
- FR-024: Cross-tenant request, build, grant, or download attempts are denied without leaking object existence.
- FR-025: Every state transition writes an audit row and V2-051 outbox event with safe fields only in the same transaction.
- FR-026: Support/admin/SRE views expose only safe metadata fields listed in this spec.
- FR-027: New requests and grants fail closed when audit, event outbox, registry, step-up, storage, retention, or object authorization dependencies are unavailable.
- FR-028: Product analytics events are aggregate-safe and must not contain tenant names, customer ids, direct identifiers, object keys, URLs, purpose free text, or recipient free text.

# Data model

## `tenant_export_request`

- `id`: UUID.
- `tenant_id`: UUID, RLS partition key.
- `tenant_public_id`: string safe display id.
- `tier`: enum `standard`, `full_pii`.
- `lifecycle_state`: enum from state machine.
- `dataset_schema_version`: string, `tenant_export_standard.v1.0.0` for Standard.
- `dataset_scope`: JSON array of dataset keys.
- `dataset_scope_hash`: SHA-256 over canonical dataset scope and schema version.
- `purpose_code`: enum `portability`, `offboarding`, `legal_compliance`, `other_dpo_review_required`.
- `purpose_free_text_redacted`: boolean.
- `intended_recipient_code`: enum for Full PII only; no free-text recipient in Standard.
- `recipient_country`: ISO country code for Full PII only.
- `requested_retention_days`: integer for Full PII only.
- `lawful_basis`: enum for Full PII only.
- `legal_disclosure_version`: string for Full PII only.
- `recipient_public_key_fingerprint`: string for Full PII only.
- `requested_by_actor_id`: UUID.
- `approved_by_actor_id`: UUID nullable.
- `dpo_decision_id`: UUID nullable.
- `eligibility_snapshot`: JSON safe enum fields.
- `blocked_reason_code`: enum nullable.
- `created_at`, `approved_at`, `ready_at`, `expires_at`, `purged_at`: timestamps.
- `version`: integer optimistic-lock version.

Constraints:

- Unique active export by `(tenant_id, tier)` for non-terminal lifecycle states; this is business lifecycle uniqueness only and must not be used as idempotency authority.
- No idempotency uniqueness lives on `tenant_export_request`; V2-004 `idempotency_record (tenant_id, scope, key)` is the only replay/hash/response authority.
- `approved_by_actor_id` must differ from `requested_by_actor_id`.
- Full PII requires lawful basis, legal disclosure version, DPO decision, country/transfer evaluation, and recipient public-key fingerprint before `queued`.

## `tenant_export_dataset_result`

- `id`: UUID.
- `tenant_id`: UUID.
- `export_request_id`: UUID.
- `dataset_key`: string.
- `dataset_required`: boolean.
- `dataset_state`: enum `pending`, `running`, `completed`, `skipped_optional`, `failed_optional`, `failed_required`.
- `file_path`: manifest-relative path only.
- `row_count`: integer.
- `byte_count`: integer.
- `sha256`: lowercase hex.
- `redaction_profile`: enum from this spec.
- `source_version`: source API/table version.
- `started_at`, `completed_at`: timestamps.
- `error_code`: enum nullable.

Constraints:

- Unique `(tenant_id, export_request_id, dataset_key)`.
- `tenant_id` must match parent request.
- Required dataset failure moves parent request to `failed_terminal`.
- Optional dataset failure is recorded in manifest and event payload.

## `tenant_export_bundle`

- `id`: UUID.
- `tenant_id`: UUID.
- `export_request_id`: UUID.
- `schema_version`: string.
- `artifact_id`: V2-029 artifact registry id.
- `storage_bucket_ref`: opaque provider ref.
- `storage_key_ref`: opaque provider ref.
- `storage_version_ref`: opaque provider ref nullable.
- `bundle_sha256`: lowercase hex.
- `manifest_sha256`: lowercase hex.
- `manifest_signature_key_id`: opaque key id.
- `byte_count`: integer.
- `encryption_mode`: enum `artifact_service_managed`, `recipient_public_key_wrapped`.
- `kms_key_ref`: opaque key ref.
- `recipient_public_key_fingerprint`: nullable.
- `retention_class`: enum `tenant_export_artifact_72h`, `tenant_export_artifact_legal_hold`.
- `created_at`, `expires_at`, `deleted_at`: timestamps.
- `delete_proof_id`: UUID nullable.

Raw storage keys are never exposed outside authorized artifact services.

## `tenant_export_download_grant`

- `id`: UUID.
- `tenant_id`: UUID.
- `export_request_id`: UUID.
- `bundle_id`: UUID.
- `actor_id`: UUID.
- `session_id_hash`: HMAC-SHA256.
- `device_binding_hash`: HMAC-SHA256.
- `ip_hash`: HMAC-SHA256.
- `user_agent_hash`: HMAC-SHA256.
- `nonce_hash`: HMAC-SHA256.
- `grant_state`: enum `active`, `used`, `expired`, `revoked`, `denied`.
- `created_at`, `expires_at`, `used_at`, `revoked_at`: timestamps.

## `tenant_export_dpo_decision`

- `id`: UUID.
- `tenant_id`: UUID.
- `export_request_id`: UUID.
- `reviewed_by_actor_id`: UUID.
- `decision`: enum `approved`, `rejected`, `needs_more_information`.
- `legal_basis`: enum.
- `case_id`: support/compliance case id.
- `reason_code`: enum.
- `approved_dataset_scope_hash`: SHA-256 nullable.
- `recipient_public_key_fingerprint`: string nullable.
- `country_transfer_decision`: enum nullable.
- `created_at`: timestamp.

# API contract

All APIs use V2-004 envelopes, tenant context, authorization, idempotency, and error shape. Producers are the Tenant Export API service. Consumers are tenant export UI, admin/DPO UI, support/SRE safe metadata UI, and system workers where named.

Mutating HTTP routes must not accept body-supplied idempotency fields. They require the `Idempotency-Key` request header and use the shared V2-004 `idempotency_record (tenant_id, scope, key)` with server-computed `request_hash`; this record is the only replay/hash/response authority. `X-Request-ID` is optional correlation only, generated when absent and returned in the response envelope/header; it never participates in idempotency.

Common response envelope:

```json
{
  "request_id": "req_...",
  "data": {},
  "errors": [],
  "meta": {
    "idempotency_replayed": false,
    "schema_version": "tenant_export_api.v1"
  }
}
```

Common error object:

```json
{
  "code": "cross_tenant_denied",
  "message_key": "tenant_export.cross_tenant_denied",
  "safe_detail": "The export is not available for this tenant context.",
  "retryable": false
}
```

## Tenant routes

### `POST /v1/tenant/exports`

- Consumer: tenant export UI.
- Capability: `tenant_export.request`.
- Step-up: required, target `tenant_id`, action `tenant_export.request`, optional `tier`.
- Idempotency: required header `Idempotency-Key`; V2-004 stores the server-computed `request_hash`, replay returns `200` with original `export_id` and `meta.idempotency_replayed=true` when the hash matches, and mismatch returns `409 idempotency_body_mismatch`.
- Request body:

```json
{
  "tier": "standard",
  "purpose_code": "portability",
  "dataset_schema_version": "tenant_export_standard.v1.0.0",
  "dataset_keys": ["tenant_profile", "tenant_members_redacted", "outlets", "catalog_items", "order_headers_redacted", "order_lines", "invoice_tax_redacted"],
  "full_pii": {
    "lawful_basis": null,
    "intended_recipient_code": null,
    "recipient_country": null,
    "requested_retention_days": null,
    "recipient_public_key_fingerprint": null,
    "legal_disclosure_version": null
  }
}
```

- Success response `201`:

```json
{
  "export_id": "tex_...",
  "tenant_public_id": "ten_...",
  "tier": "standard",
  "lifecycle_state": "approval_pending",
  "dataset_scope_hash": "sha256:...",
  "approval": {
    "requester_actor_id": "act_...",
    "secondary_approval_required": true,
    "self_approval_allowed": false
  },
  "expires_at": null,
  "available_actions": ["cancel"]
}
```

- Errors/statuses: `400 dataset_not_allowed`, `400 full_pii_disabled`, `400 recipient_key_required`, `401 unauthenticated`, `403 missing_capability`, `403 secondary_approver_missing`, `403 security_review_required`, `404 cross_tenant_denied`, `409 export_already_active`, `409 idempotency_body_mismatch`, `422 tenant_deleted`, `422 tenant_anonymized`, `422 offboarding_window_expired`, `429 rate_limited`, `503 dependency_unavailable`.

### `GET /v1/tenant/exports`

- Consumer: tenant export UI.
- Capability: `tenant_export.read`.
- Query: `state`, `tier`, `created_after`, `created_before`, `page_token`, `limit` with max 50 and default 20.
- Success response `200`:

```json
{
  "items": [
    {
      "export_id": "tex_...",
      "tier": "standard",
      "lifecycle_state": "ready",
      "created_at": "2026-06-15T00:00:00Z",
      "ready_at": "2026-06-15T00:10:00Z",
      "expires_at": "2026-06-18T00:10:00Z",
      "dataset_schema_version": "tenant_export_standard.v1.0.0",
      "dataset_count": 12,
      "available_actions": ["download"]
    }
  ],
  "next_page_token": null
}
```

- Errors/statuses: `401`, `403 missing_capability`, `404 cross_tenant_denied`, `429 rate_limited`.

### `GET /v1/tenant/exports/{export_id}`

- Consumer: tenant export UI.
- Capability: `tenant_export.read`.
- Path auth: `export_id` must belong to current tenant context.
- Success response `200`:

```json
{
  "export_id": "tex_...",
  "tenant_public_id": "ten_...",
  "tier": "standard",
  "lifecycle_state": "ready",
  "blocked_reason_code": null,
  "requester_actor_id": "act_...",
  "approved_by_actor_id": "act_...",
  "dataset_schema_version": "tenant_export_standard.v1.0.0",
  "dataset_scope_hash": "sha256:...",
  "datasets": [
    {
      "dataset_key": "order_headers_redacted",
      "dataset_state": "completed",
      "row_count": 25,
      "byte_count": 5500,
      "redaction_profile": "R2_CUSTOMER_PSEUDONYMIZED"
    }
  ],
  "bundle": {
    "bundle_id": "teb_...",
    "byte_count": 150000,
    "manifest_sha256": "sha256:...",
    "expires_at": "2026-06-18T00:10:00Z"
  },
  "available_actions": ["download"]
}
```

- Errors/statuses: `401`, `403 missing_capability`, `404 cross_tenant_denied`, `410 object_expired`, `429 rate_limited`.

### `POST /v1/tenant/exports/{export_id}/approvals`

- Consumer: tenant export UI.
- Capability: `tenant_export.approve`.
- Step-up: required, target `tenant_id`, `export_id`, action `tenant_export.approve`, actor/session/device.
- Idempotency: required header `Idempotency-Key`; V2-004 `idempotency_record` owns replay via server-computed `request_hash`.
- Request body:

```json
{
  "decision": "approved",
  "reason_code": "tenant_owner_confirmed"
}
```

- Success response `200`:

```json
{
  "export_id": "tex_...",
  "lifecycle_state": "cooling_off",
  "cooling_off_ends_at": "2026-06-15T00:05:00Z",
  "approved_by_actor_id": "act_...",
  "available_actions": ["cancel"]
}
```

- Rejection response `200`:

```json
{
  "export_id": "tex_...",
  "lifecycle_state": "rejected",
  "rejected_by_actor_id": "act_...",
  "available_actions": []
}
```

- Errors/statuses: `400 invalid_transition`, `401`, `403 self_approval_denied`, `403 missing_capability`, `403 step_up_required`, `403 security_review_required`, `404 cross_tenant_denied`, `409 version_conflict`, `429 rate_limited`, `503 dependency_unavailable`.

### `POST /v1/tenant/exports/{export_id}/cancel`

- Consumer: tenant export UI.
- Capability: `tenant_export.cancel`.
- Step-up: required.
- Idempotency: required header `Idempotency-Key`; V2-004 `idempotency_record` owns replay via server-computed `request_hash`.
- Request body:

```json
{
  "reason_code": "cooling_off_cancelled_by_owner"
}
```

- Success response `200`: `{"export_id":"tex_...","lifecycle_state":"cancelled","available_actions":[]}`.
- Errors/statuses: `400 invalid_transition`, `401`, `403 missing_capability`, `404 cross_tenant_denied`, `409 version_conflict`, `429 rate_limited`.

### `POST /v1/tenant/exports/{export_id}/download-grants`

- Consumer: tenant export UI.
- Capability: `tenant_export.download`.
- Step-up: required, target `tenant_id`, `export_id`, `bundle_id`, action `tenant_export.download_grant`.
- Idempotency: required header `Idempotency-Key`; V2-004 `idempotency_record` owns replay via server-computed `request_hash`.
- Request body:

```json
{
  "bundle_id": "teb_...",
  "acknowledged_expiry": true
}
```

- Success response `201`:

```json
{
  "grant_id": "teg_...",
  "export_id": "tex_...",
  "bundle_id": "teb_...",
  "expires_at": "2026-06-15T00:15:00Z",
  "download_path": "/v1/tenant/exports/tex_.../download/teg_..."
}
```

- Errors/statuses: `400 export_not_ready`, `400 acknowledged_expiry_required`, `401`, `403 missing_capability`, `403 grant_not_session_bound`, `403 object_authorization_denied`, `404 cross_tenant_denied`, `410 object_expired`, `429 rate_limited`, `503 dependency_unavailable`.

### `GET /v1/tenant/exports/{export_id}/download/{grant_id}`

- Consumer: tenant browser session.
- Capability: `tenant_export.download`.
- Step-up: required and must match grant creation target.
- Redirect semantics: on success, atomically mark grant `used`, emit audit/event rows, and return `303 See Other` with `Location` set to a V2-029 object URL whose TTL is at most 5 minutes. The object URL is never represented in JSON and never logged.
- Success response: `303` only.
- Failure response: JSON error envelope; no redirect.
- Errors/statuses: `401`, `403 grant_not_session_bound`, `403 object_authorization_denied`, `403 missing_capability`, `404 cross_tenant_denied`, `409 grant_already_used`, `410 grant_expired`, `410 object_expired`, `429 rate_limited`, `503 dependency_unavailable`.

## Admin/DPO/SRE/support routes

### `GET /v1/admin/tenant-exports/review`

- Consumer: admin/DPO UI.
- Capability: `tenant_export.dpo_decide` for DPO queue, `tenant_export.support_read_safe_metadata` for support safe view, or `tenant_export.sre_reconcile` for SRE storage view.
- Staff-grade proof: required for DPO decisions and SRE override actions; read-only support safe view requires case-scoped proof.
- Query: `queue`, `tier`, `state`, `case_id`, `page_token`, `limit` max 50.
- Success response `200` contains safe metadata only: `export_id`, `tenant_public_id`, `tier`, `lifecycle_state`, `blocked_reason_code`, `dataset_scope_hash`, `byte_count`, `row_count`, `created_at`, `expires_at`, `case_id`, `review_required_reason`.
- Errors/statuses: `401`, `403 missing_capability`, `403 case_scope_required`, `429 rate_limited`.

### `POST /v1/admin/tenant-exports/{export_id}/dpo-decisions`

- Consumer: admin/DPO UI.
- Capability: `tenant_export.dpo_decide`.
- Staff-grade step-up: required.
- Idempotency: required header `Idempotency-Key`; V2-004 `idempotency_record` owns replay via server-computed `request_hash`.
- Request body:

```json
{
  "decision": "approved",
  "case_id": "case_...",
  "legal_basis": "contractual_obligation",
  "approved_dataset_scope_hash": "sha256:...",
  "recipient_public_key_fingerprint": "SHA256:...",
  "country_transfer_decision": "approved_domestic",
  "reason_code": "all_full_pii_gates_met"
}
```

- Success response `200`: `{"export_id":"tex_...","dpo_decision_id":"ted_...","lifecycle_state":"cooling_off"}` or rejection state.
- Errors/statuses: `400 full_pii_disabled`, `400 recipient_key_required`, `400 disclosure_version_unapproved`, `400 country_transfer_not_allowed`, `401`, `403 missing_capability`, `404 cross_tenant_denied`, `409 version_conflict`, `429 rate_limited`.

### `POST /v1/admin/tenant-exports/{export_id}/storage-review`

- Consumer: SRE/storage UI.
- Capability: `tenant_export.sre_override_storage_block`.
- Staff-grade step-up: required.
- Idempotency: required header `Idempotency-Key`; V2-004 `idempotency_record` owns replay via server-computed `request_hash`.
- Threshold override approval evidence: requires one `sre_storage` approval plus one distinct non-SRE approver with role `security_owner` or `dpo_compliance`. Reject evidence when all approvers are SRE/storage, when the non-SRE approver is missing, or when both approvals come from the same actor.
- Request body:

```json
{
  "decision": "retry_with_threshold_override",
  "case_id": "case_...",
  "max_rows_override": 1500000,
  "max_bytes_override": 3221225472,
  "approval_evidence": [
    {
      "role": "sre_storage",
      "approved_by": "user:sre-owner",
      "approved_at": "2026-06-15T00:00:00Z"
    },
    {
      "role": "security_owner",
      "approved_by": "user:security-owner",
      "approved_at": "2026-06-15T00:01:00Z"
    }
  ],
  "reason_code": "pilot_sre_approved_once"
}
```

- Success response `200`: `{"export_id":"tex_...","lifecycle_state":"queued","override_expires_at":"2026-06-16T00:00:00Z"}`.
- Errors/statuses: `400 invalid_transition`, `400 override_limit_exceeded`, `400 invalid_override_approval`, `401`, `403 missing_capability`, `403 case_scope_required`, `404 cross_tenant_denied`, `409 version_conflict`.

# Error codes

Required error codes:

- `account_compromise_suspected`
- `acknowledged_expiry_required`
- `case_scope_required`
- `country_transfer_not_allowed`
- `cross_tenant_denied`
- `dataset_not_allowed`
- `dependency_unavailable`
- `disclosure_version_unapproved`
- `dpo_review_required`
- `export_already_active`
- `export_not_ready`
- `full_pii_disabled`
- `grant_already_used`
- `grant_expired`
- `grant_not_session_bound`
- `idempotency_body_mismatch`
- `invalid_override_approval`
- `invalid_transition`
- `legal_hold_blocks_purge`
- `missing_capability`
- `object_authorization_denied`
- `object_expired`
- `offboarding_window_expired`
- `owner_verification_failed`
- `rate_limited`
- `recipient_key_required`
- `secondary_approver_missing`
- `security_review_required`
- `self_approval_denied`
- `tenant_anonymized`
- `tenant_deleted`
- `tenant_disputed`
- `tenant_export.size_requires_manual_review`
- `tenant_recovery_pending`
- `tenant_suspended`
- `version_conflict`

# State machine

Lifecycle states:

- `approval_pending`
- `rejected`
- `cancelled`
- `cancelled_by_rollback`
- `blocked_dpo_review`
- `cooling_off`
- `queued`
- `building`
- `blocked_storage`
- `ready`
- `expired`
- `legal_hold`
- `purging`
- `purged`
- `failed_retryable`
- `failed_terminal`

Allowed transitions:

| From | To | Owner | Required proof |
| --- | --- | --- | --- |
| `approval_pending` | `rejected`, `cancelled`, `blocked_dpo_review`, `cooling_off` | API | Step-up, capability, CAS |
| `blocked_dpo_review` | `rejected`, `cancelled`, `cooling_off` | DPO API | Staff proof, DPO capability, CAS |
| `cooling_off` | `cancelled`, `queued`, `cancelled_by_rollback` | API/worker/rollback | Step-up for cancel; worker timer for queue; rollback record |
| `queued` | `building`, `cancelled_by_rollback`, `failed_retryable` | Worker/rollback | Worker lease, CAS |
| `building` | `ready`, `blocked_storage`, `failed_retryable`, `failed_terminal` | Worker | Dataset checksums, storage proof, CAS |
| `blocked_storage` | `queued`, `failed_terminal`, `cancelled_by_rollback` | SRE API/rollback | Staff proof, case id, threshold decision |
| `ready` | `expired`, `purging`, `legal_hold`, `cancelled_by_rollback` | Worker/rollback | TTL, V2-052 legal hold, rollback record |
| `legal_hold` | `ready`, `purging` | V2-052/legal hold job | Hold release proof |
| `expired` | `purging` | Worker | TTL, CAS |
| `purging` | `purged`, `failed_retryable` | Worker | Delete proof or retryable storage failure |
| `failed_retryable` | `queued`, `failed_terminal` | Worker/SRE | Retry budget or terminal owner decision |

Forbidden transitions:

- `approval_pending` to `queued`.
- `blocked_dpo_review` to `queued`.
- `building` to `cancelled`.
- `ready` to `building`.
- `purged` to any non-terminal state.
- Any transition when request tenant does not match context tenant.
- Full PII to `queued` without DPO approval, legal gates, recipient key, and country/transfer approval.

## Persistence enforcement

State transitions must use compare-and-swap:

```sql
UPDATE tenant_export_request
SET lifecycle_state = :to_state,
    version = version + 1,
    updated_at = :now
WHERE id = :export_id
  AND tenant_id = :tenant_id
  AND lifecycle_state = :from_state
  AND version = :expected_version;
```

- Zero rows updated returns `409 version_conflict` or worker retry.
- Worker claim lease is 10 minutes with a 30 second lock wait timeout.
- Worker retry budget is 3 attempts per stage or 24 hours, whichever comes first.
- `failed_retryable` older than 24 hours escalates to SRE; after SRE decision or 72 hours without successful retry, it moves to `failed_terminal`.
- All state transitions write audit and event rows in the same transaction. If audit/outbox write fails, the transition fails.

# Background jobs

| Job | Producer/owner | Consumer | Inputs | Outputs | Failure behavior |
| --- | --- | --- | --- | --- | --- |
| `tenant_export.approval_timeout` | Export scheduler | Export service | `approval_pending` older than 7 days | `cancelled` with reason `approval_timeout` | Retry 3 times, then alert P2. |
| `tenant_export.cooling_off_complete` | Export scheduler | Export service | `cooling_off` with timer elapsed | `queued` | Fails closed if flags/audit/outbox unavailable. |
| `tenant_export.build` | Export queue | Export worker | `queued` request id only | `building`, dataset jobs | Reloads request and tenant context before access. |
| `tenant_export.dataset_extract` | Export worker | Domain source APIs | Dataset key and request id | JSONL file, checksum, dataset result | Required failure terminates; optional failure records manifest row. |
| `tenant_export.bundle_finalize` | Export worker | V2-029 artifact service | Dataset files and manifest | Encrypted bundle, artifact id, storage metadata | Checksum/storage mismatch moves to `blocked_storage`. |
| `tenant_export.notify_ready` | Export worker | V2-049 notification service | Ready export id | Status-page notification with no URL | Notification failure does not expose URL; retries 3 times. |
| `tenant_export.expire` | Export scheduler | Export service | Ready artifacts past TTL | `expired` | Fails closed if audit/outbox unavailable. |
| `tenant_export.purge` | Export scheduler | V2-029/V2-052 | Expired or released artifact | Delete proof, `purged` | Legal hold moves to `legal_hold`; storage failure alerts. |
| `tenant_export.reconcile_storage` | SRE scheduler | V2-029 artifact registry | Artifact metadata | mismatch events, remediation cases | P1 on missing, extra, undeleted, or checksum mismatch. |

# Storage, KMS, retention, and deletion

V2-029 owns private artifact storage implementation. V2-061 accepts only this interface:

## `ArtifactCreateV1`

Input:

```json
{
  "tenant_id": "uuid",
  "export_request_id": "uuid",
  "classification": "tenant_export_standard",
  "retention_class": "tenant_export_artifact_72h",
  "manifest_sha256": "sha256:...",
  "bundle_sha256": "sha256:...",
  "byte_count": 12345,
  "encryption_mode": "artifact_service_managed",
  "kms_key_ref": "kmsref_...",
  "expires_at": "2026-06-18T00:00:00Z"
}
```

Output:

```json
{
  "artifact_id": "art_...",
  "storage_bucket_ref": "opaque",
  "storage_key_ref": "opaque",
  "storage_version_ref": "opaque",
  "created_at": "2026-06-15T00:00:00Z"
}
```

## `ArtifactMintUrlV1`

Input: `tenant_id`, `artifact_id`, `actor_id`, `session_id_hash`, `grant_id`, `ttl_seconds <= 300`.

Output: provider URL returned only as an HTTP redirect location. It must not be serialized in JSON, events, audit rows, logs, metrics, or notifications.

## `ArtifactDeleteV1`

Input: `tenant_id`, `artifact_id`, `reason_code`, `requested_by_job_id`.

Output:

```json
{
  "delete_proof_id": "tdp_...",
  "artifact_id": "art_...",
  "deleted_at": "2026-06-18T00:05:00Z",
  "provider_delete_receipt_hash": "sha256:...",
  "pre_delete_bundle_sha256": "sha256:...",
  "post_delete_lookup_result": "not_found",
  "retention_class": "tenant_export_artifact_72h",
  "legal_hold_state": "none"
}
```

## `ArtifactLegalHoldV1`

Input: `tenant_id`, `artifact_id`, `hold_id`, `hold_state`, `authority`, `expires_at`.

Output: `legal_hold_state`, `effective_at`, `hold_proof_hash`.

Required behavior:

- Standard artifact retention class: `tenant_export_artifact_72h`; content TTL 72 hours after `ready_at`.
- Pending approval TTL: 7 days.
- Download grant retention: grant secret expires in 15 minutes; safe metadata retained for 180 days.
- Request/audit/event retention class: `tenant_export_audit_7y` unless V2-052 mandates a stricter class.
- Deletion proof retention class: `tenant_export_delete_proof_7y` unless V2-052 mandates stricter class.
- Legal hold retention class: `tenant_export_artifact_legal_hold`; download grants remain blocked unless a separately approved legal workflow permits access.
- Provider-specific storage, KMS key, object-lock, restore drill, and delete-proof implementation remain blocked by BD-002 before production.

Storage acceptance fixtures:

- `fixtures/tenant_export/storage/artifact_create_v1.accepted.json`
- `fixtures/tenant_export/storage/artifact_mint_url_v1.accepted.json`
- `fixtures/tenant_export/storage/artifact_delete_proof_v1.accepted.json`
- `fixtures/tenant_export/storage/artifact_legal_hold_v1.accepted.json`
- `fixtures/tenant_export/storage/reconcile_missing_object_v1.accepted.json`

# Abuse, rate limits, and manual review

Rate limits and quotas are enforced before state changes:

| Control | Limit | Error/action | Owner |
| --- | --- | --- | --- |
| Active exports | 1 active export per tenant per tier | `export_already_active` | Export API |
| Standard export creation attempts | 3 attempts per tenant per 24 hours | `rate_limited` | Export API |
| Successful Standard exports | 2 per tenant per rolling 30 days | `rate_limited` | Export API |
| Approval attempts | 5 per actor per export per 24 hours | `rate_limited` | Export API |
| Download grants | 2 active grants per approved actor per bundle per 24 hours | `rate_limited` | Export API |
| Redirect attempts | 3 denied attempts per grant | revoke grant and audit | Export API |
| Cross-tenant denials | 3 per actor/session in 15 minutes | `account_compromise_suspected`, P1 security alert | Security/SRE |
| Same requester/approver device binding | 0 allowed | `self_approval_denied` or `approval_collusion_suspected` | Export API |
| Recent credential reset or device change | deny for 24 hours | `security_review_required` | Identity/security |

Size thresholds:

- Total Standard export rows greater than 1,000,000 moves request to `blocked_storage`.
- Any single dataset greater than 500,000 rows moves request to `blocked_storage`.
- Bundle size greater than 2 GiB moves request to `blocked_storage`.
- Build duration greater than 30 minutes moves request to `blocked_storage`.
- Any checksum mismatch moves request to `blocked_storage`.

Manual review path:

1. Worker sets `blocked_storage` with safe reason code and emits `tenant_export.storage_reconcile_mismatch.v1` when applicable.
2. Tenant UI shows safe copy: export needs operational review; no content is exposed.
3. SRE/storage opens or links a case and reviews safe metadata only: row counts, byte counts, checksums, source versions, artifact ids, job ids, error codes, retry count.
4. DPO/compliance co-review is required if the threshold override would include Full PII, legal hold, country transfer, or disputed tenant state. Standard size-only overrides require SRE/storage approval plus a distinct non-SRE approver from the allowed roles `security_owner` or `dpo_compliance`. Evidence where all approvers are SRE/storage, where the non-SRE approval is absent, or where the same actor supplies both approvals is rejected with `invalid_override_approval`.
5. One temporary override may raise the row threshold to at most 1,500,000 rows or bundle threshold to at most 3 GiB for a single export and expires in 24 hours.
6. If retry after override fails, the export moves to `failed_terminal` with safe reason code. A new export request must restart two-person approval.

# Support/admin/SRE workflows

Support access is case-scoped and safe-metadata-only.

Required case-scoped authorization fields:

- `case_id`
- `support_actor_id`
- `tenant_public_id`
- `export_id`
- `reason_code`
- `capability=tenant_export.support_read_safe_metadata`
- `case_state in [open, escalated]`
- `access_expires_at <= now + 4 hours`

Safe metadata fields:

- `export_id`
- `tenant_public_id`
- `tier`
- `lifecycle_state`
- `blocked_reason_code`
- `dataset_schema_version`
- `dataset_count`
- `required_dataset_failure_count`
- `optional_dataset_failure_count`
- `row_count_total`
- `byte_count_total`
- `created_at`
- `approved_at`
- `ready_at`
- `expires_at`
- `purged_at`
- `manifest_sha256`
- `bundle_sha256`
- `artifact_id`
- `delete_proof_id`
- `case_id`
- `last_error_code`
- `last_job_id`

Support cannot view:

- Export file contents.
- Raw storage keys.
- Object URLs.
- Direct customer identifiers.
- Recipient free text.
- Purpose free text.
- Private support notes from other cases.

Runbooks:

- Support denial runbook: verify case scope, read safe metadata, explain safe reason code, escalate to SRE for storage failures or DPO for legal/privacy questions.
- SRE storage runbook: inspect safe storage metadata, reconcile artifact registry against provider, validate checksums, perform one-time threshold override only with SRE/storage approval plus a distinct `security_owner` or `dpo_compliance` approver, reject all-SRE approval evidence, and attach evidence to case.
- DPO runbook: review Full PII gates, legal disclosure version, recipient key fingerprint, country/transfer decision, retention plan, and approved dataset scope hash.
- Incident runbook: on cross-tenant denial spike, signed URL leakage, storage mismatch, audit/outbox outage, or purge failure, disable relevant flags and follow rollback/degraded mode below.

# Event and audit contract

V2-051 owns event registry and outbox transport. V2-061 owns the required payload schemas below. Event producer is the Tenant Export API or Tenant Export Worker. Consumers are audit ledger, notification service, metrics pipeline, support/admin safe views, and SRE dashboards.

## Common event envelope

```json
{
  "event_id": "evt_...",
  "event_name": "tenant_export.requested.v1",
  "event_version": 1,
  "occurred_at": "2026-06-15T00:00:00Z",
  "producer": "tenant-export-service",
  "tenant_id": "uuid",
  "export_id": "tex_...",
  "actor_id": "act_...",
  "request_id": "req_...",
  "privacy_class": "internal_safe_metadata",
  "payload": {}
}
```

Safe-field allowlist for events and audit:

- `tenant_id` for internal event routing only; product analytics must hash or omit it.
- `tenant_public_id`
- `export_id`
- `tier`
- `lifecycle_state_from`
- `lifecycle_state_to`
- `dataset_schema_version`
- `dataset_scope_hash`
- `dataset_key`
- `redaction_profile`
- `row_count`
- `byte_count`
- `manifest_sha256`
- `bundle_sha256`
- `artifact_id`
- `grant_id`
- `grant_state`
- `reason_code`
- `error_code`
- `retry_count`
- `case_id`
- `review_required_reason`
- `expires_at`
- `purged_at`

Unsafe fields banned from events/audit/logs/analytics:

- Raw export row values.
- Customer names, full phone numbers, emails, full addresses, IP addresses, or device ids.
- Raw public keys or private keys.
- Raw storage keys or object URLs.
- Purpose free text and recipient free text.
- Support private notes and raw provider payloads.

## Event schemas

| Event | Producer | Consumer | Payload fields | Error behavior | Retention/privacy |
| --- | --- | --- | --- | --- | --- |
| `tenant_export.requested.v1` | API | audit, metrics, tenant UI status | `tier`, `dataset_schema_version`, `dataset_scope_hash`, `purpose_code`, `lifecycle_state_to=approval_pending`, `idempotency_replayed` | If outbox write fails, request fails. | `tenant_export_audit_7y`, internal safe metadata. |
| `tenant_export.approved.v1` | API | audit, metrics, worker timer | `approved_by_actor_id`, `lifecycle_state_from`, `lifecycle_state_to=cooling_off`, `cooling_off_ends_at` | If outbox write fails, approval fails. | Audit 7y. |
| `tenant_export.rejected.v1` | API/DPO | audit, notification, metrics | `reason_code`, `lifecycle_state_to=rejected` | If notification fails, event remains for retry. | Audit 7y. |
| `tenant_export.cancelled.v1` | API/rollback | audit, metrics | `reason_code`, `lifecycle_state_from`, `lifecycle_state_to` | If outbox fails, cancel fails. | Audit 7y. |
| `tenant_export.dpo_decision_recorded.v1` | Admin API | audit, metrics | `decision`, `case_id`, `approved_dataset_scope_hash`, `country_transfer_decision`, `reason_code` | Missing staff proof denies before event. | Audit 7y, DPO safe metadata. |
| `tenant_export.cooling_off_completed.v1` | Scheduler | audit, worker queue, metrics | `lifecycle_state_from=cooling_off`, `lifecycle_state_to=queued` | Fails closed if queue publish fails. | Audit 7y. |
| `tenant_export.build_started.v1` | Worker | audit, metrics, SRE | `job_id`, `source_version`, `lifecycle_state_to=building` | Worker retry if event transaction fails. | Audit 7y. |
| `tenant_export.dataset_completed.v1` | Worker | audit, metrics | `dataset_key`, `dataset_required`, `dataset_state`, `row_count`, `byte_count`, `sha256`, `redaction_profile` | Required failure emits `tenant_export.failed.v1`. | Audit 7y. |
| `tenant_export.bundle_signed.v1` | Worker | audit, metrics | `manifest_sha256`, `bundle_sha256`, `signature_key_id`, `byte_count`, `artifact_id` | Storage mismatch moves `blocked_storage`. | Audit 7y. |
| `tenant_export.ready.v1` | Worker | audit, notification, metrics | `lifecycle_state_to=ready`, `artifact_id`, `expires_at`, `byte_count` | Notification retry does not reveal URL. | Audit 7y. |
| `tenant_export.download_grant_created.v1` | API | audit, metrics | `grant_id`, `bundle_id`, `expires_at`, `grant_state=active` | Grant creation fails if event write fails. | Grant metadata 180d. |
| `tenant_export.download_redirected.v1` | API | audit, metrics | `grant_id`, `bundle_id`, `grant_state=used`, `object_url_ttl_seconds` | Event written before redirect; no URL in event. | Grant metadata 180d, audit 7y. |
| `tenant_export.download_denied.v1` | API | audit, metrics, security | `grant_id`, `reason_code`, `error_code`, `deny_count` | Spike triggers security alert. | Audit 7y. |
| `tenant_export.denied.v1` | API/worker | audit, metrics, support | `reason_code`, `error_code`, `lifecycle_state_from` | Denial must not reveal object existence. | Audit 7y. |
| `tenant_export.expired.v1` | Scheduler | audit, metrics | `artifact_id`, `expires_at`, `lifecycle_state_to=expired` | Retry on CAS conflict. | Audit 7y. |
| `tenant_export.purged.v1` | Worker | audit, metrics, retention ledger | `artifact_id`, `delete_proof_id`, `purged_at`, `retention_class` | If proof missing, purge does not mark purged. | Delete proof 7y. |
| `tenant_export.failed.v1` | API/worker | audit, metrics, support | `error_code`, `reason_code`, `retry_count`, `lifecycle_state_to` | Required for all terminal and retryable failures. | Audit 7y. |
| `tenant_export.storage_reconcile_mismatch.v1` | Reconcile job | audit, SRE, alerting | `artifact_id`, `mismatch_type`, `expected_sha256`, `observed_state`, `case_id` | P1 alert for missing/extra/undeleted object. | Audit 7y. |

## Audit row schema

```json
{
  "audit_id": "aud_...",
  "tenant_id": "uuid",
  "actor_id": "uuid-or-service-principal",
  "actor_type": "tenant_admin",
  "action": "tenant_export.approve",
  "target_type": "tenant_export_request",
  "target_id": "tex_...",
  "request_id": "req_...",
  "step_up_proof_id": "sup_...",
  "capability": "tenant_export.approve",
  "lifecycle_state_from": "approval_pending",
  "lifecycle_state_to": "cooling_off",
  "safe_reason_code": "tenant_owner_confirmed",
  "safe_metadata": {
    "dataset_scope_hash": "sha256:...",
    "tier": "standard"
  },
  "created_at": "2026-06-15T00:00:00Z"
}
```

# Analytics, metrics, dashboards, and alerts

Product analytics are privacy-safe aggregates derived from events. They must not include raw tenant ids, tenant names, customer identifiers, actor ids, object keys, URLs, purpose free text, recipient free text, or export row values. External/business analytics must suppress cohorts with count less than 10.

Analytics events:

| Analytics event | Source event | Fields | Privacy rule |
| --- | --- | --- | --- |
| `tenant_export_request_started` | `tenant_export.requested.v1` | `tier`, `purpose_code`, `tenant_plan_code`, `offboarding_flag_enabled`, `schema_version` | Tenant id omitted; counts only. |
| `tenant_export_request_denied` | `tenant_export.denied.v1` | `tier`, `reason_code`, `tenant_lifecycle_group`, `schema_version` | No actor/customer fields. |
| `tenant_export_ready` | `tenant_export.ready.v1` | `tier`, `dataset_count`, `bundle_size_bucket`, `build_duration_bucket` | Bucketed values only. |
| `tenant_export_download_completed` | `tenant_export.download_redirected.v1` | `tier`, `grant_age_bucket`, `object_url_ttl_bucket` | No URL/grant id in analytics. |
| `tenant_export_purged` | `tenant_export.purged.v1` | `tier`, `purge_age_bucket`, `retention_class` | No artifact id in analytics. |

Metrics:

| Metric | Type/unit | Labels | Cardinality limit | Owner |
| --- | --- | --- | --- | --- |
| `tenant_export_requests_total` | counter, requests | `tier`, `purpose_code`, `result`, `reason_code` | reason codes enum only | Export service |
| `tenant_export_approvals_total` | counter, approvals | `decision`, `tier`, `result` | enum only | Export service |
| `tenant_export_build_duration_seconds` | histogram, seconds | `tier`, `schema_version`, `result` | schema versions active only | Export worker |
| `tenant_export_dataset_rows_total` | counter, rows | `dataset_key`, `tier` | dataset matrix keys only | Export worker |
| `tenant_export_dataset_failures_total` | counter, failures | `dataset_key`, `required`, `error_code` | enum only | Export worker |
| `tenant_export_bundle_bytes` | histogram, bytes | `tier`, `schema_version` | schema versions active only | Export worker |
| `tenant_export_download_grants_total` | counter, grants | `result`, `reason_code` | enum only | Export API |
| `tenant_export_purge_failures_total` | counter, failures | `reason_code`, `retention_class` | enum only | Export worker |
| `tenant_export_storage_reconcile_mismatches_total` | counter, mismatches | `mismatch_type`, `retention_class` | enum only | SRE |
| `tenant_export_cross_tenant_denials_total` | counter, denials | `surface`, `reason_code` | enum only | Security/SRE |

Dashboard panels:

| Panel | Query intent | Threshold | Route owner |
| --- | --- | --- | --- |
| Export request volume | Requests by tier/result over 1h/24h | 3x baseline spike triggers P2 review | Export PM/SRE |
| Build health | p50/p95 build duration and failure rate | p95 > 30 minutes or failure rate > 5% over 30 minutes triggers P2 | SRE |
| Dataset failures | Required/optional failures by dataset | Any required dataset failure spike > 3 in 30 minutes triggers P2 | Export worker owner |
| Download denials | Denials by reason and surface | > 10 denied redirects in 15 minutes or > 3 for one actor/session triggers P1 security | Security/SRE |
| Cross-tenant denials | API/worker/object auth denials | Any confirmed cross-tenant object auth denial triggers P1 | Security/SRE |
| Purge/reconcile | Purge failures, undeleted objects, missing objects | Any undeleted or extra object after TTL + 30 minutes triggers P1 | SRE/storage |
| Legal hold | Artifacts in legal hold by age | Hold expiring in 7 days triggers DPO review | DPO/compliance |

# Security and privacy

- V2-004 tenant context and forced RLS are mandatory for every tenant-scoped operation.
- Workers derive tenant from persisted export request, not from queue payload.
- Object authorization is checked before grant creation and before object URL minting.
- Step-up proofs are target-bound to tenant, export id, action, actor, session, device, nonce, and TTL.
- Download grants are one-time, session-bound, actor-bound, device-bound, tenant-bound, object-bound, and expire within 15 minutes.
- Object URLs have maximum 5 minute TTL and are never sent by notification.
- Artifact paths must not contain tenant names, customer names, phone numbers, emails, addresses, purpose text, recipient text, or legal notes.
- Logs must not contain exported values, raw public keys, purpose free text, recipient free text, object URLs, raw storage keys, direct identifiers, or provider payloads.
- Standard export redacts direct identifiers by profile. Customer direct identifiers are pseudonymized or excluded.
- Full PII requires DPO/legal approval and recipient-key encryption; otherwise it is unavailable.
- DPDP customer/Data Principal access remains V2-053, not V2-061.
- Any provider, registry, audit, retention, or object-auth uncertainty fails closed.

# Failure and degraded modes

| Failure | Behavior | User/support visibility |
| --- | --- | --- |
| Missing second owner/admin | Deny request with `secondary_approver_missing`. | UI explains second active owner/admin is required. |
| Self-approval attempt | Deny with `self_approval_denied`; audit. | No export state change. |
| Full PII disabled/incomplete | Deny with `full_pii_disabled` or `dpo_review_required`; audit safe metadata. | UI says Full PII export is unavailable. |
| Dataset not allowlisted | Deny with `dataset_not_allowed`. | No source query runs. |
| Cross-tenant target | Deny with `cross_tenant_denied`; no existence leak. | Generic not available response. |
| Grant expired/used/revoked/session mismatch | Deny and audit `tenant_export.download_denied.v1`. | User can create a new grant if still eligible and rate limit permits. |
| Artifact expired before download | Deny with `object_expired`. | UI shows expired state and no download action. |
| Storage object missing/checksum mismatch | Move to `blocked_storage` or `failed_retryable`, emit mismatch event. | Support sees safe reason; SRE owns remediation. |
| Purge blocked by legal hold | Move to `legal_hold`, audit `legal_hold_blocks_purge`. | Support sees safe legal hold state only. |
| Worker crash | Resume idempotently from persisted dataset/bundle state. | No duplicate files in manifest. |
| Audit/outbox unavailable | Fail state-changing operation closed. | UI shows retryable dependency error. |
| Step-up provider unavailable | Deny protected action with `dependency_unavailable`. | UI asks user to retry later. |
| Storage provider degraded | Disable grant creation and build finalization; continue expiry/purge if safe. | SRE P1/P2 depending impact. |
| Feature kill switch activated | Block new requests/grants; workers stop new builds; expiry/purge/reconcile continue unless incident owner pauses. | UI shows temporarily unavailable safe copy. |

# Rollout, rollback, and production gates

Rollout sequence:

1. Register flags, capabilities, routes, events, metrics, retention classes, and safe metadata views.
2. Land schema and service code with all V2-061 flags off.
3. Run migrations in dry-run and rollback rehearsal.
4. Run deterministic unit, contract, RLS, worker, storage, audit/event, analytics, support, and failure-injection tests.
5. Enable internal development fixtures for Standard export only.
6. Enable Standard export for internal non-production tenants.
7. Enable Standard export for one pilot tenant only after all production gates pass.
8. Expand by allowlist in cohorts of at most 5 tenants per 7 days when no P1/P2 open incident exists and SLOs pass.
9. Keep Full PII disabled until BD-001 closes and separate Full PII staging evidence passes.

Tenant allowlist criteria:

- Tenant has at least two active owner/admin actors with required capabilities and current device bindings.
- Tenant is not deleted, anonymized, suspended, disputed, security-held, ownerless, or manually recovered.
- Tenant is in supported country/legal region for Standard export disclosure.
- Tenant has accepted current tenant export terms/disclosure version.
- Pilot support and SRE case routing are configured.
- No open P1/P2 incident for export, audit, storage, retention, object auth, or step-up.

Pilot rollback/kill-switch procedure:

1. Set `tenant_export.enabled=false`, `tenant_export.standard.enabled=false`, and `tenant_export.download.enabled=false` for affected tenants.
2. Set `tenant_export.worker.enabled=false` to stop new build claims.
3. Revoke active unused download grants for affected tenants and emit `tenant_export.cancelled.v1` or `tenant_export.download_denied.v1` as applicable.
4. Move `approval_pending`, `cooling_off`, `queued`, and `blocked_storage` requests to `cancelled_by_rollback` with rollback case id.
5. Leave `ready`, `expired`, `legal_hold`, and `purging` artifacts under retention/purge control; do not delete outside V2-052/V2-029 proof flow.
6. Run storage reconcile for affected artifacts.
7. Notify support with safe status copy and escalation owner.
8. Re-enable only after incident review and all failed checks have deterministic tests.

Production gate artifacts:

| Gate | Owner | Evidence artifact | Acceptance criteria |
| --- | --- | --- | --- |
| DPO/compliance Standard disclosure | DPO/compliance owner | Approved disclosure version and review SLA | Disclosure version stored and visible in request metadata. |
| Full PII legal enablement | Legal + DPO | BD-001 decision record | Full PII flag remains off until approved. |
| Storage/KMS/delete proof | SRE/storage + security | BD-002 decision, restore drill, delete-proof fixtures | Create, mint, revoke, delete, proof, and reconcile tests pass. |
| Retention/legal hold | V2-052 owner + DPO | Accepted retention classes | Artifact, audit, grant, proof, and legal hold classes registered. |
| Registry reconciliation | Architecture/API owner | Flag/capability/route/event/metric/retention registry diff | No missing or extra names for V2-061. |
| Support readiness | Support operations owner | Runbook, copy, case-scoped access test | Support cannot view content; safe metadata tests pass. |
| Observability readiness | SRE | Dashboard and alert screenshots/logs | Thresholds route to owners and synthetic alerts fire. |
| Security readiness | Security owner | Threat model and penetration/RLS/object-auth test evidence | Cross-tenant and URL leakage tests pass. |
| Staging evidence | Engineering owner | CI report and manual staging checklist | All required tests pass with no open P1/P2. |

# Testing plan

All tests use frozen time, deterministic tenant fixtures, deterministic HMAC test salts, sorted JSONL output, and golden files. No test may rely on production data, wall-clock timing, random unordered output, or network access outside mocked provider interfaces.

Required fixtures:

- Tenant A: active tenant with two owner/admin actors.
- Tenant B: active tenant used for cross-tenant denial.
- Tenant C: single-owner tenant.
- Tenant D: cancelled within 30 days.
- Tenant E: deleted.
- Tenant F: anonymized.
- Tenant G: disputed.
- Tenant H: suspended.
- Tenant I: manually recovered.
- Tenant J: oversized dataset.

Deterministic tests:

- T-001 Golden-file export fixtures for every Standard dataset in `tenant_export_standard.v1.0.0`.
- T-002 Redaction profile tests for `R0_NONE_COMMERCIAL`, `R1_CONTACT_MASKED`, `R2_CUSTOMER_PSEUDONYMIZED`, `R3_FINANCIAL_MASKED`, `R4_FREE_TEXT_MINIMIZED`, and `R5_TAX_COUNTERPARTY_REDACTED`.
- T-003 API contract tests for every route request body, response body, status code, error code, idempotency replay, pagination, and redirect behavior.
- T-004 RLS tests proving tenant A cannot request, approve, list, build, grant, download, purge, support-read, or reconcile tenant B exports.
- T-005 Step-up tests for missing proof, expired proof, replay, wrong action, wrong target, wrong tenant, wrong session, wrong device, and wrong nonce.
- T-006 Two-person approval tests for self-approval denial, same device denial, inactive actor denial, removed actor denial, and distinct actor success.
- T-007 Full PII fail-closed tests with flag off, BD-001 open, missing DPO decision, missing lawful basis, missing disclosure, missing recipient key, missing country decision, and missing retention plan.
- T-008 Worker idempotency tests for crash during dataset extraction, bundle finalization, ready notification, expiry, purge, and reconcile.
- T-009 Download tests for no bearer URL exposure, active grant success, expired grant denial, session mismatch denial, object authorization denial, one-time use, URL TTL, and no URL in JSON/log/audit/event.
- T-010 Storage interface tests for accepted create, mint, legal hold, delete proof, missing object, checksum mismatch, oversized export threshold, purge success, purge failure, and deletion proof.
- T-011 Event/schema tests for every event name and safe-field payload; banned-field tests for URLs, raw keys, direct identifiers, purpose free text, and recipient free text.
- T-012 Audit tests verifying state change and audit/outbox commit atomically or roll back together.
- T-013 Offboarding tenant-state matrix tests covering active, cancellation pending, cancelled within/after 30 days, eligible/ineligible terminated, suspended, deleted, anonymized, ownerless, disputed, security-held, and manually recovered tenants.
- T-014 Manual review and `blocked_storage` recovery tests for row threshold, byte threshold, build duration threshold, one-time override, SRE/storage plus distinct non-SRE `security_owner` or `dpo_compliance` approval success, all-SRE approval rejection, missing non-SRE approval rejection, same-actor approval rejection, retry success, retry failure, and terminal failure.
- T-015 Support safe metadata authorization tests for case scope, expired case access, missing capability, safe field list, banned content fields, and escalation path.
- T-016 Observability tests for metrics labels/cardinality, dashboard panels, alert thresholds, and routing owners.
- T-017 Rollback tests for pilot kill switch, grant revocation, worker stop, cancellation states, artifact retention, and reconcile.
- T-018 Analytics tests verifying aggregate-only fields, low-count suppression, and banned identifiers.
- T-019 UI tests for hidden flags, single-owner denial, approval flow, cooling-off cancellation, ready download, expired state, disabled Full PII, offboarding denial reasons, and DPO review safe metadata.

# Acceptance criteria

- AC-001: Standard export can be requested only by authenticated tenant owner/admin with fresh step-up and `tenant_export.request`.
- AC-002: Request creation uses exact API schema, idempotency behavior, error codes, and replay semantics in this spec.
- AC-003: Export cannot proceed without distinct active secondary owner/admin approval with separate actor, session, device binding, and step-up proof.
- AC-004: Single-owner tenant request is denied by default.
- AC-005: Standard datasets match `tenant_export_standard.v1.0.0` dataset matrix, file names, schemas, redaction profiles, sort order, and golden fixtures.
- AC-006: Required dataset failure fails the export; optional dataset failure is recorded in the manifest and event payload.
- AC-007: Full PII requests fail closed while Full PII flag/gates/BD-001 are not approved.
- AC-008: No notification, API response, event, analytics row, log, or audit row exposes bearer URL, object URL, raw object key, direct identifier, raw provider payload, purpose free text, or recipient free text.
- AC-009: Download requires active session, fresh step-up, one-time grant, object authorization, matching actor/session/device, and unexpired artifact.
- AC-010: Cross-tenant access is denied at API, worker, support/admin, grant, redirect, storage, purge, and reconcile layers without object existence leaks.
- AC-011: Artifacts expire after 72 hours and purge produces V2-052-compatible deletion proof.
- AC-012: Legal hold behavior follows V2-052 and blocks purge without allowing ordinary download.
- AC-013: Events and audit rows use the schemas and safe-field allowlist in this spec.
- AC-014: Metrics, analytics, dashboards, alert thresholds, cardinality limits, and owners match this spec.
- AC-015: Offboarding eligibility follows the precedence table for cancelled, terminated, suspended, deleted, anonymized, ownerless, disputed, security-held, and manually recovered tenants.
- AC-016: Rate limits, abuse controls, collusion checks, account-compromise checks, and manual review thresholds are enforced, including rejection of threshold override evidence without SRE/storage approval plus a distinct non-SRE `security_owner` or `dpo_compliance` approval.
- AC-017: Support/admin/SRE views require case-scoped authorization and expose only safe metadata.
- AC-018: Pilot rollback can disable new requests/grants/builds without deleting artifacts outside retention/delete-proof flow.
- AC-019: Registry reconciliation proves flags, capabilities, routes, events, metrics, and retention classes match this spec.
- AC-020: V2-053 customer/Data Principal export remains separate and unaffected.

# Definition of done

- Schema, APIs, workers, flags, permissions, state machine, support views, admin/DPO views, and UI surfaces are implemented behind disabled flags.
- V2-004, V2-026, V2-029, V2-051, and V2-052 integration points are covered by deterministic tests or explicit blocked decisions.
- Standard export golden fixtures pass for every dataset and redaction profile.
- Full PII fail-closed tests pass.
- No bearer URL/static link/object key exposure is verified across API, notification, log, event, audit, analytics, and support surfaces.
- RLS and object authorization negative tests pass across API, worker, grant, redirect, support/admin, purge, and reconcile paths.
- Purge, deletion proof, legal hold, and reconcile tests pass against the accepted storage interface.
- Event schemas, audit schemas, metrics, dashboards, and analytics fields are registered and verified.
- Support copy, escalation playbooks, incident runbooks, and case-scoped safe metadata access are approved.
- Production enablement checklist and blocked decisions are complete before tenant-facing rollout.

# BLOCKED DECISIONS

## BD-001: Full PII legal/DPO enablement

- Owner: Legal owner and DPO/compliance owner.
- Required decision: approve or reject Full PII export lawful basis, disclosure wording, recipient identity requirements, recipient public-key verification process, retention plan validation, country/transfer rules, DPO SLA, and customer/tenant-facing copy.
- Engineering gate: `tenant_export.full_pii.enabled` must remain off; Full PII build, download, and production rollout must not be implemented beyond fail-closed validation/audit scaffolding until this decision is approved and reflected in fixtures and tests.

## BD-002: Production storage provider, KMS, object-lock, restore, and delete-proof implementation

- Owner: SRE/storage owner with security owner and V2-029/V2-052 owners.
- Required decision: select the production provider-backed implementation that satisfies `ArtifactCreateV1`, `ArtifactMintUrlV1`, `ArtifactDeleteV1`, and `ArtifactLegalHoldV1`; approve KMS key ownership, object-lock/legal-hold behavior, restore drill, purge proof, reconcile process, and provider failure semantics.
- Engineering gate: no Standard or Full PII tenant-facing rollout until provider-backed tests pass for create, mint, revoke, delete, proof, legal hold, restore drill, and reconcile.

## BD-003: Shared registry and global go/no-go reconciliation

- Owner: Architecture/API owner with V2-048, V2-051, V2-052, support, security, and privacy owners.
- Required decision: confirm final registry entries for all V2-061 flags, capabilities, routes, events, metrics, dashboards, retention classes, alert routes, and support safe metadata views.
- Engineering gate: implementation may remain behind disabled flags, but no pilot or production enablement until registry reconciliation passes and the broader V2 no-go is lifted.
