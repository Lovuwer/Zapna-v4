spec_id: V2-036
title: V2-036: BYO-ERP Read-Only Sync And Reconciliation - Phase 1
contract_status: Repaired Contract - Blocked Pending Dependency Proof
production_enablement_status: Gated Before Real Tenant Rollout
source_v2_spec: specs_v2/V2-036-byo-erp-sync-engine-reconciliation-report-sub-project-e-v1.md
worker_source: blocked_unblock_work/V2-036
generated_at: 2026-06-13

# V2-036: BYO-ERP Read-Only Sync And Reconciliation - Phase 1

## Metadata And Readiness

| Field | Value |
|---|---|
| spec_id | V2-036 |
| source_spec | `specs_v2/V2-036-byo-erp-sync-engine-reconciliation-report-sub-project-e-v1.md` |
| generated_at | 2026-06-13 |
| implementation_status_after | Phase 1 default-off implementation may start after dependency readiness evidence for the manual-upload path is attached; production tenant enablement remains separately gated. |
| production_status_after | Gated before real tenant rollout |
| ready_after | default_off_implementation_ready_after_manual_upload_dependency_evidence |
| integrator_readiness_class_after | phase1_default_off_implementation |
| phase1_mapping | P1-012 |
| default_phase1_snapshot_origin | File upload/manual ERP or POS export through V2-029 |
| future_snapshot_origins | Registry-approved local-agent or direct ERP HTTP/API snapshots only after separate accepted specs |
| registry_owner | V2-032 owns source registry; V2-033 owns adapter certification; V2-036 consumes approved snapshots only |
| online_commerce_source_of_truth | Zapna canonical backend after approved import |
| existing_erp_pos_role | May continue for in-store billing and source export evidence |
| writeback_scope | Deferred and forbidden in Phase 1 |

This spec is a repaired deterministic implementation contract for V2-036 behavior. It authorizes only Phase 1 default-off implementation after manual-upload dependency evidence is attached. It is not production-ready and does not authorize real tenant enablement while shared foundation no-go gates, production gates, or the blocked decisions in this file remain open.

## Ownership And Gates

| Area | Accountable Role | Gate Responsibility |
|---|---|---|
| Product scope and merchant rollout | BYO-ERP product owner | Approves Phase 1 read-only behavior, tenant eligibility, and merchant-facing signoff wording. |
| Backend implementation | Integrations engineering owner | Owns APIs, jobs, idempotency, cursors, reconciliation persistence, and event producers. |
| Canonical commerce safety | Catalog/import engineering owner | Confirms V2-036 cannot apply active product, listing, price, stock, tax, order, payment, refund, invoice, or fulfillment mutations. |
| Data/privacy | Privacy and data governance owner | Approves safe JSONB schemas, redaction fixtures, retention, exports, and no-PII guarantees. |
| Security | Security owner | Approves tenant isolation, public ERP rejection, writeback rejection, audit, admin step-up, and forbidden-path tests. |
| SRE | SRE owner | Approves dashboards, SLOs, alerts, DLQ handling, safe-disable, and rollback drills. |
| Support operations | Support owner | Approves runbooks, escalation paths, support visibility, and tenant communication templates. |

Each gate requires a dated evidence artifact with `spec_id=V2-036`, `tenant_id` when tenant-specific, approver actor id, approver role, decision `approved` or `rejected`, artifact links, and expiry if the approval is conditional. Missing evidence fails closed.

Repo default: production gate records must include `gate_id`, `spec_id`, `decision_id`, `owner_role`, named owner or approved team, approver actor or role, decision state, approval scope, artifact URI, artifact hash where applicable, timestamp, expiry/review date, rollback owner, exception list, and verification result. Missing, stale, rejected, expired, or placeholder records fail closed.

Repo-local spec text may clarify defaults, fail-closed behavior, required fields, and evidence shapes, but it is not human approval, dependency readiness evidence, production smoke evidence, or gate closure.

## BLOCKED DECISIONS

### BD-036-001: Named Owners And Dependency Readiness Proof

| Field | Requirement |
|---|---|
| Owner | Zapna implementation program lead, with Product, Integrations Engineering, Catalog/Import Engineering, Security, Privacy/Data Governance, SRE, and Support signoff roles. |
| Required decision | Assign named accountable approvers for the roles above and attach readiness evidence for V2-001, V2-004, V2-024, V2-025, V2-029, V2-032, V2-035, V2-048, V2-050, V2-051, and V2-052. |
| Engineering gate | V2-036 default-off implementation may start only after manual-upload dependency artifacts for V2-001, V2-004, V2-024/V2-025 contract stubs or fixtures, V2-029, V2-032, V2-033, V2-048, V2-050, V2-051, and V2-052 are attached. Production-tenant enablement must not start until every required dependency has passing tenant-scope evidence and every role has a named approver in the release gate. |
| Failure behavior | If any dependency is blocked, unknown, stale, or lacks signed evidence, keep all V2-036 flags disabled and reject tenant enablement with `erp_sync_dependency_not_ready`. |

## Summary

V2-036 defines the Phase 1 BYO-ERP read-only sync and reconciliation engine. It consumes approved `erp_source_snapshot` records whose raw upload parsing and staging are owned by V2-033, maps V2-033 `source_file_id`, `batch_id`, internal tenant-scoped `staging_ref_set`, `staging_ref_set_hash`, and lineage summaries through an active V2-035 profile, materializes import candidates, compares candidates with Zapna canonical online commerce state, and produces operator reconciliation reports and conflict queues. In Phase 1, approved snapshots are V2-029-backed manual/file exports after V2-033 staging. Future local-agent or direct ERP HTTP/API snapshots must be separately approved before V2-036 can consume them.

This spec does not make an external ERP/POS the live source of truth for online commerce. After an import is approved and applied through the canonical catalog/import workflow, Zapna canonical backend is the online commerce source of truth. Existing ERP/POS may continue for in-store billing. Later source snapshots are evidence for reconciliation and reviewed updates only.

V2-036 never writes to a merchant ERP/POS and never automatically changes active commerce state. It can write sync cursors, jobs, source snapshot metadata, materialized candidates, conflict records, reconciliation report rows, exports, audit events, metrics, and alerts. Any commerce-impacting change to active product, listing, price, stock, tax, order, payment, refund, invoice, or fulfillment state must go through the owning canonical workflow with deterministic validation, human approval, idempotency, and audit.

## Goals

- Promote V2-036 to Phase 1 read-only sync and reconciliation under `P1-012`.
- Support file upload/manual export snapshots as the first enabled snapshot origin after V2-033 parser/staging ownership has produced staging refs.
- Define durable cursors for immutable source artifacts and future registry-approved snapshot origins.
- Compare ERP/POS source snapshots with Zapna canonical online commerce state.
- Produce reconciliation reports, drift thresholds, conflict queues, and review actions.
- Preserve source provenance, mapping profile version, source digests, cursor hashes, and audit evidence.
- Keep direct public ERP access, live checkout authority, ERP writeback, voucher push, and automatic commerce-impacting writes forbidden.
- Provide jobs, APIs, permissions, observability, tests, rollout, rollback, and production gates.

## Non-Goals

- No direct cloud-to-ERP public socket, public Tally URL, inbound tunnel, NAT rule, or port-forward path.
- No live ERP/POS lookup during browse, cart, checkout, reservation, payment, refund, invoice, tax, fulfillment, or support mutation flows.
- No ERP sales voucher, purchase voucher, receipt, ledger, stock journal, stock adjustment, tax document, or TDL write.
- No automatic update to active Zapna canonical commerce rows from a source export.
- No checkout enablement owned by V2-036.
- No merchant-local agent requirement for the first build.
- No direct ERP HTTP/API integration, whether vendor-hosted, merchant-hosted, Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe, OAuth/API-key flow, vendor webhook receiver, or connector marketplace behavior. Those are future-scope and cannot be enabled by V2-036.
- No Gemini/model call during sync, reconciliation, conflict resolution, catalog read, checkout, or order creation.
- No replacement for V2-024 canonical catalog, V2-025 import/apply workflow, V2-029 upload safety, V2-035 mapping, or V2-037 onboarding.

## AI Usage

V2-036 has no AI, RAG, LLM, Gemini, model, embedding, or tool-calling behavior. Candidate materialization, mapping, reconciliation, drift classification, conflict routing, export generation, redaction, and forbidden-path blocking must be deterministic code paths backed by structured schemas, validators, and human/operator approvals where specified. Raw file parsing and staging are V2-033 responsibilities, including generic manual CSV/XLSX. Any future AI-assisted proposal feature is out of scope for this spec and must not read or write V2-036 state until a separate approved spec defines source of truth, permission boundary, evals, refusal/failure behavior, audit logs, and LLM security controls.

## Operating Model

1. V2-036 receives or registers an approved source snapshot from a registry-approved source after V2-029 upload finalization and V2-033 staging. In Phase 1 this is a manual ERP/POS export through V2-029 plus V2-033 `source_file_id`, `batch_id`, internal tenant-scoped `staging_ref_set`, `staging_ref_set_hash`, and lineage summary.
2. V2-036 records an immutable `erp_source_snapshot` with safe metadata, source digest, stream coverage, provenance reference, upload reference when the origin is V2-029-backed, and V2-033 staging references for every Phase 1 file source.
3. Worker materializes candidates from V2-033 staging references using `mapping_profile_id` and never re-parses raw uploads.
4. Worker persists normalized import candidates and validation summaries. It does not update active canonical commerce rows.
5. Worker compares candidates with Zapna canonical state and the previous approved import snapshot.
6. Reconciliation report rows classify drift, missing data, stale source evidence, V2-033 source validation failures, and mapping conflicts.
7. Conflict queue items route operators to acknowledge, request a new export, send to mapping review, suppress display through the owning workflow, or request approved import apply through V2-025/V2-024.
8. Active online commerce changes occur only after the relevant owner workflow approves and applies them.

## Source-Of-Truth Boundaries

| Domain | Phase 1 Source For Online Commerce | ERP/POS Role | V2-036 Behavior |
|---|---|---|---|
| Product/listing identity | Zapna canonical records after approved import | Export evidence and in-store operating system | Compare, materialize candidates, report, open review |
| Price/MRP | Zapna canonical listing/price snapshot | Export evidence | Compare and flag threshold drift |
| Stock availability | Zapna canonical inventory/reservation state | Export evidence and in-store balance | Compare and flag drift; never live checkout authority |
| HSN/GST hints | Zapna canonical/tax snapshots under tax specs | Export evidence | Validate/report; V2-040/V2-056 own tax behavior |
| Orders/payments/refunds | Zapna | In-store ERP/POS may have separate local transactions | Out of scope except safe drift context |
| Fulfillment/support | Zapna | None for online authority | Out of scope |
| ERP/POS writeback | None in Phase 1 | Not written by Zapna | Forbidden |

## Read And Write Paths

Read paths:

- V2-036 reads finalized V2-029 upload metadata and signed internal file references, never public ERP endpoints.
- V2-036 reads active V2-035 mapping profile id, version, and deterministic mapping rules.
- V2-036 reads Zapna canonical catalog/listing/price/inventory/tax-hint snapshots through approved V2-024/V2-025 read contracts.
- V2-036 reads its own snapshots, cursors, jobs, candidates, conflicts, reconciliation runs/items, export jobs, audit ids, and event publication state.

Write paths:

- V2-036 writes only `erp_source_snapshot`, `erp_sync_cursor`, `erp_sync_job`, `erp_import_candidate`, `erp_sync_conflict`, `external_reconciliation_run`, `external_reconciliation_item`, export job metadata, V2-051 events, V2-052 audit records, metrics, traces, alerts, and owning workflow request records.
- V2-036 may create import apply or catalog suppression requests for owning workflows, but those requests are not active canonical commerce mutations.
- V2-036 must never write to ERP/POS systems, active canonical product/listing/price/stock/tax/order/payment/refund/invoice/fulfillment rows, checkout snapshots, reservation state, vouchers, ledgers, stock journals, or public ERP connectivity settings.
- Every write path is tenant-scoped, idempotent when mutating through an API/job, audited, and denied when dependency evidence, auth, tenant isolation, upload scanning, mapping profile, event sink, audit sink, or redaction checks fail.

## Dependencies And Order

### Required Before Implementation

| Spec | Needed For |
|---|---|
| V2-001 | Release, migration, smoke, rollback, and evidence baseline. |
| V2-004 | API, RLS, tenant context, worker tenancy, idempotency. |
| V2-026 | Protected-action registry, shared step-up guard, two-person approval source of truth, generated action constants, denial/audit coverage, and oasdiff/Spectral route-diff gates for high-risk BYO sync routes. |
| V2-024 | Canonical catalog/listing/inventory model and source metadata extension point. |
| V2-025 | Import validation, quarantine, moderation, dedup, and approved canonical apply workflow. |
| V2-029 | Manual/file export upload safety, object ownership, malware scan, retention, signed download controls. |
| V2-032 | BYO-ERP Phase 1 profile, source registry, flags, mode gates, hard forbiddances. |
| V2-035 | Active deterministic mapping profile and drift remap entrypoint. |
| V2-048 | Feature flags and kill switches. |
| V2-050 | Versioned routes, OpenAPI, stable errors. |
| V2-051 | Event schema registry. |
| V2-052 | Audit/export/report retention hooks. |

Dependency proof is a release-blocking input, not an assumption. Before any V2-036 implementation branch begins, the release gate must attach one artifact per dependency with `spec_id`, implemented version, migration status, API/event/schema registry version, test evidence link, rollback evidence link, owner approval, and `valid_until`. If an artifact is missing, expired, or rejected, V2-036 remains blocked and all flags stay disabled.

Repo default: V2-036 engineering start and production-tenant enablement require approved, unexpired readiness artifacts for V2-001, V2-004, V2-026, V2-024, V2-025, V2-029, V2-032, V2-035, V2-048, V2-050, V2-051, and V2-052. Each artifact must include `spec_id`, implemented version, migration status, API/event/schema registry version where applicable, test evidence link, rollback evidence link, owner approval, `valid_until`, and `tenant_id` when tenant-specific. The V2-026 artifact must include registry seed rows/action keys, generated constants, shared-guard tests, target/tenant binding fixtures, denial/audit evidence, V2-004 route metadata, and oasdiff/Spectral route-diff output for every protected route listed here. Missing, unknown, stale, rejected, expired, or tenant-mismatched dependency evidence blocks enablement and returns `erp_sync_dependency_not_ready` where applicable.

Repo default: a shared V2-052 approval docket is reusable for V2-036 only when it has explicit rows for dependency readiness, deletion/redaction behavior, legal hold, DSAR/export behavior, support access policy, owner approvals, test evidence, rollback evidence, and valid-until or review dates.

### Release-Cut Build-Start Patch - 2026-06-16

V2-036 build start may proceed after the named dependency artifacts above exist and are attached for candidate materialization use, with all reconciliation flags default-off. The first stable release slice is limited to manual-upload source snapshots after V2-033 staging, staging-ref fixtures, safe snapshot metadata, deterministic candidate-materialization jobs, conflict reports, reconciliation reports, and report-only exports against seeded or already-approved Zapna canonical state.

This build-start path does not enable any production tenant. Production tenant enablement remains blocked until dependency artifacts are approved and unexpired for the tenant, support/security/readiness gates pass, reconciliation smoke evidence exists, dashboards and alerts are live, rollback evidence is attached, and the production gate checklist passes.

No V2-036 implementation may write back to an ERP/POS, mutate stock, mutate active catalog/listing/price/tax/order/payment/refund/invoice/fulfillment state, act as live checkout authority, accept a public ERP endpoint, open ODBC/database connections, require a merchant-local agent, perform direct ERP HTTP/API calls, or auto-apply canonical changes. Conflict actions may create owning-workflow requests only; canonical apply remains owned by V2-025/V2-024 and requires human-approved inputs.

### Follow-On Or Conditional

| Spec | Relationship |
|---|---|
| V2-033 | Parser/staging owner for all file sources, including generic manual CSV/XLSX; adapter certification/conformance owner for future adapter-certified and source-specific snapshot producers. |
| V2-034 | Optional future local-agent transport only; not required for manual export first build. |
| V2-037 | Onboarding/dry-run/owner consent consumer. |
| V2-013/V2-030 | Operator/admin UI surfaces. |

### Source Snapshot Acceptance Gates

Manual/file export remains the only enabled Phase 1 snapshot origin. V2-036 does not approve, evaluate, certify, select adapters, parse raw uploads, or own staging. Simple manual templates `manual_export_csv` and `manual_export_xlsx` require V2-032 registry approval, finalized V2-029 upload evidence, and V2-033 `source_file_id`, `batch_id`, internal tenant-scoped `staging_ref_set`, and lineage summary; they do not require V2-033 adapter certification. Source-specific file export templates such as `tally_file_export`, and any source carrying `adapter_id`, `dialect_id`, or `adapter_certification_id`, require current V2-033 certification before V2-036 accepts them as adapter-certified snapshots.

Required evidence before V2-036 accepts any source snapshot:

- V2-032 registry entry is enabled for the current rollout phase, read-only, writeback-forbidden, and not future-scope without an accepted future spec.
- V2-033 staging evidence is current for the source, `source_file_id`, `batch_id`, internal tenant-scoped `staging_ref_set`, `staging_ref_set_hash`, lineage summary, parser version, validator version, fixture bundle, and tenant or rollout scope. Adapter certification evidence is additionally required only when the source is adapter-certified.
- Snapshot provenance proves the origin: V2-029 finalized upload plus V2-033 `source_file_id`/`batch_id`/`staging_ref_set`/lineage summary for Phase 1 manual exports, or a future accepted provenance contract for local-agent/direct ERP HTTP/API snapshots.
- Source digest, stream coverage, source registry identity, and tenant/outlet/company/location source scope are present and immutable; mapping profile identity is stored on the sync job, import candidate, and reconciliation run that consume the source snapshot.
- Owner approval evidence has named owner, approver, scope, expiry, rollback owner, and support handoff.

Direct ERP HTTP/API snapshots, whether vendor-hosted, merchant-hosted, Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe, plus OAuth/API-key flows, vendor webhooks, connector marketplace entries, and third-party connector runtime loading are not Phase 1 V2-036 scope. V2-036 may store future-compatible references, but must reject those origins until a separate accepted spec enables them. These gates do not close BD-036-001 or any gate requiring real dependency readiness, merchant fixtures, production credentials, support readiness, or production smoke evidence.

## Data Model

### `erp_source_snapshot`

Immutable source artifact identity and provenance metadata only. Raw files stay in V2-029 storage; parsed/staged file output lives behind V2-033-owned staging references. Mapping profile choices live on the sync job, import candidate, or reconciliation run that consumes the snapshot.

| Field | Requirement |
|---|---|
| `snapshot_id` | UUID primary key. |
| `tenant_id` | Required RLS key. |
| `source_registry_entry_id` | Required immutable PK reference to the V2-032 registry entry that produced or authorized the snapshot. |
| `source_key` | Stable unique natural key from V2-032, such as `manual_export_csv`, `manual_export_xlsx`, or a future registered read-only source key. |
| `source_scope_type` | Required immutable enum `tenant`, `outlet`, `source_company`, `source_location`, or `source_company_location`, derived from the V2-032 registry scope and V2-033 tenant mapping. |
| `source_scope_hash` | Required immutable HMAC-SHA256 over `tenant_id`, `source_registry_entry_id`, `source_scope_type`, and normalized scope values. Used for duplicate detection, events, and safe logs instead of raw source labels. |
| `outlet_id` | Nullable tenant-scoped outlet reference when the snapshot is outlet-scoped. Required when `source_scope_type=outlet`; otherwise null unless a future accepted scope contract requires it. |
| `source_company_fingerprint`, `source_location_fingerprint` | Nullable safe fingerprints from V2-033 tenant mapping when the source export is company- or location-scoped. Raw company/location names are never stored. |
| `source_contract_version` | Server-derived from V2-032 registry evidence and V2-033 staging/certification evidence. |
| `transport_origin` | `manual_upload` in Phase 1. `file_drop`, `local_agent`, and `direct_erp_http_api` are future-only unless separately accepted. |
| `snapshot_provenance_id` | Immutable provenance reference. For V2-029-backed snapshots this is the finalized upload reference; future origins must supply an accepted provenance contract. |
| `source_file_id`, `batch_id`, `staging_ref_set`, `staging_ref_set_hash` | Required V2-033 references for every Phase 1 file source, including generic manual CSV/XLSX. `staging_ref_set` is an internal tenant-scoped service payload only; events, metrics, logs, and analytics carry only `staging_ref_set_hash` and safe lineage summaries. V2-036 consumes these references and lineage summaries, not raw upload bytes. |
| `source_lineage_summary` | Required safe V2-033 lineage summary for every Phase 1 file source: parser version, validator version, row counts, fixture/certification hashes when present, and safe reason counts only. |
| `adapter_id`, `dialect_id` | Server-derived and nullable for simple manual uploads; required when a V2-033 certification record produced the snapshot. |
| `adapter_certification_id` | Server-derived and null for simple manual sources; required when parser/dialect certification is needed. |
| `adapter_operation_class` | Server-derived closed read-only operation class copied from registry/certification evidence for audit. |
| `approval_evidence_id` | Server-derived current registry/certification/owner approval evidence used for snapshot acceptance. |
| `upload_id` | Required only for V2-029-backed snapshots. Future separately approved origins use `snapshot_provenance_id` and must leave `upload_id` null unless the future provenance contract also references V2-029. |
| `source_snapshot_digest` | SHA-256 digest from V2-033 lineage over normalized source output and declared stream metadata; V2-036 verifies the digest reference but does not hash raw upload bytes. |
| `declared_exported_at` | Nullable source timestamp declared by upload metadata or V2-033 lineage summary. |
| `received_at` | Snapshot accepted timestamp; for V2-029-backed snapshots this is after upload-finalized evidence and V2-033 staging evidence are both present. |
| `stream_set` | Non-empty unique array containing `catalog`, `price`, and optionally `inventory`. `catalog_price_only` and `inventory_deferred_local_agent` profiles must omit `inventory` and carry `stock_unavailable_reason`; missing inventory is not a snapshot rejection. |
| `status` | `received`, `materializing_candidates`, `candidates_materialized`, `rejected`, `reconciled`, `archived`. |
| `safe_summary` | JSONB counts and safe reason codes only. |

Constraints:

- Unique `(tenant_id, source_registry_entry_id, source_scope_type, source_scope_hash, source_snapshot_digest)`.
- `source_registry_entry_id` and `source_key` must resolve to the same enabled V2-032 registry row; payloads carrying both fail closed on mismatch.
- `source_scope_type`, `source_scope_hash`, `outlet_id`, `source_company_fingerprint`, and `source_location_fingerprint` are immutable after snapshot creation and must match the V2-032/V2-033 source scope evidence. Scope-specific fields that do not apply must be null.
- Raw rows, credentials, customer PII, payment data, and voucher bodies are not stored here.
- Direct public ERP endpoint metadata is rejected before snapshot creation.
- V2-036 rejects any snapshot whose V2-032 registry entry is missing, stale, disabled, future-scope without an accepted spec, not read-only, writeback-capable, or outside the current tenant rollout phase. It also rejects snapshots whose required V2-033 staging references or lineage summaries are missing or stale, and adapter-certified snapshots whose V2-033 certification evidence is missing or stale.
- Vendor documentation URLs, fork URLs, license evidence, auth models, and security review state live in V2-032/V2-033 and must not be duplicated in V2-036 rows.

V2-033 handoff shape for `staging_ref_set`:

```json
{
  "schema_version": "v2_033.staging_ref_set.v1",
  "tenant_id": "uuid",
  "source_file_id": "esf_...",
  "batch_id": "eib_...",
  "row_ref_mode": "accepted_staging_rows",
  "staging_row_refs": [
    {
      "staging_row_id": "uuid",
      "source_row_ref": "opaque-v2-033-ref",
      "row_normalized_digest": "sha256:<hex>",
      "validation_status": "accepted"
    }
  ],
  "counts": {
    "accepted": 0,
    "mapping_required": 0,
    "rejected": 0,
    "quarantined": 0
  },
  "safe_lineage_summary_digest": "sha256:<hex>"
}
```

The `staging_ref_set` payload is accepted only over tenant-authenticated service/API boundaries and is never emitted in V2-051 events, analytics, metrics, traces, logs, or export files. V2-036 validates that `tenant_id`, `source_file_id`, `batch_id`, row counts, and `safe_lineage_summary_digest` match V2-033 evidence, then derives and stores `staging_ref_set_hash` for idempotency, event payloads, and support-safe diagnostics.

### `erp_sync_cursor`

Durable cursor for approved source snapshot processing. Phase 1 cursors are manual/file export cursors; future local-agent or direct ERP HTTP/API cursors require separate accepted provenance contracts.

| Field | Requirement |
|---|---|
| `cursor_id` | UUID primary key. |
| `tenant_id` | Required RLS key. |
| `source_key` | Registered source key. |
| `stream` | `catalog`, `price`, `inventory`, or `reconciliation`. |
| `cursor_kind` | `source_artifact`, `file_row`, or future `provenance_opaque`. |
| `snapshot_id` | Current source snapshot for file/manual cursors. |
| `cursor_value` | Encrypted opaque cursor or JSON `{ row_number, last_sort_key_hash, last_row_digest }`. |
| `cursor_hash` | SHA-256 hash for logs and idempotency. |
| `source_snapshot_digest` | Snapshot digest linked to the cursor. |
| `source_high_watermark_at` | Max accepted source observed/export timestamp, falling back to `received_at`. |
| `generation` | Increments on new full export, mapping profile change, or manual reset. |
| `state` | `idle`, `leased`, `paused`, `needs_full_rematerialization`, `dead_lettered`. |
| `lease_owner`, `lease_expires_at` | Worker lease data. |
| `last_success_at`, `last_attempt_at` | Operational timestamps. |
| `last_error_code`, `last_error_hash` | Safe error metadata. |

Cursor rules:

- Cursor identity is unique per `(tenant_id, source_key, stream)`.
- Null cursor means materialize candidates from the start of the V2-033 staging reference set.
- File/manual cursor advancement is atomic with persisted candidate rows and report rows.
- Adapter cursors are opaque and future-only; workers store and hash them but do not parse raw source data.
- A new source snapshot digest starts a new generation.
- A stale source snapshot cannot overwrite newer candidate/canonical evidence; it creates a `stale_source_snapshot` conflict.
- Running workers lock one cursor row and one tenant unit at a time.

### `erp_sync_job`

| Field | Requirement |
|---|---|
| `job_id` | UUID primary key. |
| `tenant_id` | Required RLS key. |
| `snapshot_id`, `cursor_id` | Required for candidate materialization and reconciliation jobs. |
| `stream` | `catalog`, `price`, `inventory`, or `reconciliation`. |
| `mode` | `candidate_materialization`, `future_provenance_candidate_materialization`, `full_rematerialization`, `reconciliation_snapshot`, `operator_replay`. |
| `direction` | Always `source_to_zapna_candidates` for source processing; never `zapna_to_erp`. |
| `mapping_profile_id`, `mapping_profile_version` | Required for jobs that map, materialize candidates, rematerialize, or reconcile a source snapshot. |
| `idempotency_record_scope`, `idempotency_record_ref_hash` | Required as safe audit metadata derived from the shared V2-004 record or worker-owned derived record; not request authority. |
| `cursor_hash_before`, `cursor_hash_after` | Required around success. |
| `status` | `queued`, `leased`, `running`, `completed`, `completed_with_conflicts`, `failed_retryable`, `failed_terminal`, `dead_lettered`, `cancelled`. |
| `rows_seen`, `rows_materialized`, `rows_held`, `rows_dropped`, `rows_failed` | Required counters. |
| `started_at`, `finished_at`, `error_code`, `error_hash`, `dlq_reason` | Operational metadata. |

### `erp_import_candidate`

Materialized candidate only. It is not active canonical state.

| Field | Requirement |
|---|---|
| `candidate_id` | UUID primary key. |
| `tenant_id` | Required RLS key. |
| `snapshot_id`, `job_id` | Required provenance. |
| `erp_item_code` | Required source identity. |
| `target_entity` | `master_product`, `store_listing`, `price`, `inventory`, `tax_hint`. |
| `target_id` | Nullable until matched. |
| `candidate_digest` | Hash of normalized mapped candidate. |
| `canonical_current_digest` | Hash of current Zapna canonical state, if any. |
| `mapping_profile_id`, `mapping_profile_version` | Required. |
| `validation_status` | `valid`, `needs_review`, `invalid`, `ignored`. |
| `review_status` | `unreviewed`, `approved_for_apply_request`, `rejected`, `sent_to_mapping_review`, `superseded`. |
| `safe_diff_summary` | JSONB with safe field-level deltas and reason codes. |

### `erp_sync_conflict`

| Field | Requirement |
|---|---|
| `conflict_id` | UUID primary key. |
| `tenant_id` | Required RLS key. |
| `snapshot_id`, `job_id` | Required provenance. |
| `candidate_id` | Nullable for batch-level conflicts. |
| `conflict_type` | Enumerated below. |
| `severity` | `info`, `warning`, `p1`, `p0`. |
| `status` | `open`, `triaged`, `approved_for_apply_request`, `rejected`, `ignored`, `sent_to_mapping_review`, `resolved`, `dead_lettered`. |
| `owner_queue` | `operator`, `integrations`, `mapping`, `security`, `tax`, `support`. |
| `current_canonical_digest`, `source_candidate_digest` | Nullable hashes. |
| `details` | Scrubbed JSONB, no raw payloads or secrets. |
| `resolution_action`, `resolution_reason` | Required when resolved. |
| `created_at`, `resolved_at` | Required/nullable. |

Conflict types:

- `mapping_missing`
- `mapping_ambiguous`
- `mapping_profile_drift`
- `duplicate_erp_item_code`
- `duplicate_barcode`
- `stale_source_snapshot`
- `stale_observed_at`
- `source_row_deleted`
- `negative_stock`
- `inventory_delta_threshold_exceeded`
- `uom_conversion_missing`
- `price_source_validation_failed`
- `price_delta_threshold_exceeded`
- `mrp_delta_threshold_exceeded`
- `gst_or_hsn_source_validation_failed`
- `canonical_missing`
- `source_missing`
- `adapter_payload_invalid`
- `ownership_violation`
- `transport_not_allowed`

### Safe JSONB Schemas And Reason Codes

All JSONB payloads in V2-036 are bounded, redacted, and schema-versioned. They may contain counts, enum reason codes, digests, timestamps, and display-safe field names only. They must not contain raw ERP rows, source file bytes, customer PII, payment data, voucher bodies, credentials, tokens, PAN, GSTIN tied to a person, cursor plaintext, addresses, phone numbers, emails, or free-form source payload excerpts.

Common limits:

| Payload | Max Size | Max Array Length | Free Text |
|---|---:|---:|---|
| `safe_summary` | 8 KB | 50 | Not allowed. |
| `safe_diff_summary` | 16 KB | 100 | Not allowed. |
| `erp_sync_conflict.details` | 16 KB | 100 | Operator note is allowed only through `resolution_reason.comment`, max 500 chars, redacted before storage. |
| `resolution_reason` | 2 KB | 20 | `comment` optional, max 500 chars, no raw source values. |
| Audit payload | 8 KB | 50 | Not allowed except safe admin reason text, max 500 chars. |
| Export row | 4 KB per row | Not applicable | Not allowed. |

`safe_summary` schema:

```json
{
  "schema_version": "erp_safe_summary.v1",
  "streams": ["catalog", "price"],
  "stock_unavailable_reason": "tally_agent_required",
  "row_counts": {
    "seen": 0,
    "source_validated": 0,
    "candidates_materialized": 0,
    "held": 0,
    "dropped": 0,
    "failed": 0
  },
  "reason_counts": {
    "mapping_missing": 0
  },
  "source_time": {
    "declared_exported_at": "2026-06-15T00:00:00Z",
    "received_at": "2026-06-15T00:00:00Z"
  },
  "digests": {
    "source_snapshot_digest": "sha256:<hex>",
    "mapping_profile_digest": "sha256:<hex>"
  }
}
```

`safe_diff_summary` schema:

```json
{
  "schema_version": "erp_safe_diff_summary.v1",
  "field_deltas": [
    {
      "field_class": "price",
      "field_name": "selling_price_paise",
      "delta_type": "value_delta",
      "source_digest": "sha256:<hex>",
      "canonical_digest": "sha256:<hex>",
      "numeric_delta": 1000,
      "unit": "paise",
      "reason_code": "price_delta_threshold_exceeded"
    }
  ],
  "recommended_action": "request_new_export"
}
```

`erp_sync_conflict.details` schema:

```json
{
  "schema_version": "erp_sync_conflict_details.v1",
  "reason_code": "mapping_missing",
  "field_class": "mapping",
  "field_names": ["erp_item_code"],
  "source_snapshot_digest": "sha256:<hex>",
  "candidate_digest": "sha256:<hex>",
  "canonical_digest": "sha256:<hex>",
  "threshold": {
    "name": "price_delta_warning_paise",
    "configured_value": 1000,
    "observed_value": 1500,
    "unit": "paise"
  },
  "owner_hint": "mapping"
}
```

Allowed reason codes are exactly the conflict types listed above plus `source_schema_invalid`, `source_required_column_missing`, `mapping_profile_required`, `source_snapshot_duplicate`, `source_snapshot_stale`, `cursor_generation_conflict`, `canonical_apply_required`, `auto_apply_forbidden`, `writeback_forbidden`, `public_transport_denied`, `export_rate_limited`, `export_too_large`, `dependency_not_ready`, and `tenant_threshold_override_rejected`.

`resolution_reason` schema:

```json
{
  "schema_version": "erp_resolution_reason.v1",
  "reason_code": "request_new_export",
  "comment": "Safe operator note with no raw source values.",
  "requested_owner_queue": "operator"
}
```

Audit payload schema:

```json
{
  "schema_version": "erp_sync_audit.v1",
  "event_name": "erp_sync.conflict_resolved.v1",
  "tenant_id": "uuid",
  "actor_id": "uuid-or-system",
  "actor_type": "tenant_owner|operator|platform_admin|system",
  "privacy_class": "restricted_audit_merchant_operational",
  "capability": "erp_sync.review",
  "resource_type": "erp_sync_conflict",
  "resource_id": "uuid",
  "source_key": "manual_export_csv",
  "snapshot_id": "uuid",
  "job_id": "uuid",
  "run_id": "uuid",
  "action": "request_new_export",
  "reason_code": "request_new_export",
  "result": "allowed|denied|failed",
  "error_code": null,
  "correlation_id": "uuid",
  "idempotency_key_hash": "sha256:<hex>",
  "created_at": "2026-06-15T00:00:00Z"
}
```

Export row schema is defined in the reconciliation export section. Redaction tests must include fixtures with raw ERP descriptions, phone numbers, email addresses, voucher numbers, access tokens, cursor plaintext, and customer/payment-like values and prove they are absent from JSONB, logs, traces, events, metrics, audit payloads, and CSV exports.

### `external_reconciliation_run` And `external_reconciliation_item`

Runs compare one `source_snapshot_id + source_snapshot_digest + mapping_profile_id` tuple to Zapna canonical state and prior approved import snapshots.

Required run fields:

- `run_id`, `tenant_id`, `snapshot_id`, `mapping_profile_id`, `mapping_profile_version`, `trigger`, `status`, `idempotency_record_scope`, `idempotency_key_hash`
- `source_snapshot_digest`, `canonical_snapshot_digest`, `previous_approved_snapshot_digest`
- counts for SKU, missing in Zapna, missing in source, quantity deltas, price deltas, mapping conflicts, stale rows, and V2-033 source validation errors
- `requested_by_actor_id`, `started_at`, `finished_at`, `error_code`, `error_hash`

Required item fields:

- `item_id`, `tenant_id`, `run_id`, `candidate_id`, `erp_item_code`, `target_id`
- `field_class`: `catalog`, `price`, `inventory`, `gst_hsn`, `uom`, `mapping`. `inventory` rows are emitted only when the source profile includes inventory; catalog/price-only profiles use `stock_unavailable_reason` summary fields instead of failing the run.
- `delta_type`: `match`, `missing_in_zapna`, `missing_in_source`, `value_delta`, `stale_source`, `source_validation_failed`, `held_for_review`
- digests for source and canonical values
- `quantity_delta_milliunits`, `price_delta_paise`
- `severity`, `recommended_action`, `captured_at`

## Reconciliation Reports And Export

Recommended action enum:

- `none`
- `acknowledge_report_only`
- `request_new_export`
- `send_to_mapping_review`
- `create_import_apply_request`
- `reject_candidate`
- `suppress_via_catalog_workflow`
- `mark_ignored`

Recommended actions are advisory until an authorized actor submits a conflict resolution action. They do not mutate active canonical commerce state.

Run ordering:

- List reconciliation runs by `started_at desc`, `run_id desc`.
- Within equal timestamps, UUID byte ordering is the deterministic tie-breaker.
- A run summary count is generated from persisted `external_reconciliation_item` rows only; live recomputation during read/export is forbidden.

Item and CSV ordering:

1. `severity_rank` ascending where `p0=0`, `p1=1`, `warning=2`, `info=3`.
2. `field_class` ascending by enum order `mapping`, `catalog`, `price`, `inventory`, `gst_hsn`, `uom`.
3. `delta_type` ascending by enum order `source_validation_failed`, `held_for_review`, `missing_in_zapna`, `missing_in_source`, `stale_source`, `value_delta`, `match`.
4. `erp_item_code_sort_key` ascending, normalized by trimming, Unicode NFC, uppercase, and bytewise UTF-8 comparison.
5. `target_id` ascending with nulls last.
6. `candidate_id` ascending.
7. `item_id` ascending.

CSV export schema version `erp_reconciliation_export.v1` uses these exact columns in this order:

| Column | Source | Format |
|---|---|---|
| `run_id_hash` | HMAC-SHA256 over `external_reconciliation_run.run_id` using reporting key | `hmac_sha256:<hex>`. |
| `item_id_hash` | HMAC-SHA256 over `external_reconciliation_item.item_id` using reporting key | `hmac_sha256:<hex>`. |
| `tenant_id_hash` | HMAC-SHA256 over tenant id using reporting key | `hmac_sha256:<hex>`. |
| `snapshot_id_hash` | HMAC-SHA256 over run snapshot id using reporting key | `hmac_sha256:<hex>`. |
| `source_key` | Snapshot source key | Enum string. |
| `source_snapshot_digest` | Run source digest | `sha256:<hex>`, never raw data. |
| `mapping_profile_id_hash` | HMAC-SHA256 over reconciliation run mapping profile id using reporting key | `hmac_sha256:<hex>`. |
| `mapping_profile_version` | Reconciliation run mapping profile version | Integer string. |
| `erp_item_code_hash` | HMAC-SHA256 over `erp_item_code` | `hmac_sha256:<hex>`; raw item code is not exported. |
| `target_entity` | Candidate target entity | Enum string or empty string. |
| `target_id_hash` | HMAC-SHA256 over candidate target id when present | `hmac_sha256:<hex>` or empty string. |
| `field_class` | Item field class | Enum string. |
| `delta_type` | Item delta type | Enum string. |
| `severity` | Item severity | `p0`, `p1`, `warning`, or `info`. |
| `recommended_action` | Item recommended action | Enum string above. |
| `quantity_delta_milliunits` | Item quantity delta | Base-10 integer string, empty if null. |
| `price_delta_paise` | Item price delta | Base-10 integer string, empty if null. |
| `source_digest` | Item source digest | `sha256:<hex>` or empty string. |
| `canonical_digest` | Item canonical digest | `sha256:<hex>` or empty string. |
| `reason_code` | Safe reason code | Enum string. |
| `captured_at` | Item captured timestamp | RFC 3339 UTC with millisecond precision. |

Formatting rules:

- CSV is UTF-8, comma-delimited, CRLF line endings, always includes the header row, and quotes fields using RFC 4180.
- Null values render as empty strings except numeric deltas, which render as empty strings when null and base-10 integer strings when present.
- Money is always paise, quantity is always milliunits, percentages are not exported.
- Timestamps are UTC RFC 3339 with millisecond precision, for example `2026-06-15T06:30:00.000Z`.
- Hash values are lowercase algorithm-prefixed strings.
- Exports must not include raw ERP item codes, raw source values, raw canonical values, customer data, payment data, credentials, voucher bodies, or cursor plaintext.

Export behavior:

- Synchronous CSV is allowed only when the filtered result has at most 10,000 rows and the generated file is at most 25 MB.
- Larger exports return an export job pointer and are generated by `erp_sync_report_export`.
- The hard maximum export size is 250,000 rows or 250 MB; requests above either limit fail with `erp_reconciliation_export_too_large`.
- Export files expire after 7 days and use V2-052 signed download controls.
- Each export request is audited with actor, tenant, run, filter set hash, row count, file size, decision, and rate-limit state.

Golden fixtures:

- `erp_reconciliation_export_v1_small` contains one row for every `field_class`, every `delta_type`, null and non-null numeric fields, equal sort-key tie-breakers, and all recommended actions.
- `erp_reconciliation_export_v1_redaction` contains source values that look like phone numbers, emails, tokens, voucher numbers, payment ids, PAN/GSTIN-like values, and raw cursor strings; expected output contains only hashes, enums, counts, and empty strings.
- Contract tests must compare exact bytes including header order, row order, CRLF endings, timestamp formatting, hash prefixes, null rendering, and absence of forbidden values.

## Drift Thresholds

Defaults create report severity and review tasks only. They do not apply changes.

| Drift | Default Threshold | Severity |
|---|---|---|
| Price delta | Greater than 50 percent or 5000 paise, whichever is lower | `p1` |
| Price delta | Greater than 10 percent or 1000 paise, whichever is lower | `warning` |
| MRP delta | Any MRP decrease below current selling price or source validation failure | `p1` |
| Inventory delta | Greater than 25 percent or 25 units / 25000 milliunits | `p1` |
| Inventory delta | Greater than 10 percent or 5 units / 5000 milliunits | `warning` |
| Negative source stock | Any negative source quantity | `warning`; checkout availability is never increased from it |
| HSN/GST source validation failure | Any V2-033 source validation failure for an active taxable listing | `p1` |
| UOM mapping missing | Required UOM missing or changed | `p1` |
| Required mapping missing/type changed | Any required mapping failure | `p1` |
| Stale source snapshot | Export timestamp older than the configured cadence by 2x or older than the last accepted snapshot | `warning`; `p1` after 3 consecutive stale snapshots |
| Public ERP transport evidence | Any accepted config/source indicating public ERP access | `p0` |
| Conflict spike | More than 5x trailing 7-day same-hour baseline | Alert `p2` |

Default source cadence:

| Stream | Default Expected Cadence | Warning Lag | P1 Lag |
|---|---:|---:|---:|
| `catalog` | 24 hours | 48 hours | 72 hours or 3 consecutive stale snapshots |
| `price` | 12 hours | 24 hours | 36 hours or 3 consecutive stale snapshots |
| `inventory` | 6 hours | 12 hours | 18 hours or 3 consecutive stale snapshots |
| `reconciliation` | 24 hours | 48 hours | 72 hours |

Tenant threshold override schema:

```json
{
  "schema_version": "erp_sync_threshold_override.v1",
  "tenant_id": "uuid",
  "source_key": "manual_export_csv",
  "stream": "price",
  "price_warning_paise": 1000,
  "price_p1_paise": 5000,
  "price_warning_percent": 10,
  "price_p1_percent": 50,
  "inventory_warning_milliunits": 5000,
  "inventory_p1_milliunits": 25000,
  "inventory_warning_percent": 10,
  "inventory_p1_percent": 25,
  "expected_cadence_minutes": 720,
  "effective_from": "2026-06-15T00:00:00Z",
  "expires_at": "2026-07-15T00:00:00Z",
  "approval_artifact_id": "uuid",
  "rollback_to_config_id": "uuid"
}
```

Override bounds:

- `price_warning_paise` must be between 100 and 5000.
- `price_p1_paise` must be between `price_warning_paise` and 20000.
- `price_warning_percent` must be between 1 and 25.
- `price_p1_percent` must be between `price_warning_percent` and 75.
- `inventory_warning_milliunits` must be between 1000 and 25000.
- `inventory_p1_milliunits` must be between `inventory_warning_milliunits` and 100000.
- `inventory_warning_percent` must be between 1 and 25.
- `inventory_p1_percent` must be between `inventory_warning_percent` and 75.
- `expected_cadence_minutes` must be between 60 and 1440 for inventory, 360 and 2880 for price, and 720 and 10080 for catalog.
- `expires_at` is required and cannot be more than 90 days after `effective_from`.

Tenant-specific thresholds require product owner, SRE owner, and privacy/data governance owner approval, V2-048 flag control, candidate-materialization evidence against sanitized tenant fixtures, and a rollback config id. Invalid, expired, unapproved, or out-of-bounds overrides fail closed with `tenant_threshold_override_rejected` and the default thresholds remain active. Thresholds cannot authorize automatic active canonical writes.

## API Contract

All routes require bearer auth, tenant/object checks, stable error envelopes, and `Idempotency-Key` for mutating HTTP requests. Mutating routes may accept optional `X-Request-ID` only as a V2-004 correlation hint; the server generates a correlation id when the header is absent and returns it as `correlation_id` in response and problem envelopes. `X-Request-ID` and `correlation_id` are never idempotency keys, fingerprint inputs, business dedupe keys, or workflow identity. API producer and owner is Integrations Backend. Consumers are tenant owner tools, operator tools, platform admin tools, background jobs, V2-037 onboarding, V2-025 import apply, V2-051 event registry, and V2-052 audit/export retention. Privacy class is operational merchant data; raw ERP payloads, customer PII, payment data, credentials, voucher bodies, and cursor plaintext are never returned.

High-risk mutating or support/admin-sensitive routes must consume V2-026 through the shared protected-action guard. V2-004 route metadata and the OpenAPI artifact must mark each protected route with `x-zapna-protected-action`, `x-zapna-action-key`, `x-zapna-capability`, `x-zapna-target-binding`, `x-zapna-tenant-binding`, `x-zapna-step-up-required`, and `x-zapna-two-person-policy` when required. The oasdiff plus Spectral route-diff/route-drift gates must fail on unregistered protected routes, ad hoc action strings, missing generated constants, missing target/tenant binding fixtures, or missing denial/audit coverage.

Common JSON response envelope:

```json
{
  "data": {},
  "meta": {
    "correlation_id": "uuid",
    "schema_version": "erp_sync_api.v1",
    "next_cursor": null,
    "page_size": 50,
    "sort": "created_at_desc",
    "filters_hash": "sha256:<hex>"
  }
}
```

Common error envelope:

```json
{
  "error": {
    "code": "erp_sync_disabled",
    "message": "Stable operator-safe message.",
    "correlation_id": "uuid",
    "resource_type": "erp_sync_job",
    "resource_id": "uuid",
    "retryable": false,
    "details": {
      "schema_version": "erp_sync_error_details.v1",
      "reason_code": "dependency_not_ready"
    }
  }
}
```

Errors must use HTTP 400 for invalid schema or filters, 401 for missing auth, 403 for capability or tenant denial, 404 for non-visible resources, 409 for idempotency or cursor conflicts, 422 for finalized-upload, mapping, stale snapshot, or forbidden transport validation failures, 423 for paused sources, 429 for export rate limits, 503 for disabled flags or missing dependency evidence, and 500 only for unclassified server failures. All 4xx and 5xx responses emit audit events for mutating requests and security-sensitive denials.

Pagination and sorting:

- List routes accept `page_size` integer 1 to 100, default 50, and `page_cursor` opaque string from the previous response.
- Filters are exact-match enums or UUIDs; unknown filters fail with HTTP 400.
- Date filters use inclusive `created_at_from` and exclusive `created_at_to` UTC RFC 3339 timestamps.
- Sort values are route-specific and deterministic; if omitted, each route's default sort below is used.
- Responses include `filters_hash` over canonicalized filters and sort. CSV export requests persist the same hash.

Per-route schemas:

| Method | Path | Capability | Request Schema | Response Schema | Filters And Sort | Primary Errors |
|---|---|---|---|---|---|---|
| GET | `/v1/operator/erp-sync/status` | `erp_sync.read` | Query `source_key?`, `stream?`, `include_queue_counts?=true`. | `StatusResponse`: tenant flags, per-source state, latest snapshot summary, cursor summaries, latest reconciliation summary, queue counts. | No pagination. Sort sources by `source_key asc`, cursors by stream enum order. | `erp_sync_dependency_not_ready`, `erp_sync_disabled`. |
| POST | `/v1/operator/erp-sync/source-snapshots` | `erp_sync.run` | `SourceSnapshotRegisterRequest`: `source_registry_entry_id`, `source_key`, `source_scope_type`, scope fields (`outlet_id?`, `source_company_fingerprint?`, `source_location_fingerprint?`), `transport_origin`, `snapshot_provenance_id`, `upload_id?`, `source_file_id`, `batch_id`, internal tenant-scoped `staging_ref_set`, `source_lineage_summary`, `declared_exported_at?`, `stream_set`, `source_snapshot_digest`. Server derives `source_scope_hash`, `staging_ref_set_hash`, `source_contract_version`, adapter/certification fields, operation class, and approval evidence. | 201 `SourceSnapshotResponse`: persisted snapshot fields and queued candidate-materialization job id when enabled. | `Idempotency-Key` required. | `erp_sync_upload_not_finalized`, `erp_sync_public_transport_denied`, `idempotency.key_reuse`, `erp_sync_disabled`. |
| GET | `/v1/operator/erp-sync/jobs` | `erp_sync.read` | Query `status?`, `stream?`, `mode?`, `source_key?`, `snapshot_id?`, `created_at_from?`, `created_at_to?`, pagination. | `JobListResponse`: array of safe job summaries and page meta. | Default `created_at desc, job_id desc`; allowed `created_at_asc`, `status_created_at_desc`. | `erp_sync_dependency_not_ready`. |
| POST | `/v1/operator/erp-sync/jobs` | `erp_sync.run` | `JobStartRequest`: `mode`, `snapshot_id`, `mapping_profile_id`, `stream_set`, `reason`; `mode` is `candidate_materialization`, `future_provenance_candidate_materialization`, `full_rematerialization`, or `reconciliation_snapshot`. | 202 `JobResponse`: job id, status, idempotency hash, cursor hash before. | `Idempotency-Key` required. | `erp_sync_disabled`, `erp_sync_cursor_conflict`, `erp_sync_stale_snapshot`, `idempotency.key_reuse`. |
| GET | `/v1/operator/erp-sync/conflicts` | `erp_sync.review` | Query `status?`, `owner_queue?`, `severity?`, `conflict_type?`, `snapshot_id?`, `run_id?`, pagination. | `ConflictListResponse`: safe conflict rows with scrubbed details only. | Default `severity_rank asc, created_at asc, conflict_id asc`; allowed `created_at_desc`. | `erp_sync_dependency_not_ready`. |
| POST | `/v1/operator/erp-sync/conflicts/{conflict_id}/resolve` | `erp_sync.review` | `ConflictResolveRequest`: `action`, `resolution_reason`, optional `import_apply_request`, optional `catalog_suppression_request`, `expected_status`. | 200 `ConflictResolveResponse`: updated conflict, resulting owner queue, audit id, emitted event id, optional owning workflow request id. | `Idempotency-Key` required. | `erp_sync_conflict_transition_forbidden`, `erp_sync_canonical_apply_required`, `erp_sync_auto_apply_forbidden`, `idempotency.key_reuse`. |
| GET | `/v1/operator/erp-sync/reconciliation/runs` | `erp_sync.read` | Query `status?`, `trigger?`, `snapshot_id?`, `source_key?`, `created_at_from?`, `created_at_to?`, pagination. | `ReconciliationRunListResponse`: safe run summaries and counts. | Default `started_at desc, run_id desc`; allowed `started_at_asc`. | `erp_reconciliation_disabled`. |
| POST | `/v1/operator/erp-sync/reconciliation/runs` | `erp_sync.run` | `ReconciliationRunStartRequest`: `snapshot_id`, `mapping_profile_id`, `trigger`, optional `field_classes`. | 202 `ReconciliationRunResponse`: run id, status, idempotency hash. | `Idempotency-Key` required. | `erp_reconciliation_disabled`, `erp_sync_stale_snapshot`, `idempotency.key_reuse`. |
| GET | `/v1/operator/erp-sync/reconciliation/runs/{run_id}` | `erp_sync.read` | Query `field_class?`, `delta_type?`, `severity?`, `item_page_size?`, `item_page_cursor?`. | `ReconciliationRunDetailResponse`: run summary plus deterministic item page. | Item default sort is the report ordering defined above. | `erp_reconciliation_disabled`. |
| GET | `/v1/operator/erp-sync/reconciliation/runs/{run_id}/export.csv` | `erp_sync.export` | Query `format_version=erp_reconciliation_export.v1`, filters matching run detail, optional `async=true`. | 200 `text/csv` for synchronous export, or 202 `ExportJobResponse`: `export_id`, `status`, `row_count`, `expires_at`, `retry_after_seconds`. | CSV uses report ordering and persisted `filters_hash`. | `erp_reconciliation_export_too_large`, `erp_sync_export_rate_limited`. |
| POST | `/v1/admin/erp-sync/jobs/{job_id}/replay` | `erp_sync.replay` | `ReplayJobRequest`: `reason`, `replay_mode` `from_failure_cursor|from_start`, `expected_generation`. | 202 `JobResponse` with parent job id and replay job id. | `Idempotency-Key` required; platform admin reason required. | `erp_sync_cursor_conflict`, `erp_sync_disabled`, `idempotency.key_reuse`. |
| POST | `/v1/admin/erp-sync/sources/{source_key}/pause` | `erp_sync.pause` | `PauseSourceRequest`: `reason`, `pause_scope` `new_work|immediate_security_stop`, `expected_generation?`. | 200 `SourceControlResponse`: source state, paused_at, actor, affected cursors. | `Idempotency-Key` required. | `erp_sync_source_already_paused`, `idempotency.key_reuse`. |
| POST | `/v1/admin/erp-sync/sources/{source_key}/resume` | `erp_sync.pause` | `ResumeSourceRequest`: `reason`, `resume_streams`, `evidence_artifact_ids`, `expected_generation?`. | 200 `SourceControlResponse`: source state, resumed_at, actor, next required reconciliation. | `Idempotency-Key` required. | `erp_sync_dependency_not_ready`, `erp_sync_p0_conflict_open`, `idempotency.key_reuse`. |

Schema details:

- `SourceSnapshotRegisterRequest.source_key` is `manual_export_csv` or `manual_export_xlsx` in Phase 1. Future source keys are rejected unless the future source flag, source registry entry, certification evidence, and accepted transport spec are present.
- If `SourceSnapshotRegisterRequest` carries both `source_registry_entry_id` and `source_key`, V2-036 validates that they map to the same immutable V2-032 registry row before snapshot creation.
- `SourceSnapshotRegisterRequest.transport_origin` is `manual_upload` in Phase 1. `file_drop`, `local_agent`, and `direct_erp_http_api` are rejected unless separately accepted.
- `SourceSnapshotRegisterRequest.source_scope_type` and scope fields must match the immutable V2-032/V2-033 source scope. The server derives `source_scope_hash`; clients must not supply a precomputed hash.
- `source_contract_version`, `adapter_id`, `dialect_id`, `adapter_certification_id`, `adapter_operation_class`, and `approval_evidence_id` are server-derived from V2-032/V2-033 evidence and are not client-supplied fields.
- Simple manual templates require `adapter_certification_id=null` but still require V2-033 `source_file_id`, `batch_id`, internal tenant-scoped `staging_ref_set`, derived `staging_ref_set_hash`, and `source_lineage_summary`; adapter-certified templates require the same references plus current certification evidence. V2-036 never re-parses raw uploads.
- Raw `staging_ref_set` is accepted only on tenant-authenticated service/API payloads and is stored behind RLS for candidate materialization. V2-051 events, analytics payloads, logs, traces, metrics, and exports carry only `staging_ref_set_hash` and safe lineage summaries.
- `upload_id` is required only when `transport_origin=manual_upload` or another future V2-029-backed origin. Non-upload origins must supply `snapshot_provenance_id` from their accepted provenance contract.
- `stream_set` is a non-empty unique array containing only `catalog`, `price`, and optionally `inventory`. Tally catalog/price-only snapshots must be accepted with `stream_set=["catalog","price"]` plus `stock_unavailable_reason=tally_agent_required` or another approved reason.
- `reason` and `resolution_reason` use the schemas in the safe JSONB section.
- Mutating request bodies must not contain request-correlation identifiers. Clients that need correlation may send `X-Request-ID`; the server-generated or accepted value is returned as `correlation_id`.
- `import_apply_request` contains `candidate_ids`, `target_entities`, `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `mapping_profile_version`, `reason_code`, and server-assigned `source_conflict_action_generation`; the consumer is V2-025/V2-024 and V2-036 only creates the request. V2-037 may hand through the same `source_snapshot_id`, `source_snapshot_digest`, and `mapping_profile_id` tuple after dry-run/signoff.
- `catalog_suppression_request` contains `candidate_id`, `target_id`, `field_class`, `source_snapshot_id`, `source_snapshot_digest`, `reason_code`, and server-assigned `source_conflict_action_generation`; the consumer is the owning catalog workflow and V2-036 only creates the request.
- All mutation responses include `audit_id`, `event_id`, `idempotency_key_hash`, and `correlation_id`.

Allowed conflict resolution actions are the recommended action enum from the reconciliation section except `none`.

`create_import_apply_request` and `suppress_via_catalog_workflow` create requests in the owning workflow. They do not directly mutate active canonical rows from V2-036.

Stable error codes are `erp_sync_disabled`, `erp_sync_dependency_not_ready`, `erp_sync_upload_not_finalized`, `erp_sync_public_transport_denied`, `erp_sync_mapping_profile_required`, `erp_sync_canonical_apply_required`, `erp_sync_auto_apply_forbidden`, `erp_sync_writeback_forbidden`, `erp_sync_cursor_conflict`, `erp_sync_stale_snapshot`, `erp_sync_conflict_transition_forbidden`, `erp_sync_source_already_paused`, `erp_sync_p0_conflict_open`, `erp_reconciliation_disabled`, `erp_reconciliation_export_too_large`, `erp_sync_export_rate_limited`, V2-004 `idempotency.key_reuse`, and `tenant_threshold_override_rejected`.

### V2-026 Protected-Action Registry Alignment

These rows are required before protected V2-036 routes merge. Initial registry rows may be seeded in shadow mode for build-start, but production execution requires V2-026 enforce mode, generated constants, shared-guard consumption, and audit-write success before business logic runs.

| Protected action | Action key | Route or surface | Capability | Target binding | Tenant binding | Required policy | Route-gate and test coverage |
|---|---|---|---|---|---|---|---|
| Register source snapshot | `erp_sync_source_snapshot_register` | `POST /v1/operator/erp-sync/source-snapshots` | `erp_sync.run` | `tenant` plus `source_registry_entry_id + source_snapshot_digest` | Route/session tenant, V2-033 staging tenant, and V2-032 registry tenant scope must match | Owner/operator step-up for human callers; V2-037/system callers use service identity and cannot mint user proof | Registry row/action key, generated constant, V2-004 metadata, source digest target hash, tenant mismatch denial, audit event, oasdiff/Spectral route-diff fixture. |
| Start reconciliation run | `erp_reconciliation_run_start` | `POST /v1/operator/erp-sync/reconciliation/runs` | `erp_sync.run` | `resource` = tenant-scoped `snapshot_id + mapping_profile_id` | Snapshot tenant and mapping-profile tenant must match route/session tenant | Step-up for human-triggered production runs; scheduler uses service identity under tenant context | Registry row, target binding fixture, stale snapshot denial, tenant mismatch denial, audit/event fixture. |
| Resolve sensitive conflict/apply request | `erp_sync_conflict_sensitive_resolve` | `POST /v1/operator/erp-sync/conflicts/{conflict_id}/resolve` when action creates import-apply/suppression workflow or handles P0 conflict | `erp_sync.review` plus owning import capability when applicable | `resource` = conflict id plus requested owning-workflow action | Conflict tenant and target workflow tenant must match route/session tenant | Step-up for import-apply or P0 decisions; two-person when platform override policy is invoked | Registry/action key, generated constant, transition-denial fixture, no direct canonical write assertion, audit coverage. |
| Export reconciliation CSV | `erp_reconciliation_export_csv` | `GET /v1/operator/erp-sync/reconciliation/runs/{run_id}/export.csv` when it creates/regenerates an export or is invoked by support/admin | `erp_sync.export` | `resource` = run id plus `filters_hash` | Run tenant must match route/session tenant; support/admin requires case scope | Step-up for support/admin or regenerated/async export; tenant-owner cached read may use the lower-risk read policy if registry row allows | Registry row, generated constant, export redaction/audit fixture, rate-limit denial, route-diff fixture. |
| Replay DLQ/job | `erp_sync_job_dlq_replay` | `POST /v1/admin/erp-sync/jobs/{job_id}/replay` | `erp_sync.replay` | `resource` = job id plus replay generation | Job tenant must be loaded before token consume; platform case/reason required for cross-tenant support | Staff strong proof; two-person for P0/security/privacy DLQ replay | Registry row, same-actor denial where two-person applies, tenant mismatch denial, replay audit, route metadata. |
| Pause/resume source | `erp_sync_source_control` | `POST /v1/admin/erp-sync/sources/{source_key}/pause` and `POST /v1/admin/erp-sync/sources/{source_key}/resume` | `erp_sync.pause` | `tenant` plus `source_key + pause_scope/resume_streams` | Tenant/source rollout scope must match; platform case/reason required for support/admin | Staff strong proof for admin source controls; emergency security stop records incident reason | Registry rows or route patterns, generated constants, disabled-source denial, audit coverage, route-diff fixture. |
| Tenant threshold override | `erp_sync_tenant_threshold_override` | Any V2-036 or V2-030 route that creates, updates, expires, or grants an override for `erp_sync_threshold_override.v1` | threshold override capability from owning route metadata | `tenant` plus threshold stream/class tuple and rollback config id | Tenant in override payload must be route-derived and match approval evidence | Staff strong proof plus two-person approval from V2-026 source-of-truth tables | Route cannot merge until registry row, generated constant, two-person fixture, expiry/rollback denial, and oasdiff/Spectral route-diff coverage exist. |

## Conflict Queue Transition Contract

All conflict transitions are optimistic-lock updates on `(conflict_id, tenant_id, status, updated_at)` and require actor capability, safe `resolution_reason`, server-assigned `source_conflict_action_generation`, audit event, and V2-051 event publication. The optional `X-Request-ID` header is accepted only for correlation and is returned as `correlation_id`; it is never part of transition authority, dedupe, or workflow request identity. Any action/status pair not listed here is denied with `erp_sync_conflict_transition_forbidden`.

| Action | Allowed Current Status | Resulting Status | Resulting Owner Queue | Required Reason Code | Audit/Event Side Effects | Owning Workflow Side Effect |
|---|---|---|---|---|---|---|
| `acknowledge_report_only` | `open`, `triaged` | `resolved` | `operator` | `acknowledge_report_only` | `erp_sync.conflict_resolved.v1` with result `report_only`. | None. |
| `request_new_export` | `open`, `triaged` | `triaged` | `operator` | `request_new_export` | `erp_sync.conflict_routed.v1` with result `new_export_requested`. | Creates support-visible tenant task; does not contact ERP/POS directly. |
| `send_to_mapping_review` | `open`, `triaged` | `sent_to_mapping_review` | `mapping` | `send_to_mapping_review` | `erp_sync.conflict_routed.v1` with result `mapping_review`. | Creates V2-035 mapping review request. |
| `create_import_apply_request` | `open`, `triaged` | `approved_for_apply_request` | `integrations` | `create_import_apply_request` | `erp_sync.conflict_apply_requested.v1` with result `request_created`. | Creates V2-025/V2-024 import apply request only. |
| `reject_candidate` | `open`, `triaged`, `approved_for_apply_request` | `rejected` | `operator` | `reject_candidate` | `erp_sync.conflict_resolved.v1` with result `candidate_rejected`. | Marks materialized candidate `rejected`; no active canonical write. |
| `suppress_via_catalog_workflow` | `open`, `triaged` | `resolved` | `integrations` | `suppress_via_catalog_workflow` | `erp_sync.conflict_resolved.v1` with result `catalog_workflow_requested`. | Creates owning catalog workflow request only. |
| `mark_ignored` | `open`, `triaged` | `ignored` | `operator` | `mark_ignored` | `erp_sync.conflict_resolved.v1` with result `ignored`. | None. |

System transitions:

- A newer snapshot for the same source item may mark an `open` or `triaged` conflict `resolved` with reason code `source_snapshot_superseded`; this requires a system audit event and links the superseding `snapshot_id`.
- A failed conflict action that exhausts retries may mark the conflict `dead_lettered` with owner queue `support`; only platform admin replay can move it back to `triaged`.
- P0 conflicts cannot be ignored, acknowledged report-only, or routed to import apply; they require `request_new_export`, `send_to_mapping_review`, or platform-admin safe-disable handling.

Required reason fields by action:

| Action | Required Fields |
|---|---|
| `acknowledge_report_only` | `reason_code`, optional safe `comment`. |
| `request_new_export` | `reason_code`, `requested_owner_queue=operator`, optional `comment`. |
| `send_to_mapping_review` | `reason_code`, `requested_owner_queue=mapping`, `mapping_profile_id`, `mapping_profile_version`. |
| `create_import_apply_request` | `reason_code`, `candidate_ids`, `target_entities`, `source_snapshot_id`, `source_snapshot_digest`, `mapping_profile_id`, `mapping_profile_version`. |
| `reject_candidate` | `reason_code`, `candidate_ids`, optional safe `comment`. |
| `suppress_via_catalog_workflow` | `reason_code`, `candidate_id`, `target_id`, `field_class`, `source_snapshot_id`, `source_snapshot_digest`. |
| `mark_ignored` | `reason_code`, optional safe `comment`, `expires_at` when ignored for more than 30 days. |

Owning workflow request contracts:

```json
{
  "schema_version": "erp_import_apply_request.v1",
  "tenant_id": "uuid",
  "source": "V2-036",
  "conflict_id": "uuid",
  "source_snapshot_id": "uuid",
  "candidate_ids": ["uuid"],
  "target_entities": ["price"],
  "source_snapshot_digest": "sha256:<hex>",
  "mapping_profile_id": "uuid",
  "mapping_profile_version": 1,
  "reason_code": "create_import_apply_request",
  "source_conflict_action_generation": 3,
  "requested_by_actor_id": "uuid"
}
```

```json
{
  "schema_version": "erp_catalog_suppression_request.v1",
  "tenant_id": "uuid",
  "source": "V2-036",
  "conflict_id": "uuid",
  "source_snapshot_id": "uuid",
  "candidate_id": "uuid",
  "target_id": "uuid",
  "field_class": "catalog",
  "source_snapshot_digest": "sha256:<hex>",
  "reason_code": "suppress_via_catalog_workflow",
  "source_conflict_action_generation": 3,
  "requested_by_actor_id": "uuid"
}
```

Both request contracts are producer-owned by V2-036 Integrations Backend and consumed by the owning canonical workflow. Consumers must revalidate tenant, capability, mapping profile, candidate state, `source_snapshot_id`, `source_snapshot_digest`, and idempotency. Their business uniqueness guard is derived from server-owned domain identity `(tenant_id, source=V2-036, conflict_id, action, source_conflict_action_generation)` and is not a substitute for `Idempotency-Key` or `idempotency_record`. V2-036 treats acceptance as request creation only, not active commerce mutation.

## Background Jobs

| Job | Trigger | Payload | Retry | DLQ |
|---|---|---|---|---|
| `erp_source_snapshot_register` | approved source snapshot | tenant_id, snapshot_provenance_id, source_key | 3 retries | support review |
| `erp_candidate_materialization` | snapshot received/manual replay from V2-033 staging refs | tenant_id, snapshot_id, stream_set, source_file_id, batch_id, staging_ref_set_hash | 1m, 5m, 15m, max 6 | yes |
| `erp_candidate_materialization_finalize` | candidates materialized | tenant_id, snapshot_id, mapping_profile_id | 1m, 5m, 15m, max 6 | yes |
| `external_reconciliation` | operator/onboarding/nightly if new snapshot exists | tenant_id, snapshot_id, run_id | 5m, 15m, 1h, max 6 | yes |
| `erp_conflict_queue_aging` | hourly | tenant_id optional | 3 retries | alert |
| `erp_sync_report_export` | export request over threshold | run_id, tenant_id, actor | 3 retries | operator retry |
| `erp_sync_dlq_sweeper` | every 15m | tenant_id optional | 3 retries | SRE alert |

## Idempotency

All mutating HTTP routes require the `Idempotency-Key` header and persist through the shared V2-004 `idempotency_record` table with primary key `(tenant_id, scope, key)`. Replay, canonical server `request_hash`, and response authority come only from that header plus the shared record. Replays return the stored successful response only when the same key resolves to the same server canonical `request_hash`; the same key with a different canonical `request_hash` returns HTTP 409 with V2-004 stable code `idempotency.key_reuse`. Optional `X-Request-ID` is accepted/generated only for correlation, returned as `correlation_id`, and excluded from replay, hash, response, scope, and key authority. Unique upload, provenance, digest, cursor, generation, and workflow uniqueness constraints are separate data-integrity guards and are not substitutes for idempotency.

Server-derived scopes and worker/business dedupe keys below are guardrails inside the same V2-004 framework or downstream workflow state. They derive from server-owned domain identity/state and are never substitutes for HTTP `Idempotency-Key`:

- Snapshot register: `tenant:<tenant_id>:source:<source_key>:scope:<source_scope_hash>:provenance:<snapshot_provenance_id>:digest:<source_snapshot_digest>`
- Candidate materialization: `tenant:<tenant_id>:snapshot:<snapshot_id>:stream:<stream>:generation:<generation>:cursor:<cursor_hash_before>:staging:<staging_ref_set_hash>`
- Candidate materialization finalize: `tenant:<tenant_id>:snapshot:<snapshot_id>:profile:<mapping_profile_id>:version:<mapping_profile_version>:batch:<batch_id>`
- Reconciliation run: `tenant:<tenant_id>:snapshot:<snapshot_id>:reconciliation:<run_id>`
- Conflict action: `tenant:<tenant_id>:conflict:<conflict_id>:action:<action>:generation:<source_conflict_action_generation>`
- DLQ replay: `tenant:<tenant_id>:job:<job_id>:replay:generation:<replay_generation>`
- Source control: `tenant:<tenant_id>:source:<source_key>:action:<pause|resume>:generation:<source_control_generation>`

For HTTP requests, the client-supplied `Idempotency-Key` is the only idempotency key and the shared `idempotency_record (tenant_id, scope, key)` is the only replay/response authority. The shapes above may be stored as scope/fingerprint evidence or downstream business uniqueness keys, but they do not replace HTTP idempotency and they never include `X-Request-ID` or any client-supplied correlation value. For background jobs without an HTTP caller, the worker uses the derived key in the same `idempotency_record` framework. Cached export reads are non-mutating; any request that creates or regenerates an export record or job requires `Idempotency-Key`.

## Permissions

| Action | Capability | Tenant Owner | Operator | Platform Admin | System |
|---|---|---:|---:|---:|---:|
| View status/jobs/reports | `erp_sync.read` | Allow tenant | Allow granted scope | Allow support scope | Allow tenant job scope |
| Register source snapshot | `erp_sync.run` | Allow tenant | Allow if delegated | Allow support scope | Allow from V2-037/V2-029 |
| Start candidate materialization/reconciliation | `erp_sync.run` | Allow tenant if policy grants | Allow supervisor grant | Allow support scope | Allow scheduler |
| Resolve conflicts | `erp_sync.review` | Allow tenant if policy grants | Allow assigned scope | Allow support scope | Deny except system stale classification |
| Create import apply request | `erp_sync.review` plus owning import capability | Allow with approval | Allow only if delegated | Allow support scope with reason | Deny direct apply |
| Pause/resume source | `erp_sync.pause` | View only | Deny | Allow with reason | Circuit breaker only |
| Replay DLQ | `erp_sync.replay` | Deny | Deny | Allow with reason and step-up if sensitive | Controlled sweeper |
| Export report CSV | `erp_sync.export` | Allow tenant | Allow if granted | Allow support scope | Generate only after request |
| Write to ERP/POS | none | Deny | Deny | Deny | Deny |
| Auto-apply commerce changes | none in V2-036 | Deny | Deny | Deny | Deny |

Every high-risk row above must be backed by the V2-026 `auth_step_up_action` registry and shared guard when the route is protected. The guard must load the target object before token consume, bind the route/session tenant to the loaded tenant, reject action-key or route-pattern drift, and emit denial/audit events for missing proof, missing two-person approval, target mismatch, tenant mismatch, disabled registry row, or missing V2-004 route metadata.

Every denial is audited with actor, tenant, capability, resource, `correlation_id`, and reason.

## Security And Privacy

- Raw source files stay in V2-029 storage with approved scanning, ownership, retention, and download controls.
- V2-036 stores digests, safe summaries, normalized candidate hashes, report rows, and source references.
- Direct public ERP access is rejected.
- Opaque cursor values and source file references are never logged; use hashes.
- Raw tenant, actor, upload, source file, job, run, conflict, candidate, and target ids may appear only in access-controlled V2-052 audit logs or tenant-scoped transactional tables. V2-051 events, analytics, metrics, traces, dashboards, support exports, and CSV exports use HMAC/hash ids and carry an explicit privacy class.
- Reports and exports contain no customer PII, payment data, voucher payloads, credentials, tokens, raw files, or raw ERP payloads.
- Cross-tenant access returns 403 or 404 according to platform policy without existence leaks.
- Admin replay/pause/resume requires reason capture and audit.
- Feature flags cannot disable RLS, tenant isolation, authorization, audit, upload scanning, validation, or redaction.

Retention matrix:

| Object | Default Retention | Deletion/Archive Behavior | Owner |
|---|---:|---|---|
| Raw uploaded source file | Governed by V2-029; V2-036 stores only reference and digest. | Deletion is handled by V2-029; V2-036 preserves digest and audit pointer. | Upload/storage owner. |
| `erp_source_snapshot` metadata | 400 days after receipt. | Archive after 400 days; keep digest, tenant id, source key, status, and audit link for 7 years if tied to compliance investigation. | Integrations engineering owner. |
| `erp_sync_cursor` | Current cursor plus 90 days of superseded generations. | Delete encrypted cursor value after 90 days; keep cursor hash and generation summary for 400 days. | Integrations engineering owner. |
| `erp_sync_job` | 180 days. | Archive safe counters and error hashes after 180 days; delete worker lease metadata. | SRE owner. |
| `erp_import_candidate` | 400 days or 90 days after superseded, whichever is later. | Archive safe hashes and review state; delete non-current candidate payload hashes after retention. | Catalog/import engineering owner. |
| `erp_sync_conflict` | 400 days after resolution, ignored, rejected, or superseded. | Keep P0/P1 conflicts and audit links for 7 years when tagged for security/compliance. | Support owner. |
| `external_reconciliation_run` and items | 400 days. | Archive summaries and item hashes after 400 days; delete item-level rows after archive verification. | Data governance owner. |
| CSV export file | 7 days. | Signed download expires at 7 days; file is deleted, export audit remains for 400 days. | V2-052 retention owner. |
| Audit events | 7 years. | Append-only, immutable retention under V2-052. | Security owner. |
| Metrics and traces | Metrics 400 days, traces 30 days. | No raw payloads; aggregate metrics remain after trace expiry. | SRE owner. |

Export rate limits:

| Scope | Limit | Cooldown/Lockout | Override |
|---|---:|---|---|
| Actor per tenant | 5 CSV exports per hour and 20 per day. | HTTP 429 with `retry_after_seconds`; no lockout. | Platform admin may grant one 2-hour override with audited reason. |
| Tenant | 50 CSV exports per day. | Further exports return HTTP 429 until UTC day reset. | SRE owner plus privacy owner approval required. |
| Run | 3 regenerated CSV exports per hour. | Existing unexpired export is returned when filters match. | No override. |
| Large async export | 2 concurrent exports per tenant. | Additional requests return HTTP 429 with retry hint. | SRE owner may cancel stale export jobs. |

Rate-limit counters key by tenant, actor, run, filters hash, and UTC day/hour. Admin overrides cannot bypass redaction, tenant authorization, export size limits, or audit.

## Observability

Metrics:

- `erp_sync_source_snapshot_total{source_key,status}`
- `erp_sync_job_total{stream,mode,status,source_key}`
- `erp_sync_job_duration_seconds{stream,mode,source_key}`
- `erp_sync_cursor_lag_seconds{stream,source_key}`
- `erp_sync_rows_total{stream,result,source_key}`
- `erp_sync_conflict_total{conflict_type,severity,stream}`
- `erp_sync_stale_snapshot_total{stream,source_key}`
- `erp_sync_dlq_total{stream,reason_class}`
- `erp_reconciliation_run_total{trigger,status,source_key}`
- `erp_reconciliation_delta_rows_total{field_class,delta_type,severity}`
- `erp_operator_review_queue_depth{severity}`
- `erp_sync_export_total{status}`
- `erp_sync_auto_apply_blocked_total{reason}`
- `erp_sync_writeback_blocked_total{reason}`

Metric label budgets:

| Label | Allowed Values / Budget | Rule |
|---|---|---|
| `source_key` | `manual_export_csv`, `manual_export_xlsx`, plus at most 20 registered future source keys per environment | Unknown values are bucketed as `other`; no tenant ids. |
| `status` | Route/job/run/status enums only, max 20 values per metric | Unknown values fail metric registration. |
| `stream` | `catalog`, `price`, `inventory`, `reconciliation` | Required where stream-specific. |
| `mode` | Job mode enum, max 8 values | Future modes require metric review. |
| `result` | `seen`, `materialized`, `held`, `dropped`, `failed`, `blocked` | No raw reason strings. |
| `reason_class` | Safe reason-code family, max 30 values | Use enum families, not raw error text. |
| `conflict_type` | Conflict enum, max 30 values | Unknown values are rejected before metric emission. |
| `severity` | `p0`, `p1`, `warning`, `info` | Required for conflict/report metrics. |
| `trigger` | `operator`, `onboarding`, `nightly`, `system_replay` | Max 10 values. |

Metrics must not include `tenant_id`, actor id, upload id, item code, target id, run id, job id, file name, or source payload values as labels.

Dashboards:

| Dashboard | Panels | SLO / Threshold | Owner | Consumers |
|---|---|---|---|---|
| ERP Sync Ingestion Health | Snapshot registrations by status, candidate-materialization job duration p50/p95/p99, rows materialized/failed, duplicate snapshots. | 95 percent of candidate-materialization jobs under 15 minutes for files up to 50,000 rows; 99 percent under 45 minutes. | SRE owner | SRE, Integrations Engineering, Support. |
| Cursor And Freshness | Cursor lag by stream, stale snapshot count, paused cursor count, generation changes. | Production cursor lag below warning threshold for 99 percent of enabled tenant-stream hours. | SRE owner | SRE, Support. |
| Reconciliation Quality | Run success/failure, delta rows by field class, P0/P1 conflicts, source validation failures. | 99 percent of scheduled reconciliation runs complete within 30 minutes. | Integrations engineering owner | Product, SRE, Support. |
| Conflict Queue | Open conflicts by owner queue/severity/age, transition success/failure, DLQ conflicts. | No P1 conflict older than 1 business day; no P0 conflict older than 15 minutes without safe-disable. | Support owner | Support, Operations, Security. |
| Export And Privacy | Export requests/completions/failures, rate-limit hits, redaction test status, export file expiry. | 100 percent exports audited; zero redaction fixture failures. | Privacy/data governance owner | Privacy, Security, Support. |
| Forbidden Path Guardrails | Public transport denials, writeback blocks, auto-apply blocks, live checkout authority blocks. | Any accepted forbidden path is P0. | Security owner | Security, SRE. |

Alerts:

- P0: any public ERP transport accepted.
- P0: any ERP writeback operation executed or not rejected.
- P0: any automatic active commerce update from V2-036.
- P1: reconciliation report fails 3 consecutive times for a production tenant.
- P1: P1 conflict older than 1 business day.
- P1: DLQ > 0 for an enabled production tenant for 15 minutes.
- P2: cursor lag exceeds 2x configured cadence for 30 minutes.
- P2: conflict rate exceeds 5x trailing 7-day same-hour baseline.

Required spans:

- `erp_sync.snapshot_register`
- `erp_sync.lease_cursor`
- `erp_sync.materialize_candidates`
- `erp_sync.finalize_candidates`
- `erp_sync.advance_cursor`
- `erp_reconciliation.compare`
- `erp_reconciliation.persist_report`
- `erp_conflict.resolve`
- `erp_report.export_csv`

## Events And Audit

V2-036 produces V2-051 registered events and V2-052 audit records. Every event uses `schema_version`, `event_id`, `occurred_at`, `producer=V2-036`, `tenant_id_hash`, `source_key`, hashed resource ids, safe reason code, `correlation_id_hash`, idempotency key hash where applicable, and privacy class `merchant_operational_no_customer_pii`. Event payloads use the safe JSONB schema and may include only hashes, counts, enums, timestamps, and safe ids. Raw ids and raw `staging_ref_set` payloads remain in access-controlled tenant-scoped service/audit storage only. Event schema approval requires the V2-051 event-platform owner, the V2-036 producer owner, and the privacy/data governance approver.

| Event | Producer | Consumers | Payload Additions | Error Behavior | Owner |
|---|---|---|---|---|---|
| `erp_sync.source_snapshot_registered.v1` | Source snapshot API | V2-051, V2-052, SRE dashboard, Support timeline | `snapshot_id_hash`, `stream_set`, `source_snapshot_digest`, `source_registry_entry_id_hash`, `source_scope_type`, `source_scope_hash`, `snapshot_provenance_id_hash`, `staging_ref_set_hash`, optional `upload_id_hash`, `privacy_class`. | Retry publish 6 times; DLQ blocks production enablement if not drained. | Integrations engineering owner. |
| `erp_sync.candidates_materialized.v1` | Candidate materialization worker | V2-051, V2-052, dashboards | `job_id_hash`, `snapshot_id_hash`, `source_file_id_hash`, `batch_id_hash`, `staging_ref_set_hash`, `rows_seen`, `rows_materialized`, `rows_failed`, `safe_summary`, `privacy_class`. | Retry publish; job remains completed but alert fires if audit write fails. | Integrations engineering owner. |
| `erp_sync.job_failed.v1` | Worker | SRE, Support, V2-052 | `job_id_hash`, `status`, `error_code`, `error_hash`, `dlq_reason`, `privacy_class`. | DLQ after retries and alert according to severity. | SRE owner. |
| `erp_sync.cursor_advanced.v1` | Worker | V2-052, SRE dashboard | `cursor_id_hash`, `stream`, `generation`, `cursor_hash_before`, `cursor_hash_after`, `privacy_class`. | Cursor commit and audit write must be atomic; otherwise rollback commit. | Integrations engineering owner. |
| `erp_sync.conflict_created.v1` | Reconciliation worker | Support queue, V2-052, dashboards | `conflict_id_hash`, `conflict_type`, `severity`, `owner_queue`, `details.reason_code`, `privacy_class`. | Retry publish; conflict remains open and support alert fires on event failure. | Support owner. |
| `erp_sync.conflict_routed.v1` | Conflict API | V2-035 or support task consumer, V2-052 | `conflict_id_hash`, `action`, `from_status`, `to_status`, `owner_queue`, `privacy_class`. | Owning workflow request and audit event are atomic; failure leaves status unchanged. | Integrations engineering owner. |
| `erp_sync.conflict_resolved.v1` | Conflict API or system supersede | V2-052, dashboards, Support timeline | `conflict_id_hash`, `resolution_action`, `resolution_reason.reason_code`, `resolved_at`, `privacy_class`. | Failure leaves status unchanged for actor actions; system supersede retries. | Support owner. |
| `erp_sync.conflict_apply_requested.v1` | Conflict API | V2-025/V2-024, V2-052 | `conflict_id_hash`, `candidate_id_hashes`, `target_entities`, `request_contract_digest`, `privacy_class`. | Request creation and event publication are atomic; no active canonical mutation. | Catalog/import engineering owner. |
| `erp_reconciliation.run_started.v1` | Reconciliation API/worker | V2-052, dashboards | `run_id_hash`, `snapshot_id_hash`, `mapping_profile_id_hash`, `trigger`, `filters_hash`, `privacy_class`. | Retry publish; run can proceed only if audit sink is writable. | Integrations engineering owner. |
| `erp_reconciliation.run_completed.v1` | Reconciliation worker | Dashboards, Support, V2-052 | `run_id_hash`, summary counts, `status`, duration, `privacy_class`. | Retry publish; alert on publish DLQ. | SRE owner. |
| `erp_reconciliation.run_failed.v1` | Reconciliation worker | SRE, Support, V2-052 | `run_id_hash`, `error_code`, `error_hash`, retry count, `privacy_class`. | DLQ and alert after configured retries. | SRE owner. |
| `erp_report.export_requested.v1` | Export API | V2-052, privacy dashboard | `run_id_hash`, `filters_hash`, `format_version`, `rate_limit_state`, `privacy_class`. | Audit must succeed before export generation starts. | Privacy/data governance owner. |
| `erp_report.export_completed.v1` | Export worker/API | V2-052, privacy dashboard | `export_id_hash`, `row_count`, `file_size_bytes`, `expires_at`, `privacy_class`. | Signed URL is not returned if audit fails. | Privacy/data governance owner. |
| `erp_report.export_failed.v1` | Export worker/API | SRE, Support, V2-052 | `export_id_hash`, `error_code`, `error_hash`, `privacy_class`. | Retry according to job policy; alert on DLQ. | SRE owner. |
| `erp_sync.forbidden_path_blocked.v1` | API/worker guard | Security, SRE, V2-052 | `guardrail`, `resource_type`, `reason_code`, `blocked=true`, `privacy_class`. | P0 if guardrail does not block; otherwise audit retry required. | Security owner. |
| `erp_sync.source_paused.v1` / `erp_sync.source_resumed.v1` | Admin API/circuit breaker | SRE, Support, V2-052 | `source_key`, `pause_scope`, `resume_streams`, evidence id hashes, `privacy_class`. | State change and audit are atomic. | SRE owner. |

Support/admin visibility:

- Support can see source state, job state, cursor hashes, run summaries, conflict queues, export status, audit ids, and redacted reason codes for tenants in support scope.
- Support cannot see raw source files, raw ERP rows, raw item codes, cursor plaintext, credentials, customer data, or payment data through V2-036.
- Every support/admin view must link to the relevant audit event ids and show whether the latest dependency evidence is passing, stale, or missing.

## Feature Flags

| Flag | Default | Phase 1 Behavior |
|---|---|---|
| `erp_sync_engine_enabled` | false | Allows source snapshot candidate-materialization jobs when dependencies pass. |
| `erp_sync_catalog_import_enabled` | false | Allows catalog candidate materialization, not active auto-apply. |
| `erp_sync_price_import_enabled` | false | Allows price candidate materialization, not active auto-apply. |
| `erp_sync_inventory_import_enabled` | false | Allows inventory candidate materialization, not checkout authority. |
| `erp_reconciliation_reports_enabled` | false | Allows report runs and historical reads. |
| `erp_sync_operator_manual_run_enabled` | false | Allows operator-triggered candidate-materialization/reconciliation jobs. |
| `erp_sync_csv_export_enabled` | false | Allows CSV export with audit/rate limits. |

No flag may enable ERP writeback, voucher push, direct public ERP access, live ERP checkout authority, or automatic active canonical apply from V2-036.

## Testing Plan

Unit tests:

- File/manual cursor state machine and generation increments.
- Idempotency same-key replay and V2-004 `idempotency.key_reuse` on different canonical `request_hash`.
- Source snapshot digesting and duplicate detection.
- Stale source snapshot detection.
- Mapping status behavior for valid, needs review, ignored, invalid.
- Drift threshold severity classification.
- Conflict transition matrix coverage for every action/status/severity pair, including P0 restrictions and dead-letter replay.
- Safe JSONB schema validation, reason-code validation, payload size limits, and forbidden field rejection.
- Permission predicates for every matrix row.
- CSV schema and byte-stable ordering against `erp_reconciliation_export_v1_small`.
- Export formatting for CRLF, nulls, hashes, paise, milliunits, and RFC 3339 timestamps.
- Export rate-limit counters for actor, tenant, run, and async concurrency thresholds.
- Retention policy calculators for every V2-036 object.
- Auto-apply and writeback forbidden guards.

Integration tests:

- V2-029 finalized upload plus V2-033 staging refs to `erp_source_snapshot`.
- Migration, indexes, RLS, and tenant isolation for every V2-036 table.
- Materialize candidates from V2-033 manual CSV/XLSX staging-ref fixtures with no active canonical writes.
- Cursor crash before commit keeps cursor unchanged.
- Crash after commit replays idempotent completion.
- Reconciliation compares fixture source snapshot with seeded Zapna canonical state.
- Conflict resolution creates an import apply request without directly mutating canonical rows.
- Conflict resolution creates catalog suppression workflow requests without directly mutating canonical rows.
- API contract tests for every route assert request validation, response envelopes, pagination, filters, sort order, idempotency replay, and stable error envelopes.
- V2-026 protected-action route-gate tests assert registry rows/action keys, generated constants, V2-004 route metadata, target binding, tenant binding, step-up denial, two-person denial where required, and route-diff inventory for source snapshot registration, reconciliation start, sensitive conflict resolution, export generation, DLQ replay, source pause/resume, and tenant threshold override routes.
- Event publication tests assert V2-051 schema names, payload fields, privacy class, retry/DLQ behavior, and V2-052 audit linkage for every critical workflow.
- DLQ replay links parent job and preserves audit.
- Feature flag disable stops new work and preserves historical reads.

E2E tests:

- Phase 1 happy path: upload export, consume V2-033 staging refs, materialize candidates, reconcile, resolve conflicts, request approved import apply, verify Zapna canonical authority after owning apply workflow.
- Drift path: later in-store ERP/POS export differs from Zapna canonical; report opens review and active commerce remains unchanged.
- Forbidden paths: public ERP endpoint, ERP writeback, voucher push, live checkout ERP lookup, and auto-apply all fail with audit/metrics.
- Safe-disable path: flags off stop new candidate-materialization/reconciliation work while reports, conflicts, jobs, cursors, and audit remain readable.

Security/privacy tests:

- No raw source rows, credentials, cursor values, customer PII, payment data, voucher payloads, tokens, GSTIN/PAN-like personal identifiers, or raw files in logs, traces, events, metrics, reports, exports, errors, or audit payloads.
- Cross-tenant denial for every API.
- Export permission, rate limit, and audit tests.
- oasdiff plus Spectral gates fail on protected V2-036 route drift, unregistered `auth_step_up_action` rows, missing generated action constants, missing target/tenant binding fixtures, missing V2-004 metadata, or ad hoc step-up/action strings.
- Redaction golden fixture `erp_reconciliation_export_v1_redaction` proves raw ERP rows, item codes, cursor plaintext, phone/email/token/payment/voucher-like values, and credentials are absent from JSONB, logs, traces, metrics, events, audit, errors, and CSV exports.
- Static tests reject direct ERP public endpoint config and ERP write operation imports in V2-036.
- Future snapshot-origin gate tests reject snapshots missing V2-032 registry evidence, V2-033 certification evidence where required, accepted provenance contract, source digest, mapping coverage, current owner approval evidence, or current rollout-phase enablement.

Observability/runbook tests:

- Metrics emitted for success, retry, failure, DLQ, stale snapshot, drift, conflict, export, blocked auto-apply, and blocked writeback.
- Metric cardinality tests reject tenant id, actor id, upload id, item code, target id, run id, job id, file name, and raw reason labels.
- Alert rules evaluate against synthetic metrics.
- Dashboard tests assert every required panel, SLO threshold, alert owner, and privacy dashboard signal exists.
- Pause/resume, DLQ replay, rematerialization, export retry, safe-disable, and rollback decision runbooks exercised in staging with expected screenshots/log ids/audit ids captured.

## Rollout Plan

1. Land expand-only migrations for V2-036 tables with RLS, indexes, and audit hooks.
2. Deploy backend code with all V2-036 flags disabled.
3. Register event schemas, metrics, dashboards, and alert rules.
4. Seed sanitized manual export fixtures through V2-029 and V2-033 staging refs.
5. Run candidate materialization with no active canonical writes.
6. Run reconciliation against seeded Zapna canonical state.
7. Exercise conflict queue decisions and verify apply requests are routed to owning workflows.
8. Prove public ERP endpoint rejection, writeback rejection, live checkout authority rejection, and auto-apply rejection.
9. Enable for one internal synthetic tenant with manual exports only.
10. Run pause, resume, DLQ replay, rematerialization, report export, and safe-disable drills.
11. Enable production only for a signed-off tenant after support, security, retention, dashboards, alerts, and rollback evidence pass.

Production gate checklist:

| Gate | Required Evidence Artifact | Approver Role | Pass Criteria | Failure Behavior |
|---|---|---|---|---|
| Dependency readiness | One current artifact for every required dependency listed above. | Implementation program lead | All dependencies `approved` and unexpired. | Keep all V2-036 flags disabled. |
| Migrations/RLS | Migration logs, RLS test report, rollback dry run. | Integrations engineering owner | Expand-only migrations pass, RLS denies cross-tenant access, rollback plan is non-destructive. | Stop rollout before code enablement. |
| API contract | OpenAPI diff, contract test report for every route, stable error test report. | Integrations engineering owner | 100 percent route contract tests pass. | Block flag enablement. |
| V2-026 protected-action route gate | `auth_step_up_action` registry rows/action keys, generated constants, V2-004 route metadata, target/tenant binding fixtures, denial/audit fixtures, two-person approval fixtures where required, and oasdiff/Spectral route-diff output for every protected route. | Security owner, V2-026 owner, integrations engineering owner | Protected route inventory matches registry rows and every high-risk action denies without valid step-up/two-person proof. | Block merge or flag enablement; do not allow local guard bypass. |
| Reconciliation/export | Golden fixture byte comparison, export rate-limit tests, retention test report. | Privacy/data governance owner | Exact golden bytes match and redaction fixtures pass. | Block CSV export flag and tenant enablement. |
| Conflict workflow | Transition matrix test report, V2-025/V2-024 handoff test evidence. | Catalog/import engineering owner | Every allowed/denied transition matches this spec; no direct canonical write occurs. | Block conflict resolution actions beyond report-only reads. |
| Security guardrails | Public ERP rejection, writeback rejection, live checkout authority rejection, auto-apply rejection evidence. | Security owner | All forbidden paths fail closed with audit and metrics. | P0 stop, keep flags disabled. |
| Observability and events | Dashboard screenshots/links, alert dry-run, V2-051 event registry approval, audit sink proof. | SRE owner, V2-051 event-platform owner, V2-036 producer owner, privacy/data governance owner | All dashboards, SLOs, alerts, spans, and event/audit schemas are live; every event has privacy class and hashed ids. | Block production tenant enablement. |
| Support readiness | Runbook drill records, support visibility screenshots, escalation roster, tenant communication template. | Support Operations owner, with Tenant Success and SRE approval where tenant-facing or operational readiness is affected | Support can execute runbooks, coordinate tenant communications, and see redacted state/audit ids only. | Block production tenant enablement. |
| Merchant/admin signoff | `erp_sync_tenant_enablement_signoff.v1` record. | Tenant owner/admin or explicit owner-delegated actor, with BYO-ERP product owner as rollout co-approver only | Signed tenant consent by the tenant owner/admin path, allowed streams, manual export cadence, support contact, rollback acknowledgment, and separate rollout co-approval. | Do not enable tenant flags. |

Merchant/admin signoff schema:

```json
{
  "schema_version": "erp_sync_tenant_enablement_signoff.v1",
  "tenant_id": "uuid",
  "merchant_admin_actor_id": "uuid",
  "zapna_product_approver_actor_id": "uuid",
  "enabled_source_keys": ["manual_export_csv"],
  "enabled_streams": ["catalog", "price"],
  "stock_unavailable_reason": "tally_agent_required",
  "expected_export_cadence_minutes": {
    "catalog": 1440,
    "price": 720,
    "inventory": null
  },
  "acknowledgements": {
    "read_only_sync": true,
    "no_erp_writeback": true,
    "zapna_canonical_online_source_of_truth": true,
    "manual_export_required": true,
    "support_can_safe_disable": true
  },
  "support_contact": {
    "role": "merchant_admin",
    "contact_reference_id": "uuid"
  },
  "approved_at": "2026-06-15T00:00:00Z",
  "expires_at": "2026-09-15T00:00:00Z",
  "evidence_artifact_ids": ["uuid"]
}
```

Schema validation requires `merchant_admin_actor_id` to identify a tenant owner/admin or an explicit owner-delegated actor for that tenant. `zapna_product_approver_actor_id` is required only as the Zapna rollout co-approver and cannot substitute for, equal, or populate `merchant_admin_actor_id`. Records missing a valid tenant-side `merchant_admin_actor_id`, or attempting to replace it with `zapna_product_approver_actor_id`, fail closed with `erp_sync_tenant_signoff_required`.

Runbook steps:

| Runbook | Owner | Steps | Required Evidence |
|---|---|---|---|
| Pause source | SRE owner; Security owner may invoke for P0/P1 security or privacy events | Confirm tenant/source, capture reason, call pause API with `pause_scope`, verify source state, verify new jobs are blocked, notify Support Operations and Tenant Success. | API response, dashboard panel, audit id, support ticket id. |
| Resume source | SRE owner | Verify dependency evidence, clear P0/P1 conflicts or exception, call resume API one stream at a time, run reconciliation, verify cursor lag. | Evidence ids, audit id, reconciliation run id, dashboard screenshot/link. |
| DLQ replay | SRE owner | Inspect safe error hash, confirm no forbidden path, choose replay mode, call replay API, verify parent/child job link, monitor event/audit publish. | Parent job id, replay job id, audit id, event id, before/after DLQ count. |
| Full rematerialization | Integrations engineering owner | Confirm snapshot digest, V2-033 staging refs, and mapping profile, pause source if needed, enqueue `full_rematerialization`, verify cursor generation, compare reconciliation run. | Snapshot id, source file id, batch id, staging ref set hash, mapping profile version, job id, run id, conflict delta summary. |
| Export retry | Support owner | Confirm actor capability and rate limit state, reuse existing unexpired export when filters match, otherwise enqueue async export, verify signed URL expiry. | Export id, filters hash, rate-limit state, audit id. |
| Safe-disable | SRE owner; Security owner may emergency-pause for P0/P1 security or privacy risk | Disable V2-036 flags, stop new work, pause cursors, preserve readable evidence, notify Support Operations, Tenant Success, and product, open rollback/forward-fix decision. | Flag state, paused cursor ids, audit ids, dashboard screenshot/link, incident id. |
| Rollback decision | Implementation program lead plus affected canonical workflow owner | Classify issue as security, privacy, data correctness, or availability; choose safe-disable, forward-fix, or owning workflow rollback; assign owner and deadline; Support Operations owns tenant comms. | Decision record, owner actor id, selected path, affected tenant/source list, tenant comms ticket, follow-up ticket. |

Escalation owners:

- P0 security/privacy or accepted forbidden path: Security owner leads emergency pause; SRE owner executes safe-disable immediately; Support Operations owns tenant communications with Tenant Success input.
- P1 stale reconciliation, DLQ, or conflict aging: SRE owner leads within 1 business hour; Support Operations owns tenant communication and Tenant Success approves tenant-facing timing when rollout-impacting.
- Data correctness without active canonical mutation: Integrations engineering owner leads; Catalog/import engineering owner reviews handoff impact; implementation program lead decides rollback versus forward-fix.
- Any active canonical commerce rollback is owned outside V2-036 by the relevant V2-024/V2-025 or commerce workflow owner, who decides rollback versus forward-fix for canonical state.

## Rollback And Safe Disable

Safe disable:

- Turn off `erp_sync_engine_enabled`.
- Stop new candidate-materialization, reconciliation, and export jobs.
- Let current tenant unit finish unless a P0 security violation requires immediate stop.
- Pause affected cursors.
- Keep snapshots, candidates, conflicts, reports, jobs, cursors, exports, and audit readable.

Forward-fix is preferred for materialized candidate data. Destructive rollback is not allowed for audit/report evidence. Active canonical commerce rollback belongs to V2-024/V2-025 and commerce owner workflows, not V2-036.

Rollback decision owner is the implementation program lead for V2-036 candidate/reporting state and the affected canonical workflow owner for any canonical commerce state. SRE or Security may execute immediate safe-disable or emergency pause for P0/P1 incidents before the decision record is complete, but the responsible owner must attach the rollback-versus-forward-fix decision record within 1 business hour. Support Operations owns tenant communications. Every rollback or forward-fix decision records affected tenants, source keys, streams, latest safe cursor generation, evidence retained, actor ids, support ticket id, tenant communication state, and whether any owning canonical workflow must take action.

Resume:

- Verify source registry, mapping profile, upload safety, and flags.
- Clear P0/P1 conflicts or record an approved exception.
- Re-enable stream flags one at a time.
- Run reconciliation before accepting new import apply requests.

## Acceptance Criteria

- [ ] V2-036 is implemented as Phase 1 read-only sync/reconciliation under `P1-012`.
- [ ] Engineering start remains blocked until BD-036-001 is closed with named owners and passing dependency readiness evidence.
- [ ] Manual/file export snapshot cursors are durable, replay-safe, and transaction-bound.
- [ ] V2-029-backed artifacts are accepted only after finalized V2-029 upload evidence with a required `upload_id`; non-upload origins remain rejected until a future accepted provenance contract exists.
- [ ] Every API route matches the request schema, response schema, pagination/filter/sort contract, idempotency behavior, and stable error envelope defined here.
- [ ] Protected source snapshot registration, sensitive reconciliation/conflict/export, replay/DLQ, source-control, and tenant threshold override routes have V2-026 `auth_step_up_action` rows/action keys, generated constants, V2-004 route metadata, target binding, tenant binding, denial/audit coverage, two-person approval coverage where required, and passing oasdiff/Spectral route-diff gates.
- [ ] Reconciliation reports compare source snapshots with Zapna canonical state and previous approved import snapshots.
- [ ] Reconciliation run/item reads and CSV exports use the exact deterministic ordering, recommended action enum, column order, formatting rules, row limits, and golden fixtures defined here.
- [ ] Drift thresholds create severity, alerts, and review tasks only.
- [ ] Default cadence values and tenant threshold overrides use the schema, bounds, approvals, expiry, and rollback behavior defined here.
- [ ] Conflict queue actions are capability-checked, reasoned, idempotent, and audited.
- [ ] Every conflict action/status/severity pair follows the transition matrix and creates only the specified audit/event/workflow side effects.
- [ ] Safe JSONB payloads, reason codes, audit payloads, and export rows pass schema, size-limit, and redaction tests.
- [ ] No V2-036 path automatically changes active canonical commerce rows.
- [ ] No direct public ERP transport exists in code, config, tests, docs, or examples.
- [ ] No ERP writeback, voucher push, stock mutation, ledger mutation, or tax document push exists.
- [ ] External ERP/POS is not live checkout authority.
- [ ] Reports and exports are tenant-scoped, permission-checked, rate-limited, and audit-logged.
- [ ] Retention durations and export rate limits are enforced with the numeric values in this spec.
- [ ] Events, metrics, spans, dashboards, SLOs, alert routing, and support/admin visibility match the ownership and privacy constraints in this spec.
- [ ] Unit, integration, E2E, security/privacy, observability, and runbook tests pass.
- [ ] Production gate artifacts, merchant/admin signoff record with mandatory tenant-side `merchant_admin_actor_id`, runbook drill evidence, and rollback decision ownership are enforced before any real tenant rollout.

## Definition Of Done

V2-036 implementation work is done only after BD-036-001 is closed, the read-only sync and reconciliation engine can consume safe V2-029-backed manual/file export snapshots through V2-033 `source_file_id`, `batch_id`, internal tenant-scoped `staging_ref_set`, `staging_ref_set_hash`, and lineage summaries, materialize candidates through the registry-backed source snapshot abstraction, maintain durable cursors, produce deterministic drift reports and exports, route conflicts through the transition matrix, emit registered events/audit/metrics, satisfy retention and rate-limit tests, and prove that no raw parsing/staging ownership, automatic commerce-impacting write, external live checkout authority, public ERP access, direct ERP HTTP/API path, connector marketplace path, or ERP writeback path exists. Production rollout is a separate gate and remains blocked until the production gate checklist and tenant signoff record pass.
