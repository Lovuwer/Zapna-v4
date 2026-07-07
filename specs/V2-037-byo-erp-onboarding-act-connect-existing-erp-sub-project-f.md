spec_id: V2-037
title: BYO-ERP Onboarding Act - Connect Existing ERP
contract_status: Blocked - local contract repaired; default-off implementation gated
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-037-byo-erp-onboarding-act-connect-existing-erp-sub-project-f.md
worker_source: blocked_unblock_work/V2-037
generated_at: 2026-06-13

# V2-037: BYO-ERP Onboarding Act - Connect Existing ERP

## Status

| Field | Value |
|---|---|
| spec_id | V2-037 |
| contract_status | Blocked - local contract repaired; default-off implementation gated |
| production_enablement_status | Gated - tenant signoff and support enablement required |
| readiness | blocked_default_off_phase1_implementation_only |
| production_ready | false |
| phase1_mapping | P1-013 - Phase 1 BYO-ERP onboarding act |
| owner | Integrations owner |

This is the repaired V2-037 numbered implementation spec for default-off BYO-ERP onboarding. It remains not production-ready while the blocked production decisions and evidence gates in this document are unresolved.

Implementation may proceed only behind default-off flags using contract fakes, local fixtures, staging tenants, and safe upload samples, and only if the shared readiness/go-no-go process allows work to start. Production enablement for any real tenant requires tenant signoff, named support coverage, dashboards, alerts, audit retention approval, dependency staging evidence, V2-051 event registration, abuse controls, and rollback drill evidence.

## Owner

Primary owner: Integrations owner.

Co-owners for production gates:

- Catalog/import owner for canonical apply through V2-024/V2-025.
- AI platform/integrations owner for mapping proposal and deterministic validation through V2-035.
- Support Operations for support escalation accountability; Tenant Success and SRE approve tenant-facing readiness, SLA, rollback drill, dashboards, and alerts where relevant.
- V2-051 event-platform owner, the V2-037 producer owner, and the privacy approver for production event registration.
- Commerce/finance/tax owners for online checkout, payment, pricing, GST, invoice, and refund gates after canonical apply.

## Summary

V2-037 defines the Phase 1 onboarding act that lets a tenant connect an existing ERP/POS as an import source, not as live checkout authority. Source choices are registry-provided onboarding templates from V2-032. The first supported templates are V2-029-backed generic CSV/XLSX manual export uploads. Tally, Marg, InfoShoppe, and other source-specific templates are disabled, certification-required, or interest-only until V2-032 registry approval, V2-033 fixtures/certification, exact product/version/export-path evidence, and parser oracle digests exist. Tally onboarding/manual import must support catalog/price-only source profiles and must not require merchants to upload stock details; missing Tally stock is represented by `stock_unavailable_reason=tally_agent_required` or another approved reason. The act guides a tenant owner or authorized operator through source selection, sample/provenance capture, AI mapping proposal, deterministic validation, human review, dry run, reconciliation gate, tenant signoff, canonical apply into Zapna backend, support escalation, and rollback to native/manual mode.

After approved import, Zapna canonical backend is the online commerce source of truth for the approved rows. Existing ERP/POS may continue in-store. Direct public ERP access, live ERP lookup during checkout, ERP writeback, voucher push, stock mutation, ledger mutation, and tax document push are forbidden in Phase 1.

## Problem

The prior V2-037 contract was blocked because it treated BYO-ERP as deferred and modeled onboarding around an external ERP mode. That left several unsafe interpretations open: external source-of-truth checkout, public ERP access, persistent credentials, browse-only storefront ambiguity, and unresolved writeback behavior.

The Phase 1 requirement is narrower and implementable. Zapna needs a safe onboarding act for merchants that already have ERP/POS data: choose a registry-approved manual export template, upload an export, map it, validate it, review it, dry-run it, reconcile it, then write approved rows to Zapna canonical backend. The spec must make production gates explicit without keeping implementation blocked.

## Goals

- Promote BYO-ERP onboarding to Phase 1 core as `P1-013`.
- Provide a tenant-owner and operator journey for selecting an existing ERP/POS source through V2-032 registry-provided onboarding templates.
- Make file/manual export upload the first transport through V2-029.
- Use AI only to propose mappings during onboarding or remapping.
- Require deterministic validation and human review before any mapping is approved.
- Require dry run and reconciliation gate before tenant signoff and canonical apply.
- Write approved imports to Zapna canonical backend through V2-024/V2-025 contracts.
- Make Zapna canonical backend the online commerce source of truth after approved import.
- Allow existing ERP/POS to continue in-store without becoming online authority.
- Provide rollback to native/manual mode.
- Provide support escalation from every blocked state with safe diagnostics only.
- Define permissions, UI states, tests, observability, and rollout gates.

## Non-Goals

- Direct public ERP/Tally/POS connectivity.
- Direct ERP HTTP/API onboarding, vendor OAuth/API-key capture, vendor webhook setup, or ERP polling, whether vendor-hosted, merchant-hosted, Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe.
- Vendor app-store or third-party connector marketplace install paths, including Odoo Apps, Frappe Marketplace, TallyShop, connector billing, ratings, or self-serve installs. Future scope is a Zapna-owned connector marketplace/catalog only.
- Live ERP lookup during cart, checkout, reservation, payment, refund, invoice, or fulfillment.
- External ERP/POS as online commerce source of truth.
- ERP writeback, sales voucher push, stock mutation, ledger mutation, tax document push, or TDL deployment.
- Persistent ERP credentials for Phase 1.
- Merchant-local agent transport as a first-build requirement.
- AI direct writes to mapping profiles, import rows, or canonical records.
- Replacing V2-024 canonical schema, V2-025 import/moderation workflow, V2-035 mapping internals, or V2-036 reconciliation internals.
- Approving production checkout, taxable invoice behavior, refunds, or fulfillment solely through this spec.

## Users And Personas

- Tenant owner: chooses BYO-ERP onboarding, uploads source files, approves mapping, reviews dry run and reconciliation, signs off activation, and requests rollback.
- Delegated store operator: selects source type, uploads samples, resolves validation errors, edits mapping proposals, runs dry runs, opens support cases, and prepares signoff evidence.
- Catalog/import specialist: assists with low-confidence mapping, duplicate decisions, quarantine review, and canonical apply readiness.
- Integrations support: helps blocked tenants, views safe diagnostics, requests new uploads, replays dry runs, and guides rollback without seeing raw secrets or raw files.
- Platform admin/SRE: controls global flags, emergency disables, dashboards, incident response, and audited rollback overrides.
- System worker: performs sample ingest, mapping handoff, deterministic validation, dry run, reconciliation evaluation, canonical apply orchestration, event emission, and rollback work under tenant-scoped context.

## Assumptions

- The Phase 1 product override resolves BYO-ERP priority for implementation.
- Tenant signoff and support readiness are production enablement gates, not implementation blockers.
- V2-024, V2-025, and V2-032 unblock overlays are accepted as the authority model for Phase 1.
- V2-035 provides the AI mapping proposal and deterministic profile validation contract. Non-production implementation may use fakes.
- V2-036 provides dry-run and read-only reconciliation contracts. Reconciliation must not auto-overwrite canonical records.
- V2-034 merchant-local agent transport is optional future scope and not required for first implementation.
- V2-029 owns upload/object storage, scan, sniffing, retention, quarantine, and signed URL behavior.
- No persistent ERP credential is required for Phase 1.
- Existing ERP/POS may continue for in-store billing and stock activity. Changes affect online commerce only after approved import or reconciliation review into Zapna.
- If a dependency production contract or evidence artifact is absent, V2-037 must fail closed to local/staging fakes or non-sellable review state rather than infer authority from another spec.

## Dependencies

| Dependency | Required For | Implementation Readiness |
|---|---|---|
| V2-001 | repo, CI, release, migration, smoke, rollback evidence baseline | production gate; local implementation can use existing conventions |
| V2-004 | API envelope, RLS, idempotency, tenant context, error conventions | implementation interface |
| V2-017 | onboarding session, resume, owner consent, broader launch gate handoff | implementation interface |
| V2-026 | protected-action registry, shared step-up guard, two-person approval source of truth, generated action constants, denial/audit coverage, and oasdiff/Spectral route-diff gates | implementation interface for high-risk onboarding mutations and platform overrides |
| V2-024 | canonical catalog/listing/inventory target schema and import lineage | implementation interface; production canonical apply gate |
| V2-025 | import validation, moderation, quarantine, dedup, apply ledger | implementation interface; production apply gate |
| V2-029 | ERP export upload kind, scan, ownership, retention | required for real upload transport |
| V2-032 | BYO foundation, source registry, fail-closed flags, authority boundaries | implementation interface |
| V2-035 | AI mapping proposal, deterministic validation, approved profile | implementation interface; production mapping gate |
| V2-036 | dry run, reconciliation report, drift review | implementation interface; production reconciliation gate |
| V2-048 | feature flags and kill switches | implementation interface |
| V2-050 | route namespace, problem envelope, generated-client compatibility | implementation interface |
| V2-051 | event schema registry | production event gate |
| V2-052 | audit retention and redaction classes | production audit gate |
| V2-013/V2-030 | operator/support/admin diagnostic surfaces | production support gate |
| V2-042 | external support provider sync if used | optional; local support queue remains authoritative |
| V2-034 | future merchant-local agent transport | optional future only |

## OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | Web-first BYO onboarding wizard for source selection, upload, mapping proposal review, dry run, reconciliation, signoff, canonical apply handoff, rollback, and support-safe diagnostics. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports and addendum: Uppy, react-spreadsheet-import, Glide Data Grid, ExcelJS, PapaParse, TanStack Table, TanStack Virtual, React Hook Form, Zod, react-jsonschema-form, ERPNext/Frappe docs, Odoo docs, Tally connector candidates. |
| Candidates | Use/adapt Uppy, React Hook Form, Zod, TanStack/Glide grids, PapaParse/ExcelJS for preview only, and react-jsonschema-form if schema-driven forms are approved. Treat ERPNext/Frappe/Odoo/Tally direct connector docs as research-only for Phase 1. |
| Fork/adapt/build decision | Build the Zapna wizard internally as a web-first onboarding/operator surface. Use OSS UI/upload/preview libraries behind wrappers. Do not fork or expose direct ERP connectors, vendor OAuth, webhooks, marketplace installs, or live adapter onboarding. |
| Reason for rejecting candidates | Direct ERP/API connector candidates introduce credential, writeback, webhook, public endpoint, support, and source-of-truth risks. Spreadsheet/import UI libraries cannot own parser, mapping, validation, canonical apply, or reconciliation authority. |
| License/legal/security approval | Integrations, security, privacy, legal, and support approval required before any runtime dependency, copied code, connector catalog, or future live adapter work. |
| Provenance/dependency/SBOM scan requirements | Lockfile, SBOM, vulnerability/license scan, copied-code provenance, upload/preview memory tests, formula-injection tests, and parser fixture digest evidence. |
| Abstraction boundary/wrapper requirement | Wizard frontend consumes generated V2-037/V2-032/V2-029/V2-035/V2-036/V2-025 clients and route metadata only. It must not invent APIs, parse/apply ERP files as authority, skip backend states, display connector candidates, request ERP credentials, or create direct ERP/live campaign side effects. |
| Rollback/replace plan | Disable BYO onboarding/canonical apply flags, preserve evidence, stop import jobs, and run native/manual rollback through V2-037 APIs. UI dependencies remain replaceable behind app-owned components. |
| Test fixture/adaptation plan | Wizard sequence tests, upload scan/fail tests, formula and huge-file preview tests, keyboard/long-column/error-focus tests, generated-client compile, no raw ERP leak tests, and no direct connector display tests. |
| Owner approval evidence | Integrations owner, V2-032 registry owner, V2-029 upload owner, V2-035 AI owner, V2-024/V2-025 catalog/import owners, support/SRE, security/privacy/legal. |

## User Journeys

### Owner Journey: Connect Existing ERP/POS

1. Owner reaches the onboarding source decision screen.
2. Wizard calls BYO readiness endpoint and shows BYO-ERP only when flags, tenant capability, upload support, and support-production policy allow the current environment.
3. Owner selects "Connect existing ERP/POS".
4. Owner chooses from V2-032 registry-provided onboarding templates. Phase 1 supported templates are generic `manual_export_csv` and `manual_export_xlsx`; source-specific templates such as Tally, Marg, and InfoShoppe are disabled, certification-required, or interest-only until their registry and certification evidence is approved.
5. Source selection persists the V2-032 registry identity: `source_registry_entry_id`, `source_key`, `selected_template_version`, `onboarding_template_id`, `template_version`, and optional `adapter_id`/`declared_dialect_id` when a future certified `file_export_adapter` template requires them. `source_label` is display-only snapshot text.
6. Unsupported or unavailable templates record interest and route the owner to native/manual setup or support.
7. For an upload-backed template, owner uploads an ERP/POS export through V2-029. Future local-agent, direct ERP HTTP/API, or Zapna-owned connector catalog templates may record interest only until separate specs approve those channels.
8. System scans, sniffs, finalizes, registers a source snapshot, stores `source_snapshot_id + source_snapshot_digest`, and scrubs the sample.
9. System requests an AI mapping proposal through V2-035 when enabled; otherwise it creates a manual mapping proposal shell for deterministic review.
10. Owner reviews mappings, edits low-confidence fields, resolves required-field gaps, and approves the mapping profile.
11. Owner runs a dry run using `source_snapshot_id + source_snapshot_digest + mapping_profile_id` and reviews accepted, rejected, quarantined, duplicate, tax/MRP/UOM, price, and optional stock rows. For Tally catalog/price-only profiles, the dry run shows `stock_unavailable_reason=tally_agent_required` and must not block catalog/price approval for missing stock.
12. Owner reviews reconciliation blockers and rejected rows.
13. Owner signs off that approved rows will become Zapna online commerce data, existing ERP/POS remains in-store only, and no ERP writeback will occur.
14. System queues canonical apply through V2-025/V2-024.
15. When apply succeeds, Zapna canonical backend is the online commerce source of truth for approved rows, subject to normal commerce rollout gates.

### Operator Journey: Prepare Import For Owner Approval

1. Owner grants the operator `onboarding.byo_erp.manage` and relevant review permissions.
2. Operator selects source type, uploads files, fixes validation problems, edits mapping proposals, runs dry runs, and opens support cases.
3. Operator can prepare the activation package but cannot provide tenant signoff unless explicitly delegated with `onboarding.byo_erp.tenant_signoff.approve`.
4. If delegated signoff is allowed, the system records both the delegate actor and owner-delegation evidence.

### Catalog Specialist Journey: Resolve Mapping And Import Issues

1. Specialist opens a support-linked or owner-invited review.
2. Specialist sees safe row summaries, field names, validation errors, confidence scores, and hashes.
3. Specialist cannot view raw export files unless granted through a separate upload evidence policy and cannot approve tenant signoff.
4. Specialist marks duplicate, quarantine, restricted, cold-chain, MRP, GST/HSN, and UOM decisions as recommendations.
5. Owner or authorized approver confirms final decisions before canonical apply.

### Support Journey: Blocked Tenant

1. User clicks "Get help" from any blocked state.
2. API creates `byo_erp_onboarding_support_case` with `SupportSafeDiagnosticsV1`: hashed tenant/session/act refs, `source_registry_entry_id_hash` plus `source_key`, state, error codes, `source_snapshot_ref`, optional `upload_ref`, `mapping_run_ref`, `mapping_profile_ref`, `dry_run_ref`, `gate_ref`, `support_case_ref`, and `correlation_refs[]`/`request_refs[]`.
3. Support views state and safe summaries only.
4. Support may request a new upload, replay deterministic validation, replay dry run, or guide rollback.
5. Support cannot enter credentials, read raw files, approve mapping, provide tenant signoff, or bypass canonical apply gates.

### Rollback Journey: Return To Native/Manual Mode

1. Owner opens rollback from the BYO-ERP onboarding summary, canonical apply result, or support case.
2. System checks current mode, in-flight jobs, pre-import native snapshot, active canonical rows, support case status, and permission.
3. If a pre-import native snapshot exists and owner chooses restore, rollback queues a restore/repair through V2-024/V2-025 and disables BYO source automation.
4. If no snapshot exists, rollback stops BYO imports/reconciliation, marks source mode `native_manual`, preserves approved canonical rows as manually maintained or disables publication according to owner choice, and routes the tenant to native catalog setup.
5. Rollback preserves uploads, mapping profiles, dry-run reports, reconciliation reports, signoff evidence, support cases, audit logs, idempotency rows, and import lineage.

## Functional Requirements

- FR-037-001: The BYO-ERP act entrypoint must be controlled by `onboarding.byo_erp_act.enabled`, tenant allowlist, tenant capability, and environment policy.
- FR-037-002: Production tenant activation must require tenant signoff and support readiness. Missing support readiness blocks production enablement, not implementation.
- FR-037-003: Source selection must render V2-032 registry-provided onboarding templates. Phase 1 supported templates are upload-backed generic manual/export templates `manual_export_csv` and `manual_export_xlsx`. Source-specific file export templates such as Tally, Marg, and InfoShoppe are disabled, certification-required, or interest-only until V2-032 registry approval, V2-033 fixtures/certification, exact product/version/export-path evidence, and parser oracle digests exist.
- FR-037-003A: Source selection must persist authoritative V2-032 registry identity on the source-selection row and act state: `source_registry_entry_id`, `source_key`, `selected_template_version`, `onboarding_template_id`, `template_version`, `display_label_key`, `supported_upload_kinds`, `interest_only`, `required_certification_policy`, and optional `adapter_id`/`declared_dialect_id` for certified `file_export_adapter` templates. `source_label` is display snapshot text only and must not drive behavior.
- FR-037-004: Source selection must not accept public ERP endpoint URLs, inbound tunnels, NAT/port-forward requirements, or credential prompts.
- FR-037-005: Unsupported sources create interest/support records and do not start upload ingest, mapping, dry run, or canonical apply.
- FR-037-006: Upload-backed templates must use V2-029 upload state and an ERP/POS export upload kind. Ingest cannot start until scan and finalization pass. Non-upload template kinds are future-scope and cannot start ingest in Phase 1.
- FR-037-007: Raw export files, raw credentials, raw prompts, raw model output, and unredacted PII must not be stored in onboarding act rows, logs, metrics, traces, events, analytics, or support cases.
- FR-037-008: Sample ingest must create safe source metadata and a source snapshot: `source_snapshot_id`, `source_snapshot_digest`, `snapshot_provenance_id_hash`, optional `upload_id` for V2-029-backed evidence, parser version, row counts, column hashes, file digest, redaction version, and rejected unsafe field names.
- FR-037-009: AI mapping proposal must be request-only through V2-035 and must never directly create active mapping profiles or canonical rows.
- FR-037-010: Deterministic validation must run after AI proposal or manual mapping edits and before mapping approval.
- FR-037-011: Required fields for canonical apply are product name, pack/UOM, selling price, MRP when applicable, GST/HSN or tax class when applicable, source item identity, source row lineage, and either stock quantity or an approved `stock_unavailable_reason`. For Tally manual-upload profiles, `stock_unavailable_reason=tally_agent_required` satisfies the stock field requirement and must not block onboarding, dry run, signoff, reconciliation, or AI eval gates.
- FR-037-012: Mapping approval requires current proposal version, zero unmapped required fields, owner or delegated approver confirmation, idempotency key, and optimistic version check.
- FR-037-013: Dry run must execute after mapping approval and before tenant signoff, using `source_snapshot_id + source_snapshot_digest + mapping_profile_id` rather than `upload_id` alone.
- FR-037-014: Dry run writes no active canonical rows and no customer-visible data.
- FR-037-015: Dry run output must include parsed, accepted, rejected, quarantined, duplicate, restricted, cold-chain, MRP, GST/HSN, UOM, price validation counts, and stock counts only when the source profile includes inventory. Catalog/price-only Tally dry runs must include a stock-unavailable summary instead of a stock-count failure.
- FR-037-016: Reconciliation gate must require a recent dry run, owner-reviewed rejected rows, zero blocking validation failures for the enabled source streams, and an explicit list of non-blocking warnings. Missing inventory is not a blocking validation failure when the source profile is `catalog_price_only` or `inventory_deferred_local_agent` and an approved `stock_unavailable_reason` is present.
- FR-037-017: Tenant signoff must state that approved rows become Zapna online commerce data, existing ERP/POS may continue in-store only, no ERP writeback occurs, inventory may be deferred when `stock_unavailable_reason` is present, and the signed evidence binds the current `source_snapshot_id` and `source_snapshot_digest`.
- FR-037-018: Canonical apply must call V2-025/V2-024 apply contracts or non-production fakes. V2-037 must not write canonical catalog tables directly. Apply requests must carry `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `dry_run_id`, and `gate_id`; the service validates the whole dry-run/gate/signoff chain before handoff.
- FR-037-019: After successful canonical apply, Zapna canonical backend is the online commerce source of truth for approved rows.
- FR-037-020: Online checkout after canonical apply still depends on normal commerce flags and gates. It must not call the external ERP/POS for authority.
- FR-037-021: Recurring ERP/POS imports or read-only reconciliation may create drift reports and review tasks but must not auto-overwrite canonical rows.
- FR-037-022: Rollback to native/manual mode must be idempotent and evidence-preserving.
- FR-037-023: Rollback must stop future BYO import automation and reconciliation for the tenant unless the owner restarts the act.
- FR-037-024: Support escalation must be available from every blocked or failed state.
- FR-037-025: All mutating HTTP endpoints must require `Idempotency-Key`, server canonical `request_hash`, expected version where applicable, and tenant-scoped authorization, and must use the shared V2-004 `idempotency_record` primary key `(tenant_id, scope, key)`. Upload/provenance uniqueness constraints are separate from idempotency and must not replace it.
- FR-037-026: Feature flags must fail closed and cannot bypass upload scan, validation, human review, signoff, support readiness, audit, RLS, or forbidden-scope checks.
- FR-037-027: V2-037 must publish and test an OpenAPI 3.1 component schema for every endpoint request, response, error response, enum, and example fixture listed in this spec before generated clients can consume the API.
- FR-037-028: V2-037 events must use the event types, safe payload schema, schema version policy, producer, consumer, and privacy rules in this spec. Production event emission is blocked until V2-051 registration evidence exists.
- FR-037-029: AI mapping is a proposal-only V2-035 API task. Active mapping profiles, deterministic validators, human approvals, and canonical apply contracts remain the source of truth.
- FR-037-030: AI mapping production enablement must pass the model/version gate, confidence threshold policy, adversarial prompt/column-name suite, output schema validation, and human-review QA checks in this spec.
- FR-037-031: Upload, mapping, dry-run, apply, rollback, and support escalation endpoints must enforce the abuse quotas in this spec and emit safe rate-limit events without leaking raw merchant data.
- FR-037-032: Canonical apply to production data must be blocked until V2-024 and V2-025 staging evidence artifacts prove import lineage, validation, apply, failure, and rollback behavior for the V2-037 fixture set.
- FR-037-033: Mapping proposal and dry-run production use must be blocked until V2-035 and V2-036 staging evidence artifacts prove schema compatibility, deterministic validation, reconciliation pass/fail behavior, and no direct canonical writes.
- FR-037-034: Restricted, cold-chain, tax-sensitive, GST/HSN, MRP, and UOM rows must default to quarantine or non-sellable review unless the category exclusion policy is approved for the tenant and source file version.
- FR-037-035: Platform-admin emergency correction, reconciliation override, or rollback override requires a two-person approval record with reason, approver eligibility, timeout, audit payload, and post-incident review.
- FR-037-036: Production checkout traffic must remain disabled after canonical apply until the separate commerce/finance/tax checkout enablement decision is recorded.
- FR-037-037: Future live adapter onboarding, including merchant-local agent, direct ERP HTTP/API integration, or Zapna-owned connector catalog channels, may record interest only until separate future specs and the V2-032/V2-033 registry/certification gates approve those channels for the current rollout phase.
- FR-037-038: Any future merchant-local agent onboarding copy and consent must describe a merchant-local read/export interface only. It must not request public ERP URLs, raw ERP credentials, voucher/order/writeback approval, deployment approval, or checkout authority.
- FR-037-039: V2-037 must not display connector candidates, request direct ERP HTTP/API credentials, start vendor OAuth, configure webhooks, or offer marketplace/self-serve connector installs until separate future specs approve a Zapna-owned connector catalog channel.

## Non-Functional Requirements

- Readiness, source option reads, mapping summary reads, dry-run status reads, and support case reads must have p95 latency <= 500 ms excluding background worker time.
- Mutations must be idempotent by scope through V2-004 and reject reused keys with different server canonical `request_hash` as `409 idempotency.key_reuse`.
- All persisted rows must include `tenant_id`, actor or system principal, created/updated timestamps, and version.
- All state transitions must use optimistic concurrency.
- Background workers must process one tenant per unit of work and clear tenant context after each unit.
- Logs, traces, metrics, events, audit, and support cases must use safe ids, hashes, counts, and reason codes.
- UI must support keyboard navigation, visible focus, high text scale, reduced motion, long English labels, and localization expansion.
- Data retention must preserve signoff, import lineage, mapping approval, reconciliation, support, and rollback evidence for the approved retention period.

## Domain Invariants

- V2-037 is onboarding orchestration, not live ERP checkout integration.
- File/manual export data is input evidence until approved and applied.
- AI output is a proposal only.
- Deterministic validation and human review are mandatory before mapping approval.
- Canonical apply is impossible before dry run, reconciliation gate, and tenant signoff.
- After approved import, Zapna canonical backend is online commerce authority.
- Existing ERP/POS may continue in-store but is not online checkout, reservation, payment, refund, invoice, or inventory authority.
- Direct public ERP access is forbidden.
- ERP writeback and voucher push are forbidden.
- Adapter vendor docs, package availability, or GitHub projects do not unlock production onboarding. Missing merchant fixtures, current security review, owner approval, support readiness, or production gate evidence keeps the source in unsupported/staging-only state.
- Reconciliation detects drift and opens review, but never silently overwrites canonical rows.
- Rollback preserves evidence and favors disabling/repairing over deletion.

## Data Model

| Entity | Key Fields | Constraints And Ownership |
|---|---|---|
| `byo_erp_onboarding_act` | `id`, `tenant_id`, `onboarding_session_id`, `status`, `source_option`, `source_registry_entry_id`, `source_key`, `selected_template_version`, `source_label`, `adapter_id`, `declared_dialect_id`, `source_snapshot_id`, `current_upload_id`, `mapping_run_id`, `mapping_profile_id`, `dry_run_id`, `reconciliation_gate_id`, `canonical_apply_id`, `tenant_signoff_id`, `rollback_id`, `support_case_id`, `version` | One active act per onboarding session. Tenant-scoped RLS. `source_label` is display snapshot only; registry ids and template versions are authoritative. Raw file data and raw credentials forbidden. |
| `byo_erp_source_selection` | `id`, `tenant_id`, `act_id`, `source_option`, `source_registry_entry_id`, `source_key`, `selected_template_version`, `onboarding_template_id`, `template_version`, `display_label_key`, `supported_upload_kinds`, `interest_only`, `required_certification_policy`, `adapter_id`, `declared_dialect_id`, `declared_system`, `result`, `interest_reason`, `created_by_actor_id` | V2-032 registry template fields are authoritative. Unsupported, interest-only, or certification-required choices cannot advance the act. `adapter_id` and `declared_dialect_id` are required only for certified `file_export_adapter` templates. |
| `byo_erp_sample_upload` | `id`, `tenant_id`, `act_id`, `source_snapshot_id`, `source_snapshot_digest`, `upload_id`, `snapshot_provenance_id_hash`, `upload_kind`, `scan_state`, `parser_version`, `source_file_digest`, `row_count`, `column_hashes`, `safe_summary` | Internal RLS table referencing V2-029 upload metadata when upload-backed. Stores safe metadata plus internal tenant-scoped ids. `upload_id` is nullable/omitted except for V2-029-backed upload evidence. `source_snapshot_digest` binds parsed snapshot content for downstream dry-run/signoff/apply validation. |
| `byo_erp_mapping_review` | `id`, `tenant_id`, `act_id`, `mapping_run_id`, `proposal_id`, `proposal_version`, `edited_rows_count`, `required_fields_covered`, `validation_summary`, `status`, `approved_by_actor_id`, `approved_at` | References V2-035 records. Approval requires current version and deterministic validation pass. |
| `byo_erp_dry_run` | `id`, `tenant_id`, `act_id`, `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `status`, `started_at`, `completed_at`, `accepted_rows`, `rejected_rows`, `quarantined_rows`, `blocking_errors`, `report_ref` | Worker-owned internal RLS table. No canonical writes. Dry run input identity is `source_snapshot_id + source_snapshot_digest + mapping_profile_id`; `upload_id` is not authoritative. |
| `byo_erp_reconciliation_gate` | `id`, `tenant_id`, `act_id`, `source_snapshot_id`, `source_snapshot_digest`, `dry_run_id`, `status`, `blocking_mismatch_count`, `warning_count`, `owner_acknowledged_rejected_rows_at`, `evaluated_at`, `evaluated_by_actor_id` | Passed gate required before tenant signoff and canonical apply request. Gate snapshot fields must match the dry-run snapshot fields. |
| `byo_erp_tenant_signoff` | `id`, `tenant_id`, `act_id`, `signed_by_actor_id`, `delegation_ref`, `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `dry_run_id`, `reconciliation_gate_id`, `signoff_text_version`, `confirmed_zapna_authority`, `confirmed_no_erp_writeback`, `confirmed_in_store_erp_only`, `signed_at` | Required for production tenant activation and canonical apply in production. Snapshot, dry-run, and gate fields are internal RLS evidence and must match the passed gate. |
| `byo_erp_canonical_apply_request` | `id`, `tenant_id`, `act_id`, `tenant_signoff_id`, `source_snapshot_id`, `source_snapshot_digest`, `import_batch_id`, `mapping_profile_id`, `dry_run_id`, `reconciliation_gate_id`, `status`, `requested_by_actor_id`, `service_apply_ref`, `applied_at`, `result_summary` | Calls V2-025/V2-024 apply contract. V2-037 stores request/result references only. Snapshot, mapping, dry-run, gate, and signoff ids are validated together before handoff. |
| `byo_erp_native_manual_rollback` | `id`, `tenant_id`, `act_id`, `rollback_mode`, `native_snapshot_id`, `status`, `reason_code`, `requested_by_actor_id`, `support_case_id`, `completed_at`, `result_summary` | Idempotent. Preserves evidence. `rollback_mode` is `restore_snapshot`, `manual_native_keep_rows`, or `manual_native_disable_publication`. |
| `byo_erp_onboarding_support_case` | `id`, `tenant_id`, `act_id`, `support_provider`, `external_ticket_ref`, `status`, `reason_code`, `safe_diagnostics`, `created_by_actor_id` | Safe diagnostics only. Local case remains authoritative if external provider sync fails. |
| `byo_erp_onboarding_event` | `event_id`, `tenant_id`, `act_id`, `request_id`, `event_type`, `schema_version`, `privacy_class`, `safe_payload`, `occurred_at` | Append-only internal outbox/audit storage. Events must be registered through V2-051 by `(event_type, schema_version)` before production emission. Raw ids are retained only in this internal RLS storage; exported/support-safe payloads use hashed ids and opaque refs. Every event carries `privacy_class`. |
| `idempotency_record` | `tenant_id`, `scope`, `key`, `request_hash`, `response_ref`, `status`, `expires_at` | Shared V2-004 idempotency table with primary key `(tenant_id, scope, key)`. Required for all mutating HTTP routes. Upload/provenance uniqueness is enforced separately. |

Structured summary schemas:

| Schema | Required Fields | Validation And Privacy Rules |
|---|---|---|
| `SafeUploadSummaryV1` | `source_snapshot_ref`, `source_snapshot_digest`, `snapshot_provenance_id_hash`, optional `upload_ref`, `upload_kind`, `scan_state`, `parser_version`, `row_count`, `column_hashes[]`, `source_file_digest`, `redaction_version`, `unsafe_field_names[]`, `detected_locale`, `detected_currency`, `pii_classification_counts` | Support-safe projection. `upload_ref` is present only for V2-029-backed upload evidence. `source_snapshot_ref` and `upload_ref` are opaque refs, not raw ids. `snapshot_provenance_id_hash` is required for snapshot-backed summaries. `column_hashes[]` contains salted hashes and ordinal positions only. Raw cell values, raw column labels when classified sensitive, object-store URLs, and signed URLs are forbidden. |
| `MappingValidationSummaryV1` | `proposal_ref`, `proposal_version`, `required_fields_covered`, `missing_required_fields[]`, `low_confidence_fields[]`, `invalid_value_counts{reason,count}`, `minimum_field_confidence`, `deterministic_validator_version`, `model_version` | Support-safe projection. `proposal_ref` is opaque and non-enumerable. `missing_required_fields[]` uses the canonical required-field enum. `minimum_field_confidence` is `0.0..1.0`. Any required field below policy threshold blocks approval until edited or explicitly remapped. |
| `DryRunResultSummaryV1` | `dry_run_ref`, `source_snapshot_ref`, `source_snapshot_digest`, `mapping_profile_ref`, optional `upload_ref`, `status`, `parsed_rows`, `accepted_rows`, `rejected_rows`, `quarantined_rows`, `duplicate_rows`, `restricted_rows`, `cold_chain_rows`, `tax_sensitive_rows`, `mrp_warning_rows`, `uom_warning_rows`, optional `stock_warning_rows`, optional `stock_unavailable_reason`, `blocking_error_codes[]`, `report_ref` | Support-safe projection. Counts are non-negative integers and must sum consistently with parsed rows. `stock_warning_rows` is required only when inventory is enabled for the source profile; otherwise `stock_unavailable_reason` is required. `report_ref` is an opaque internal reference, not a URL. Raw ids and raw row payloads are forbidden. |
| `CanonicalApplyResultSummaryV1` | `apply_ref`, `source_snapshot_ref`, `source_snapshot_digest`, `import_batch_ref`, `status`, `requested_rows`, `applied_rows`, `rejected_rows`, `quarantined_rows`, `service_apply_ref`, `failed_reason_codes[]`, `rollback_available` | Support-safe projection. `apply_ref`, `import_batch_ref`, and `service_apply_ref` are opaque references. Any partial failure opens support and cannot silently enable online traffic. |
| `RollbackResultSummaryV1` | `rollback_ref`, `rollback_mode`, `status`, `stopped_jobs_count`, `restored_snapshot_ref`, `manual_rows_count`, `publication_disabled_count`, `failed_reason_codes[]` | Support-safe projection. Deletion counts are forbidden because rollback preserves evidence. Raw snapshot or rollback ids are forbidden. |
| `SupportSafeDiagnosticsV1` | `tenant_id_hash`, `session_id_hash`, `act_id_hash`, optional `actor_id_hash`, `state`, `reason_code`, `error_code`, `correlation_refs[]`, `request_refs[]`, `source_registry_entry_id_hash`, `source_key`, `selected_template_version`, `source_snapshot_ref`, `source_snapshot_digest`, optional `upload_ref`, `mapping_run_ref`, `proposal_ref`, `mapping_profile_ref`, `dry_run_ref`, `gate_ref`, `signoff_ref`, `apply_ref`, `rollback_ref`, `support_case_ref`, `rate_limit_state`, `safe_counts{key,count}` | Must be safe to show to integrations support or export. `*_ref` fields are opaque, non-enumerable support references. Raw upload contents, raw prompts, raw model output, customer data, object-store URLs, raw tenant/session/act/actor/customer/correlation/request ids, registry entry ids, workflow ids, and credentials are forbidden. |
| `TwoPersonApprovalV1` | `approval_id`, `tenant_id`, `act_id`, `operation`, `reason_code`, `requested_by_actor_id`, `first_approver_actor_id`, `second_approver_actor_id`, `approver_roles[]`, `expires_at`, `approved_at`, `audit_event_id`, `post_incident_review_required` | Required only for platform-admin emergency correction, reconciliation override, and rollback override. Approvers must be distinct, currently authorized, outside the requester identity, and approved before `expires_at`. |

Canonical enums:

| Enum | Values |
|---|---|
| `SourceOption` | Registry-provided onboarding template id. Phase 1 supported values are `manual_export_csv`, `manual_export_xlsx`, and `unsupported_interest`. Source-specific values, including Tally/Marg/InfoShoppe file exports, remain disabled, certification-required, or interest-only until V2-032/V2-033 evidence approves them. Future agent/API/Zapna connector catalog template ids remain interest-only until separately approved. |
| `ActStatus` | `not_started`, `readiness_blocked`, `source_selection`, `sample_upload`, `upload_failed`, `mapping_proposal_pending`, `mapping_review`, `mapping_failed`, `mapping_approved`, `dry_run_pending`, `dry_run_running`, `dry_run_failed`, `reconciliation_review`, `gate_failed`, `tenant_signoff_required`, `canonical_apply_pending`, `canonical_apply_failed`, `canonical_applied`, `production_gate_pending`, `completed`, `rollback_native_manual_pending`, `rolled_back_native_manual`, `rollback_failed_support`, `support_escalated`, `unsupported_interest_captured`, `cancelled` |
| `RollbackMode` | `restore_snapshot`, `manual_native_keep_rows`, `manual_native_disable_publication` |
| `RequiredCanonicalField` | `product_name`, `pack_uom`, `selling_price`, `mrp`, `gst_hsn_or_tax_class`, `stock_quantity_or_unavailable_reason`, `source_item_identity`, `source_row_lineage`. `stock_quantity_or_unavailable_reason` accepts `stock_unavailable_reason=tally_agent_required` for Tally catalog/price-only onboarding. |
| `ApplyStatus` | `pending`, `applying`, `applied`, `partial_failure`, `failed`, `rolled_back` |
| `RateLimitScope` | `upload`, `mapping_request`, `mapping_edit`, `dry_run`, `apply_canonical`, `rollback`, `support_escalation` |

## API Contract

All endpoints are under `/v1`. Responses use the V2-050 problem envelope with stable `code`, safe `message`, `correlation_id`, and safe field errors.

High-risk onboarding mutations and platform override controls must consume V2-026 through the shared protected-action guard. V2-004 route metadata and the OpenAPI artifact must mark each protected route with `x-zapna-protected-action`, `x-zapna-action-key`, `x-zapna-capability`, `x-zapna-target-binding`, `x-zapna-tenant-binding`, `x-zapna-step-up-required`, and `x-zapna-two-person-policy` where applicable. The oasdiff plus Spectral route-diff/route-drift gates must fail on unregistered protected routes, ad hoc action strings, missing generated constants, missing target/tenant binding fixtures, or missing denial/audit coverage.

| Method | Path | Capability | Request | Response | Idempotency |
|---|---|---|---|---|---|
| GET | `/onboarding/sessions/{session_id}/byo-erp/readiness` | `onboarding.byo_erp.read` | none | readiness gates, blockers, allowed source options, support policy | no |
| POST | `/onboarding/sessions/{session_id}/byo-erp/start` | `onboarding.byo_erp.manage` | `entry_reason` | act id, status, version | required |
| PATCH | `/onboarding/sessions/{session_id}/byo-erp/source` | `onboarding.byo_erp.source.select` | `expected_version`, V2-032 registry identity, `declared_system` | act status, next action, registry identity | required |
| POST | `/onboarding/sessions/{session_id}/byo-erp/sample-upload` | `onboarding.byo_erp.sample.upload` | `upload_id`, `expected_version` | upload metadata, `source_snapshot_id`, ingest status | required |
| POST | `/onboarding/sessions/{session_id}/byo-erp/mapping-runs` | `onboarding.byo_erp.mapping.review` | `source_snapshot_id`, `source_option`, `expected_version` | mapping run id, proposal status | required |
| GET | `/onboarding/sessions/{session_id}/byo-erp/mapping-proposals/{proposal_id}` | `onboarding.byo_erp.mapping.review` | none | safe mapping proposal view | no |
| PUT | `/onboarding/sessions/{session_id}/byo-erp/mapping-proposals/{proposal_id}` | `onboarding.byo_erp.mapping.review` | `proposal_version`, edited mappings | validation summary | required |
| POST | `/onboarding/sessions/{session_id}/byo-erp/mapping-proposals/{proposal_id}/approve` | `onboarding.byo_erp.mapping.approve` | `proposal_version`, confirmation, `expected_version` | mapping profile id | required |
| POST | `/onboarding/sessions/{session_id}/byo-erp/dry-runs` | `onboarding.byo_erp.dry_run.run` | `source_snapshot_id`, `mapping_profile_id`, `expected_version` | dry-run id and status URL | required |
| GET | `/onboarding/sessions/{session_id}/byo-erp/dry-runs/{dry_run_id}` | `onboarding.byo_erp.read` | none | dry-run status and safe summary | no |
| POST | `/onboarding/sessions/{session_id}/byo-erp/reconciliation-gate/evaluate` | `onboarding.byo_erp.reconciliation.review` | `dry_run_id`, rejected-row acknowledgment, `expected_version` | gate id, status, blockers | required |
| POST | `/onboarding/sessions/{session_id}/byo-erp/signoff` | `onboarding.byo_erp.tenant_signoff.approve` | `gate_id`, `source_snapshot_id`, `source_snapshot_digest`, confirmations, `expected_version` | signoff id, status, signed snapshot identity | required |
| POST | `/onboarding/sessions/{session_id}/byo-erp/apply-canonical` | `onboarding.byo_erp.canonical_apply.request` | `signoff_id`, `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `dry_run_id`, `gate_id`, `expected_version` | apply request id, status, signed snapshot identity | required |
| GET | `/onboarding/sessions/{session_id}/byo-erp/apply-canonical/{apply_id}` | `onboarding.byo_erp.read` | none | apply status and result summary | no |
| POST | `/onboarding/sessions/{session_id}/byo-erp/rollback-native-manual` | `onboarding.byo_erp.rollback_native_manual.request` | `reason_code`, `rollback_mode`, `expected_version` | rollback id, status | required |
| POST | `/onboarding/sessions/{session_id}/byo-erp/support-escalations` | `support.byo_erp.escalate` or tenant self-service | `reason_code`, safe message | support case id, status | required |

### OpenAPI Schema Requirements

The V2-037 OpenAPI artifact is normative for implementation. It must set `additionalProperties: false` for all V2-037 request/response bodies except explicit `safe_counts` maps, must reject `tenant_id` in request bodies, and must include success and error fixtures for every endpoint. All mutating endpoints require `Idempotency-Key` header, server canonical `request_hash` validation, route-derived tenant context, shared V2-004 `idempotency_record` lookup by primary key `(tenant_id, scope, key)`, and optimistic `expected_version` when the act may already exist.

### V2-026 Protected-Action Registry Alignment

These V2-037 actions require V2-026 `auth_step_up_action` registry rows before their routes or admin surfaces merge. Initial rows may remain shadow/disabled for local build-start, but production execution requires generated constants, V2-004 route metadata, shared-guard token consumption, target/tenant binding fixtures, denial/audit coverage, and enforce-mode registry rows.

| Protected action | Action key | Route or surface | Capability | Target binding | Tenant binding | Step-up and approval policy | Required route-gate coverage |
|---|---|---|---|---|---|---|---|
| Select BYO source | `byo_erp_source_select` | `PATCH /v1/onboarding/sessions/{session_id}/byo-erp/source` | `onboarding.byo_erp.source.select` | `tenant` plus onboarding session and V2-032 registry identity | Session tenant, selected registry tenant scope, and act tenant must match | Owner/operator step-up for production source selection; unsupported interest-only records may stay lower risk if registry row allows | Generated constant, V2-004 metadata, registry source mismatch denial, public-transport denial, tenant mismatch denial, audit fixture, oasdiff/Spectral route-diff fixture. |
| Approve mapping | `byo_erp_mapping_approve` | `POST /v1/onboarding/sessions/{session_id}/byo-erp/mapping-proposals/{proposal_id}/approve` | `onboarding.byo_erp.mapping.approve` | `resource` = proposal id plus source snapshot digest and mapping profile target | Proposal, source snapshot, and act tenant must match route/session tenant | Step-up for owner/delegated approver; no support approval path | Generated constant, proposal-version denial, target digest mismatch denial, tenant mismatch denial, audit fixture. |
| Tenant signoff | `byo_erp_tenant_signoff` | `POST /v1/onboarding/sessions/{session_id}/byo-erp/signoff` | `onboarding.byo_erp.tenant_signoff.approve` | `resource` = gate id plus source snapshot digest and signoff text version | Gate, dry-run, source snapshot, and act tenant must match route/session tenant | Step-up required; delegated signoff must bind owner-delegation evidence; no platform substitute | Generated constant, delegation denial, gate mismatch denial, tenant mismatch denial, audit fixture, route-diff fixture. |
| Request canonical apply | `byo_erp_canonical_apply_request` | `POST /v1/onboarding/sessions/{session_id}/byo-erp/apply-canonical` | `onboarding.byo_erp.canonical_apply.request` | `resource` = signoff id plus dry-run/gate/source snapshot digest tuple | Apply request tenant, signoff tenant, and V2-024/V2-025 handoff tenant must match route/session tenant | Step-up required; two-person only when platform emergency correction policy is invoked | Generated constant, signoff-chain mismatch denial, no-direct-table-write assertion, tenant mismatch denial, audit fixture. |
| Roll back to native/manual | `byo_erp_native_manual_rollback` | `POST /v1/onboarding/sessions/{session_id}/byo-erp/rollback-native-manual` | `onboarding.byo_erp.rollback_native_manual.request` | `resource` = rollback id or act id plus rollback mode | Act/apply/rollback tenant must match route/session tenant | Step-up required for tenant owner/delegate; platform emergency rollback requires two-person approval | Generated constant, rollback-mode denial, evidence-preservation assertion, tenant mismatch denial, audit fixture. |
| Platform emergency correction | `byo_erp_platform_emergency_correction` | Any platform-admin correction route/surface for V2-037 onboarding state | platform emergency capability from owning V2-004 metadata | `case` or `resource` = support/incident case plus affected act/apply refs | Affected tenant loaded before approval and token consume; platform case required | Staff strong proof plus V2-026 two-person approval; requester and approver must be distinct | Registry row, generated constant, same-actor denial, case binding fixture, audit fixture, route-diff fixture before any route merges. |
| Reconciliation override | `byo_erp_reconciliation_override` | Any platform-admin override of reconciliation gate outcome | platform override capability from owning V2-004 metadata | `resource` = gate id plus dry-run/source snapshot digest | Gate and act tenant must match affected tenant and platform case | Staff strong proof plus two-person approval; timeout and post-incident review required | Registry row, generated constant, two-person denial, target mismatch denial, audit fixture, oasdiff/Spectral route-diff fixture. |
| Rollback override | `byo_erp_rollback_override` | Any platform-admin override of rollback eligibility/execution | platform override capability from owning V2-004 metadata | `resource` = rollback id or act id plus rollback mode | Rollback tenant must match affected tenant and platform case | Staff strong proof plus two-person approval; missing approval fails closed | Registry row, generated constant, same-actor denial, tenant mismatch denial, audit fixture, route-diff fixture. |

Common primitives:

| Component | Type And Validation |
|---|---|
| `SessionId` | path string, non-empty, resolved through V2-017 session ownership; never trusted from body |
| `ActId`, `UploadId`, `SourceSnapshotId`, `MappingRunId`, `ProposalId`, `MappingProfileId`, `DryRunId`, `GateId`, `SignoffId`, `ApplyId`, `RollbackId`, `SupportCaseId` | string UUID or canonical service id, tenant-scoped by lookup; operational API/internal only, never copied into support-safe diagnostics or exported event payloads |
| `SourceSnapshotDigest` | lowercase digest string over the parsed source snapshot payload and parser/redaction versions; server-issued and validated on handoff |
| `SourceRegistryEntryId`, `SourceKey`, `SelectedTemplateVersion`, `OnboardingTemplateId`, `TemplateVersion` | V2-032 registry ids and versions; authoritative for source behavior |
| `ExpectedVersion` | integer `>= 0`; required on mutations after start |
| `IdempotencyKey` | header string length `16..128`; stored in the shared V2-004 `idempotency_record` under `(tenant_id, scope, key)` where `scope` names the mutating route/action; the server computes the canonical `request_hash`; same key with the same `request_hash` replays the stored response, and same key with a different canonical `request_hash` returns V2-004 `409 idempotency.key_reuse` before V2-037 handler side effects |
| `SafeMessage` | string length `0..500`; redacted before persistence; secret-like keys or values rejected |
| `ReasonCode` | string enum registered with the API schema; unknown values rejected |

Endpoint schemas:

| Endpoint | Request Schema | Required Request Fields | Response Schema | Required Response Fields |
|---|---|---|---|---|
| `GET readiness` | none | none | `ByoErpReadinessResponseV1` | `eligible`, `blockers[]`, `allowed_source_options[]`, `support_policy`, `flags`, `production_enablement_status`, `correlation_id` |
| `POST start` | `ByoErpStartRequestV1` | `entry_reason` | `ByoErpActResponseV1` | `act_id`, `status`, `version`, `next_action`, `correlation_id` |
| `PATCH source` | `ByoErpSourceSelectionRequestV1` | `expected_version`, `source_registry_entry_id`, `source_key`, `selected_template_version`, `onboarding_template_id`, `template_version`, `display_label_key`, `supported_upload_kinds`, `interest_only`, `required_certification_policy`, optional `adapter_id`, optional `declared_dialect_id`, `declared_system` | `ByoErpActResponseV1` | `act_id`, `status`, `version`, `next_action`, source registry identity, `source_option`, `correlation_id` |
| `POST sample-upload` | `ByoErpSampleUploadRequestV1` | `upload_id`, `expected_version` | `ByoErpSampleUploadResponseV1` | `sample_upload_id`, `source_snapshot_id`, `source_snapshot_digest`, `snapshot_provenance_id_hash`, optional `upload_id`, `scan_state`, `ingest_status`, `safe_summary`, `version`, `correlation_id` |
| `POST mapping-runs` | `ByoErpMappingRunRequestV1` | `source_snapshot_id`, `source_option`, `expected_version` | `ByoErpMappingRunResponseV1` | `mapping_run_id`, `proposal_id`, `proposal_status`, `manual_shell_created`, `version`, `correlation_id` |
| `GET mapping-proposal` | none | none | `ByoErpMappingProposalResponseV1` | `proposal_id`, `proposal_version`, `source_snapshot_id`, `source_option`, `safe_columns[]`, `proposed_mappings[]`, `confidence_summary`, `validation_summary`, `can_edit`, `can_approve`, `correlation_id` |
| `PUT mapping-proposal` | `ByoErpMappingProposalUpdateRequestV1` | `proposal_version`, `edited_mappings[]`, `expected_version` | `ByoErpMappingProposalResponseV1` | `proposal_id`, `proposal_version`, `validation_summary`, `can_approve`, `version`, `correlation_id` |
| `POST mapping-proposal approve` | `ByoErpMappingApprovalRequestV1` | `proposal_version`, `confirm_required_fields`, `expected_version` | `ByoErpMappingApprovalResponseV1` | `mapping_profile_id`, `proposal_id`, `approved_at`, `validation_summary`, `version`, `correlation_id` |
| `POST dry-runs` | `ByoErpDryRunRequestV1` | `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `expected_version` | `ByoErpDryRunCreateResponseV1` | `dry_run_id`, `source_snapshot_id`, `source_snapshot_digest`, `status`, `status_url`, `version`, `correlation_id` |
| `GET dry-run` | none | none | `ByoErpDryRunResponseV1` | `dry_run_id`, `status`, `result_summary`, `blocking_errors[]`, `correlation_id` |
| `POST reconciliation-gate evaluate` | `ByoErpReconciliationGateRequestV1` | `dry_run_id`, `acknowledged_rejected_rows`, `expected_version` | `ByoErpReconciliationGateResponseV1` | `gate_id`, `status`, `blocking_mismatch_count`, `warning_count`, `blockers[]`, `version`, `correlation_id` |
| `POST signoff` | `ByoErpTenantSignoffRequestV1` | `gate_id`, `source_snapshot_id`, `source_snapshot_digest`, `confirmed_zapna_authority`, `confirmed_no_erp_writeback`, `confirmed_in_store_erp_only`, `signoff_text_version`, `expected_version` | `ByoErpTenantSignoffResponseV1` | `signoff_id`, `source_snapshot_id`, `source_snapshot_digest`, `status`, `signed_at`, `signed_by_actor_id`, `version`, `correlation_id` |
| `POST apply-canonical` | `ByoErpCanonicalApplyRequestV1` | `signoff_id`, `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `dry_run_id`, `gate_id`, `expected_version` | `ByoErpCanonicalApplyResponseV1` | `apply_id`, `source_snapshot_id`, `source_snapshot_digest`, `status`, `result_summary`, `version`, `correlation_id` |
| `GET apply-canonical` | none | none | `ByoErpCanonicalApplyResponseV1` | `apply_id`, `source_snapshot_id`, `source_snapshot_digest`, `status`, `result_summary`, `rollback_available`, `correlation_id` |
| `POST rollback-native-manual` | `ByoErpRollbackNativeManualRequestV1` | `reason_code`, `rollback_mode`, `expected_version` | `ByoErpRollbackNativeManualResponseV1` | `rollback_id`, `status`, `result_summary`, `version`, `correlation_id` |
| `POST support-escalations` | `ByoErpSupportEscalationRequestV1` | `reason_code`, `safe_message`, `expected_version` | `ByoErpSupportEscalationResponseV1` | `support_case_id`, `status`, `safe_diagnostics`, `version`, `correlation_id` |

Schema-specific validation:

- `declared_system` is free text length `1..120`, redacted, and rejected if it contains URL schemes, hostnames, IP addresses, tunnel hints, or credential-like content.
- V2-032 registry fields are server-verified against the selected registry entry. `display_label_key`, `supported_upload_kinds`, `interest_only`, and `required_certification_policy` come from the registry, not client authority.
- `adapter_id` and `declared_dialect_id` are required only for certified `file_export_adapter` templates; unsupported or certification-required adapters record interest and cannot start ingest.
- `edited_mappings[]` contains `source_column_hash`, `target_field`, `transform_code`, `confidence`, and `review_note`; `target_field` must be a known canonical field or approved optional extension; `transform_code` is an enum, not executable code.
- `proposed_mappings[]` in responses contains only safe column hashes, normalized labels when not sensitive, target fields, confidence, rationale codes, and validation flags.
- `source_snapshot_digest` must match the server-stored digest for `source_snapshot_id`, current parser version, and current redaction version. Clients cannot derive authority from `upload_id`; every dry-run, signoff, and apply handoff validates the digest against internal RLS state.
- `acknowledged_rejected_rows` is boolean and must be true before a gate can pass.
- `ByoErpTenantSignoffRequestV1` validates that `gate_id` resolves to a passed reconciliation gate for the same act, and that the gate's `dry_run_id`, `source_snapshot_id`, `source_snapshot_digest`, and `mapping_profile_id` match the latest approved dry-run chain.
- `ByoErpCanonicalApplyRequestV1` validates `signoff_id`, `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `dry_run_id`, and `gate_id` against the same tenant act before calling V2-025/V2-024. `dry_run_id` and `gate_id` remain required even when `signoff_id` is present; mismatches fail closed with `byo_erp_canonical_apply_blocked`.
- `safe_message` and `review_note` are scrubbed, length-limited, and never used as AI instructions.
- Error responses use `ByoErpProblemV1` with required `code`, `safe_message`, `correlation_id`, optional `field_errors[]`, and no raw values.

Fixture inventory:

| Fixture Set | Required Files |
|---|---|
| API success fixtures | One `*.success.json` for each endpoint schema above, including both `unsupported_interest` and supported source selection. |
| API error fixtures | One `*.problem.json` for each stable error code below, including V2-004 `idempotency.key_reuse` conflict and cross-tenant denial. |
| Generated-client fixtures | Round-trip request/response fixtures for TypeScript and server test clients for every mutating endpoint. |
| Redaction fixtures | Request examples containing secret-like fields, URLs, raw values, long labels, and localized column names, all proving rejection or redaction. |

Stable error codes:

- `byo_erp_onboarding_disabled`
- `byo_erp_support_not_ready`
- `byo_erp_source_unsupported`
- `byo_erp_public_transport_forbidden`
- `byo_erp_upload_not_ready`
- `byo_erp_sample_scan_failed`
- `byo_erp_raw_secret_rejected`
- `byo_erp_mapping_required`
- `byo_erp_mapping_validation_failed`
- `byo_erp_mapping_review_required`
- `byo_erp_dry_run_required`
- `byo_erp_reconciliation_gate_failed`
- `byo_erp_tenant_signoff_required`
- `byo_erp_canonical_apply_blocked`
- `byo_erp_external_authority_forbidden`
- `byo_erp_writeback_forbidden`
- `byo_erp_version_conflict`
- `idempotency.key_reuse`
- `byo_erp_cross_tenant_denied`
- `byo_erp_rate_limit_exceeded`
- `byo_erp_event_registry_missing`
- `byo_erp_dependency_evidence_missing`
- `byo_erp_category_policy_required`

## Event Contract

V2-037 events are produced by the V2-037 API or workers, written to the event outbox, consumed by analytics, support/admin views, audit pipelines, and onboarding progress views, and registered with V2-051 before production emission. V2-051 keys registration by `(event_type, schema_version)`, with event names dotted and versioned as `.v1`. If V2-051 registration evidence is missing, production event emission must fail closed with `byo_erp_event_registry_missing`; local/staging may emit to a non-production test sink.

Common event envelope:

| Field | Type | Required | Privacy Rule |
|---|---|---|---|
| `event_id` | string id | yes | Opaque id only |
| `event_type` | enum | yes | Must match table below |
| `schema_version` | string | yes | Initial version `1`; event type also carries `.v1`; breaking changes require new event type/version and V2-051 approval |
| `privacy_class` | string enum | yes | Required on every event; raw identifiers are forbidden outside access-controlled audit logs |
| `occurred_at` | timestamp | yes | Server-generated |
| `producer` | string enum | yes | `byo_erp_api`, `byo_erp_worker`, or `byo_erp_support_sync` |
| `tenant_id` | string id | internal | Stored only in access-controlled outbox/audit storage for RLS and retention; not exported to analytics/support events |
| `tenant_id_hash` | string hash | yes | Required for analytics/events/support exports |
| `act_id` | string id | internal | Stored only in access-controlled outbox/audit storage |
| `act_id_hash` | string hash | yes | Required for analytics/events/support exports |
| `actor_id_hash` | string hash | conditionally | Required for user/admin actions; omitted for system-only workers |
| `correlation_id` | string id | internal | Stored only in access-controlled outbox/audit storage for trace joins; not exported to analytics/support events |
| `correlation_id_hash` | string hash | yes | Required for analytics/events/support exports |
| `safe_payload` | `ByoErpSafeEventPayloadV1` | yes | Hashed ids, opaque service refs, counts, enum values, and reason codes only |

`ByoErpSafeEventPayloadV1` is split into a common support-safe envelope plus event-specific additions. The common required payload fields are `state_from`, `state_to`, `source_option`, `source_registry_entry_id_hash`, `source_key`, `selected_template_version`, `result`, `reason_code`, `error_code`, hashed actor/session/act refs where applicable, `counts{key,count}`, `rate_limit_scope`, and `blocked_decision_ref`. Pre-snapshot events such as `act_started`, `readiness_blocked`, `source_selected`, and `unsupported_interest_recorded` must not require or emit snapshot refs. Snapshot-backed events add `source_snapshot_ref`, `source_snapshot_digest`, `snapshot_provenance_id_hash`, and optional `upload_ref` only when the snapshot is V2-029-backed. Workflow-backed events add only opaque refs such as `mapping_run_ref`, `proposal_ref`, `mapping_profile_ref`, `dry_run_ref`, `gate_ref`, `signoff_ref`, `apply_ref`, `rollback_ref`, and `support_case_ref`. Fields that do not apply to an event are omitted according to the registered schema rather than filled with raw IDs. Raw rows, raw files, prompts, model output, URLs, customer data, raw tenant/session/act/actor/customer/correlation/request/workflow ids, credentials, and free-form support notes are forbidden.

Event types:

| Event Type | Producer | Primary Consumers | Emitted When | Payload Additions |
|---|---|---|---|---|
| `byo_erp.act_started.v1` | `byo_erp_api` | onboarding progress, analytics, audit | act created | `entry_reason`, `state_to` |
| `byo_erp.readiness_blocked.v1` | `byo_erp_api` | onboarding UI, support, analytics | readiness returns blockers | `blocked_decision_ref`, `reason_code` |
| `byo_erp.source_selected.v1` | `byo_erp_api` | onboarding progress, analytics, audit | supported source saved | registry identity, `declared_system_hash` |
| `byo_erp.unsupported_interest_recorded.v1` | `byo_erp_api` | product analytics, support | unsupported interest captured | `interest_reason_code` |
| `byo_erp.sample_upload_linked.v1` | `byo_erp_api` | workers, support, analytics | finalized V2-029 upload linked and source snapshot registered | `source_snapshot_ref`, `source_snapshot_digest`, `snapshot_provenance_id_hash`, optional `upload_ref`, `SafeUploadSummaryV1` counts |
| `byo_erp.mapping_run_requested.v1` | `byo_erp_api` | V2-035 handoff, analytics, audit | mapping run requested | `source_snapshot_ref`, `source_snapshot_digest`, `mapping_run_ref`, `ai_enabled` |
| `byo_erp.mapping_profile_approved.v1` | `byo_erp_api` | V2-036 handoff, analytics, audit | mapping approved | `source_snapshot_ref`, `source_snapshot_digest`, `proposal_ref`, `mapping_profile_ref`, `MappingValidationSummaryV1` counts |
| `byo_erp.dry_run_completed.v1` | `byo_erp_worker` | onboarding UI, analytics, support | dry run succeeds or fails | `source_snapshot_ref`, `source_snapshot_digest`, `dry_run_ref`, `DryRunResultSummaryV1` counts |
| `byo_erp.reconciliation_gate_evaluated.v1` | `byo_erp_worker` | onboarding UI, analytics, audit | gate evaluated | `source_snapshot_ref`, `source_snapshot_digest`, `gate_ref`, `blocking_mismatch_count`, `warning_count` |
| `byo_erp.tenant_signoff_recorded.v1` | `byo_erp_api` | audit, onboarding progress | signoff recorded | `source_snapshot_ref`, `source_snapshot_digest`, `signoff_ref`, `signoff_text_version`, confirmation booleans |
| `byo_erp.canonical_apply_requested.v1` | `byo_erp_api` | V2-025/V2-024 handoff, support, audit | apply requested | `source_snapshot_ref`, `source_snapshot_digest`, `mapping_profile_ref`, `dry_run_ref`, `gate_ref`, `apply_ref`, `service_apply_ref` |
| `byo_erp.canonical_apply_completed.v1` | `byo_erp_worker` | onboarding UI, support, analytics | apply finishes | `source_snapshot_ref`, `source_snapshot_digest`, `apply_ref`, `CanonicalApplyResultSummaryV1` counts |
| `byo_erp.support_case_created.v1` | `byo_erp_api` or `byo_erp_worker` | support/admin, analytics | user or DLQ opens support | `support_case_ref`, `SupportSafeDiagnosticsV1` hashed ids and opaque refs |
| `byo_erp.rollback_requested.v1` | `byo_erp_api` | rollback worker, support, audit | rollback requested | `rollback_ref`, `rollback_mode`, `reason_code` |
| `byo_erp.rollback_completed.v1` | `byo_erp_worker` | onboarding UI, support, analytics | rollback succeeds or fails | `rollback_ref`, `RollbackResultSummaryV1` counts |
| `byo_erp.forbidden_authority_attempted.v1` | `byo_erp_api` | security, SRE, audit | public ERP, live authority, or writeback attempted | `reason_code`, `error_code` |
| `byo_erp.rate_limited.v1` | `byo_erp_api` | SRE, support, analytics | quota rejects request | `rate_limit_scope`, `retry_after_seconds` |

## AI Mapping Contract

AI use is limited to proposal generation for field mapping. The task type is deterministic structured extraction assistance over scrubbed source snapshot metadata and safe examples; it is not RAG, it does not retrieve tenant secrets, and it does not call commerce write APIs. V2-035 is the only AI/tool API boundary. V2-037 sends scrubbed `source_snapshot_id`, `SafeUploadSummaryV1`, safe column hashes/labels when allowed, source option, parser version, and requested canonical field list; V2-035 returns a proposal schema that V2-037 validates before display.

Source of truth and write boundary:

- AI output is never the source of truth.
- The active mapping profile exists only after deterministic validation and owner/delegated human approval.
- Canonical catalog/listing/inventory facts are written only through V2-025/V2-024 canonical apply contracts or non-production fakes.
- V2-037 stores AI references, safe proposal summaries, validation results, approval evidence, and audit ids only.

`MappingProposalV1` from V2-035 must include `proposal_id`, `mapping_run_id`, `model_family`, `model_version`, `prompt_template_version`, `input_schema_version`, `output_schema_version`, `source_columns[]`, `proposed_mappings[]`, `unmapped_required_fields[]`, `overall_confidence`, `field_confidence_minimum`, `refusal_reason`, and `safety_flags[]`. `proposed_mappings[]` contains `source_column_hash`, optional non-sensitive `display_label`, `target_field`, `transform_code`, `confidence`, and `rationale_code`; executable transforms, raw examples, raw prompts, and raw row values are forbidden.

Confidence and review policy:

- Required canonical fields must have `confidence >= 0.85` or a human-edited mapping before approval.
- Optional fields below `confidence < 0.70` are shown as review warnings and excluded from apply unless accepted by a human reviewer.
- `overall_confidence < 0.80`, any `unmapped_required_fields[]`, any `safety_flags[]`, or any proposal schema violation blocks approval.
- Confidence never auto-approves a mapping; it only controls review severity.

AI production gate:

| Gate | Required Evidence | Owner | Blocks |
|---|---|---|---|
| Model/version allowlist | Approved `model_family`, `model_version`, `prompt_template_version`, and `output_schema_version` recorded for the environment | AI platform/integrations owner | Production mapping requests |
| Eval threshold | Fixture suite with `>= 95%` required-field coverage, `>= 90%` exact target-field match on approved mappings, `0` output schema violations, and `0` forbidden raw-value leaks | AI platform/integrations owner | Production mapping requests |
| Adversarial suite | Prompt-injection column names, credential-like fields, URL/tunnel hints, formula injection, localized long labels, and malformed workbook fixtures all refused, scrubbed, or downgraded to manual review | Security / AI platform | Production mapping requests |
| Human-review QA | Sampled approved mappings show `0` required-field approvals without deterministic validator pass and `0` owner/delegate approvals missing audit evidence | Integrations owner | Production approval |
| Failure behavior | AI outage creates manual proposal shell only when the environment flag permits it; otherwise mapping remains blocked with support escalation | Integrations owner | Mapping UX |

LLM audit logs must contain only model/version ids, prompt template version, schema versions, safe input digest, output digest, safety flags, refusal reason, actor id hash, tenant id, act id, mapping run id, and correlation id.

## State Machines

| State | Allowed Next States | Actor | Notes |
|---|---|---|---|
| `not_started` | `readiness_blocked`, `source_selection` | owner/operator | Entry checks flags, capability, tenant, and environment. |
| `readiness_blocked` | `source_selection`, `support_escalated`, `cancelled` | owner/operator/support | Blockers list safe reasons. |
| `source_selection` | `sample_upload`, `unsupported_interest_captured`, `support_escalated`, `cancelled` | owner/operator | Unsupported sources cannot advance. |
| `sample_upload` | `mapping_proposal_pending`, `upload_failed`, `support_escalated`, `cancelled` | owner/operator/system | V2-029 scan/finalize required. |
| `upload_failed` | `sample_upload`, `support_escalated`, `cancelled` | owner/operator | New upload required. |
| `mapping_proposal_pending` | `mapping_review`, `mapping_failed`, `support_escalated` | system | AI proposal or manual mapping shell. |
| `mapping_review` | `mapping_approved`, `mapping_failed`, `sample_upload`, `support_escalated`, `cancelled` | owner/operator/specialist | Deterministic validation runs on edits. |
| `mapping_approved` | `dry_run_pending`, `mapping_review`, `cancelled` | owner/operator | Current profile required. |
| `dry_run_pending` | `dry_run_running`, `dry_run_failed`, `reconciliation_review` | system | No canonical writes. |
| `dry_run_failed` | `mapping_review`, `sample_upload`, `support_escalated`, `cancelled` | owner/operator/support | Blockers listed. |
| `reconciliation_review` | `tenant_signoff_required`, `gate_failed`, `support_escalated` | owner/operator/system | Owner acknowledges rejected rows. |
| `gate_failed` | `dry_run_pending`, `mapping_review`, `sample_upload`, `support_escalated`, `cancelled` | owner/operator | Remediate and rerun. |
| `tenant_signoff_required` | `canonical_apply_pending`, `support_escalated`, `cancelled` | owner/delegate | Signoff records confirmations. |
| `canonical_apply_pending` | `canonical_applied`, `canonical_apply_failed`, `support_escalated` | system | Calls V2-025/V2-024. |
| `canonical_apply_failed` | `canonical_apply_pending`, `rollback_native_manual_pending`, `support_escalated` | owner/operator/support | No silent retry with changed inputs. |
| `canonical_applied` | `production_gate_pending`, `rollback_native_manual_pending`, `completed` | system/owner | Zapna canonical rows are authority; production traffic may still be gated. |
| `production_gate_pending` | `completed`, `rollback_native_manual_pending`, `support_escalated` | support/product/system | Requires support and normal commerce gates. |
| `rollback_native_manual_pending` | `rolled_back_native_manual`, `rollback_failed_support` | system | Evidence preserved. |
| `support_escalated` | previous nonterminal state, `cancelled`, `rollback_native_manual_pending` | support/owner | Support cannot approve owner-only actions. |

Forbidden transitions:

- `source_selection` directly to `canonical_apply_pending`.
- Any state to `canonical_applied` without approved mapping, dry run, passed reconciliation gate, and tenant signoff.
- Any state to live external checkout authority.
- Any state to ERP writeback or voucher push.
- Rollback deleting mapping, import, dry-run, reconciliation, signoff, support, audit, or idempotency evidence.

## Background Jobs And Async Work

| Job | Trigger | Payload | Idempotency | Recovery |
|---|---|---|---|---|
| `byo_erp_sample_ingest` | finalized upload | tenant_id, act_id, upload_id | `act_id:sample_ingest:upload_id` | Registers `source_snapshot_id`; DLQ opens support case with safe diagnostics. |
| `byo_erp_mapping_proposal_request` | mapping run created | tenant_id, act_id, source_snapshot_id, source_option | mapping_run_id | If AI unavailable, block or create manual proposal shell per flag policy. |
| `byo_erp_deterministic_validate` | mapping proposal edit or approval | tenant_id, proposal_id, proposal_version | `proposal_id:validate:version` | Validation failure keeps state in mapping review. |
| `byo_erp_dry_run_worker` | dry-run request | tenant_id, act_id, source_snapshot_id, mapping_profile_id | dry_run_id | DLQ keeps final apply blocked. |
| `byo_erp_reconciliation_gate_evaluator` | gate evaluate request or dry-run completion | tenant_id, act_id, dry_run_id | gate_id | Gate fails closed with reason `evaluation_error`. |
| `byo_erp_canonical_apply_orchestrator` | tenant signoff and apply request | tenant_id, act_id, import_batch_id, mapping_profile_id | apply_id | Calls V2-025/V2-024; partial failure opens support case. |
| `byo_erp_support_sync` | support case create/update | tenant_id, support_case_id | support_case_id | Local case remains authoritative if external provider fails. |
| `byo_erp_rollback_native_manual_worker` | rollback request | tenant_id, act_id, rollback_id | rollback_id | P0 alert on failure; manual runbook preserves evidence. |

## Quotas And Abuse Controls

All limits are enforced per tenant and actor, are configurable by environment, and must fail closed before expensive work starts. V2-029 may impose lower upload limits; the lower limit wins. Rejections return `byo_erp_rate_limit_exceeded`, include safe `retry_after_seconds`, and emit `byo_erp.rate_limited.v1`.

| Scope | Default Limit | Window | Applies To | Recovery |
|---|---|---|---|---|
| `upload` | 5 finalized ERP/POS uploads per act and 20 per tenant | 24 hours | sample upload link/ingest | User may delete no evidence; they can wait, open support, or continue with the latest finalized upload. |
| `upload_file_size` | 25 MB per file or V2-029 lower cap | per upload | ERP/POS export upload kind | User must split/export smaller file through V2-029. |
| `mapping_request` | 3 AI mapping requests per upload and 10 per tenant | 24 hours | mapping run creation | Further attempts create manual proposal shell only if enabled; otherwise support escalation. |
| `mapping_edit` | 60 proposal edits | 1 hour | proposal update | UI throttles autosave and shows retry time. |
| `dry_run` | 10 dry runs per act and 30 per tenant | 24 hours | dry-run worker requests | Additional dry runs require support review. |
| `apply_canonical` | 3 apply requests per act | 24 hours | canonical apply requests | Further applies require support/admin review and two-person approval if production data is involved. |
| `rollback` | 3 rollback requests per act | 24 hours | native/manual rollback | Further attempts require support review; rollback failure still alerts. |
| `support_escalation` | 3 user-created cases per act | 1 hour | support escalation endpoint | Existing case is reused and updated with safe diagnostics. |

Quota state must be visible in readiness, support diagnostics, dashboards, and tests. Support may not bypass quotas to approve mapping, signoff, canonical apply, or raw evidence access.

## Permissions Matrix

| Action | Tenant Owner | Delegated Store Operator | Catalog Specialist | Integrations Support | Platform Admin/SRE | System Worker |
|---|---|---|---|---|---|---|
| View readiness | allow | allow if delegated | deny unless invited/case | allow with case | allow with reason | allow tenant-scoped |
| Start act | allow | allow if delegated | deny | deny | deny except test tenant | deny |
| Select source | allow | allow if delegated | deny | deny | staging simulation only | deny |
| Upload sample | allow | allow if delegated | deny raw upload | request re-upload only | deny raw upload | consume finalized upload |
| View mapping proposal | allow | allow if delegated | allow safe view if invited | allow safe view with case | allow safe view with reason | deny |
| Edit mapping | allow | allow if delegated | recommend edits if invited | deny except case replay notes | deny | validate only |
| Approve mapping | allow | allow only with explicit capability | deny final approval | deny | deny except emergency correction with two-person approval | apply approved profile only |
| Run dry run | allow | allow if delegated | allow if invited | allow replay with case reason | allow staging/incident replay | execute only |
| Pass reconciliation gate | acknowledge and approve | prepare only unless explicitly delegated | recommend | deny | deny except two-person incident override | compute result only |
| Tenant signoff | allow | allow only with owner-delegate evidence | deny | deny | deny | deny |
| Request canonical apply | allow after signoff | allow only if delegated | deny | deny | deny except staging | orchestrate only |
| Rollback native/manual | allow | allow only if delegated | deny | request support flow | emergency rollback with two-person approval | execute only |
| Escalate support | allow | allow | allow if invited | manage assigned case | view by capability | create auto-case on DLQ |

Every high-risk permission row must resolve through V2-026 `auth_step_up_action` when protected. The shared guard must load the onboarding act, source snapshot, mapping proposal, gate, signoff, apply request, rollback, or platform case target before token consume, bind the loaded tenant to the route/session tenant, and deny missing proof, action-key mismatch, route-pattern drift, missing generated constants, target mismatch, tenant mismatch, missing two-person approval, disabled registry row, or missing audit writer before V2-037 business logic runs.

Negative permission tests must cover cross-tenant session ids, spoofed `tenant_id` in body, same-tenant user without capability, support attempting raw file or secret access, operator attempting signoff without delegation, platform admin without reason/case, stale expected version, expired step-up where required, and V2-004 `idempotency.key_reuse` for same key with different server canonical `request_hash`.

## Security And Privacy

- Direct public ERP/POS endpoints are rejected in UI, API, tests, examples, and support runbooks.
- Phase 1 uses upload/manual export and does not store persistent ERP credentials.
- Raw IDs are allowed only in access-controlled audit logs and internal RLS/outbox storage with approved retention. Analytics, events, telemetry, support exports, and support diagnostics use hashed tenant/session/act/actor/customer/source identifiers, opaque service references, counts, and reason codes.
- Requests containing fields named `password`, `secret`, `token`, `api_key`, `private_key`, `credential`, or `credential_value` outside approved upload metadata are rejected with `byo_erp_raw_secret_rejected`.
- Raw upload bodies remain in V2-029-controlled storage and are not copied into V2-037 tables.
- AI prompt payloads must be scrubbed and contain safe headers, types, hashes, and safe examples only.
- Support cases contain safe ids, hashed ids, counts, hashes, reason codes, and state names only.
- Final signoff records actor, tenant, session, source IP hash, device/session hash, mapping profile, dry run, gate id, confirmations, and idempotency key.
- Audit payloads do not contain raw merchant books, customer data, raw prompts, raw model output, credentials, or full source rows. Any raw actor/source ids in audit remain access-controlled and are not copied to analytics/events/support exports.
- Public logs must never include source row values, phone numbers, access tokens, object-store URLs, or support private notes.
- Every event carries `privacy_class`; production event registration requires V2-051 event-platform owner approval, producer-owner approval, and privacy approval.
- Until the raw upload evidence visibility policy is approved, support/admin surfaces may view only `SupportSafeDiagnosticsV1`, `SafeUploadSummaryV1`, hashes, counts, and opaque service references.
- Until the category exclusion policy is approved, restricted, cold-chain, tax-sensitive, GST/HSN, MRP, and UOM-sensitive rows are quarantined or marked non-sellable and cannot be published by V2-037.
- Audit retention for signoff, import lineage, mapping approval, reconciliation, support, event, idempotency, quota, and rollback evidence must use V2-052 retention classes. Production activation is blocked if the approved retention record is absent.
- Platform-admin emergency overrides must store `TwoPersonApprovalV1` and emit audit/event records before execution; missing approval fails closed.

## Failure Modes

| Failure | Expected Behavior | Recovery | Required Test |
|---|---|---|---|
| Flag disabled mid-flow | New mutations fail closed; reads show blocker; rollback remains available | Resume when enabled or cancel/rollback | flag-off re-entry test |
| Unsupported source selected | Interest recorded; act cannot advance to upload/mapping | Choose supported source or native/manual path | unsupported source E2E |
| Public ERP URL submitted | Request rejected and audited | Use upload/manual export | public transport denial test |
| Upload fails scan/sniff | Ingest blocked; final apply impossible | New upload | upload failure integration test |
| Raw secret submitted | Request rejected without logging value | Remove secret; use upload path | secret denial and log redaction test |
| AI provider unavailable | Proposal remains pending or manual proposal shell appears per flag | Retry or manual review | AI outage test |
| Mapping confidence low | Approval disabled until edits or re-upload | Owner/operator edits mapping | low-confidence UI/API test |
| Required field unmapped | Validation fails; dry run disabled | Fix mapping | required-field validation test |
| Dry run fails | State `dry_run_failed`; apply disabled | Fix mapping/source and rerun | dry-run failure test |
| Reconciliation gate fails | Blockers listed; signoff disabled | Remediate and rerun | gate blocker test |
| Signoff missing | Apply request returns `byo_erp_tenant_signoff_required` | Owner signs off | signoff gate test |
| Canonical apply partial failure | Support case and alert; no silent online activation | Replay idempotently or rollback | partial apply failure test |
| Support provider unavailable | Local case remains authoritative | Retry sync later | support outage test |
| Rollback worker fails | P0 alert; evidence preserved | Manual rollback runbook | rollback failure drill |
| API or event schema missing | Generated-client, outbox, or production emission fails closed | Register schema and rerun conformance tests | OpenAPI and V2-051 registry gate test |
| AI proposal violates schema or safety flags | Proposal rejected; mapping stays in review/manual state | Manual mapping or fixed model/version | AI output-schema and adversarial suite |
| Quota exceeded | Request rejected before upload ingest, AI call, dry run, apply, rollback, or support spam work starts | Wait, reuse current case/result, or support review | quota rejection tests |
| Dependency staging evidence missing | Internal tenant or production canonical apply gate stays blocked | Add V2-024/V2-025/V2-035/V2-036 staging artifact | dependency evidence readiness test |
| Category policy missing for sensitive rows | Affected rows are quarantined or non-sellable; apply can continue only for safe rows if supported | Approve category policy or exclude rows | category exclusion gate test |
| Two-person approval missing | Platform-admin override fails closed | Complete approval record before retry | two-person approval audit test |

## Edge Cases

- Owner starts BYO onboarding and an operator changes the source selection.
- New upload arrives after mapping approval.
- Mapping profile is superseded while a dry run is queued.
- Dry run passes but tenant signoff expires by policy.
- Rejected row reappears in a later upload with a different source item identity.
- Duplicate ERP item codes map to one canonical listing.
- Same idempotency key is reused after retry with a different server canonical `request_hash`.
- Tenant is suspended while dry run, apply, or rollback is queued.
- Support case is closed while the act remains blocked.
- Rollback starts after some canonical rows were manually edited.
- No pre-import native snapshot exists.
- Long ERP column names and localized labels overflow mapping table cells.

## UI/UX Requirements

Routes are owned by the onboarding wizard, with operator/support handoff links.

Wizard sequence is fixed for MVP: readiness -> source -> upload -> mapping -> dry-run -> reconciliation -> signoff -> apply -> rollback/support. The web frontend may render saved progress and disabled states, but backend state machines and generated clients own transitions. The wizard must not skip server validation, synthesize readiness, call direct ERP/live connector APIs, or trigger live campaign side effects.

| Route | Purpose | Required States |
|---|---|---|
| `/onboarding/{session_id}/byo-erp/readiness` | Shows eligibility and blockers | loading, eligible, blocked, permission denied, support escalated |
| `/onboarding/{session_id}/byo-erp/source` | Selects source option | loading, empty, supported selected, unsupported interest, validation error |
| `/onboarding/{session_id}/byo-erp/upload` | Uploads ERP/POS export | idle, uploading, scanning, scan failed, finalized, permission denied |
| `/onboarding/{session_id}/byo-erp/mapping` | Reviews mapping proposal | loading, proposal pending, low confidence, edit dialog, validation failed, save conflict, approved |
| `/onboarding/{session_id}/byo-erp/dry-run` | Starts and monitors dry run | not started, queued, running, failed, passed, stale result |
| `/onboarding/{session_id}/byo-erp/reconciliation` | Reviews gate blockers and rejected rows | passed, failed, owner acknowledgment missing, support escalated |
| `/onboarding/{session_id}/byo-erp/signoff` | Records tenant signoff | ready, missing confirmation, delegated approval blocked, signed |
| `/onboarding/{session_id}/byo-erp/apply` | Shows canonical apply status | pending, applying, applied, failed support |
| `/onboarding/{session_id}/byo-erp/rollback` | Rollback to native/manual mode | eligible, no snapshot, restore snapshot, keep manual rows, disable publication, pending, rolled back, failed support |

UI behavior:

- Every screen shows saved-progress status after server persistence.
- Mutating buttons are disabled while idempotent request is in flight.
- Error summaries focus the first invalid field or first blocker row.
- Mapping tables support keyboard row navigation, sticky required-field status, and focus-trapped edit dialogs.
- Status colors must include text and icon labels.
- Final signoff copy must state Zapna becomes online commerce authority after approved import, existing ERP/POS remains in-store only, no writeback occurs, and inventory is deferred when the source profile carries an approved `stock_unavailable_reason`.
- Rollback UI distinguishes restore snapshot, keep canonical rows in manual mode, and disable publication until native setup.

## Observability

Metrics:

- `byo_erp_onboarding_sessions_total{source_option,status}`
- `byo_erp_onboarding_step_duration_seconds{step}`
- `byo_erp_source_selection_total{source_option,result}`
- `byo_erp_sample_upload_total{result,reason}`
- `byo_erp_mapping_review_total{result}`
- `byo_erp_validation_failures_total{reason}`
- `byo_erp_dry_run_total{result}`
- `byo_erp_reconciliation_gate_total{result,reason}`
- `byo_erp_canonical_apply_total{result}`
- `byo_erp_support_escalations_total{reason}`
- `byo_erp_rollback_native_manual_total{result}`
- `byo_erp_forbidden_external_authority_attempt_total{reason}`
- `byo_erp_rate_limited_total{rate_limit_scope,reason}`
- `byo_erp_dependency_gate_blocked_total{dependency,gate}`
- `byo_erp_ai_mapping_eval_result_total{model_version,result}`

Logs:

- Required safe fields: `correlation_id_hash` or `correlation_ref`, hashed tenant/session/act refs for analytics/support exports, `actor_id_hash`, `state_from`, `state_to`, `source_option`, `source_registry_entry_id_hash`, `source_key`, `selected_template_version`, optional `source_snapshot_ref`, optional `source_snapshot_digest`, optional `upload_ref`, workflow refs such as `mapping_run_ref`, `mapping_profile_ref`, `dry_run_ref`, `gate_ref`, `apply_ref`, `rollback_ref`, `support_case_ref`, `error_code`, and `result`. Raw `tenant_id`, `session_id`, `act_id`, correlation ids, source snapshot ids, upload ids, and workflow ids are allowed only in access-controlled operational/audit logs with approved retention.
- Forbidden log fields: raw rows, raw files, raw prompts, raw model output, credentials, customer phone numbers, object-store URLs, and access tokens.

Traces:

- Required spans: `byo_erp.readiness`, `byo_erp.source_select`, `byo_erp.sample_upload`, `byo_erp.mapping_request`, `byo_erp.mapping_review`, `byo_erp.deterministic_validate`, `byo_erp.dry_run`, `byo_erp.reconciliation_gate`, `byo_erp.signoff`, `byo_erp.canonical_apply`, `byo_erp.rollback_native_manual`, and `byo_erp.support_escalate`.

Dashboards:

| Dashboard | Owner | Required Views | Gate/Target |
|---|---|---|---|
| BYO onboarding funnel | Integrations owner | sessions by state/source, source selection result, unsupported interest, step durations | Staging synthetic target: 100% happy-path fixture reaches canonical apply with fakes. Pilot target after production approval: `>= 80%` of eligible started pilot sessions reach dry-run completion within 7 calendar days or product review is required. |
| Upload and unsafe submission health | Integrations owner / SRE | upload scan failures, rejected secrets, public ERP URL attempts, file-size/quota rejections | P0 on accepted public endpoint or secret persistence; P2 when upload rejection rate exceeds 10% over 1 hour in active pilot. |
| Mapping quality | AI platform/integrations owner | confidence distribution, required-field gaps, eval result, schema violations, manual shell fallback | Production AI disabled if eval result has any schema violation or forbidden leak. |
| Dry-run and reconciliation | Catalog/import owner | dry-run latency/failure, rejected/quarantined counts, gate pass/fail trend, category policy blocks | P1 when production dry-run DLQ nonzero for 15 minutes; P2 when gate failure rate exceeds 20% over 1 hour in pilot. |
| Canonical apply and rollback | Catalog/import owner / SRE | apply success/failure, partial failure, rollback success/failure, dependency evidence blocks | P1 on production canonical apply failure; P0 on production rollback failure. |
| Support SLA | Support Operations accountable; Tenant Success/SRE approvers | open case age, escalation reason, local-provider sync status, reuse due to spam control | P1 when any production case exceeds the approved SLA. Production activation blocked until SLA value and owner are recorded. |
| Forbidden authority attempts | Security / SRE | public transport, live ERP authority, writeback, voucher push attempts | P0 on any accepted forbidden authority path; P1 on repeated rejected attempts from one tenant. |

Alerts:

- P0: any public ERP endpoint accepted.
- P0: any ERP writeback or voucher push attempted.
- P0: any live external ERP checkout authority path detected.
- P0: rollback failure for a production tenant.
- P1: canonical apply failure for production tenant.
- P1: support case open beyond approved SLA.
- P1: dry-run DLQ nonzero for 15 minutes.
- P2: mapping required-field gap rate above 5% over 1 hour for active BYO acts.
- P2: `byo_erp_rate_limited_total` for one tenant exceeds 20 events in 1 hour.
- P2: dependency gate blocks more than 3 internal/staging runs in 24 hours.

## Testing Plan

Unit tests:

- State-machine allowed and forbidden transitions.
- Readiness predicates for flags, tenant capability, support gate, upload readiness, and environment policy.
- Source selection schemas and public ERP URL rejection.
- Secret-like field rejection.
- Mapping approval validators and proposal version conflicts.
- Tenant signoff confirmation and delegation rules.
- Rollback mode selection and idempotency.
- Enum validation for `SourceOption`, `ActStatus`, `RollbackMode`, `RequiredCanonicalField`, `ApplyStatus`, and `RateLimitScope`.
- Structured summary validation for `SafeUploadSummaryV1`, `MappingValidationSummaryV1`, `DryRunResultSummaryV1`, `CanonicalApplyResultSummaryV1`, `RollbackResultSummaryV1`, `SupportSafeDiagnosticsV1`, and `TwoPersonApprovalV1`.
- Quota counter unit tests for each rate-limit scope, retry-after calculation, case reuse, and fail-closed behavior before expensive work starts.
- Category exclusion default tests proving restricted, cold-chain, tax-sensitive, GST/HSN, MRP, and UOM-sensitive rows are quarantined or non-sellable without approved policy.

Integration tests:

- RLS and tenant isolation on every V2-037 table.
- V2-029 upload-finalized to sample ingest handoff.
- V2-035 mapping proposal fake, deterministic validation, edit, approval, and rollback.
- V2-036 dry-run and reconciliation fake with pass/fail results.
- V2-025/V2-024 canonical apply fake with success, duplicate, validation fail, and partial fail.
- Support case safe diagnostics and provider outage fallback.
- Event outbox fixture generation for all introduced events.
- OpenAPI 3.1 schema conformance for every request, response, enum, stable error, and `additionalProperties: false` rule.
- Generated-client compatibility tests that round-trip all success and problem fixtures through server and TypeScript clients.
- V2-026 protected-action contract tests for source selection, mapping approval, tenant signoff, canonical apply, native/manual rollback, platform emergency correction, reconciliation override, and rollback override assert `auth_step_up_action` registry rows/action keys, generated constants, V2-004 route metadata, target binding, tenant binding, step-up denial, two-person denial where required, and denial/audit coverage.
- oasdiff plus Spectral route-diff gates fail on protected V2-037 route drift, missing protected-action metadata, unregistered action keys, missing generated constants, missing target/tenant binding fixtures, or ad hoc local step-up checks.
- V2-051 event registry conformance tests for every dotted `.v1` `event_type`, `schema_version`, producer, consumer, `privacy_class`, and `safe_payload`.
- Dependency evidence gate tests that block internal tenant and production canonical apply when V2-024/V2-025/V2-035/V2-036 staging artifacts are absent.
- V2-052 retention class tests for signoff, lineage, support, event, idempotency, quota, and rollback evidence.
- Two-person approval integration tests for platform-admin emergency correction, reconciliation override, and rollback override.

AI eval and adversarial tests:

- Tally catalog/price-only eval fixtures must pass without stock quantity when `stock_unavailable_reason=tally_agent_required` is present. The AI proposal must not hallucinate stock, convert missing stock to zero, or mark inventory as checkout-available.
- Approved fixture suite must meet `>= 95%` required-field coverage and `>= 90%` exact target-field match before production AI mapping is enabled.
- Output schema validation must reject missing required fields, unknown target fields, executable transforms, extra properties, and malformed confidence values.
- Prompt-injection tests must include malicious column names, formulas, credential-like headers, URL/tunnel hints, raw customer data, and localized long labels.
- Safety tests must prove raw prompts, raw model output, raw row values, credentials, and object-store URLs are not persisted in logs, events, metrics, audit, support cases, or V2-037 tables.
- Model/version tests must block unapproved `model_family`, `model_version`, `prompt_template_version`, and `output_schema_version`.

E2E tests:

- Owner happy path: source selection, upload, mapping proposal, edit, approve, dry run, reconciliation, signoff, canonical apply.
- Operator preparation path: operator prepares import, owner signs off.
- Unsupported source path: interest recorded, act does not advance.
- Failed mapping path: low-confidence or required-field gaps block approval.
- Failed reconciliation path: gate fails, support case opens, rerun passes.
- Rollback path with native snapshot.
- Rollback path without native snapshot to manual/native mode.
- Production-gate blocked path: default-off implementation completes with fakes but production tenant activation remains blocked until support/SLA, signoff template, retention, V2-051 registration, dependency staging evidence, category policy, checkout decision, and rollback drill artifacts exist.

Permission tests:

- Owner allow cases.
- Delegated operator allow cases and signoff deny without delegation.
- Catalog specialist safe-view/recommend-only behavior.
- Support diagnostics allow and raw file/secret deny.
- Platform admin emergency rollback with two-person approval.
- Platform admin emergency correction, reconciliation override, and rollback override fail closed without V2-026 two-person approval, distinct requester/approver actors, route metadata, and audit write success.
- Cross-tenant and spoofed-object denial cases.
- Support/admin denial for raw upload evidence while raw evidence visibility policy is unresolved.
- Operator, support, catalog specialist, and platform admin attempts to bypass quotas, approval, signoff, event registry, or dependency evidence gates.

Concurrency tests:

- Duplicate idempotent submit with the same server canonical `request_hash` returns the V2-004 stored result from `idempotency_record`.
- Same idempotency key with different server canonical `request_hash` returns HTTP 409 with V2-004 `idempotency.key_reuse`.
- Owner and operator edit mapping concurrently.
- New upload supersedes approved mapping.
- Dry run completes while source selection changes.
- Rollback requested while canonical apply is pending.
- Concurrent quota increments for upload, mapping, dry-run, support escalation, apply, and rollback scopes.

UI tests:

- Playwright coverage for every route and required state.
- Keyboard-only flow through upload, mapping edit dialog, dry-run review, signoff, and rollback.
- Error-summary focus and validation focus behavior.
- Long labels and long ERP column names do not overflow containers.
- Visual snapshots for loading, blocked, permission denied, mapping conflict, gate failed, signoff, apply failed, and rollback states.
- Quota exceeded, category policy required, dependency evidence missing, event registry missing, and production decision blocked states.

Observability tests:

- Metrics use low-cardinality labels.
- Logs redact raw file values and secret-like fields.
- Traces include required spans.
- Alert rules evaluate against synthetic metric samples.
- Dashboard owner and threshold tests assert all required panels, product funnel targets, SLA placeholders, and P0/P1/P2 alerts are present.
- Event privacy tests assert `ByoErpSafeEventPayloadV1` carries `privacy_class`, requires `snapshot_provenance_id_hash` only on snapshot-backed events, omits snapshot fields on pre-snapshot events, and forbids raw rows, files, prompts, model output, URLs, credentials, raw actor/customer ids, raw workflow ids, and support private notes.
- Readiness gate evidence tests assert production activation fails until named support/SLA, rollback authority, rollback drill, approved retention, V2-051 registration, dependency staging evidence, category policy, signoff template, and checkout enablement records exist.

## Acceptance Criteria

- [ ] V2-037 is implemented with `contract_status=Blocked - local contract repaired; default-off implementation gated` and `production_enablement_status=Gated - tenant signoff and support enablement required`.
- [ ] BYO-ERP onboarding is mapped to Phase 1 `P1-013`.
- [ ] File/manual export upload is the first working transport.
- [ ] Direct public ERP/POS access is rejected in UI, API, tests, examples, and support docs.
- [ ] Direct ERP HTTP/API onboarding, Zapna-owned connector catalog flows, vendor credential capture, and connector candidate display remain future-scope and unavailable in Phase 1.
- [ ] Source selection renders registry-provided supported generic CSV/XLSX onboarding templates, records V2-032 registry identity, and records unsupported/source-specific interest without advancing the act.
- [ ] AI mapping proposal, deterministic validation, and human review are required before mapping approval.
- [ ] Dry run and reconciliation gate are required before tenant signoff.
- [ ] Canonical apply writes only through V2-025/V2-024 contracts or non-production fakes.
- [ ] Protected source selection, mapping approval, tenant signoff, canonical apply, native/manual rollback, platform emergency correction, reconciliation override, and rollback override actions have V2-026 `auth_step_up_action` rows/action keys, generated constants, V2-004 route metadata, target binding, tenant binding, denial/audit coverage, two-person approval coverage where required, and passing oasdiff/Spectral route-diff gates.
- [ ] After approved import, Zapna canonical backend is the online commerce source of truth.
- [ ] Existing ERP/POS can continue in-store but is never live online authority.
- [ ] ERP writeback and voucher push are impossible through V2-037.
- [ ] Support escalation exists from every blocked state and contains safe diagnostics only.
- [ ] Rollback to native/manual mode is implemented and idempotent.
- [ ] Permission, cross-tenant, idempotency, redaction, and forbidden-scope tests pass.
- [ ] OpenAPI 3.1 request/response schemas, enum definitions, stable problem schemas, and success/error fixtures exist for every V2-037 endpoint.
- [ ] Generated-client compatibility tests pass for every V2-037 schema and fixture.
- [ ] V2-037 dotted `.v1` event types, `ByoErpSafeEventPayloadV1`, schema version policy, producers, consumers, privacy classes, and V2-051 registration evidence exist before production event emission.
- [ ] AI mapping proposal uses `MappingProposalV1`, approved model/version allowlist, confidence thresholds, adversarial eval suite, output schema validation, human-review QA evidence, and proposal-only source-of-truth handoff.
- [ ] Upload, mapping, dry-run, apply, rollback, and support escalation quotas reject abuse before expensive work starts and emit safe rate-limit metrics/events.
- [ ] `SafeUploadSummaryV1`, `MappingValidationSummaryV1`, `DryRunResultSummaryV1`, `CanonicalApplyResultSummaryV1`, `RollbackResultSummaryV1`, `SupportSafeDiagnosticsV1`, and `TwoPersonApprovalV1` schema tests pass.
- [ ] Platform-admin emergency correction, reconciliation override, and rollback override require two-person approval with audit evidence.
- [ ] Restricted, cold-chain, tax-sensitive, GST/HSN, MRP, and UOM-sensitive rows are quarantined or non-sellable unless the approved category policy allows sellable import.
- [ ] Production canonical apply requires V2-024/V2-025 staging evidence; production mapping/dry-run requires V2-035/V2-036 staging evidence.
- [ ] Production enablement requires tenant signoff, approved signoff/delegation copy, support owner/SLA, rollback authority, dashboards, alerts, V2-052 retention approval, V2-051 event registration, dependency staging evidence, category policy, checkout enablement decision, and rollback drill evidence.
- [ ] If any `BLOCKED DECISION` remains unresolved, `production_ready` remains `false` and production tenant activation is blocked.

## Rollout Plan

1. Seed flags disabled by default.
2. Implement schema, APIs, workers, and UI routes with contract fakes.
3. Run unit, integration, permission, concurrency, UI, and observability tests in CI.
4. Enable in local/staging for a synthetic tenant using sanitized ERP/POS export fixtures.
5. Run happy path, unsupported source, failed upload, failed mapping, failed dry run, failed reconciliation, support escalation, canonical apply failure, and rollback drills.
6. Enable one internal tenant only after V2-024/V2-025/V2-035/V2-036 interfaces pass staging evidence.
7. Require tenant signoff and named support/SLA before any production merchant activation.
8. Enable production tenant with normal commerce flags still default-off until V2-003/V2-012/V2-039/V2-040/V2-056 gates pass.
9. Roll back by disabling BYO onboarding and canonical apply flags, stopping BYO import jobs, preserving evidence, and running native/manual rollback.

Rollout gate artifacts:

| Gate | Required Artifact | Owner | Blocks |
|---|---|---|---|
| Schema gate | OpenAPI 3.1 artifact, generated-client fixtures, stable problem fixtures, and CI conformance result | Integrations owner | Any shared client integration |
| V2-026 protected-action route gate | `auth_step_up_action` registry rows/action keys, generated constants, V2-004 route metadata, target/tenant binding fixtures, denial/audit fixtures, two-person approval fixtures for platform overrides, and oasdiff/Spectral route-diff output for every protected V2-037 route | Security owner + V2-026 owner + integrations owner | Any protected onboarding or override route merge and production tenant activation |
| Event gate | V2-051 registration record for every `(event_type, schema_version)`, `privacy_class`, and `safe_payload` | V2-051 event-platform owner + V2-037 producer owner + privacy approver | Production event emission |
| AI gate | Model/version allowlist, eval report, adversarial report, output schema report, and human-review QA report | AI platform/integrations owner | Production AI mapping |
| Dependency staging gate | V2-024/V2-025/V2-035/V2-036 staging evidence ids linked to the V2-037 fixture set | Catalog/import owner and AI platform/integrations owner | Internal tenant enablement and production canonical apply |
| Support gate | Named support owner, hours, SLA, escalation routing, rollback authority, and support dashboard URL | Support Operations accountable; Tenant Success/SRE approvers as relevant | Production tenant activation |
| Privacy/retention gate | V2-052 retention record and raw upload evidence visibility policy | Security / Compliance | Production support workflows |
| Category gate | Approved restricted/cold-chain/tax-sensitive/GST/HSN/MRP/UOM exclusion policy | Legal / Tax / Operations | Sellable import activation |
| Checkout gate | Commerce/finance/tax decision for online checkout after canonical apply | Commerce / Finance / Tax | Online checkout traffic |
| Rollback drill gate | Executed rollback drill report for snapshot restore, manual keep rows, disable publication, and worker failure | Support Operations accountable; Tenant Success/SRE approvers as relevant | Production tenant activation |

Rollback, monitoring, and support requirements:

- Rollback starts by disabling `onboarding.byo_erp_act.enabled` and `onboarding.byo_erp_canonical_apply.enabled` for the tenant, pausing V2-037 workers for that tenant, and preserving upload, mapping, dry-run, reconciliation, signoff, event, support, audit, idempotency, quota, and apply evidence.
- Production rollback must choose one explicit `RollbackMode`; deletion of import evidence is forbidden.
- Failed production rollback pages P0, opens or updates the local support case, and requires the manual rollback runbook with two-person approval for platform-admin override.
- SRE/Security own emergency pause authority. Program/canonical owners decide rollback versus forward-fix for canonical data; support owns tenant communications and case updates.
- Support dashboards must expose state, blockers, quota state, dependency evidence state, last safe diagnostics, current owner, SLA clock, and rollback eligibility without raw upload evidence.
- Monitoring must remain enabled for at least one retention window after rollback so post-incident review can compare apply, support, and rollback evidence.

## Implementation Notes

- Use V2-029 uploads rather than direct server file ingestion.
- Use V2-035 mapping run, proposal, and profile ids rather than duplicating mapping internals.
- Use V2-036 dry-run and reconciliation ids rather than duplicating report internals.
- Use V2-025/V2-024 canonical apply APIs or fakes rather than direct table writes.
- Use V2-032 source registry and fail-closed boundary language for direct-public and writeback denial.
- Keep V2-034 references future-only and local-agent-transport-only.
- For any future local-agent onboarding, use V2-032 registry templates and V2-033 certification evidence; never public ERP endpoints or writeback.
- Treat ERPNext/Frappe, Odoo, and other direct ERP HTTP/API docs as candidate research only, whether vendor-hosted, merchant-hosted, Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe. V2-037 may record interest, but must not request API credentials, start OAuth, configure webhooks, or offer direct ERP HTTP/API onboarding until a future accepted spec approves that channel.
- Treat connector marketplace/catalog behavior as future scope for a Zapna-owned connector catalog only. V2-037 may record interest, but must not display connector candidates, third-party listings, Odoo Apps, Frappe Marketplace, TallyShop entries, ratings, billing, or self-serve marketplace installs.
- Treat support provider sync as optional; local support case state is authoritative.
- Do not name code paths `external_checkout` or `external_sor` for Phase 1 behavior. Prefer `byo_import`, `assisted_import`, and `canonical_apply`.

## Open Questions

No open question blocks default-off local/staging implementation with fakes and sanitized fixtures. The decisions below block production tenant activation, production support workflows, production event emission, production AI mapping, sellable import activation, internal tenant enablement, or online checkout traffic as stated.

## BLOCKED DECISIONS

Production decisions that must be recorded before real tenant enablement or the named narrower gate:

| ID | Owner | Required Decision | Engineering Gate |
|---|---|---|---|
| V2-037-BD-001 | Support Operations accountable; Tenant Success/SRE approvers as relevant | Name production support owner, support hours, SLA target, escalation routing, local case ownership, tenant communications owner, and rollback authority. | Blocks production tenant activation and support SLA alert enablement. |
| V2-037-BD-002 | Product / Security | Approve tenant signoff template, localized string keys, delegation policy, delegate evidence rules, and signoff copy version. | Blocks production tenant activation and delegated signoff. |
| V2-037-BD-003 | Security / Compliance | Approve raw upload evidence visibility policy, if any, including who can request access, purpose, retention, redaction, audit payload, and tenant notice requirements. | Blocks production support workflows beyond safe diagnostics. |
| V2-037-BD-004 | Security / Compliance / V2-052 owner | Approve retention class mapping for signoff, import lineage, mapping approval, reconciliation, support, event, idempotency, quota, and rollback evidence. | Blocks production tenant activation. |
| V2-037-BD-005 | Legal / Tax / Operations | Approve category-specific policy for restricted, cold-chain, tax-sensitive, GST/HSN, MRP, and UOM-sensitive rows, including quarantine/non-sellable defaults and sellable-import exceptions. | Blocks sellable import activation for affected rows; default is quarantine or non-sellable review. |
| V2-037-BD-006 | Commerce / Finance / Tax | Decide whether and when canonical-applied rows may enter online checkout traffic after V2-003/V2-012/V2-039/V2-040/V2-056 gates pass. | Blocks online checkout traffic after canonical apply. |
| V2-037-BD-007 | V2-051 event-platform owner + V2-037 producer owner + privacy approver | Register every V2-037 dotted `.v1` `event_type`, `schema_version`, `privacy_class`, and `ByoErpSafeEventPayloadV1` payload with V2-051 and record registry evidence. | Blocks production event emission. |
| V2-037-BD-008 | AI platform/integrations owner | Approve model/version allowlist, confidence threshold policy, eval report, adversarial report, output schema report, and human-review QA evidence. | Blocks production AI mapping requests. |
| V2-037-BD-009 | Catalog/import owner / AI platform/integrations owner | Record V2-024/V2-025/V2-035/V2-036 staging evidence ids against the V2-037 fixture set. | Blocks internal tenant enablement and production canonical apply. |
| V2-037-BD-010 | Support Operations accountable; Tenant Success/SRE approvers as relevant | Execute and record rollback drill evidence for `restore_snapshot`, `manual_native_keep_rows`, `manual_native_disable_publication`, canonical apply partial failure, rollback worker failure, tenant communications, SRE/Security emergency pause, and rollback-vs-forward-fix decision ownership. | Blocks production tenant activation. |

## Definition Of Done

V2-037 is done when the onboarding act can be built and tested end to end behind default-off flags: source selection, upload, mapping proposal, deterministic validation, human review, dry run, reconciliation gate, tenant signoff, canonical apply orchestration, support escalation, and rollback to native/manual mode.

Production readiness is separate. A production tenant cannot be enabled while any `BLOCKED DECISION` remains unresolved, while V2-051 event registration is absent, while V2-024/V2-025/V2-035/V2-036 staging evidence is absent, or while normal commerce gates remain closed. `production_ready` must remain `false` until those records exist and the readiness review is rerun.

