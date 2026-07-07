spec_id: V2-023
title: V2-023: Pilot Launch Readiness Gates
contract_status: Blocked pending named launch owners and staffed-hour decisions
production_enablement_status: Gated / NO-GO
source_v2_spec: specs_v2/V2-023-pilot-launch-readiness-gates.md
worker_source: blocked_unblock_work/V2-023
generated_at: 2026-06-13

# V2-023: Pilot Launch Readiness Gates

source_spec: `specs_v2/V2-023-pilot-launch-readiness-gates.md`
source_hardening: `spec_hardening_work/V2-023/rewritten_spec.md`

## Status

Implementation contract status: **Blocked pending named launch owners and staffed-hour decisions**.

Production traffic readiness: **Gated / NO-GO** until every hard gate in the matrix is `PASSED`, every allowed waiver is unexpired and signed, and `EVIDENCE-001` records final go/no-go approval.

V2-023 remains a launch-gate contract, not approval to start production traffic. Implementation of the gate system must not be treated as production readiness while the `BLOCKED DECISION` items remain open.

Buildability default: engineers may implement runbook hooks, role aliases, smoke command placeholders, alert definitions, dashboards, rollback controls, and artifact manifests before named staffed rosters exist. Those defaults are implementation scaffolding only; `record_go_no_go`, first-tenant enablement, and production smoke must still fail closed until real rosters, staffed hours, environment URLs, smoke output, and rollback drill artifacts are attached to the frozen evidence bundle.

## Owner

Primary owner: Release Owner.

Required signers: Tech Lead, SRE Lead, Security Lead, Mobile Lead, Store Operations Lead, Support Lead, DPO or privacy owner, Finance/legal owner, and Founders.

## Summary

V2-023 is a gate spec, not a product CRUD spec. It defines the executable evidence matrix that must pass before a Phase 4 pilot tenant is enabled for production customer traffic.

Every gate row preserves these required fields: `gate_id`, `environment`, `owner`, `command_or_check`, `threshold`, `artifact_url_or_path`, `waiver_rule`, `expiry`, `go_no_go_status`, and `rollback_abort_rule`.

## Goals

- Block Phase 4 pilot entry until executable gate evidence is present.
- Keep gate-system implementation deterministic without claiming production readiness.
- Keep production traffic blocked until real evidence exists for app-store accounts, provider credentials, support staffing, payment/tax/legal approvals, and smoke results.
- Make every gate auditable, repeatable, owned, and reversible.
- Keep deferred features out of launch scope unless `SCOPE-001` reclassifies them with signed evidence.

## Non-Goals

- V2-023 does not introduce customer, operator, support, or admin product CRUD.
- V2-023 does not approve production launch.
- V2-023 does not satisfy app-store, payment, provider, legal, tax, privacy, support, security, or smoke evidence by assertion.
- V2-023 does not make deferred features launch scope by dependency leakage.

## Dependencies

Hard dependency evidence is evaluated by `DEP-001`. This spec does not verify the upstream specs by assertion; each upstream dependency remains `NO-GO` until `DEP-001` records fresh accepted evidence for the exact pilot scope. The gate runner can be built before all dependencies pass, but production traffic cannot proceed until pilot-scope dependency evidence is accepted.

Hard upstream contracts before first-usable MVP launch evidence can pass:

- Foundations: V2-001, V2-004, V2-026, V2-048, V2-050, V2-051, V2-052.
- Active first-usable MVP product path: V2-010, V2-013, V2-014, V2-017, V2-018, V2-024, V2-025, V2-029, V2-032, V2-033, V2-035, V2-037, and V2-064.
- Launch readiness controls: V2-023 plus the support, privacy, security, release, observability, and rollback evidence rows in this spec.
- Conditional paid-ordering dependencies: V2-003 and V2-012 only if `SCOPE-001` signs paid ordering, checkout, reservations, Razorpay sandbox/live payment evidence, or live money movement into the launch window. Razorpay is canonical; PhonePe is legacy/conflicting and cannot satisfy payment gates.
- Conditional logistics, fulfillment, tax, promotion, support-provider, and expansion dependencies: V2-011, V2-015, V2-016, V2-019, V2-021, V2-027, V2-028, V2-030, V2-038, V2-039, V2-040, V2-041, V2-042, V2-043, V2-049, V2-055, V2-056, V2-057, V2-059, and V2-062 only if `SCOPE-001` signs the corresponding capability into launch scope.

Deferred, paused, reserved, archived, or merged specs do not block the default first-usable MVP pilot unless reclassified by `SCOPE-001`: V2-002 native connector scope, V2-008 POSNext cashier scope, V2-020, V2-034, V2-036 as independent route scope, V2-044 through V2-047, V2-053, V2-054 warm-standby scope, V2-058, V2-060, V2-061, V2-063, and V2-065.

## Deterministic Pilot Defaults

Until `SCOPE-001` records a signed override, the only pilot envelope this spec permits is:

- One pilot tenant and one pilot outlet.
- BYO CSV/XLSX/manual import, AI Mapping proposals, deterministic validation, human review, approved mapping activation, and canonical catalog/listing/stock apply.
- QR discovery, explicit preferred-store choice, catalog browse/search, and availability freshness display.
- Operator/admin visibility for upload, review, apply, diagnose, rollback, QR/preferred-store status, support notes, and launch evidence.
- Existing store POS operation remains external to Zapna. Native ERP/POS connectors, live ERP writeback, POS coexistence/replacement gates, and POSNext cashier flows are future-only.
- No customer ordering, checkout, live payments, COD, rider/picker fulfillment, 3PL, taxable online orders, substitutions, cold-chain SKUs, upload/AI user-content surfaces beyond approved import files/product images, ONDC, Magic List, multi-outlet routing, warm standby, or Phase 5 expansion.
- External customer exposure is limited to staffed support hours. If staffed hours are not named, public customer exposure remains disabled.

Any feature outside those defaults must be added through `SCOPE-001`, mapped to its upstream dependency gate, and proven by signed evidence before it can affect launch readiness.

## OSS/vendor research and build-vs-fork decision

Research source: `specs/_oss_repository_research_addendum_2026-06-27.md`, `specs/_oss_repository_integration_report_2026-06-27.md`, `specs/_parallel_agent_delivery_playbook_2026-06-27.md`, and `specs/_spec_creation_governance.md`.

| Field | Decision |
|---|---|
| Problem area | Pilot launch evidence validation, waiver policy, gate runner output, smoke/evidence fixtures, OpenAPI contract smoke, observability, and payment-provider fake/sandbox readiness when payments are in scope. |
| Searched repositories/packages/vendors | CUE, Open Policy Agent, testcontainers-go, gotestsum, Schemathesis, Playwright, axe-core, OpenTelemetry Go/Collector, Prometheus Go client, and Razorpay SDK/reference docs from the 2026-06-27 reports. |
| Fork/adapt/build decision | Adapt CUE or JSON Schema for manifest/result validation, adapt OPA for waiver/scope policy checks, use gotestsum/testcontainers/Schemathesis as evidence-friendly test gates, and use Razorpay fakes/sandbox only through V2-012 when payment scope is signed in. Build the launch gate state machine, evidence freeze, signatures, and audit logic internally. |
| License/legal/security approval | Required before production use: license-policy pass, SBOM/vulnerability scan, Security and DPO/privacy approval for evidence processing, Release/SRE approval for gate semantics, and Finance/legal approval for Razorpay live-payment evidence. |
| Abstraction boundary/wrapper requirement | Gate runner owns tool invocation and writes normalized `pilot_gate_result.v1`; policy engine output is advisory until persisted by the Zapna launch DB transaction. Payment checks call a Zapna Razorpay adapter/fake and never raw SDKs from launch scripts. |
| Rollback/replace plan | Gate tools can be replaced behind runner adapters. Failed payment/provider gates disable live payment flags and keep catalog browse-only. Evidence corrections are append-only and never overwrite frozen artifacts. |
| Test fixture/adaptation plan | Fixtures must cover invalid schema, missing evidence, unsafe evidence, waiver expiry, non-waivable failure, scope `not_in_scope`, OpenAPI smoke, fake Razorpay webhook replay, and no raw PII/secrets/provider payloads in artifacts. |

## Source of Truth and Permissions

The gate system has two authoritative layers:

- Runtime source of truth: the launch-gate database records below. All state-changing operations write these records in one transaction and emit audit/events before returning success.
- Evidence source of truth: the frozen evidence bundle under `docs/launch/pilot/<window_id>/`. The bundle is generated from the runtime records and becomes immutable when the launch window enters `frozen_for_go_no_go`.

If runtime records and YAML/evidence differ before freeze, the runtime records win and the bundle must be regenerated. If they differ after freeze, the gate runner must return `hash_mismatch` or `mutable_after_freeze`, keep the window `NO-GO`, and require an append-only correction with a new freeze version.

Persisted entities:

| Entity | Purpose | Required fields |
|---|---|---|
| `pilot_launch_windows` | Window lifecycle and pilot envelope | `window_id`, `status`, `tenant_id`, `outlet_id`, `scope_version`, `freeze_version`, `created_by`, `created_at`, `updated_at`, `support_hours`, `launch_commander_id`, `rollback_commander_id`, `incident_commander_id` |
| `pilot_gate_definitions` | Gate matrix snapshot for the window | `window_id`, `gate_id`, `environment`, `owner_role`, `command_or_check`, `threshold`, `waiver_rule`, `expiry_rule`, `rollback_abort_rule`, `is_phase4_exit_gate` |
| `pilot_gate_evaluations` | Last and historical gate results | `evaluation_id`, `window_id`, `gate_id`, `environment`, `status`, `runner_version`, `started_at`, `completed_at`, `exit_code`, `blocking_reason_code`, `summary`, `actor_id` |
| `pilot_gate_waivers` | Scoped waiver decisions | `waiver_id`, `window_id`, `gate_id`, `scope`, `compensating_control`, `expires_at`, `approved_by`, `approved_at`, `status`, `revoked_by`, `revoked_at` |
| `pilot_evidence_artifacts` | Evidence inventory and hashes | `artifact_id`, `window_id`, `gate_id`, `artifact_url_or_path`, `sha256`, `bytes`, `content_type`, `pii_classification`, `scrub_status`, `acl_group`, `retention_until`, `created_by`, `created_at` |
| `pilot_launch_signatures` | Domain and final approvals | `signature_id`, `window_id`, `gate_id_or_final`, `signer_id`, `signer_role`, `step_up_proof_id`, `decision`, `signed_at`, `comment` |
| `pilot_launch_audit_events` | Append-only audit trail | `audit_id`, `window_id`, `actor_id`, `actor_role`, `action`, `target_type`, `target_id`, `before_hash`, `after_hash`, `request_id`, `created_at` |

Evidence hashes use SHA-256 over canonical bytes. The stored form is `sha256:<lowercase_hex>`. For YAML and JSON artifacts, canonical bytes are UTF-8 with deterministic key ordering and normalized line endings. Evidence artifacts must be private by default, must not use public bearer links, and must be readable only by Release Owner, SRE Lead, Security Lead, DPO/privacy owner, Finance/legal owner, assigned gate owner, and support/admin viewers with audit logging. Audit rows and final launch evidence are retained for 7 years unless a stricter privacy/legal retention registry applies.

Every state-changing action requires an authenticated actor, object-level authorization for the `window_id`, and an audit row. Waiver approval, freeze, final approval, abort, rollback completion, and reopen after freeze require fresh step-up proof from the canonical identity/session authority. If signer identity, step-up proof, audit persistence, or evidence storage is unavailable, the mutation fails closed.

| Action | Allowed actors | Guard | Result |
|---|---|---|---|
| Create launch window | Release Owner | Pilot defaults recorded; tenant/outlet IDs present | `draft` window and gate snapshot created |
| Update draft scope | Release Owner with Founders + Product + Ops signature for non-default scope | Window is `draft` or `collecting_evidence`; dependency mapping updated | New `scope_version`; affected gates reset to `not_evaluated` |
| Run gate | Assigned gate owner, Release Owner, SRE Lead, QA Lead for smoke gates | Window is not closed; actor owns gate or has release/admin authority | `pilot_gate_evaluations` row and evidence artifacts written |
| Attach evidence | Assigned gate owner or Release Owner | Artifact reachable, private, scrubbed, and hashable | Artifact row created; gate may transition based on runner result |
| Request waiver | Assigned gate owner or Release Owner | Gate row allows waiver; scope and compensating control supplied | `requested` waiver row; gate remains `NO-GO` |
| Approve waiver | Actors named by the gate row; Founders where required | Step-up proof; expiry within max duration; non-waivable gate is not targeted | `waived_active` or `feature_removed` result |
| Freeze evidence | Release Owner + DPO/privacy owner | All required artifacts reachable, scrubbed, and hashed; no expired waivers | `frozen_for_go_no_go`; `freeze_version` increments |
| Final GO/NO-GO | Required signers plus Founders | Freeze is less than 48 hours old; no blocking gates | `go_approved` or `no_go` |
| Enable first tenant | Launch Commander and Rollback Commander | `go_approved`; `ROLLBACK-001` passed; support hours active | Tenant flags enabled for first pilot cohort only |
| Abort launch | Launch Commander, Rollback Commander, Incident Commander, SRE Lead, or Security Lead | Smoke failure, security/privacy incident, missing support, or rollback trigger | `aborted_after_enablement`; flags disabled; incident opened |
| Close Phase 4 entry | Release Owner | Entry gates complete and final minutes recorded | `closed_phase4_entry` |
| Close Phase 4 exit | Release Owner + Product/Ops + SRE Lead | `EXIT-001` passes after pilot measurement period | `closed_phase4_exit` |

## Evidence Manifest Schema

The canonical frozen evidence artifact is `docs/launch/pilot/<window_id>/readiness-gates.yaml`. Runtime state before freeze lives in the persisted entities defined above.

Before freeze, buildable manifests may use owner roles such as `role:release_owner`, `role:sre_lead`, `role:support_lead`, `role:security_lead`, `role:privacy_owner`, `role:finance_legal_owner`, and `role:gate_owner:<gate_id>`. Production GO evidence must bind those roles to named humans, staffed schedules, escalation routes, and signed approvals in `go-no-go-minutes.md`.

Each gate row must use this shape:

```yaml
window_id: pilot-2026-q3-001
gate_id: API-001
environment: staging
owner: Backend/API Lead
command_or_check: Go core/backend service OpenAPI contract check (services/core) plus generated TS client build
threshold: "0 schema drift; generated TS clients compile"
artifact_url_or_path: docs/launch/pilot/pilot-2026-q3-001/evidence/API-001-openapi.md
waiver_rule: "No waiver"
expiry: "No expiry; must pass before launch"
go_no_go_status: "NO-GO until PASSED"
rollback_abort_rule: "Abort launch if Go core/backend OpenAPI drift or generated TS client failure remains"
status: not_evaluated
last_evaluated_at: null
evidence_hash: null
signed_by: []
```

Required fields: `gate_id`, `environment`, `owner`, `command_or_check`, `threshold`, `artifact_url_or_path`, `waiver_rule`, `expiry`, `go_no_go_status`, `rollback_abort_rule`.

Valid gate statuses: `not_evaluated`, `running`, `passed`, `failed`, `waived_active`, `waived_expired`, `blocked`, `not_in_scope`.

Valid launch-window statuses: `draft`, `collecting_evidence`, `frozen_for_go_no_go`, `go_approved`, `no_go`, `aborted_after_enablement`, `closed_phase4_entry`, `closed_phase4_exit`.

## Gate Runner Contract

All launch scripts referenced by the matrix must be callable by the gate runner through this contract. A script can execute local checks, CI checks, provider checks, or smoke checks, but it must not mutate production traffic except for explicitly named smoke/rollback commands.

The package names and script names in the matrix are launch contracts, not proof that those scripts already exist. Missing scripts, missing package filters, or environment-specific command drift must return `command_error` and keep the gate `NO-GO`.

Required runner command shape:

```bash
node scripts/launch/run-readiness-gate.mjs \
  --window <window_id> \
  --gate <gate_id> \
  --env <environment> \
  --mode evaluate \
  --actor <actor_id> \
  --request-id <request_id>
```

Required environment:

- `LAUNCH_WINDOW_ID`, `PILOT_TENANT_ID`, `PILOT_OUTLET_ID`, `RUN_ENV`, `CI_COMMIT_SHA`, and `GATE_RUNNER_VERSION`.
- Provider credentials, app-store credentials, payment credentials, support credentials, and secret material must come from the approved secret store for the target environment and must never be written into evidence artifacts.
- The runner timeout defaults to 15 minutes. A gate may define a shorter timeout. Longer timeouts require Release Owner + SRE Lead approval in the gate definition.
- Retries are allowed only for read-only checks. The default is 2 retries with exponential backoff. Mutating checks, provider calls with side effects, payment checks, inventory reservation checks, and smoke order paths must use an idempotency key and must not be retried unless the called contract is replay-safe.

Every gate command must write a JSON result to stdout and may write human diagnostics to stderr. Stderr is stored only after secret/PII scrub.

```json
{
  "schema_version": "pilot_gate_result.v1",
  "window_id": "pilot-2026-q3-001",
  "gate_id": "API-001",
  "environment": "staging",
  "status": "passed",
  "started_at": "2026-06-15T00:00:00Z",
  "completed_at": "2026-06-15T00:03:00Z",
  "exit_code": 0,
  "blocking_reason_code": null,
  "summary": "OpenAPI drift check passed",
  "artifacts": [
    {
      "artifact_url_or_path": "docs/launch/pilot/pilot-2026-q3-001/evidence/API-001-openapi.md",
      "sha256": "sha256:<hex>",
      "pii_classification": "none",
      "scrub_status": "passed"
    }
  ],
  "actor_id": "user_123",
  "request_id": "req_123",
  "runner_version": "v1"
}
```

Exit codes and blocking reasons:

| Exit code | Blocking reason | Meaning |
|---:|---|---|
| 0 | `none` | Gate passed, valid `not_in_scope`, or valid `waived_active` accepted by the gate row |
| 10 | `schema_invalid` | Manifest, result JSON, or artifact schema is invalid |
| 11 | `permission_denied` | Actor lacks permission or signer identity cannot be validated |
| 12 | `evidence_missing_or_unreachable` | Required artifact is missing, unreadable, or outside the allowed evidence path |
| 13 | `threshold_failed` | Gate command ran but threshold was not met |
| 14 | `non_waivable_failure` | A gate with `No waiver` failed or was marked waived |
| 15 | `waiver_invalid_or_expired` | Waiver is missing required fields, unauthorized, over max duration, revoked, or expired |
| 16 | `hash_mismatch` | Stored SHA-256 does not match artifact bytes |
| 17 | `stale_evidence` | Evidence is older than the gate expiry or launch slip requires re-run |
| 18 | `unsafe_evidence` | Artifact contains secret, unsafe PII, public bearer URL, or failed scrub |
| 19 | `scope_dependency_mismatch` | Scope includes a feature whose dependency gate is absent, blocked, or not in scope incorrectly |
| 20 | `freeze_expired_or_mutated` | Freeze is older than 48 hours or evidence changed after freeze without correction |
| 21 | `timeout_or_retry_exhausted` | Command timed out or read-only retries failed |
| 22 | `command_error` | Command crashed or produced no parseable result |

The runner must fail closed. It must persist the failed evaluation and audit event even when the command crashes, evidence is unsafe, or the actor is unauthorized.

## State Rules

- `NO-GO` is the default for every gate until fresh evidence proves otherwise.
- Non-waivable gates cannot transition from `failed` to `waived_active`.
- Allowed active waivers are valid only when the gate row permits the waiver, required signers approve it, expiry is within the row maximum, and compensating controls are recorded. This resolves the waiver contradiction: the runner exits non-zero for non-waivable or invalid waivers, but may exit zero for a valid `waived_active` row that the matrix explicitly permits.
- Expired, revoked, unauthorized, or over-duration waivers automatically revert the gate to `waived_expired` and the window to `NO-GO`.
- Production smoke failure after first tenant enablement moves the launch window to `aborted_after_enablement`.
- Phase 4 entry gates and Phase 4 exit gates remain separate.

## State Transition Tables

Gate status transitions:

| From | To | Actor | Guard | Required evidence | Output | Failure message |
|---|---|---|---|---|---|---|
| none | `not_evaluated` | Release Owner | Launch window created | Gate definition snapshot | Gate row initialized | `schema_invalid` |
| `not_evaluated` | `running` | Authorized gate runner actor | Window is `draft` or `collecting_evidence`; actor can run gate | Request ID and command inputs | Evaluation row started | `permission_denied` |
| `running` | `passed` | Gate runner | Command exit 0; threshold met; artifacts reachable, scrubbed, hashed, fresh | Result JSON and artifact rows | Gate passes | `threshold_failed`, `evidence_missing_or_unreachable`, `unsafe_evidence` |
| `running` | `failed` | Gate runner | Command exits non-zero or threshold fails | Result JSON, stderr scrub summary | Gate blocks launch | `threshold_failed` |
| `failed` | `waived_active` | Required waiver signers | Gate row allows waiver; compensating control and expiry valid | Waiver row, step-up proof, audit row | Gate is conditionally acceptable until expiry | `non_waivable_failure`, `waiver_invalid_or_expired` |
| `waived_active` | `waived_expired` | Waiver expiry checker | `expires_at` has passed, waiver revoked, or launch slip exceeds expiry | Expiry checker event | Window returns to `NO-GO` | `waiver_invalid_or_expired` |
| any pre-freeze status | `not_in_scope` | Release Owner + SCOPE-001 signers | Feature removed from pilot scope; no traffic path can call it | Scope evidence and feature flag disabled proof | Gate excluded from entry calculation until scope changes | `scope_dependency_mismatch` |
| `not_in_scope` | `not_evaluated` | Release Owner | Feature re-enters scope or dependency is reclassified | Updated scope evidence | Gate must be re-run | `scope_dependency_mismatch` |
| `passed` or `waived_active` | `blocked` | Gate runner, SRE Lead, Security Lead, DPO/privacy owner | Evidence becomes stale, unsafe, unreachable, mutated, or hash mismatches | Blocking audit event | Window returns to `NO-GO` | `stale_evidence`, `hash_mismatch`, `unsafe_evidence` |
| any status | same status | Any actor | Invalid transition attempted | Audit denial | No state change | `permission_denied` or `schema_invalid` |

Launch-window transitions:

| From | To | Actor | Guard | Required evidence | Output | Failure message |
|---|---|---|---|---|---|---|
| none | `draft` | Release Owner | Tenant/outlet IDs and pilot defaults recorded | Window row | Window created | `schema_invalid` |
| `draft` | `collecting_evidence` | Release Owner | Gate snapshot valid; required owners assigned by role | Manifest snapshot | Gate collection opens | `schema_invalid` |
| `collecting_evidence` | `frozen_for_go_no_go` | Release Owner + DPO/privacy owner | All required entry gates are passed, validly waived, or validly not in scope; evidence scrub passes | Freeze hash manifest, evidence inventory | Evidence frozen for 48 hours | `evidence_missing_or_unreachable`, `unsafe_evidence`, `waiver_invalid_or_expired` |
| `frozen_for_go_no_go` | `go_approved` | Required signers + Founders | Freeze age <= 48 hours; no blocked entry gates; BLOCKED DECISION items resolved in signed minutes | `go-no-go-minutes.md`, signatures | First-tenant enablement may proceed | `freeze_expired_or_mutated`, `permission_denied` |
| `frozen_for_go_no_go` | `no_go` | Any required signer, Release Owner, SRE Lead, Security Lead, DPO/privacy owner | Signer rejects, evidence expires, or gate blocks | NO-GO minutes and reasons | Launch remains disabled | `threshold_failed` |
| `go_approved` | `aborted_after_enablement` | Launch Commander, Rollback Commander, Incident Commander, SRE Lead, Security Lead | Smoke failure, privacy/security issue, support unavailable, rollback trigger | Incident ID, flag-disable proof, worker pause proof, preserved audit/idempotency evidence | Pilot traffic disabled | `command_error` if abort automation fails |
| `go_approved` | `closed_phase4_entry` | Release Owner | `SMOKE-002` passed and entry evidence preserved | Entry closure record | Entry gate closed | `evidence_missing_or_unreachable` |
| `closed_phase4_entry` | `closed_phase4_exit` | Release Owner + Product/Ops + SRE Lead | `EXIT-001` passes after measurement period | Exit evidence | Phase 5 expansion may be considered | `threshold_failed` |
| any active status | `no_go` | Release Owner, SRE Lead, Security Lead, DPO/privacy owner, required signer | Blocking evidence found before enablement | Audit event and reason | Launch disabled | Blocking reason from runner |

`EXIT-001` is a Phase 4 exit gate only. It must not block Phase 4 entry, first-tenant enablement, or `closed_phase4_entry`.

## Launch Gate Matrix

Scope alignment note: gates whose command, threshold, or rollback rule names checkout, paid ordering, live payments, refunds, tax invoices, rider/picker fulfillment, 3PL, taxable online orders, or future mobile apps are hard gates only when `SCOPE-001` signs that capability into the launch window. For the default first-usable MVP envelope, the gate runner must mark those rows `not_in_scope` with scope evidence rather than blocking QR/BYO/catalog browse readiness.

| Gate ID | Environment | Owner | Command/Check | Threshold | Artifact URL/Path | Waiver Rule | Expiry | Go/No-Go Status | Rollback/Abort Rule |
|---|---|---|---|---|---|---|---|---|---|
| SCOPE-001 | governance | Founders + Product + Ops | Review `docs/launch/pilot/<window_id>/scope.md` against `_mvp_merged_spec_set.md`, `_open_questions.md`, and the deterministic pilot defaults in this spec. | Pilot envelope names tenant count, outlet count, BYO import/mapping/apply scope, QR/preferred-store scope, catalog browse scope, support hours, deferred features, explicit no-checkout/no-live-payment default, POS/POSNext future-scope acknowledgement, and any signed override for ordering/payment/logistics/tax/customer web. | `docs/launch/pilot/<window_id>/scope.md` | Waiver allowed only to use the default first-usable MVP envelope. Any paid-ordering, checkout, live-payment, delivery, rider/picker, tax, customer-web, or multi-outlet expansion requires Founders + Tech Lead + Product + Ops signature. | Waiver expires at launch window close or 14 days. | NO-GO until scope signed. | Abort if implementation/evidence includes a deferred feature not signed into scope. Disable that feature flag and re-run dependency gates. |
| DEP-001 | governance | Tech Lead | `node scripts/launch/check-v2-dependency-readiness.mjs --window <window_id>` | Every pilot-scope upstream V2 spec has hardening output, readiness JSON, and accepted review status. Deferred/merged specs are marked `not_in_scope` with evidence. Paid-ordering, payment, delivery, rider/picker, tax, refund, and future mobile-app dependencies are required only when signed into scope by `SCOPE-001`. | `docs/launch/pilot/<window_id>/evidence/DEP-001-dependency-freeze.md` | No waiver for missing active MVP foundation/API/auth/tenant/release/support dependencies. Founder waiver allowed only to remove a feature from scope. | Feature-removal waiver expires at launch window close. | NO-GO until scoped hard dependencies pass. | Abort launch if any required scoped upstream is blocked or has only old-spec evidence. Remove scope or delay launch. |
| API-001 | staging, production | Backend/API Lead | `Go core/backend service OpenAPI contract check (services/core) && corepack pnpm --filter api-client-ts build` | 0 OpenAPI drift; generated TS clients compile; every route has auth, tenant source, error codes, idempotency where mutating, pagination/filter/sort where listing. | `docs/launch/pilot/<window_id>/evidence/API-001-openapi.md` | No waiver. | No expiry; must pass within 24h before launch. | NO-GO until passed in staging and production release artifact. | Abort if client generation or schema drift fails. Roll back Go core/backend image or block feature flags. |
| AUTH-001 | staging, production | Security Lead + Auth Lead | `Go core/backend service check (services/core): auth, step-up, session, device-posture, admin-access` | Fresh factor required for step-up; access-token-only step-up fails; admin access requires capability, network posture, audit, and no role-string bypass. | `docs/launch/pilot/<window_id>/evidence/AUTH-001-auth-step-up.md` | No waiver. | Must pass within 24h before launch. | NO-GO until passed. | Abort if stale/fake step-up, public admin access, or missing audit is found. Disable risky endpoints and rotate affected tokens. |
| TENANCY-001 | staging, production | Security Lead + Data Lead | `Go core/backend service check (services/core): RLS, tenant isolation, permissions, cross-tenant spoofing` | 0 cross-tenant reads/writes; 0 interactive `BYPASSRLS`; every endpoint/job/webhook/export has positive and negative permission tests. | `docs/launch/pilot/<window_id>/evidence/TENANCY-001-rls-permissions.md` | No waiver. | Must pass within 24h before launch. | NO-GO until passed. | Abort on any tenant isolation failure. Disable launch flags, revoke admin sessions, open P0 incident. |
| IDEMP-001 | staging | Backend/API Lead + Event Registry Owner | `Go core/backend service check (services/core): idempotency, outbox, event registry, webhook dedupe, worker replay` | Every mutation, provider call, webhook, worker, and retry has stable idempotency key, request/response hash, event schema version, and replay-safe outbox/DLQ behavior. | `docs/launch/pilot/<window_id>/evidence/IDEMP-001-idempotency-events.md` | No waiver for checkout, payment, inventory, auth, support, or notification flows. | Must pass within 48h before launch. | NO-GO until passed. | Abort if duplicate side effect is possible. Disable affected route/worker and replay from last safe outbox cursor. |
| COMMERCE-001 | staging | Commerce Lead | `Go core/backend service check (services/core): checkout intent, order state, reservation concurrency, order reconciliation` | Platform order/checkout intent exists before charge; stock reserve is atomic; reservation expiry uses new attempt key; terminal orders reconcile payment, invoice, inventory, delivery, and revenue. | `docs/launch/pilot/<window_id>/evidence/COMMERCE-001-order-state.md` | No waiver. | Must pass within 48h before launch. | NO-GO until passed. | Abort if customer can be charged without durable order/reservation. Disable checkout confirmation flag and refund test charge if needed. |
| PAY-001 | staging, production | Payments Owner + Finance | `Go core/backend service check (services/core): Razorpay webhook ledger, payment capture, refund reconciliation, provider replay` | Required only when paid checkout or live payments are signed into scope. Razorpay account mapping resolves tenant server-side; raw-body signature is verified before parse; duplicate/out-of-order events are safe; capture/refund reconciliation has 0 mismatches in staging smoke; live money remains blocked until `razorpay_production_evidence_manifest` and related smoke evidence exist. | `docs/launch/pilot/<window_id>/evidence/PAY-001-razorpay.md` | No waiver for live payment enablement. Default first-usable MVP may mark this `not_in_scope` only when checkout and live payments remain disabled. | Must pass within 24h before live payments. | NO-GO for live payments until passed; not a blocker for browse-only QR/BYO/catalog launch when marked `not_in_scope`. | Abort live payments on webhook ledger failure or reconciliation mismatch. Disable payment flag and keep catalog browse-only. |
| INV-001 | staging | Inventory Owner | `Go core/backend service check (services/core): inventory, stock reservation, barcode validation, catalog version` | Atomic stock reservation; unknown stock fails closed; barcode/MRP/UOM server validation passes; approved manual BYO import evidence is advisory only and not a launch prerequisite unless signed into scope; no stale schema names in pilot APIs. | `docs/launch/pilot/<window_id>/evidence/INV-001-inventory.md` | No waiver for paid checkout. Manual browse-only waiver allowed if checkout disabled. | Browse-only waiver expires in 7 days. | NO-GO for checkout until passed. | Abort checkout if oversell or stock-unknown path can proceed. Disable checkout and keep operator/manual order intake off-platform. |
| TAX-001 | staging | Finance/Tax Owner + Backend Lead | `Go core/backend service check (services/core): GST invoice, credit note, rate pinning, order adjustment event` | Invoice number allocation atomic; GST rate pinned at checkout; credit notes/refunds reconcile; post-payment adjustments emit canonical event. | `docs/launch/pilot/<window_id>/evidence/TAX-001-gst.md` | No waiver if taxable online orders are enabled. Founder/legal can waive only by disabling online payments/orders. | Waiver expires when first taxable order is enabled. | NO-GO for paid launch until passed. | Abort if invoice/credit-note mismatch or serial gap risk exists. Disable paid checkout and escalate to finance/legal. |
| STORE-001 | staging, pilot store | Store Operations Lead | `node scripts/launch/check-store-setup.mjs --tenant <pilot_tenant_id> --outlet <pilot_outlet_id>` | Staff accounts, catalog seed, pricing, delivery zones, payment account, store open/closed policy, and signed native ERP/POS future-scope acknowledgement verified. | `docs/launch/pilot/<window_id>/evidence/STORE-001-store-setup.md` | Waiver allowed only for non-critical training/documentation items with founder + Store Ops signoff. | Max 7 days. | NO-GO until critical setup passes. | Abort if payment, catalog, staff permissions, or delivery zone is wrong. Keep tenant disabled. |
| OPS-001 | staging, pilot store | Store Operations Lead + UI Lead | `corepack pnpm --filter operator-dashboard test:e2e -- pilot-ops && corepack pnpm --filter picker-app test:e2e -- pilot-pick && corepack pnpm --filter rider-app test:e2e -- pilot-delivery` | Operator queue, accept/reject, picker pick/short/substitute/remove, rider assignment, delivery proof/OTP, returns/RTO escalation, support handoff, and permission-denied states pass. | `docs/launch/pilot/<window_id>/evidence/OPS-001-store-ops.md` | Waiver allowed only when a named manual runbook replaces an out-of-scope feature and checkout path remains safe. | Max 7 days. | NO-GO if core order flow lacks UI/manual ownership. | Abort if operators cannot safely recover stuck order, substitution, refund, rider, or support states. Disable tenant flag. |
| SUPPORT-001 | staging, production support | Support Lead | `node scripts/launch/check-support-runbook.mjs --env production --window <window_id>` | Freshdesk integration or approved manual support queue ready; staffing hours named; refund/escalation authority signed; P1 response <= 15 min during pilot hours; stuck order runbook tested. | `docs/launch/pilot/<window_id>/evidence/SUPPORT-001-support-runbook.md` | No waiver for unsupported production launch. Waiver allowed only to reduce launch hours to staffed hours. | Launch-hour waiver expires in 7 days. | NO-GO until support coverage exists. | Abort if no staffed support owner is online during launch. Disable customer ordering outside staffed hours. |
| PRIV-001 | governance, staging | DPO/Privacy Owner + Legal | `node scripts/launch/check-privacy-gates.mjs --window <window_id>` | DPO named; DPDP audit evidence present; DPIIT/legal opinion and retainer active; privacy/app-store disclosures approved; no bearer DPDP export links; evidence scrub signed. | `docs/launch/pilot/<window_id>/evidence/PRIV-001-privacy-legal.md` | No waiver for DPO, no-bearer-export, or required legal opinion. Scope waiver allowed only by disabling affected feature. | Feature-disable waiver expires at launch window close. | NO-GO until passed. | Abort if privacy owner absent, legal opinion blocks launch, or evidence contains unsafe PII. Remove artifact, rotate exposed secrets/tokens if any. |
| TRUST-001 | staging, production on-call | DPO/Privacy Owner + SRE Lead | `node scripts/launch/check-compliance-paging.mjs --env production && node scripts/launch/check-trust-safety.mjs --env production` | P-Reg-1 pages DPO + counsel within 5 min; P-Reg-2 within 30 min; CSAM evidence locker Object Lock/KMS/access policy verified if uploads/AI user content are in scope; T&S on-call staffed if CSAM-risk surfaces are enabled. | `docs/launch/pilot/<window_id>/evidence/TRUST-001-compliance-paging.md` | No waiver if upload/AI/user-content surfaces are in scope. If not in scope, gate may be `not_in_scope` via `SCOPE-001`. | `not_in_scope` expires when any upload/AI user-content surface enters scope. | NO-GO until passed or explicitly not in scope. | Abort content/upload/AI surfaces if locker or paging fails. Keep order flow enabled only if independent and privacy owner approves. |
| SECURITY-001 | staging, production candidate | Security Lead | `node scripts/launch/check-security-evidence.mjs --window <window_id>` | External black-box/grey-box pentest report present; 0 open Critical/High; all Medium acknowledged with owner/date; secrets scan and dependency security scan pass. | `docs/launch/pilot/<window_id>/evidence/SECURITY-001-pentest.md` | No waiver for Critical/High or missing pentest before public pilot. Medium waiver requires Security Lead + Founders with dated remediation. | Medium waiver max 30 days. | NO-GO until Critical/High clear and pentest present. | Abort on Critical/High. Disable production exposure and open P0 remediation. |
| DR-001 | staging DR drill, production backups | SRE Lead | `node scripts/launch/check-dr-pilot-minimum.mjs --window <window_id>` | First restore drill complete; Go core/backend service + Bridge RTO <= 4h; Postgres RPO <= 15 min; S3 CRR lag < 15 min for backup/audit buckets. Native ERPNext/Frappe restore/RTO and MariaDB restore evidence are future-only and not pilot launch blockers. | `docs/launch/pilot/<window_id>/evidence/DR-001-dr-crr.md` | No waiver for backup/restore evidence. Warm standby is out of pilot unless reclassified. | Must pass within 30 days before launch. | NO-GO until pilot-minimum DR passes. | Abort if backup restore or CRR fails. Delay launch until fresh drill passes. |
| OBS-001 | staging, production | SRE Lead | `node scripts/launch/check-observability.mjs --env production --window <window_id>` | Dashboards live; order saga success SLO target >= 99.5%; payment confirm p95 <= 3s; OTP p95 <= 8s; push delivery >= 95% per OEM where measurable; P0/P1/P-Reg paging routes tested; error budget owner signed. | `docs/launch/pilot/<window_id>/evidence/OBS-001-slo-alerts.md` | No waiver for missing dashboards, missing paging, or unowned error budget. | Must pass within 24h before launch. | NO-GO until passed. | Abort if dashboard or alert route is missing. Disable tenant flag until observability restored. |
| MOBILE-001 | EAS preview, EAS production | Mobile Lead | `corepack pnpm --filter customer-app mobile:release-check && corepack pnpm --filter picker-app mobile:release-check && corepack pnpm --filter rider-app mobile:release-check` | `eas.json` has development/preview/production profiles, environment binding, runtimeVersion policy, update channels, submit profiles, app identifiers, permissions, privacy manifests, icons/splash/screenshots, and critical-alert entitlement or signed fallback. | `docs/launch/pilot/<window_id>/evidence/MOBILE-001-eas-release.md` | No waiver for missing production build path. Critical-alert entitlement waiver allowed only with documented Apple ticket and default-sound fallback. | Entitlement waiver max 30 days. | NO-GO for mobile launch until passed. | Abort app release if runtimeVersion/channel/signing/privacy metadata fails. Use TestFlight/Play internal only. |
| MOBILE-002 | physical device lab | Mobile Lead + QA Lead | `corepack pnpm --filter customer-app mobile:device-smoke && corepack pnpm --filter picker-app mobile:device-smoke && corepack pnpm --filter rider-app mobile:device-smoke` | Customer, picker, and rider pass release-build smoke on target Android OEMs and iOS where in scope: auth, SecureStore, SQLite/offline queue, push/deep link, background/terminated behavior, camera scanner, location, permission denial, force-upgrade, and EAS Update rollback. | `docs/launch/pilot/<window_id>/evidence/MOBILE-002-device-lab.md` | Waiver allowed only for a platform/app not in pilot scope. | Scope waiver expires when app/platform enters scope. | NO-GO for any scoped app until device smoke passes. | Abort app enablement if release build fails physical smoke. Roll back EAS Update or halt phased rollout. |
| RELEASE-001 | ci, staging, production | Release Owner + SRE Lead | `corepack pnpm release:verify -- --window <window_id>` | CI gates pass; immutable artifacts recorded; secrets/env manifest valid; migrations expand-only or reversible; backfills resumable; deploy order signed; CHANGELOG dated release present; rollback pointer exists. | `docs/launch/pilot/<window_id>/evidence/RELEASE-001-release-baseline.md` | No waiver for missing rollback pointer, secrets validation, or migration safety. | Must pass within 24h before launch. | NO-GO until passed. | Abort deploy on migration risk, missing secret, or missing rollback. Roll back image or forward-fix data under incident commander. |
| SMOKE-001 | staging | QA Lead + SRE Lead | `corepack pnpm launch:smoke:staging -- --tenant pilot-seed-001 --window <window_id>` | Synthetic full flow passes: health/readiness/metrics, auth, tenant isolation denied case, catalog search, checkout preview, order confirm, payment webhook dedupe, inventory reserve/release, notification, support ticket, dashboard alert, rollback toggle. | `docs/launch/pilot/<window_id>/evidence/SMOKE-001-staging.md` | No waiver. | Must pass within 24h before launch. | NO-GO until passed. | Abort if any hard smoke fails. Keep production flags off. |
| SMOKE-002 | production | SRE Lead + Release Owner | `corepack pnpm launch:smoke:production -- --tenant <pilot_tenant_id> --window <window_id>` | After first tenant enablement: health/readiness/metrics, one read, one denied permission, one idempotent replay, one safe mutation/test order path, one alert route, one rollback toggle, mobile config/channel check. No real customer PII or live charge unless finance-approved. | `docs/launch/pilot/<window_id>/evidence/SMOKE-002-production.md` | No waiver. | Must pass immediately after enablement. | NO-GO for wider rollout until passed. | Abort tenant enablement if smoke fails. Disable tenant flag, stop workers for pilot cohort, preserve audit/idempotency rows, open incident. |
| ROLLBACK-001 | staging, production candidate | Release Owner + SRE Lead + Mobile Lead | `corepack pnpm launch:rollback-drill -- --window <window_id>` | Server/web flag rollback <= 15 min; worker pause/resume safe; in-flight jobs drain or DLQ; EAS Update rollback proven; binary phased rollout halt procedure documented; payment/inventory reconciliation after rollback has 0 mismatches in drill. | `docs/launch/pilot/<window_id>/evidence/ROLLBACK-001-drill.md` | No waiver. | Must pass within 7 days before launch. | NO-GO until passed. | Abort if rollback cannot restore safe state. Do not enable production tenant. |
| EVIDENCE-001 | governance | Release Owner + DPO/Privacy Owner | `node scripts/launch/check-evidence-bundle.mjs --window <window_id>` | 100% gates have required fields; hard gates passed; waivers valid; artifacts reachable; hashes recorded; evidence scrub passes; final minutes name signers; no unsafe material. | `docs/launch/pilot/<window_id>/go-no-go-minutes.md` | No waiver for missing fields, expired waiver, missing signer, or unsafe evidence. | Final evidence freeze valid for 48h; re-run if launch slips. | NO-GO until final approval signed. | Abort if evidence mutates after freeze without append-only correction. Re-freeze and repeat go/no-go. |
| EXIT-001 | production pilot window | SRE Lead + Product/Ops | `node scripts/launch/check-phase4-exit.mjs --window <window_id>` | Phase 4 exit only: 50+ daily orders where scope requires, failure rate < 5%, SLOs met for 4 consecutive weeks, owner satisfaction signed, support backlog within SLA, first conversion/subscription metric only if subscription scope was approved. | `docs/launch/pilot/<window_id>/evidence/EXIT-001-phase4-exit.md` | Founder waiver can start Phase 5 planning only; cannot mark Phase 4 exit passed. | Planning waiver max 30 days. | NO-GO for Phase 5 production expansion until passed. | Abort expansion if exit metrics fail. Keep pilot limited and open improvement plan. |

## Implementation Contract

Implementation scope while the blocked decisions remain open:

- Manifest schema validation for required fields.
- Gate status and launch-window state machine.
- Gate runner that records command/check results, evidence hashes, expiry, waiver status, and blocking reasons.
- Evidence artifact reachability and scrub checks.
- Non-waivable gate enforcement.
- Waiver creation only where the gate allows it, with max duration and compensating control.
- Final freeze and go/no-go approval checks.
- Production smoke abort workflow and rollback evidence recording.
- Observability for gate evaluation, waiver expiry, evidence scrub, production smoke failure, and abort.

Implementation may ship with role aliases and non-production placeholders for support/SRE operations. The production GO path must reject placeholder rosters, placeholder hours, placeholder URLs, placeholder alert routes, placeholder smoke output, and placeholder rollback drill artifacts.

## API, CLI, and Event Contracts

The CLI is the required interface. An internal admin API may wrap the same mutations, but it must write the same persisted entities, use the same authorization rules, and emit the same events.

Required mutation contracts:

| Contract | Producer | Consumer | Required payload | Error behavior | Owner | Privacy constraints |
|---|---|---|---|---|---|---|
| `create_launch_window` | Release Owner CLI/API | Gate DB, audit log | `window_id`, `tenant_id`, `outlet_id`, `scope_defaults`, `request_id` | Reject duplicate or missing tenant/outlet; no partial window | Release Owner | No customer PII |
| `run_gate` | Gate runner | Gate DB, evidence store, event bus | `window_id`, `gate_id`, `environment`, `actor_id`, `request_id` | Persist failed evaluation and fail closed | Gate owner + SRE Lead | Scrub stdout/stderr; no secrets |
| `request_waiver` | Gate owner or Release Owner | Gate DB, audit log | `window_id`, `gate_id`, `scope`, `compensating_control`, `expires_at` | Reject if row says `No waiver` or expiry exceeds max | Release Owner | No customer PII; use artifact hashes |
| `approve_waiver` | Required signers | Gate DB, event bus | `waiver_id`, `decision`, `step_up_proof_id`, `comment` | Reject missing signer, stale step-up, expired waiver, or non-waivable gate | Required signer owner | Comments must not include secrets or raw PII |
| `freeze_evidence` | Release Owner + DPO/privacy owner | Evidence store, gate DB, audit log | `window_id`, `freeze_version`, `artifact_hashes`, `step_up_proof_id` | Reject missing, unsafe, mutable, or stale evidence | Release Owner + DPO/privacy owner | Private artifacts only |
| `record_go_no_go` | Required signers + Founders | Gate DB, event bus, support dashboard | `window_id`, `decision`, `signatures`, `minutes_path` | Reject unresolved blocked decisions or expired freeze | Release Owner | Minutes must reference artifacts by path/hash |
| `abort_launch` | Launch/Rollback/Incident Commander, SRE Lead, Security Lead | Flags, workers, incident system, event bus | `window_id`, `reason`, `incident_id`, `disable_flags`, `pause_workers` | If automation fails, page SRE and keep retrying idempotently | Rollback Commander | Preserve audit/idempotency records |
| `record_rollback_complete` | Rollback Commander | Gate DB, dashboard, event bus | `window_id`, `incident_id`, `flags_state`, `workers_state`, `validation_summary` | Reject until flags and workers are confirmed safe | Rollback Commander | No customer PII |

Canonical events:

| Event | Producer | Consumers | Schema fields | Alert/error behavior | Retention |
|---|---|---|---|---|---|
| `pilot_launch_window_created.v1` | Launch CLI/API | Audit, readiness dashboard | `window_id`, `tenant_id`, `outlet_id`, `actor_id`, `scope_version`, `created_at` | Page Release Owner on write failure | 400 days analytics, 7 years audit |
| `pilot_gate_evaluated.v1` | Gate runner | Dashboard, alerting, audit | `window_id`, `gate_id`, `environment`, `status`, `exit_code`, `blocking_reason_code`, `artifact_hashes`, `evaluated_at` | Page owner on failed non-waivable gate | 400 days analytics, 7 years audit |
| `pilot_gate_waiver_changed.v1` | Waiver workflow | Dashboard, alerting, audit | `waiver_id`, `window_id`, `gate_id`, `status`, `expires_at`, `approved_by`, `changed_at` | Warn at T-48h, page at expiry for active window | 400 days analytics, 7 years audit |
| `pilot_evidence_frozen.v1` | Evidence workflow | Dashboard, audit | `window_id`, `freeze_version`, `artifact_count`, `freeze_hash`, `frozen_at`, `expires_at` | Page on mutation or 48h expiry | 400 days analytics, 7 years audit |
| `pilot_go_no_go_recorded.v1` | Approval workflow | Support, dashboard, audit | `window_id`, `decision`, `signer_roles`, `minutes_path`, `recorded_at` | Page Release Owner on NO-GO | 400 days analytics, 7 years audit |
| `pilot_launch_aborted.v1` | Abort workflow | Incident system, support, dashboard, audit | `window_id`, `reason`, `incident_id`, `flags_disabled`, `workers_paused`, `aborted_at` | P0 page until rollback complete | 400 days analytics, 7 years audit |
| `pilot_rollback_completed.v1` | Rollback workflow | Incident system, dashboard, audit | `window_id`, `incident_id`, `flags_state`, `workers_state`, `validated_at` | Page if not complete within 15 minutes | 400 days analytics, 7 years audit |
| `pilot_phase4_exit_evaluated.v1` | Exit gate runner | Dashboard, audit | `window_id`, `status`, `order_count`, `failure_rate`, `slo_window`, `evaluated_at` | Block Phase 5 expansion on fail | 400 days analytics, 7 years audit |

Event payloads must not contain raw customer PII, secrets, provider tokens, raw payment identifiers, or raw support messages. Use internal IDs, aggregate counts, artifact paths, and hashes. Event emission failure for a state-changing mutation must fail the mutation unless the audit row is durably written and the event can be replayed from an outbox.

## Analytics, Dashboards, and Monitoring

The SRE Lead owns the `Pilot Launch Readiness` dashboard. The Release Owner owns gate business status and signer follow-up. The Support Lead owns customer/operator communication status during launch windows.

Required dashboard tiles:

- Gate status by `window_id`, `gate_id`, `environment`, `owner_role`, and `blocking_reason_code`.
- Waivers expiring within 48 hours, expired waivers on active windows, and waivers by approving role.
- Evidence artifacts by scrub status, ACL group, hash mismatch count, stale count, and mutation-after-freeze count.
- Launch-window status, freeze age, final signers missing, and GO/NO-GO decision.
- Abort and rollback status, including flag state, worker state, incident ID, and time since abort.
- Phase 4 exit metrics separated from Phase 4 entry metrics.

Required alert thresholds:

- Any non-waivable gate failure in `collecting_evidence` or later pages the gate owner and Release Owner.
- Any `unsafe_evidence`, `hash_mismatch`, or `freeze_expired_or_mutated` pages Security Lead, DPO/privacy owner, Release Owner, and SRE Lead.
- Any active waiver expiring within 48 hours notifies Release Owner and gate owner; expiry pages Release Owner and blocks GO.
- Any production smoke failure pages Launch Commander, Rollback Commander, SRE Lead, Support Lead, Security Lead, and opens an incident.
- Rollback not validated within 15 minutes of abort pages as P0 until `pilot_rollback_completed.v1` is emitted.

Until named rosters exist, alerts may target role aliases from `_observability_baseline.md`. Alert definitions must still be buildable as code/config, with severity, route placeholder, owner role, triggering metric/event, threshold, runbook path, and production-blocking behavior recorded. Production launch remains blocked until those aliases resolve to staffed humans and reachable escalation channels.

## Security and Privacy Requirements

- The gate system must enforce tenant isolation on every `window_id`, `tenant_id`, and `outlet_id` read/write path.
- Evidence artifacts must be private, access-controlled, malware/secret/PII scrubbed, hash-addressed, and immutable after freeze except through append-only correction.
- Evidence correction after freeze creates a new artifact row and freeze version; it never overwrites or deletes the old artifact row.
- Signatures must bind signer identity, signer role, target window/gate, decision, step-up proof, artifact freeze hash, and timestamp.
- Public links, bearer export URLs, provider secrets, access tokens, raw payment data, raw customer PII, and support transcripts are forbidden in evidence and events.
- Abort and rollback must preserve audit rows, idempotency rows, provider webhook ledgers, and evidence artifacts. Cleanup may redact unsafe content only through an audited correction artifact.

## Launch, Rollback, and Support Runbook

This runbook is intentionally buildable with default roles before real humans are assigned. Automation may create incident shells, support templates, escalation records, rollback validations, and dashboard links using role aliases. Any action that enables production ordering, checkout, live payments, live support commitments, or final GO requires named humans and staffed-hour evidence.

Authority matrix:

| Authority | Required role | Required evidence before action |
|---|---|---|
| Launch Commander | Release Owner named in `pilot_launch_windows.launch_commander_id` | Final `go_approved`, freeze age <= 48 hours, staffed support active |
| Rollback Commander | SRE Lead named in `pilot_launch_windows.rollback_commander_id` | `ROLLBACK-001` passed and rollback command access verified |
| Incident Commander | SRE Lead on call, unless delegated in the incident record | Incident ID and paging route active |
| Support Communications Owner | Support Lead named in final minutes | Staffed hours, support queue, refund/escalation authority signed |
| Privacy/Legal Stop Authority | DPO/privacy owner or Finance/legal owner | Unsafe evidence, privacy/legal blocker, or missing signoff |
| Security Stop Authority | Security Lead | Critical/High finding, tenant isolation failure, secret exposure, or auth failure |

Required operational controls:

- `tenant.pilot_launch_enabled`: enables the pilot tenant shell only after GO.
- `tenant.customer_ordering_enabled`: enables customer ordering for the pilot tenant.
- `tenant.checkout_enabled`: enables checkout confirmation.
- `tenant.live_payments_enabled`: enables live payment capture.
- `tenant.browse_only_mode_enabled`: keeps catalog browsing while ordering/payment stays disabled.
- `workers.pilot_order_workers_enabled`: enables order/payment/inventory workers for the pilot cohort.
- `mobile.pilot_release_channel_enabled`: enables pilot mobile runtime/update channel.

First-tenant enablement procedure:

1. Verify the window is `go_approved`, support is staffed for the current launch hours, and blocked decisions are resolved in final minutes.
2. Enable `tenant.pilot_launch_enabled` for the pilot tenant and outlet only.
3. Enable `tenant.browse_only_mode_enabled`; keep `tenant.customer_ordering_enabled`, `tenant.checkout_enabled`, and `tenant.live_payments_enabled` disabled.
4. Run production read-only smoke.
5. Enable ordering and checkout only if read-only smoke passes and support confirms coverage.
6. Enable live payments only if `PAY-001`, `TAX-001`, support refund authority, and finance/legal signoff are current.
7. Run `SMOKE-002` immediately. No wider rollout can start until it passes.

Abort procedure:

1. Set `tenant.customer_ordering_enabled=false`, `tenant.checkout_enabled=false`, `tenant.live_payments_enabled=false`, and `mobile.pilot_release_channel_enabled=false` for the pilot cohort.
2. Set `tenant.browse_only_mode_enabled=true` only if catalog read paths remain safe; otherwise set `tenant.pilot_launch_enabled=false`.
3. Set `workers.pilot_order_workers_enabled=false` and run `corepack pnpm launch:workers:pause -- --window <window_id> --tenant <pilot_tenant_id>`.
4. Preserve audit rows, idempotency rows, provider webhook ledgers, order/payment/inventory reconciliation rows, and evidence artifacts.
5. Open or update the incident, emit `pilot_launch_aborted.v1`, and notify support with the approved customer/operator message.
6. Run rollback validation and emit `pilot_rollback_completed.v1`.

Communication requirements:

- Launch-hour reduction: support publishes the reduced hours to customer, operator, and support surfaces before ordering is enabled.
- Browse-only mode: customer surfaces must show ordering unavailable without exposing internal gate details; operator/support surfaces must show the active reason code.
- Tenant disablement or aborted launch: support must have approved customer, operator, merchant, and internal incident text before the launch window can be marked `closed_phase4_entry` or `aborted_after_enablement`.
- No customer communication may claim production readiness while any required gate is failed, expired, blocked, unsafe, or unresolved.

Support escalation skeleton:

| Severity | Default owner roles | Required first actions | Production GO requirement |
|---|---|---|---|
| P0 | Incident Commander, SRE Lead, Release Owner, Support Lead, Security Lead or privacy/legal stop authority when relevant | Open incident, disable unsafe flags, pause workers when needed, preserve evidence, publish support holding message | Named on-call, staffed support hours, escalation channel, and approved customer/operator/internal text |
| P1 | Gate owner, Release Owner, SRE Lead, Support Lead when customer/operator impact exists | Triage gate/smoke failure, attach artifact, decide retry/abort/NO-GO, update support queue status | Named owner and reachable escalation route |
| P2 | Gate owner and relevant domain lead | Create ticket, attach dashboard/smoke evidence, track before freeze | Role alias acceptable before GO; named owner required for freeze |
| P3 | Gate owner | Backlog improvement or documentation follow-up | Not production launch evidence |

Default rollback triggers:

- Production smoke failure, live payment capture failure, stuck-order worker backlog above launch threshold, tenant isolation/auth failure, unsafe evidence, secret exposure, support unavailable during launch hours, or unresolved P0/P1 incident.
- Any rollback trigger must prefer safe disablement over partial traffic continuity. Browse-only mode is allowed only when catalog read paths are proven safe and support communications are ready.

Wider rollout after `SMOKE-002`:

- Hold at one tenant and one outlet for at least 24 staffed pilot hours after `SMOKE-002` passes.
- Expansion requires no P0/P1 incidents open, no expired waivers, no unsafe evidence, rollback validation within 15 minutes, support backlog within SLA, and Release Owner + SRE Lead + Support Lead approval.
- Ramp may add only one tenant or one outlet per approval step until Phase 4 exit gates are evaluated. Phase 5 planning cannot mark `EXIT-001` passed by waiver.

## Test Requirements

Required automated and manual verification:

| Test ID | Coverage |
|---|---|
| `V2-023-PERM-001` | Permission denial for unauthorized create/update/run/waive/freeze/approve/abort/close actions |
| `V2-023-SIGN-001` | Signer identity, signer role, step-up proof, target binding, duplicate signature, and missing signature validation |
| `V2-023-STATE-001` | Every valid gate-status transition and invalid transition in the transition table |
| `V2-023-STATE-002` | Every valid launch-window transition and invalid transition in the transition table |
| `V2-023-RUNNER-001` | Runner exit-code matrix for pass, threshold fail, command crash, timeout, invalid schema, stale evidence, invalid waiver, expired waiver, valid waiver, valid not-in-scope, and hash mismatch |
| `V2-023-WAIVER-001` | Non-waivable failure cannot become `waived_active`; scoped waiver requires signers, expiry, and compensating control |
| `V2-023-SCOPE-001` | Feature-removal waiver disables feature flags, marks dependent gates `not_in_scope`, and reverts to `not_evaluated` when reclassified into scope |
| `V2-023-EVIDENCE-001` | Missing, unreachable, unsafe, public, stale, hash-mismatched, mutable-after-freeze, missing ACL, and append-only correction cases |
| `V2-023-FREEZE-001` | Freeze expiry at 48 hours, launch slip re-run, re-freeze versioning, and GO rejection on expired freeze |
| `V2-023-ABORT-001` | Production smoke failure disables tenant/payment/checkout/mobile flags, pauses workers, preserves audit/idempotency rows, emits events, and opens incident |
| `V2-023-ANALYTICS-001` | Required events emit correct schema, no raw PII/secrets, dashboard tiles update, and alert thresholds fire |
| `V2-023-ROLLOUT-001` | First-tenant enablement sequence, browse-only fallback, support communication, 24 staffed-hour hold, and one-tenant/outlet ramp limit |

## Production Traffic Gates

Production traffic remains gated until evidence exists for:

- App-store accounts, App Store Connect, Google Play, EAS organization, submit profiles, runtime/channel compatibility, privacy disclosures, and release-build device smoke.
- Provider credentials and live/sandbox mappings for payment, notifications, ERP, store-edge, observability, and support systems.
- Support staffing, launch-hour coverage, refund authority, stuck-order authority, and escalation channels.
- Payment, tax, GST, DPIIT/legal, DPO/privacy, and app-store privacy approvals.
- Staging smoke, production smoke after first tenant enablement, rollback drill, dashboards, alert routes, and evidence bundle freeze.

## Acceptance Criteria

Source of truth, permissions, and audit:

- `readiness-gates.yaml` contains every gate row above with all required fields, and the database records preserve the same gate snapshot for the window.
- Every state-changing action listed in the permission table is denied without the required actor role, object-level `window_id` authorization, request ID, and audit row.
- Waiver approval, freeze, final approval, abort, rollback completion, and reopen after freeze are denied without fresh target-bound step-up proof.
- Final launch minutes must name the human assigned to each required role. Role titles alone are insufficient for production GO.

Runner and lifecycle:

- The gate runner implements the command shape, JSON result schema, timeout/retry behavior, artifact hashing, and exit-code matrix in this spec.
- The runner exits non-zero when any non-waivable gate is missing, failed, expired, unsafe, hash-mismatched, stale, or waived.
- The runner may exit zero for `waived_active` only when the gate row allows the waiver, required signers approved it, the waiver is unexpired, and compensating controls are present.
- The runner may exit zero for `not_in_scope` only when `SCOPE-001` proves the feature is removed from pilot scope and related flags are disabled.
- State-machine tests prove every valid and invalid gate-status and launch-window transition.

Evidence, security, and privacy:

- Evidence artifacts are private, ACL-controlled, scrubbed, SHA-256 hashed, retained, and immutable after freeze except through append-only correction.
- Hash mismatch, unsafe evidence, public evidence links, missing signer, missing ACL, and mutation-after-freeze keep the window `NO-GO`.
- Final evidence freeze expires after 48 hours. A launch slip beyond the freeze window requires re-run, re-scrub, re-freeze, and re-approval.
- Events and dashboard data contain no raw customer PII, secrets, provider tokens, raw payment identifiers, or raw support transcripts.

Operational readiness:

- The Launch Commander, Rollback Commander, Incident Commander, Support Communications Owner, privacy/legal stop authority, and security stop authority are named before GO.
- Tenant enablement, browse-only fallback, checkout disablement, live-payment disablement, worker pause, mobile channel halt, incident creation, and rollback validation are tested before GO.
- Production smoke failure proves the abort path disables pilot traffic, pauses workers, preserves audit/idempotency/provider evidence, emits events, opens an incident, and notifies support.
- Customer/operator/support communication criteria exist for launch-hour reduction, browse-only mode, tenant disablement, and aborted launch.
- Wider rollout holds at one tenant/outlet for at least 24 staffed pilot hours after `SMOKE-002` passes and cannot expand with open P0/P1, expired waiver, unsafe evidence, failed rollback validation, or support backlog breach.
- Phase 4 exit is tracked separately from Phase 4 entry and cannot block first-tenant enablement.

## Resolved Defaults

- V2-023-OQ-001 default: use the deterministic pilot defaults in this spec unless `SCOPE-001` records a signed override.
- V2-023-OQ-005 default: substitutions and cold-chain SKUs are disabled unless V2-059 is accepted, scoped, and launch-gated.
- SRE-SUPPORT-DEFAULTS default: build conservative role-based runbooks, severity classes, escalation skeletons, alert thresholds, rollback/kill-switch controls, smoke placeholders, and artifact manifest formats now; replace placeholders with named staffed rosters and real environment evidence before production GO.

## BLOCKED DECISION

Owner: Founders + Release Owner + Mobile Lead.

Required decision: Name the Apple Developer, App Store Connect, Google Play, EAS organization, release approval owner, and Google Play closed-testing applicability for the pilot.

Engineering gate: `MOBILE-001`, `MOBILE-002`, final freeze, and `record_go_no_go` must fail closed until the decision is recorded in final launch evidence.

## BLOCKED DECISION

Owner: Support Lead + Release Owner + Founders.

Required decision: Name staffed support hours, launch-hour limits, refund authority, stuck-order escalation authority, and the support communications owner for the pilot.

Engineering gate: `SUPPORT-001`, first-tenant enablement, launch-hour waiver approval, and `record_go_no_go` must fail closed until the decision is recorded in final launch evidence.

## BLOCKED DECISION

Owner: DPO/privacy owner + Finance/legal owner + Founders.

Required decision: Name the DPO/privacy owner and finance/legal owner for DPDP, P-Reg, evidence scrub, DPIIT/GST/payment/privacy signoffs, and privacy/legal stop authority.

Engineering gate: `PRIV-001`, `TRUST-001`, `EVIDENCE-001`, final freeze, and `record_go_no_go` must fail closed until the decision is recorded in final launch evidence.

## Definition of Done

Implementation contract is done only after the blocked decisions are resolved and the gate manifest, database source of truth, permission model, gate runner, evidence bundle validation, waiver enforcement, approval workflow, production smoke abort workflow, analytics, dashboards, alerts, support communication, and rollback workflow are implemented and verified against this matrix.

Production launch is done only when `EVIDENCE-001` passes and final go/no-go minutes are signed.

