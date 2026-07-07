spec_id: V2-054
title: Disaster Recovery Evidence Bundle and Deferred Warm Standby
contract_status: Gated - Phase 1 pilot evidence bundle contract only; not production-ready
spec_version: 2026-06-15-repair
source_v2_spec: specs_v2/V2-054-multi-region-disaster-recovery-mumbai-primary-hyderabad-warm-standby.md
phase_1_scope: Single-region pilot DR evidence bundle
phase_1_contract_status: Repaired specification, gated for engineering by shared readiness no-go and BLOCKED DECISION items below
production_enablement_status: Not production-ready; disabled by default
warm_standby_status: Deferred post-MVP Mumbai primary / Hyderabad warm standby; implementation blocked
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-054.repair.json
generated_at: 2026-06-13
repaired_at: 2026-06-15

## Readiness statement

This spec does not mark V2-054 production-ready. Phase 1 defines an implementable contract for a pilot disaster-recovery evidence bundle only after the explicit source-of-truth inputs and dependency gates in this file are available. Until then, implementation can build schemas, APIs, jobs, tests, and disabled controls, but V2-023 launch evidence must fail if required source-of-truth records, owner signoffs, provider-region approvals, or accepted dependency decisions are missing.

Full Mumbai primary / Hyderabad warm standby, production failover, production failback, Hyderabad customer traffic, dual-region secrets, provider-specific standby infrastructure, and AI regional fallback are deferred and disabled. They require a separate owner-approved production plan and the BLOCKED DECISION items in this spec to be closed.

## Scope versioning

| Scope slice | Status | Allowed work | Explicitly blocked |
|---|---|---|---|
| `phase_1_pilot_evidence_bundle` | Specification repaired, launch-gated | DR tables, redacted evidence APIs, backup manifest ingestion, restore drill orchestration in isolated Indian environments, object proof checks, smoke fixtures, metrics, alerts, tests, and V2-023 read shape | Production launch if evidence is stale, failed, unowned, unsealed, missing source-of-truth inputs, or dependency-blocked without accepted exception |
| `phase_1_production_launch_gate` | Gated | V2-023 may consume only current sealed evidence with explicit dependency state and owner signoff | Launch pass while owner roster, provider-region registry, current release ref, required checks, support/comms, or exception artifacts are missing |
| `post_mvp_warm_standby` | Deferred, not ready | Contract definitions and disabled placeholder routes only | Hyderabad customer traffic, region promotion, failback, production standby writes, dual active writes, standby secrets, DNS flip, and automatic failover |

## Autonomous decisions preserved

- AD-054-001: Use separate status fields so a buildable pilot evidence bundle is not confused with production DR enablement.
- AD-054-002: Phase 1 is a single-region pilot with backup/restore and smoke evidence.
- AD-054-003: Full Mumbai/Hyderabad warm standby remains gated and deferred.
- AD-054-004: No provider-specific cloud or region claim is valid without an approved provider-region registry.
- AD-054-005: Do not invent named owners, budget, paging, incident authority, or production approvals.

## Goals

- Build a provider-neutral DR evidence bundle for a single-region pilot.
- Prove backups are restorable, not merely scheduled.
- Record measured RTO/RPO per component with deterministic start/stop boundaries.
- Prove object classes can be restored or replicated according to declared class policy.
- Prove restored services pass smoke checks for tenancy, permissions, idempotency, object reads, dashboard proof, and alert routing.
- Provide payment replay fixture evidence while production payment continuity remains blocked until V2-012 is accepted.
- Provide redacted evidence bundle APIs without claiming immutable production evidence before V2-052 is accepted.
- Keep full warm standby, Hyderabad customer traffic, promotion, failback, and AI regional fallback disabled until explicit production gates pass.

## Non-goals

- Active-active writes.
- Automatic regional failover.
- Production customer traffic in a standby region during Phase 1.
- Provider-specific region implementation without an approved provider registry.
- Fabricating SRE staffing, on-call rotations, incident authority, budget, owner names, escalation contacts, or approvals.
- Replacing ordinary deployment rollback, migration rollback, or mobile release rollback.
- Treating Redis, search, app caches, provider dashboards, synthetic fixtures, or fixture exports as correctness sources.
- ONDC, BYO-ERP, or multi-outlet DR. Those remain owned by their own specs.

## Dependencies

### Required before core pilot harness implementation

- V2-001 for release evidence, immutable artifacts, production smoke baseline, rollback evidence, and CI artifact storage.
- V2-004 for API tenancy, RLS, idempotency, health/readiness, and stable error behavior.
- V2-029 for upload/object storage classes, encryption, download behavior, retention hooks, and object reconcile metrics.
- V2-050 for route namespace compatibility, generated clients, stable hostnames, mobile policy, and force-upgrade behavior.
- V2-051 for event schema registration, replay safety, event fixtures, and outbox compatibility.

### Required before pilot launch can accept all evidence

- V2-012 for production payment provider ledger, raw-body signature verification, tenant derivation, duplicate/out-of-order webhook handling, and reconciliation.
- V2-023 for launch readiness gate consumption.
- V2-052 for immutable audit/evidence retention, redaction, legal hold, and sealed artifact policy.

### Required before full warm standby

- V2-002, V2-003, V2-010, V2-011, V2-015, V2-016, V2-018, V2-022, V2-026, V2-030, V2-048, and V2-049.
- Provider, budget, staffing, paging, secrets/KMS, DNS, failover, failback, incident authority, and drill approvals listed in Production enablement gates.
- OQ-006 answered and approved.

### Dependency acceptance snapshot

Every dependency consumed by this spec must be represented in `dr_dependency_acceptance_snapshot` before it can be treated as available.

| Field | Requirement |
|---|---|
| `spec_id` | One of the dependency spec IDs above. |
| `accepted_status` | `accepted`, `accepted_with_exception`, `blocked_dependency`, or `not_verified_under_scope`. |
| `version_ref` | Immutable release or spec artifact reference. |
| `accepted_at` | UTC timestamp. |
| `accepted_by_person_ref` | Named approver from the owner roster. |
| `evidence_uri` | Redacted evidence or launch decision artifact. |
| `expires_at` | Required for `accepted_with_exception` and `blocked_dependency`. |

If a required dependency is absent from this snapshot, dependent evidence is `blocked_dependency` and V2-023 must not treat it as a pass.

## Source of truth

Mumbai primary production data stores remain the write source of truth in Phase 1. Restore drill environments are isolated, non-production, India-only environments. They may read restored copies and write synthetic fixture results, but they must not write customer-impacting production state, send customer notifications, capture/refund payments, mutate providers, or update support-visible production records.

| Domain | Source of truth | Write path | Read path | Failure behavior |
|---|---|---|---|---|
| Owner roster and escalation | Approved DR owner roster referenced by `dr_owner_assignment.person_ref`, `escalation_ref`, and `pager_route_ref` | Owner assignment API or V2-023 launch-owner import; every role must sign | Evidence bundle detail, V2-023 launch gate, alert router | Missing or stale owner data blocks scheduling, sealing, launch evaluation, and risk acceptance |
| Named launch decision authority | `dr_launch_exception_acceptance.owner_person_ref` tied to the approved owner roster | V2-023 launch owner creates or rejects exception | V2-023 gate and evidence bundle read API | Missing authority blocks dependency exceptions and reduced-scope launch |
| Provider-region and India placement | `dr_provider_region_policy` plus approved provider-region registry | Security/privacy/platform owner approves per provider/service/region | Backup verifier, object sampler, restore runner, warm standby guards | `unknown`, `unapproved`, expired, or non-India customer-path status blocks evidence sealing and production use |
| Object class registry | V2-029 object class registry, copied by ID into `dr_object_class_recovery_policy` | V2-029 owner publishes classes; DR records recovery policy per class | Object sampler, evidence bundle, V2-023 | Missing class policy blocks object proof and evidence sealing for that class |
| Backup proof | `dr_backup_manifest` from backup jobs and provider-neutral backup proof records | Backup verifier writes signed manifest and chain proof | Restore runner, evidence API, V2-023 | Missing base backup, WAL/equivalent continuity, checksum/provider proof, or retention proof fails the check |
| Evidence freshness | `dr_evidence_freshness_policy` in this spec and persisted per bundle | System calculates on creation, seal, daily expiry, and V2-023 read | Evidence APIs, alerts, dashboards | Evidence older than 7 days, tied to a prior release candidate, or invalidated by owner/runbook/dependency change becomes `expired` |
| Evidence storage and retention | Pre-V2-052 redacted artifact store plus `dr_evidence_bundle` metadata; V2-052 after acceptance | Evidence seal API writes redacted manifest and content hash | Evidence API and V2-023 | Before V2-052, evidence integrity is `redacted_artifact_only`, not immutable production evidence |
| Feature flag state | V2-048 flag registry once accepted; local disabled defaults before acceptance | Release owner changes flags with step-up and audit | DR status API, startup guard, alerting | Any warm standby flag enabled before gates triggers critical alert, audit event, and automatic customer-traffic denial |
| Analytics/events | V2-051 outbox once accepted; local event schema below before acceptance | DR APIs/jobs produce events | V2-023, observability, audit/evidence consumers | Missing schema registration blocks production analytics pass but not local contract tests |

## Roles, permissions, and approvals

| Actor | Responsibilities | Required source-of-truth fields |
|---|---|---|
| SRE lead | Owns backup verification, restore drills, runbooks, evidence bundle creation, remediation tracking, and safe-disable execution | `person_ref`, `escalation_ref`, `pager_route_ref`, `signature_ref` |
| Incident commander | Owns drill declaration, incident severity, pass/fail decision, allowed risk acceptance, and post-drill review | `person_ref`, `incident_authority_ref`, `pager_route_ref`, `signature_ref` |
| Security owner | Reviews secrets handling, redaction failures, provider-region policy, and restricted evidence access | `person_ref`, `security_review_ref`, `signature_ref` |
| Privacy/DPO owner | Reviews India-only data placement, DPDP-sensitive evidence, PII redaction, and notification references | `person_ref`, `privacy_review_ref`, `signature_ref` |
| Release/mobile owner | Reviews stable hostnames, mobile degraded smoke, force-upgrade behavior, and release evidence links | `person_ref`, `release_ref`, `signature_ref` |
| Payments owner | Reviews payment replay evidence and reconciliation output after V2-012 acceptance | `person_ref`, `payments_review_ref`, `signature_ref` |
| Platform admin/auditor | Reads DR status and evidence according to capability and audit constraints | `person_ref`, `audit_scope_ref` |
| V2-023 launch owner | Consumes sealed evidence, accepts or rejects dependency exceptions, and blocks launch on stale/failed evidence | `person_ref`, `launch_window_ref`, `signature_ref` |

### Permission matrix

| Action | Capability | Allowed actors | Denied actors | Step-up / approval |
|---|---|---|---|---|
| View DR status | `dr.status.read` | SRE, release, security, privacy, incident commander, auditor | Customer, picker, rider, ordinary tenant operator | No step-up unless incident evidence is included |
| View evidence bundle | `dr.evidence.read` | SRE, security, privacy, release, payments for payment sections, auditor | Customer, picker, rider, tenant operator unless a tenant-safe view is separately approved | Step-up for incident evidence |
| Create evidence bundle | `dr.drill.run` | SRE lead or delegated SRE | Support-only, tenant users | Step-up required |
| Start restore drill | `dr.drill.run` | SRE lead or delegated SRE | Support-only, tenant users | Step-up required |
| Seal evidence bundle | `dr.evidence.seal` | SRE lead plus security/privacy reviewer | Single actor, missing reviewer, support-only, tenant users | Two-role review; cannot be same `person_ref` |
| Assign or change owner | `dr.owner.assign` | SRE lead plus role owner | SRE alone for security/privacy/payment roles, tenant users | Step-up and signature from affected role |
| Accept backup-only object RPO | `dr.rpo.accept_risk` | Incident commander plus privacy owner | SRE alone, release alone | Step-up, reason, expiry, customer impact |
| Accept dependency-blocked launch exception | `dr.launch_exception.accept` | V2-023 launch owner plus affected domain owner | Single actor, missing expiry, missing reduced-scope criteria | Step-up, signed exception artifact, expiry no later than launch window end |
| Disable drill scheduling | `dr.ops.disable` | SRE lead or incident commander | Support-only, tenant users | Step-up, audit event, support/comms notification |
| Declare production failover | `dr.failover.declare` | Future incident commander or SRE lead | All Phase 1 actors without approved production incident role | Deferred and disabled |
| Promote standby | `dr.failover.promote` | Future SRE lead plus second approver | Same actor twice, tenant users, support-only | Deferred, fresh step-up, two-person approval |
| Execute failback | `dr.failback.execute` | Future SRE lead plus second approver | Same actor twice, tenant users | Deferred, fresh step-up, two-person approval |

Owner changes after sealing invalidate unconsumed evidence unless the incoming owner countersigns the existing bundle, confirms the same runbook and escalation route, and signs within 24 hours. If the runbook, pager route, provider-region policy, or release candidate changes, the bundle expires and must be rerun.

## RTO/RPO policy

Clock source is UTC from the platform monotonic job clock plus persisted database timestamps. RTO starts when the restore drill run enters `running` or when a future incident enters `incident_declared`, whichever applies. RTO stops when all required smoke checks for the component are `passed`. RPO is the difference between the drill `target_timestamp` and the newest durable source record restored for that component, calculated per component; `max_rpo_seconds` is the maximum component value in the drill.

| Capability | Pilot RTO | Pilot RPO | Measurement rule |
|---|---:|---:|---|
| Storefront API and Bridge restore from backups | 4 hours | 15 minutes for Postgres PITR or approved equivalent chain | Restore database to target timestamp and pass API smoke |
| Object storage access | 4 hours | 15 minutes if replicated; 24 hours if backup-only with accepted risk | Sample each required object class and prove encrypted read |
| Payment webhook recovery | 4 hours | No duplicate side effects | Fixture replay proves duplicate and delayed events are idempotent; production pass requires V2-012 |
| ERP invoice/writeback path | 8 hours | 1 hour if ERP backup/binlog equivalent exists | Invoice-pending status is acceptable if support/comms notes are linked |
| Search | 8 hours | No RPO target | Search is rebuildable and not checkout authority |

Post-MVP warm standby target remains 30 minute RTO and 5 minute RPO for tier-1 platform rows, but only after full warm standby gates pass.

## Evidence freshness and stale policy

- A pilot launch bundle is current only for 7 calendar days from `sealed_at`.
- Evidence expires immediately when `release_candidate_ref`, `runbook_ref`, `provider_region_policy_hash`, `object_class_policy_hash`, `owner_table_hash`, or dependency acceptance snapshot changes.
- A failed required check cannot be overridden except by an allowed dependency exception listed in this spec; ordinary failed restore, redaction, region, flag, owner, or smoke checks cannot be launch-passed.
- `dr-evidence-expiry-checker` runs daily and before every V2-023 read. V2-023 must reject a bundle if its own read detects expiry even if the daily job has not run.

## Object class recovery policy

The exact object class inventory is owned by V2-029. V2-054 requires each class used by customer-path or launch-critical data to have a `dr_object_class_recovery_policy` row.

| Field | Requirement |
|---|---|
| `object_class_id` | Must match V2-029 class ID. |
| `recovery_mode` | `replicated`, `backup_only`, or `not_required_for_launch`. |
| `sample_strategy` | For each launch-critical class: newest object, oldest retained object, and one deterministic random object using seed `bundle_id:object_class_id`; if fewer than three exist, sample all. |
| `encryption_read_required` | `true` for encrypted classes; restored object must be readable with approved restore key policy. |
| `rpo_seconds` | `900` for replicated launch-critical classes; `86400` only with backup-only accepted risk. |
| `owner_person_ref` | Required before evidence sealing. |

## Data model

### New platform tables

| Entity | Required fields | Constraints |
|---|---|---|
| `dr_backup_manifest` | `id`, `environment`, `component`, `backup_set_id`, `database_cluster_ref`, `source_region_label`, `country_code`, `target_timestamp`, `base_backup_ref`, `wal_chain_ref`, `wal_start_timestamp`, `wal_end_timestamp`, `object_class_id`, `checksum_ref`, `provider_proof_ref`, `retention_class`, `manifest_hash`, `created_at`, `created_by` | No secrets or raw PII. `country_code` must be approved for customer-path data. Logical dumps do not satisfy PITR RPO unless the component has no PITR target. |
| `dr_restore_drill_run` | `id`, `bundle_id`, `drill_type`, `scope`, `state`, `environment`, `target_timestamp`, `started_at`, `ended_at`, `rto_seconds`, `max_rpo_seconds`, `fixture_set_id`, `created_by`, `incident_commander_id`, `remediation_ticket_uri` | Production drill type is disabled until full gates pass. |
| `dr_restore_check` | `id`, `drill_run_id`, `check_key`, `component`, `status`, `started_at`, `ended_at`, `measurement_value`, `evidence_uri`, `failure_code`, `failure_detail_redacted`, `synthetic_data` | Required check keys cannot be sealed while missing or failed. |
| `dr_evidence_bundle` | `id`, `state`, `integrity_level`, `release_candidate_ref`, `runbook_ref`, `owner_table_hash`, `provider_region_policy_hash`, `object_class_policy_hash`, `dependency_snapshot_hash`, `created_at`, `sealed_at`, `sealed_by`, `redaction_status`, `retention_policy_ref`, `v2_023_gate_ref`, `expires_at` | `sealed_redacted_artifact` requires redaction pass and required checks pass or allowed dependency exception. `immutable_production` requires V2-052. |
| `dr_owner_assignment` | `id`, `bundle_id`, `role`, `person_ref`, `escalation_ref`, `pager_route_ref`, `signed_at`, `signature_ref`, `expires_at` | Role names alone are insufficient. Actual person and escalation refs are required before sealing. |
| `dr_component_recovery_target` | `id`, `component`, `rto_seconds`, `rpo_seconds`, `rpo_basis`, `owner_role`, `phase`, `approved_by`, `approved_at` | Defaults from this spec are used until owner-approved changes are recorded. |
| `dr_provider_region_policy` | `id`, `provider`, `service`, `region_code`, `country_code`, `data_class_allowed`, `customer_path_allowed`, `status`, `verified_at`, `source_uri`, `approval_ticket_uri`, `owner_id`, `expires_at` | `unknown`, `expired`, or `unapproved` blocks provider-specific production use and evidence sealing. |
| `dr_object_class_recovery_policy` | `id`, `object_class_id`, `recovery_mode`, `sample_strategy`, `rpo_seconds`, `encryption_read_required`, `owner_person_ref`, `policy_hash`, `approved_at` | Required for every launch-critical V2-029 object class. |
| `dr_launch_exception_acceptance` | `id`, `bundle_id`, `dependency_spec_id`, `blocked_check_key`, `owner_person_ref`, `affected_domain_owner_ref`, `reduced_scope_criteria`, `customer_impact_statement`, `support_comms_ref`, `expires_at`, `signature_ref` | Allowed only for V2-012 payment production pass or V2-052 immutable evidence pass. Cannot override restore, region, redaction, owner, or warm standby failures. |
| `dr_dependency_acceptance_snapshot` | `id`, `spec_id`, `accepted_status`, `version_ref`, `accepted_at`, `accepted_by_person_ref`, `evidence_uri`, `expires_at` | Missing snapshot means `not_verified_under_scope`. |

### Existing table integration

| Existing entity | Required integration |
|---|---|
| `outbox_event` | Restore smoke and future DR replay use V2-051 schema versions and replay controls. |
| `idempotency_record` | Smoke proves V2-004 replay returns the original result only when the server canonical `request_hash` matches; key reuse conflicts fail closed. |
| `provider_event_ledger` | Payment replay production evidence is blocked until V2-012 owns this table and reconciliation contract. |
| `audit_log` | DR evidence access, seal, owner assignment, exception acceptance, flag violation, and gate evaluation write safe audit events after V2-052 acceptance. Before V2-052, write redacted artifact audit rows only. |
| upload/object metadata tables | Object restore proof links to V2-029 object classes, encryption, and retention behavior. |

## API contract

All routes use V2-050 namespace rules, stable error envelopes, idempotency keys for mutations, capability checks, redacted evidence responses, UTC timestamps, and generated client metadata where applicable. Mutations require opaque `Idempotency-Key`; V2-004 shared `idempotency_record` stores and replays completed HTTP responses by `(tenant_id, scope, key)` and server canonical `request_hash`. Key reuse with a non-matching canonical hash returns HTTP 409 with V2-004 `idempotency.key_reuse`; DR APIs must not alias this conflict into a DR-scoped problem code.

### Common response and error envelope

```json
{
  "data": {},
  "meta": {
    "request_id": "req_...",
    "schema_version": "dr.v1"
  }
}
```

```json
{
  "error": {
    "code": "dr.region_policy_unapproved",
    "message": "Redacted operator-safe message",
    "request_id": "req_...",
    "details": {
      "field": "provider_region_policy_id",
      "evidence_uri": "redacted://..."
    }
  }
}
```

### Routes

| Method | Path | Capability | Request schema | Success response | Error behavior | Privacy |
|---|---|---|---|---|---|---|
| GET | `/internal/dr/status` | `dr.status.read` | Query: none | 200 `DrStatusResponse` | 403 if missing capability | No raw PII, secrets, provider credentials, or internal region details in customer-visible clients |
| GET | `/admin/dr/evidence-bundles` | `dr.evidence.read` | Query: `state`, `release_candidate_ref`, `page_size` max 100, `cursor` | 200 `PaginatedEvidenceBundles` | 400 invalid filter, 403 missing capability | Redacted metadata only |
| POST | `/admin/dr/evidence-bundles` | `dr.drill.run` | `CreateEvidenceBundleRequest` | 201 `EvidenceBundleDetail` | 400 invalid owners, 403 denied, 409 missing source-of-truth | No raw evidence body |
| GET | `/admin/dr/evidence-bundles/{id}` | `dr.evidence.read` | Path `id` | 200 `EvidenceBundleDetail` | 404 unknown, 403 denied | Redacted evidence and secure refs only |
| POST | `/admin/dr/evidence-bundles/{id}/seal` | `dr.evidence.seal` | `SealEvidenceBundleRequest` | 200 `EvidenceBundleDetail` | 409 stale, failed check, missing owner, redaction failed, V2-052 immutable blocked | Redaction report only |
| POST | `/admin/dr/restore-drills` | `dr.drill.run` | `CreateRestoreDrillRequest` | 202 `RestoreDrillRun` | 409 missing owner, stale bundle, unapproved region | Isolated environment only |
| GET | `/admin/dr/restore-drills/{id}` | `dr.evidence.read` | Path `id` | 200 `RestoreDrillRun` | 404 unknown, 403 denied | Redacted failure detail |
| POST | `/admin/dr/backup-verifications` | `dr.drill.run` | `BackupVerificationRequest` | 202 `RestoreCheckResult` | 409 incomplete chain or unapproved region | Provider proof by secure ref |
| POST | `/admin/dr/payment-replay-drills` | `dr.drill.run` | `PaymentReplayDrillRequest` | 202 `RestoreCheckResult` | 409 production ledger unavailable or production provider writes attempted | Synthetic events excluded from analytics, settlement, and support views |
| POST | `/admin/dr/mobile-degraded-smokes` | `dr.drill.run` | `MobileDegradedSmokeRequest` | 202 `RestoreCheckResult` | 409 V2-050 not accepted or smoke failed | No internal region names in mobile response |
| POST | `/admin/dr/failover/*` | `dr.failover.*` | Deferred route body | 409 `dr.warm_standby_disabled` in Phase 1 | Always denied until full gates pass | No customer traffic movement |
| POST | `/admin/dr/failback/*` | `dr.failback.*` | Deferred route body | 409 `dr.warm_standby_disabled` in Phase 1 | Always denied until full gates pass | No customer traffic movement |

### API schemas

```json
{
  "DrStatusResponse": {
    "spec_id": "V2-054",
    "phase_1_contract_status": "gated",
    "production_enablement_status": "disabled",
    "warm_standby_status": "deferred",
    "latest_bundle": {
      "id": "drb_...",
      "state": "sealed_redacted_artifact",
      "integrity_level": "redacted_artifact_only",
      "sealed_at": "2026-06-15T00:00:00Z",
      "expires_at": "2026-06-22T00:00:00Z"
    },
    "flags": {
      "dr.warm_standby_enabled": false,
      "dr.failover_promotions_enabled": false,
      "dr.allow_hyderabad_customer_traffic": false,
      "dr.failback_enabled": false,
      "dr.ai_region_fallback_enabled": false
    },
    "dependency_gates": [
      {"spec_id": "V2-012", "accepted_status": "blocked_dependency"}
    ],
    "blocking_decisions": ["BD-054-001", "BD-054-002"]
  }
}
```

```json
{
  "CreateEvidenceBundleRequest": {
    "release_candidate_ref": "rel_...",
    "runbook_ref": "RUNBOOK-DR-054-PILOT-RESTORE",
    "v2_023_gate_ref": "launch_gate_...",
    "owner_assignments": [
      {
        "role": "sre_lead",
        "person_ref": "person_...",
        "escalation_ref": "esc_...",
        "pager_route_ref": "pager_...",
        "signature_ref": "sig_..."
      }
    ]
  },
  "SealEvidenceBundleRequest": {
    "reviewer_signoffs": [
      {"role": "security_owner", "person_ref": "person_...", "signature_ref": "sig_..."},
      {"role": "privacy_owner", "person_ref": "person_...", "signature_ref": "sig_..."}
    ],
    "redaction_report_uri": "redacted://...",
    "requested_integrity_level": "redacted_artifact_only"
  }
}
```

```json
{
  "CreateRestoreDrillRequest": {
    "bundle_id": "drb_...",
    "drill_type": "pilot_isolated_restore",
    "scope": ["postgres", "objects", "api_smoke", "mobile_smoke"],
    "target_timestamp": "2026-06-15T00:00:00Z",
    "backup_set_id": "backup_...",
    "isolated_environment_ref": "env_india_isolated_...",
    "fixture_set_id": "DR-FIXSET-054-PILOT-001"
  },
  "BackupVerificationRequest": {
    "bundle_id": "drb_...",
    "component": "postgres",
    "backup_set_id": "backup_...",
    "base_backup_ref": "secure://...",
    "wal_chain_ref": "secure://...",
    "wal_start_timestamp": "2026-06-14T23:45:00Z",
    "wal_end_timestamp": "2026-06-15T00:00:00Z",
    "checksum_ref": "secure://...",
    "provider_region_policy_id": "drprp_..."
  }
}
```

```json
{
  "PaymentReplayDrillRequest": {
    "bundle_id": "drb_...",
    "fixture_set_id": "DR-PAY-FIX-054-001",
    "events": ["payment.authorized.duplicate", "payment.authorized.delayed"],
    "allow_production_provider_writes": false,
    "allow_settlement_mutation": false,
    "synthetic_data": true
  },
  "MobileDegradedSmokeRequest": {
    "bundle_id": "drb_...",
    "release_candidate_ref": "rel_...",
    "fixture_set_id": "DR-MOB-FIX-054-001",
    "required_checks": ["stable_hostname", "offline_state", "safe_retry", "no_region_name_leak"]
  }
}
```

### V2-023 consumption shape

V2-023 reads `GET /admin/dr/evidence-bundles/{id}` and evaluates this reduced shape:

```json
{
  "bundle_id": "drb_...",
  "state": "sealed_redacted_artifact",
  "integrity_level": "redacted_artifact_only",
  "release_candidate_ref": "rel_...",
  "sealed_at": "2026-06-15T00:00:00Z",
  "expires_at": "2026-06-22T00:00:00Z",
  "required_checks": [
    {"check_key": "backup_chain", "status": "passed"},
    {"check_key": "payment_replay_production", "status": "blocked_dependency", "exception_id": "drex_..."}
  ],
  "owners": [
    {"role": "sre_lead", "person_ref": "person_...", "signed_at": "2026-06-15T00:00:00Z"}
  ],
  "launch_gate_result": "pass_with_explicit_dependency_exception"
}
```

V2-023 must reject the bundle unless `state` is `sealed_redacted_artifact` or `immutable_production`, `expires_at` is in the future, every required owner is signed, every non-deferrable check is `passed`, and every `blocked_dependency` has a valid `dr_launch_exception_acceptance`.

### Stable error mapping

| Code | HTTP | When returned |
|---|---:|---|
| `dr.dependency_blocked` | 409 | Required dependency snapshot is absent or blocked |
| `dr.restore_failed` | 409 | Restore drill failed |
| `dr.backup_chain_incomplete` | 409 | WAL/equivalent continuity, checksum, or provider proof is incomplete |
| `dr.object_class_unverified` | 409 | Required object class proof missing or failed |
| `dr.region_policy_unapproved` | 409 | Provider-region policy is missing, expired, unapproved, or non-India for customer-path data |
| `dr.redaction_failed` | 409 | Secret/PII classifier or reviewer failed |
| `dr.evidence_stale` | 409 | Evidence is older than policy or tied to stale release/source-of-truth hashes |
| `dr.owner_missing` | 409 | Required named owner, escalation, pager, or signature is missing |
| `dr.payment_ledger_unavailable` | 409 | V2-012 production ledger not accepted |
| `dr.mobile_smoke_failed` | 409 | Mobile degraded-state smoke failed |
| `dr.warm_standby_disabled` | 409 | Deferred failover/failback route called before full gates |
| `idempotency.key_reuse` | 409 | V2-004 key reuse with a non-matching server canonical `request_hash`; returned without a DR-scoped alias |
| `auth.capability_denied` | 403 | Caller lacks capability |

## Events and analytics

All events are produced by V2-054 APIs/jobs, owned by the SRE lead, registered through V2-051 before production analytics pass, and must exclude raw PII, secrets, provider credentials, raw payment payloads, and internal region details in customer-visible sinks. Synthetic fixture events set `synthetic_data=true`, `customer_impacting=false`, and `exclude_from_settlement=true`.

| Event | Producer | Consumers | Payload fields | Error/retry | Privacy |
|---|---|---|---|---|---|
| `dr.evidence_bundle.created.v1` | Evidence bundle API | V2-023, audit, dashboard | `bundle_id`, `release_candidate_ref`, `created_by`, `owner_table_hash`, `runbook_ref`, `synthetic_data=false` | Outbox retry with idempotent `bundle_id` | No raw evidence |
| `dr.owner_assignment.signed.v1` | Owner assignment API | V2-023, audit | `bundle_id`, `role`, `person_ref`, `signed_at`, `signature_ref` | Retry until V2-051 ack | Person refs only |
| `dr.restore_drill.completed.v1` | Restore drill runner | Dashboard, V2-023 | `drill_run_id`, `bundle_id`, `state`, `rto_seconds`, `max_rpo_seconds`, `failed_check_keys`, `fixture_set_id` | Retry; duplicate keyed by `drill_run_id` | Redacted failure codes |
| `dr.evidence_bundle.seal_attempted.v1` | Seal API | Audit, dashboard | `bundle_id`, `attempted_by`, `result`, `redaction_status`, `integrity_level`, `blocking_codes` | Retry; duplicate keyed by seal attempt ID | No secret samples |
| `dr.dependency_block.accepted.v1` | Launch exception API | V2-023, audit, support | `bundle_id`, `dependency_spec_id`, `owner_person_ref`, `expires_at`, `reduced_scope_criteria`, `customer_impact_statement` | Retry; duplicate keyed by exception ID | Operator-only |
| `dr.launch_gate.evaluated.v1` | V2-023 read adapter | Audit, dashboard | `bundle_id`, `launch_window_ref`, `result`, `blocking_codes`, `accepted_exception_ids` | Retry; V2-023 owns final result | Redacted |
| `dr.feature_flag_violation.detected.v1` | Startup/runtime guard | SRE alert, audit, support | `flag_key`, `observed_value`, `environment`, `blocked_action`, `detected_at` | P1 alert and outbox retry | No customer PII |

Analytics dashboards must aggregate by `environment`, `component`, `check_key`, `release_candidate_ref`, `object_class_id`, `dependency_spec_id`, `region_policy_status`, `synthetic_data`, and `customer_impacting`. Merchant/customer-facing analytics must never include DR fixture data.

## State machines

### Pilot evidence bundle

| State | Allowed next states | Entry criteria | Exit guard |
|---|---|---|---|
| `draft` | `scheduled`, `cancelled` | Bundle created with release/evidence references | Required owner roles imported by role and person ref |
| `scheduled` | `running`, `cancelled`, `expired` | Owner roster, runbook, provider-region policy, object class policy, and dependency snapshot hashes recorded | Restore runner can allocate isolated India environment |
| `running` | `checks_passed`, `remediation_required`, `expired` | Restore and smoke jobs execute | Every required check has terminal result |
| `remediation_required` | `scheduled`, `expired` | One or more required checks failed or are stale | Remediation ticket linked and repeat drill scheduled |
| `checks_passed` | `redaction_review`, `expired` | Required checks pass or allowed dependency-gated checks are explicitly marked blocked | Redaction report created |
| `redaction_review` | `sealed_redacted_artifact`, `remediation_required`, `expired` | Security/privacy reviewers inspect redacted evidence and classifier output | Two-role signoff, no forbidden fields |
| `sealed_redacted_artifact` | `consumed_by_v2_023`, `expired`, `immutable_production` | Pre-V2-052 seal with content hash, artifact refs, owners, and expiry | V2-023 consumes before expiry; V2-052 accepted for immutable upgrade |
| `immutable_production` | `consumed_by_v2_023`, `expired` | V2-052 accepted and immutable retention proof linked | V2-023 consumes before expiry |
| `consumed_by_v2_023` | `expired` | V2-023 linked launch evaluation | Daily expiry or source-of-truth hash change |
| `expired` | none | Evidence age exceeds policy or release/source-of-truth hash changes | None |

`sealed_redacted_artifact` is not immutable production evidence. It is a pre-V2-052 redacted artifact seal that may support only a reduced-scope launch decision with explicit V2-023 acceptance.

### Full warm standby failover/failback

Full warm standby remains disabled. The future state machine is defined only to prevent ambiguity:

`disabled` -> `normal_primary` -> `incident_declared` -> `approval_pending` -> `primary_write_fenced` -> `standby_validating` -> `standby_validated` -> `standby_promoted` -> `failback_preparing` -> `primary_restored` -> `closed`.

| Transition | Required permission and approval | Phase 1 behavior |
|---|---|---|
| `disabled` to `normal_primary` | Full warm standby gates, V2-048 flag approval, provider registry approval | Forbidden; route returns `dr.warm_standby_disabled` |
| `incident_declared` to `approval_pending` | Incident commander plus SRE lead | Forbidden |
| `approval_pending` to `primary_write_fenced` | Two-person step-up under V2-026 | Forbidden |
| `standby_validating` to `standby_promoted` | SRE lead plus second approver, RPO/RTO checks pass | Forbidden |
| `standby_promoted` to `failback_preparing` | Incident commander and data consistency review | Forbidden |
| `failback_preparing` to `primary_restored` | Failback runbook, reconciliation, and approval | Forbidden |

Automatic promotion from health checks alone is never allowed.

## Background jobs

| Job | Trigger | Behavior | Phase |
|---|---|---|---|
| `dr-backup-chain-verifier` | Scheduled and before restore drill | Verifies manifest completeness, target timestamp coverage, checksum/provider proof, and missing WAL/equivalent segments | Phase 1 |
| `dr-restore-drill-runner` | Restore drill start | Restores database and required services into an isolated Indian environment and records timings | Phase 1 |
| `dr-object-restore-sampler` | Drill start and scheduled sample | Restores or samples object classes and records class-level proof | Phase 1 |
| `dr-smoke-runner` | Restore drill environment ready | Runs health, readiness, tenant read, fixture mutation, denied permission, idempotent replay, object read, alert proof, dashboard proof, and degraded search checks | Phase 1 |
| `dr-payment-replay-smoke` | Payment replay drill | Runs duplicate and delayed payment fixtures; production pass requires V2-012 | Phase 1 gated adapter |
| `dr-mobile-degraded-smoke` | Drill or release candidate | Records stable-hostname, outage, stale/offline, safe-action, and no-region-leak checks | Phase 1 gated adapter |
| `dr-evidence-expiry-checker` | Daily and before V2-023 read | Marks evidence stale when age, release ref, owner, runbook, dependency, provider-region, or required checks no longer satisfy policy | Phase 1 |
| `dr-flag-guard` | Startup and flag change | Denies warm standby customer traffic in Phase 1 and emits critical alert on accidental enablement | Phase 1 |
| `dr-replication-monitor` | Standby enabled | Monitors replication lag for warm standby | Deferred |
| `dr-failover-orchestrator` | Declared incident | Handles production promotion steps | Deferred |
| `dr-failback-orchestrator` | Failback approval | Handles controlled failback | Deferred |

## Deterministic DR verification matrix

| Verification | Inputs | Pass threshold | Evidence artifact | Metric/alert |
|---|---|---|---|---|
| Backup chain | `dr_backup_manifest`, base backup ref, WAL/equivalent range, checksum/provider proof, target timestamp | Base backup exists, WAL/equivalent covers target timestamp through target plus RPO window, checksum/provider proof verifies, retention class active | `backup_chain_verification.json` with manifest hash and command output refs | `dr_backup_chain_gap_total{component}`; P1 if gap on pilot production data |
| Restore drill | `CreateRestoreDrillRequest`, isolated India env, backup set | Restore reaches smoke-ready state within component RTO | `restore_drill_run.json` with start/end times and env ref | `dr_restore_drill_duration_seconds{component}`; P1 if no successful drill in 7 days before launch |
| RTO/RPO | Drill timestamps, restored source timestamps, component targets | `rto_seconds <= target`; `max_rpo_seconds <= target` unless allowed backup-only object exception | `rto_rpo_measurement.json` | `dr_rpo_breach_total{component}` |
| Object proof | V2-029 class policy, sampled objects, encryption policy | Required samples restored/readable; encrypted objects read with approved restore key; missing class fails | `object_restore_samples.json` | `dr_object_restore_failures_total{object_class_id}`; P2 if missing |
| India placement | `dr_provider_region_policy`, restore env metadata, backup/object refs | Every customer-path service has approved India country code and unexpired policy | `region_policy_attestation.json` | P1 `dr.region_policy_unapproved` |
| Smoke fixtures | `DR-FIXSET-054-PILOT-001` | Health, readiness, tenant read, fixture mutation, denied permission, idempotent replay, object read, search degraded, alert proof, dashboard proof pass | `smoke_results.json` | `dr_restore_drill_failures_total{check_key}` |
| Payment replay | `DR-PAY-FIX-054-001`, V2-012 snapshot | Duplicate and delayed fixtures create no duplicate side effects; production pass only after V2-012 accepted | `payment_replay_results.json` | `dr_payment_replay_smoke_success{dependency_status}` |
| Mobile degraded smoke | `DR-MOB-FIX-054-001`, V2-050 snapshot | Stable hostname, offline/stale UI, safe retry/no destructive action, no internal region leak | `mobile_degraded_results.json` | `dr_mobile_compat_smoke_success{release_candidate_ref}` |
| Redaction | Evidence corpus, forbidden-field classifier, reviewer signoff | No secrets, tokens, OTPs, keys, raw payment secrets, raw provider credentials, or unnecessary PII | `redaction_report.json` | `dr_evidence_redaction_failures_total{forbidden_type}`; P1 if secret/high-risk PII exposed |
| Feature flag guard | V2-048 or local disabled defaults | Warm standby flags false; startup and runtime guard deny customer traffic | `flag_guard_results.json` | P1 `dr.feature_flag_violation.detected.v1` |
| Alert/dashboard proof | Dashboard IDs, alert route refs, runbook refs | P1/P2 alerts route to approved pager route; dashboards link runbook/evidence/remediation | `alert_dashboard_proof.json` | `dr_alert_route_missing_total{severity}` |

### Fixture set

| Fixture ID | Purpose | Required assertions |
|---|---|---|
| `DR-FIX-001-tenant-read` | Tenant-scoped read from restored API | Correct tenant data visible; cross-tenant read denied |
| `DR-FIX-002-fixture-mutation` | Synthetic mutation in isolated env | Mutation succeeds only in isolated env and is labeled synthetic |
| `DR-FIX-003-denied-permission` | Capability denial | Missing capability returns 403 and writes audit/evidence event |
| `DR-FIX-004-idempotent-replay` | Duplicate request replay | Matching V2-004 canonical `request_hash` returns original result; key reuse mismatch returns 409 `idempotency.key_reuse` |
| `DR-FIX-005-object-read` | Object restore and encrypted read | Sampled object readable; missing key fails |
| `DR-FIX-006-alert-proof` | Alert routing | P1/P2 alerts route to owner pager refs |
| `DR-FIX-007-dashboard-proof` | Dashboard links | Dashboard links bundle, failed check, runbook, remediation ticket, dependency gates |
| `DR-PAY-FIX-054-001` | Duplicate and delayed payment replay | No production provider writes, notifications, settlement, analytics, or support-visible records |
| `DR-MOB-FIX-054-001` | Mobile degraded behavior | Stable hostname, stale/offline state, safe retry, no internal region leak |

## Pre-V2-052 evidence storage and sealing

Before V2-052 acceptance, V2-054 can create only `sealed_redacted_artifact` bundles.

| Requirement | Pre-V2-052 rule | After V2-052 acceptance |
|---|---|---|
| Storage | Redacted artifact store referenced by `evidence_uri`; raw logs and provider payloads remain in restricted systems by secure ID | V2-052 immutable evidence store |
| Integrity | Content hash, manifest hash, signer refs, and append-only metadata row | Immutable retention/legal hold proof |
| Retention | 90 days for redacted launch evidence unless V2-052 defines a stricter policy; failed evidence retained redacted for audit | V2-052 retention policy |
| Access | `dr.evidence.read` with step-up for incident evidence | V2-052 access and audit rules |
| Audit fallback | Redacted artifact access log and `dr.evidence_bundle.seal_attempted.v1`; no claim of immutable audit | V2-052 audit log |
| V2-023 behavior | May pass only with `integrity_level=redacted_artifact_only` and explicit launch exception for missing immutable production evidence | Can pass immutable production evidence if all checks pass |

If evidence leaks a secret, token, OTP, private key, raw payment secret, raw provider credential, or high-risk PII, the bundle moves to `remediation_required`, access is restricted, the security owner opens rotation/remediation, and no launch exception can override the redaction failure.

## Security and privacy

- Customer-path data and backups must remain in approved India locations.
- Evidence records must not contain secrets, bearer tokens, OTPs, private keys, raw payment secrets, raw provider credentials, or unnecessary PII.
- Raw logs and provider payloads are referenced by secure IDs, not embedded in evidence bundle summaries.
- Provider-region policy is data, not code comments; `unknown`, `expired`, or `unapproved` blocks production use.
- Restore drill environments must be isolated and must not send real customer notifications, payment captures, refunds, provider writes, or support-visible production records.
- Synthetic data must be labeled and excluded from production analytics, settlement, and customer support views.
- Evidence access must be audited after V2-052 is accepted; before that, evidence storage remains limited to redacted artifact outputs and redacted access logs.
- Mobile public config must not include secrets, provider-region internals, or internal region names.
- AI regional fallback has no active AI/RAG usage in this spec. The flag `dr.ai_region_fallback_enabled` remains false. Any future AI behavior must define task type, source of truth, tool/RAG/API boundary, permission checks, evals, refusal behavior, audit logs, and LLM security controls before enablement.

## Failure modes

| Failure | Expected behavior | Recovery |
|---|---|---|
| Backup chain missing WAL/equivalent segment | Drill fails with `dr.backup_chain_incomplete`; evidence cannot seal | Fix backup archiving and rerun drill |
| Restore exceeds pilot RTO | Evidence records failure and remediation owner | Tune restore process, reduce scope, or owner-approve target change outside this worker |
| Measured RPO exceeds target | Evidence fails unless an allowed backup-only object risk acceptance is recorded | Fix backup cadence or accept narrower launch scope |
| Object class lacks restore proof | Object check fails for that class | Add backup/restore proof or owner-approved backup-only RPO |
| Region policy cannot prove India-only data | Evidence cannot seal | Fix config/IaC or provider policy evidence |
| Payment replay fixture passes but V2-012 is not accepted | Payment evidence remains `blocked_dependency`, not production pass | Accept V2-012 and rerun payment replay or add valid reduced-scope exception |
| Evidence contains secrets or unnecessary PII | Redaction review fails, access is restricted, and launch exception is forbidden | Redact, rotate exposed secret if needed, and rerun review |
| Mobile degraded smoke fails | Launch evidence remains failing for app behavior | Fix stable hostname/offline handling via V2-050 and app specs |
| Owner changes after seal | Bundle expires unless incoming owner countersigns within 24 hours with unchanged runbook and pager route | Countersign or rerun evidence |
| Full standby flag accidentally enabled | Feature flag guard blocks customer traffic and records critical evidence failure | Disable flag, audit change, notify support/comms, and open incident if production was affected |

## UI/UX and support contract

This spec owns operational surfaces only.

- Admin DR status shows phase status, production enablement status, last successful restore drill, last failed drill, evidence bundle state, backup freshness, object proof status, owner readiness, dependency gates, and blocking decisions.
- Evidence bundle detail shows required checks, pass/fail state, measurements, owner person refs, escalation refs, redaction state, linked release candidate, dependency exceptions, and V2-023 gate status.
- Support view is read-only and redacted. It can see whether launch is blocked by DR evidence, current degraded operator note, and support/comms reference, but not raw logs, secrets, provider payloads, internal region details, or fixture records that look like customer records.
- Operator/customer-facing DR messaging is not owned here except generic degraded/offline states consumed from app specs.
- Expo apps must use stable hostnames and server-provided degraded state; they must not expose internal region names to customers.
- Full warm standby controls are hidden or disabled in Phase 1 production unless full gates pass.

## Monitoring, alerts, dashboards, and runbooks

### Metrics

| Metric | Labels | Owner | Threshold |
|---|---|---|---|
| `dr_backup_restore_last_success_timestamp` | `environment`, `component`, `release_candidate_ref` | SRE lead | P1 if missing/current bundle not sealed within 7 days before launch |
| `dr_last_drill_age_days` | `environment`, `component` | SRE lead | P1 at `>7` for launch candidate |
| `dr_restore_drill_duration_seconds` | `environment`, `component`, `drill_type` | SRE lead | P1 if exceeds component RTO during launch window |
| `dr_restore_drill_failures_total` | `component`, `check_key`, `failure_code` | SRE lead | P1 for backup/region/redaction/owner; P2 for object/mobile |
| `dr_backup_chain_gap_total` | `component`, `backup_set_id` | SRE lead | P1 if `>0` for pilot production data |
| `dr_object_restore_failures_total` | `object_class_id`, `recovery_mode` | SRE lead and V2-029 owner | P2 if `>0`; P1 if launch-critical class |
| `dr_evidence_redaction_failures_total` | `forbidden_type` | Security/privacy owners | P1 if `>0` for secret or high-risk PII |
| `dr_payment_replay_smoke_success` | `dependency_status`, `fixture_set_id` | Payments owner | P2 if fixture fails; `blocked_dependency` until V2-012 |
| `dr_mobile_compat_smoke_success` | `release_candidate_ref`, `fixture_set_id` | Release/mobile owner | P2 if false for launch candidate |
| `dr_dependency_blocked_total` | `spec_id`, `blocked_check_key` | V2-023 launch owner | P1 if no valid exception and launch window exists |
| `dr_alert_route_missing_total` | `severity`, `role` | SRE lead | P1 if P1 route missing |

Full standby metrics remain registered but deferred: `dr_active_region`, `dr_promotion_state`, `dr_replication_lag_seconds`, `dr_rpo_breach_total`, `dr_failover_rto_seconds`, `dr_object_replication_lag_seconds`, `dr_outbox_replay_lag_seconds`, `dr_webhook_reconciliation_lag_seconds`, `dr_search_reindex_lag_seconds`, `dr_secret_replica_age_seconds`, and `dr_dns_flip_duration_seconds`.

### Alerts

| Severity | Alert | Route | Remediation SLA |
|---|---|---|---|
| P1 | No successful restore drill inside 7-day evidence window for launch candidate | SRE lead pager and incident commander pager from owner roster | Triage in 15 minutes; rerun or block launch |
| P1 | Backup chain gap for pilot production data | SRE lead pager | Triage in 15 minutes; fix backup chain before sealing |
| P1 | Evidence redaction failure exposes secret or high-risk PII | Security owner pager and privacy owner pager | Restrict access immediately; rotation/remediation started in 30 minutes |
| P1 | Unapproved or non-India provider-region policy for customer-path data | Security/privacy owner pager | Block sealing; fix policy before launch |
| P1 | Warm standby flag enabled before gates | SRE lead, incident commander, release owner | Disable immediately; audit and incident review |
| P2 | Object class restore proof missing | SRE lead and V2-029 owner | Remediate before launch if launch-critical; otherwise next drill |
| P2 | Mobile degraded smoke failing for release candidate | Release/mobile owner | Fix before launch candidate is accepted |
| P2 | V2-054 evidence stale or not linked to current V2-023 launch window | SRE lead and V2-023 launch owner | Rerun or reject launch gate |

### Dashboards and runbooks

Required dashboard IDs:

- `DR-PILOT-EVIDENCE`: bundle state, freshness, required checks, owner readiness, dependency gates, V2-023 result.
- `DR-BACKUP-CHAIN`: backup manifests, WAL/equivalent coverage, checksum/provider proof, retention state.
- `DR-OBJECT-PROOF`: object class policy, sampled object results, encryption read failures.
- `DR-WARM-STANDBY-DEFERRED`: disabled flag state and any attempted failover/failback route calls.

Required runbook IDs:

- `RUNBOOK-DR-054-PILOT-RESTORE`: create bundle, schedule drill, run backup restore, collect smoke proof, remediate failures.
- `RUNBOOK-DR-054-REDACTION`: classifier run, reviewer checklist, forbidden field handling, secret rotation handoff.
- `RUNBOOK-DR-054-SAFE-DISABLE`: disable scheduling, preserve evidence, notify support/comms, verify flags.
- `RUNBOOK-DR-054-WARM-STANDBY-FUTURE`: deferred failover/failback steps; cannot be used for production until full gates pass.

Every dashboard must link to the relevant runbook, evidence bundle, failed check, remediation ticket, dependency snapshot, owner roster, and current alert route proof. Missing dashboard or runbook link fails the alert/dashboard proof check.

## Testing plan

| Test area | Required deterministic coverage |
|---|---|
| State machine | `draft` through `sealed_redacted_artifact`, expiry on release/source-of-truth hash change, blocked transition to `immutable_production` before V2-052, and forbidden warm standby transitions |
| Evidence freshness | 7-day pass/fail boundary, stale release candidate, owner change, runbook change, provider policy hash change, dependency snapshot change |
| Owner roster | Missing person ref, missing pager route, changed owner after seal, same actor attempting two-role seal, valid countersign within 24 hours |
| Backup proof | Missing base backup, missing WAL/equivalent segment, checksum/provider proof mismatch, logical dump rejected for PITR target, accepted non-PITR component |
| Object class | V2-029 class missing policy, deterministic three-sample selection, fewer-than-three sample all, encrypted object read failure |
| Region policy | Approved India policy pass, unknown policy fail, expired policy fail, non-India customer-path fail, provider-specific config blocked without registry |
| Smoke fixtures | Tenant read, cross-tenant denied read, synthetic mutation, denied permission, idempotent replay, object read, degraded search, alert proof, dashboard proof |
| Payment replay | Duplicate fixture no duplicate side effects, delayed fixture no duplicate side effects, production provider endpoint denied, settlement/analytics/support exclusion |
| Mobile degraded | Stable hostname, offline/stale UI, safe retry/no destructive action, no internal region leak |
| Redaction | Forbidden field corpus for tokens, OTPs, private keys, payment secrets, provider credentials, PII; redaction failure restricts access and forbids launch exception |
| API contract | Every route schema, status code, pagination, idempotency replay, idempotency body conflict, 403 denied permission, stable error envelope |
| Events/analytics | V2-051 payload schemas, producer/consumer ownership, synthetic dimensions, no raw PII/secrets, retry/idempotency keys |
| Rollout/rollback | Migration order, disabled default flags, accidental flag enablement guard, safe-disable audit/support notification, previous evidence remains readable |

Evidence tests must attach command output, fixture names, failure injection output, alert route proof, dashboard proof, and rollback/disable proof.

## Rollout plan

### Migration and backfill order

1. Create read-only enum/type definitions for DR states, check keys, dependency states, and integrity levels.
2. Create `dr_provider_region_policy`, `dr_component_recovery_target`, `dr_object_class_recovery_policy`, and `dr_dependency_acceptance_snapshot`.
3. Create `dr_evidence_bundle`, `dr_owner_assignment`, and `dr_launch_exception_acceptance`.
4. Create `dr_backup_manifest`, `dr_restore_drill_run`, and `dr_restore_check`.
5. Backfill only disabled defaults and recovery targets from this spec. Do not fabricate owner person refs, provider-region approvals, dependency acceptance snapshots, or object classes.
6. Deploy read APIs and contract tests with all warm standby flags false.
7. Deploy mutation APIs behind `dr.evidence_bundle_mutations_enabled=false` until owner roster, provider-region policy, and dependency snapshot gates exist.
8. Enable pilot drill scheduling only for isolated environments after tests and alert/dashboard proof pass.
9. Add payment replay adapter after V2-012 is accepted; until then, mark production payment evidence `blocked_dependency`.
10. Add immutable retention/sealed artifact adapter after V2-052 is accepted.

### Feature flags

| Flag | Default | Owner | Runtime guard |
|---|---|---|---|
| `dr.evidence_bundle_mutations_enabled` | false | SRE lead | Blocks create/seal mutations until source-of-truth gates exist |
| `dr.restore_drill_scheduling_enabled` | false | SRE lead | Allows only isolated India environments |
| `dr.warm_standby_enabled` | false | SRE lead and incident commander | Blocks standby routes and customer traffic |
| `dr.failover_promotions_enabled` | false | Incident commander | Blocks promotion route |
| `dr.allow_hyderabad_customer_traffic` | false | Incident commander and release owner | Hard deny in router/API guard |
| `dr.pause_primary_writes` | false | Incident commander | Deferred; cannot be enabled in Phase 1 |
| `dr.degraded_search_banner_enabled` | smoke/demo only | Release owner | No customer-facing claims beyond app contracts |
| `dr.invoice_pending_banner_enabled` | smoke/demo only | Release owner | No invoice state mutation beyond app contracts |
| `dr.mobile_dr_retry_policy_enabled` | false until V2-050 evidence | Release/mobile owner | Requires mobile degraded smoke |
| `dr.ai_region_fallback_enabled` | false | Security owner | No AI fallback in this spec |
| `dr.failback_enabled` | false | SRE lead and incident commander | Blocks failback route |

Startup and runtime guards must assert all warm standby flags are false in Phase 1. Any violation emits `dr.feature_flag_violation.detected.v1`, blocks customer traffic movement, writes audit/evidence, and pages P1.

### Rollback and safe disable

- Only actors with `dr.ops.disable` may disable drill scheduling.
- Safe disable sets `dr.restore_drill_scheduling_enabled=false` and `dr.evidence_bundle_mutations_enabled=false`; it does not delete evidence.
- Prior evidence remains readable through `dr.evidence.read` and is marked `expired` or `disabled_by_rollback` rather than deleted.
- Backup manifests and redacted failed evidence remain retained for audit.
- Support/comms receives `support_comms_ref` with operator-facing explanation, current launch impact, and next update owner.
- Rollback verification requires: flag state proof, API mutation denied proof, evidence read proof, audit/event proof, and support notification proof.
- Warm standby flags remain disabled.

## Production enablement gates

### Pilot launch gates

- V2-023 launch window exists.
- Current release candidate has a sealed V2-054 evidence bundle that is not older than 7 days.
- Required owner names, escalation refs, pager route refs, and signatures are recorded.
- Backup chain verification and restore drill pass within the evidence age.
- Object restore/replication proof passes by class.
- India-only placement check passes.
- Restored smoke passes required checks.
- Alert/dashboard proof passes.
- Support/comms reference exists for any reduced-scope launch.
- Payment replay is production-pass after V2-012, or `blocked_dependency` with valid launch exception and reduced-scope criteria.
- Evidence integrity is `immutable_production` after V2-052, or `redacted_artifact_only` with valid launch exception that explicitly states immutable production evidence is unavailable.
- No launch exception may override failed restore, failed redaction, failed India placement, missing owner, stale evidence, or warm standby enablement.

### Full warm standby gates

- OQ-006 answered and approved.
- Provider-region registry approved for all services.
- Monthly cost and drill cost approved.
- Paging coverage and incident escalation approved.
- Dual-region secrets/KMS approved and tested.
- DNS failover/failback runbook approved and tested.
- V2-026 step-up and two-person approval accepted for DR actions.
- V2-048 flags and kill switches accepted for DR controls.
- V2-049 cost guards accepted for standby and provider fallback spend.
- Non-production failover/failback drill passes.
- Controlled production synthetic drill passes.
- Incident commander signs full runbook.

## Acceptance criteria

- AC-054-001: The spec has one canonical header separating Phase 1 scope, production enablement status, and deferred warm standby status.
- AC-054-002: Phase 1 implementation contains no requirement for Hyderabad customer traffic.
- AC-054-003: Source-of-truth records exist for owner roster, launch authority, provider-region policy, object class recovery, backup proof, evidence freshness, retention, flags, events, and dependency snapshots.
- AC-054-004: Missing named owners, escalation refs, pager routes, provider-region approval, object class policy, or dependency snapshot blocks scheduling, sealing, or launch evaluation as specified.
- AC-054-005: Backup manifests record backup chain evidence, WAL/equivalent continuity, checksum/provider proof, retention class, region policy, and component recovery targets.
- AC-054-006: Restore drill evidence records start/end times, RTO, measured RPO, pass/fail checks, fixture IDs, alert/dashboard proof, and remediation owners.
- AC-054-007: RTO/RPO calculations use the clock source and start/stop boundaries defined in this spec.
- AC-054-008: Object restore or replication proof is recorded by V2-029 object class with deterministic sample strategy and encrypted read checks.
- AC-054-009: India-only data placement check blocks evidence sealing on failure.
- AC-054-010: Required smoke includes health, readiness, tenant read, fixture mutation, denied permission, idempotent replay, object read, degraded search, alert proof, dashboard proof, and mobile degraded behavior.
- AC-054-011: Payment replay production pass is impossible before V2-012 acceptance; any dependency-blocked launch requires a signed exception with reduced-scope criteria, customer impact, support/comms ref, and expiry.
- AC-054-012: Immutable production evidence pass is impossible before V2-052 acceptance; pre-V2-052 bundles are marked `sealed_redacted_artifact` with `integrity_level=redacted_artifact_only`.
- AC-054-013: V2-023 can consume the specified evidence shape and must reject stale, failed, unowned, unsealed, or improperly exceptioned evidence.
- AC-054-014: API contracts include request/response schemas, status codes, validation rules, pagination, idempotency behavior, authorization failure response, and stable errors.
- AC-054-015: V2-051 event contracts name producer, consumer, payload, retry/idempotency, ownership, and privacy constraints.
- AC-054-016: Metrics include labels, thresholds, dashboards, owners, alert routing, incident severity, support/debug flow, and remediation SLAs.
- AC-054-017: Rollout defines migration order, no-fabrication backfill behavior, flag defaults, runtime guards, rollback proof, safe-disable authority, audit/event proof, and support notification.
- AC-054-018: Tests cover source-of-truth gates, state machines, permissions, RTO/RPO, backup proof, object proof, region policy, redaction, API schemas, events, analytics, synthetic data exclusion, rollout, rollback, and disabled warm standby flags.
- AC-054-019: Warm standby, failover promotion, Hyderabad customer traffic, AI region fallback, primary write pause, and failback flags remain disabled by default and guarded at runtime.
- AC-054-020: Provider-specific region codes cannot be used while provider-region policy status is `unknown`, `expired`, or `unapproved`.
- AC-054-021: Blocked decisions are explicit and prevent production-ready or launch-ready claims until closed.

## BLOCKED DECISION

### BD-054-001: Owner roster, escalation contacts, pager routes, and launch authority

- Owner: V2-023 launch owner with SRE lead, incident commander, security owner, privacy/DPO owner, release/mobile owner, and payments owner.
- Required decision: Approve the source-of-truth system or file for named DR owners, escalation refs, pager route refs, incident authority refs, and launch exception authority.
- Engineering gate: Evidence bundle scheduling, sealing, V2-023 launch pass, dependency exception acceptance, safe-disable authority, and alert routing must remain blocked until this source of truth is populated with person refs and signatures.

### BD-054-002: Provider-region registry and India-approved location list

- Owner: Security owner, privacy/DPO owner, and platform/SRE owner.
- Required decision: Approve the provider-region registry path/system, required schema, India-approved provider/service/region list, verification cadence, expiry rule, and approval workflow for backup, object storage, restore environments, and future standby services.
- Engineering gate: Provider-specific config, IaC, backup/object evidence sealing, India placement pass, and warm standby work remain blocked while any provider/service/region policy is missing, expired, unknown, or unapproved.

### BD-054-003: V2-023 launch exception authority and reduced-scope launch rules

- Owner: V2-023 launch owner with affected domain owner.
- Required decision: Confirm who may accept a dependency-blocked launch, what customer impact language is required, what reduced-scope launch criteria are allowed, and how long exceptions may remain valid.
- Engineering gate: V2-023 must reject `blocked_dependency` evidence unless a signed `dr_launch_exception_acceptance` record exists and has not expired.

### BD-054-004: V2-052 immutable evidence retention and audit policy

- Owner: V2-052 audit/evidence owner with security and privacy owners.
- Required decision: Approve immutable evidence store, legal hold, access audit, retention duration, redaction policy, and production seal verification.
- Engineering gate: V2-054 must not claim immutable production evidence. Only `sealed_redacted_artifact` is available before this decision and V2-052 acceptance.

### BD-054-005: Dependency acceptance snapshot owner

- Owner: Release owner and V2-023 launch owner.
- Required decision: Define the authoritative snapshot used to prove acceptance state, version ref, evidence URI, approver, and expiry for V2-001, V2-004, V2-012, V2-023, V2-029, V2-050, V2-051, and V2-052.
- Engineering gate: Dependent checks must remain `not_verified_under_scope` or `blocked_dependency` until the snapshot exists.

### BD-054-006: Full warm standby production plan

- Owner: Incident commander, SRE lead, platform owner, finance/cost owner, security owner, privacy owner, release owner, and V2-023 launch owner.
- Required decision: Approve OQ-006, cost, staffing, paging, secrets/KMS, DNS, failover, failback, non-production drill, controlled production synthetic drill, and final runbook signoff.
- Engineering gate: Warm standby implementation, production promotion, failback, Hyderabad customer traffic, dual-region secrets, and production standby writes remain deferred and disabled.

## Definition of done

- The Phase 1 pilot DR evidence bundle contract is implementable only after the BLOCKED DECISION gates and dependency snapshots required for the chosen work are resolved.
- V2-023 launch evaluation fails closed when evidence is stale, failed, unowned, unsealed, missing source-of-truth inputs, or dependency-blocked without valid exception.
- Full warm standby remains explicitly gated/deferred and cannot be enabled by Phase 1 implementation.
- The spec does not claim production readiness while owner, registry, retention, dependency, launch exception, or warm standby decisions remain unresolved.
