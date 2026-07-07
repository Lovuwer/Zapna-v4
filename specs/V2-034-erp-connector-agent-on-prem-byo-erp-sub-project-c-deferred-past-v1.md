spec_id: V2-034
title: V2-034: Generic ERP/POS Local Agent Transport - Optional/Later Disabled Scaffold
contract_status: Design reference only; reserved with no implementation in this phase
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-034-erp-connector-agent-on-prem-byo-erp-sub-project-c-deferred-past-v1.md
worker_source: blocked_unblock_work/V2-034
generated_at: 2026-06-13

# V2-034: Generic ERP/POS Local Agent Transport - Optional/Later Disabled Scaffold

## Metadata And Readiness

| Field | Value |
|---|---|
| spec_id | V2-034 |
| source_spec | `specs_v2/V2-034-erp-connector-agent-on-prem-byo-erp-sub-project-c-deferred-past-v1.md` |
| generated_at | 2026-06-13 |
| phase1_mapping | Optional/later BYO-ERP transport; not a Phase 1 launch dependency |
| phase1_dependency_status_after | Not required for first Phase 1 BYO-ERP build |
| agent_contract_status_after | Design-reference/reserved-only for this phase; no API, route, worker, installer, flag, event, or capability implementation is authorized until a future accepted spec reopens V2-034 |
| production_enablement_status_after | Blocked until installer signing, OS support, secret/cert storage, tenant registration, update/rollback, support ownership, observability, security review, and tenant signoff gates pass |
| production_tenant_installs | Forbidden until every production gate in this spec passes |
| live_local_erp_target_access | Forbidden until the OS/platform and security blocked decisions are closed |
| canonical_transport_modes | `manual_upload`, `file_drop`, `local_agent`, `direct_erp_http_api` |
| default_phase1_transport | `manual_upload` file upload/manual export |
| optional_future_transport | `file_drop` and `local_agent` for approved local/private read-only source adapters, disabled and future-gated |
| forbidden_transport | `direct_erp_http_api` in V2-034; direct public ERP access is forbidden and any direct ERP HTTP/API path is future numbered scope |
| forbidden_authority | Live ERP checkout authority and ERP writeback |

## Summary

V2-034 defines the optional generic merchant-local agent transport for later BYO-ERP source adapters. It is not required for the first BYO-ERP implementation. The first build uses `manual_upload` file upload/manual export, deterministic validation, human review, canonical activation in Zapna, and read-only reconciliation.

The agent contract is design-reference/reserved-only for this phase. No V2-034 API, route, worker, installer, flag, event, capability, staging scaffold, or mock local-target implementation is authorized until a future accepted spec explicitly reopens this work. It can later describe moving sanitized source responses between a merchant-local ERP/POS environment and Zapna without exposing the source system to the public internet. Adapter/source selection, parser conformance, and certification are owned by V2-032/V2-033. Production tenant installs, live local target access, checkout authority, writeback, and paid-tenant enablement remain blocked until every gate in this spec passes.

## Goals

- Reclassify V2-034 as optional/later rather than a blocker for Phase 1 BYO-ERP.
- Preserve a hardened design reference for future merchant-local transport.
- Reserve default-off global and tenant flag names only as future names; they must be registered as `reserved_no_implementation_until_future_spec` and must not be implemented in this phase.
- Forbid direct public ERP access, inbound tunnels, port forwarding, and public Tally/ERP endpoints.
- Forbid live ERP checkout authority, ERP writeback, voucher push, stock mutation, ledger mutation, and tax document push.
- Keep the agent transport-only: local execution, redaction, idempotency, response buffering, health, audit, update, rollback, and revocation.
- Gate production enablement on installer signing, OS support, secret/certificate storage, tenant registration, update/rollback, support readiness, and security review.
- Keep `direct_erp_http_api` integrations, whether vendor-hosted or merchant-hosted, including Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe, plus Zapna-owned connector marketplace/catalog behavior, connector publication, connector billing, and third-party connector runtime loading out of V2-034.

## Non-Goals

- No requirement for the first BYO-ERP build.
- No replacement for V2-029 `manual_upload` file upload/manual export transport.
- No ERP mapping, AI mapping, import validation, canonical apply, sync scheduling, reconciliation semantics, checkout behavior, refund behavior, tax behavior, or voucher writeback.
- No cloud-to-ERP public network access.
- No `direct_erp_http_api` policy or credential flow, whether vendor-hosted or merchant-hosted, including Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe. These integrations are future numbered scope outside this local-agent transport contract.
- No Zapna-owned connector marketplace/catalog listing, publication, review, billing, ratings, or public distribution. Odoo Apps, Frappe Marketplace, TallyShop, and vendor app-store install paths are also outside V2-034.
- No arbitrary local command execution, shell execution, database connection, script execution, or adapter plugin execution outside a closed allowlist.
- No support path to retrieve raw ERP payloads.
- No OS-specific implementation claim without official/current documentation review during implementation.

## Phase 1 Operating Model

1. Phase 1 BYO-ERP starts without V2-034 by using `manual_upload` file upload/manual export through V2-029 and adjacent import/mapping/review specs.
2. V2-034 code must not be implemented in this phase, even behind disabled flags, and must not be required by manual upload/export flows.
3. Agent registration, install, polling, update, allowlist, recovery, and revocation APIs are reserved names only in this phase. They must not be exposed as implementation-ready APIs, staging APIs, or mock APIs until a future accepted spec reopens the work.
4. Any future V2-034 live local-agent read must use outbound-only agent polling and a local signed allowlist.
5. Any write operation remains forbidden unless a future numbered writeback spec explicitly creates a new approved contract and new named production gate. V2-034 must not define or retain a dormant side-effect enablement flag.

### Future Local-Agent Adapter Constraints

V2-034 defines only the generic `local_agent` transport contract. It does not select vendors, certify adapters, approve source dialects, or decide whether a future integration should use a merchant-local agent versus `direct_erp_http_api` integration. Adapter/source selection is registry-owned by V2-032 and certification-owned by V2-033.

Research accessed 2026-06-15 confirms that Tally/TallyPrime supports XML/HTTP integration when the merchant enables the local HTTP server and also supports export of masters/transactions. Tally/TallyPrime may therefore be one future registry-approved local-agent profile. It is not the default platform path, not direct cloud access to Tally, not a public Tally endpoint, and not approval for Import, Execute, voucher/order, ledger, stock, tax-document, or TDL writeback operations.

Open-source Tally connector projects and packages may reduce future implementation effort, but only as candidates. Forking or adapting a candidate requires license review, security review, code provenance review, dependency review, tenant-isolation review, local-only enforcement proof, logging/redaction proof, and removal or hard denial of write-capable APIs before inclusion in an agent bundle.

Any `local_agent` ERP/POS profile must reference an approved V2-032 registry entry and V2-033 certification record before the agent may issue a live read work unit. `direct_erp_http_api` integrations, vendor or merchant OAuth/API-key onboarding, vendor webhooks, and Zapna-owned connector marketplace/catalog behavior are future specs and cannot be enabled by V2-034.

## Dependencies And Order

### Required Before Optional Agent Implementation

| Spec | Needed For |
|---|---|
| V2-001 | CI, packaging, signing evidence, SBOM, release artifact, rollback, and deferred-path guardrails. |
| V2-004 | API auth, tenancy, RLS, idempotency, stable errors, and health envelopes. |
| V2-026 | Step-up and high-risk approval controls for registration, revocation, updates, allowlists, and recovery. |
| V2-048 | Feature flags and kill switches. |
| V2-050 | Versioned API contracts and compatibility policy. |
| V2-051 | Agent event schema registration. |
| V2-052 | Audit retention and safe evidence handling. |
| V2-032 | BYO-ERP mode, source-of-truth policy, and direct-public-access denial. |
| V2-033 | Closed read-only operation vocabulary and adapter DTOs when live adapter transport is used. |

### Conditional Consumers

| Spec | Relationship |
|---|---|
| V2-036 | May consume V2-034 only for future registry-approved local-agent source snapshots. Manual upload/export reconciliation must not require V2-034. |
| V2-037 | May hand off to the installer only after agent production gates pass. Default onboarding remains manual upload/export. |
| Future numbered writeback spec and named writeback gate | Required before any side-effecting operation. V2-034 does not authorize writeback by itself and provides no dormant writeback flag. |

## Roles, Owners, And Approval Authorities

| Area | Accountable owner | Approval authority | Required evidence |
|---|---|---|---|
| Scope, tenant eligibility, and merchant consent copy | BYO-ERP Product Owner | BYO-ERP Product Owner and Support Operations Lead | Approved rollout brief, tenant eligibility checklist, merchant-facing consent text, and signoff artifact. |
| Cloud API, data model, worker ownership, migrations, and compatibility | Integrations Engineering Owner | Integrations Engineering Owner and Architecture Reviewer | Versioned API schema, migration plan, rollback plan, compatibility matrix, and contract-test report. |
| Agent runtime, installer, update, rollback, and release artifacts | Release Engineering Owner | Release Engineering Owner and Security Engineering Owner | Signed installer/update artifacts, SBOM, checksum manifest, rollback drill result, and artifact provenance record. |
| Keys, certificates, allowlists, scrubber, privacy, and platform controls | Security Engineering Owner | Security Engineering Owner | Threat model, key ceremony record, signing-key separation proof, redaction fixture report, platform security review, and incident playbook. |
| SLOs, dashboards, alerts, queues, incident response, and drills | SRE Owner | SRE Owner and Support Operations Lead | Dashboard links, alert rules, runbook links, on-call routing, kill-switch drill, revocation drill, update rollback drill, and incident drill report. |
| Support recovery, case enforcement, and merchant-visible status | Support Operations Lead | Support Operations Lead and Security Engineering Owner | Support runbook, case taxonomy, diagnostic bundle schema, escalation path, access review, and support training record. |
| Events, metrics, data quality, and privacy-safe analytics | V2-051 Event Platform Owner plus producer owner | V2-051 Event Platform Owner, producer owner, and privacy approver | V2-051 event registration, metric registry entries, privacy class approval, data quality checks, and dashboard ownership. |

No production gate can be self-approved. Support Operations is accountable for the support gate; Tenant Success and SRE are required approvers where tenant communications or operational readiness are affected. Zapna Product/Integrations may co-approve rollout scope, but cannot substitute for merchant signoff. Every gate record must include owner, approver, artifact URI, timestamp, result, exception list, and rollback owner. Missing evidence fails closed with `erp_agent_production_gate_missing`.

Repo default: production gate records must include `gate_id`, `spec_id`, `decision_id`, `owner_role`, named owner or approved team, approver actor or role, decision state, approval scope, artifact URI, artifact hash where applicable, timestamp, expiry/review date, rollback owner, exception list, and verification result. Missing, stale, rejected, expired, or placeholder records fail closed.

Repo-local spec text may clarify defaults, fail-closed behavior, required fields, and evidence shapes, but it is not human approval, platform proof, production credential evidence, production smoke evidence, or gate closure.

## Functional Requirements

- FR-034-001: Agent functionality must default off behind `erp_agent.enabled=false` and `erp_agent.tenant_enabled=false`.
- FR-034-002: Manual upload/export flows must not depend on V2-034 services, APIs, install state, flags, or health.
- FR-034-003: Agent registration intents must be tenant-scoped, actor-scoped, single-use, short-lived, and require step-up.
- FR-034-004: Bootstrap must bind tenant, install id, adapter profile, machine fingerprint hash, public key reference, installer version, allowlist version, and OS inventory.
- FR-034-005: Agent communication must be outbound HTTPS long polling only.
- FR-034-006: The agent must not require inbound firewall rules, public IPs, NAT rules, port forwarding, reverse tunnels, or public ERP endpoints.
- FR-034-007: Each poll response may contain zero or one work unit.
- FR-034-008: Work units must be signed with a cloud work-unit signing key separate from code-signing and allowlist-signing keys.
- FR-034-009: The agent must verify work-unit signature before parsing business fields.
- FR-034-010: The agent must verify each work unit against an agent-resident signed allowlist before touching a local target.
- FR-034-011: Cloud polling alone must not install, replace, or expand the local allowlist.
- FR-034-012: Allowlist changes require signed bundle verification, local or tenant approval, audit, and rollback.
- FR-034-013: Every local-agent target must refuse non-local/public exposure using the platform checks in this spec and must remain mock-only until BLOCKED DECISION BD-034-001 and the relevant registry/certification gates are closed.
- FR-034-014: Agent-managed `file_drop` transport must prove the directory is local, ACL-restricted, and not network-shared before production enablement.
- FR-034-015: The agent must not execute shell commands, arbitrary HTTP requests, database connections, scripts, or adapter code outside the closed operation vocabulary.
- FR-034-016: Work units must include a support-safe request reference, tenant id, agent install id, operation class, non-authoritative idempotency record references, request hash, issued time, expiry, max payload bytes, and signature.
- FR-034-017: The agent must reject a work unit if tenant, install, certificate/token claims, and local config do not all match.
- FR-034-018: Local idempotency must return cached responses for duplicate keys with the same server canonical `request_hash` and reject mismatched hashes through the V2-004 conflict authority; when surfaced through HTTP, the response is `409 idempotency.key_reuse`. Local cache and audit metadata may retain reserved `erp_agent.*` scopes and safe hash references, but must not define a BYO-specific mismatch code.
- FR-034-019: Results must be scrubbed inside the agent before any network egress.
- FR-034-020: Scrub failure must drop the payload, return safe error metadata, and never send raw payload bytes.
- FR-034-021: Local and cloud logs must exclude raw request parameters, raw response bodies, access tokens, certificates, private keys, proxy credentials, ERP payloads, and voucher bodies.
- FR-034-022: Agent runtime must run with least privilege after install.
- FR-034-023: Proxy credentials and agent secrets must be stored only through the approved platform secret/certificate storage named in the platform matrix; if the platform row is not approved, proxy configuration and live target access are forbidden.
- FR-034-024: If cloud is unreachable after local execution, the agent must persist the scrubbed response envelope in an encrypted local buffer and retry with the same opaque `Idempotency-Key` header and identical response request hash.
- FR-034-025: Update notices may be delivered by poll, but applying updates requires signed bundle verification, approval, health proof, and rollback.
- FR-034-026: Revocation must be checked before polling and before work-unit execution.
- FR-034-027: Revocation disables authority without deleting local logs, queues, or audit evidence.
- FR-034-028: Support recovery must provide only redacted queue status, retry, response export, cert rotation, re-pair, revoke, and rollback operations with reason capture.
- FR-034-029: Cloud-side workers must derive tenant from trusted install records, not from request bodies or queue payloads.
- FR-034-030: Every state-changing route must emit an audit event before returning success; audit write failure fails the route closed.
- FR-034-031: Every mutating HTTP route, including POST and DELETE, must require an opaque `Idempotency-Key` header and use the shared V2-004 `idempotency_record` primary key `(tenant_id, scope, key)`, where `scope` is the reserved server-derived `erp_agent.*` operation scope and `key` is the opaque header. Exact server canonical `request_hash` replay returns the stored response while the record is retained; duplicate same key with a different server canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`. Request IDs, correlation IDs, operation IDs, and domain identifiers are excluded from idempotency scope, hash, replay, and conflict authority.
- FR-034-032: Every admin/operator route must enforce tenant-scoped object authorization from the trusted session and RLS; route bodies cannot choose a tenant.
- FR-034-033: Every agent route must authenticate with tenant/install-bound mTLS plus a short-lived agent token; tenant and install in the body are cross-check fields only.
- FR-034-034: The cloud must accept a buffered response after revocation only when the work unit was issued before `revoked_at`, the agent recorded `execution_started_at` before `revoked_at`, the response is scrubbed, and it arrives within the response retention window; otherwise it must be dropped with audit.
- FR-034-035: V2-036 and V2-037 must call the production gate API before enabling live agent onboarding, installer handoff, or live work-unit issuance; absence or failure of the gate returns `erp_agent_production_gate_missing`.
- FR-034-036: Merchant admin UX must show agent status, last seen, active allowlist summary, update/allowlist approvals, revoked/disabled state, support recovery history, and the exact consent text accepted by the actor.
- FR-034-037: Each live local-agent profile must reference an approved V2-032 registry adapter profile, a current V2-033 certification record, and a signed local allowlist before any work unit can touch a local target.
- FR-034-038: Agent allowlists must forbid every ERP/POS side-effecting operation, including Import, Execute, voucher/order creation, ledger mutation, stock mutation, tax-document push, generated mutation files, and deployment operations, unless a later signed writeback spec explicitly authorizes them.
- FR-034-039: Open-source connector code cannot be bundled, forked, or adapted until license, security, provenance, dependency, tenant-isolation, local-only, logging/redaction, and write-surface reviews are approved and attached to the adapter profile.
- FR-034-040: Vendor-specific adapter profile fields are owned by V2-032/V2-033. V2-034 stores only the registry/certification references, local/private target constraints, allowlist bundle id, read-only operation classes, and local-agent production gate evidence needed to execute transport safely.
- FR-034-041: `direct_erp_http_api` transport, vendor or merchant OAuth/API-key onboarding, vendor webhook receivers, Zapna-owned connector marketplace/catalog listing, connector publication, connector billing, connector ratings, and third-party connector runtime loading are future-scope and cannot be enabled by any V2-034 flag.
- FR-034-042: V2-034 must reject any `erp_agent.write_operations_enabled` configuration key as permanently invalid. Future writeback requires a new numbered spec, a new named writeback production gate, new tests, and explicit owner approval.

## Domain Invariants

- V2-034 is transport only.
- V2-034 is optional/later for Phase 1.
- Local ERP is never exposed to the public internet.
- One agent install belongs to one tenant and one approved adapter profile.
- One work unit executes at a time per agent install.
- Operation classes are closed by V2-033 and constrained again by the local signed allowlist.
- Cloud can request only operations already present in the signed local allowlist.
- Raw payloads never appear in local logs, cloud logs, metrics, traces, audit events, update metadata, or support exports.
- A feature flag may stop new work units but cannot hide install records, audit summaries, recovery actions, or revocation controls.
- Agent update and allowlist update are separate trust domains.
- The agent has no authority over checkout, reservation, refund, payment, invoice, tax, fulfillment, or ERP writeback behavior.
- Adapter research, source-code availability, or vendor API documentation is not production approval. Missing merchant fixtures, signed owner approval, production credentials, support readiness, or platform proof keeps live target access blocked.

## Source Of Truth And State Ownership

Zapna cloud is the source of truth for registration intents, install identity, certificate state, bundle versions, work-unit lifecycle, response acceptance, health summaries, audit events, feature gates, and production enablement. The local agent is source of truth only for its encrypted local config, local idempotency cache, local response buffer, local audit queue, last-applied bundle metadata, and platform proof gathered from its host. Local state cannot override cloud revocation, tenant entitlement, feature flags, or production gates.

Cloud workers must derive `tenant_id`, `agent_install_id`, `adapter_profile_id`, bundle versions, and capabilities from trusted install records. Request bodies, queued work payloads, or local config may repeat those values only for cross-checking. `manual_upload` remains an independent transport and must not read V2-034 install state.

### Future-Only Cloud Data Model Reference

This section is a reserved design reference only. No V2-034 table, migration,
queue, worker, install-state store, or cloud data-model scaffold is authorized
in the current phase; executable schema work requires a future accepted
numbered spec or ADR that reopens V2-034.

Every cloud table includes `created_at`, `updated_at`, `created_by_actor_id` when a human actor exists, `created_by_service`, `tenant_id`, `row_version`, and an append-only audit pointer. RLS policy must scope all tenant rows by `tenant_id`; service-only routes must use route-bound service capabilities and cannot bypass object checks.

| Entity | Required fields | Statuses and transitions | Constraints, indexes, retention, rollback |
|---|---|---|---|
| `erp_agent_registration_intent` | `intent_id`, `tenant_id`, `actor_id`, `actor_role`, `step_up_token_id`, `target_capability`, `adapter_profile_id`, `requested_platform_family`, `pairing_code_hash`, `pairing_code_salt_id`, `expires_at`, `consumed_at`, `cancelled_at`, `status`, `reason`, `merchant_consent_version`, `idempotency_record_scope`, `idempotency_record_ref_hash` | `active -> consumed`, `active -> cancelled`, `active -> expired`; no other transitions. | Unique active intent per `tenant_id + actor_id + adapter_profile_id`; no raw-key uniqueness because replay/conflict authority is shared `idempotency_record`; `expires_at <= created_at + 10 minutes`; retain 90 days redacted metadata; rollback cancels active intents and leaves audit. |
| `erp_agent_install` | `agent_install_id`, `tenant_id`, `adapter_profile_id`, `machine_fingerprint_hash`, `platform_family`, `platform_version`, `installer_version`, `agent_version`, `api_version`, `work_unit_schema_version`, `allowlist_bundle_id`, `update_bundle_id`, `cert_id`, `status`, `last_seen_at`, `revoked_at`, `revoked_by`, `revocation_reason`, `production_gate_record_id` | `pending_bootstrap -> active_staging`; `active_staging -> active_production` only after gates; any active state -> `disabled_by_flag` or `revoked`; `update_pending -> active_*` or `rollback_required`; `revoked` is terminal. | Unique active install per `tenant_id + adapter_profile_id + machine_fingerprint_hash`; index `tenant_id,status,last_seen_at`; retain install and status history for audit retention period; rollback restores prior `agent_version`, `allowlist_bundle_id`, and `update_bundle_id` but not a revoked status. |
| `erp_agent_certificate` | `cert_id`, `tenant_id`, `agent_install_id`, `subject`, `public_key_fingerprint`, `issuer_key_id`, `serial_number`, `not_before`, `not_after`, `status`, `rotated_from_cert_id`, `revoked_at`, `revocation_reason` | `issued -> rotating -> rotated`; `issued/rotating -> revoked`; `issued -> expired`. | Subject must include tenant and install; one current non-revoked cert per install; cert overlap during rotation max 24 hours; retain certificate metadata and revocation proof for audit retention period. |
| `erp_agent_allowlist_bundle` | `allowlist_bundle_id`, `tenant_id`, `adapter_profile_id`, `schema_version`, `operations`, `target_constraints`, `max_payload_bytes`, `bundle_hash`, `signature`, `signing_key_id`, `approved_by_actor_id`, `approved_at`, `approval_case_id`, `status`, `previous_bundle_id` | `draft -> approved -> active -> superseded`; any non-active -> `revoked`; failed apply leaves previous active. | Operation classes must be a subset of V2-033 read-only vocabulary; signing key cannot equal work-unit or update key; retain prior active bundle for rollback. |
| `erp_agent_update_bundle` | `update_bundle_id`, `platform_family`, `agent_version`, `api_min_version`, `api_max_version`, `artifact_uri`, `artifact_sha256`, `sbom_uri`, `manifest_signature`, `signing_key_id`, `approved_by_actor_id`, `approved_at`, `status`, `previous_update_bundle_id`, `rollback_bundle_id` | `draft -> approved -> offered -> applied`; `applied -> rolled_back`; failed health proof creates `rollback_required`. | Code/update signing key is separate from work-unit and allowlist keys; artifact hash immutable; rollback bundle required before approval. |
| `erp_agent_work_unit` | `work_unit_id`, `tenant_id`, `agent_install_id`, internal `request_id`, `request_ref`, `operation_class`, `operation_name`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `request_hash`, `payload_ref`, `issued_at`, `expires_at`, `max_payload_bytes`, `signature_key_id`, `signature`, `status`, `attempt_count`, `last_error_code` | `queued -> issued -> completed`; `queued/issued -> expired`, `rejected`, `cancelled`, or `dropped`; no transition from terminal states. | At most one non-terminal work unit per install; `expires_at <= issued_at + 5 minutes`; no domain uniqueness on raw idempotency values; internal `request_id` remains only in tenant-internal RLS DB/outbox/audit storage; wire, analytics, and support surfaces expose `request_ref` or `request_id_hash`; retain redacted metadata 180 days. |
| `erp_agent_response` | `response_id`, `work_unit_id`, `tenant_id`, `agent_install_id`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `request_hash`, `response_hash`, `scrubbed_payload_ref`, `safe_metadata`, `execution_started_at`, `execution_finished_at`, `received_at`, `status`, `drop_reason`, `buffered_after_revocation` | `received -> accepted`; `received -> duplicate`, `rejected`, or `dropped`. | One accepted response per work unit; accept after revocation only under FR-034-034; retain scrubbed response artifacts 14 days unless a downstream import spec takes ownership. |
| `erp_agent_health_snapshot` | `health_snapshot_id`, `health_report_id`, `tenant_id`, `agent_install_id`, `reported_at`, `agent_version`, `platform_family`, `platform_version_hash`, `allowlist_bundle_id`, `update_bundle_id`, `queue_depth`, `oldest_buffer_age_seconds`, `last_poll_status`, `cert_days_remaining`, `local_audit_status`, `redaction_status`, `safe_error_counts` | Append-only snapshots; current summary is latest valid snapshot. | `health_report_id` is business/correlation metadata only and may not be required to equal or derive the `Idempotency-Key` header; `health_snapshot_id` is server-generated after acceptance; no raw ERP paths, payloads, hostnames, usernames, IPs, secrets, or proxy credentials; retain snapshot summaries 90 days. |
| `erp_agent_audit_event` | `audit_event_id`, `tenant_id`, `agent_install_id`, `actor_id`, `service_name`, `case_id`, `event_type`, `target_type`, `target_id`, `decision`, `reason_code`, `safe_details`, internal `request_id`, `source_ip_hash`, `created_at` | Append-only only. | Required for every state change and every denied security decision; internal `request_id` remains only in access-controlled tenant-internal audit storage; support exports use `request_id_hash` or redacted audit references; no raw payloads; retention per V2-052 with local redacted copy max 90 days. |
| `erp_agent_production_gate_record` | `gate_record_id`, `tenant_id`, `agent_install_id`, `gate_name`, `owner`, `approver`, `artifact_uri`, `result`, `evaluated_at`, `expires_at`, `exceptions`, `rollback_owner` | `pending -> passed` or `failed`; `passed -> expired` when evidence ages out. | All required gates must be current and passed before `active_production`; missing gate fails closed. |

### Local Stores

| Store | Required contents | Protection | Capacity and retention |
|---|---|---|---|
| `local_config` | Install id, tenant id hash, adapter profile id, current cert reference, cloud base URL allowlist, current bundle ids, feature flags cache, and platform proof digest. | Platform-approved secret/config storage from the OS matrix; encrypted at rest; readable only by the agent service account. | Deleted on uninstall except redacted audit export chosen by merchant; stale cache cannot authorize work when cloud revocation is known. |
| `local_idempotency_cache` | Idempotency scope, key, request hash, response hash, terminal status, and expiry. | Encrypted at rest; integrity checked on startup. | 14 days; corruption causes fail-closed and support-visible audit. |
| `local_response_buffer` | Scrubbed response envelope, safe metadata, execution timestamps, retry count, next retry time, and response hash. | AES-256-GCM or platform equivalent with key in approved secret store; no raw payloads. | Max 1 GiB or 10,000 responses, whichever comes first; max age 14 days; disk-full stops new work before local execution. |
| `local_audit_queue` | Redacted local security and operations events waiting for cloud acknowledgement. | Encrypted at rest; append-only; tamper-evident hash chain. | 90 days local max; audit write failure blocks local target execution. |
| `local_bundle_rollback` | Prior allowlist/update bundle metadata, hashes, and health proof. | Same as local config; signed bundles remain immutable. | Keep current plus previous two active bundles; remove older bundles after cloud acknowledgement. |

### Migrations And Rollback

Schema migration guidance is reserved design reference only in this phase. No V2-034 migration, disabled scaffold release, staging install, or work-unit table is authorized until a future accepted spec reopens implementation. Future migration rollback must disable `erp_agent.enabled`, stop work-unit issuance, preserve audit rows, cancel active registration intents, and keep install/cert/bundle records readable. Destructive migrations require a separate release gate and cannot run while any install is `active_production`.

## Future-Only API Contracts Reference

These API contracts are reserved for later design review only. No V2-034 API
route, API stub, generated route client, route test, mock endpoint, or
installer handoff is authorized in the current phase.

### Common API Envelope

All routes are versioned under `/v1`, use `Content-Type: application/json`, return `application/json`, and include opaque `X-Zapna-Request-Ref` derived from the internal request id. Every mutating HTTP route, including POST and DELETE, requires an opaque `Idempotency-Key` header and uses the shared V2-004 `idempotency_record` primary key `(tenant_id, scope, key)` with V2-034's reserved server-derived `erp_agent.*` route scopes. Exact server canonical `request_hash` replay returns the stored response while the record is retained; duplicate same key with a different server canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`. `X-Request-Id`, `X-Correlation-Id`, operation IDs, `health_report_id`, and other domain identities are generated or business correlation only and are excluded from idempotency scope, hash, replay, and conflict authority. `/v1/agent/health` requires the opaque header when it creates a health snapshot, but the header value must not be required to equal `health_report_id` or any deterministic value derived from `agent_install_id`, `reported_at`, or health digest; the server returns a generated `health_snapshot_id` only after acceptance. Admin/operator routes authenticate with user session auth, tenant-scoped capability checks, and target-bound step-up for protected actions. Agent routes authenticate with mTLS client certificate plus short-lived agent token, both bound to `tenant_id` and `agent_install_id`.

Uniqueness constraints on registration intents, installs, work units, responses, and health snapshots are separate data-integrity guards and do not replace the shared idempotency framework.

Success response envelope:

```json
{
  "request_ref": "opaque-support-safe-reference",
  "schema_version": "erp_agent.v1",
  "data": {},
  "warnings": []
}
```

Stable error body:

```json
{
  "request_ref": "opaque-support-safe-reference",
  "error": {
    "code": "erp_agent_signature_invalid",
    "message": "Stable support-safe message",
    "retryable": false,
    "target": "work_unit",
    "safe_details": {}
  }
}
```

Stable V2-034 domain error codes: `erp_agent_disabled`, `erp_agent_tenant_disabled`, `erp_agent_registration_expired`, `erp_agent_registration_consumed`, `erp_agent_tenant_mismatch`, `erp_agent_install_mismatch`, `erp_agent_signature_invalid`, `erp_agent_allowlist_invalid`, `erp_agent_operation_not_allowlisted`, `erp_agent_public_erp_forbidden`, `erp_agent_loopback_violation`, `erp_agent_file_share_forbidden`, `erp_agent_pii_scrub_failed`, `erp_agent_revoked`, `erp_agent_cert_invalid`, `erp_agent_cert_rotating`, `erp_agent_proxy_unsupported`, `erp_agent_rate_limited`, `erp_agent_recovery_case_required`, `erp_agent_gate_expired`, and `erp_agent_production_gate_missing`. V2-004 stable idempotency errors, including `idempotency.key_reuse`, remain authoritative for shared idempotency conflicts and are not replaced by V2-034 domain codes.

### Future-Only Route Matrix Reference

This route matrix is reserved for future contract review only. No API route,
controller, mock route, staging endpoint, worker trigger, capability binding,
or installer handoff may be scaffolded or activated from V2-034 in the current
phase.

| Route | Producer and consumer | Auth and permissions | Request schema | Response schema | Status and error behavior | Audit/event |
|---|---|---|---|---|---|---|
| `POST /v1/admin/erp-agents/registration-intents` | Merchant admin UI -> Integrations API | `erp_agent.registration.create`; tenant owner/admin or explicit owner-delegation evidence; Zapna Integrations may co-approve rollout but cannot replace merchant signoff; target-bound step-up required. | `adapter_profile_id`, `requested_platform_family`, `installer_channel`, `reason`, `merchant_consent_version`, optional `expires_in_seconds` max 600. | `intent_id`, one-time `pairing_code_display`, `expires_at`, `installer_download_ref`, `consent_version`. | `201`; `409` if active intent exists; `403` if flags/gates block; `429` on abuse. | Audit `registration_intent_created`; event same name. |
| `DELETE /v1/admin/erp-agents/registration-intents/{intent_id}` | Merchant admin UI -> Integrations API | `erp_agent.registration.cancel`; same tenant and actor or support with case. | Path `intent_id`, body `reason`. | Empty data. | `204`; idempotent if already cancelled; `404` if not visible to tenant. | Audit/event `registration_cancelled`. |
| `POST /v1/agent/bootstrap` | Agent installer -> Integrations API | Pairing code plus install public key; no session; rate limited by tenant and pairing code hash. | `intent_id`, `pairing_code`, `install_public_key`, `csr`, `machine_fingerprint_hash`, `platform_family`, `platform_version_hash`, `installer_version`, `agent_version`, `os_inventory_safe`, `allowlist_bundle_id`. | `agent_install_id`, `cert_id`, `client_certificate_chain`, `agent_token`, `poll_url`, `initial_allowlist_bundle`, `server_time`, `next_poll_after_seconds`. | `201`; consumes intent atomically; `400/403` for expired, consumed, mismatch, unsupported platform, or disabled flag. | Audit/event `bootstrap_succeeded` or `bootstrap_failed`. |
| `POST /v1/agent/poll` | Agent -> Work-unit API | mTLS + agent token; install status active; work flag enabled. | `agent_install_id`, `agent_version`, `api_version`, `allowlist_bundle_id`, `update_bundle_id`, `last_seen_work_unit_id`, `health_digest`, `local_queue_depth`, `server_time_seen_at`. | `poll_result`=`no_work` or `work_unit`; optional `work_unit`; optional `update_notice`; `next_poll_after_seconds`. | `200` with `no_work` when disabled or no work; `403` for revoked/cert invalid; `409` for bundle mismatch; long-poll timeout max 30 seconds. | Event `poll_no_work`, `work_unit_issued`, or `work_unit_rejected`; audit on denied security decisions. |
| `POST /v1/agent/responses` | Agent -> Response API | mTLS + agent token; response must match issued work unit. | Canonical scrubbed response envelope. | `response_id`, `accepted` boolean, `duplicate` boolean, `drop_reason`, `retry_after_seconds`. | `202` accepted; `200` duplicate exact replay; V2-004 `409 idempotency.key_reuse` for same key with different server canonical `request_hash`; `410` dropped after revocation/expiry; never requests raw retry. | Event `response_accepted` or `response_dropped`; audit on drop. |
| `POST /v1/agent/health` | Agent -> Health API | mTLS + agent token. | Health snapshot schema with optional client `health_report_id` as business/correlation metadata only; opaque `Idempotency-Key` header required for snapshot creation and not derived from domain fields. | Server-generated `health_snapshot_id`, `accepted_at`, `server_time`, `gate_state`, optional `safe_actions_required`. | `202`; rejects raw fields with `erp_agent_pii_scrub_failed`; rate limited. | Event `health_received`. |
| `GET /v1/admin/erp-agents/{agent_install_id}` | Admin/support UI -> Integrations API | `erp_agent.install.read`; support requires active case for tenant data. | Path only; query `include` may be `summary`, `health`, `allowlist`, `updates`, `audit_summary`. | Install summary, visible status, health summary, allowlist summary, update status, recovery history, audit summary. | `200`; redacts unsafe fields; `404` if tenant/object unauthorized. | Audit read only when support or operator reads tenant data. |
| `POST /v1/admin/erp-agents/{agent_install_id}/revoke` | Merchant admin/support -> Integrations API | `erp_agent.install.revoke`; step-up; support requires case. | `reason_code`, `reason_text`, optional `case_id`, `merchant_visible_note`. | `agent_install_id`, `revoked_at`, `revocation_event_id`, `buffer_accept_until`. | `202`; terminal and idempotent; blocks polling and execution immediately. | Audit/event `install_revoked`. |
| `POST /v1/admin/erp-agents/{agent_install_id}/updates/approve` | Merchant admin or release workflow -> Integrations API | `erp_agent.install.approve_update`; step-up; release artifact proof required. | `update_bundle_id`, `artifact_sha256`, `approval_case_id`, `merchant_consent_version`, `rollback_bundle_id`. | `approval_id`, `offered_after`, `rollback_bundle_id`, `health_proof_required`. | `202`; `403` if gate/artifact/signature missing; `409` if incompatible. | Audit/event `update_approved`; later `update_applied` or `update_rolled_back`. |
| `POST /v1/admin/erp-agents/{agent_install_id}/allowlists/approve` | Merchant admin/security workflow -> Integrations API | `erp_agent.install.approve_allowlist`; step-up; security approval for expansion. | `allowlist_bundle_id`, `operation_diffs`, `approval_case_id`, `merchant_consent_version`, `previous_bundle_id`. | `approval_id`, `active_after_poll`, `rollback_bundle_id`. | `202`; `403` if operation outside V2-033 or production gate missing; fail closed on signature errors. | Audit/event `allowlist_approved`; later `allowlist_applied`. |
| `POST /v1/operator/erp-agents/{agent_install_id}/recovery-actions` | Support console -> Recovery API | `erp_agent.work_unit.recover`; case required; step-up for revoke/re-pair/cert rotation/rollback. | `case_id`, `action`, `reason_code`, `target_response_id` or `target_bundle_id`, `merchant_notified` boolean. | `recovery_action_id`, `status`, `safe_result`, `requires_followup`. | `202`; allowed actions only: `queue_status`, `retry_scrubbed_response`, `export_redacted_response`, `rotate_cert`, `re_pair`, `revoke`, `rollback_update`, `rollback_allowlist`. | Audit/event `recovery_action_requested` and `recovery_action_completed`. |

## Canonical Schemas

### Work Unit

Work units are signed over the RFC 8785 JSON Canonicalization Scheme representation of every field except `signature`. The signing algorithm is Ed25519 with SHA-256 payload hashes. `key_id` must reference an active `work_unit_signing_key`; work-unit signing keys cannot sign allowlist bundles, update bundles, code artifacts, or certificates.

```json
{
  "schema_version": "erp_agent_work_unit.v1",
  "request_ref": "opaque-support-safe-reference",
  "work_unit_id": "uuid",
  "tenant_id": "uuid",
  "agent_install_id": "uuid",
  "adapter_profile_id": "uuid",
  "operation_class": "v2_033_read_only_class",
  "operation_name": "v2_033_operation_name",
  "idempotency_record_scope": "erp_agent.work_unit.issue",
  "idempotency_record_ref_hash": "sha256:opaque-record-ref",
  "request_hash": "sha256:hex",
  "payload_schema_version": "v2_033_adapter_dto.v1",
  "payload": {},
  "issued_at": "iso8601",
  "expires_at": "iso8601",
  "max_payload_bytes": 262144,
  "signature": {
    "alg": "Ed25519",
    "canonicalization": "RFC8785-JCS",
    "key_id": "work-unit-key-id",
    "value": "base64url"
  }
}
```

The agent must verify signature, key id, clock skew, expiry, tenant/install/cert binding, request hash, payload size, operation class, and local allowlist before parsing operation payload fields. Allowed clock skew is 120 seconds. Expired work units are rejected locally and marked `expired` in cloud.

### Scrubbed Response

```json
{
  "schema_version": "erp_agent_response.v1",
  "request_ref": "opaque-support-safe-reference",
  "work_unit_id": "uuid",
  "tenant_id": "uuid",
  "agent_install_id": "uuid",
  "idempotency_record_scope": "erp_agent.response.submit",
  "idempotency_record_ref_hash": "sha256:opaque-record-ref",
  "request_hash": "sha256:hex",
  "execution_started_at": "iso8601",
  "execution_finished_at": "iso8601",
  "operation_class": "v2_033_read_only_class",
  "status": "succeeded|failed|scrub_failed",
  "safe_metadata": {
    "row_count": 0,
    "duration_ms": 0,
    "local_error_code": "string",
    "schema_version": "string",
    "payload_hash": "sha256:hex"
  },
  "sanitized_payload": {},
  "scrub_proof": {
    "scrubber_version": "string",
    "fixture_set_version": "string",
    "detectors_passed": true
  }
}
```

`sanitized_payload` may contain only V2-033-approved read-only DTO fields or empty data. Raw ERP rows, local paths, hostnames, usernames, IP addresses, phone numbers, emails, access tokens, private keys, proxy credentials, voucher bodies, and free-form diagnostic text are prohibited. If any detector fails or the scrubber cannot classify a field, the agent must set `status=scrub_failed`, drop `sanitized_payload`, and send only `safe_metadata.local_error_code=erp_agent_pii_scrub_failed`.

### Health Snapshot

Health snapshots include only `agent_install_id`, `agent_version`, `api_version`, `platform_family`, `platform_version_hash`, `allowlist_bundle_id`, `update_bundle_id`, `queue_depth`, `oldest_buffer_age_seconds`, `cert_days_remaining`, `last_poll_result`, `local_audit_status`, `redaction_status`, `safe_error_counts`, and `feature_flag_digest`. Hostnames, local usernames, file paths, IP addresses, ERP company names, and raw exception messages are forbidden.

### Allowlist Bundle

Allowlist bundles use `schema_version=erp_agent_allowlist.v1`, Ed25519 signatures, RFC8785 canonicalization, and a dedicated `allowlist_signing_key_id`. Required fields: `allowlist_bundle_id`, `tenant_id`, `adapter_profile_id`, `operation_entries`, `target_constraints`, `max_payload_bytes`, `issued_at`, `expires_at`, `previous_bundle_id`, `approval_id`, `signature`. Each `operation_entry` names `operation_class`, `operation_name`, allowed DTO schema, local target type, maximum rows, maximum duration, and whether a mock-only gate applies. Bundle expansion requires merchant approval plus Security Engineering approval; bundle shrink may be product-approved but still audited. Failed apply keeps the previous active bundle.

### Update Bundle

Update bundles use `schema_version=erp_agent_update.v1` and contain `update_bundle_id`, `platform_family`, `agent_version`, `api_min_version`, `api_max_version`, `artifact_uri`, `artifact_sha256`, `sbom_uri`, `release_notes_safe`, `health_proof_contract`, `rollback_bundle_id`, `code_signing_key_id`, `manifest_signature`, and `approval_id`. Code signing and update manifest signing must use keys separate from work-unit and allowlist keys. The agent applies an update only after signature verification, artifact hash verification, merchant/admin approval, compatibility check, and a successful preflight. If post-update health proof fails within 10 minutes or three polls, the agent rolls back to `rollback_bundle_id` and emits `update_rolled_back`.

## Permissions

| Action | Capability | Step-up | Object boundary | Audit and notes |
|---|---|---|---|---|
| Read install health | `erp_agent.install.read` | No for tenant admin; support case required for support | Tenant and install | Support/operator reads emit audit with case id. |
| Create registration intent | `erp_agent.registration.create` | Yes | Tenant and adapter profile | Pairing code is shown once; rate limited. |
| Cancel registration intent | `erp_agent.registration.cancel` | Yes unless same actor cancels unused intent in same session | Tenant and intent | Emits cancellation event. |
| Revoke install | `erp_agent.install.revoke` | Yes | Tenant and install | Reason required; terminal status. |
| Approve update | `erp_agent.install.approve_update` | Yes | Tenant, install, update bundle | Requires artifact proof and rollback bundle. |
| Approve allowlist | `erp_agent.install.approve_allowlist` | Yes | Tenant, install, allowlist bundle | Expansion requires security approval and visible operation diff. |
| Issue work unit | `erp_agent.work_unit.issue` | Service only | Trusted install record | Human callers forbidden. |
| Submit response | `erp_agent.response.submit` | Agent mTLS/token | Tenant/install/cert/work-unit binding | Scrub proof required. |
| Submit health | `erp_agent.health.submit` | Agent mTLS/token | Tenant/install/cert binding | No raw fields. |
| Recover work unit | `erp_agent.work_unit.recover` | Yes for support actions; service for retry worker | Tenant/install/case | Redacted recovery only; no raw payload export. |
| Read audit summary | `erp_agent.audit.read_summary` | No for tenant admin; support case required for support | Tenant and install | Summary only; raw payload access unsupported. |

## Feature Flags

| Flag | Default | Behavior |
|---|---|---|
| `erp_agent.enabled` | false | Global kill switch for all agent work. |
| `erp_agent.tenant_enabled` | false | Tenant-level enablement for agent transport. |
| `erp_agent.registration_enabled` | false | Allows registration intent creation. |
| `erp_agent.work_units_enabled` | false | Allows cloud to issue read-only work units. |
| `erp_agent.write_operations_enabled` | invalid | Reserved forbidden key. Config schema rejects it in every environment; no dormant side-effect flag is allowed. |
| `erp_agent.update_notices_enabled` | false | Allows update notices; not silent apply. |
| `erp_agent.allowlist_update_enabled` | false | Allows approved allowlist updates. |
| `erp_agent.proxy_config_enabled` | false | Allows proxy configuration after policy approval. |
| `erp_agent.production_enablement_enabled` | false | Requires every production gate to pass before true. |

## Platform And Local Runtime Requirements

Production live local ERP target access is blocked until BD-034-001 closes and a future accepted implementation spec reopens this work. Until then, no disabled scaffold flow, staging/mock local target, installer, or work-unit execution is authorized. The following matrix is design reference for any future platform row proposed for production support.

| Platform family | Production support status | Service model | Secret/cert store | Local-only and ACL checks | Proxy handling | Installer/update requirements |
|---|---|---|---|---|---|---|
| Windows x64 | Candidate, blocked pending BD-034-001 | Windows Service under a dedicated least-privileged local account; no desktop interaction; no inbound listener. | Windows certificate store for client cert; DPAPI or CNG-backed protected storage for tokens/proxy secrets; private key non-exportable where supported. | Reject non-loopback/public ERP targets; reject UNC paths, mapped network drives, reparse points, world-writable directories, and ACLs granting write to non-agent principals; firewall proof must show no inbound rule created by installer. | Explicit proxy only; credentials stored in approved secret store; proxy URL and username redacted in health. | Authenticode-signed MSI/MSIX or equivalent signed package; SHA-256 manifest; SBOM; signed update manifest; rollback package present before update approval. |
| Linux x86_64 | Not production-supported unless BD-034-001 explicitly adds it | systemd service under dedicated unprivileged user; no shell execution; network egress only to Zapna endpoints. | Security-approved root-owned secret store or hardware/OS key store named in the gate record; cert private key non-readable by non-agent users. | Reject non-loopback/public ERP targets; reject NFS/SMB/FUSE/network mounts; require `0700` agent directory and `0600` secrets; no inbound firewall rule. | Explicit proxy only; credentials in approved secret store; no environment-variable secrets in service unit. | Signed package and repository metadata; SHA-256 manifest; SBOM; signed update manifest; rollback package. |
| macOS | Not production-supported unless BD-034-001 explicitly adds it | launchd daemon under dedicated least-privileged account; no user desktop automation. | Keychain item scoped to agent identity; certificate private key non-exportable where supported. | Reject non-loopback/public ERP targets; reject network volumes and permissive ACLs; no inbound listener. | Explicit proxy only; credentials in Keychain; redacted health. | Signed and notarized installer/update package, SHA-256 manifest, SBOM, signed update manifest, rollback package. |
| Container, NAS appliance, shared jump host, or network share | Forbidden | Unsupported | Unsupported | Always rejected | Unsupported | Unsupported |

The agent must prove platform checks at bootstrap and before every live local target execution. If proof is stale for more than 24 hours, missing, or inconsistent with the approved platform row, live work execution fails with `erp_agent_production_gate_missing` or the specific platform error.

## Security And Privacy

### Key And Certificate Lifecycle

| Primitive | Algorithm and canonicalization | Scope | Rotation | Compromise behavior |
|---|---|---|---|---|
| Work-unit signature | Ed25519 over RFC8785 canonical JSON; SHA-256 request hash | Cloud work-unit issuer only | New key introduced with 7-day max overlap; agent trusts active key ids from signed keyset. | Disable `erp_agent.work_units_enabled`, revoke compromised key id, publish key denylist, drop unsigned/old-key work, audit every denial. |
| Allowlist bundle signature | Ed25519 over RFC8785 canonical JSON | Security-approved allowlist publisher | 7-day max overlap; previous active bundle retained for rollback. | Disable allowlist updates, revoke key id, require merchant/security reapproval for next bundle. |
| Update manifest signature | Ed25519 over RFC8785 canonical JSON plus platform code signing | Release Engineering update publisher | Rotation requires release gate and artifact proof. | Disable update notices, revoke update key id, freeze affected bundle versions, run rollback drill. |
| Client certificate | mTLS certificate with tenant/install-bound subject and public key fingerprint | One install | Rotation overlap max 24 hours; old cert becomes `rotated` then invalid. | Revoke install or cert, block poll/execution, require re-pair or cert rotation recovery action. |
| Agent token | Short-lived bearer token bound to cert fingerprint and install id | One install session | Max lifetime 15 minutes; refreshed only over valid mTLS. | Token invalidation follows cert/install revocation; replay rejected. |

Revocation is checked by cloud before poll response generation, by the agent before local execution, and by cloud before response acceptance. If revocation occurs between local execution and response upload, FR-034-034 decides whether the scrubbed buffered response may be accepted. Revocation never deletes audit evidence.

### Abuse Controls

Registration intent creation is limited to 3 active attempts per actor per tenant per hour and 10 per tenant per day. Pairing-code validation is limited to 5 failed attempts per intent and then cancels the intent. Agent poll rate is server-directed with jitter; clients that exceed 2x the assigned poll rate for 10 minutes are throttled. Response submissions are limited to issued work units; unknown work unit responses are dropped and audited. Recovery actions require case id, reason code, support capability, and step-up for any action that changes authority.

### Privacy, Redaction, And Retention

Prohibited data in logs, metrics, traces, events, health, support exports, and update metadata: raw ERP payloads, voucher bodies, invoice line details, access tokens, private keys, certificates, proxy credentials, local file paths, hostnames, usernames, public IPs, phone numbers, emails, and free-form exception messages. Raw tenant, actor, install, work-unit, response, case, and request IDs may appear only in access-controlled tenant-internal RLS DB rows, transactional outbox rows, and audit logs. Analytics events, support exports, dashboards, and product metrics use hashed IDs or opaque support-safe references, including `request_id_hash` or `request_ref`, and carry `privacy_class`. Allowed safe metadata: schema versions, operation class, bundle ids, agent version, platform family, status, stable error code, duration, counts, byte counts, queue depth, hashes, and redacted detector names.

The scrubber uses a deny-by-default field policy. Any field not explicitly allowed by the response schema or V2-033 DTO policy is removed. Golden fixtures must include seeded secrets, PII-like values, voucher-like bodies, raw ERP rows, paths, hostnames, IPs, and proxy credentials. False negatives fail the release gate; false positives return safe error metadata and require support escalation without raw payload export.

Local encrypted response buffer retention is 14 days maximum. Local redacted audit queue retention is 90 days maximum. Cloud scrubbed response artifacts are retained 14 days unless another approved downstream import spec takes ownership. Cloud audit metadata follows V2-052 retention, but V2-034 never stores raw ERP payloads as audit evidence.

## Future-Only Events And Analytics Reference

These event, metric, dashboard, and analytics names are reserved references
only. No V2-051 schema registration, event producer, metric series, alert,
dashboard panel, or runtime analytics activation is authorized until a future
accepted numbered spec or ADR reopens V2-034.

All events are owned jointly by the V2-051 Event Platform Owner and the named producer owner, consumed by analytics dashboards, support/admin audit summaries, and SRE alerting, and registered through V2-051 before release. The privacy approver owns `privacy_class`, raw-field denial, and hashed-ID rules. Event payloads use `schema_version`, `event_id`, `event_name`, `occurred_at`, `producer`, `privacy_class`, `tenant_id_hash`, `agent_install_id_hash`, `actor_id_hash` when applicable, `case_id_hash` when applicable, `request_id_hash`, `operation_class`, `platform_family`, `agent_version_major`, `outcome`, `error_code`, `bundle_id_hash`, and `safe_details`. Raw IDs are forbidden in analytics events and support exports; drill-down uses access-controlled audit logs.

| Event | Producer | Required extra payload | Error behavior and privacy |
|---|---|---|---|
| `registration_intent_created` | Admin API | `intent_id_hash`, `adapter_profile_id_hash`, `expires_in_seconds`, `consent_version` | No pairing code in event. |
| `registration_cancelled` | Admin API | `intent_id_hash`, `reason_code` | Reason text redacted. |
| `bootstrap_succeeded` | Bootstrap API | `platform_family`, `installer_version`, `allowlist_bundle_id_hash` | No OS inventory details. |
| `bootstrap_failed` | Bootstrap API | `failure_stage`, `error_code`, `platform_family` | Pairing code and public key omitted. |
| `poll_no_work` | Poll API | `next_poll_after_seconds`, `gate_state` | Low sampling allowed only after dashboards prove volume. |
| `work_unit_issued` | Work-unit API | `work_unit_id_hash`, `operation_class`, `expires_in_seconds` | No payload fields. |
| `work_unit_rejected` | Agent or Work-unit API | `work_unit_id_hash`, `error_code`, `rejection_stage` | No payload fields. |
| `response_accepted` | Response API | `work_unit_id_hash`, `duration_ms`, `row_count`, `buffered_after_revocation` | Payload hash only. |
| `response_dropped` | Response API | `work_unit_id_hash`, `drop_reason`, `revoked_before_response` | Payload omitted. |
| `health_received` | Health API | `queue_depth_bucket`, `oldest_buffer_age_bucket`, `cert_days_remaining_bucket`, `redaction_status` | Host/user/path/IP omitted. |
| `install_revoked` | Revoke API | `reason_code`, `revoked_by_actor_hash`, `buffer_accept_until` | Merchant-visible note redacted. |
| `update_approved` | Update API | `update_bundle_id_hash`, `agent_version`, `rollback_bundle_id_hash` | Artifact URI omitted from analytics. |
| `update_applied` | Agent health/update flow | `update_bundle_id_hash`, `agent_version`, `health_proof_result` | Safe result only. |
| `update_rolled_back` | Agent health/update flow | `from_update_bundle_id_hash`, `rollback_bundle_id_hash`, `rollback_reason` | Safe reason only. |
| `allowlist_approved` | Allowlist API | `allowlist_bundle_id_hash`, `operation_added_count`, `operation_removed_count` | No operation parameters. |
| `allowlist_applied` | Agent poll/health flow | `allowlist_bundle_id_hash`, `apply_result` | No local targets. |
| `recovery_action_requested` | Recovery API | `case_id_hash`, `action`, `reason_code` | No raw diagnostics. |
| `recovery_action_completed` | Recovery API | `case_id_hash`, `action`, `status`, `safe_result_code` | No exported payload. |

### Future-Only Metrics, SLOs, Dashboards, And Alerts

Allowed metric labels: `environment`, `stage`, `outcome`, `error_code`, `operation_class`, `platform_family`, `agent_version_major`, `bundle_schema_version`, and `gate_state`. `tenant_id`, `agent_install_id`, hostnames, IPs, local paths, ERP company names, and actor ids are forbidden labels.

| Metric | Type/unit | Owner | Alert threshold |
|---|---|---|---|
| `zapna_erp_agent_poll_total` | counter | SRE Owner | P2 if poll error rate > 5% for 15 minutes in production. |
| `zapna_erp_agent_poll_latency_seconds` | histogram seconds | SRE Owner | P2 if p95 > 10 seconds for 15 minutes. |
| `zapna_erp_agent_work_unit_total` | counter | Integrations Engineering Owner | P0 if any writeback operation class appears. |
| `zapna_erp_agent_work_unit_latency_seconds` | histogram seconds | SRE Owner | P2 if p95 > 30 seconds for 15 minutes. |
| `zapna_erp_agent_response_buffer_depth` | gauge count | SRE Owner | P1 if > 1,000 for 10 minutes. |
| `zapna_erp_agent_response_buffer_oldest_age_seconds` | gauge seconds | SRE Owner | P1 if > 900 seconds for 10 minutes; P0 if > 86,400 seconds. |
| `zapna_erp_agent_idempotency_replay_total` | counter | Integrations Engineering Owner | P2 if conflicts > 10 in 15 minutes. |
| `zapna_erp_agent_allowlist_refusal_total` | counter | Security Engineering Owner | P1 if > 20 refusals in 10 minutes for the same hashed install drill-down. |
| `zapna_erp_agent_public_erp_denial_total` | counter | Security Engineering Owner | P0 if any configured public endpoint is accepted; P1 if denials spike > 5 in 10 minutes. |
| `zapna_erp_agent_pii_scrub_drop_total` | counter | Security Engineering Owner | P0 if raw payload detector fires in any log/event/support export; P1 if scrub drops > 5% of responses for 15 minutes. |
| `zapna_erp_agent_cert_days_remaining` | gauge days | Security Engineering Owner | P1 if < 14 days; P0 if expired cert can poll. |
| `zapna_erp_agent_update_total` | counter | Release Engineering Owner | P2 if failed update rate > 5% in 30 minutes; P1 if rollback fails. |
| `zapna_erp_agent_local_audit_write_failure_total` | counter | Security Engineering Owner | P0 if local target execution proceeds after an audit write failure. |

Dashboards required before production gate:

- `ERP Agent Rollout And Gate Dashboard`, owner SRE Owner: flags, gate records, tenant eligibility, install status, and production enablement state.
- `ERP Agent Security Refusals Dashboard`, owner Security Engineering Owner: signature failures, allowlist refusals, public endpoint denials, scrub drops, cert issues, and revocation races.
- `ERP Agent Reliability Dashboard`, owner SRE Owner: poll latency, response acceptance, buffer depth/age, update and rollback health, local audit failures.
- `ERP Agent Support Dashboard`, owner Support Operations Lead: redacted install health, case-linked recovery actions, revoked/disabled state, and merchant-visible status.

Data quality checks must run daily and block rollout if events are missing, delayed more than 15 minutes, duplicated above 0.1%, contain forbidden raw fields, or have schema versions not registered in V2-051.

## Failure Modes

| Failure | Expected Behavior |
|---|---|
| Agent flags off | APIs return disabled or no work; manual upload/export unaffected. |
| Public ERP endpoint configured | Reject with audit, metric, and no local target access. |
| Tenant/install mismatch | Reject before parsing payload. |
| Invalid work-unit signature | Reject before local target access. |
| Invalid allowlist signature | Fail closed and do not execute work. |
| Unknown operation class | Reject with `operation_not_allowlisted`. |
| Scrubber failure | Drop payload and return safe metadata only. |
| Cloud unreachable before work | No work issued; retry/backoff. |
| Cloud unreachable after execution | Persist scrubbed response envelope and retry idempotently. |
| Audit write fails | Fail closed before local target execution. |
| Update bundle invalid | Reject update and stay on prior version. |
| Update health proof fails | Roll back to prior version. |
| Install revoked | Disable authority before next poll/work execution; retain evidence. |
| Response arrives after revocation | Accept only under FR-034-034; otherwise drop with audit and safe event. |
| Local disk full | Stop accepting new work before local execution; emit health and support-visible safe error. |
| Local idempotency cache corrupted | Fail closed, emit audit/health, require support recovery; do not execute local target. |
| Signing key revoked | Reject affected work/bundle/update, disable relevant flag if needed, and emit security audit. |
| Platform proof stale | Reject live local target execution until proof is refreshed and gate is current. |
| Support case missing | Deny operator recovery with `erp_agent_recovery_case_required`; no tenant data returned. |

## Support And Merchant Admin UX

Merchant admin surfaces must show: install status, disabled/revoked state, last seen time, platform family, agent version, allowlist version, update version, certificate expiry bucket, current operation allowlist summary, update and allowlist approval diffs, consent version accepted, support recovery history, and a revoke action. The UI must explicitly state that the agent is outbound-only, read-only, transport-only, and does not grant checkout authority or writeback.

Registration UX must require explicit merchant/admin consent before showing a pairing code. Consent must cover outbound polling, read-only allowed operations, local service installation, redacted diagnostics, update/allowlist approval, revocation behavior, support recovery visibility, and the fact that manual upload/export remains available.

Support recovery requires an active support case, reason code, and operator capability. The diagnostic bundle may contain only: agent install id hash, tenant id hash, agent version, platform family, bundle ids, queue depth, oldest buffer age, stable error counts, recent redacted audit event id hashes, request id hashes, response hashes, work unit hashes, certificate expiry bucket, and update/rollback status. Raw ERP payloads, local file paths, hostnames, usernames, IPs, secrets, pairing codes, private keys, and proxy credentials are never exportable.

Escalation path: Support Operations Lead owns first-line triage, SRE Owner owns reliability incidents, Security Engineering Owner owns suspected data exposure/signature/cert incidents, Release Engineering Owner owns installer/update failures, and Integrations Engineering Owner owns API/data-model defects. A P0 security or raw-payload incident must immediately disable `erp_agent.work_units_enabled` and `erp_agent.update_notices_enabled` until Security Engineering approves recovery.

## Testing Plan

Current-phase reserved/no-implementation tests:

- Flags default off and absence evaluates as off.
- Manual upload/export path has no V2-034 dependency.
- V2-034 registry entries are marked reserved/deferred and do not create active API routes, workers, installers, feature flags, event schemas, capabilities, migrations, queues, dashboard panels, or runtime scaffolds.
- Any V2-036 or V2-037 live onboarding/work-unit integration point that references V2-034 fails closed with `erp_agent_production_gate_missing` until a future accepted numbered spec or ADR reopens this work.
- Static scans prove no public ERP URL examples, voucher writeback, raw secret logging, raw payload export, route activation, event activation, feature-flag activation, installer scaffold, worker scaffold, or capability activation.
- Direct public ERP access, live checkout authority, ERP writeback, voucher push, stock mutation, ledger mutation, and tax document push are absent or rejected by current docs/config/test fixtures.

Future-only unit and contract tests gated by a future accepted numbered spec or ADR:

- Registration intent expiry, single-use, actor scope, and tenant scope.
- Work-unit signature verification before payload parse.
- Work-unit RFC8785 canonicalization, Ed25519 signature verification, key id selection, expired work units, 120-second clock skew, and revoked key denial.
- Allowlist signature, operation lookup, payload cap, key separation, key compromise denial, and unknown operation rejection.
- Tenant/install/cert/token binding.
- Idempotency replay and hash mismatch.
- Redaction formatter rejects seeded secrets, raw payload fields, PII-like values, file paths, hostnames, IPs, proxy credentials, voucher bodies, and free-form exceptions.
- Writeback operations are rejected even if a caller requests them.
- Stable error body schema and status codes are returned for every defined error.
- Local response buffer encryption, capacity limit, age expiry, corruption detection, duplicate replay, and disk-full behavior.

Future-only integration tests gated by a future accepted numbered spec or ADR:

- Bootstrap creates install, cert reference, audit event, and intent transition atomically.
- Poll returns at most one work unit and only when flags and tenant/install binding pass.
- Cloud worker derives tenant from install record and rejects spoofed request body tenant.
- Public ERP endpoint configuration is rejected.
- Scrubbed response buffer survives process restart and drains once cloud is reachable.
- Revocation prevents further work before execution.
- Buffered response after revocation is accepted only under FR-034-034 and otherwise dropped.
- Update approval, signed apply, failed health proof, and rollback.
- Allowlist approval, signed apply, failed apply, and rollback to previous bundle.
- Support recovery exports only redacted summaries.
- V2-036 and V2-037 live onboarding/work-unit calls fail with `erp_agent_production_gate_missing` until gate records pass.

Future-only security, release, dashboard, route, and event tests gated by a future accepted numbered spec or ADR:

- Static scan proves no public ERP URL examples, voucher writeback, raw secret logging, or raw payload export.
- No inbound public listener or tunnel is required by the agent design.
- Installer/update artifacts have signing evidence before production enablement.
- OS service, key/cert storage, proxy credential handling, local-only detection, file ACL proof, network-share rejection, installer signing, and update rollback are verified for every approved platform row before production.
- Rate-limit and abuse tests cover registration intent creation, pairing-code attempts, poll flood, response flood, recovery actions, revoke, update approval, and allowlist approval.
- Golden redaction tests cover logs, metrics, traces, audit events, support exports, health snapshots, and scrubbed responses.
- Authz/RLS negative tests cover every admin, operator, agent, and service-only capability.
- Dashboard panels, alert rules, SLO checks, runbooks, data quality checks, and rollback drills exist in staging with artifact URIs.
- Kill switch, revocation, update rollback, allowlist rollback, cert rotation, and incident response drills produce signed evidence.

## Acceptance Criteria

- [ ] V2-034 is recorded as optional/later and not required for the first Phase 1 BYO-ERP build.
- [ ] Manual upload/export flows have no dependency on V2-034 agent install state, flags, APIs, routes, workers, events, capabilities, health, or production-gate records.
- [ ] Reserved registry entries, if present, mark every V2-034 API, route, worker, installer, feature flag, event schema, capability, migration, queue, dashboard panel, production-gate record, and runtime artifact as `reserved_no_implementation_until_future_spec`; writeback-related names are absent or `migration_rejection_only`.
- [ ] Static scans prove no V2-034 scaffold, route activation, event activation, feature-flag activation, installer scaffold, worker scaffold, capability activation, queue activation, dashboard panel, mock local target, live work-unit lookup, direct public ERP access, checkout authority, or ERP writeback path exists in current code/config/test fixtures.
- [ ] Rejection/fail-closed tests prove any current-phase reference to a V2-034 route, worker, installer, flag, event, capability, live onboarding handoff, or live work-unit lookup is absent or returns the reserved/deferred gate error.
- [ ] Registration, bootstrap, poll, response, health, revocation, update approval, allowlist approval, recovery API, cloud data model, work-unit signing, certificate binding, allowlist/update bundle, local response buffer, local/cloud log redaction, audit emission, support recovery, route, worker, installer, dashboard, metric, V2-051 event, tenant isolation/RLS, platform row, live local target, certificate rotation, revocation race, key compromise, and production-gate execution tests are future-only and gated by a future accepted numbered spec or ADR.

## Rollout Plan

1. Stage 0 - registry only: keep `manual_upload` file upload/manual export as Phase 1 BYO-ERP transport and record V2-034 as optional/later.
2. Stage 1 - future scaffold only after a future accepted spec: ship schema, API stubs, feature flags, event schemas, metric registry entries, migrations, and tests with every flag default false.
3. Stage 2 - future staging synthetic target only after a future accepted spec: enable only in staging against mock/synthetic local targets; run schema, authz/RLS, signing, redaction, buffer, support, dashboard, and alert tests.
4. Stage 3 - future internal controlled install only after a future accepted spec: run agent against approved non-production local fixtures only; prove pair, poll, scrub, response buffer, revoke, cert rotation, update, update rollback, allowlist rollback, kill switch, and recovery.
5. Stage 4 - future production pilot gate: require all production gates passed, BD-034-001 and BD-034-002 closed, support trained, on-call routing active, tenant eligibility approved, merchant consent signed, and rollback owner named.
6. Stage 5 - future paid-tenant enablement: enable one tenant/install at a time through `erp_agent.production_enablement_enabled`; reject any `erp_agent.write_operations_enabled` config key; monitor dashboards for at least 7 days before adding another tenant.
7. Expansion: require fresh gate records for each new platform family, adapter profile, operation-class expansion, support process change, update channel, or tenant cohort.
8. Rollback: SRE or Security may emergency-pause by disabling `erp_agent.work_units_enabled`, then `erp_agent.tenant_enabled`; revoke or disable affected installs, keep admin/support read surfaces available, preserve audit, drain only allowed scrubbed buffers, and return tenants to `manual_upload` file upload/manual export. The program owner and affected canonical owners decide rollback versus forward-fix; Support Operations owns tenant communications.

### Production Gate Checklist

| Gate | Owner | Approver | Pass criteria | Fails closed by |
|---|---|---|---|---|
| Installer signing and release provenance | Release Engineering Owner | Security Engineering Owner | Signed installer/update, SBOM, checksum manifest, artifact provenance, rollback package. | `erp_agent_production_gate_missing` and update notices disabled. |
| OS support and platform proof | Security Engineering Owner | Security Engineering Owner plus Release Engineering Owner | BD-034-001 closed; platform row approved; local-only, ACL, secret store, cert store, service, proxy, installer, and update checks pass. | Live local target execution blocked. |
| Tenant registration and consent | BYO-ERP Product Owner | Support Operations Lead | Tenant eligibility, consent version, step-up flow, visible status UX, revoke path, and support case path approved. | Registration intent creation blocked. |
| API/data/event contracts | Integrations Engineering Owner | Architecture Reviewer | Schemas, stable errors, idempotency, RLS, events, migrations, rollback, and contract tests pass. | API routes return disabled/gate errors. |
| Security and privacy | Security Engineering Owner | Security Engineering Owner | Threat model, key separation, cert lifecycle, scrubber fixtures, abuse controls, privacy retention, and incident playbook pass. | Work-unit issuance and recovery actions blocked. |
| SRE monitoring and runbooks | SRE Owner | Support Operations Lead | Dashboards, alert thresholds, SLOs, on-call routing, data quality checks, kill-switch/revocation/update rollback/incident drills pass. | Production enablement flag remains false. |
| Support readiness | Support Operations Lead | Tenant Success Lead and SRE Owner where relevant; BYO-ERP Product Owner may co-approve rollout copy | Support runbook, diagnostic payload, case enforcement, escalation path, merchant visibility, and training record pass. | Recovery actions limited to read-only queue status in staging. |
| Tenant signoff | BYO-ERP Product Owner | Tenant owner/admin or explicit owner-delegation evidence | Tenant accepts consent, support plan, rollback owner, manual fallback, and maintenance window. Zapna Product/Integrations may co-approve rollout but cannot substitute for merchant signoff. | Tenant-level enablement remains false. |

### Compatibility Matrix

| Component | Compatibility rule | Failure behavior |
|---|---|---|
| Agent API version | Agent must advertise `api_version`; cloud supports current and previous minor version only. | Poll returns `erp_agent_gate_expired` with update notice if safe; otherwise no work. |
| Work-unit schema | Work unit schema must match agent-supported schema. | Work unit is not issued. |
| Allowlist schema | Allowlist bundle schema must be supported by agent and API. | Bundle apply refused; previous active bundle remains. |
| Update bundle | Update `api_min_version <= cloud_api_version <= api_max_version`. | Update approval rejected or update not offered. |
| Response schema | Response schema must match issued work unit schema. | Response rejected or dropped with safe error; no raw retry. |
| Event schema | Event schema must be registered in V2-051 before release. | Release gate fails. |

## BLOCKED DECISIONS

### BD-034-001: Production OS/version matrix and platform API proof

- Owner: Security Engineering Owner with Release Engineering Owner.
- Required decision: Which OS families and versions, if any, are production-supported for live local ERP target access, and the exact official-doc-backed service, secret store, certificate store, proxy credential, local-only detection, firewall, installer, update, and uninstall checks for each.
- Engineering gate: No production live local ERP target access, production tenant install, or paid-tenant enablement until the platform row is approved, platform tests pass, artifact URIs are recorded in `erp_agent_production_gate_record`, and Security Engineering approves the gate.

### BD-034-002: Named production gate approver roster and evidence repository

- Owner: BYO-ERP Product Owner with Integrations Engineering Owner.
- Required decision: Named accountable teams or individuals for each production gate, the evidence repository/location for gate artifacts, and the expiry policy for gate evidence.
- Engineering gate: `erp_agent.production_enablement_enabled` remains false until gate records can reference approver identities, artifact URIs, evidence expiry, and rollback owners.

### BD-034-003: V2-033 live operation allowlist source and DTO freeze

- Owner: Integrations Engineering Owner with Security Engineering Owner.
- Required decision: The exact V2-033 read-only operation classes and DTO schemas that may be included in the first live agent allowlist.
- Engineering gate: Cloud must issue only mock/synthetic work units until the V2-033 operation vocabulary is frozen, registered in allowlist bundle fixtures, and verified by contract tests.

## Definition Of Done

V2-034 is done for this phase when it no longer blocks Phase 1 BYO-ERP manual upload/export and every V2-034 route, capability, event, and flag registry row is marked `reserved_no_implementation_until_future_spec` or `migration_rejection_only` for writeback names. No disabled scaffold or mock local-target implementation is required or authorized in this phase.

V2-034 is not production-ready while any BLOCKED DECISION remains open or any production gate lacks current passing evidence. Production tenant installs, live local ERP target access, checkout authority, writeback, and paid-tenant enablement remain forbidden until those gates pass.
