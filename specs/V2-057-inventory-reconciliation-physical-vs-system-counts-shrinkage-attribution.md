spec_id: V2-057
title: Inventory Physical Reconciliation - Physical vs System Counts and Shrinkage Attribution
contract_status: Implementation contract repaired; production blocked by explicit launch decisions
production_enablement_status: Blocked - pilot outlet, support authority, retention/export approval, smoke, rollback, and remaining gate evidence required
owner_status: Blocked - named launch, support, SRE, QA, privacy/legal, audit, ERP/POS, and remaining-gate owners required before production
source_v2_spec: specs_v2/V2-057-inventory-reconciliation-physical-vs-system-counts-shrinkage-attribution.md
worker_source: blocked_unblock_work/V2-057
generated_at: 2026-06-13

---
spec_id: V2-057
title: Inventory Physical Reconciliation - Physical vs System Counts and Shrinkage Attribution
contract_status: Implementation contract repaired; production blocked by explicit launch decisions
production_enablement_status: Blocked - single pilot outlet manual/spot-count rollout requires named pilot, support authority, ERP import/reconciliation evidence, retention/export approval, production smoke, rollback drill, and remaining gate evidence
owner_status: Blocked - named launch, support, SRE, QA, privacy/legal, audit, ERP/POS, and remaining-gate owners required before production
source_v2_spec: specs_v2/V2-057-inventory-reconciliation-physical-vs-system-counts-shrinkage-attribution.md
worker_source: spec_hardening_work/V2-057 plus blocked_unblock_work/V2-057 autonomous unblock pass
autonomous_decisions:
  - Manual stock corrections and spot counts are Phase 1; scheduled full/cyclic counts are gated.
  - Pilot scope is one tenant and one outlet by default.
  - Zapna canonical inventory_balance is checkout and reservation authority.
  - External ERP/POS is read-only import/reconciliation evidence; no writeback in V2-057 Phase 1.
  - Every non-zero stock adjustment is ledgered, tenant-scoped, outlet-scoped, audited, idempotent, and reason-coded.
  - High-impact adjustments require fresh step-up, owner/admin approval, and two-person separation.
  - POS, picker, scanner, scale, and ERP/POS data are evidence only, not stock authority.
official_sources_used:
  - second_pass_report.md
  - v2_readiness_matrix.json
  - specs_v2/_implementation_order.md
  - specs_v2/_mvp_boundary.md
  - specs_v2/_open_questions.md
  - specs_v2/_capability_registry.md
  - specs_v2/_permission_matrix_baseline.md
  - specs_v2/_step_up_action_registry.md
  - specs_v2/_route_namespace_registry.md
  - specs_v2/_feature_flag_registry.md
  - specs_v2/_event_schema_registry.md
  - specs_v2/_metric_alert_registry.md
  - specs_v2/_observability_baseline.md
  - specs_v2/_test_evidence_baseline.md
  - specs_v2/V2-057-inventory-reconciliation-physical-vs-system-counts-shrinkage-attribution.md
  - spec_hardening_work/V2-057/
  - blocked_unblock_work/V2-003/readiness_after.json
  - blocked_unblock_work/V2-013/readiness_after.json
  - blocked_unblock_work/V2-016/readiness_after.json
  - blocked_unblock_work/V2-024/readiness_after.json
  - blocked_unblock_work/V2-032/readiness_after.json
  - blocked_unblock_work/V2-036/readiness_after.json
  - specs_v2/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md
remaining_human_gates:
  - outlet count procedure and pilot outlet signoff
  - staffed support/recovery authority
  - owner/admin high-impact approval roster
  - retention/export/sealed evidence approval
  - ERP import/reconciliation evidence where imported data seeds canonical stock
feature_flags:
  - inventory.spot_counts.enabled: false
  - inventory.stock_corrections.enabled: false
  - inventory.adjustment_apply.enabled: false
  - inventory.auto_adjust.enabled: false
  - inventory.scheduled_counts.enabled: false
  - inventory.shrinkage_rollups.enabled: false
  - inventory.erp_reconciliation.enabled: false
  - inventory.erp_mirror.enabled: false_forbidden_in_phase1
  - operator.inventory_counts_ui.enabled: false
  - operator.shrinkage_ui.enabled: false
implementation_order:
  - schema, RLS, capabilities, flags, event fixtures, and audit-safe builders
  - dry-run count sessions and correction requests without stock apply
  - spot-count capture and variance review for one outlet
  - manager-reviewed adjustment ledger with apply flag off
  - reservation-conflict integration and high-impact approval tests
  - controlled one-outlet adjustment apply after production gates
  - shrinkage rollups and scheduled counts only after pilot evidence
---

## Summary

V2-057 defines the production contract for physical inventory reconciliation in Zapna: manual stock correction requests, spot count sessions, physical count capture, variance review, reason attribution, approval, append-only stock adjustment ledger, audit, operator UI projections, observability, tests, and rollout gates.

The Phase 1 contract is deliberately conservative. For a single pilot outlet, store staff can request and run spot counts, record physical counts, attach picker/POS/scanner/scale evidence, review variance, and apply approved stock adjustments to Zapna canonical `inventory_balance` only after the production apply gates pass. Scheduled full/cyclic counts, automatic adjustment, shrinkage exports, multi-outlet transfer handling, and any ERP/POS writeback remain disabled.

Checkout authority remains Zapna canonical stock. External ERP/POS can seed import evidence and reconciliation reports after approved import, but it cannot authorize Zapna checkout, reservation, stock adjustment, refund, invoice, voucher, or fulfillment state. V2-057 does not write stock journals, vouchers, or adjustment records back to ERP/POS.

This spec is not production-ready while the blocked decisions near the end of this document remain open. Engineering may implement only the disabled, testable contract behind default-off flags until the production gate evidence is attached.

## MVP / Phase Classification

Phase 1 store-operations hardening, pilot supporting.

Included in Phase 1:

- Manual stock correction requests.
- Spot counts for one pilot outlet.
- Manager-reviewed adjustment proposals and apply flow behind flags.
- Reason-coded, append-only stock adjustment ledger.
- Reservation conflict checks before unsafe negative apply.
- Read-only shrinkage summary from applied adjustment rows.
- Operator console route-state implementation with production actions disabled until gates pass.

Deferred:

- Scheduled cyclic/full counts.
- Automatic stock adjustment apply.
- Shrinkage exports with real tenant data.
- Multi-outlet transfer reconciliation.
- ERP/POS writeback, voucher push, stock journal push, or live ERP checkout authority.

## Goals

- Compare physical stock with Zapna canonical system stock for a tenant/outlet/listing/UOM.
- Record physical count evidence without trusting hardware, picker, POS, ERP, or client data as authority.
- Require controlled reason codes for all non-zero stock adjustments.
- Apply approved adjustments through `stock_adjustment_ledger` and V2-024 `inventory_movement_ledger`.
- Block unsafe negative adjustments when active reservations would be violated.
- Require fresh step-up, owner/admin approval, and two-person separation for high-impact changes.
- Keep all data tenant-scoped, outlet-scoped, auditable, and recoverable.
- Support V2-013 Store Operations Console state projections and disabled/actionable states.
- Provide production gates for support authority, outlet count, ERP import/reconciliation evidence, retention, observability, and rollback.

## Non-goals

- No ERP/POS writeback, sales voucher push, stock journal push, or live ERP lookup during checkout.
- No scheduled full/cyclic count production rollout in Phase 1.
- No automatic adjustment apply in Phase 1 production.
- No direct scanner, scale, camera, or POS hardware driver implementation.
- No replacement of V2-003 reservation/order state machines.
- No purchase order, supplier debit note, procurement, or POS cash close workflow.
- No customer-facing exact stock quantity display.
- No multi-outlet balancing or transfer reconciliation; V2-062 owns future multi-outlet behavior.

## Dependencies

| Spec | Dependency |
|---|---|
| V2-004 | Tenant context, RLS, shared idempotency, migrations, problem errors, OpenAPI conventions. |
| V2-024 | `store_listing`, `inventory_balance`, `inventory_movement_ledger`, quantity precision, inventory state, barcode/listing validation. |
| V2-003 | Reservation conflict interface and accepted recovery states for stock already reserved by orders. |
| V2-013 | Store Operations Console route shell, `/v1/operator/*` namespace, state matrices, generated clients. |
| V2-016 | Picker evidence for scan, weight, unavailable, mismatch, and substitution facts. |
| V2-026 | Capabilities, service principals, fresh step-up, two-person approval, session revocation. |
| V2-048 | Feature flags, kill switches, stale flag audit, safe-disable behavior. |
| V2-050 | Route namespace, quantity serialization, cursor pagination, stable errors, generated client compatibility. |
| V2-051 | Event schema registration, fixtures, producer capabilities, replay/DLQ behavior. |
| V2-052 | Audit safe fields, retention table bindings, sealed evidence, export controls. |
| V2-032/V2-036 | BYO-ERP import/reconciliation evidence, read-only Phase 1 model, no live checkout authority, no writeback. |
| V2-008 | POS correction request source; POS cannot apply stock directly. |
| V2-029 | Evidence upload references and access control for photos/documents when needed. |

## Source Of Truth And Mutation Boundaries

| Domain fact | Source of truth | Read path | Write path | Explicitly not authority |
|---|---|---|---|---|
| Sellable stock balance | V2-024 `inventory_balance` plus V2-024 `inventory_movement_ledger` | V2-057 reads by tenant/outlet/listing/balance version | Only V2-057 approved adjustment apply transaction may write, and only by appending `stock_adjustment_ledger` plus movement ledger | ERP/POS export, scanner, scale, picker, client cache, analytics table |
| Active reservation constraint | V2-003 reservation interface | Freeze precheck and adjustment blocker checks | No V2-057 writes to reservation/order state | Count session, stock correction request, support note |
| Physical count evidence | V2-057 `inventory_count_capture` and V2-029 evidence refs | Count session detail and audit drilldown | Append-only capture rows with non-authoritative V2-004 idempotency record references | Hardware readings, barcode payloads, photos, raw ERP payloads before server validation |
| Adjustment approval | V2-057 `inventory_variance_review` | Count session detail, support/admin health, audit | Manager/owner/admin approval actions with separation checks and step-up where required | POS supervisor, picker, source actor, automated import |
| Stock adjustment | V2-057 `stock_adjustment_ledger` joined to V2-024 movement ledger | Count session, adjustment, support/admin, shrinkage rollup | Single transactional apply worker after approval, gates, and reservation checks | `stock_correction_request` by itself, direct SQL, ERP/POS writeback |
| Shrinkage attribution | V2-057 `inventory_shrinkage_daily` aggregate rebuilt from applied adjustment rows | Aggregate dashboard and export after gates | Rollup job only; can be recomputed from ledger | User-entered note, raw capture evidence, customer-facing stock UI |

All stock-changing write paths must lock the target `inventory_balance`, compare the expected balance version or freeze token, write audit, append the adjustment ledger, append the movement ledger, update the balance, and insert outbox rows in the same transaction. If any part fails, the transaction rolls back and the V2-004 `idempotency_record` for the `Idempotency-Key` header remains the only replay/conflict authority. No route, background job, support workflow, dashboard, analytics export, or imported evidence may bypass this mutation boundary.

## Users / Actors

| Actor | Allowed use | Explicitly denied |
|---|---|---|
| Store operator | Read count sessions, capture assigned counts, create correction request if granted. | High-impact approval, direct stock apply. |
| Store manager | Create spot count, review variance, approve low-impact correction, request apply. | Self-approval where they counted/reviewed, cross-outlet action. |
| Store owner/admin | Approve high-impact adjustments, review shrinkage and failed reconciliation. | Platform-wide tenant detail outside scope. |
| Picker/picker lead | Submit scan, weight, unavailable, mismatch evidence. | Direct stock adjustment. |
| POS supervisor | Submit stock correction evidence when item is physically present and system stock blocks POS flow. | Direct stock adjustment or session closure. |
| Platform support | Case-bound investigation and recovery support. | Broad RLS bypass, raw evidence browsing without case. |
| System worker | Freeze expiry, adjustment apply, rollups, reconciliation jobs. | Cross-tenant batch writes without tenant context. |

## User/System Journeys

### Spot Count For One Listing

1. Manager opens `/operator/stock-corrections` or `/operator/inventory/count-sessions`.
2. Manager creates a spot count for one `store_listing_id`, outlet, warehouse, and UOM.
3. API validates tenant/outlet scope, listing status, active `inventory_balance`, feature flag, and no conflicting active session.
4. Session snapshots system stock and enters `frozen` or `counting` according to freeze mode.
5. Operator captures quantity manually or through evidence from scanner, scale, picker, or POS.
6. Server validates listing, barcode/UOM/precision, evidence freshness, and expected item version.
7. Server computes variance and returns `variance_none`, `manager_review_required`, or high-impact states.
8. Approved apply writes audit, adjustment ledger, movement ledger, and outbox in one transaction.
9. Operator sees applied, blocked by reservation, or failed reconciliation state.

### POS Or Picker Mismatch

1. POS or picker flow sees item physically present while system stock blocks progress.
2. Source creates `stock_correction_request` with listing, outlet, expected stock version, reason, and evidence.
3. V2-057 reviews the request. If accepted, it creates or links to a spot count item.
4. The correction request never applies stock directly. POS/picker may retry only after the linked count session adjustment reaches `adjusted` or `closed_no_adjustment`; the source cannot mutate stock directly.

### High-Impact Adjustment

1. Variance crosses high-impact policy by value, repeated variance, or reason.
2. API requires `inventory_adjustment_high_value` step-up and owner/admin approval.
3. Approver must be different from counter, first reviewer, and adjustment applier.
4. Approval, denial, or expiry is audited.

### ERP Import/Reconciliation Evidence

1. ERP/POS export or V2-036 read-only reconciliation report identifies a stock discrepancy.
2. The discrepancy can create evidence or a correction request.
3. V2-057 still validates against Zapna canonical inventory and applies only to Zapna canonical rows.
4. No ERP/POS writeback is attempted.

## Functional Requirements

- FR-057-001: Count session types are `spot`, `cyclic`, and `full`; Phase 1 production enables only `spot`.
- FR-057-002: Every session is scoped by `tenant_id`, `outlet_id`, optional `warehouse_code`, `session_type`, `count_scope`, `freeze_mode`, status, version, and timestamps.
- FR-057-003: Phase 1 sessions cannot cross outlet boundaries.
- FR-057-004: Every count item references `inventory_balance_id`, `store_listing_id`, listing version, stock UOM, quantity precision, and snapshot quantities.
- FR-057-005: Submitted counts are append-preserving. Corrections create a new capture/review action.
- FR-057-006: New writes to stale catalog names are forbidden; active contract uses `store_listing`, `inventory_balance`, and `inventory_movement_ledger`.
- FR-057-007: Freeze modes are `hard_freeze` and `soft_freeze`; Phase 1 defaults to hard freeze when possible.
- FR-057-008: `hard_freeze` marks scoped balances `reconciling` and blocks new reservations, POS finalization, picker stock commits, return restocks, import stock writes, and manual adjustments for those balances.
- FR-057-009: `soft_freeze` is allowed only for spot counts and must mark variance as movement-adjusted.
- FR-057-010: Freeze release is idempotent and restores only balances still owned by the session freeze token.
- FR-057-011: Capture methods are `manual_entry`, `operator_barcode`, `edge_scanner`, `picker_camera`, `scale_reading`, `pos_evidence`, `erp_reconciliation_evidence`, and `bulk_import_draft`.
- FR-057-012: Hardware/client/import captures are evidence only; server validation selects accepted count quantity.
- FR-057-013: Quantity API fields are strings following V2-050 or internal integer milliunits. JSON floats are rejected.
- FR-057-014: Weighted items require V2-024 precision and scale policy. Manual weighted counts above low-impact threshold cannot auto-apply.
- FR-057-015: Variance is `counted_qty_milliunits - expected_system_qty_milliunits`.
- FR-057-016: At least one controlled reason code is required before non-zero adjustment approval.
- FR-057-017: Default reason codes include `theft`, `damage`, `expiry`, `mispick`, `supplier_short`, `customer_return_not_restocked`, `pos_sale_not_synced`, `erp_sync_lag`, `barcode_label_error`, `scale_error`, `counting_error`, `system_error`, and `unknown`.
- FR-057-018: `system_error`, `erp_sync_lag`, `barcode_label_error`, `scale_error`, and `counting_error` are reported separately from physical shrinkage.
- FR-057-019: `unknown` counts as shrinkage by default until a later accepted analytics policy changes downstream consumption.
- FR-057-020: Low-impact adjustment requires manager review.
- FR-057-021: High-impact adjustment requires owner/admin approval, fresh step-up, and two-person separation.
- FR-057-022: High-impact threshold defaults to single item value above 1000000 paise, session value above 5000000 paise, repeated variance 3 or more times in 90 days, or any `theft` reason.
- FR-057-023: Adjustment apply locks the target balance, verifies expected version or freeze token, writes adjustment ledger, updates balance, appends movement ledger, writes audit, and inserts outbox rows in one transaction.
- FR-057-024: Negative adjustment apply is blocked when counted quantity is below active reserved quantity unless V2-003 exposes an accepted recovery state.
- FR-057-025: Applied adjustment rows are append-only. Mistakes require reversal or forward-fix rows.
- FR-057-026: External ERP/POS reconciliation can create evidence and reports only. V2-057 must not write to ERP/POS.
- FR-057-027: Feature flags cannot disable audit writes, RLS, freeze release, read access to existing sessions, or reconciliation recovery.
- FR-057-028: Phase 1 has no `auto_adjustable` state and no automatic apply path. Low-impact variance may enter `review_eligible`, which only means a manager can review it; it cannot write stock without approval and apply.
- FR-057-029: `stock_correction_request` is count-backed only in Phase 1. Accepted requests must create or link one count session item before any adjustment can be approved or applied.
- FR-057-030: Low-impact non-zero adjustment requires at least two distinct human actors: a counter/source actor and a manager reviewer/approver. If the manager is also the counter, source actor, or capture submitter, owner/admin approval is required.
- FR-057-031: `apply_requested_by_actor_id` must differ from every counter/source actor for the affected items. The physical stock mutation is executed by the `inventory_adjustment_apply` service principal, not by a browser session.
- FR-057-032: Support actions require a case id, scoped capability, reason code, and audit row; support cannot create, approve, or apply adjustments without the same tenant/outlet, separation, and step-up controls.
- FR-057-033: Customer-facing stock endpoints must never return exact counted, expected, variance, adjustment, or shrinkage quantities from V2-057.
- FR-057-034: Analytics and dashboard reads use aggregate safe fields only and cannot expose raw evidence, free-text notes, raw ERP payloads, raw barcode values, private unit cost, or actor identity.

## Data Model

| Entity | Key fields | Notes |
|---|---|---|
| `inventory_count_session` | `id`, `tenant_id`, `outlet_id`, `warehouse_code`, `session_type`, `count_scope`, `freeze_mode`, `status`, `scheduled_for`, `freeze_started_at`, `freeze_expires_at`, `started_by_actor_id`, `policy_snapshot`, `version` | RLS by tenant; indexed by tenant/outlet/status/date. |
| `inventory_count_session_scope` | `id`, `tenant_id`, `session_id`, `inventory_balance_id`, `store_listing_id`, `expected_stock_version`, `freeze_token`, snapshot quantity fields | Unique per session/balance. |
| `inventory_count_item` | `id`, `tenant_id`, `session_id`, `inventory_balance_id`, `store_listing_id`, `stock_uom`, `expected_system_qty_milliunits`, `accepted_count_qty_milliunits`, `variance_qty_milliunits`, `review_state`, `version` | Value fields restricted from broad operator views. |
| `inventory_count_capture` | `id`, `tenant_id`, `count_item_id`, `capture_method`, `captured_qty_milliunits`, `evidence_ref_type`, `evidence_ref_id`, `validation_result`, `captured_by_actor_id`, `idempotency_record_scope`, `idempotency_record_ref_hash` | Append-only evidence/capture rows; idempotency fields are support references only. |
| `inventory_variance_policy` | threshold fields, repeat variance window, active/version fields | Policy is snapshotted onto sessions at freeze start. |
| `inventory_variance_review` | `id`, `tenant_id`, `count_item_id`, `review_state`, `reviewed_by_actor_id`, `approved_by_actor_id`, `second_approved_by_actor_id`, `apply_requested_by_actor_id`, `step_up_id`, `reason_codes`, `safe_note_hash` | Enforces reason, separation, and step-up requirements. |
| `inventory_shrinkage_reason` | `reason_code`, `reason_class`, booleans for physical shrinkage, velocity default, evidence, review | Seeded controlled vocabulary. |
| `stock_correction_request` | `id`, `tenant_id`, `outlet_id`, source fields, listing/balance refs, requested delta, reason/evidence, expected stock version, linked `session_id`/`count_item_id`, state, version | Count-backed only; cannot directly change stock. |
| `stock_adjustment_ledger` | `adjustment_id`, tenant/outlet/balance/listing refs, before/delta/after quantities, reason codes, approval id, non-authoritative idempotency record references, `reconciliation_state`, reversal refs | Append-only; writes movement ledger in same transaction. |
| `inventory_shrinkage_daily` | tenant/outlet/listing/date/reason/value confidence aggregates | Aggregate operational table; no raw PII or raw evidence URLs. |

Every tenant-scoped table has `tenant_id NOT NULL`, RLS enabled, tenant/outlet indexes where applicable, and safe retention binding before production.

DDL-grade constraints:

- Primary ids are UUIDv7 or equivalent sortable UUIDs; all foreign keys include `tenant_id` and reject cross-tenant references.
- `inventory_count_session_scope` has unique `(tenant_id, session_id, inventory_balance_id)` and active-session exclusion on `(tenant_id, outlet_id, inventory_balance_id)` for non-terminal sessions.
- `inventory_count_capture` stores `idempotency_record_scope` and `idempotency_record_ref_hash` only for audit/support correlation; it has no domain idempotency uniqueness constraint or request hash, and replay/conflict decisions occur only in V2-004 before handler logic.
- Quantity columns ending in `_milliunits` are signed 64-bit integers with UOM precision checks; public JSON quantities are strings; JSON numbers/floats are rejected before persistence.
- `inventory_variance_review.reason_codes` must be non-empty before approving a non-zero variance and each code must exist in active `inventory_shrinkage_reason`.
- `inventory_variance_review` rejects approval when `approved_by_actor_id` equals any `captured_by_actor_id`, correction `source_actor_id`, or `apply_requested_by_actor_id` for the same affected item.
- `stock_correction_request` cannot enter a terminal accepted state unless `linked_session_id` and `linked_count_item_id` are populated.
- `stock_adjustment_ledger` is append-only. Updates are limited to retry-safe reconciliation metadata; quantity, reason, actor, approval, and balance refs are immutable after insert.
- At most one non-reversed adjustment ledger row may exist for `(tenant_id, count_item_id, approval_id)`.
- Reversal rows must reference the original `adjustment_id`, invert the delta exactly, carry a new approval id, and never delete or mutate the original row.

## API Contract

All routes use `/v1`, V2-050 problem errors, generated OpenAPI schemas, bearer auth, request IDs, cursor pagination, and idempotency keys for mutations. Producer and API owner for these routes is the V2-057 Inventory Reconciliation service. Consumers are V2-013 Store Operations Console, V2-008 POS correction source, V2-016 picker evidence source, V2-003 reservation services, V2-024 inventory services, support/admin tooling, and analytics pipelines only through the safe event and aggregate contracts below.

### Shared API Schemas

- `InventoryQtyString`: decimal string matching `^-?[0-9]+(\\.[0-9]{1,3})?$`; JSON numbers are rejected with `quantity.invalid_format`.
- `Milliunits`: signed 64-bit integer used only inside service and event payloads.
- `MoneyPaise`: signed 64-bit integer; private unit cost is omitted unless the caller has approval/finance scope.
- `ActorRef`: `{actor_id_hash, actor_type, capability, support_case_id?}`; raw actor ids are not returned to normal operator views.
- `EvidenceRef`: `{evidence_ref_type, evidence_ref_id, evidence_digest, captured_at}`; raw evidence URLs and raw ERP payloads are never returned.
- `ProblemResponse`: `{type, title, status, code, detail?, request_id, trace_id?, invalid_params?, safe_retry_after_seconds?}`.
- `IdempotencyResult`: `{idempotency_record_scope, idempotency_record_ref_hash, replayed, first_seen_at}`; the request hash stays only in V2-004 `idempotency_record`.
- `Page`: `{next_cursor, limit, has_more}`; cursor is opaque, tenant scoped, and expires after 24 hours.
- `CountSessionSummary`: `{session_id, tenant_id_hash, outlet_id, warehouse_code?, session_type, freeze_mode, status, item_count, variance_count, high_impact_count, freeze_started_at?, freeze_expires_at?, version, created_at, updated_at}`.
- `CountSessionDetail`: `{session: CountSessionSummary, scope: CountScope[], items: CountItemDetail[], blockers: AdjustmentBlocker[], approvals: ApprovalSummary[], audit_refs: AuditRef[]}`.
- `CountScope`: `{inventory_balance_id, store_listing_id, expected_stock_version, stock_uom, expected_system_qty, freeze_token_hash?, snapshot_at}`.
- `CountItemDetail`: `{item_id, inventory_balance_id, store_listing_id, stock_uom, expected_system_qty, accepted_count_qty?, variance_qty?, review_state, reason_codes, high_impact, captures: CaptureSummary[], version}`.
- `CaptureSummary`: `{capture_id, capture_method, captured_qty, validation_result, captured_by_actor_id_hash, evidence_ref?, created_at}`.
- `StockCorrectionRequestView`: `{correction_id, source_type, source_ref_hash?, outlet_id, store_listing_id, inventory_balance_id?, requested_delta_qty?, reason_codes, evidence_refs, expected_stock_version, linked_session_id?, linked_count_item_id?, state, version, created_at, updated_at}`.
- `AdjustmentApplyResponse`: `{session_id, applied_adjustment_ids, blocked_items, failed_items, ledger_refs, movement_ledger_refs, audit_refs, idempotency}`.
- `ShrinkageSummaryResponse`: `{range, outlet_id, reason_class_rows, listing_rows?, unknown_recategorization_rate, rollup_lag_seconds, confidence}`.
- `ReconciliationHealthResponse`: `{open_freezes, expired_freezes, pending_adjustments, failed_reconcile, dlq_counts, rollup_lag_seconds, flag_state, gate_state}`.

### Idempotency And Error Matrix

Every POST requires the V2-004 `Idempotency-Key` header except internal read-only checks when explicitly stated. Replaying the same key with the same canonical request returns the original status, body, `Idempotency-Replayed: true`, and the original audit refs from the shared `idempotency_record (tenant_id, scope, key)`. Replaying the same key with a different canonical request returns `409 idempotency.key_reuse` and performs no side effects. Mutations that fail before persistence may be retried with the same key; mutations that fail after persistence must replay from the V2-004 stored response and ledger/outbox state and must not duplicate ledger rows.

Common problem codes are `auth.required`, `auth.step_up_required`, `permission.denied`, `inventory.scope_invalid`, `inventory.session_conflict`, `inventory.freeze_precheck_failed`, `inventory.freeze_conflict`, `inventory.evidence_invalid`, `inventory.count_item_version_conflict`, `inventory.reservation_conflict`, `inventory.stock_version_conflict`, `inventory.auto_apply_forbidden`, `inventory.correction_requires_count_item`, `approval.two_person_required`, `approval.separation_required`, `reason.required`, `flag.disabled`, `gate.production_blocked`, `export.gate_missing`, `erp_writeback_not_supported`, `idempotency.key_reuse`, and `rate_limited`.

### Endpoint Contracts

| Endpoint | Consumers | Request schema | Success schema | Error/idempotency/privacy behavior | Required examples |
|---|---|---|---|---|---|
| `GET /v1/operator/inventory/count-sessions` | Store Operations Console, support case view | Query `{outlet_id, status?, session_type?, from?, to?, cursor?, limit?}` | `200 {data: CountSessionSummary[], page: Page}` | Deny cross-outlet without existence leak; omit private value fields. | `api.v2_057.count_sessions.list.{response,problem}.json` |
| `POST /v1/operator/inventory/count-sessions` | Manager/owner UI | Body `{outlet_id, warehouse_code?, session_type, freeze_mode, count_scope:{store_listing_ids?, inventory_balance_ids?}, scheduled_for?, reason_code, client_reference_id?}` | `201 {data: CountSessionDetail, audit_refs, idempotency}` | Phase 1 rejects non-`spot` with `flag.disabled`; conflicting active scope returns `inventory.session_conflict`. | `api.v2_057.count_sessions.create.{request,response,problem,replay}.json` |
| `GET /v1/operator/inventory/count-sessions/{session_id}` | Manager/operator/support | Path `{session_id}` | `200 {data: CountSessionDetail}` | Object predicate by tenant/outlet/session; raw notes and evidence URLs redacted. | `api.v2_057.count_sessions.detail.{response,problem}.json` |
| `POST /v1/operator/inventory/count-sessions/{session_id}/start-freeze` | Manager UI, system worker recovery | Body `{expected_session_version, freeze_ttl_minutes, precheck_required}` | `200 {data: CountSessionDetail, audit_refs, events, idempotency}` | Runs V2-003/V2-024 precheck; failure returns blockers and no partial freeze. | `api.v2_057.count_sessions.start_freeze.{request,response,problem,replay}.json` |
| `POST /v1/operator/inventory/count-sessions/{session_id}/items/{item_id}/captures` | Operator/manager capture UI, picker/POS evidence bridge | Body `{expected_item_version, capture_method, quantity: InventoryQtyString, stock_uom, evidence_ref?, barcode_hash?, device_ref_hash?, captured_at}` | `201 {data: CountItemDetail, audit_refs, events, idempotency}` | Hardware/import data is evidence only; invalid evidence returns `inventory.evidence_invalid`; customer PII and raw payloads forbidden. | `api.v2_057.count_items.capture.{request,response,problem,replay}.json` |
| `POST /v1/operator/inventory/count-sessions/{session_id}/submit` | Operator/manager UI | Body `{expected_session_version, submitted_item_ids, safe_note_hash?}` | `200 {data: CountSessionDetail, audit_refs, events, idempotency}` | Requires all scoped items captured or explicitly marked missing; stale version returns conflict. | `api.v2_057.count_sessions.submit.{request,response,problem,replay}.json` |
| `POST /v1/operator/inventory/count-sessions/{session_id}/items/{item_id}/review` | Manager/owner UI | Body `{expected_item_version, decision, accepted_count_qty?, reason_codes, evidence_refs?, recount_required?, safe_note_hash?}` | `200 {data: CountItemDetail, audit_refs, events, idempotency}` | Non-zero variance requires reason; low-impact same actor fails `approval.separation_required`; `auto_adjustable` is rejected with `inventory.auto_apply_forbidden`. | `api.v2_057.count_items.review.{request,response,problem,replay}.json` |
| `POST /v1/operator/inventory/count-sessions/{session_id}/approve` | Manager/owner/admin approval UI | Body `{expected_session_version, item_ids, decision, reason_codes, step_up_token?, approval_comment_hash?}` | `200 {data:{session_id, approval_id, approved_item_ids, approval_state}, audit_refs, events, idempotency}` | High-impact requires step-up and owner/admin; approval actor cannot be counter/source/reviewer where policy forbids. | `api.v2_057.count_sessions.approve.{request,response,problem,replay}.json` |
| `POST /v1/operator/inventory/count-sessions/{session_id}/apply-adjustments` | Manager apply request UI, system apply worker | Body `{expected_session_version, approval_id, gate_snapshot_id, dry_run?}` | `200 AdjustmentApplyResponse` | Requires `inventory.adjustment_apply.enabled`, closed production gates, reservation precheck, and service-principal mutation; otherwise `gate.production_blocked` or `inventory.reservation_conflict`. | `api.v2_057.count_sessions.apply_adjustments.{request,response,problem,replay}.json` |
| `POST /v1/operator/inventory/count-sessions/{session_id}/cancel` | Manager UI, support recovery | Body `{expected_session_version, cancel_reason_code, safe_note_hash?}` | `200 {data: CountSessionDetail, audit_refs, events, idempotency}` | Releases only freezes owned by session token; cannot cancel after applied adjustment except by forward-fix workflow. | `api.v2_057.count_sessions.cancel.{request,response,problem,replay}.json` |
| `POST /v1/operator/inventory/count-sessions/{session_id}/release-freeze` | Support/admin recovery | Body `{expected_session_version, freeze_token_hash, recovery_reason_code, support_case_id}` | `200 {data:{released_scope_count, session_status}, audit_refs, events, idempotency}` | Case-bound capability required; does not apply or reverse stock. | `api.v2_057.count_sessions.release_freeze.{request,response,problem,replay}.json` |
| `GET /v1/operator/stock-corrections` | Operator/manager/POS support view | Query `{outlet_id, state?, source_type?, store_listing_id?, cursor?, limit?}` | `200 {data: StockCorrectionRequestView[], page: Page}` | Redacts raw POS/picker refs and evidence URLs. | `api.v2_057.stock_corrections.list.{response,problem}.json` |
| `POST /v1/operator/stock-corrections` | Operator/POS supervisor/picker lead/support case | Body `{outlet_id, source_type, source_ref_hash?, store_listing_id, inventory_balance_id?, requested_delta_qty?, reason_codes, evidence_refs, expected_stock_version, safe_note_hash?}` | `201 {data: StockCorrectionRequestView, audit_refs, events, idempotency}` | Does not mutate stock; missing evidence returns `inventory.evidence_invalid`; ERP/POS writeback attempt returns `erp_writeback_not_supported`. | `api.v2_057.stock_corrections.create.{request,response,problem,replay}.json` |
| `POST /v1/operator/stock-corrections/{correction_id}/action` | Manager/support case UI | Body `{expected_correction_version, action, linked_session_id?, linked_count_item_id?, rejection_reason_code?, evidence_refs?, safe_note_hash?}` where `action` is `request_evidence`, `start_review`, `reject`, `create_spot_count`, `link_spot_count`, or `mark_duplicate` | `200 {data: StockCorrectionRequestView, linked_count_session?: CountSessionSummary, audit_refs, events, idempotency}` | Direct `apply`, `applying`, or `applied` actions are invalid in Phase 1 and return `inventory.correction_requires_count_item`. | `api.v2_057.stock_corrections.action.{request,response,problem,replay}.json` |
| `GET /v1/operator/inventory/shrinkage/summary` | Manager/owner dashboard | Query `{outlet_id, from, to, reason_class?, confidence_min?}` | `200 ShrinkageSummaryResponse` | Aggregate only; no raw evidence, actor identity, customer data, or private unit cost. | `api.v2_057.shrinkage.summary.{response,problem}.json` |
| `GET /v1/operator/inventory/shrinkage/by-listing` | Manager/owner dashboard | Query `{outlet_id, from, to, reason_class?, cursor?, limit?}` | `200 {data: ShrinkageListingRow[], page: Page, rollup_lag_seconds}` | Suppress rows below privacy threshold until aggregated; unknown remains a distinct bucket. | `api.v2_057.shrinkage.by_listing.{response,problem}.json` |
| `GET /v1/operator/inventory/shrinkage/{store_listing_id}` | Manager/owner drilldown | Query `{outlet_id, from, to}` | `200 {data:{store_listing_id, reason_rows, adjustment_refs, confidence, rollup_lag_seconds}}` | Returns safe adjustment refs only, not raw notes/evidence. | `api.v2_057.shrinkage.detail.{response,problem}.json` |
| `POST /v1/operator/inventory/shrinkage/export` | Owner/manager export UI | Body `{outlet_id, from, to, format, reason_code, step_up_token}` | `202 {data:{export_job_id, state}, audit_refs, idempotency}` | Disabled until V2-052 export gates pass; otherwise returns `export.gate_missing`; signed URLs must be case/object-bound. | `api.v2_057.shrinkage.export.{request,response,problem,replay}.json` |
| `GET /v1/admin/inventory/reconciliation/health` | Platform support/admin/SRE | Query `{tenant_id?, outlet_id?, status?, cursor?, limit?}` | `200 ReconciliationHealthResponse` | Requires admin capability and support case for tenant detail; platform aggregate is hashed. | `api.v2_057.admin.health.{response,problem}.json` |
| `POST /v1/admin/inventory/reconciliation/jobs/{job_id}/replay` | Platform support/admin/SRE | Body `{job_id, replay_reason_code, support_case_id, expected_job_version}` | `202 {data:{job_id, replay_state, replay_attempt}, audit_refs, events, idempotency}` | Case-bound, step-up for tenant-specific replay, DLQ replay preserves original event id and attempt count. | `api.v2_057.admin.job_replay.{request,response,problem,replay}.json` |
| `POST /v1/internal/inventory/freeze-precheck` | V2-003/V2-024/order services | Body `{tenant_id, outlet_id, inventory_balance_ids, requested_operation, request_ref}` | `200 {data:{allowed, blockers: AdjustmentBlocker[], checked_at}}` | Service principal only; no operator PII; deny on stale reservation projection. | `api.v2_057.internal.freeze_precheck.{request,response,problem}.json` |
| `GET /v1/internal/inventory/adjustments/blockers` | Order/settlement/support services | Query `{tenant_id, outlet_id, inventory_balance_id?, session_id?}` | `200 {data: AdjustmentBlocker[]}` | Service principal only; returns blocker categories, not raw evidence or actor identities. | `api.v2_057.internal.adjustment_blockers.{response,problem}.json` |

## State Machines

### Count Session

| State | Allowed transitions |
|---|---|
| `draft` | `scheduled`, `freeze_pending`, `cancelled` |
| `scheduled` | `freeze_pending`, `cancelled` |
| `freeze_pending` | `frozen`, `freeze_failed`, `cancelled` |
| `frozen` | `counting`, `freeze_expired`, `cancelled` |
| `counting` | `reviewing_variances`, `freeze_expired`, `cancelled` |
| `reviewing_variances` | `approval_required`, `approved`, `recount_required`, `cancelled` |
| `recount_required` | `counting`, `cancelled` |
| `approval_required` | `approved`, `rejected`, `recount_required` |
| `approved` | `adjustment_posting`, `closed_no_adjustment`, `approval_expired` |
| `adjustment_posting` | `closed`, `failed_reconcile`, `reservation_conflict` |
| `reservation_conflict` | `reviewing_variances`, `cancelled`, `closed_with_waiver` |
| `failed_reconcile` | `adjustment_posting`, `closed_with_waiver` |
| `freeze_expired` | `cancelled`, `freeze_pending` |
| terminal | `cancelled`, `closed`, `closed_no_adjustment`, `closed_with_waiver` |

Forbidden transitions: count before snapshot, apply before approval, close with frozen balances, cross-tenant/outlet mutation, direct stock write without ledger, ERP/POS writeback, and stale expected version mutation.

### Count Item

| State | Allowed transitions |
|---|---|
| `pending_count` | `captured`, `count_conflict`, `marked_missing`, `cancelled` |
| `captured` | `variance_none`, `variance_detected`, `recount_required` |
| `count_conflict` | `captured`, `recount_required`, `cancelled` |
| `variance_none` | `closed_no_adjustment` |
| `variance_detected` | `review_eligible`, `manager_review_required`, `owner_approval_required`, `platform_finance_required`, `recount_required` |
| `review_eligible` | `manager_review_required`, `recount_required`, `closed_no_adjustment` |
| review states | `approved`, `rejected`, `recount_required` |
| `approved` | `adjustment_pending`, `closed_no_adjustment` |
| `adjustment_pending` | `adjusted`, `failed_reconcile`, `reservation_conflict` |
| terminal | `adjusted`, `closed_no_adjustment`, `rejected`, `cancelled` |

`review_eligible` is a display/review eligibility state only. It never schedules an apply job, never writes `stock_adjustment_ledger`, and never bypasses manager approval. The string `auto_adjustable` is forbidden in Phase 1 API responses, stored state, event payloads, analytics, and UI fixtures.

### Stock Correction Request

| State | Allowed transitions |
|---|---|
| `submitted` | `evidence_required`, `reviewing`, `rejected`, `spot_count_required`, `spot_count_linked` |
| `evidence_required` | `reviewing`, `rejected` |
| `reviewing` | `rejected`, `spot_count_required`, `spot_count_linked`, `duplicate` |
| `spot_count_required` | `spot_count_linked`, `rejected`, `cancelled` |
| `spot_count_linked` | `count_in_progress`, `rejected`, `cancelled` |
| `count_in_progress` | `resolved_by_count_adjusted`, `resolved_no_adjustment`, `failed_reconcile`, `reservation_conflict`, `cancelled` |
| terminal | `resolved_by_count_adjusted`, `resolved_no_adjustment`, `rejected`, `cancelled`, `duplicate`, `rejected_by_forward_fix` |

Forbidden stock correction transitions: `approved`, `applying`, and `applied` are not Phase 1 states for `stock_correction_request`. Any request body, stored row, event, fixture, or UI action attempting direct correction apply must fail with `inventory.correction_requires_count_item` and create no ledger row.

### Stock Adjustment Ledger

| State | Allowed transitions |
|---|---|
| `proposed` | `approval_required`, `approved`, `rejected`, `expired` |
| `approval_required` | `approved`, `rejected`, `expired` |
| `approved` | `apply_pending`, `approval_expired` |
| `apply_pending` | `applying`, `cancelled_before_apply` |
| `applying` | `applied`, `reservation_conflict`, `failed_reconcile`, `retry_pending` |
| `retry_pending` | `applying`, `failed_reconcile`, `cancelled_before_apply` |
| `applied` | `reversal_proposed`, `forward_fix_proposed`, `reconciled`, `failed_reconcile` |
| `reversal_proposed` | `reversal_approved`, `rejected` |
| `reversal_approved` | `reversal_applied`, `failed_reconcile` |
| terminal | `reconciled`, `rejected`, `expired`, `approval_expired`, `cancelled_before_apply`, `reversal_applied`, `forward_fix_applied` |

Ledger transitions are append-only. Compensation uses a new reversal or forward-fix row; it never edits or deletes the original adjustment. `applied` means V2-057 wrote `stock_adjustment_ledger`, V2-024 movement ledger, balance update, audit row, and outbox rows in the same committed transaction.

## Background Jobs

| Job | Trigger | Behavior |
|---|---|---|
| `inventory_freeze_expiry_watchdog` | Every 5 minutes | Releases expired freezes or moves session to recovery. |
| `inventory_adjustment_apply` | Approved adjustment and apply flag | Applies ledger and balance changes idempotently with deterministic lock ordering. |
| `inventory_adjustment_reconcile` | Schedule or failed reconcile | Compares Zapna adjustment ledger, movement ledger, and import/reconciliation evidence; no ERP writeback. |
| `inventory_shrinkage_rollup` | Adjustment applied or nightly | Recomputes aggregate partitions from ledger rows. |
| `inventory_repeat_variance_scan` | Nightly | Marks listings requiring high-impact review on next variance. |
| `inventory_count_evidence_cleanup` | Retention schedule | Applies V2-052 decisions to evidence references. |
| `inventory_reconciliation_report_ingest` | V2-036 report or manual import evidence | Converts read-only reconciliation deltas into evidence/correction candidates only. |

Jobs process one tenant/outlet unit at a time and preserve idempotency, checkpoint, audit, and DLQ state.

## Event, Outbox, Analytics, And Dashboard Contracts

### Outbox Contract

V2-057 writes outbox rows inside the same transaction as the source mutation. The V2-051 event system owns schema registration, replay, and DLQ mechanics; V2-057 owns payload correctness and safe-field construction.

Outbox row schema: `{event_id, event_type, schema_version, tenant_id, outlet_id, aggregate_type, aggregate_id, aggregate_version, dedupe_key, idempotency_record_scope?, idempotency_record_ref_hash?, occurred_at, producer_service, producer_capability, actor_ref?, support_case_id?, payload, privacy_class}`. Ordering key is `(tenant_id, outlet_id, aggregate_type, aggregate_id)`. `dedupe_key` is stable per committed state transition and is not HTTP replay authority. If outbox insert fails, the business transaction fails closed. Replay preserves `event_id`, increments `replay_attempt`, and must not reapply inventory mutations. DLQ after the registered retry policy requires support/admin replay with case id and audit.

| Event type | Producer | Consumers/owners | Payload schema | Privacy and error behavior |
|---|---|---|---|---|
| `inventory.count_session.created.v1` | Count session API | V2-013 UI, analytics | `{session_id, outlet_id, session_type, freeze_mode, scope_count, created_by_actor_hash, status}` | No product names or raw actor id; missing outbox blocks create. |
| `inventory.count_session.freeze_started.v1` | Start-freeze API/worker | V2-003, V2-024, V2-013, support health | `{session_id, freeze_token_hash, inventory_balance_ids, freeze_expires_at, expected_versions}` | Balance ids allowed only to internal consumers; external analytics receives counts only. |
| `inventory.count_session.freeze_released.v1` | Cancel/release/watchdog | V2-003, V2-024, V2-013, support health | `{session_id, released_scope_count, release_reason_code, recovery, support_case_id?}` | Recovery reason is controlled vocabulary only. |
| `inventory.count_capture.recorded.v1` | Capture API | V2-013 UI, analytics | `{session_id, count_item_id, capture_method, validation_result, captured_by_actor_hash, evidence_digest?, variance_bucket?}` | No raw barcode, photo URL, device serial, or ERP payload. |
| `inventory.variance.reviewed.v1` | Review API | V2-013 UI, analytics, audit export | `{session_id, count_item_id, review_state, reason_codes, high_impact, reviewer_actor_hash, separation_result}` | Safe note hash only; failure to emit rolls back review. |
| `inventory.adjustment.approval_recorded.v1` | Approve API | V2-013 UI, support/admin, analytics | `{session_id, approval_id, item_ids, approval_state, high_impact, approver_actor_hash, step_up_proof_hash?}` | Step-up token is never emitted; hash only. |
| `inventory.adjustment.apply_requested.v1` | Apply API | Apply worker, support/admin, analytics | `{session_id, approval_id, gate_snapshot_id, requested_by_actor_hash, dry_run}` | If gates closed, emits blocked analytics only and no apply job. |
| `inventory.adjustment.blocked.v1` | Apply worker/precheck | V2-013 UI, V2-003, support/admin, analytics | `{session_id, count_item_id, blocker_code, reservation_ref_hash?, expected_version, current_version?}` | No order/customer PII; reservation refs hashed. |
| `inventory.adjustment.applied.v1` | Apply worker | V2-024, V2-013, shrinkage rollup, analytics, support/admin | `{session_id, adjustment_id, movement_ledger_id, inventory_balance_id, store_listing_id, delta_milliunits, reason_codes, before_version, after_version}` | Internal consumers may receive ids; analytics receives hashed listing and bucketed delta. |
| `inventory.adjustment.failed_reconcile.v1` | Reconcile worker | Support/admin, V2-013, analytics | `{session_id, adjustment_id, reconcile_error_code, retryable, attempt, support_case_required}` | Raw downstream errors redacted to controlled codes. |
| `inventory.stock_correction.submitted.v1` | Correction API | V2-013 UI, analytics, source integration owner | `{correction_id, source_type, outlet_id, store_listing_id, requested_delta_bucket?, reason_codes, state}` | Source refs are hashed; no POS ticket raw payload. |
| `inventory.stock_correction.linked_to_count.v1` | Correction action API | V2-013 UI, source integration owner, analytics | `{correction_id, session_id, count_item_id, linked_by_actor_hash, state}` | Confirms count-backed path; no stock mutation implied. |
| `inventory.shrinkage.rollup_completed.v1` | Rollup worker | Store Ops dashboard, analytics, support health | `{outlet_id, date, partition_count, unknown_recategorization_rate, rollup_lag_seconds}` | Aggregate only; no item-level evidence. |
| `inventory.reconciliation.job_replayed.v1` | Admin replay API | SRE/support, analytics, audit | `{job_id, replay_attempt, replay_reason_code, support_case_id, result}` | Case-bound; raw DLQ payload remains sealed. |

Required event fixtures: for each event type, provide `events.v2_057.<event_type>.valid.json`, `events.v2_057.<event_type>.redaction.json`, `events.v2_057.<event_type>.replay.json`, and `events.v2_057.<event_type>.dlq.json`. Fixture tests must prove schema registration, idempotent replay, DLQ promotion, safe-field redaction, and consumer compatibility.

### Analytics Event Catalog

Analytics producer is V2-057 API/worker instrumentation. Data Platform owns ingestion reliability. Store Operations product owns metric definitions. Analytics consumers are internal product, operations, fraud review, and support dashboards; merchant/customer-facing analytics are aggregate only and out of scope for exact stock quantities.

| Analytics event | Trigger | Required dimensions | Forbidden fields | Retention/aggregation |
|---|---|---|---|---|
| `inventory_count_session_created` | Session create succeeds | tenant_hash, outlet_hash, actor_role, session_type, freeze_mode, scope_count_bucket, flag_state | raw actor id, raw product name | Event-level 13 months, aggregate 36 months unless V2-052 shortens. |
| `inventory_count_freeze_started` | Freeze starts | tenant_hash, outlet_hash, freeze_mode, scope_count_bucket, ttl_bucket | freeze token, raw balance ids | Same as above. |
| `inventory_count_capture_submitted` | Capture accepted/rejected | capture_method, validation_result, uom_type, variance_bucket, evidence_type | barcode, device serial, raw evidence URL | Same as above. |
| `inventory_variance_reviewed` | Variance review action | reason_class, high_impact, decision, separation_result, actor_role | free text note, actor identity | Same as above. |
| `inventory_adjustment_approval_required` | High-impact or separation rule requires approval | trigger_reason, value_bucket, repeated_variance_bucket | unit cost, raw value for broad analytics | Same as above. |
| `inventory_adjustment_apply_requested` | Apply requested | dry_run, gate_state, flag_state, requested_by_role | step-up token, support case details | Same as above. |
| `inventory_adjustment_apply_blocked` | Apply blocked | blocker_code, reservation_conflict, stock_version_conflict, gate_state | order/customer id, raw reservation id | Same as above. |
| `inventory_adjustment_applied` | Apply commits | reason_class, delta_bucket, high_impact, reconciliation_state | exact qty for broad analytics, raw listing name | Same as above. |
| `inventory_stock_correction_submitted` | Correction request created | source_type, reason_class, requested_delta_bucket, evidence_type | POS ticket payload, picker identity | Same as above. |
| `inventory_stock_correction_linked_to_count` | Correction linked to count item | source_type, link_method, state | raw correction note | Same as above. |
| `inventory_reconciliation_replay_requested` | Admin replay submitted | job_type, replay_reason_code, result, support_case_present | raw DLQ payload | Same as above. |
| `inventory_shrinkage_dashboard_viewed` | Dashboard query succeeds | date_range_bucket, reason_filter, confidence_filter, rollup_lag_bucket | raw evidence, exact customer/order facts | Aggregate only. |
| `inventory_shrinkage_export_requested` | Export route called | format, date_range_bucket, gate_state, result | raw URL, raw exported rows in event | Event only; export artifact follows V2-052. |

### Shrinkage Attribution Dashboard Contract

Dashboard owner: Store Operations product owns definitions; Data Platform owns rollup freshness; Support Operations owns case-bound drilldown workflows. Source is only `stock_adjustment_ledger` rows that reached `applied` or compensation rows that reached terminal applied states. Refresh cadence is event-driven plus nightly reconciliation; dashboard must display `rollup_lag_seconds` and `confidence`.

Dashboard metrics are `physical_shrinkage_value_bucket`, `system_correction_value_bucket`, `unknown_value_bucket`, `unknown_recategorization_rate`, `repeat_variance_count`, `manual_entry_ratio`, `reservation_block_count`, `failed_reconcile_count`, and `rollup_lag_seconds`. `unknown` remains visible as its own reason class until a later reviewed adjustment recategorizes it. Drilldown shows safe adjustment refs and reason classes; it never exposes raw evidence URLs, raw actor identity, customer/order PII, raw ERP payloads, or exact customer-facing stock quantities. If rollup lag exceeds alert thresholds or ledger reconciliation fails, dashboard shows stale/partial state and blocks export.

## Permissions Matrix

| Action | Allowed actor/capability | Denied | High-risk control |
|---|---|---|---|
| List/read sessions | `inventory.count.read` for scoped operator/manager/owner | Customer, rider, unassigned picker, cross-tenant actor | Object predicate and safe audit. |
| Create spot session | Manager/owner with `inventory.count_session.create` | Read-only staff, support without case | Reason required. |
| Start freeze | Manager with `inventory.count_session.freeze` | Counter-only staff, POS cashier | Precheck and expected version. |
| Capture count | Operator/manager with `inventory.count.capture` | Unassigned picker, customer, rider | Idempotency and item version. |
| Manual count | `inventory.count.manual_entry` | Staff without manual capability | Reason; supervisor for high risk. |
| Review variance | Manager with `inventory.variance.review` | Counter as sole reviewer | Reason/evidence required. |
| Approve high-impact | Owner/admin/platform finance with `inventory.adjustment.approve_high_value` | Same actor as counter/reviewer/applier | Fresh step-up `inventory_adjustment_high_value` and two-person. |
| Apply adjustment | System worker or manager with `inventory.adjustment.apply` when flag/gates pass | Browser direct SQL, ERP/POS user, cashier | Idempotency, ledger, reservation conflict check. |
| Create correction | Operator/POS supervisor/picker lead with `inventory.stock_correction.create` | Customer, rider, cross-outlet staff | Expected stock version and reason. |
| Review correction | Manager with `inventory.stock_correction.review` | Source actor alone where policy forbids | Approver separation. |
| Read shrinkage | Manager/owner with `inventory.shrinkage.read` | Customers, pickers, riders | Aggregate only for normal reads. |
| Export shrinkage | Owner/manager with `inventory.shrinkage.export` | Operator without export, bearer URL holder | V2-052 gate, reason, step-up. |
| Admin replay | Platform operator with `inventory.reconciliation.admin` | Tenant users, platform actor without case/capability | Reason, step-up, audit. |

Deterministic separation rules:

- For any non-zero adjustment, `source_actor_id`, every `captured_by_actor_id`, `reviewed_by_actor_id`, `approved_by_actor_id`, `apply_requested_by_actor_id`, and service `applied_by_principal_id` are stored or derivable from immutable rows.
- Low-impact count-backed flow requires at least two distinct human actors: one counter/source actor and one manager reviewer/approver. The reviewer may be the approver only when they are not a counter, capture submitter, correction source actor, or apply requester for any affected item.
- Low-impact correction-backed evidence still becomes count-backed before approval. The correction source actor cannot review, approve, or request apply for the linked count item.
- If the same human actor created the session and captured the count, a different manager/owner must review and approve.
- If the manager reviewer also requests apply, they must not be a counter/source actor. The actual stock write is still performed only by the service principal.
- High-impact flow requires an owner/admin/platform finance approver distinct from counter/source, reviewer, and apply requester, plus fresh `inventory_adjustment_high_value` step-up.
- Support can release freezes or replay jobs only with a case id and cannot satisfy two-person approval for tenant stock changes unless explicitly granted the same scoped owner/admin capability and separated from capture/source/review.
- Denials for separation failures emit audit and analytics with `approval.separation_required`; they do not create adjustment ledger rows.

## Security/Privacy

- Authentication is required for all routes.
- Authorization checks capability, tenant membership, outlet scope, object predicate, state, support case, and high-risk controls.
- RLS is required on every V2-057 table.
- Interactive admin paths cannot use broad RLS bypass for tenant stock details.
- General logs, traces, metrics, and audit safe fields must not contain raw barcode values, raw device serials, raw ERP payloads, raw evidence URLs, full customer PII, payment tokens, secrets, or raw free text notes.
- Private unit cost is restricted to approval and finance contexts; broad operator views receive redacted values or value confidence buckets.
- Evidence access is object-bound or case-bound and follows V2-029/V2-052. Bearer-only evidence links are forbidden.
- Audit writes are part of source transactions for business mutations and fail closed.
- ERP/POS payloads are stored only as digests, safe summaries, or sealed evidence where V2-052 allows it.
- Customer-facing catalog, search, checkout, and availability APIs must not expose V2-057 exact expected, counted, variance, adjusted, shrinkage, or ledger quantities.
- Export jobs require V2-052 retention/export/sealed evidence approval, step-up, scoped date range, audit, and signed object-bound access. Export is disabled until the blocked approval decision is resolved.
- Privacy review must classify capture evidence, ERP/POS payload digests, support case ids, actor hashes, and private unit cost before pilot enablement.

## Fraud And Abuse Controls

- Repeated variance scan marks high-impact review when a listing has 3 or more non-zero variances in 90 days, when `theft` is selected, or when value thresholds are crossed.
- Manual-entry ratio above 80 percent for an enabled full/cyclic future flow or above a pilot threshold for spot counts creates a fraud review signal; Phase 1 only alerts and does not auto-block unless high-impact rules trigger.
- Evidence refs are digest-bound to the capture row. Reusing the same evidence digest across unrelated listings or outlets raises a support/fraud signal.
- Barcode, scale, and POS evidence are advisory. Server listing/UOM/version validation is mandatory before the count can become accepted quantity.
- Actor rate limits apply to correction create, capture submit, approval denial retry, export request, and admin replay. Rate-limit events are privacy-safe and tenant-scoped.
- Cross-tenant, wrong-outlet, missing-capability, self-approval, and direct-correction-apply attempts are audited as security-relevant denials.
- System worker and support admin actions require service principal capability, tenant/outlet scoping, idempotency, and structured reason codes. Direct SQL or console mutation outside registered jobs is forbidden.

## Failure Modes

| Failure | Required behavior | Recovery |
|---|---|---|
| Duplicate capture/apply | Same idempotency key and hash replays; hash mismatch conflicts. | Refresh and resubmit with new key if intended. |
| Wrong barcode/item | Capture rejected or `count_conflict`; no adjustment. | Rescan, recount, or manual with reason. |
| Scale unstable/uncalibrated | Evidence rejected; no accepted count quantity. | Retry scale or manual path with approval. |
| Active reservation conflict | Negative apply blocked with `inventory.reservation_conflict`. | Wait for order terminal state or V2-003 recovery. |
| Freeze expiry | Session enters `freeze_expired`; watchdog releases balances. | Manager cancels or restarts with reason. |
| Apply crash after balance update | Transactional outbox and ledger replay detect applied state. | Worker replay. |
| Reconciliation mismatch | Adjustment remains visible as `failed_reconcile`; no ERP writeback. | Re-run report, forward-fix, or approved waiver. |
| Same actor self-approves | Deny and audit. | Separate approver required. |
| Flag disabled mid-session | New captures/apply pause if configured; recovery remains visible. | Complete recovery or cancel. |
| Audit write fails | Business mutation rolls back. | Retry with same idempotency key. |
| Tenant spoof | Deny without existence leak; audit safe denial. | Security alert on repeated attempts. |

## Support And Admin Workflows

Support/admin workflows are case-bound operational workflows, not alternate stock mutation paths.

| Workflow | Entry point | Authority required | Allowed actions | Forbidden actions |
|---|---|---|---|---|
| Stuck freeze | `GET /v1/admin/inventory/reconciliation/health`, `POST /release-freeze` | `inventory.reconciliation.admin`, support case id, reason code | Inspect safe freeze state, release balances still owned by session freeze token, audit recovery | Apply adjustment, edit count, bypass RLS, view raw evidence without object/case grant |
| Failed reconcile | Health dashboard, job replay | Admin capability, support case id, step-up for tenant detail | Replay retryable job, mark non-retryable with controlled reason, request forward-fix workflow | Delete ledger, edit movement ledger, write ERP/POS |
| Reservation conflict | Count session detail, adjustment blockers | Manager/owner or support case | Show blocker category, wait for terminal order state, request V2-003 recovery if available | Override reservation from V2-057 |
| High-impact approval issue | Approval queue | Owner/admin roster, step-up | Reassign approval, deny, expire, or request recount | Let source/counter/reviewer self-approve |
| Export/privacy request | Shrinkage export | V2-052 approval, export capability, step-up | Create gated aggregate export with audit and retention metadata | Export raw evidence, raw notes, customer PII, exact customer-facing stock |

Support UI must show gate state, flag state, latest audit refs, DLQ/replay status, stuck freeze age, failed reconcile age, and runbook link. The named support/recovery authority and on-call path are blocked decisions below; until resolved, support/admin production actions remain disabled except non-production test fixtures.

## Rollback And Compensation

- Feature rollback disables `inventory.spot_counts.enabled`, `inventory.stock_corrections.enabled`, `inventory.adjustment_apply.enabled`, `inventory.shrinkage_rollups.enabled`, and UI flags for new work while keeping read/recovery routes available.
- Data rollback never deletes or edits applied inventory ledger rows. Corrections use reversal rows or forward-fix rows with new approvals, audit, events, and movement ledger entries.
- If apply partially fails before commit, the transaction rolls back and same-key replay returns or completes the original result. If commit succeeds but outbox publish fails after commit, replay publishes the existing outbox row without changing stock.
- If a wrong adjustment is detected, owner/admin approval creates a reversal proposal that inverts the original delta exactly; reservation checks still apply to the reversal if it would reduce available stock.
- Rollback drill must prove flag disablement, freeze release, idempotent replay, reversal creation, dashboard stale-state display, and support notification without ERP/POS writeback.

## Edge Cases

- Listing archived after session freeze.
- Inventory UOM changes between schedule and freeze.
- Same barcode maps to multiple tenant labels.
- Scanner and manual count disagree.
- Positive variance appears while import evidence is stale.
- Counted quantity is lower than active reserved quantity.
- Unit cost is missing or older than listing snapshot.
- Store remains open across midnight during a future full count.
- Bulk import draft has wrong outlet, stale listing id, or invalid quantity scale.
- Shrinkage export range crosses retention boundary.
- ERP/POS reconciliation report arrives after a forward-fix adjustment.

## UI/UX Contract If Applicable

V2-013 owns the Store Operations Console shell. V2-057 requires the following domain views and states:

- Stock correction list/detail under `/operator/stock-corrections`.
- Count session list/detail under `/operator/inventory/count-sessions` or V2-013-accepted tabs.
- Shrinkage summary/drilldown under `/operator/inventory/shrinkage/*`, hidden until flags/gates pass.

Required UI states: first load, empty, filtered empty, permission denied, flag disabled, stale realtime, freeze active, freeze expired, count conflict, approval pending, two-person required, step-up required, adjustment applying, reservation conflict, failed reconcile, export disabled, export building, export failed, and cancelled.

UI must show UOM/precision validation before submit, warn when weighted items lack scale evidence, disable stale-version actions, display expected inventory movement and audit event before apply, and avoid clipping long product names or Malayalam text.

## Observability

Metrics:

- `inventory_count_sessions_total`
- `inventory_count_freeze_active`
- `inventory_count_freeze_duration_seconds`
- `inventory_count_items_total`
- `inventory_count_manual_entry_ratio`
- `inventory_variance_value_paise_abs_total`
- `inventory_variance_qty_milliunits_abs_total`
- `inventory_adjustments_applied_total`
- `inventory_adjustment_apply_failures_total`
- `inventory_adjustment_failed_reconcile_total`
- `inventory_adjustment_reversal_total`
- `inventory_adjustment_forward_fix_total`
- `inventory_adjustment_separation_denied_total`
- `inventory_shrinkage_rollup_lag_seconds`
- `inventory_count_dlq_total`
- `inventory_rls_denied_total`
- `inventory_customer_stock_quantity_leak_denied_total`
- `inventory_stock_correction_direct_apply_denied_total`
- `inventory_unknown_recategorization_rate`
- `inventory_support_recovery_actions_total`

Structured logs include request id, tenant/outlet hashes, actor hash, session id, count item id, adjustment id, inventory balance id, idempotency key hash, state transition, result, and error code. Raw PII, raw ERP payloads, and raw evidence URLs are forbidden.

Metric ownership: SRE owns alert routing and service SLOs; Store Operations owns business thresholds; Data Platform owns analytics pipeline freshness; Support Operations owns recovery queue dashboards. Every alert must include runbook link, flag state, gate state, and safe tenant/outlet hashes only.

Alerts:

- P0: hard freeze older than TTL plus 10 minutes.
- P0: high-impact adjustment apply failure for 5 minutes.
- P1: failed reconcile older than one business day.
- P1: cross-tenant denial spike.
- P1: manual count ratio above 80 percent for a full session when full sessions are enabled.
- P1: direct correction apply attempts above 0 in production.
- P1: separation denials above fraud-review threshold for one outlet/day.
- P2: shrinkage rollup lag above 6 hours.
- P2: unknown recategorization rate unavailable or stale for more than one day.

## Testing Plan

Unit tests:

- Quantity string and milliunit math reject floats.
- UOM conversion, weighted tolerance, manual-weight policy.
- Variance thresholds and high-impact classification.
- Reason vocabulary and shrinkage bucket behavior.
- State-machine allowed/forbidden transitions, including no `auto_adjustable`, no direct correction `applying`, and append-only adjustment compensation.
- Redaction and safe audit payload builders.
- Low-impact separation evaluator for counter, source actor, reviewer, approver, apply requester, support actor, and service principal.

Integration tests:

- RLS isolation for all V2-057 tables.
- Create/start/freeze writes snapshots and `reconciling` state.
- Capture validates barcode, scale, POS, picker, and import evidence.
- Apply writes adjustment ledger, movement ledger, audit, balance update, and outbox in one transaction.
- Reservation conflict blocks unsafe negative adjustment.
- Feature flag disablement blocks new sessions but permits recovery.
- Stock correction request action creates or links a count item and rejects direct apply with no ledger row.
- Customer-facing catalog/search/checkout availability responses do not contain V2-057 expected, counted, variance, adjustment, or shrinkage quantities.

Contract/E2E tests:

- Every endpoint fixture named in the API contract validates request, response, problem body, idempotent replay, and generated client compatibility.
- Every event fixture named in the event contract validates schema registration, redaction, replay, DLQ, and consumer compatibility.
- Spot count negative variance, manager approval, apply, rollup.
- Weighted item scale evidence, conflict, recount, approval.
- POS correction request to linked spot count before retry; direct correction apply negative test.
- High-impact two-person denial for self-approval.
- Failed reconciliation visible until replay/waiver.
- Cross-tenant, wrong-outlet, missing-capability, and support-without-case denials.

Deterministic concurrency tests:

- Two managers attempt to create active sessions for the same `inventory_balance_id`; one succeeds, the other receives `inventory.session_conflict`.
- Capture and cancel race on the same session; lock ordering leaves either captured active session or cancelled session with released freeze, never both.
- Freeze expiry watchdog races with manager submit; only one terminal transition wins and balance reconciling state matches the session owner token.
- Apply worker races with manual cancel; approved adjustment either commits once or cancel succeeds before apply, with no duplicate ledger row.
- Two apply requests replay the same idempotency key; second returns original body with `Idempotency-Replayed: true`.
- Two different apply keys target the same approval; uniqueness constraint allows one ledger row and returns conflict for the other.
- Negative adjustment races with reservation creation; if active reserved quantity would be violated, apply returns `inventory.reservation_conflict`.
- Rollup recompute races with reversal; dashboard shows either previous aggregate with stale marker or recomputed aggregate, never mixed raw rows.

Deterministic permission and fraud tests:

- Counter cannot approve their own low-impact count.
- Correction source actor cannot review, approve, or request apply for the linked count item.
- Manager who captured the count cannot approve without a different manager/owner.
- Reviewer can approve low-impact only when not counter/source/apply requester.
- High-impact approval fails without fresh step-up and fails when approver equals reviewer/source/counter/apply requester.
- Support without case id cannot read tenant detail, release freeze, replay job, export, or approve adjustment.
- Direct SQL/admin bypass path is absent from application code and migration grants.
- Reused evidence digest across unrelated outlet/listing raises fraud signal without exposing raw evidence.

## Rollout Plan

1. Ship schema, RLS, indexes, retention bindings, event fixtures, flags default false, and read-only health.
2. Enable internal dry-run sessions that count and review but cannot apply stock.
3. Enable stock correction requests for one internal outlet with apply off.
4. Enable spot count captures and variance review for one outlet.
5. Enable adjustment apply for the named pilot outlet only after support authority, V2-024, V2-003, V2-026, V2-048, V2-051, V2-052, smoke, rollback, and remaining gate evidence pass with dated records.
6. Enable read-only shrinkage rollups after applied adjustment evidence is clean.
7. Keep ERP/POS writeback disabled. Use read-only ERP/POS import/reconciliation evidence only.
8. Enable scheduled cyclic/full counts only after two clean spot-count cycles and operations staffing approval.

Rollback:

- Disable `inventory.spot_counts.enabled`, `inventory.stock_corrections.enabled`, and `inventory.adjustment_apply.enabled` for new work.
- Keep freeze release, audit reads, reconciliation health, and recovery visible.
- Preserve ledger and audit rows. Destructive rollback of applied inventory ledger rows is forbidden.
- Use reversal or forward-fix rows for correction.

## Production Enablement Gates

Production enablement remains blocked until every row below has a dated evidence link or attached artifact in the implementation handoff. A role name is not enough where the gate asks for a named accountable authority or roster.

Implementation handoff evidence for each row must include owner role, named owner, decision required, acceptable evidence, artifact path or link, approval scope, review or expiry date, verification command, environment or production scope, code or schema version where applicable, flag state, test or metric evidence, rollback decision, and explicit pass/fail. Until all applicable artifacts are attached and verified, `inventory.adjustment_apply.enabled`, support/admin production recovery, shrinkage export, and ERP/POS import-seeding for production correction candidates remain disabled.

A shared V2-052/OQ-004 privacy-retention docket may satisfy the V2-057 privacy/export row only with a V2-057 annex for count evidence, ERP/POS digests, support case data, adjustment audit data, safe fields, sealed evidence, deletion behavior, shrinkage export treatment, approver identity, and review cadence. That shared docket does not close pilot scope, support/recovery authority, ERP/POS no-writeback proof, staging smoke, rollback drill, or `remaining_gates.md` closure evidence.

| Gate | Required dated evidence | Owner required | Engineering gate |
|---|---|---|---|
| Pilot tenant/outlet | Tenant id, outlet id, outlet count procedure, launch signoff date, and rollback contact | Store Operations launch DRI | Apply flag cannot be enabled without exact pilot scope. |
| Support/recovery authority | Named support group, on-call rota, escalation policy, recovery approval roster, runbook link | Support Operations owner and SRE owner | Support/admin recovery routes stay disabled in production. |
| High-impact approval roster | Named owner/admin/platform finance approvers, step-up action registration, separation policy signoff | Store owner/admin owner and Identity owner | High-impact approvals fail closed. |
| V2-024 inventory model | Pilot tenant inventory balance/movement ledger migration, precision, RLS, and fixture evidence | Inventory platform owner | Apply worker dry-run only. |
| V2-003 reservation integration | Reservation conflict API fixture, negative adjustment blocker fixture, recovery-state fixture | Order/reservation owner | Negative apply is blocked by default. |
| V2-013 operator console | Route-state fixtures, generated client compile, disabled/enabled UI states | Store Ops console owner | UI write actions remain hidden/disabled. |
| V2-026 capability/step-up | Capability registration, service principal, step-up token test, session revocation test | Identity/security owner | Protected actions fail with `auth.step_up_required` or `permission.denied`. |
| V2-048 flags | Default-off flag evidence, kill switch drill, stale flag audit | Release/SRE owner | New work disabled by default. |
| V2-051 events | Schema registry entries, valid/redaction/replay/DLQ fixtures, consumer compatibility | Event platform owner | Outbox publishing disabled outside tests. |
| V2-052 privacy/export | Retention binding, safe-field approval, sealed evidence decision, export approval, deletion behavior | Privacy/legal owner and audit owner | Export route returns `export.gate_missing`. |
| ERP/POS import evidence | Approved import/reconciliation evidence path, digest policy, no-writeback test | ERP/POS integration owner | ERP/POS evidence cannot seed production adjustment. |
| Staging smoke | Dated run for one spot count, one correction-to-count, one weighted item, one reservation conflict, one high-impact denial, one idempotent replay, one failed reconcile | QA owner | Production flags remain false. |
| Rollback drill | Dated run proving flag rollback, freeze release, reversal/forward-fix, dashboard stale state, support notification | SRE owner and Support owner | Apply flag remains false. |
| `remaining_gates.md` closure | Copied gate names, owner, status, evidence link, and explicit closure signoff | Launch DRI | No production enablement until all copied gates are closed or explicitly out of scope. |

## BLOCKED DECISIONS

| Owner | Required decision | Engineering gate |
|---|---|---|
| Store Operations launch DRI | Name the pilot tenant id, pilot outlet id, outlet count procedure, and launch signoff date. | `inventory.adjustment_apply.enabled` must remain false in production. |
| Support Operations owner plus SRE owner | Name the staffed support/recovery authority, on-call path, recovery approval roster, and runbook location for stuck freezes, failed reconcile, reservation conflicts, and high-impact approval issues. | Support/admin production recovery actions remain disabled except non-production fixtures. |
| Privacy/legal owner plus audit owner | Approve retention bindings, safe fields, sealed evidence treatment, and shrinkage export behavior for capture evidence, ERP/POS digests, support cases, and adjustment audit data. | `POST /v1/operator/inventory/shrinkage/export` returns `export.gate_missing`; raw evidence drilldown remains disabled. |
| ERP/POS integration owner | Decide which approved ERP/POS import/reconciliation evidence, if any, may seed correction candidates for the pilot and provide no-writeback proof. | ERP/POS evidence cannot create production correction candidates. |
| QA owner plus SRE owner | Attach dated staging smoke output and rollback drill result covering the required smoke matrix. | Production flag enablement is blocked. |
| Launch DRI | Copy or attach the relevant `remaining_gates.md` closure criteria with owner, status, evidence link, and explicit closure signoff. | The spec must not be marked production-ready. |

## Acceptance Criteria

- Count sessions support spot implementation with hard/soft freeze semantics and recovery.
- Stock correction requests cannot directly mutate stock and must create/link a count item before any adjustment can be approved.
- Capture methods are evidence only and server validated.
- Weighted/loose quantities use V2-024 precision and reject floats.
- Non-zero adjustments require reason codes.
- `review_eligible` replaces `auto_adjustable`; no API response, state row, event, analytics payload, UI fixture, or test fixture may contain `auto_adjustable` in Phase 1.
- Low-impact adjustments enforce deterministic separation across counter, source actor, reviewer, approver, apply requester, support actor, and service principal.
- High-impact adjustments require step-up, owner/admin approval, and two-person separation.
- Stock adjustment apply appends `stock_adjustment_ledger` and V2-024 `inventory_movement_ledger` in one transaction.
- Active reservation conflicts block unsafe negative adjustments.
- ERP/POS writeback is absent and tests prove it.
- Shrinkage buckets separate physical loss from system/measurement correction.
- Permission tests cover self-approval, cross-tenant, wrong-outlet, missing capability, and support-without-case denials.
- API fixtures cover every endpoint request, response, problem body, generated client compatibility, and idempotency replay.
- Event fixtures cover every named event schema, redaction, replay, DLQ, and consumer compatibility.
- Analytics events use only approved dimensions and forbidden-field tests prove no raw evidence, PII, private unit cost, raw ERP payload, raw barcode, or exact customer-facing stock quantity leaks.
- Shrinkage dashboard shows owner, source, cadence, confidence, unknown recategorization rate, stale/partial state, and export-blocking behavior.
- Dashboards, alerts, runbooks, support authority, dated smoke output, remaining gate closure, and rollback drills exist before production enablement.

## Definition Of Done

- V2-057 implementation uses canonical V2-024 names and no stale catalog write names.
- All V2-057 tables have migrations, RLS policies, indexes, retention bindings, and seed reason codes.
- All routes have OpenAPI schemas, generated-client compatibility, idempotency behavior, and problem-code tests.
- All introduced capabilities, step-up actions, feature flags, events, and metrics are registered by owning specs.
- Unit, integration, concurrency, contract, E2E, permission, observability, migration, and UI tests pass.
- Staging proves one spot count, one manual correction, one weighted item count, one high-impact self-approval denial, one reservation conflict, one idempotent replay, one failed reconciliation, one denied permission, and one rollback drill.
- Production remains disabled until every production gate and every `BLOCKED DECISION` in this spec has dated evidence and explicit closure.
