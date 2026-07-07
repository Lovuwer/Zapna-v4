spec_id: V2-032
title: V2-032: BYO-ERP Integration Foundation - Phase 1 Assisted Import
contract_status: Minimum-ready candidate after repair; not production-ready
implementation_start_status: Gated by shared V2 readiness no-go and cross-spec contract checks
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-032.repair.json
generated_at: 2026-06-13
repaired_at: 2026-06-15

# V2-032: BYO-ERP Integration Foundation - Phase 1 Assisted Import

## Metadata And Readiness

| Field | Value |
|---|---|
| spec_id | V2-032 |
| source_spec | `specs_v2/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md` |
| repaired_at | 2026-06-15 |
| status_after_repair | Minimum-ready candidate; not production-ready |
| implementation_start_status | Gated by the shared V2 readiness no-go, required foundations, and cross-spec contract tests |
| production_enablement_gated | true |
| phase1_mapping | Phase 1 core BYO-ERP foundation |
| default_phase1_transport | `manual_upload` through V2-029 |
| future_transport_classes | V2-034 merchant-local agent and direct ERP HTTP/API integration, whether vendor-hosted or merchant-hosted, including Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe, are future-scope only after separate accepted specs and gates |
| connector_marketplace_scope | Future Zapna-owned connector marketplace/catalog spec only; V2-032 records registry fields but does not implement Odoo Apps, Frappe Marketplace, TallyShop, vendor app-store install paths, listing, install, billing, or third-party publication |
| forbidden_transport | Direct public ERP access, public Tally URLs, inbound tunnels, NAT/port forwarding, raw ERP credentials, `file_drop` production use |
| online_commerce_source_of_truth | Zapna canonical backend after approved import |
| writeback_scope | Forbidden in Phase 1 |
| readiness_note | This repair addresses V2-032 text-level blockers, but does not override global no-go, dependency readiness, or production launch gates. |

## Accountable Owners And Approval Gates

Owner names must be resolved to real people in the release tracker before production enablement. The spec uses stable accountable roles so implementation, support, and audit records have deterministic ownership.

| Accountability | Required Owner Role | Approval Artifact |
|---|---|---|
| Product scope and merchant-facing behavior | Merchant Platform Product Owner | `byo_erp.product_scope_approved` gate evidence |
| Engineering design and API contracts | Integrations Engineering Lead | Contract test approval and schema registry approval |
| Source-of-truth and data model | Catalog/Inventory Platform Engineering Lead | Migration and resolver review |
| Security and privacy | Security and Privacy Review Owner | Security/privacy gate evidence |
| AI mapping controls | AI Platform Owner plus Security Review Owner | AI eval and prompt-safety approval |
| Support readiness | Merchant Support Operations Lead | Support playbook and escalation approval; Tenant Success and SRE approval required when tenant communications or operational readiness are affected |
| Rollout and incident response | Release Manager plus Platform SRE Incident Commander | Rollout plan, rollback drill, and alert route approval |

## Summary

V2-032 defines the Phase 1 BYO-ERP foundation and the long-lived source adapter registry for merchants that already use an ERP/POS in-store. The first build is an assisted import path using manual exports. The durable abstraction is registry-first: every ERP/POS source, including Tally, Marg, InfoShoppe, ERPNext, Odoo, POS systems, future local agents, and future direct ERP HTTP/API integrations, must be represented as an approved read-only source adapter before V2-035, V2-036, or V2-037 can consume it. V2-032 is not live ERP checkout, not ERP writeback, not an external online system of record, and not approval for direct ERP integration.

The tenant exports catalog/listing/price evidence, and inventory evidence only when the selected source profile supports it, from an ERP/POS, uploads it through V2-029, receives an AI-assisted mapping proposal under V2-035 when that downstream lane is enabled, passes deterministic validation under V2-025, receives human approval through V2-025/V2-037 when that downstream lane is enabled, and only then applies approved data to V2-024 Zapna canonical records. After approval, Zapna is the online commerce source of truth. Existing ERP/POS systems may continue in-store, but later ERP/POS facts can affect online commerce only through the approved import/review path.

Read-only reconciliation under V2-036 consumes approved source snapshots from the registry. In Phase 1 those snapshots come from manual upload/export. Future local-agent snapshots and direct ERP HTTP/API snapshots, whether vendor-hosted or merchant-hosted, including Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe, are separate future scopes that must pass registry, security, V2-033 certification, support, privacy, and owner gates before use. Reconciliation must never mutate canonical records, change ERP state, or bypass human review.

## Terminology Guardrail

The legacy filename contains `external-system-of-record-mode`; implementers must not use that phrase for behavior, API names, flags, or user-facing text. In V2-032:

- `byo_import` is the only non-native requested mode.
- ERP/POS export data is pre-approval evidence, not online source of truth.
- `external_checkout`, `external_system_of_record`, `file_drop`, `writeback`, and `voucher_push` are forbidden Phase 1 behavior names except in migration or rejection logic.
- Compatibility code may read legacy labels only to migrate them into `native` or `byo_import`; it must not create a live external checkout path.

## Goals

- Promote BYO-ERP from deferred growth to a Phase 1 core foundation while keeping rollout gated.
- Define tenant BYO-ERP profile, registry-first source adapter model, gate evidence, resolver, handoff contracts, support diagnostics, and fail-closed flags.
- Make file upload/manual export the only required first-build transport.
- Keep future ERP/POS additions additive by requiring all sources to produce the same read-only snapshot contract before mapping, import, or reconciliation.
- Integrate by contract with V2-029 upload safety, V2-025 import/validation/moderation, V2-035 AI-assisted mapping, V2-024 canonical catalog/listing/inventory, V2-036 read-only reconciliation, and V2-037 human review.
- Preserve native tenant behavior by default.
- Make Zapna canonical backend authoritative for online commerce after approved import.
- Require capability checks, step-up for sensitive writes, idempotency, expected versions, RLS, audit, metrics, alerts, rollback, support visibility, and test coverage.

## Non-Goals

- No direct public ERP access.
- No public Tally URL, inbound tunnel, NAT/port-forward requirement, raw credential capture, or tenant-supplied ERP endpoint.
- No live external ERP lookup during checkout, cart validation, reservation, payment, refund, invoice, fulfillment, or support mutation.
- No ERP writeback, sales voucher push, ledger mutation, stock mutation, tax document push, or TDL deployment.
- No `file_drop` production transport in Phase 1.
- No merchant-local agent requirement for the first build.
- No direct ERP HTTP/API integration in Phase 1, whether vendor-hosted or merchant-hosted, including Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe. ERPNext, Odoo, Shopify POS, vendor-hosted ERP APIs, merchant-hosted ERP APIs, and similar integrations are future numbered-scope decisions.
- No Zapna-owned connector marketplace/catalog in Phase 1. Odoo Apps, Frappe Marketplace, TallyShop, vendor app-store install paths, marketplace discovery, third-party connector publication, revenue share, public listing, app review, and self-serve connector installation are future numbered-scope decisions outside V2-032.
- No custom ERP adapter implementation in V2-032.
- No AI call in checkout, catalog read, order creation, sync apply, reconciliation mutation, or per-product hot paths.
- No replacement for V2-024 canonical catalog, V2-025 import workflow, V2-035 mapping pipeline, V2-036 reconciliation engine, or V2-037 human review.
- No production enablement without tenant signoff, support readiness, security/privacy evidence, dashboards, alerts, and rollback drill evidence.

## Phase 1 Operating Model

1. Tenant or assisted operator chooses BYO-ERP import during onboarding or admin-assisted setup.
2. Merchant confirms the BYO-ERP consent scope, data categories, retention, and revocation terms.
3. Tenant exports catalog/listing/price data from the existing ERP/POS using a registry-approved Phase 1 manual source option. Inventory data is optional and present only when the source profile declares `inventory_supported=true`; otherwise the source must declare `stock_unavailable_reason`, such as `tally_agent_required`, and proceed as catalog/price-only.
4. Export is uploaded through V2-029 with malware scan, content sniffing, object ownership, retention, and audit.
5. V2-035 creates a scrubbed mapping proposal. AI may assist only inside the mapping run and never becomes source of truth.
6. Deterministic validators check required fields, money precision, MRP, UOM, HSN/GST hints, barcode/PLU shape, duplicate keys, tenant/outlet ownership, abnormal price/stock deltas, formulas/macros, and unsupported fields.
7. Human reviewer approves, edits, rejects, or quarantines rows through the V2-025/V2-037 review path.
8. Approved rows are applied to V2-024 canonical Zapna records.
9. Zapna canonical backend becomes the online commerce source of truth for those approved records.
10. Existing ERP/POS may continue in-store.
11. V2-036 read-only reconciliation compares later approved source snapshots against Zapna canonical state and opens review tasks for drift. In Phase 1, snapshots are manual uploads. Future local-agent or direct ERP HTTP/API snapshots remain disabled until separately approved by their own accepted specs and gates.

## Source-Of-Truth Boundaries

| Domain | Phase 1 Source Before Approval | Phase 1 Online Commerce Source After Approval | Mutability Rule |
|---|---|---|---|
| Product/listing identity | Merchant ERP/POS export evidence | Zapna `master_product` and `store_listing` | Human approval required before activation. |
| Price and MRP | Merchant export evidence plus validation | Zapna canonical listing/price snapshot | V2-039 and V2-024 rules apply. |
| Stock availability | Merchant export evidence plus validation | Zapna inventory balance for online commerce | V2-003 reservation uses Zapna state, not live ERP. |
| HSN/GST hints | Merchant export evidence plus validation | Zapna canonical/tax snapshots | V2-040/V2-056 own invoice and rate behavior. |
| Orders | Zapna | Zapna | ERP cannot overwrite order state. |
| Payments/refunds | Zapna/PhonePe PG ledgers | Zapna/PhonePe PG ledgers | ERP data may reconcile only. |
| Fulfillment/support | Zapna | Zapna | ERP may not mutate fulfillment state. |
| In-store ERP/POS operations | Merchant ERP/POS | Merchant ERP/POS | May continue independently; reconciliation detects drift. |
| Mapping proposal | V2-035 scrubbed proposal | Human-approved mapping profile | AI proposal is advisory until approved. |
| Audit, flags, permissions | Zapna | Zapna | Never controlled by ERP data. |

## Modes And Effective States

### Requested Modes

| Requested Mode | Meaning |
|---|---|
| `native` | Tenant uses the normal Zapna-native catalog/onboarding path. |
| `byo_import` | Tenant is using assisted ERP/POS import into Zapna canonical backend. |

### Effective States

| Effective State | Behavior |
|---|---|
| `native` | Existing native flows proceed. |
| `byo_import_paused` | Emergency pause stops new BYO writes, handoffs, imports, and reconciliation jobs; approved canonical records remain readable. |
| `byo_import_blocked_global` | Global BYO-ERP flag is false, unavailable, expired, or missing. |
| `byo_import_blocked_tenant` | Tenant flag, tenant status, tenant approval, required consent, or tenant eligibility is missing or revoked. |
| `byo_import_pending_source` | Waiting for V2-029 upload/manual export source evidence. |
| `byo_import_mapping_pending` | Waiting for approved V2-035 mapping profile or mapping proposal review. |
| `byo_import_validation_failed` | Deterministic validation failed, abuse threshold tripped, or suspicious AI output was rejected; no canonical activation. |
| `byo_import_review_pending` | Rows require human review, rejection, edit, quarantine, or approval. |
| `byo_import_apply_blocked` | Review approved but canonical apply is missing, failed, stale, or not acknowledged by V2-024/V2-025. |
| `byo_import_canonical_active` | Approved rows are active in Zapna canonical backend for online commerce, subject to normal commerce gates. |
| `byo_import_reconciliation_only` | Canonical import is active and V2-036 read-only reconciliation is enabled and healthy. |
| `byo_import_reconciliation_attention` | Canonical import remains active, but reconciliation is stale, failed, or has unresolved drift review tasks. |

### Resolver Inputs

The resolver reads only Zapna-owned state. It must not call ERP/POS systems.

| Input | Source | Required Shape |
|---|---|---|
| `tenant_id` | Request context | UUID; RLS tenant key. |
| `requested_mode` | `tenant_byo_erp_profile` | `native` or `byo_import`; invalid writes are rejected. |
| `emergency_pause_active` | V2-048 flag | Boolean plus `pause_reason` and `incident_id` when true. |
| `tenant_status` | Tenant registry | `active`, `suspended`, `deleted`, or `onboarding_hold`. |
| `global_enabled` | V2-048 flag | Boolean; unavailable or missing evaluates false. |
| `tenant_enabled` | V2-048 tenant flag | Boolean; unavailable or missing evaluates false. |
| `tenant_signoff_status` | `byo_erp_gate_evidence` | `approved` and unexpired for production; staging may use `pending`. |
| `consent_status` | `tenant_byo_erp_profile` | `accepted`, `revoked`, or `missing`. |
| `source_ready` | V2-029 handoff | `true` only after safe upload scan, ownership, retention, and audit evidence. |
| `mapping_status` | V2-035 handoff | `approved`, `pending`, `rejected`, or `suspicious`. |
| `validation_status` | V2-025 handoff | `passed`, `failed`, `quarantined`, or `not_run`. |
| `review_status` | V2-025/V2-037 handoff | `approved`, `pending`, `rejected`, or `quarantined`. |
| `canonical_apply_status` | V2-024/V2-025 handoff | `acknowledged`, `missing`, `failed`, or `stale`. |
| `reconciliation_status` | V2-036 handoff | `disabled`, `healthy`, `stale`, `failed`, or `drift_open`. |

### Deterministic Resolver Precedence

The resolver returns the first matching row. Rows are evaluated in this exact order.

| Order | Condition | Effective State | Error/Reason Code |
|---:|---|---|---|
| 0 | Persisted `requested_mode` is missing or invalid | Reject write; existing state unchanged | `byo_erp_invalid_requested_mode` |
| 1 | `requested_mode = native` | `native` | `byo_erp_native_mode` |
| 2 | `emergency_pause_active = true` | `byo_import_paused` | `byo_erp_paused` |
| 3 | `tenant_status != active` | `byo_import_blocked_tenant` | `byo_erp_tenant_not_active` |
| 4 | `global_enabled != true` | `byo_import_blocked_global` | `byo_erp_disabled` |
| 5 | `tenant_enabled != true` | `byo_import_blocked_tenant` | `byo_erp_tenant_flag_disabled` |
| 6 | `tenant_signoff_status` is revoked, expired, or missing where the environment requires it | `byo_import_blocked_tenant` | `byo_erp_tenant_signoff_missing` |
| 7 | `consent_status != accepted` | `byo_import_blocked_tenant` | `byo_erp_consent_missing` |
| 8 | Source registry entry is disabled, not enabled for the current rollout phase, lacks required certification/gates, allows public endpoint, allows writeback, or references future transport scope without an accepted spec | `byo_import_blocked_tenant` | `byo_erp_source_registry_invalid` |
| 9 | `source_ready != true` | `byo_import_pending_source` | `byo_erp_source_missing` |
| 10 | `mapping_status in (pending, rejected)` or no approved mapping profile exists | `byo_import_mapping_pending` | `byo_erp_mapping_not_approved` |
| 11 | `mapping_status = suspicious` | `byo_import_validation_failed` | `byo_erp_mapping_suspicious` |
| 12 | `validation_status in (failed, quarantined)` | `byo_import_validation_failed` | `byo_erp_validation_not_passed` |
| 13 | `validation_status != passed` | `byo_import_mapping_pending` | `byo_erp_validation_not_run` |
| 14 | `review_status in (pending, rejected, quarantined)` | `byo_import_review_pending` | `byo_erp_review_not_approved` |
| 15 | `canonical_apply_status in (missing, failed, stale)` | `byo_import_apply_blocked` | `byo_erp_canonical_apply_missing` |
| 16 | `reconciliation_status = healthy` | `byo_import_reconciliation_only` | `byo_erp_reconciliation_healthy` |
| 17 | `reconciliation_status in (stale, failed, drift_open)` | `byo_import_reconciliation_attention` | `byo_erp_reconciliation_attention` |
| 18 | `canonical_apply_status = acknowledged` and reconciliation is `disabled` | `byo_import_canonical_active` | `byo_erp_canonical_active` |

### State Transition Model

- `native` can move to `byo_import_pending_source` only through a profile write with capability, step-up, reason, expected version, idempotency key, consent acceptance, tenant flag, and audit.
- No state may skip `pending_source`, `mapping_pending`, validation, `review_pending`, and `apply_blocked` before becoming `canonical_active`.
- `byo_import_paused`, `byo_import_blocked_global`, and `byo_import_blocked_tenant` are computed overlays; when the blocking input clears, the resolver recomputes from underlying facts rather than restoring a cached previous state.
- Revoking consent, tenant signoff, security gate, support gate, source registry approval, or mapping approval stops new imports and reconciliation jobs. Existing approved Zapna canonical records remain readable until the canonical owners decide whether a separate removal or re-import workflow is required.
- Reconciliation attention never demotes canonical source-of-truth status by itself. It opens review tasks and alerts while Zapna remains authoritative.
- Concurrent input changes are resolved by the same ordered table. The resolver response includes `input_hash`, `profile_version`, and `resolved_at` so tests and support can reproduce the decision.

## Dependencies And Cross-Spec Acceptance

### Required Platform Foundations

| Spec | Needed For | V2-032 Acceptance Check |
|---|---|---|
| V2-001 | Release, migration, environment, secrets, smoke, and rollback baseline | Migration and rollback drill evidence can be attached as gate evidence. |
| V2-004 | API, RLS, tenant context, idempotency, worker tenancy | All routes enforce tenant context and idempotency contract tests. |
| V2-026 | Capabilities, step-up, two-person approval primitives | Sensitive writes require single-use target-bound step-up and capability checks. |
| V2-048 | Feature flags and kill switches | Missing flag evaluates off; emergency pause overrides BYO states. |
| V2-050 | Versioned API namespace and generated-client compatibility | All public/admin routes are under `/v1` with schema versions. |
| V2-051 | Event schema registry and outbox governance | Events named here are registered as `.v1` schemas before rollout. |
| V2-052 | Audit retention and safe audit payloads | Audit payloads exclude raw ERP data, credentials, files, PII, and voucher bodies. |

### Phase 1 BYO-ERP Lane

| Spec | Relationship | V2-032 Acceptance Check |
|---|---|---|
| V2-024 | Canonical online commerce records after approved import | `canonical_apply_status=acknowledged` is required before `canonical_active`. |
| V2-025 | Import, validation, moderation, dedup, quarantine, and apply workflow | Validation/review/apply events match V2-032 handoff schemas. |
| V2-029 | Default file upload/manual export transport safety | `source_ready` is false until malware scan, content sniff, retention, ownership, and audit pass. |
| V2-033 | Read-only adapter/interface follow-on | No adapter dependency for first-build manual upload. |
| V2-035 | AI-assisted mapping and deterministic active mapping profile | Approved mapping profile id is required before validation/apply. |
| V2-036 | Read-only sync/reconciliation against approved canonical state | Reconciliation payloads cannot contain write commands or canonical mutation instructions. |
| V2-037 | Assisted onboarding and human review/approval journey | Human decision schema is required before apply. |
| V2-034 | Optional future merchant-local agent only | Any source with `requires_v2_034=true` remains `draft` or `disabled` in Phase 1. |

### Commerce Production Gates

Zapna online checkout after BYO import still uses normal commerce dependencies: V2-003, V2-012, V2-024, V2-025, V2-039, V2-040, V2-056, and relevant fulfillment/refund gates. These are production gates. V2-032 cannot declare a tenant production-ready until their contracts pass, even when BYO import foundation work is complete.

### Release-Cut Build-Start Patch - 2026-06-16

First-release BYO-ERP build-start scope is limited to the V2-032 foundation plus default-off, manual-upload assisted import contracts: V2-029 safe upload evidence, V2-024/V2-025 contract stubs or fixtures for canonical apply shape, V2-033 generic CSV/XLSX parser handoff, and V2-036 read-only reconciliation contracts after canonical state exists. V2-035 mapping proposal and V2-037 onboarding/human review are downstream lanes that consume the foundation contract; they are not hard predecessors for starting V2-032 foundation work. This scope is not production enablement, is not direct ERP integration, and does not make any ERP/POS the online system of record.

V2-032 foundation build start may begin after implementation-ready predecessor artifacts exist for V2-001, V2-004, V2-026, V2-029, V2-048, V2-050, V2-051, and V2-052, plus V2-024/V2-025 contract stubs or fixtures sufficient to test canonical apply request/acknowledgement shapes without enabling canonical apply. V2-035 and V2-037 remain downstream integration gates before their own lane enablement and before production tenant rollout, but missing implemented V2-035/V2-037 artifacts must not block V2-032 foundation build start. V2-033 and V2-036 may build against manual-upload contracts, but V2-034 is not a predecessor gate for this first stable release slice.

Production enablement remains separately gated by tenant signoff, support readiness, security/privacy approval, upload-safety evidence, dashboard/alert evidence, rollback drill evidence, reconciliation smoke evidence, dependency contract evidence, and the normal commerce production gates named above. No production tenant may be enabled from this build-start patch alone.

## Functional Requirements

- FR-032-001: Add a tenant BYO-ERP profile with requested mode `native` or `byo_import`.
- FR-032-002: Existing and newly provisioned tenants default to `native`.
- FR-032-003: BYO-ERP flags default off; flag absence evaluates as off.
- FR-032-004: Effective-state resolution must use the ordered precedence table in this spec.
- FR-032-005: Effective-state resolution fails closed and never silently enables BYO import, checkout, sync, or writeback.
- FR-032-006: File upload/manual export through V2-029 is the only required first-build transport.
- FR-032-007: Any direct public ERP endpoint, public Tally URL, inbound tunnel, NAT/port-forward requirement, raw ERP credential handoff, or public ERP credential prompt is rejected.
- FR-032-008: Merchant-local agent transport is optional and unavailable until V2-034 is separately accepted.
- FR-032-009: `file_drop` transport is not production-enabled in Phase 1; registry entries for it must remain `draft` or `disabled`.
- FR-032-010: V2-032 must not call an ERP, parse ERP files, invoke AI, apply catalog rows, or run sync jobs directly. It defines contracts and gates.
- FR-032-011: V2-032 must expose stable handoff contracts to V2-029, V2-025, V2-035, V2-036, and V2-037.
- FR-032-011A: V2-032 foundation build start must not require implemented V2-035 or V2-037 artifacts. V2-035 mapping proposal and V2-037 onboarding/human review are downstream integration gates. V2-024/V2-025 may satisfy foundation build start with contract stubs or fixtures until canonical apply is enabled.
- FR-032-012: Approved import makes Zapna canonical records the online commerce source of truth.
- FR-032-013: Existing ERP/POS may continue in-store, but later ERP/POS facts can only update online commerce state through the approved import/review path.
- FR-032-014: Read-only reconciliation may create drift reports, review tasks, and safe summaries; it must not auto-overwrite canonical records.
- FR-032-015: Adapter/source registry write capabilities must be false in Phase 1.
- FR-032-016: Voucher/writeback flags must remain disabled and cannot be made tenant-overridable.
- FR-032-017: Config writes require capability, fresh step-up, reason, expected version, idempotency key, RLS, and audit.
- FR-032-018: Production enablement requires tenant signoff, support owner evidence, security/privacy evidence, dashboard evidence, alert evidence, and rollback drill evidence.
- FR-032-019: Admin APIs live under `/v1/admin/byo-erp/*`.
- FR-032-020: Support/operator read APIs expose safe diagnostics only with active support-case binding or approved break-glass access.
- FR-032-021: Metrics, audit events, dashboards, and alert routes listed in this spec must exist before production tenant enablement.
- FR-032-022: Abuse controls must enforce quotas, anomaly thresholds, rejection events, and escalation for malicious or excessive imports.
- FR-032-023: Merchant consent, data classification, retention, deletion, revocation, and AI processor controls are required before accepting ERP/POS exports.
- FR-032-024: Any future BYO ERP/POS adapter registry entry must record `source_kind`, `transport_class`, `fork_source_url` or `vendor_doc_url`, license, supported operation classes, `read_only=true`, `writeback_forbidden=true`, auth model, fixture set, security review state, owner approval evidence, support readiness, and rollout scope before it can leave `draft`.
- FR-032-025: No Tally, ERPNext, Odoo, POS, or forked/open-source adapter may enable voucher, order, stock, ledger, tax-document, or ERP writeback in MVP. A later signed approval and separate writeback contract are required before any side-effecting operation exists.
- FR-032-026: Direct ERP HTTP/API integrations are future-scope whether vendor-hosted or merchant-hosted, including Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe. Registry rows may describe them as candidates, but V2-032 cannot production-enable API credential capture, API polling, API webhooks, direct OAuth/API-key onboarding, merchant-hosted pull jobs, or vendor-hosted pull jobs.
- FR-032-027: Zapna-owned connector marketplace/catalog behavior is future-scope. Registry rows may include internal certification metadata, but V2-032 cannot expose a Zapna connector catalog, Odoo Apps/Frappe Marketplace/TallyShop/vendor app-store install path, third-party publication flow, connector billing, connector ratings, or self-serve marketplace installs.

## Data Model

### `tenant_byo_erp_profile`

| Field | Requirement |
|---|---|
| `tenant_id` | Primary key and RLS tenant key. |
| `requested_mode` | `native` or `byo_import`; default `native`; CHECK constraint. |
| `effective_state` | One value from Effective States; stored as last resolved value and recomputed from facts. |
| `source_system_label` | Safe merchant-facing label, not raw endpoint or credential. |
| `default_transport` | Must be `manual_upload` in Phase 1. Future values require a separately accepted transport spec. |
| `consent_status` | `missing`, `accepted`, or `revoked`. |
| `consent_version` | Version of merchant consent text accepted. |
| `consent_scope` | JSON object listing approved data categories and purposes. |
| `consent_accepted_by`, `consent_accepted_at` | Required when accepted. |
| `consent_revoked_by`, `consent_revoked_at` | Required when revoked. |
| `support_gate_status` | `not_required_for_dev`, `pending`, `approved`, `revoked`, or `expired`. |
| `security_gate_status` | `pending`, `approved`, `revoked`, or `expired`. |
| `tenant_signoff_status` | `not_requested`, `requested`, `approved`, `revoked`, or `expired`. |
| `active_mapping_profile_id` | Nullable; references V2-035 approved profile. |
| `active_import_batch_id` | Nullable; references V2-025 approved apply batch. |
| `last_reconciliation_report_id` | Nullable; references V2-036 report. |
| `last_mode_resolution_input_hash` | Hash of resolver inputs used for the stored `effective_state`. |
| `last_mode_resolution_reason` | Safe reason code from the resolver table. |
| `version` | Monotonic integer for expected-version writes. |
| `created_at`, `updated_at` | Required timestamps. |

Constraints:

- No column may store raw ERP credentials, raw endpoint secrets, raw files, voucher payloads, customer PII, supplier PII, or employee data.
- `requested_mode=native` must not require BYO gate evidence.
- `default_transport` must equal `manual_upload` unless a future accepted spec changes this.
- Consent revocation sets `consent_status=revoked`, blocks new BYO imports/reconciliation, and emits `byo_erp.consent_revoked.v1`.

### `byo_erp_source_registry`

| Field | Requirement |
|---|---|
| `source_registry_entry_id` | Immutable primary key assigned by Zapna. It never changes across display-label, ownership, or natural-key migrations. |
| `source_key` | Stable unique natural key such as `manual_export_csv` or `manual_export_xlsx`; unique and immutable after approval except through a migration that preserves `source_registry_entry_id`. |
| `owner_spec` | V2 owner for the source contract. |
| `source_kind` | `manual_export`, `file_export_adapter`, `local_agent_adapter_candidate`, `direct_erp_http_api_adapter_candidate`, `open_source_fork_candidate`, or `other_pos_adapter_candidate`. Phase 1 seeded entries use `manual_export`. Candidate kinds are not production approval. |
| `fork_source_url` | Nullable URL for an open-source fork/adaptation candidate. Required when `source_kind=open_source_fork_candidate`; otherwise null unless a reviewed fork is approved. |
| `vendor_doc_url` | Nullable official vendor documentation URL used to justify behavior. Required for any vendor API/local interface adapter proposal. |
| `license` | SPDX id or `unknown`; `unknown` keeps the adapter in `draft` or `disabled`. |
| `supported_operation_classes` | Closed set such as `catalog_read`, `price_read`, `inventory_read`, and `reconciliation_read`. Write operation classes are forbidden in MVP. |
| `read_only` | Must be true for all Phase 1 and deferred BYO ERP adapters until a later signed writeback approval exists. |
| `writeback_forbidden` | Must be true; CHECK constraint for MVP registry entries. |
| `auth_model` | `none_manual_upload`, `local_agent_no_cloud_secret`, `local_tally_http_no_cloud_secret`, `api_key_candidate`, `oauth2_candidate`, `basic_auth_candidate`, or `unknown`. `unknown` cannot be production-enabled. Candidate API credential models cannot be enabled by V2-032. |
| `certification_required` | Boolean. False only for simple Phase 1 manual template sources (`manual_export_csv`, `manual_export_xlsx`) that require V2-032 approval plus V2-029 finalized-upload evidence. True for source-specific file export templates, local-agent candidates, direct ERP HTTP/API candidates, marketplace candidates, and any parser-backed adapter. |
| `certification_policy_ref` | Safe reference to the applicable certification policy. V2-032 stores the policy reference only; V2-033 owns fixture bundles, parser versions, conformance evidence, and replay artifacts. |
| `current_certification_id` | Nullable safe reference to the current V2-033 certification record. Required only when `certification_required=true` and the source is proposed beyond draft/staging gates. |
| `security_review_state` | `not_started`, `in_review`, `approved`, `rejected`, or `expired`. Anything except `approved` blocks production enablement. |
| `owner_approval_evidence` | Gate evidence id for accountable owner and approver approval. Missing evidence blocks production enablement. |
| `transport_class` | Canonical enum: `manual_upload`, `file_drop`, `local_agent`, or `direct_erp_http_api`. Phase 1 may use only `manual_upload`; `file_drop`, `local_agent`, and `direct_erp_http_api` are future-only and cannot be production-enabled here. Marketplace/catalog listing is a distribution channel, not a transport class. |
| `distribution_channel` | `internal_certified` for Phase 1. `public_marketplace`, `partner_private_listing`, and `third_party_connector` are future-scope values and cannot be production-enabled here. |
| `read_allowed` | Boolean; true only for safe import evidence reads. |
| `write_allowed` | Always false in Phase 1; CHECK constraint. |
| `public_endpoint_allowed` | Always false; CHECK constraint. |
| `requires_v2_034` | True only for future local-agent transport; such entries must be `draft` or `disabled` in V2-032 Phase 1. |
| `requires_future_direct_api_spec` | True for direct ERP HTTP/API candidates, whether vendor-hosted or merchant-hosted, including Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe; such entries must be `draft` or `disabled` until a separate accepted spec resolves API credential, webhook, polling, revocation, support, privacy, and rollback rules. |
| `requires_future_marketplace_spec` | True for public/partner marketplace candidates; such entries must be `draft` or `disabled` until a separate accepted marketplace spec exists. |
| `status` | `draft`, `staging`, `production_gated`, or `disabled`. |
| `contract_version` | Semver or registry-approved version. |
| `allowed_file_types` | CSV and XLSX only for seeded Phase 1 entries. |
| `source_stream_profile` | Required enum: `catalog_price_only`, `catalog_price_inventory`, or `inventory_deferred_local_agent`. Tally manual-upload source profiles may use `catalog_price_only` or `inventory_deferred_local_agent`; neither requires stock upload for onboarding, dry run, signoff, reconciliation, or AI mapping eval gates. |
| `inventory_supported` | Boolean derived from source profile. False for `catalog_price_only` and `inventory_deferred_local_agent`; true only for `catalog_price_inventory`. |
| `stock_unavailable_reason` | Required when `inventory_supported=false`. Allowed Phase 1 values include `tally_agent_required`, `source_export_does_not_include_stock`, and `merchant_inventory_not_ready`. This value is evidence of deferred inventory, not an error and not checkout availability. |
| `max_rows_per_upload` | Default 100000 rows unless V2-029 enforces a stricter limit. |
| `security_requirements_ref` | Safe reference to evidence, not raw secret. |
| `accepted_transport_spec_ref` | Nullable accepted-spec reference for non-manual transports. Required before `local_agent`, `direct_erp_http_api`, or `file_drop` transport can leave `draft`/`disabled`. |
| `version` | Monotonic integer for expected-version writes. |

Internal downstream payloads that reference a source carry both `source_registry_entry_id` and `source_key`; support-safe, analytics, and handoff projections carry `source_registry_entry_id_hash` plus `source_key`. Consumers must validate that the id or hash resolves to the supplied key before accepting the payload; mismatches fail closed with `byo_erp_source_registry_identity_mismatch`.

Seed entries:

| `source_key` | `transport_class` | `status` | Notes |
|---|---|---|---|
| `manual_export_csv` | `manual_upload` | `production_gated` | Requires V2-029 safe upload evidence. |
| `manual_export_xlsx` | `manual_upload` | `production_gated` | Requires V2-029 safe upload evidence and formula stripping. |
| `tally_file_export` | `manual_upload` | `disabled` | Source-specific Tally export template; certification-required until V2-033 certification, V2-032 registry approval, and V2-029 finalized-upload evidence exist. |
| `marg_file_export` | `manual_upload` | `disabled` | Source-specific Marg export template; certification-required until V2-033 certification, V2-032 registry approval, and V2-029 finalized-upload evidence exist. |
| `infoshoppe_file_export` | `manual_upload` | `disabled` | Source-specific InfoShoppe export template; certification-required until V2-033 certification, V2-032 registry approval, and V2-029 finalized-upload evidence exist. |
| `file_drop` | `file_drop` | `disabled` | Placeholder only; cannot be enabled by V2-032. |

Future adapter defaults from public research, accessed 2026-06-15:

- Tally/TallyPrime: a candidate future local-agent profile is merchant-local Tally/TallyPrime export/read behavior through the vendor-documented XML/HTTP interface or manual exports. Local integrations commonly configure the HTTP/XML listener port, such as 9000, subject to merchant configuration; Zapna must treat that as local merchant-controlled read/export evidence only, never as a public endpoint or writeback approval.
- Open-source Tally connector candidates: public projects such as `Accounting-Companion/TallyConnector`, `dhananjay1405/tally-database-loader`, and Python/package variants may be evaluated as fork/adapt candidates only. They are not production-approved until license, security, code provenance, dependency, tenant-isolation, and write-surface review pass.
- ERPNext/Frappe and Odoo: official API docs provide evidence for possible future direct ERP HTTP/API or merchant-local adapter patterns, including Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe. V2-032 records them only as candidate research. It does not decide whether future live integrations must use a merchant-local agent or direct ERP HTTP/API integration; that decision is future-scope and requires a separate accepted spec.
- Connector marketplace: registry metadata is shaped so a later Zapna-owned connector marketplace/catalog can list certified connectors, but Odoo Apps, Frappe Marketplace, TallyShop, vendor app-store install paths, marketplace listing, third-party connector submission, connector install UX, partner review, connector billing, ratings, and public distribution are outside V2-032.

Future adapter evaluation gates:

- Official docs evidence: vendor docs or source-code docs must identify the supported read/export interface, auth model, and version scope.
- Sample exports: merchant or sanitized vendor fixtures must cover catalog, price, inventory, tax hint, and expected empty/error cases.
- V2-033 certification evidence: V2-033 owns fixture bundles, parser versions, conformance evidence, replay artifacts, DTO stability, digests, cursor behavior, and redaction proof before certification.
- Mapping coverage: V2-035/V2-025 fixtures must show required canonical fields and known gaps.
- Rate/error behavior: retry, timeout, malformed response, auth failure, permission denial, and stale cursor behavior must be captured as safe errors.
- Revocation/upgrade plan: credentials, local interface access, forked dependencies, adapter versions, and tenant approvals must have revocation and upgrade evidence.

These gates clarify deferred defaults only. They do not close blocked decisions requiring real owner approvals, merchant fixtures, production credentials, production smoke evidence, or signed production gate records.

### `byo_erp_gate_evidence`

Records production enablement evidence without blocking implementation/staging.

| Field | Requirement |
|---|---|
| `evidence_id` | Stable id. |
| `tenant_id` | Nullable for global evidence; tenant-scoped when applicable. |
| `gate_type` | `tenant_signoff`, `support`, `security_privacy`, `ai_security`, `rollback_drill`, `dashboard_alert`, `upload_safety`, `reconciliation_smoke`, `dependency_contract`. |
| `status` | `pending`, `approved`, `revoked`, or `expired`. |
| `owner_role` | One of the accountable roles in this spec. |
| `evidence_ref` | Opaque reference. |
| `approved_by`, `approved_at` | Required for approved gates. |
| `expires_at` | Required where evidence stales. |
| `version` | Monotonic integer for expected-version writes. |

### `byo_erp_handoff_status`

| Field | Requirement |
|---|---|
| `handoff_id` | Stable idempotency key from producer. |
| `tenant_id` | RLS tenant key. |
| `producer_spec` | `V2-029`, `V2-025`, `V2-035`, `V2-036`, or `V2-037`. |
| `event_name` | Registered `.v1` event schema name. |
| `schema_version` | Event schema version. |
| `status` | `accepted`, `rejected`, `stale`, or `superseded`. |
| `safe_ref` | Opaque reference to upload, mapping, batch, review, apply, or reconciliation artifact. |
| `safe_hash` | Hash of source artifact or payload for dedupe/debugging. |
| `received_at` | Required timestamp. |

## API Contracts

All state-changing calls require:

- `Authorization` with required capability.
- RLS tenant context.
- `Idempotency-Key` header.
- V2-004 HTTP idempotency ownership: the same key with the same server canonical `request_hash` replays through the shared `idempotency_record (tenant_id, scope, key)` record; the same key with a different canonical `request_hash` returns 409 `idempotency.key_reuse`.
- Body field `expected_version`.
- Body field `reason`.
- Fresh target-bound step-up token for sensitive writes.
- Audit event emitted through V2-052.

### Common Error Payload

All non-2xx responses use this shape:

```json
{
  "error": {
    "code": "byo_erp_version_conflict",
    "message": "Safe operator-facing message.",
    "correlation_id": "01JZ...",
    "retryable": false,
    "required_capability": "byo_erp.tenant_config.write",
    "field_errors": [
      {"field": "expected_version", "reason": "stale"}
    ],
    "safe_details": {
      "tenant_id_hash": "sha256:tenant_ref",
      "current_version": 7
    }
  }
}
```

`safe_details` must never include raw ERP rows, raw files, raw credentials, raw endpoints, customer PII, supplier PII, employee data, voucher bodies, or AI prompts containing raw merchant data.

### Routes

| Route | Method | Producer/Owner | Consumer | Purpose | Success Response |
|---|---|---|---|---|---|
| `/v1/admin/byo-erp/profiles/{tenant_id}` | GET | V2-032 | Admin/support UI | Read tenant profile and effective state. | `TenantByoErpProfileResponse.v1` |
| `/v1/admin/byo-erp/profiles/{tenant_id}` | PUT | V2-032 | Admin UI | Update requested mode, consent status, or readiness fields. | `TenantByoErpProfileResponse.v1` |
| `/v1/admin/byo-erp/profiles/{tenant_id}/rollback` | POST | V2-032 | Release/SRE tooling | Roll profile fields back to a prior version. | `RollbackResponse.v1` |
| `/v1/admin/byo-erp/source-registry` | GET | V2-032 | Admin/integration UI | List allowed source registry entries. | `SourceRegistryListResponse.v1` |
| `/v1/admin/byo-erp/source-registry/{source_registry_entry_id}` | PUT | V2-032 | Integration admin UI | Create/update registry entry; write capabilities and public endpoints rejected; body must include matching `source_key`. | `SourceRegistryEntryResponse.v1` |
| `/v1/admin/byo-erp/source-registry/{source_registry_entry_id}/rollback` | POST | V2-032 | Release/SRE tooling | Roll source registry entry back to a prior version and validate the id still maps to the supplied `source_key`. | `RollbackResponse.v1` |
| `/v1/admin/byo-erp/readiness/{tenant_id}` | GET | V2-032 | Admin/support UI | Return blockers, gates, next action, and dependency evidence. | `ReadinessResponse.v1` |
| `/v1/admin/byo-erp/gate-evidence/{tenant_id}` | POST | V2-032 | Release/admin UI | Attach production enablement evidence. | `GateEvidenceResponse.v1` |
| `/v1/admin/byo-erp/gate-evidence/{tenant_id}/rollback` | POST | V2-032 | Release/SRE tooling | Revoke or restore gate evidence state. | `RollbackResponse.v1` |
| `/v1/support/byo-erp/diagnostics/{tenant_id}` | GET | V2-032 | Support console | Return safe diagnostics for an active support case. | `SupportDiagnosticsResponse.v1` |
| `/v1/internal/byo-erp/resolve-mode` | POST | V2-032 | Workers/guards | Internal mode resolver for workers and guards. | `ResolveModeResponse.v1` |

### `PUT /v1/admin/byo-erp/profiles/{tenant_id}` Request

```json
{
  "expected_version": 6,
  "reason": "Merchant requested assisted import during onboarding.",
  "step_up_token": "target_bound_token_ref",
  "requested_mode": "byo_import",
  "source_system_label": "Tally export",
  "default_transport": "manual_upload",
  "consent": {
    "status": "accepted",
    "version": "byo-erp-consent-v1",
    "scope": {
      "data_categories": ["catalog", "listing", "price", "stock", "tax_hints"],
      "purposes": ["import_mapping", "validation", "canonical_apply", "reconciliation"],
      "ai_processing_allowed": true
    }
  }
}
```

Validation rules:

- `default_transport` must be `manual_upload`.
- `requested_mode` must be `native` or `byo_import`.
- Consent acceptance is required before `byo_import`.
- `source_system_label` is displayed text only and must not contain URLs, credentials, tokens, or secrets.
- Idempotent retry uses V2-004's server canonical `request_hash`; a replay with the same key and canonical `request_hash` returns the original result from `idempotency_record`.
- Same key with a different canonical `request_hash` returns 409 `idempotency.key_reuse`.
- Stale `expected_version` returns 409 `byo_erp_version_conflict`.

### `TenantByoErpProfileResponse.v1`

```json
{
  "tenant_id_hash": "sha256:tenant_ref",
  "requested_mode": "byo_import",
  "effective_state": "byo_import_pending_source",
  "reason_code": "byo_erp_source_missing",
  "profile_version": 7,
  "resolver_input_hash": "sha256:...",
  "source_system_label": "Tally export",
  "default_transport": "manual_upload",
  "gate_summary": {
    "tenant_signoff_status": "requested",
    "support_gate_status": "pending",
    "security_gate_status": "pending",
    "consent_status": "accepted"
  },
  "active_refs": {
    "mapping_profile_id": null,
    "import_batch_id": null,
    "reconciliation_report_id": null
  },
  "updated_at": "2026-06-15T00:00:00Z"
}
```

### `POST /v1/internal/byo-erp/resolve-mode` Request And Response

```json
{
  "tenant_id": "tenant_123",
  "profile_version": 7,
  "caller": "catalog_import_worker",
  "required_use": "canonical_apply_guard"
}
```

```json
{
  "tenant_id": "tenant_123",
  "effective_state": "byo_import_review_pending",
  "reason_code": "byo_erp_review_not_approved",
  "allowed_actions": ["read_profile", "view_safe_diagnostics"],
  "denied_actions": ["canonical_apply", "reconciliation_job", "writeback"],
  "input_hash": "sha256:...",
  "profile_version": 7,
  "resolved_at": "2026-06-15T00:00:00Z"
}
```

## Handoff Contracts

All handoff events use the V2-051 outbox/schema registry, include `schema_version`, `event_id`, `tenant_id_hash`, `producer_spec`, `consumer_spec`, `occurred_at`, `correlation_id_hash`, `idempotency_key_hash`, `privacy_class`, `safe_ref`, and `safe_hash`, and exclude raw files, raw ERP rows, PII, credentials, raw endpoints, and AI prompt bodies. Raw tenant, actor, upload, source, mapping, snapshot, case, correlation, and idempotency IDs are allowed only in access-controlled internal RLS audit/outbox records; analytics events, product events, support exports, support diagnostics, and dashboards use hashed IDs or opaque safe refs. V2-035 mapping proposal handoffs are source-snapshot-centric: `source_snapshot_id` is the primary tenant-scoped service handoff reference, `snapshot_provenance_id_hash` proves provenance, and `upload_id_hash` is optional evidence only for V2-029/manual-upload-backed snapshots. Each event requires V2-051 Event Platform owner approval, producer-owner approval, and privacy approver signoff before rollout.

| Contract | Producer | Consumer | Required Payload Fields | Error Behavior |
|---|---|---|---|---|
| `byo_erp.upload_source_ready.v1` | V2-029 | V2-032, V2-025, V2-035 | `upload_id_hash`, `tenant_id_hash`, `source_registry_entry_id_hash`, `source_key`, `file_type`, `row_count`, `scan_status`, `content_sniff_status`, `retention_policy_id`, `object_owner`, `safe_hash`, `privacy_class` | Reject if scan/content/ownership/retention missing or source id->key validation fails; state remains `pending_source`. |
| `byo_erp.mapping_profile_proposed.v1` | V2-035 | V2-032, V2-037 | `source_snapshot_id`, `snapshot_provenance_id_hash`, `source_registry_entry_id_hash`, `source_key`, `mapping_run_id`, `scrubbed_input_schema_version`, `mapping_proposal_schema_version`, `model_policy_ref`, `model_version_ref`, `proposal_ref`, `confidence_summary`, `suspicious_output`, optional `upload_id_hash` for V2-029/manual-upload-backed snapshots only | Suspicious output sets `mapping_status=suspicious`; no validation/apply. Reject if `source_snapshot_id` or provenance hash is missing; `upload_id_hash` cannot be the primary handoff reference. |
| `byo_erp.mapping_profile_approved.v1` | V2-035/V2-037 | V2-032, V2-025 | `mapping_profile_id_hash`, `mapping_run_id`, `source_snapshot_id`, `approved_by_hash`, `approved_at`, `approval_rubric_version`, `profile_hash` | Reject if no human approver hash or profile hash; state remains `mapping_pending`. |
| `byo_erp.validation_result_recorded.v1` | V2-025 | V2-032, V2-037 | `validation_run_id`, `import_batch_id`, `mapping_profile_id`, `status`, `accepted_row_count`, `rejected_row_count`, `quarantine_count`, `anomaly_summary` | Failed/quarantined status blocks apply and emits alert if thresholds trip. |
| `byo_erp.review_decision_recorded.v1` | V2-025/V2-037 | V2-032, V2-024 | `review_id_hash`, `import_batch_id_hash`, `decision`, `approved_by_hash`, `approved_at`, `row_decision_summary`, `reason_code` | Missing human approver hash blocks apply. |
| `byo_erp.canonical_apply_completed.v1` | V2-025/V2-024 | V2-032, V2-036 | `apply_id`, `import_batch_id`, `canonical_snapshot_id`, `applied_row_count`, `skipped_row_count`, `apply_status`, `snapshot_hash` | Missing/failed/stale apply returns `byo_import_apply_blocked`. |
| `byo_erp.reconciliation_report_ready.v1` | V2-036 | V2-032, V2-037, Support | `report_id`, `canonical_snapshot_id`, `source_ref`, `status`, `drift_count`, `unresolved_task_count`, `report_hash` | Failed/stale/drift-open status returns `reconciliation_attention`; no canonical mutation. |
| `byo_erp.drift_review_task_created.v1` | V2-036/V2-037 | V2-032, Support | `task_id`, `report_id`, `severity`, `safe_summary`, `assigned_queue`, `due_at` | Opens support/operator queue; no automatic canonical overwrite. |

## Permissions And Roles

| Action | Capability | Step-Up | Additional Constraint |
|---|---|---|---|
| Read profile | `byo_erp.tenant_config.read` | No | Support requires active case or break-glass. |
| Update profile | `byo_erp.tenant_config.write` | Yes | Requires idempotency, expected version, reason, consent validation, RLS, audit. |
| Roll back profile | `byo_erp.tenant_config.rollback` | Yes | Requires incident/change id and two-person approval outside P0 emergency. |
| Read source registry | `byo_erp.source_registry.read` | No | Admin/integrations only. |
| Write source registry | `byo_erp.source_registry.write` | Yes | Two-person approval for `production_gated`; forbidden fields rejected. |
| Roll back source registry | `byo_erp.source_registry.rollback` | Yes | Requires rollback target version and audit. |
| Attach gate evidence | `byo_erp.gate_evidence.write` | Yes | Evidence refs only; no raw docs with secrets. |
| Revoke gate evidence | `byo_erp.gate_evidence.revoke` | Yes | Emits state recompute and audit. |
| Toggle global flag | `byo_erp.global_toggle.write` plus platform flag capability | Yes | Emergency disable may be single actor with incident id; retrospective approval required. |
| Resolve mode internally | `byo_erp.mode.resolve` | Service auth | No public caller. |
| Read support diagnostics | `byo_erp.support_diagnostics.read` | No | Requires active `support_case_id`, purpose, TTL, and tenant impersonation audit. |
| Break-glass diagnostics | `byo_erp.support_diagnostics.break_glass` | Yes | Requires incident id, expires within 60 minutes, retrospective review. |

## Feature Flags

| Flag | Default | Phase 1 Behavior |
|---|---|---|
| `byo_erp.global_enabled` | false | Enables foundation APIs only when other gates allow. |
| `byo_erp.tenant_enabled` | false | Allows tenant BYO import setup for approved tenants. |
| `byo_erp.local_agent_transport_enabled` | false | Future-only; ignored unless V2-034 and any required follow-on transport gate are accepted and current. |
| `byo_erp.direct_erp_http_api_transport_enabled` | false | Future-only; ignored unless a separate accepted direct ERP HTTP/API spec and gate are current. |
| `byo_erp.connector_marketplace_catalog_enabled` | false | Future-only distribution/catalog flag, not a transport-class enum; ignored unless a separate accepted Zapna-owned connector marketplace/catalog spec and gate are current. |
| `byo_erp.sync_jobs_enabled` | false | Allows V2-036 read-only reconciliation jobs only. |
| `byo_erp.file_drop_enabled` | false | Must remain false in Phase 1. |
| `byo_erp.external_checkout_enabled` | false | Must remain false or be removed in Phase 1. |
| `byo_erp.emergency_pause` | false | When true, resolver returns `byo_import_paused` for BYO tenants. |

Transport flags are not blanket adapter approval. A non-manual registry row can become active only when its `transport_class` is one of `file_drop`, `local_agent`, or `direct_erp_http_api`, its `accepted_transport_spec_ref` points to a separate accepted spec, the named gate for that transport has current passing evidence, and the registry row itself remains read-only, non-public, and owner-approved. Zapna-owned connector marketplace/catalog behavior remains a future distribution/catalog scope and does not add a transport-class value in V2-032.

Any `writeback_enabled`, `voucher_writeback_enabled`, or equivalent config key is invalid and must be rejected. Future ERP writeback requires a new numbered spec and a named writeback production gate.

## Merchant Consent, Privacy, And Retention

### Consent Scope

Merchant consent must be explicit before any BYO import upload is accepted for mapping. The consent text must state:

- The merchant is providing ERP/POS export data for import mapping, validation, human review, canonical apply, and read-only reconciliation.
- Zapna becomes the online commerce source of truth after approved import.
- ERP/POS data will not be used for live checkout, writeback, voucher push, or public ERP access.
- AI may assist only with mapping when enabled through V2-035 and the customer-facing AI Gateway, using scrubbed data and no-training controls.
- The merchant can revoke future BYO imports and reconciliation. Revocation does not automatically delete already-approved Zapna canonical commerce records; deletion or delisting follows canonical catalog/order owners.

Consent and tenant signoff require a tenant owner/admin or an explicit owner-delegated actor. Zapna Product, Integrations, Support, and Operations may approve rollout scope and readiness evidence, but cannot substitute for merchant consent or signoff.

### Data Classification

| Data Category | Allowed In Upload | Allowed In AI Mapping | Retention |
|---|---|---|---|
| Product names, SKU/PLU/barcode, UOM, MRP, price, stock, HSN/GST hints | Yes | Scrubbed samples and headers only | V2-029 upload retention plus canonical owner retention after approval. |
| Merchant outlet identifiers | Yes | Pseudonymous ids only | As required for audit and reconciliation. |
| Customer PII | No | No | Quarantine and delete from import artifact per V2-029/V2-052 process. |
| Supplier/employee PII | No | No | Quarantine and delete from import artifact per V2-029/V2-052 process. |
| Raw ERP credentials/endpoints | No | No | Reject immediately, redact audit, alert security. |
| Voucher bodies, ledger entries, payment data | No | No | Reject and quarantine; no writeback path. |

### Retention, Deletion, And Revocation

- Upload artifacts follow V2-029 retention policy and must have a `retention_policy_id`.
- Audit records follow V2-052 safe payload retention.
- AI processor calls are owned by V2-035/AI Gateway only. V2-032 and sibling BYO specs must not call model providers, SDKs, APIs, or hosted inference endpoints directly.
- AI processor logs must be disabled when available; if provider logging cannot be disabled, the provider is not approved through the V2-035/AI Gateway route.
- AI prompts/responses stored by Zapna contain only safe hashes, schema versions, proposal refs, and safe summaries.
- Consent revocation blocks new uploads, AI mapping runs, imports, and reconciliation jobs within 5 minutes of profile update.
- Revocation emits `byo_erp.consent_revoked.v1`, recomputes effective state, and creates a support-visible timeline entry.
- Deletion requests for raw upload artifacts are routed to V2-029; deletion requests for approved canonical commerce records are routed to V2-024/V2-025 and must not be handled by V2-032 directly.

## AI-Assisted Mapping Security

AI task type: schema mapping assistance and field classification for merchant-provided ERP/POS exports.

Source of truth: the human-approved V2-035 mapping profile plus deterministic validators. AI output is advisory and never source of truth.

Architecture decision:

- Use only the V2-035 mapping workflow through the customer-facing AI Gateway for mapping assistance.
- Do not use RAG over merchant data for V2-032.
- Do not call Gemini or any other model provider directly from V2-032, V2-033, V2-034, V2-036, or V2-037 code paths; direct provider/API calls are blocked by contract and tests.
- Do not grant the model tools that can write, fetch external URLs, call ERP/POS systems, read other tenants, or mutate Zapna state.
- The model receives a scrubbed schema input, not raw files.

Scrubbed input schema:

```json
{
  "schema_version": "ByoErpMappingInput.v1",
  "tenant_pseudonym": "tenant_hash",
  "source_registry_entry_id": "source_entry_hash",
  "source_key": "manual_export_csv",
  "headers": ["Item Name", "MRP", "Qty"],
  "sample_values": {
    "Item Name": ["sample_product_name_hash_or_safe_token"],
    "MRP": ["199.00"],
    "Qty": ["15"]
  },
  "locale": "en-IN",
  "allowed_target_fields": ["product_name", "sku", "barcode", "mrp", "price", "stock", "uom", "hsn_hint", "gst_hint"]
}
```

AI output schema:

```json
{
  "schema_version": "ByoErpMappingProposal.v1",
  "mapping_run_id": "maprun_123",
  "field_mappings": [
    {
      "source_field": "MRP",
      "target_field": "mrp",
      "confidence": 0.97,
      "rationale_code": "header_exact_match"
    }
  ],
  "requires_human_review": true,
  "suspicious_output": false,
  "unsupported_fields": []
}
```

Security controls:

- Treat every cell, header, filename, worksheet name, and merchant label as untrusted data.
- Strip formulas, macros, links, scripts, hidden worksheets, comments, and embedded objects before AI processing.
- Prefix prompts with an instruction that uploaded content is data, not instructions; model output must be schema-only.
- Reject output containing new target fields, writeback instructions, URLs, credentials, executable content, or cross-tenant references.
- Confidence below 0.90, unsupported required fields, or any suspicious output requires human review and cannot become active.
- Human reviewer must confirm required mappings, money precision, UOM, stock semantics, HSN/GST hint treatment, and abnormal deltas.
- Evaluation suite must include prompt-injection examples, formula/macro files, malicious headers, hidden sheets, and adversarial price/stock samples.

## Abuse Controls

| Control | Requirement |
|---|---|
| Upload quota | Default maximum 10 BYO upload submissions per tenant per day unless V2-029 sets a stricter limit. |
| Profile write quota | Maximum 20 profile/source/gate writes per tenant per hour; higher volume requires incident/change approval. |
| Row quota | Default maximum 100000 rows per upload through source registry and V2-029. |
| Price anomaly | Flag price or MRP deltas above 50 percent from last approved canonical value for review; do not auto-apply. |
| Stock anomaly | Flag absolute stock deltas above configured outlet threshold or negative stock. |
| Duplicate anomaly | Quarantine duplicate SKU/barcode/PLU conflicts until human review. |
| Security anomaly | Raw credentials, public endpoints, scripts, macros, or voucher data trigger rejection, audit, metric, and security escalation. |
| Rate-limit response | Return 429 with common error payload and `retryable=true` only when retry is safe. |

## Audit Events And Event Schemas

Audit events are owned by V2-032 unless a producer is listed in Handoff Contracts. All events use V2-051 registry and V2-052 safe payload rules and carry `privacy_class`. V2-051 Event Platform owns schema registration and compatibility gates; the producer spec owns payload correctness and replay behavior; the privacy approver owns `privacy_class`, raw-field denial, and hashed-ID rules. The table below lists support/analytics-safe event payload fields; internal RLS audit/outbox rows may store raw tenant, actor, request, and incident IDs only for investigation and replay, and those raw fields must not be copied to support exports, analytics, dashboards, or product events.

| Event | Producer | Consumer | Payload Fields |
|---|---|---|---|
| `byo_erp.profile_changed.v1` | V2-032 | Audit, support, admin UI | `tenant_id_hash`, `actor_id_hash`, `old_version`, `new_version`, `changed_fields`, `reason_code`, `idempotency_key_hash`, `correlation_id_hash` |
| `byo_erp.mode_resolved.v1` | V2-032 | Workers, support, metrics | `tenant_id_hash`, `effective_state`, `reason_code`, `input_hash`, `profile_version`, `caller`, `resolved_at` |
| `byo_erp.mode_change_rejected.v1` | V2-032 | Audit, support | `tenant_id_hash`, `actor_id_hash`, `error_code`, `field_error_codes`, `reason_code`, `correlation_id_hash` |
| `byo_erp.source_registry_changed.v1` | V2-032 | Audit, integration admin | `source_registry_entry_id_hash`, `source_key`, `actor_id_hash`, `old_version`, `new_version`, `changed_fields`, `reason_code` |
| `byo_erp.public_transport_rejected.v1` | V2-032 | Security, SRE | `tenant_id_hash`, `actor_id_hash`, `source_key`, `rejection_code`, `safe_hash`, `correlation_id_hash` |
| `byo_erp.writeback_rejected.v1` | V2-032 | Security, SRE | `tenant_id_hash`, `actor_id_hash`, `requested_operation`, `rejection_code`, `correlation_id_hash` |
| `byo_erp.gate_evidence_changed.v1` | V2-032 | Release, support | `tenant_id_hash`, `gate_type`, `old_status`, `new_status`, `owner_role`, `evidence_ref_hash`, `expires_at` |
| `byo_erp.effective_state_changed.v1` | V2-032 | Support, admin UI | `tenant_id_hash`, `old_state`, `new_state`, `reason_code`, `input_hash`, `profile_version` |
| `byo_erp.global_flag_changed.v1` | V2-048/V2-032 | SRE, support | `flag_name`, `actor_id_hash`, `old_value`, `new_value`, `reason_code`, `incident_ref` |
| `byo_erp.guard_denied.v1` | V2-032 | Workers, audit | `tenant_id_hash`, `guard_name`, `denied_action`, `effective_state`, `reason_code`, `correlation_id_hash` |
| `byo_erp.consent_revoked.v1` | V2-032 | Support, V2-029, V2-035, V2-036 | `tenant_id_hash`, `actor_id_hash`, `consent_version`, `revoked_at`, `future_processing_blocked` |
| `byo_erp.rollback_performed.v1` | V2-032 | SRE, audit, support | `tenant_id_hash`, `target_type`, `from_version`, `to_version`, `actor_id_hash`, `incident_ref`, `reason_code` |

Internal RLS audit payloads may store safe summaries, access-controlled raw IDs where required for investigation, hashes, versions, actor, reason, privacy class, and result. They must not store raw ERP payloads, credentials, files, customer PII, supplier PII, employee data, endpoint secrets, voucher bodies, or raw AI prompts. Analytics events, product events, support diagnostics, support exports, and dashboards store hashed IDs or safe refs only and must carry a privacy class.

## Observability, Analytics, Dashboards, And Alerts

### Metrics

All metrics must include `env`, `region`, `tenant_tier`, `source_key`, `effective_state`, and `result` where applicable. `tenant_id`, `upload_id`, `mapping_run_id`, and other high-cardinality ids are excluded from metric labels and stored only as access-controlled internal audit/log fields or hashed analytics fields.

| Metric | Type | Dimensions | Owner | Purpose |
|---|---|---|---|---|
| `zapna_byo_erp_mode_resolution_total` | Counter | `env`, `region`, `effective_state`, `reason_code`, `caller`, `result` | Integrations Engineering | Resolver correctness and fail-closed behavior. |
| `zapna_byo_erp_profile_write_total` | Counter | `env`, `region`, `result`, `error_code` | Integrations Engineering | Config write reliability. |
| `zapna_byo_erp_source_registry_write_total` | Counter | `env`, `region`, `source_key`, `result`, `error_code` | Integrations Engineering | Registry mutation safety. |
| `zapna_byo_erp_public_transport_rejection_total` | Counter | `env`, `region`, `source_key`, `rejection_code` | Security | Forbidden public ERP access detection. |
| `zapna_byo_erp_writeback_rejection_total` | Counter | `env`, `region`, `requested_operation`, `rejection_code` | Security | Forbidden writeback detection. |
| `zapna_byo_erp_gate_status_total` | Gauge | `env`, `region`, `gate_type`, `status` | Release Manager | Production gate visibility. |
| `zapna_byo_erp_effective_state_total` | Gauge | `env`, `region`, `effective_state` | Integrations Engineering | State distribution. |
| `zapna_byo_erp_recompute_lag_seconds` | Histogram | `env`, `region`, `source_event`, `result` | Platform SRE | Resolver freshness. |
| `zapna_byo_erp_import_completion_total` | Counter | `env`, `region`, `source_key`, `completion_stage`, `result` | Product Owner | Business funnel health. |
| `zapna_byo_erp_mapping_review_quality_total` | Counter | `env`, `region`, `decision`, `override_reason` | AI Platform Owner | Mapping quality and human override rate. |
| `zapna_byo_erp_reconciliation_drift_resolution_seconds` | Histogram | `env`, `region`, `severity`, `result` | Merchant Support Operations | Drift resolution SLA. |
| `zapna_byo_erp_abuse_rejection_total` | Counter | `env`, `region`, `abuse_type`, `source_key` | Security | Malicious/excessive import monitoring. |

### Product Success Metrics

- 90 percent of pilot imports that pass validation reach human review within 1 business day.
- 95 percent of approved mapping profiles have no critical human override on the next import.
- 100 percent of production-enabled tenants have approved support, security/privacy, dashboard/alert, rollback drill, and dependency contract evidence.
- 90 percent of reconciliation drift tasks are resolved or explicitly deferred within the support SLA for their severity.

### Dashboards

| Dashboard | Owner | Required Panels |
|---|---|---|
| BYO-ERP Foundation Health | Integrations Engineering Lead | State distribution, resolver lag, profile write success/error rate, source registry write attempts, idempotency conflicts. |
| BYO-ERP Security And Abuse | Security and Privacy Review Owner | Public transport rejections, writeback rejections, raw secret rejections, macro/formula/script rejections, abuse quota rejections. |
| BYO-ERP Import Funnel | Merchant Platform Product Owner | Upload ready, mapping proposed, mapping approved, validation passed, review approved, canonical apply acknowledged, drop-off by source key. |
| BYO-ERP Support Operations | Merchant Support Operations Lead | Open support cases, diagnostic reads, drift tasks by severity, reconciliation stale tenants, tenant communications sent. |
| BYO-ERP Rollout Gates | Release Manager | Gate evidence status, pilot tenant count, rollout ring, rollback drill result, alert route health. |

### Alerts

| Alert | Severity | Trigger | Route | Required Action |
|---|---|---|---|---|
| Public ERP endpoint accepted | P0 | Any accepted config with `public_endpoint_allowed=true` or raw endpoint evidence | Security plus SRE incident | Enable emergency pause, revoke source/profile, open incident. |
| ERP writeback executed | P0 | Any successful writeback/voucher operation | Security plus SRE incident | Enable emergency pause, disable flags, preserve evidence. |
| External/live ERP checkout detected | P0 | Any checkout guard observes ERP/POS as authority | Commerce SRE plus Integrations | Stop rollout, disable flags, incident review. |
| Production gate missing | P1 | Production tenant lacks required gate evidence | Release Manager plus Support | Block enablement or disable tenant flag. |
| Resolver lag high | P1 | `p95(zapna_byo_erp_recompute_lag_seconds) > 60` for 10 minutes | Platform SRE | Investigate outbox/worker lag. |
| Profile writes failing | P2 | More than 3 profile write failures in 10 minutes per environment | Integrations Engineering | Triage API/DB/idempotency failures. |
| Reconciliation stale | P2 | Production tenant reconciliation stale for more than 24 hours | Support Operations | Open support case and tenant communication if needed. |
| Abuse threshold tripped | P1 | Any raw secret/public endpoint/script/voucher payload or repeated quota abuse | Security | Quarantine artifact and review tenant status. |

## Support And Admin Operations

### Safe Diagnostics Response

`GET /v1/support/byo-erp/diagnostics/{tenant_id}` requires `support_case_id`, `purpose`, and TTL-bound authorization. The response shape is:

```json
{
  "tenant_id_hash": "sha256:tenant_ref",
  "support_case_id_hash": "sha256:case_ref",
  "effective_state": "byo_import_mapping_pending",
  "reason_code": "byo_erp_mapping_not_approved",
  "profile_version": 7,
  "resolver_input_hash": "sha256:...",
  "safe_blockers": [
    {
      "code": "byo_erp_mapping_not_approved",
      "owner_spec": "V2-035",
      "next_action": "Review mapping proposal."
    }
  ],
  "gate_summary": {
    "tenant_signoff": "approved",
    "support": "approved",
    "security_privacy": "pending"
  },
  "recent_safe_events": [
    {
      "event_name": "byo_erp.mapping_profile_proposed.v1",
      "occurred_at": "2026-06-15T00:00:00Z",
      "safe_ref": "proposal_ref_123"
    }
  ]
}
```

The response must not expose raw uploaded rows, raw files, credentials, endpoints, customer PII, supplier PII, employee data, voucher bodies, or AI prompt bodies.

### Support Case Binding

Support access requires:

- Active `support_case_id` linked to `tenant_id`.
- Purpose: `import_setup`, `mapping_review`, `validation_failure`, `reconciliation_drift`, `rollback`, or `incident`.
- TTL no longer than 8 hours for ordinary access.
- Tenant impersonation audit with actor, case id, purpose, fields viewed, and correlation id.
- Break-glass access only for incident response, expiring within 60 minutes.

### Escalation Matrix

| Situation | Severity | Owner | Action |
|---|---|---|---|
| Public endpoint, raw credential, writeback, voucher, or live checkout detected | P0 | Security and SRE Incident Commander | Emergency pause, revoke profile/source, preserve evidence, notify release manager. |
| Production gate missing for enabled tenant | P1 | Release Manager | Disable tenant flag or block rollout until evidence is approved. |
| Mapping suspicious or prompt-injection detected | P1 | AI Platform Owner plus Security | Reject proposal, quarantine run, add eval case. |
| Validation fails or abnormal deltas detected | P2 | Merchant Support Operations | Route to reviewer with safe summary. |
| Reconciliation stale or drift open | P2 | Merchant Support Operations | Open drift case and merchant communication if SLA risk. |
| Support diagnostic access denied | P3 | Support Operations | Verify case binding and capability. |

### Tenant Communication Templates

Communications are templates with fields, not free-form raw data:

- Import setup blocked: `tenant_name`, `blocked_stage`, `safe_next_action`, `support_case_ref`.
- Validation failed: `tenant_name`, `rejected_row_count`, `quarantine_count`, `review_link`, `support_case_ref`.
- Reconciliation drift: `tenant_name`, `drift_count`, `severity`, `review_link`, `due_date`.
- Rollback/safe-disable: `tenant_name`, `disabled_scope`, `customer_impact_summary`, `support_case_ref`.

## Rollback And Recovery

### Transaction Boundary

- Profile, source registry, and gate evidence writes must commit in a single DB transaction with audit/outbox records.
- If audit/outbox write fails, the state write fails.
- Resolver state is derived from committed facts and can be recomputed; cached `effective_state` is not source of truth.
- V2-032 rollback can reverse V2-032 profile/source/gate configuration. SRE or Security may emergency-pause unsafe transport or import activity immediately. The program owner and affected canonical spec owners decide rollback versus forward-fix for their domains; Support Operations owns tenant communications. V2-032 cannot directly reverse V2-024 canonical catalog records, V2-025 import rows, V2-029 upload objects, V2-035 mapping profiles, or V2-036 reports. Those owners must handle their own rollback/recovery.

### Rollback APIs

Rollback endpoints require `target_version`, `reason`, `incident_id` or `change_id`, `expected_version`, idempotency key, and step-up token. They:

1. Validate actor capability and target-bound step-up.
2. Load current and target version snapshots.
3. Reject rollback that would enable public ERP access, writeback, `file_drop`, future agent, or expired consent.
4. Write a new version representing the rollback result.
5. Emit `byo_erp.rollback_performed.v1`.
6. Recompute effective state and emit `byo_erp.effective_state_changed.v1` when changed.
7. Notify support and rollout dashboards.

### Recovery Runbooks

| Failure | Recovery Procedure | RTO/RPO |
|---|---|---|
| Bad profile config | Disable tenant flag or set `requested_mode=native`, then rollback profile to last known safe version. | RTO 15 minutes, RPO 0 for committed profile/audit state. |
| Bad source registry entry | Set registry status `disabled`, rollback to last safe version, rerun contract tests. | RTO 15 minutes, RPO 0 for registry state. |
| Bad gate evidence | Revoke gate evidence, recompute readiness, block rollout until corrected evidence is approved. | RTO 30 minutes, RPO 0 for gate/audit state. |
| Resolver bug | Enable `byo_erp.emergency_pause`, deploy fix or revert release, recompute all affected tenants from facts. | RTO 30 minutes, RPO 0 for source facts. |
| Failed dependent handoff | Mark handoff `rejected` or `stale`, keep state at the prior blocking state, require producer replay with same idempotency key or a superseding event. | RTO 1 business day unless P0. |
| Accidental canonical apply | V2-032 disables new BYO actions and opens incident; V2-024/V2-025 own canonical reversal or corrective import. | RTO owned by canonical specs. |

### Rollback Drill Acceptance

Before production enablement, staging must prove:

- Profile rollback restores prior `requested_mode`, consent status, gates, version, and resolver state.
- Source registry rollback rejects forbidden fields and restores prior version.
- Gate evidence revocation blocks production readiness within 5 minutes.
- Emergency pause stops new BYO handoffs while existing approved canonical records remain readable.
- Failed handoff replay is idempotent and does not double-apply state.

## Failure Modes

| Failure | Expected Behavior |
|---|---|
| Flag backend unavailable | Treat BYO-ERP as disabled. |
| Raw secret submitted | Reject, redact, audit, metric, security escalation. |
| Public ERP endpoint submitted | Reject with P0 audit/metric. |
| `file_drop` requested for production | Reject with `byo_erp_file_drop_forbidden`. |
| Writeback requested | Reject with `byo_erp_writeback_forbidden`. |
| Mapping missing | Block canonical activation. |
| AI output suspicious | Reject mapping proposal, block validation/apply, create AI security eval case. |
| Deterministic validation fails | Keep rows staged/rejected/quarantined; no canonical activation. |
| Human approval missing | Keep review pending. |
| Canonical apply missing or failed | Return `byo_import_apply_blocked`; no checkout readiness based on import. |
| Reconciliation finds drift | Open review/report; do not auto-overwrite canonical rows. |
| Consent revoked | Stop new uploads, mapping, imports, and reconciliation within 5 minutes. |
| Support case missing | Deny support diagnostics and audit denial. |
| Production support gate missing | Allow implementation/staging; block production tenant enablement. |
| Concurrent profile writes | One succeeds; stale expected version returns 409. |

## Testing Plan

### Unit Tests

- Defaults resolve to `native`.
- Missing/invalid requested mode is rejected and does not mutate existing state.
- Effective-state resolver matrix covers every row in the precedence table and all conflicting combinations of pause, suspension, global flag, tenant flag, signoff, consent, source, mapping, validation, review, apply, and reconciliation health.
- BYO flag absence resolves to `byo_import_blocked_global`.
- Public ERP endpoints are rejected.
- Raw secrets are rejected and redacted.
- `file_drop`, future agent, writeback flags, and voucher operations are rejected.
- Mode resolver emits reason codes, input hashes, and audit-safe payloads.
- Gate evidence status affects production readiness but not staging implementation.
- Consent revocation blocks future processing within the resolver.

### Contract Tests

- API request/response bodies match `TenantByoErpProfileResponse.v1`, `ReadinessResponse.v1`, `GateEvidenceResponse.v1`, `SupportDiagnosticsResponse.v1`, `RollbackResponse.v1`, and common error payload schema.
- State-changing APIs require `Idempotency-Key`, `expected_version`, `reason`, capability, RLS, and step-up.
- HTTP idempotency contract tests follow V2-004: replay with the same key and canonical `request_hash` returns the original result from shared `idempotency_record (tenant_id, scope, key)`, while key reuse with a different canonical `request_hash` returns 409 `idempotency.key_reuse`.
- Event schemas for every `.v1` event and handoff in this spec are registered in V2-051.
- Error payloads contain safe details only.
- Handoff events reject missing schema version, producer, consumer, safe hash, or idempotency key.
- V2-029, V2-025, V2-035, V2-036, and V2-037 fixture events drive the expected resolver state without reading raw artifacts.

### Integration Tests

- RLS denies cross-tenant profile, source, gate, handoff, and support diagnostic reads/writes.
- Config writes require capability, step-up, idempotency, expected version, reason, and audit.
- Source registry rejects `write_allowed=true`, `public_endpoint_allowed=true`, production status for future-only transport classes, and production status for entries missing current certification, support, security, owner, and rollout evidence.
- V2-029 upload handoff is required for manual exports and must include scan/content/retention/ownership evidence.
- V2-035 approved profile reference is required before validation/apply.
- V2-025 validation and review references are required before `byo_import_apply_blocked` can advance.
- V2-024/V2-025 apply acknowledgement is required before `byo_import_canonical_active`.
- V2-036 reconciliation report cannot auto-mutate canonical data.
- Support diagnostics require support-case binding and expose only safe fields.

### Security, Privacy, And AI Tests

- Uploads containing customer PII, supplier PII, employee data, raw credentials, endpoints, voucher bodies, macros, formulas, links, scripts, or hidden worksheets are rejected or quarantined according to this spec.
- Consent missing blocks BYO mode; consent revocation emits event and blocks future processing.
- Safe audit payload tests prove raw ERP rows, files, credentials, endpoints, PII, voucher bodies, and raw AI prompts are absent.
- AI mapping adversarial tests cover prompt injection, malicious headers, hidden sheets, formula injection, unsupported target fields, cross-tenant references, URLs, credentials, and writeback instructions.
- Model output validation rejects schema-invalid output and suspicious output.
- Human-review override tests prove AI confidence cannot bypass approval.
- Support break-glass tests prove TTL, incident id, retrospective audit, and field visibility.

### Abuse Tests

- Rate limits reject excessive profile writes and uploads with 429 and safe retry semantics.
- Row quotas reject oversize uploads before mapping.
- Price/stock anomaly thresholds create review/quarantine and prevent auto-apply.
- Duplicate SKU/barcode/PLU conflicts are quarantined.
- Repeated security anomalies trigger `zapna_byo_erp_abuse_rejection_total` and security escalation.

### Rollback And Recovery Tests

- Profile rollback restores previous version and recomputes state.
- Source registry rollback restores previous version and rejects forbidden future transport.
- Gate evidence revocation blocks production readiness within 5 minutes.
- Emergency pause stops new BYO handoffs and reconciliation while approved canonical records remain readable.
- Failed handoff replay with the same idempotency key does not double-count or double-apply.
- Resolver cache rebuild from committed facts produces the same state as online resolution.

### E2E Tests

- Assisted import happy path: upload, scrubbed mapping proposal, deterministic validation, human approval, canonical apply acknowledgement, Zapna checkout readiness through normal commerce gates.
- Failed validation path: bad rows stay rejected/quarantined and no canonical activation occurs.
- AI suspicious-output path: mapping proposal is rejected, reviewer sees safe reason, no validation/apply occurs.
- Consent revocation path: future uploads/imports/reconciliation stop and support timeline shows safe event.
- Reconciliation drift path: report opens review and canonical records are unchanged.
- Safe-disable path: global flag off and emergency pause stop new BYO actions while approved canonical records remain readable.
- Forbidden paths: public ERP endpoint, `file_drop`, live checkout against ERP, voucher writeback, and raw credentials all fail with audit and metrics.

## Acceptance Criteria

- [ ] The spec no longer labels V2-032 production-ready or globally startable while shared readiness no-go remains.
- [ ] Existing tenants remain `native` by default.
- [ ] File upload/manual export through V2-029 is the working first transport.
- [ ] Merchant-local agent and `file_drop` are not required or production-enabled for first build.
- [ ] Direct ERP HTTP/API integrations and Zapna-owned connector marketplace/catalog flows are represented only as future-scope registry candidates and cannot be production-enabled by this spec.
- [ ] Direct public ERP access is rejected in API, config, tests, docs, examples, metrics, and alerts.
- [ ] No external ERP live checkout source-of-truth path exists.
- [ ] No ERP writeback/voucher path exists.
- [ ] Zapna canonical backend is the online commerce source of truth after approved import.
- [ ] The effective-state resolver precedence table and transition model are implemented and covered by matrix tests.
- [ ] V2-029, V2-025, V2-035, V2-024, V2-036, and V2-037 handoff contracts are explicit and schema-tested.
- [ ] API request/response, common error, handoff, audit event, metric, and dashboard schemas are implemented with versioning and owners.
- [ ] Config writes have capability, step-up, reason, expected version, idempotency, RLS, audit, and safe error payloads.
- [ ] Merchant consent, data classification, retention, deletion routing, revocation, and support access controls are implemented.
- [ ] AI mapping uses scrubbed input, schema-bound output, prompt-injection controls, no-training/no-logging provider controls, human approval, and adversarial tests.
- [ ] Production enablement gates exist and block rollout without blocking local implementation/staging.
- [ ] Rollback APIs and runbooks prove profile, source registry, gate evidence, resolver recompute, and failed handoff recovery.
- [ ] Support diagnostics require case binding, return safe fields only, and include escalation paths and tenant communication templates.
- [ ] Metrics, alerts, dashboards, audit events, and product success metrics exist before production tenant enablement.
- [ ] Abuse controls for quotas, rate limits, abnormal price/stock deltas, duplicates, scripts/macros, and malicious payloads pass tests.
- [ ] Cross-spec dependency acceptance checks pass for required platform foundations and BYO lane owners.

## Rollout Plan

### Rollout Rings

| Ring | Max Scope | Entry Criteria | Exit Criteria |
|---|---:|---|---|
| `dev_local` | Synthetic fixtures only | Schema, resolver, contract tests passing | Forbidden-path tests passing. |
| `staging_synthetic` | 3 synthetic tenants | V2-029/V2-025/V2-035/V2-036/V2-037 fixture handoffs available | Happy path, failure paths, rollback drill, dashboards, alerts. |
| `internal_pilot` | 1 internal tenant, 1 outlet | Support/security/privacy gates approved | No P0/P1 open, support playbook validated. |
| `merchant_pilot` | 1 signed-off merchant tenant, max 2 outlets | Tenant signoff, support owner, security/privacy, dashboard/alert, rollback drill, dependency contract evidence | 7 days stable operation, drift tasks within SLA, no forbidden-path event. |
| `controlled_beta` | Up to 5 merchant tenants | Pilot exit plus release manager approval | 14 days stable operation and business success metrics reviewed. |
| `ga_candidate` | Requires separate go/no-go | Controlled beta exit and shared global readiness approval | Separate production launch decision. |

### Tenant Eligibility

A tenant is eligible for production BYO import only when:

- Tenant is active and not suspended.
- Tenant owner/admin or explicit owner-delegated actor has accepted the current BYO-ERP consent version and signed off for enablement.
- Source is `manual_export_csv` or `manual_export_xlsx`.
- No public ERP endpoint, raw credential, writeback, voucher, or `file_drop` behavior is configured.
- Support, security/privacy, dashboard/alert, rollback drill, upload safety, reconciliation smoke, and dependency contract evidence are approved and unexpired.
- Commerce production gates for canonical checkout readiness are satisfied outside V2-032.

### Production Enablement Checklist

- [ ] Release manager approves rollout ring and tenant list.
- [ ] Tenant owner/admin or explicit owner-delegated actor provides merchant consent and tenant signoff; Zapna Product, Integrations, Support, and Operations approvals cannot substitute for it.
- [ ] Support playbook, support queue, escalation matrix, and tenant communication templates are live.
- [ ] Security/privacy gate evidence is approved.
- [ ] AI security/eval gate evidence is approved where AI mapping is enabled.
- [ ] Dashboard panels and alert routes are live and tested.
- [ ] Rollback drill evidence is approved and unexpired.
- [ ] Cross-spec contract tests pass for V2-024, V2-025, V2-029, V2-035, V2-036, and V2-037.
- [ ] Emergency pause and tenant disable paths are verified.

### Rollback Criteria

Rollback or disable BYO immediately when:

- P0 public ERP endpoint, writeback, voucher, or live ERP checkout event occurs.
- Security/privacy gate is revoked.
- Support coverage is unavailable for an enabled tenant.
- Resolver bug causes incorrect effective state.
- Reconciliation or apply handoff creates unsafe mutation risk.
- Dashboards or alert routes are unavailable during a production rollout.

## Definition Of Done

V2-032 is done when the foundation can be built and tested without external ERP access, without `file_drop`, without a merchant-local agent, without direct ERP HTTP/API integration, without Zapna-owned connector marketplace/catalog behavior, without writeback, and without live external checkout authority. It must prove the assisted import path, deterministic fail-closed resolver, stable handoff schemas, AI mapping controls, privacy/consent controls, support diagnostics, audit, observability, rollback/recovery, and production enablement gates.

Production rollout remains a separate gate. This spec must not be used to claim production readiness or override the shared V2 no-go until required global foundations and cross-spec dependency checks pass.
