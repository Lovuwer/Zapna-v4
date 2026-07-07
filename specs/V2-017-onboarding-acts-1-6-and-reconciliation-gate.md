spec_id: V2-017
title: Merchant onboarding Acts 1-6 and reconciliation gate
contract_status: blocked_pending_dependency_owner_decisions
production_enablement_status: blocked
source_v2_spec: specs_v2/V2-017-onboarding-acts-1-6-and-reconciliation-gate.md
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-017.repair.json
generated_at: 2026-06-15
readiness_model: blocked contract until blocked decisions and production gates are closed

# V2-017 Merchant Onboarding Acts 1-6 and Reconciliation Gate

## Readiness Notice

This file is the self-contained V2-017 contract. It replaces the earlier overlay wording; implementers must not rely on a hidden base contract or support file as product specification. References to other V2 specs are dependency ports and production gates only.

V2-017 is not production-ready and must not be treated as approved for engineering start while the `BLOCKED DECISIONS` and open production dependency gates remain unresolved. Non-production prototyping is allowed only when explicitly authorized by the owning engineering lead and only against fakes or staging adapters that cannot make a tenant orderable.

## Purpose

V2-017 defines the merchant onboarding path for a single-tenant, single-outlet pilot from Act 1 through Act 6. It covers assisted import, read-only reconciliation, launch evidence, activation, rollback-to-not-live, audit, observability, support visibility, and V2-023 go/no-go handoff.

The product goal is to let a tenant owner or manager complete onboarding and prove launch readiness without letting ERP/POS data, search projections, or dependency fakes become the online commerce source of truth.

## Non-Goals

- COD launch.
- Multi-outlet production launch readiness.
- Default displacement of an existing POS or ERP.
- Direct public ERP, Tally, cloud-to-store socket, port forward, reverse tunnel, or live on-prem agent access.
- Live ERP checkout authority or ERP sales voucher writeback.
- AI-autonomous catalog mutation, pricing mutation, inventory mutation, launch activation, or rollback.

## Conservative Defaults

| Area | Default |
|---|---|
| Pilot topology | One tenant, one outlet. |
| Payment | Razorpay is the canonical V2-012 prepaid provider path for sandbox/test-mode planning; COD disabled; live money movement and production payment readiness remain blocked until the V2-012 Razorpay production evidence manifest and smoke evidence pass. |
| POS posture | Existing POS/ERP may continue in-store. Zapna does not require displacement for the pilot. |
| BYO-ERP Phase 1 | Assisted import, mapping, review, canonical backend apply, and read-only reconciliation only. |
| Online commerce authority | Zapna backend after approved import and canonical apply. |
| Search | Freshness evidence only; never checkout or inventory authority. |
| Hardware | Store-edge evidence is required when hardware is declared or POS/store billing is in launch scope. |
| Production activation | Blocked until Act 6, dependency evidence, support roster, runbooks, observability, rollback drill, audit retention, and V2-023 approval pass. |

## Roles And Permissions

Permissions are capability-based, tenant/outlet/object scoped, route-bound, and audit-emitting. Display role names are not authorization inputs.

| Actor | Allowed actions | Forbidden actions | Step-up |
|---|---|---|---|
| Tenant owner | Start and complete Acts 1-5, declare source kind, approve assisted import batch, approve accepted differences, request activation, request rollback. | Bypass Act 6, bypass V2-023, edit dependency evidence, approve own break-glass access. | Required for import approval, accepted differences, activation request, rollback request. |
| Tenant manager | Start import, upload source, resolve low-risk rows, run reconciliation, complete non-protected Act fields. | Activation, rollback, high-risk row approval, accepted-difference approval, support overrides. | Required for low-risk row bulk decisions over 100 rows. |
| Onboarding specialist | Resolve high-risk rows, review GST/HSN/MRP/UOM/duplicate issues, execute canonical apply after owner approval, run Act 6 gate, create remediation tasks. | Owner approval, activation commit, V2-023 go/no-go, support break-glass. | Required for high-risk row approval and canonical apply. |
| Support operator | Read safe onboarding status, add support notes, open escalation, execute documented rollback runbook after owner or incident commander authorization. | Mutate catalog/import rows, approve differences, activate tenant, hide gate failures. | Required for rollback execution and break-glass read. |
| Platform admin | Manage flags, kill switches, adapter rollout, break-glass debug with ticket, dependency adapter configuration. | Bypass Act 6/V2-023, directly set `launch_state=live`, view raw uploads outside owner systems. | Required for break-glass and production flag changes. |
| System worker | Run staging, mapping, canonical apply, reconciliation, gate evaluation, outbox retries. | Initiate business approvals, override user decisions, cross-tenant reads. | Uses service principal; no human step-up. |
| V2-023 approver | Record final go/no-go approval or rejection for production launch. | Modify V2-017 onboarding facts. | Required per V2-023 authority. |

Step-up tokens must be single-use, target-bound, actor-bound, route-bound, tenant-bound, and expire within 10 minutes. Protected actions fail closed when identity, registry, provider, audit, or database proof is unavailable.

Separation of duties:

- The same human actor cannot both approve an accepted difference and execute the canonical apply for that difference.
- Support cannot activate a tenant.
- Platform admins can disable orderability through a kill switch but cannot set `launch_state=live`.
- Workers can only process records already authorized by a human actor or dependency owner.

## Source Of Truth

| Domain | Source of truth | Read path | Write path | Production gate |
|---|---|---|---|---|
| Launch state and Act state | `tenant_launch_profile` in V2-017 | Onboarding APIs, operator surface, V2-023 evidence handoff | V2-017 state transition APIs only | This spec plus V2-023 approval. |
| Identity and step-up | V2-026 | Auth/session middleware | V2-026 only | Step-up proof accepted and audited. |
| Tenant provisioning | V2-021 | `ProvisioningReadinessPort` | V2-021 only | Production port accepted. |
| Catalog/listing/inventory facts | V2-024/V2-025 | `CatalogReadinessPort`, `InventoryBaselinePort` | Canonical apply port after approval | Production port accepted. |
| Search freshness | V2-018 | `CatalogReadinessPort` freshness fields | V2-018 only | Search freshness evidence present; search never gates checkout authority except as freshness evidence. |
| Upload files | V2-029 | Upload reference and scan status | V2-029 only | Scan-clean finalized upload. |
| Payments | V2-012 | `PaymentReadinessPort` | V2-012 only | `payments_status=active`. |
| POS/hardware | V2-008/V2-009 | `PosReadinessPort`, `Act0HandoffPort` | Owner specs only | Required evidence present or explicit non-launch deferral. |
| Launch approval | V2-023 | `LaunchEvidencePort` | V2-023 go/no-go API | Approved before activation commit. |
| Audit/outbox/retention | V2-051/V2-052 | Safe evidence references | Audit/outbox ports only | Retention and legal review accepted. |

ERP/POS/export rows are evidence before approval. After approval and canonical apply, Zapna backend is the online commerce source of truth for browse/orderability gate, listing identity, price/MRP inputs, stock reservation inputs, inventory baseline state, payment/order state, go-live, and rollback decisions.

## Dependency Ports

V2-017 must define fake, staging, and production implementations for every port. Production implementations remain disabled until their owner specs pass production gates. Fakes must implement the same success, failure, timeout, stale-data, and authorization semantics as the production contract tests.

| Port | Owner specs | V2-017 contract |
|---|---|---|
| `Act0HandoffPort` | V2-006, V2-009 | Reads Act 0 `ready_for_act1`, hardware deferral, expiry, and preflight evidence. Missing or expired required hardware evidence blocks Act 6. |
| `ProvisioningReadinessPort` | V2-021 | Reads tenant `trial_ready`, provisioning evidence bundle, and blocking mismatch status. |
| `CatalogReadinessPort` | V2-024, V2-025, V2-018 | Reads canonical `store_listing`, launch scope, import/moderation state, duplicate status, and search freshness. Search is never authority. |
| `AssistedImportPort` | V2-024, V2-025, V2-029, V2-035 required for MVP mapping proposal and deterministic validation | Coordinates upload/sample ingest, AI mapping proposal, deterministic validation, mapping review, canonical apply handoff, and read-only reconciliation. Provider calls remain gated; fakes/manual fallback may be used for local, CI, safety recovery, and provider outages but do not replace the V2-035 contract. |
| `InventoryBaselinePort` | V2-024, V2-057 | Reads and writes initial count session, stock-managed launch listings, variance state, and accepted adjustment references. |
| `PaymentReadinessPort` | V2-012 | Reads provider account reference, `payments_status`, webhook/reconciliation freshness, and smoke evidence. Only `active` passes. |
| `PosReadinessPort` | V2-008, V2-009 | Reads POS test sale, ERP/POS drill evidence, store-edge hardware status, and test-exclusion marker. |
| `OperatorSurfacePort` | V2-013 | Exposes readiness summary, remediation queue, training status, and rollback status panels. |
| `AuditEventPort` | V2-051, V2-052 | Writes safe-field audit/outbox events and sealed evidence references. State changes fail closed if unavailable. |
| `LaunchEvidencePort` | V2-023 | Publishes gate evidence for pilot launch readiness. V2-017 activation evidence does not replace V2-023 approval. |

Dependency-port drift controls:

- Every fake, staging adapter, and production adapter must pass the same contract test fixture set before any staging or production gate.
- A production adapter cannot be enabled if it returns fields not represented by the fake contract or omits fields required by V2-017.
- Dependency unavailable, timeout, stale data, unauthorized, and malformed response outcomes are stable gate failures, not warnings.

### Release-Cut Build-Start Patch - 2026-06-16

For the first stable release slice, V2-017 build-start is limited to Phase 1 BYO-ERP onboarding as assisted import plus read-only reconciliation. The allowed path is upload/sample evidence, staging, deterministic validation, mapping/review, owner approval, canonical apply through V2-025/V2-024 contracts, and reconciliation reporting against safe evidence refs. It must not create a public ERP endpoint, ERP writeback, live ERP checkout authority, ERP stock authority for orderability, or any adapter that treats ERP/POS as the online commerce source of truth.

QR launch readiness may be collected only as explicit V2-023 handoff evidence. A QR launch gate cannot set `launch_state=live`, enable orderability, skip Act 6, or bypass payments, catalog/canonical apply, search freshness, support, rollback, audit/retention, and commerce-owner gates. If the V2-023 handoff omits the QR launch gate state or the commerce gates are not passed, activation remains blocked.

## OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | Merchant onboarding Acts 1-6, assisted import, AI Mapping handoff, read-only reconciliation, activation evidence, rollback gates, and support-safe review surfaces. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports and addendum: TanStack Table, TanStack Virtual, Glide Data Grid, DuckDB, OpenRefine, Label Studio, react-jsonschema-form, Superset, Evidence, and V2-012 Razorpay official path. |
| Candidates | Use/adapt grid/table libraries for review UI only. Use DuckDB behind a worker/CLI wrapper for safe profiling if needed. Treat OpenRefine and Label Studio as reference/test-only. Use Superset/Evidence separately for internal read-only dashboards only if approved. |
| Fork/adapt/build decision | Build V2-017 onboarding/gate state machines internally. Use OSS only behind wrappers, worker boundaries, or read-only UI adapters. V2-035 is required for the MVP BYO mapping path while provider traffic remains gated. |
| Reason for rejecting candidates | Data-cleaning/admin tools cannot become source of truth, cannot receive raw merchant exports outside approved storage, and cannot mutate canonical catalog, launch state, or rollback state. |
| License/legal/security approval | Integrations, catalog/import, AI platform, security, privacy, and legal approval required before runtime dependency use; Razorpay alignment remains owned by V2-012. |
| Provenance/dependency/SBOM scan requirements | Lockfile/SBOM/vulnerability/license scans, wrapper provenance, fixture digests, no-raw-export evidence, and dependency-port contract evidence. |
| Abstraction boundary/wrapper requirement | V2-017 uses dependency ports and generated backend contracts. ERP/POS/export rows are evidence only. No direct ERP endpoint, ERP writeback, live ERP checkout authority, live ERP stock authority, raw upload exposure, or frontend-invented API is allowed. |
| Rollback/replace plan | Disable assisted-import/reconciliation/activation flags, keep tenant non-orderable, preserve evidence, rerun fakes, and roll back through V2-017 rollback APIs and V2-023 handoff rules. |
| Test fixture/adaptation plan | Fake/staging/production port contract tests, AI mapping eval fixtures through V2-035, DuckDB/resource-limit fixtures if used, raw-data leak tests, activation/rollback atomicity, and Razorpay payment-readiness blocked-state tests. |
| Owner approval evidence | V2-017 owner, V2-035 AI owner, V2-024/V2-025 catalog/import owners, V2-012 Razorpay owner, V2-023 launch owner, V2-052 privacy/retention owner, SRE/support approval. |

## Assisted Import Phase 1

Allowed source kinds:

- `manual_entry`
- `sku_sheet_upload`
- `pos_export_upload`
- `erp_sample_export_upload`
- `starter_pack`

Forbidden source kinds:

- Direct public ERP/Tally HTTP endpoint.
- Cloud-to-store socket, port forward, or reverse tunnel.
- Live on-prem agent unless the owning spec is reclassified and accepted.
- Any source that requires Zapna to trust ERP stock for live checkout.

### Assisted Import Flow

1. Owner or manager declares launch source in Act 2.
2. Source file or sample is uploaded through V2-029 and must be finalized, scan-clean, tenant-owned, and type-checked.
3. Import worker stages rows with hashes and safe normalized fields only.
4. Mapping/review worker proposes matches to canonical entities and tenant `store_listing` records.
5. Owner or manager resolves low-risk tenant rows. Onboarding specialist resolves high-risk catalog, GST/HSN, duplicate, price/MRP/UOM, or bulk issues.
6. Owner approves the batch. Onboarding specialist executes canonical apply through V2-025/V2-024-owned write contracts or non-production fakes.
7. Launch catalog scope is ready only when unresolved rows are zero, duplicate blockers are cleared, required fields are present, and required approvals exist.
8. Read-only reconciliation compares approved Zapna canonical rows with the latest source sample/export. It records mismatches and remediation tasks but does not make ERP authoritative.

## Deterministic Classifiers And Thresholds

### Row Risk

Rows are `high_risk` when any condition is true:

- Creates, merges, splits, deletes, or changes catalog identity.
- Changes GST, HSN, tax category, MRP, selling price, pack size, UOM, controlled category, or age-restricted/regulatory classification.
- Price or MRP variance from source or prior canonical value exceeds the greater of 5 percent or INR 10.
- Quantity conversion changes stock-managed unit semantics.
- Duplicate-match confidence is below 0.95 or multiple canonical candidates score within 0.05.
- The batch has more than 500 rows, changes more than 20 percent of launch-scope listings, or has rejected rows over 2 percent.
- The row comes from an ERP/POS export older than 24 hours at staging time.

Rows are `low_risk` only when all conditions are true:

- Existing canonical listing match confidence is at least 0.95.
- No price, MRP, GST, HSN, UOM, pack-size, identity, duplicate, or orderability change is proposed.
- Required fields are present and scan status is clean.
- The actor is tenant owner or manager scoped to the tenant/outlet.

Any row not deterministically classified as low-risk is high-risk.

### Search Freshness

Search freshness passes only when:

- The launch listing set has a `search_index_version` linked to the latest canonical apply version.
- `search_index_refreshed_at` is no older than 15 minutes from gate evaluation time.
- The freshness response is tenant/outlet scoped and signed by the `CatalogReadinessPort`.

Missing, unsigned, cross-tenant, stale, or dependency-unavailable search freshness fails Act 3 and Act 6 with `onboarding.search_freshness_stale`.

### Reconciliation Mismatch Blocking

Every reconciliation mismatch must have one classification:

- `source_export_stale`
- `mapping_review_required`
- `zapna_canonical_adjustment_required`
- `physical_count_required`
- `not_in_launch_scope`
- `accepted_difference_with_reason`

Only `not_in_launch_scope` and `accepted_difference_with_reason` can be non-blocking. `source_export_stale` is blocking until a newer export or owner exclusion exists.

`accepted_difference_with_reason` is allowed only when:

- The reason is one of `supplier_code_alias`, `packaging_text_difference`, `rounding_minor_unit`, `physical_count_verified`, `launch_scope_exclusion`, or `legacy_source_known_stale`.
- No customer-visible price, MRP, tax, HSN, UOM, pack-size, orderability, or listing identity difference remains.
- Inventory variance is no greater than the greater of 2 units or 2 percent of physical count.
- Owner and onboarding specialist both approve with distinct step-up tokens.
- Evidence expires after 14 days or when source/canonical data changes, whichever occurs first.

Any accepted difference outside these rules is rejected with `onboarding.accepted_difference_not_allowed`.

## Act State Machines

Each Act uses the same state enum:

- `not_started`
- `in_progress`
- `blocked`
- `ready_for_review`
- `approved`
- `superseded`

| From | To | Allowed trigger | Required evidence |
|---|---|---|---|
| `not_started` | `in_progress` | Owner, manager, or specialist starts Act | Auth, tenant scope, audit event. |
| `in_progress` | `blocked` | Validation or dependency failure | Stable blocker code and remediation task. |
| `blocked` | `in_progress` | Blocking remediation submitted | New evidence version. |
| `in_progress` | `ready_for_review` | Required fields complete | Validation result, expected version. |
| `ready_for_review` | `approved` | Authorized approval | Actor permission, step-up where protected, audit/outbox. |
| Any non-terminal | `superseded` | New onboarding session or launch-scope version | Superseding session id and audit event. |

Act-specific blocking rules:

- Act 1 stores only safe identifiers and evidence references; payment-provider KYC artifacts remain outside V2-017.
- Act 2 records topology, POS coexistence, online authority after import, hardware/device requirements, source kind, and whether assisted ERP/POS export import is needed.
- Act 3 cannot approve with unresolved launch rows, missing required listing fields, unresolved duplicates, missing GST/HSN/MRP/UOM fields, unreviewed imported rows, or stale search freshness.
- Act 4 cannot approve with unknown Zapna canonical stock, unresolved physical variance, or blocking reconciliation mismatches.
- Act 5 cannot approve production go-live unless payment readiness is `active`; under-review, pending, failed, suspended, unknown, stale, or dependency-unavailable statuses fail.
- Act 6 evaluates all launch-blocking categories and cannot be waived.

## Act 6 Gate

Act 6 gate categories:

- `profile_documents`
- `tenant_membership`
- `provisioning_trial_ready`
- `assisted_import`
- `catalog`
- `pos_erp`
- `payment`
- `training`
- `inventory_baseline`
- `read_only_reconciliation`
- `observability`
- `support_runbook`
- `rollback_ready`
- `audit_retention`

Gate run states:

- `queued`
- `running`
- `passed`
- `failed_blocking`
- `failed_dependency`
- `superseded`

Rules:

- Launch-blocking categories cannot be waived.
- Dependency unavailable, stale, malformed, unauthorized, or cross-tenant responses produce `failed_dependency`.
- A passed Act 6 gate expires after 24 hours, any launch-scope change, any canonical apply, any payment status change, any support roster change, any rollback drill evidence change, or any audit retention policy change.
- V2-023 must consume the latest passed V2-017 gate evidence before go/no-go approval.

## Launch State Machine

`tenant_launch_profile.launch_state` is the only V2-017 source of truth for tenant orderability state.

| State | Orderable? | Meaning |
|---|---:|---|
| `draft` | No | Session created; Acts not started. |
| `acts_in_progress` | No | Acts 1-6 are being completed or remediated. |
| `gate_blocked` | No | Act 6 has blocking failures. |
| `gate_passed_pending_approval` | No | Latest Act 6 passed and awaits V2-023 approval. |
| `activation_pending` | No | Activation request accepted and commit is in progress. |
| `live` | Yes | Activation transaction committed and V2-023 approval is linked. |
| `rollback_pending` | No | New ordering is disabled and rollback completion is in progress. |
| `not_live_rolled_back` | No | Tenant was live and has been rolled back. |
| `activation_failed` | No | Activation failed before becoming live. |
| `rollback_failed` | No | Rollback did not complete; orderability remains disabled. |

Allowed transitions:

| From | To | API/worker | Required proof |
|---|---|---|---|
| `draft` | `acts_in_progress` | Act start API | Owner/manager/specialist auth and audit. |
| `acts_in_progress` | `gate_blocked` | Gate worker | Blocking category result. |
| `gate_blocked` | `acts_in_progress` | Remediation API | New evidence version. |
| `acts_in_progress` | `gate_passed_pending_approval` | Gate worker | All Act 6 categories passed. |
| `gate_passed_pending_approval` | `activation_pending` | Activation request API | Owner step-up, fresh Act 6 pass, support roster, monitoring, rollback drill, audit retention, V2-023 approval reference. |
| `activation_pending` | `live` | Activation commit transaction | Atomic launch state/orderability/audit/outbox commit. |
| `activation_pending` | `activation_failed` | Activation worker | Stable failure code before orderability is enabled. |
| `live` | `rollback_pending` | Rollback request API | Owner/support/admin authorization, reason code, new ordering disabled atomically. |
| `rollback_pending` | `not_live_rolled_back` | Rollback worker | Rollback evidence, audit/outbox, V2-023 notified. |
| `rollback_pending` | `rollback_failed` | Rollback worker | Failure evidence; new ordering remains disabled. |
| `not_live_rolled_back` | `acts_in_progress` | Re-approval API | New onboarding session or evidence version. |

No API may set `launch_state=live` from any state except `activation_pending`.

Re-approval rules:

- Any rollback, dependency production adapter change, launch-scope change, canonical apply, payment status change, support roster change, audit retention change, or rollback drill expiry invalidates prior Act 6 and V2-023 evidence.
- Re-activation after rollback requires a new Act 6 gate run and new V2-023 approval.
- Activation idempotency replays can return the original committed result but cannot extend expired evidence.

Partial-failure behavior:

- Activation is one database transaction that locks `tenant_launch_profile`, revalidates evidence, writes `launch_state=live`, writes orderability state, writes audit/outbox records, and commits. If any required write fails, the transaction rolls back and the tenant remains non-orderable.
- If durable outbox dispatch fails after commit, outbox retries run and alerts fire; the committed audit/outbox row remains proof.
- Rollback first disables new ordering and sets `launch_state=rollback_pending` in one transaction with audit/outbox. If later rollback cleanup fails, the tenant remains non-orderable and support must resolve `rollback_pending` or `rollback_failed` through the runbook.
- Audit/outbox unavailability always blocks state changes.

## Data Model

### `tenant_launch_profile`

| Field | Requirement |
|---|---|
| `id` | UUID primary key. |
| `tenant_id`, `outlet_id` | Required, tenant/outlet scoped, RLS enforced. |
| `session_id` | Current onboarding session. |
| `launch_scope_version` | Incremented for any launch-scope change. |
| `launch_state` | Enum from Launch State Machine. |
| `act_states_json` | Map of Act number to Act state, evidence version, blocker codes, and approved actor refs. |
| `latest_gate_run_id` | Last Act 6 gate run. |
| `v2_023_approval_ref` | Required before activation commit. |
| `support_roster_ref` | Required before activation request. |
| `rollback_drill_evidence_ref` | Required before activation request. |
| `monitoring_dashboard_refs_json` | Required before activation request. |
| `dependency_evidence_refs_json` | Required before activation request. |
| `activated_at`, `activated_by_actor_id` | Required only when live. |
| `rolled_back_at`, `rollback_reason_code` | Required only after rollback terminal state. |
| `version` | Optimistic concurrency token. |
| `created_at`, `updated_at` | Required. |

### `onboarding_assisted_import`

| Field | Requirement |
|---|---|
| `id` | UUID primary key. |
| `tenant_id`, `outlet_id` | Required, RLS enforced. |
| `session_id` | Required. |
| `source_kind` | One allowed Phase 1 source kind. |
| `upload_id` | Required for upload source kinds; references V2-029. |
| `status` | `created`, `scanning`, `staging`, `mapping_review`, `approval_pending`, `canonical_apply_pending`, `canonical_applied`, `failed`, `superseded`. |
| `source_hash` | Required for uploaded sources. |
| `row_count`, `accepted_count`, `rejected_count`, `unresolved_count`, `high_risk_count` | Required after staging. |
| `approved_by_actor_id`, `approved_at` | Required before canonical apply. |
| `applied_by_actor_id`, `applied_at` | Required after canonical apply. |
| `version` | Optimistic concurrency token. |

Raw source files, raw OCR, raw credentials, secrets, and raw ERP payloads are forbidden in this table.

### `onboarding_assisted_import_row`

| Field | Requirement |
|---|---|
| `id`, `tenant_id`, `outlet_id`, `import_id` | Required. |
| `source_row_hash` | Required. |
| `safe_normalized_json` | Redacted fields only. |
| `risk_class` | `low_risk` or `high_risk`, computed by deterministic classifier. |
| `mapping_status` | `unmapped`, `mapped`, `needs_review`, `rejected`, `excluded`, `applied`. |
| `store_listing_id` | Set after canonical apply. |
| `failure_code` | Stable code when blocked. |
| `reviewed_by_actor_id`, `reviewed_at` | Required for manual decisions. |

### `onboarding_reconciliation_run`

| Field | Requirement |
|---|---|
| `id`, `tenant_id`, `outlet_id`, `session_id` | Required. |
| `scope` | `launch_catalog`, `inventory_baseline`, `payment_setup`, `pos_drill`, or `rollback_export`. |
| `status` | `running`, `passed`, `failed`, `manual_review_required`, `superseded`. |
| `source_ref_type`, `source_ref_id` | Evidence source. |
| `blocking_mismatch_count` | Required for terminal states. |
| `mismatch_counts_json` | Counts by deterministic classification. |
| `evidence_bundle_json` | Safe references only. |
| `completed_at` | Required for terminal states. |

### `onboarding_gate_run`

| Field | Requirement |
|---|---|
| `id`, `tenant_id`, `outlet_id`, `session_id` | Required. |
| `state` | Gate run state enum. |
| `category_results_json` | One result per Act 6 category with pass/fail/dependency status and evidence refs. |
| `dependency_snapshot_json` | Owner spec, adapter mode, schema version, and evidence hash per port. |
| `started_by_actor_id`, `completed_at` | Required. |
| `expires_at` | Required; max 24 hours after pass. |

### `onboarding_activation_attempt`

| Field | Requirement |
|---|---|
| `id`, `tenant_id`, `outlet_id`, `session_id` | Required. |
| `requested_by_actor_id` | Owner actor required for activation request. |
| `state` | `requested`, `committing`, `committed`, `failed`, `superseded`. |
| `idempotency_key_hash`, `request_hash` | Required. |
| `v2_023_approval_ref`, `gate_run_id`, `evidence_bundle_ref` | Required. |
| `failure_code` | Required when failed. |
| `created_at`, `completed_at` | Required. |

### `onboarding_rollback_attempt`

| Field | Requirement |
|---|---|
| `id`, `tenant_id`, `outlet_id`, `session_id` | Required. |
| `requested_by_actor_id`, `executed_by_actor_id` | Required according to rollback path. |
| `reason_code` | `merchant_request`, `payment_risk`, `catalog_risk`, `support_incident`, `dependency_revoked`, `audit_retention_revoked`, or `v2_023_revoked`. |
| `state` | `requested`, `ordering_disabled`, `cleanup_running`, `completed`, `failed`. |
| `ordering_disabled_at` | Required once rollback starts. |
| `evidence_bundle_ref`, `failure_code` | Required for terminal states. |
| `created_at`, `completed_at` | Required. |

## API Contracts

All mutating endpoints require `Authorization`, tenant/outlet/object authorization, opaque `Idempotency-Key`, expected version where applicable, audit/outbox write, and stable error codes. Replays use the shared V2-004 `idempotency_record (tenant_id, scope, key)` entry: same key plus same canonical `request_hash` returns the stored result for 24 hours, while same key plus a different canonical `request_hash` returns V2-004 409 `idempotency.key_reuse`. Expected-version mismatch returns `onboarding.version_conflict`.

| Method | Path | Producer/caller | Consumer/owner | Request schema | Response/events | Error/privacy behavior |
|---|---|---|---|---|---|---|
| POST | `/v1/onboarding/sessions/{session_id}/acts/{act_number}/start` | Owner, manager, specialist | V2-017 onboarding service | `tenant_id`, `outlet_id`, `expected_profile_version` | Act state and `onboarding.act_state_changed` | No raw evidence; cross-tenant returns 404. |
| PATCH | `/v1/onboarding/sessions/{session_id}/acts/{act_number}` | Owner, manager, specialist | V2-017 onboarding service | Safe Act fields, evidence refs, expected version | Act state and audit event | Invalid protected field returns `onboarding.permission_denied`. |
| POST | `/v1/onboarding/sessions/{session_id}/assisted-imports` | Owner, manager, specialist | V2-017 assisted import service | `source_kind`, `upload_id` when needed, `launch_scope_version` | Import state and `onboarding.assisted_import_state_changed` | Forbidden source returns `onboarding.source_kind_forbidden`. |
| GET | `/v1/onboarding/assisted-imports/{import_id}` | Owner, manager, specialist, support read-only | V2-017 assisted import service | Path id only | Safe status, counts, blockers, review rows | Raw upload and secrets never returned. |
| PATCH | `/v1/onboarding/assisted-imports/{import_id}/rows/{row_id}` | Owner/manager for low-risk, specialist for high-risk | V2-017 assisted import service | `decision`, `reason_code`, expected row version | Row status and `onboarding.assisted_import_row_reviewed` | Wrong actor returns `onboarding.row_review_not_allowed`. |
| POST | `/v1/onboarding/assisted-imports/{import_id}/approve` | Tenant owner | V2-017 assisted import service | Batch approval, step-up token, expected version | Import state and audit event | Missing step-up returns `onboarding.step_up_required`. |
| POST | `/v1/onboarding/assisted-imports/{import_id}/apply-canonical` | Onboarding specialist or worker after approval | V2-017 assisted import service plus canonical ports | Approved import id, expected version | Apply status and `onboarding.canonical_apply_requested` | Port failure returns `onboarding.canonical_apply_failed`; no partial canonical write allowed unless owner port exposes compensating result. |
| POST | `/v1/onboarding/sessions/{session_id}/reconciliation-runs` | Owner, manager, specialist, worker | V2-017 reconciliation service | `scope`, source evidence ref | Run state and completion event | Direct ERP endpoint returns `onboarding.direct_erp_forbidden`. |
| GET | `/v1/onboarding/reconciliation-runs/{run_id}` | Owner, manager, specialist, support read-only | V2-017 reconciliation service | Path id only | Safe report and remediation tasks | Mismatch evidence refs only; raw rows redacted. |
| POST | `/v1/onboarding/sessions/{session_id}/gates/act-6-runs` | Specialist or worker | V2-017 gate service | `launch_scope_version`, expected profile version | Gate run and category events | Dependency unavailable returns stable `onboarding.dependency_unavailable`. |
| GET | `/v1/onboarding/gate-runs/{gate_run_id}` | Owner, manager, specialist, support read-only, V2-023 | V2-017 gate service | Path id only | Safe gate evidence bundle | No hidden blocker fields; sealed evidence refs only. |
| POST | `/v1/onboarding/sessions/{session_id}/activation-requests` | Tenant owner | V2-017 activation service | Step-up token, latest gate id, V2-023 approval ref, support roster ref, rollback drill ref, expected profile version | Activation attempt in `requested` or stable failure | Missing gate/V2-023/support/monitoring/retention returns specific blocked code. |
| POST | `/v1/onboarding/activation-attempts/{attempt_id}/commit` | Activation worker | V2-017 activation service | Attempt id, dependency snapshot hash | `launch_state` result and `onboarding.launch_state_changed` | Atomic transaction; audit/outbox unavailable blocks commit. |
| POST | `/v1/onboarding/sessions/{session_id}/rollback-requests` | Owner, support operator, platform admin kill switch | V2-017 rollback service | Reason code, step-up or incident ref, expected profile version | Rollback attempt and `onboarding.rollback_requested` | New ordering disabled in first transaction or request fails. |
| POST | `/v1/onboarding/rollback-attempts/{attempt_id}/execute` | Rollback worker or support operator | V2-017 rollback service | Attempt id, runbook step refs | Rollback terminal state and `onboarding.rollback_completed` | Cleanup failure leaves tenant non-orderable and raises critical alert. |

Stable additional error codes:

- `onboarding.assisted_import_disabled`
- `onboarding.upload_not_ready`
- `onboarding.source_kind_forbidden`
- `onboarding.direct_erp_forbidden`
- `onboarding.mapping_review_required`
- `onboarding.canonical_apply_pending`
- `onboarding.canonical_apply_failed`
- `onboarding.reconciliation_blocking_mismatch`
- `onboarding.external_checkout_forbidden`
- `onboarding.zapna_authority_not_established`
- `onboarding.search_freshness_stale`
- `onboarding.accepted_difference_not_allowed`
- `onboarding.step_up_required`
- `onboarding.permission_denied`
- `onboarding.version_conflict`
- `idempotency.key_reuse`
- `onboarding.dependency_unavailable`
- `onboarding.audit_outbox_unavailable`
- `onboarding.v2_023_approval_missing`
- `onboarding.support_roster_missing`
- `onboarding.rollback_drill_missing`
- `onboarding.monitoring_evidence_missing`
- `onboarding.activation_evidence_expired`
- `onboarding.rollback_stuck_ordering_disabled`

Worker retries use exponential backoff at 1 second, 5 seconds, 30 seconds, 5 minutes, then every 15 minutes for 12 hours. Non-retryable authorization, forbidden source, and validation failures go terminal immediately with remediation tasks.

## Event Contracts

All events are produced through the audit/outbox path and contain safe fields only. Payloads must include `event_id`, `event_name`, `schema_version`, `tenant_id`, `outlet_id`, `session_id`, `actor_type`, `actor_id` when human, `correlation_id`, `idempotency_key_hash` for mutating requests, `occurred_at`, `source_version`, and `evidence_refs`.

| Event | Producer | Consumer | Additional payload | Error behavior | Privacy constraints |
|---|---|---|---|---|---|
| `onboarding.act_state_changed` | V2-017 onboarding service | Analytics, operator surface, V2-023 evidence | `act_number`, `from_state`, `to_state`, `blocker_codes` | Request fails if audit/outbox unavailable. | No document images or raw profile values. |
| `onboarding.assisted_import_state_changed` | Assisted import service | Analytics, operator surface | `import_id`, `source_kind`, `from_status`, `to_status`, row counts | State change fails if audit/outbox unavailable. | Upload refs only; no raw rows. |
| `onboarding.assisted_import_row_reviewed` | Assisted import service | Audit, analytics | `import_id`, `row_id`, `risk_class`, `decision`, `reason_code` | Review fails if audit/outbox unavailable. | Safe row hash only. |
| `onboarding.canonical_apply_requested` | Assisted import service | Canonical apply worker, audit | `import_id`, `approved_count`, `high_risk_count`, `canonical_port_version` | Worker retry on transient port failure. | No raw source payload. |
| `onboarding.reconciliation_run_completed` | Reconciliation service | Analytics, operator surface, support | `run_id`, `scope`, `status`, `blocking_mismatch_count`, `mismatch_counts` | Failed run still emits terminal event if audit is available. | Evidence refs and counts only. |
| `onboarding.gate_category_evaluated` | Gate worker | Analytics, V2-023, support | `gate_run_id`, `category`, `result`, `failure_code`, `port_name` | Gate cannot pass without event write. | Safe dependency evidence refs only. |
| `onboarding.gate_run_completed` | Gate worker | Analytics, V2-023, operator surface | `gate_run_id`, `state`, `passed_categories`, `failed_categories`, `expires_at` | Gate pass invalid if event write fails. | Safe evidence bundle only. |
| `onboarding.activation_requested` | Activation service | Support, V2-023, analytics | `attempt_id`, `gate_run_id`, `v2_023_approval_ref` | Activation request fails if event write fails. | No customer/order data. |
| `onboarding.launch_state_changed` | Activation/rollback service | Ordering gate, V2-023, support, analytics | `from_state`, `to_state`, `attempt_id`, `reason_code` | State change fails if event write fails. | Safe state and evidence refs only. |
| `onboarding.rollback_requested` | Rollback service | Support, incident management, analytics | `attempt_id`, `reason_code`, `ordering_disabled_deadline_at` | Request fails before state change if audit unavailable. | No raw incident notes. |
| `onboarding.rollback_completed` | Rollback service | Support, V2-023, analytics | `attempt_id`, `state`, `ordering_disabled_at`, `completed_at`, `failure_code` | Failure event must fire or critical alert triggers. | Evidence refs only. |
| `onboarding.dependency_unavailable` | Gate worker or port adapter | SRE, support dashboard | `port_name`, `owner_spec`, `adapter_mode`, `failure_code` | Does not mutate launch state. | No dependency raw payloads. |

## Analytics, Dashboards, SLOs, And Alerts

Analytics events are derived from the event contracts, not from raw upload files or raw ERP rows.

Required metrics:

- Funnel counts and conversion time for Act started, blocked, ready for review, approved, and superseded by Act number.
- Gate failure counts by category, dependency port, adapter mode, and stable failure code.
- Assisted import rows staged, mapped, rejected, unresolved, high-risk, applied, failed, superseded, and time-in-state.
- Reconciliation mismatch counts by classification, blocking status, source kind, and launch scope version.
- Activation requested, activation failed, activation committed, rollback requested, ordering disabled, rollback completed, rollback failed.
- Support escalation created, support SLA breach, dependency unavailable, audit/outbox unavailable.

Required dashboards:

| Dashboard | Owner | Source | Audience | Privacy |
|---|---|---|---|---|
| Onboarding Funnel | Product analytics | Onboarding events | Product, onboarding ops | Tenant scoped; no raw rows. |
| Launch Gate Evidence | Onboarding engineering | Gate events and evidence refs | V2-023 approvers, support | Safe evidence refs only. |
| Dependency Port Drift | Platform engineering | Contract test and port telemetry | Engineering, SRE | Adapter metadata only. |
| Support And Rollback | Support lead | Rollback/support events | Support, incident commander | Redacted notes and evidence refs. |
| Security And Audit | Security/privacy owner | Audit/outbox health and break-glass events | Security, compliance | No raw upload or credentials. |

SLOs and alerts:

| Signal | Threshold | Severity | Owner | Action |
|---|---:|---|---|---|
| Audit/outbox write failure on mutating endpoint | > 0 | Critical | Platform/SRE | Block state change, page on-call. |
| Activation failure after request accepted | > 0 | Critical | Onboarding engineering | Keep tenant non-orderable, create support task. |
| Rollback request not order-disabled | 2 minutes | Critical | SRE/support incident commander | Trigger kill switch and incident. |
| `rollback_pending` or `rollback_failed` | > 30 minutes | Critical | Support lead | Manual runbook escalation. |
| Dependency unavailable during Act 6 | > 1 percent over 15 minutes or any production gate run | High | Owner spec team | Block gate, investigate adapter. |
| Gate run duration | p95 > 5 minutes over 30 minutes | Medium | Onboarding engineering | Investigate port latency. |
| Import stuck in `mapping_review` | > 2 business days | Medium | Onboarding ops | Escalate to tenant/specialist. |
| Canonical apply pending | > 15 minutes | High | Onboarding engineering | Retry or fail terminal with remediation. |
| Search freshness stale | Any production gate run | High | Catalog/search owner | Block Act 3/Act 6. |
| Support SLA breach | Any activation candidate | High | Support lead | Block activation. |

Production evidence acceptance requires dashboard links or evidence refs proving the last 24 hours are green for audit/outbox, dependency ports, activation, rollback, and support SLA.

## Flags

| Flag | Default | Owner | Purpose |
|---|---|---|---|
| `onboarding.acts_1_6.enabled` | false | Onboarding engineering | Enables Acts 1-6 entry points for selected tenants/cohorts. |
| `onboarding.assisted_import.enabled` | false | Onboarding engineering | Enables assisted import/mapping/review flows. |
| `onboarding.assisted_import.apply_to_canonical.enabled` | false | Catalog/onboarding engineering | Enables canonical apply after review. |
| `onboarding.read_only_reconciliation.enabled` | false | Onboarding engineering | Enables reconciliation runs and reports. |
| `onboarding.go_live_gate.enforced` | true | Platform engineering | Keeps Act 6 gate enforced. Must not be disabled to bypass failures. |
| `onboarding.activation.enabled` | false | Onboarding engineering and V2-023 owner | Enables activation request and commit APIs. |
| `onboarding.rollback_to_not_live.enabled` | false | SRE/support lead | Enables rollback request/orchestration. |
| `onboarding.activation.kill_switch` | true | SRE | Blocks new activations globally or per tenant. |
| `onboarding.orderability.kill_switch` | false | SRE/incident commander | Disables new ordering for selected tenant/outlet. |
| `onboarding.legacy_parallel_reconciliation.enabled` | false | Onboarding engineering | Enables legacy POS displacement reports only when explicitly selected. |

Flags cannot disable RLS, tenant isolation, auth, audit, idempotency, source-of-truth guards, launch-blocking checks, V2-023 approval, or evidence retention.

Flag enablement order:

1. Enable Acts 1-6 locally with fakes.
2. Enable assisted import locally with fake upload/canonical ports.
3. Enable read-only reconciliation locally.
4. Enable staging tenant with staging dependency adapters.
5. Enable canonical apply in staging after contract tests pass.
6. Enable activation and rollback APIs in staging only.
7. Enable a single pilot tenant in production only after all blocked decisions and production evidence gates are closed.

## Security And Privacy

- Tenant isolation and object-level authorization are mandatory on every read and write. Cross-tenant object access returns 404 and emits a security audit event.
- Raw uploads, raw ERP payloads, raw OCR, credentials, secrets, KYC files, and payment provider documents are not stored in V2-017 tables or emitted in events.
- Break-glass debug access must be read-only, ticket-bound, reason-coded, time-limited to 60 minutes, step-up protected, and audited. It cannot reveal raw files or credentials.
- Audit and event payloads use safe actor ids, object ids, hashes, evidence refs, counts, classifications, and stable codes.
- Analytics are aggregate or tenant-scoped for authorized internal users. Merchant-visible analytics must not expose other merchants or support staffing.
- Retention, deletion, sealed evidence access, and legal review remain blocked by the V2-052 production gate.
- State changes fail closed when auth, step-up, RLS, audit/outbox, registry, or database proof is unavailable.

### AI Boundary

V2-017 treats V2-035 AI Mapping as required for the MVP BYO path, while provider traffic remains gated. The task type is read-only classification/suggestion over safe normalized import fields. AI output cannot mutate catalog, inventory, price, launch state, rollback state, accepted differences, payment state, or ERP records. Source of truth remains canonical Zapna data, deterministic validation, and human approvals. No live ERP access, web browsing, side-effecting tools, executable transforms, or RAG over arbitrary tenant files is allowed. Prompt-injection, malicious row content, low confidence, unsafe category, schema violation, cost guard failure, or tool refusal routes the row to high-risk specialist review and audit. Fake/manual fallback is allowed for local, CI, safety recovery, and provider outages but does not replace the V2-035 product path.

## Support And Admin Visibility

Operator/support surfaces must show:

- Current `tenant_launch_profile.launch_state`, Act states, latest gate run, gate expiry, and blocker codes.
- Dependency port mode, owner spec, schema version, last success, last failure, and stale evidence markers.
- Assisted import counts, high-risk rows, unresolved rows, pending approvals, and canonical apply state.
- Reconciliation mismatch counts by classification and blocking status.
- Support roster reference, support hours, escalation SLA, incident contacts, and rollback authority.
- Activation attempt and rollback attempt status, including stuck states and runbook links.
- Audit/outbox health and sealed evidence references.

Support/admin surfaces must not expose raw uploads, raw ERP data, credentials, KYC documents, payment provider documents, or cross-tenant analytics.

## Manual Runbooks

Implementation must include runbook stubs and staging exercises for:

- Assisted import blocked by unsafe upload.
- Mapping review stuck or low confidence.
- Canonical apply failed after approval.
- Accepted difference rejected or expired.
- Read-only reconciliation mismatch.
- Hardware/store-edge pending or expired support deferral.
- Payment setup pending, failed, or suspended.
- Inventory variance and physical recount.
- POS test sale/drill failure.
- Gate activation failure after approvals.
- Rollback-to-not-live stuck after ordering disablement.
- Audit/outbox unavailable.
- Dependency port drift between fake, staging, and production adapter.
- Support roster or SLA unavailable.

## Testing And Acceptance Criteria

No implementation may claim V2-017 readiness until these tests are executable and passing in the target environment.

### Contract And State Tests

- Full Act 1-6 happy path runs against fakes and leaves the tenant non-orderable until activation commit.
- Act state transition tests cover every allowed transition and reject undefined transitions.
- `tenant_launch_profile.launch_state` transition tests cover non-orderable to live, live to rollback pending, rollback pending to not-live, failed activation, failed rollback, and re-approval.
- Activation transaction atomicity tests prove audit/outbox, orderability, profile update, and launch evidence commit together or not at all.
- Rollback partial-failure tests prove new ordering is disabled within the first transaction and remains disabled if cleanup fails.
- Re-approval tests prove prior gate and V2-023 evidence are invalidated by rollback, launch-scope change, canonical apply, payment status change, support roster change, audit retention change, and rollback drill expiry.

### Permission And Security Tests

- Endpoint-by-endpoint tests cover tenant owner, manager, onboarding specialist, support operator, platform admin, system worker, V2-023 approver, unauthorized actor, and cross-tenant actor.
- Step-up tests cover import approval, high-risk approval, accepted difference approval, activation request, rollback request, support rollback execution, admin break-glass, and production flag changes.
- Separation-of-duties tests reject same-actor accepted-difference approval and canonical apply.
- Cross-tenant access tests return 404 and emit security audit without leaking object existence.
- Raw upload, raw ERP payload, credential, KYC, and payment document leakage tests assert absence from V2-017 tables, APIs, events, logs, dashboards, and analytics.

### Assisted Import And Classifier Tests

- POS/ERP export upload stages rows, requires review, applies approved rows to canonical fakes, and rejects direct public ERP endpoints.
- Row-risk fixture matrix covers GST, HSN, tax, MRP, price, UOM, duplicate, identity, bulk, stale export, rejected rows, low-risk mapping, and confidence-boundary cases.
- Accepted-difference fixture matrix covers allowed reasons, disallowed customer-visible differences, inventory thresholds, dual approval, evidence expiry, and source/canonical data change invalidation.
- Idempotency replay tests prove the V2-004 HTTP contract: same opaque `Idempotency-Key` plus same canonical `request_hash` returns the stored result, and same key plus a different canonical `request_hash` returns 409 `idempotency.key_reuse`.
- Expected-version tests prove stale writes return `onboarding.version_conflict`.
- Worker retry tests prove transient dependency failures retry and non-retryable failures go terminal with remediation.

### Gate, Analytics, And Observability Tests

- Act 6 fails when Zapna canonical authority has not been established for launch listings.
- Act 6 fails when reconciliation has launch-blocking mismatches.
- Act 6 fails when payment readiness is anything other than `active`.
- Act 6 fails when required hardware/store-edge evidence is missing or expired.
- Search freshness tests prove missing, stale, unsigned, and cross-tenant freshness fail.
- Dependency-port contract tests compare fake, staging, and production adapter expectations for success, failure, timeout, stale data, malformed data, unauthorized data, and cross-tenant data.
- Audit/outbox unavailable tests prove all mutating endpoints fail closed.
- Analytics tests assert required events, schemas, metrics, and dashboards receive safe fields only.
- Alert tests cover audit/outbox failure, activation failure, rollback stuck, dependency unavailable, stale search, canonical apply stuck, and support SLA breach.
- V2-023 evidence handoff tests prove V2-023 consumes the latest passed non-expired V2-017 gate evidence before production approval.

### Production Smoke And Rollback Drill

- Production smoke must run on a non-orderable pilot tenant before activation and prove APIs, events, dashboards, and alerts work with production adapters.
- Rollback drill acceptance requires staging or pilot evidence that new ordering is disabled within 2 minutes, rollback reaches a terminal non-orderable state within 30 minutes, audit/outbox events are visible, dashboards update, and support runbook ownership is acknowledged.
- Existing POS/ERP coexistence does not require legacy displacement reports.
- Live ERP checkout authority is denied by tests and stable error code.

## Rollout, Rollback, Monitoring, And Support

Rollout sequence:

1. Local developer fakes only; no production credentials and no orderability.
2. CI contract tests against fakes.
3. Staging tenant with staging dependency adapters and seeded data.
4. Internal sandbox tenant with production-like ports but no customer ordering.
5. One production pilot tenant with activation disabled and production smoke complete.
6. Activation for the pilot only after all blocked decisions, dependency gates, support roster, rollback drill, monitoring evidence, audit retention, and V2-023 approval pass.

Rollback:

- Rollback can be requested by owner, support operator with incident authorization, or platform admin through kill switch.
- New ordering must be disabled in the first rollback transaction.
- Existing orders follow the canonical order lifecycle and are not mutated by V2-017 rollback except through allowed owner-spec APIs.
- V2-023 and support are notified through events and dashboards.
- Re-activation requires a fresh Act 6 gate and V2-023 approval.

Monitoring:

- Dashboards and alerts in the analytics section are launch-blocking evidence.
- Any critical alert during activation candidate review blocks activation.
- Any audit/outbox failure, dependency unavailable in production gate run, or support SLA breach blocks activation.

Support:

- A named roster, support hours, escalation SLA, incident commander, rollback authority, and communication channel must be attached to `tenant_launch_profile.support_roster_ref` before activation request.
- Support must have read-only safe visibility into gate, import, reconciliation, activation, rollback, and audit status.
- Support cannot waive launch-blocking categories.

## Production Enablement Gates

Production enablement remains blocked until every gate below is closed with evidence:

- Release/API/flags/versioning/generated client/event schema production contracts accepted by V2-001/V2-004/V2-048/V2-050/V2-051.
- Privacy/compliance audit retention accepted by V2-052.
- Act 0 and hardware readiness accepted by V2-006/V2-009.
- Tenant provisioning accepted by V2-021.
- Catalog and canonical apply authority accepted by V2-024/V2-025.
- Search freshness accepted by V2-018.
- Payments accepted by V2-012.
- Operator remediation surface accepted by V2-013.
- V2-023 pilot launch approval recorded.
- Support roster, support hours, escalation SLA, rollback authority, and incident commander named.
- Production smoke, observability, alerts, and rollback drill evidence attached.

## BLOCKED DECISIONS

### BLOCKED DECISION BD-017-001: Accountable Owner

- Owner: Product leadership and engineering leadership.
- Required decision: Name the single accountable V2-017 owner and delegated technical owner for launch-state, activation, rollback, and support handoff decisions.
- Engineering gate: No engineering start or production enablement until owner fields are assigned in the implementation plan and on-call/runbook metadata.

### BLOCKED DECISION BD-017-002: Production Dependency Gate Closure

- Owner: Owner specs V2-001, V2-004, V2-048, V2-050, V2-051, V2-052, V2-006, V2-009, V2-021, V2-024, V2-025, V2-018, V2-012, V2-013, and V2-023.
- Required decision: Accept production contracts and evidence for each dependency port, including schema versions, event contracts, flags, retention, and adapter behavior.
- Engineering gate: V2-017 production adapters and activation APIs remain disabled until all owner specs provide accepted production evidence.

### BLOCKED DECISION BD-017-003: Privacy Retention And Sealed Evidence

- Owner: Security/privacy owner and V2-052 owner.
- Required decision: Approve retention classes, deletion behavior, sealed evidence access policy, legal review status, and support access limits for V2-017 evidence.
- Engineering gate: Act 6 `audit_retention` category and activation request fail until approval is linked.

### BLOCKED DECISION BD-017-004: Production Support Roster And SLA

- Owner: Support lead and operations leadership.
- Required decision: Name support roster, support hours, escalation SLA, incident commander, rollback authority, and communication channels for pilot activation.
- Engineering gate: Activation request returns `onboarding.support_roster_missing` until `support_roster_ref` is attached and current.

### BLOCKED DECISION BD-017-005: V2-023 Go/No-Go Handoff

- Owner: V2-023 launch approval owner.
- Required decision: Confirm exact approval reference schema, revocation behavior, and consumer contract for latest non-expired V2-017 gate evidence.
- Engineering gate: Activation commit fails with `onboarding.v2_023_approval_missing` until the handoff contract and approval reference are accepted.
