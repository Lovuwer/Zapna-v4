spec_id: V2-048
title: V2-048: Feature Flags, Kill Switches, and A/B Experimentation Framework
contract_status: Repaired Implementation Contract
production_enablement_status: Blocked until upstream dependency verification and rollout gates pass
source_v2_spec: specs_v2/V2-048-feature-flags-kill-switches-and-a-b-experimentation-framework.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-048: Feature Flags, Kill Switches, and A/B Experimentation Framework

## Status

Implementation contract repaired for the Wave 1 core engine, evaluator, write API, cache invalidation, SDK parity, audit, stale-flag audit, release gates, experiment analytics, and emergency kill-switch behavior.

Production enablement remains blocked until the upstream contracts listed in Dependencies are verified in their owning specs, every OpenAPI/event schema in this spec is registered and tested, the seed flag inventory passes registry lint, and the API-only runbooks pass a staging drill. This spec must not be treated as production-ready while those gates are open.

The admin-dashboard UI for browsing, diffing, and editing flags is not owned by this spec. V2-030 owns the route-level admin UI and consumes the APIs defined here. Until V2-030 ships, production writes use the protected admin API plus the incident/release runbooks defined here.

## Owner

Platform/SRE owns the service, storage, evaluator, SDKs, observability, and release gates.

Security owns compliance-critical flag policy, emergency override rules, and permission tests.

Release engineering owns production promotion, kill-switch drills, SDK parity gates, and stale-flag hygiene enforcement.

## Summary

This spec defines Zapna's in-house feature flag, kill-switch, and A/B experimentation system. It is a server-authoritative flag registry with deterministic evaluator semantics, a Go evaluator package/runtime in `services/core` for backend services, and TypeScript SDKs for web and Expo apps. It supports:

- Per-environment and per-tenant rollout rules.
- Emergency safe-off kill switches with propagation evidence in under 60 seconds.
- Deterministic bucketing and multivariate assignment that is identical across the Go backend evaluator and TypeScript web and Expo clients.
- Versioned rule snapshots for checkout-affecting and compliance-affecting behavior.
- Audit, approvals, two-person controls, stale flag audits, and release gates for every new customer, operator, admin, owner, payment, or compliance surface.

This is not a general-purpose configuration registry. The authoritative resources are flag definitions, immutable revisions, typed rules, approvals, evaluations, exposures, conversions, stale-audit findings, and SDK parity fixtures.

## Problem

Canary deploys shift pod traffic, not product behavior. They cannot safely enable one tenant, one store, one app channel, or one experiment variant without shipping code paths to everyone. Several planned Zapna surfaces also need a fast safe-off path: checkout, payment capture, order acceptance, support actions, pricing, data export, restricted SKU enforcement, and future growth features.

The current V2 scaffold is not implementation-ready because it describes a placeholder hyphenated resource and broad write endpoints. The old spec contains useful evidence for data tables, bucketing, stale audits, and kill switches, but it also contains stale mobile SDK assumptions and treats some security invariants as ordinary toggles. This rewrite turns that evidence into a production contract.

## Goals

- Provide a central flag registry and Go backend evaluator that TypeScript web and Expo clients consume consistently through parity-tested SDKs.
- Define exact flag key rules, rule schema, evaluation context schema, cache TTLs, and fail-closed behavior.
- Guarantee deterministic percentage and variant bucketing with Go/TypeScript golden parity tests.
- Require every major new surface to declare a kill-switch flag, fallback behavior, owner, removal date, tests, metrics, and rollout gate.
- Protect compliance, tenant isolation, audit, and security invariants from normal flag writes.
- Split core engine delivery from the V2-030 admin UI dependency so Wave 1 can ship evaluator and SDK contracts first.
- Provide stale-flag hygiene, experiment exposure/conversion logging, metric integrity rules, dashboards, alerts, and API-only runbooks.

## Non-Goals

- No server-driven UI or remote render-tree configuration.
- No statistical-significance engine, Bayesian analysis, multi-armed bandit allocation, or automated winner selection in v1.
- No external flag provider dependency for v1.
- No client authority for money, auth, privacy, inventory, tenant isolation, compliance, or order-state decisions.
- No ordinary flag can disable RLS, tenant isolation, audit logging, two-person approval, DPDP erasure obligations, or legally required age/restricted-SKU enforcement.
- No admin route/page contract is defined here; V2-030 owns that UI.

## MVP Scope Alignment

The active MVP scope is feature flags and kill switches, not an experimentation platform. V2-048 MVP work includes the in-house Postgres-backed flag registry, Go evaluator, client-safe bootstrap, generated TypeScript SDK artifacts, default-off seed policy, emergency safe-off gates, stale-flag hygiene, audit/event hooks, and release-gate lint.

Experiment tables, `/v1/flags/exposures`, `/v1/flags/conversions`, rollups, metric contracts, GrowthBook-style analytics, statistical analysis, automated winner selection, and external experimentation tooling are future-contract scaffolding only. They must remain disabled in production until a later accepted ADR or numbered spec explicitly reopens experiment scope. `feature_flags.experiment_logging_enabled` remains `false` by default and cannot be promoted as an MVP gate.

## OSS/vendor research and build-vs-fork decision

| Field | Required content |
|---|---|
| Problem area | Server-authoritative feature flags, kill switches, client-safe SDK bootstrap, deterministic evaluation, release gates, and deferred experiment scaffolding. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports: OpenFeature Go SDK, OpenFeature JS SDK, flagd, GO Feature Flag, Unleash, Flagsmith, GrowthBook, and GrowthBook Go SDK. |
| Candidates | Reference/adapt OpenFeature API shape; adapt evaluator ideas from GO Feature Flag/flagd; reference Unleash/Flagsmith UI/lifecycle concepts only; reject/defer GrowthBook and GrowthBook Go SDK for MVP experiment platform behavior. |
| Fork/adapt/build decision | Build Zapna's evaluator, registry, approvals, audit, SDK manifest, and kill-switch semantics internally. Use OSS only as API/evaluator reference unless later approved. |
| Reason for rejecting candidates | External flag services must not own Zapna payment, auth, privacy, inventory, tenant isolation, compliance, order-state, or emergency safe-off decisions. GrowthBook-style experimentation exceeds active MVP scope. |
| License/legal/security approval | Required before any dependency adoption: license/open-core boundary review, security/provenance/SBOM/vulnerability scan, data/privacy review, and SRE replaceability approval. |
| Abstraction boundary/wrapper requirement | Postgres remains source of truth. Redis, in-memory caches, generated SDK manifests, generated TypeScript clients, Expo bundles, and CI artifacts are derived only. Web/Expo clients receive client-safe values only. |
| Rollback/replace plan | Every new provider/live/risky behavior ships behind typed flags with production defaults off. Emergency kill switches remain callable during rollback; no flag may weaken RLS, audit, step-up, retention, tenant isolation, or compliance. Payment flags must align to canonical Razorpay V2-012 naming; PhonePe-era keys are legacy/conflicting. |
| Test fixture/adaptation plan | Go/TypeScript parity vectors, stale manifest tests, unknown flag fallback tests, generated-client compile, redaction checks, release-gate lint, and kill-switch propagation drills. Experiment fixtures are deferred unless experiment scope is reopened. |
| Owner approval evidence | Platform/SRE, Security, Release Engineering, Privacy for any exposure logging, and owning downstream spec for each surface flag. |

## Users and Personas

- Platform SRE: disables unsafe features, monitors propagation, and runs incident rollback.
- Release manager: promotes flags across environments and proves rollout gates.
- Security/compliance reviewer: approves compliance-critical changes and emergency override policy.
- Product/operator owner: requests a tenant or cohort rollout with owner, rationale, removal date, and fallback.
- Go backend service: evaluates server-only flags for authoritative decisions.
- Web client: receives client-exposable flags for UI gating and experiments.
- Expo apps: receive client-exposable flags for customer, picker, and rider app behavior, while server decisions remain authoritative.
- Analyst: consumes aggregate experiment exposure and conversion counts without raw PII.

## Assumptions

- V2-004 provides the Storefront API base, Postgres, Redis, idempotency records, OpenAPI generation, RLS baseline, and structured error envelope.
- The authoritative backend feature-flag evaluator runtime is a Go package under `services/core`; TypeScript artifacts remain generated clients and web/Expo SDKs.
- V2-026 provides capability-based authorization, fresh step-up, and high-risk action registry.
- V2-050 provides API versioning, generated TypeScript clients, Expo app version/runtimeVersion/update-channel semantics, and old-client compatibility gates.
- V2-051 provides event schema registry rules for emitted audit/outbox events.
- V2-052 provides audit retention classes and legal retention behavior.
- V2-030 will later provide the admin-dashboard flag-management pages.
- Old specs and ADRs are evidence only.

## Dependencies

### Upstream For Core Implementation

| Spec | Required contract |
|---|---|
| V2-001 | CI, secret scanning, release artifacts, migration execution, and production smoke gate baseline. |
| V2-004 | API base, Postgres, Redis, RLS, idempotency records, OpenAPI 3.1, metrics endpoint, and worker foundation. |
| V2-026 | Capability names, fresh step-up, two-person approval registry, and high-risk action enforcement. |
| V2-050 | Versioned API policy, TypeScript generated clients, EAS runtimeVersion/update-channel compatibility metadata. |
| V2-051 | Event schema names, versions, producer validation, and outbox/event compatibility rules. |
| V2-052 | Audit event retention, immutable audit storage, legal hold interaction, and safe logging fields. |

### Split Dependency

V2-030 is not required to implement the core evaluator, SDKs, write APIs, cache invalidation, stale audit, or emergency runbook. V2-030 is required before non-engineers use a graphical admin UI for flag management. Until then, only platform members with explicit capabilities can use the API/CLI runbook.

### Downstream Consumers

Every spec that introduces a major customer, operator, owner, admin, payment, provider, privacy, compliance, or mobile surface must consume this spec's release gate. At minimum this includes V2-010, V2-013, V2-015, V2-016, V2-023, V2-030, V2-031, V2-038, V2-039, V2-043, V2-044, V2-045, V2-046, V2-047, V2-049, V2-055, V2-058, V2-060, V2-061, V2-062, and V2-063.

### Release Gate Manifest

Each downstream surface must add or update a machine-readable manifest entry consumed by `flag_registry_lint`. The manifest is the release-gate source of truth for new surface enablement and must be stored with the owning service or app release metadata.

```json
{
  "spec_id": "V2-010",
  "surface": "customer_expo",
  "flag_key": "checkout.create_order.v2_enabled",
  "kill_switch_key": "platform.kill_switch.checkout_create_order_enabled",
  "owner_team": "Checkout",
  "owner_contact": "checkout-oncall@example.com",
  "lifecycle_class": "temporary_rollout",
  "remove_by": "2026-09-30",
  "fallback_behavior": "Keep existing checkout flow active.",
  "fallback_ui_evidence": "artifact id or screenshot path from CI",
  "tests": ["unit", "contract", "e2e", "kill_switch_off"],
  "metrics": ["checkout_create_order_attempt_total", "feature_flag_default_fallback_total"],
  "dashboards": ["dashboard uid"],
  "alerts": ["FeatureFlagEvaluationErrorRateHigh"],
  "rollback_steps": ["pause checkout.create_order.v2_enabled", "verify platform.kill_switch.checkout_create_order_enabled remains callable"],
  "last_verified_at": "2026-06-15T00:00:00Z"
}
```

`flag_registry_lint` fails CI when the manifest is missing, uses a flag key that fails the regex, points to an archived flag, omits fallback/test/metric/dashboard/alert/rollback evidence, uses stale remove/review dates, or references a downstream owner that is not in the service ownership registry available to the release process.

## User Journeys

1. A developer adds a new customer-visible checkout feature. The PR declares a flag key, default value, fallback behavior, owner team, remove-by date, test evidence, and metric/alert impact. CI fails if the flag registry entry is missing.
2. A release manager enables the flag for one staging tenant, then one internal production tenant, then 5%, 25%, 50%, and 100% of the selected cohort. Each ramp writes an immutable revision, approval record when required, audit event, cache invalidation, and rollout note.
3. An incident commander disables `platform.kill_switch.checkout_create_order_enabled` during a payment incident. Existing orders and recovery actions stay visible; new checkout confirmations fail with a stable `feature.disabled` response. Dashboards prove propagation within 60 seconds.
4. An experiment owner launches `checkout.button_copy.variant` with two variants. The evaluator deterministically assigns variants, logs exposures without raw PII, and nightly rollup aggregates exposure and conversion counts.
5. A stale-flag audit finds an active rollout flag whose `remove_by` is more than 30 days old. It opens a hygiene finding, pages the owner for compliance-critical stale flags, and blocks new production flag promotions for that owner team until resolved or explicitly extended.

## Functional Requirements

- FR-001: The evaluator must support boolean, percentage, multivariate, and small JSON-config flags using the data model and rule grammar in this spec.
- FR-002: Flag keys must match `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`, be lowercase, contain at least two dot-separated segments, and use approved namespaces such as `feature_flags.*`, `platform.kill_switch.*`, `checkout.*`, `operator.*`, `operator_dashboard.*`, `customer.*`, `picker.*`, `rider.*`, `admin.*`, `compliance.*`, `restricted_sku.*`, `reorder_hints.*`, `ondc.*`, `wallet.*`, `subscriptions.*`, `surge_pricing.*`, `rider_tipping.*`, `tenant_data_export.*`, `phone_change.*`, `substitution_policy.*`, `multi_outlet.*`, and `experiment.*`.
- FR-003: Every flag must declare `env`, `owner_team`, `owner_slack_or_email`, `flag_type`, `lifecycle_class`, `default_value_json`, `fail_closed`, `client_exposure`, `risk_class`, `fallback_behavior`, `created_reason`, and either `remove_by`, `review_by`, or `experiment_ends_at` as required by lifecycle policy.
- FR-004: Temporary boolean and percentage rollout flags must have `remove_by` no later than 180 days after creation. Permanent operational flags and emergency kill switches must have `review_by`; emergency kill-switch reviews must be no more than 30 days apart and permanent operational reviews no more than 90 days apart. Multivariate experiment flags must have `experiment_ends_at` and a metric contract. Compliance-critical flags must have review dates no more than 90 days apart.
- FR-005: Every evaluation must use an immutable active revision. Rule writes create a new draft revision; activation promotes one revision atomically.
- FR-006: Unknown predicate clauses, malformed context fields, missing required bucketing keys, expired flags, or inactive revisions must evaluate to the safe default and emit a structured fallback metric.
- FR-007: Percentage and multivariate bucketing must use the deterministic algorithm in this spec and must match across the Go backend evaluator and TypeScript web/Expo SDK golden vectors.
- FR-008: Server-only and compliance-critical flags must never expose predicates, rule bodies, or server-only values to web or Expo clients.
- FR-009: Client SDKs may use cached last-known-good values only for flags whose `client_exposure` is `web`, `expo_customer`, `expo_picker`, `expo_rider`, or `all_client_safe`. Server decisions remain authoritative for money, auth, privacy, inventory, compliance, tenant isolation, and order state.
- FR-010: Admin write APIs must require idempotency keys, expected revision/version checks, reason text, safe JSON diffs, audit events, and capability checks.
- FR-011: Production activation, production default changes, platform-scoped changes, experiment launch, and any high-risk flag change require the approval rules in the permissions matrix.
- FR-012: Emergency safe-off disablement must propagate to server decisions in less than 60 seconds and must not hide existing data, audit trails, recovery actions, refunds, customer support, or manual repair tooling.
- FR-013: Stale-flag audit must run monthly and must record active flags past their removal/review dates.
- FR-014: Experiment exposure and conversion logging must never store raw phone, email, address, payment, or free-form user input.
- FR-015: Release gates must block production enablement for a new major surface unless its flag entry, fallback, tests, metrics, dashboards, alerts, owner, remove-by date, and rollback steps are present.
- FR-016: Every experiment launch must declare privacy review status, legal basis, consent or opt-out handling, allowed conversion events, attribution window, dedupe policy, sampling policy, internal/test-traffic exclusion, and dashboard formulas before traffic is assigned.
- FR-017: The bucketing salt version and SDK manifest must come from the persisted source of truth in this spec. Environment variables, generated clients, Redis, and in-memory snapshots are caches or deployment artifacts, not authority.
- FR-018: The pre-V2-030 production path must remain operable through the protected API/CLI runbook, including release activation, emergency disable, support status lookup, approval handoff, propagation verification, and rollback.

## Non-Functional Requirements

- Evaluation API p95 latency must be <= 60 ms from API process memory cache, <= 150 ms from Redis cache, and <= 300 ms from database fallback.
- Admin write API p95 latency must be <= 700 ms excluding external approval notifications.
- Server cache invalidation must reach all API pods within 5 seconds for normal writes and within 15 seconds for emergency safe-off writes.
- Client cache TTL is 60 seconds for client-safe flags. Clients must mark cached values stale after TTL and refresh on foreground/app focus.
- Evaluator availability target is 99.95% for server-side reads. On evaluator failure, server-only high-risk decisions fail closed.
- Metrics must avoid unbounded labels. `flag_key` is allowed only for active flags registered in `feature_flag`.
- Evaluation and exposure logs must be partitioned monthly and must not become a raw PII store.
- The Go evaluator package and TypeScript SDK packages must be versioned, generated/released together, and parity-tested before deployment.

## Domain Invariants

- A flag definition is not active behavior until an immutable revision is active for an environment.
- Rule priority is deterministic: lower `priority` wins; first matching rule returns its value; no match returns the flag default.
- A flag write never mutates an active revision in place.
- Client exposure is explicit. A flag is server-only unless `client_exposure` permits `web`, `expo_customer`, `expo_picker`, `expo_rider`, or `all_client_safe`.
- Compliance-critical flags are boolean, server-only, fail-closed, platform-scoped, and cannot use traffic percentage, multivariate variants, customer targeting, or client exposure.
- Security invariants are not feature flags. Emergency overrides for tenant isolation, audit, DPDP, and two-person rules use sealed incident controls, not normal flag rows.
- Bucketing is stable for a `(env, flag_key, bucketing_key, salt_version)` tuple. Changing variant names, weights, or bucket key source creates a `bucketing_impact` audit event.
- Experiment conversion counts are analytical evidence, not business source of truth.
- Cache, Redis, and SDK defaults may improve availability but cannot override server-owned payment, auth, compliance, inventory, or order decisions.

## Source of Truth and Write Paths

Postgres is the only source of truth for flag definitions, revisions, rules, approvals, salt manifests, SDK manifests, experiment metric contracts, stale findings, exposure/conversion raw logs, and rollups. Redis, API-process memory, generated SDK manifests, Expo bundles, and CI artifacts are derived caches or release artifacts and must never become authority.

All state-changing writes must use the V2-048 admin API. Direct database writes are allowed only for migrations and seed data reviewed by Platform/SRE and Release Engineering; seed data must pass the same registry lint and schema constraints as API writes. Every successful write persists the state change, audit event, idempotency record, and cache invalidation intent in one transaction before any caller receives success.

Read paths:

- Go backend services call the `services/core` evaluator with server-derived context for authoritative decisions.
- Web and Expo clients call bootstrap/evaluate only for client-safe flags and may cache last-known-good values for the configured TTL.
- Admin/support tooling reads the admin API; V2-030 later provides UI pages over the same endpoints.
- Analytics consumes exposure/conversion events and rollup tables only. Experiment analytics never writes business state.

Rollback authority:

- Pausing a flag, activating an older safe revision, emergency-disabling a kill-switch flag, disabling admin writes, and reverting an SDK manifest are API operations with audit, approval, and propagation evidence.
- Schema rollback is forward-fix only after production data exists.
- Salt rollback follows the salt manifest procedure in Deterministic Bucketing and cannot be performed through an environment variable change.

## Data Model

### `feature_flag`

| Field | Type | Required behavior |
|---|---|---|
| `id` | UUID PK | Generated once. |
| `key` | TEXT | Matches key regex; unique with `env`. |
| `env` | ENUM `dev`,`staging`,`prod` | No cross-env mutation. Promotion is copy-plus-review. |
| `display_name` | TEXT | Human-readable label. |
| `description` | TEXT | Explains purpose and fallback. |
| `flag_type` | ENUM `boolean`,`percentage`,`multivariate`,`json_config` | Determines value validation. |
| `lifecycle_class` | ENUM `temporary_rollout`,`permanent_operational`,`emergency_kill_switch`,`experiment`,`compliance_control` | Determines date and stale-audit policy. |
| `scope` | ENUM `platform`,`tenant`,`outlet`,`customer`,`actor`,`experiment` | Determines allowed targeting. |
| `risk_class` | ENUM `low`,`operational`,`money`,`auth`,`privacy`,`compliance_critical`,`emergency_kill_switch` | Drives approval and fallback. |
| `client_exposure` | ENUM `server_only`,`web`,`expo_customer`,`expo_picker`,`expo_rider`,`all_client_safe` | Controls what SDKs receive. |
| `default_value_json` | JSONB | Validated against `flag_type`; safe default. |
| `fail_closed` | BOOLEAN | Required true for money/auth/privacy/compliance/emergency flags. |
| `status` | ENUM `draft`,`active`,`paused`,`archived` | Active requires an active revision. |
| `owner_team` | TEXT | Required. |
| `owner_contact` | TEXT | Slack channel or email alias. |
| `fallback_behavior` | TEXT | Required plain-language safe fallback. |
| `remove_by` | DATE nullable | Required for `temporary_rollout`; maximum 180 days after creation unless Security approves shorter policy. |
| `experiment_ends_at` | TIMESTAMPTZ | Required for multivariate experiment flags. |
| `review_by` | DATE nullable | Required for `permanent_operational`, `emergency_kill_switch`, and `compliance_control`. Emergency review interval max 30 days; permanent/compliance interval max 90 days. |
| `created_by_actor_id` | UUID | Platform actor. |
| `created_at`, `updated_at`, `archived_at` | TIMESTAMPTZ | Managed by service. |

Constraints:

- Unique `(env, key)`.
- Key regex: `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`; every segment starts with a lowercase letter and may then contain lowercase letters, digits, or underscores.
- `lifecycle_class = temporary_rollout` requires `remove_by`; it must not use open-ended review text.
- `lifecycle_class IN (permanent_operational, emergency_kill_switch, compliance_control)` requires `review_by` and does not require `remove_by`.
- `lifecycle_class = emergency_kill_switch` requires `risk_class = emergency_kill_switch`, `flag_type = boolean`, `scope = platform`, and `fail_closed = true`.
- `risk_class = compliance_critical` requires `flag_type = boolean`, `scope = platform`, `client_exposure = server_only`, and `fail_closed = true`.
- `flag_type = multivariate` requires `experiment_ends_at`.
- `status = active` requires one active `feature_flag_revision`.

### `feature_flag_revision`

| Field | Type | Required behavior |
|---|---|---|
| `id` | UUID PK | Immutable revision ID. |
| `flag_id` | UUID FK | Parent flag. |
| `revision_no` | INT | Monotonic per flag. |
| `state` | ENUM `draft`,`pending_approval`,`active`,`superseded`,`rejected` | Only one active per flag. |
| `rules_digest` | TEXT | SHA256 digest of ordered active rules. |
| `default_value_json` | JSONB | Snapshot copied from parent at revision creation. |
| `variant_schema_json` | JSONB | Required for multivariate flags. |
| `salt_version` | INT | Required. References `feature_flag_salt_manifest(env, salt_version)` and is copied into evaluation responses and event payloads. |
| `sampling_rate_basis_points` | INT | 0 to 100000; default 5000 for 5%. |
| `experiment_metric_contract_id` | UUID nullable | Required before activating any multivariate experiment revision. |
| `privacy_review_status` | ENUM `not_required`,`approved`,`rejected`,`expired` | Required for experiment revisions; `approved` required before production exposure logging. |
| `legal_basis` | ENUM `contractual_necessity`,`consent`,`legitimate_interest`,`not_applicable` | Required for experiment revisions. |
| `opt_out_policy` | ENUM `not_applicable`,`exclude_from_assignment`,`assign_control_no_logging` | Required for experiment revisions. |
| `created_by_actor_id` | UUID | Required. |
| `approved_by_actor_id` | UUID nullable | Must differ from creator where approval required. |
| `activated_at` | TIMESTAMPTZ nullable | Set atomically with active state. |
| `reason` | TEXT | Required. |

Constraints:

- Partial unique index `(flag_id) WHERE state = 'active'`.
- `variant_schema_json.weights_basis_points` must sum exactly to 100000.
- `salt_version` must be active for the target environment before revision activation.
- Multivariate production activation requires an approved metric contract, approved privacy review, allowed conversion-event list, attribution window, dedupe policy, and internal/test exclusion policy.
- Revisions are append-only after leaving `draft`.

### `feature_flag_rule`

| Field | Type | Required behavior |
|---|---|---|
| `id` | UUID PK | Rule ID. |
| `revision_id` | UUID FK | Rules belong to immutable revisions. |
| `priority` | INT | Lower values evaluate first; unique within revision. |
| `predicate_json` | JSONB | Must match Rule Predicate Schema v1. |
| `value_json` | JSONB | Must match parent flag type. |
| `active` | BOOLEAN | Draft-only edit flag; active revisions are immutable. |
| `created_at` | TIMESTAMPTZ | Managed by service. |

Indexes:

- `(revision_id, priority) WHERE active = true`.
- GIN index on `predicate_json` is allowed only for admin search; evaluation uses compiled in-memory rule snapshots.

### `feature_flag_approval`

| Field | Type | Required behavior |
|---|---|---|
| `id` | UUID PK | Approval request. |
| `flag_id`, `revision_id` | UUID FK | Target revision. |
| `env` | ENUM | Target environment. |
| `action` | ENUM `activate`,`pause`,`archive`,`emergency_disable`,`extend_remove_by`,`promote_env`,`change_default` | Action under review. |
| `requested_by_actor_id` | UUID | Required. |
| `approved_by_actor_id` | UUID nullable | Must differ from requester. |
| `status` | ENUM `requested`,`approved`,`rejected`,`expired`,`post_emergency_review_required` | Review lifecycle. |
| `risk_class` | ENUM | Copied from flag. |
| `reason`, `incident_id`, `ticket_id` | TEXT nullable | Required where policy states. |
| `expires_at` | TIMESTAMPTZ | 30 minutes for normal approvals; 15 minutes for post-emergency review. |

### `feature_flag_evaluation_log`

Partitioned monthly by `evaluated_at`.

| Field | Type | Required behavior |
|---|---|---|
| `id` | BIGSERIAL PK | Append-only. |
| `env`, `flag_key`, `revision_no` | TEXT/TEXT/INT | Evaluation snapshot. |
| `tenant_id` | UUID nullable | Present only when context includes tenant. |
| `context_hash` | TEXT | SHA256 of canonical safe context. |
| `bucketing_key_hash` | TEXT nullable | SHA256 of chosen bucketing key, never raw ID. |
| `matched_rule_id` | UUID nullable | Null when default returned. |
| `variant` | TEXT | `true`, `false`, variant name, or `json`. |
| `source` | ENUM `server_l1`,`redis_l2`,`database`,`client_cache`,`default_fallback` | Evaluation source. |
| `evaluated_at` | TIMESTAMPTZ | Partition key. |

Retention: 90 days for raw evaluation logs. Aggregates survive per V2-052.

### `feature_flag_salt_manifest`

| Field | Type | Required behavior |
|---|---|---|
| `env` | ENUM `dev`,`staging`,`prod` | Environment boundary. |
| `salt_version` | INT | Monotonic per environment; primary key with `env`. |
| `public_salt_value` | TEXT | Value used by deterministic bucketing and published only through signed SDK manifests. |
| `state` | ENUM `draft`,`active`,`retiring`,`retired`,`rolled_back` | Exactly one active salt per environment. |
| `sdk_manifest_etag` | TEXT | Manifest etag that contains this salt. |
| `created_by_actor_id`, `approved_by_actor_id` | UUID | Two-person approval required for prod. |
| `effective_from`, `retire_after` | TIMESTAMPTZ | Rotation window. |
| `reason`, `ticket_id` | TEXT | Required for rotation and rollback. |

Constraints:

- Partial unique index `(env) WHERE state = 'active'`.
- A prod salt version cannot be activated while any prod experiment revision using the old version is active.
- Rolling back a salt version requires no active experiments, SDK manifest rollback, parity-vector regeneration, and Security plus Release Engineering approval.

### `feature_flag_sdk_manifest`

| Field | Type | Required behavior |
|---|---|---|
| `id` | UUID PK | Manifest release. |
| `env`, `surface` | ENUM/TEXT | One manifest per env and surface release. |
| `manifest_version` | TEXT | Semver or build identifier. |
| `salt_version` | INT | References active salt manifest. |
| `config_etag` | TEXT | Hash of client-safe flag defaults, TTLs, and SDK minimums. |
| `min_api_version`, `min_app_version`, `runtime_version`, `update_channel` | TEXT nullable | Old-client handling gates from V2-050. |
| `signed_payload_digest` | TEXT | Release artifact integrity proof. |
| `state` | ENUM `draft`,`published`,`superseded`,`rolled_back` | Publication lifecycle. |
| `published_at`, `superseded_at` | TIMESTAMPTZ nullable | Release timestamps. |

SDK manifests are generated from Postgres, signed in CI, and consumed by the Go `services/core` evaluator package and TypeScript web/Expo SDK packages. If a client presents an unsupported manifest version or stale salt version, bootstrap returns `426 client.version_unsupported` with safe minimum-version metadata.

### `feature_experiment_metric_contract`

| Field | Type | Required behavior |
|---|---|---|
| `id` | UUID PK | Metric contract for one experiment revision. |
| `flag_id`, `revision_id` | UUID FK | Target experiment. |
| `primary_conversion_event_name` | TEXT | Must be in `allowed_conversion_events_json`. |
| `allowed_conversion_events_json` | JSONB | Non-empty allowlist of safe event names and owning producers. |
| `attribution_window_hours` | INT | 1 to 720; default 168. |
| `exposure_dedupe_window_hours` | INT | Default 24; duplicate exposure for same context/variant/window is ignored. |
| `conversion_dedupe_policy` | ENUM `first_per_context_per_event`,`one_per_order_or_business_id`,`all_unique_conversion_ids` | Determines aggregation. |
| `sampled_exposure_correction` | ENUM `inverse_probability` | Required when `sampling_rate_basis_points` < 100000. |
| `exclude_internal_traffic` | BOOLEAN | Required true in prod. |
| `exclude_test_tenants` | BOOLEAN | Required true in prod. |
| `bot_filter_policy` | ENUM `standard_web_bot_filter`,`authenticated_only`,`not_applicable` | Required. |
| `created_by_actor_id`, `approved_by_actor_id` | UUID | Product owner plus Analytics/Privacy approval. |

### `feature_experiment_exposure_log`

Partitioned monthly by `occurred_at`.

| Field | Type | Required behavior |
|---|---|---|
| `exposure_id` | UUID PK | Returned by evaluate/bootstrap and used for conversion attribution. |
| `env`, `flag_key`, `revision_no`, `salt_version`, `variant` | TEXT/TEXT/INT/INT/TEXT | Assignment snapshot. |
| `context_hash`, `bucketing_key_hash` | TEXT | Hashes only; no raw customer, actor, phone, email, address, or payment data. |
| `surface` | TEXT | Bounded enum from evaluation context. |
| `sampling_rate_basis_points` | INT | Sampling rate used for this record. |
| `sampled_in` | BOOLEAN | False records may be counted in request metrics but are not persisted unless audit sampling requires it. |
| `dedupe_key_hash` | TEXT | Hash of `(env, flag_key, revision_no, context_hash, variant, exposure_dedupe_window)`. |
| `internal_or_test_excluded` | BOOLEAN | True records are excluded from rollup. |
| `occurred_at`, `received_at` | TIMESTAMPTZ | Event timing. |

### `feature_experiment_conversion_log`

Partitioned monthly by `occurred_at`.

| Field | Type | Required behavior |
|---|---|---|
| `conversion_id` | UUID PK | Client or server generated analytics event identity for the conversion; it is not an HTTP replay, dedupe, or conflict key. |
| `env`, `flag_key`, `revision_no`, `variant` | TEXT/TEXT/INT/TEXT | Resolved assignment snapshot. |
| `conversion_event_name` | TEXT | Must match metric contract allowlist. |
| `matched_exposure_id` | UUID nullable | Latest eligible exposure inside attribution window. |
| `context_hash`, `dedupe_key_hash` | TEXT | Hashes only. |
| `business_object_ref_hash` | TEXT nullable | Hash of order/payment/support object if dedupe policy uses it. |
| `attribution_window_hours` | INT | Copied from metric contract. |
| `internal_or_test_excluded` | BOOLEAN | True records are excluded from rollup. |
| `occurred_at`, `received_at` | TIMESTAMPTZ | Event timing. |

### `feature_experiment_rollup`

Nightly aggregate table keyed by `(env, flag_key, revision_no, variant, date, conversion_event_name)`. Stores `sampled_exposure_count`, `estimated_exposure_count`, `conversion_count`, `unique_context_count_estimate`, `sampling_rate_basis_points`, and `metric_contract_id` only. No raw PII. `estimated_exposure_count = round(sampled_exposure_count * 100000 / sampling_rate_basis_points)` when sampling is enabled; if sampling is 100000, sampled and estimated counts are identical.

### `feature_flag_stale_finding`

| Field | Type | Required behavior |
|---|---|---|
| `id` | UUID PK | Finding. |
| `flag_id` | UUID FK | Stale flag. |
| `finding_type` | ENUM `remove_by_expired`,`experiment_ended`,`compliance_review_overdue`,`owner_missing`,`no_evaluation_30d` | Hygiene condition. |
| `severity` | ENUM `P3`,`P2`,`P1` | P1 for compliance-critical overdue. |
| `status` | ENUM `open`,`extended`,`archived`,`resolved` | Lifecycle. |
| `owner_team`, `opened_at`, `resolved_at` | TEXT/TIMESTAMPTZ | Hygiene ownership. |

## Rule Predicate Schema

Rules are a deterministic AND of typed clauses. The JSON shape is:

```json
{
  "schema_version": 1,
  "all": [
    { "field": "tenant_id", "op": "in", "values": ["uuid"] },
    { "field": "device_os", "op": "in", "values": ["android", "ios", "web", "server"] },
    { "field": "app_version", "op": "semver_gte", "value": "1.4.2" },
    { "field": "traffic", "op": "percentage", "basis_points": 5000, "bucket_by": "customer_id" }
  ]
}
```

Allowed clauses:

| Clause | Shape | Evaluation |
|---|---|---|
| `tenant_id in` | `{"field":"tenant_id","op":"in","values":["uuid"]}` | Context tenant must match. |
| `outlet_id in` | `{"field":"outlet_id","op":"in","values":["uuid"]}` | Context outlet must match. |
| `customer_id in` | `{"field":"customer_id","op":"in","values":["uuid"]}` | Allowlist only; raw ID is never logged. |
| `actor_type in` | `{"field":"actor_type","op":"in","values":["customer","operator","owner","picker","rider","platform_admin","system"]}` | Actor class match. |
| `customer_segment in` | `{"field":"customer_segment","op":"in","values":["new","returning","lapsed","vip"]}` | Segment from server context only. |
| `geo_state in` | `{"field":"geo_state","op":"in","values":["KL","TN"]}` | Indian state code without `IN-`. |
| `surface in` | `{"field":"surface","op":"in","values":["backend","web","customer_expo","picker_expo","rider_expo","operator_dashboard","admin_dashboard","owner_portal"]}` | Client/server surface. |
| `device_os in` | `{"field":"device_os","op":"in","values":["android","ios","web","server"]}` | OS/platform match. |
| `app_version semver_gte` | `{"field":"app_version","op":"semver_gte","value":"1.4.2"}` | Uses V2-050 semver parser. |
| `native_build_number gte` | `{"field":"native_build_number","op":"gte","value":120}` | Integer comparison. |
| `runtime_version eq` | `{"field":"runtime_version","op":"eq","value":"1.4.0"}` | EAS runtimeVersion gate. |
| `update_channel in` | `{"field":"update_channel","op":"in","values":["preview","production"]}` | EAS update channel. |
| `api_version gte` | `{"field":"api_version","op":"gte","value":1}` | API major version. |
| `date_time_window` | `{"field":"now","op":"between","from":"2026-07-01T00:00:00Z","to":"2026-07-15T00:00:00Z"}` | Server clock only. |
| `traffic percentage` | `{"field":"traffic","op":"percentage","basis_points":5000,"bucket_by":"customer_id"}` | Uses deterministic bucketing. |

Rules:

- Unknown `field`, unknown `op`, invalid value type, or missing context returns `false`.
- An empty `all` array matches all contexts and is allowed only as the last priority rule.
- `traffic` clauses require `basis_points` from 0 to 100000.
- `bucket_by` must be one of `customer_id`, `tenant_id`, `outlet_id`, `actor_id`, or `anonymous_bucket_id`.
- Compliance-critical flags cannot contain `traffic`, `customer_id`, `customer_segment`, `anonymous_bucket_id`, or multivariate values.
- Rule evaluation cannot perform database reads. Callers must provide context fields derived from server-owned data.

## Evaluation Context Schema

```json
{
  "tenant_id": "uuid optional",
  "outlet_id": "uuid optional",
  "customer_id": "uuid optional",
  "actor_id": "uuid optional",
  "actor_type": "customer|operator|owner|picker|rider|platform_admin|system|anonymous",
  "customer_segment": "new|returning|lapsed|vip optional",
  "geo_state": "two-letter state code optional",
  "surface": "backend|web|customer_expo|picker_expo|rider_expo|operator_dashboard|admin_dashboard|owner_portal",
  "device_os": "android|ios|web|server",
  "app_version": "semver optional",
  "native_build_number": "integer optional",
  "runtime_version": "string optional",
  "update_channel": "development|preview|staging|production optional",
  "api_version": "integer optional",
  "anonymous_bucket_id": "opaque stable ID optional"
}
```

Context constraints:

- Server callers must derive tenant and object scope from authenticated request/session or server-owned object lookup, not from untrusted body fields.
- Client SDKs may send client surface/version/channel fields, but the Go backend re-derives auth, tenant, and object fields for server-only flags.
- Anonymous stable experiments require an opaque `anonymous_bucket_id`. If absent, multivariate and percentage rules using anonymous traffic do not match.
- Context hashing uses canonical JSON with sorted keys after removing nulls and fields not listed in this schema.

## Deterministic Bucketing

### Algorithm

The Go backend evaluator and TypeScript web/Expo SDKs implement this exact algorithm:

```text
salt_record = feature_flag_salt_manifest where env = env and salt_version = revision.salt_version
input = "v1|" + env + "|" + flag_key + "|" + bucketing_key + "|" + salt_record.public_salt_value
hash = SHA256(UTF8(input))
u64 = first 8 bytes of hash interpreted as unsigned big-endian integer
bucket = u64 mod 100000
```

Percentage match:

```text
match = bucket < basis_points
```

Variant selection:

```text
running = 0
for variant in variants_in_declared_order:
  running += variant.weight_basis_points
  if bucket < running:
    return variant.name
return last_variant_name
```

Rules:

- `basis_points` and variant weights are integers. No floating point is used.
- Variant weights must sum exactly to 100000.
- `public_salt_value` is stable per `(env, salt_version)` and is persisted in `feature_flag_salt_manifest`; `FEATURE_FLAG_BUCKETING_SALT_V1` is allowed only as a bootstrap migration input before the table is seeded.
- Client-evaluable flags use the public salt embedded in the signed SDK manifest. Server-only flags may use the same salt because rule bodies and protected context are not sent to clients.
- Changing the active salt value in place is forbidden. A new salt requires a new `salt_version`, a draft SDK manifest, no active experiments on the old salt in the target environment, Security and Release Engineering approval, and parity-vector regeneration.
- Old clients that send a stale `salt_version` may evaluate only cached client-safe defaults until TTL. Bootstrap must return `426 client.version_unsupported` when a stale manifest could produce a different bucket for an active client-safe flag.
- Salt rollback re-publishes the last known safe SDK manifest, marks the failed salt `rolled_back`, blocks new experiment launches, and re-runs 1000-row parity vectors before production write APIs reopen.
- Golden vectors must include at least 1000 `(env, flag_key, bucketing_key, salt_version, expected_bucket, expected_variant)` rows and run in Go backend evaluator, web, and Expo CI.

## API Contract

All errors use the V2-050 problem envelope and include `request_id`, stable `code`, and safe detail fields.

### Evaluation APIs

| Method | Path | Producer | Consumer | Auth | Rate limit |
|---|---|---|---|---|---|
| POST | `/v1/flags/evaluate` | Feature Flag API | Backend services, web SDK, Expo SDK | Public only for client-safe flags; bearer/service token for scoped/server flags | 600/min per actor or IP |
| GET | `/v1/flags/bootstrap` | Feature Flag API | Web SDK, Expo SDK | Public only for client-safe flags | 120/min per actor or IP |
| POST | `/v1/flags/exposures` | Web/Expo SDKs and Go backend callers | Feature Flag API, experiment rollup | Public only for client-safe flags; bearer/service token for server exposures | 1200/min per actor or IP |
| POST | `/v1/flags/conversions` | Web/Expo SDKs and Go backend callers | Feature Flag API, experiment rollup | Same as exposures | 1200/min per actor or IP |

All errors use the V2-050 problem envelope and include `request_id`, stable `code`, and safe detail fields. Privacy constraints: request bodies must not contain phone, email, exact address, exact GPS, payment token, or free-form user input; validation rejects those fields with `flag.context_invalid`.

`POST /v1/flags/evaluate` request:

```json
{
  "flag_keys": ["checkout.button_copy.variant"],
  "context": {
    "tenant_id": "uuid optional",
    "outlet_id": "uuid optional",
    "customer_id": "uuid optional",
    "actor_id": "uuid optional",
    "actor_type": "customer",
    "surface": "customer_expo",
    "device_os": "android",
    "app_version": "1.4.2",
    "native_build_number": 120,
    "runtime_version": "1.4.0",
    "update_channel": "production",
    "anonymous_bucket_id": "opaque optional"
  },
  "include_metadata": true,
  "strict": false,
  "exposure_mode": "none"
}
```

`strict = true` changes unknown-key behavior: any unknown, archived, or non-client-exposable key returns `422 flag.key_unknown` or `403 flag.scope_denied` and the response contains no partial `flags` object. `strict = false` omits unknown keys and lists them in `fallbacks`.

`POST /v1/flags/evaluate` response:

```json
{
  "request_id": "req_123",
  "served_at": "2026-06-15T00:00:00Z",
  "config_etag": "sha256:...",
  "cache_ttl_seconds": 60,
  "source": "server_l1",
  "flags": {
    "checkout.button_copy.variant": {
      "value": "primary",
      "flag_type": "multivariate",
      "variant": "primary",
      "revision_no": 7,
      "salt_version": 1,
      "matched_rule_id": "uuid or null",
      "fallback_reason": null,
      "client_exposure": "all_client_safe",
      "exposure_id": "uuid nullable"
    }
  },
  "fallbacks": [
    {
      "flag_key": "missing.flag",
      "code": "flag.key_unknown",
      "fallback_value": null
    }
  ]
}
```

`GET /v1/flags/bootstrap` query fields: `env`, `surface`, `app_version`, `native_build_number`, `runtime_version`, `update_channel`, optional `sdk_manifest_version`, optional `salt_version`. Response:

```json
{
  "request_id": "req_123",
  "env": "prod",
  "surface": "customer_expo",
  "served_at": "2026-06-15T00:00:00Z",
  "cache_ttl_seconds": 60,
  "config_etag": "sha256:...",
  "sdk_manifest_version": "1.4.2+flags.12",
  "salt_version": 1,
  "min_api_version": 1,
  "min_app_version": "1.4.0",
  "runtime_version": "1.4.0",
  "flags": {
    "checkout.button_copy.variant": {
      "value": "control",
      "flag_type": "multivariate",
      "revision_no": 7,
      "client_exposure": "all_client_safe",
      "cache_ttl_seconds": 60
    }
  }
}
```

Bootstrap returns `426 client.version_unsupported` when the submitted app/runtime/manifest/salt version cannot safely evaluate active client-safe flags. Bootstrap never returns server-only predicates or rule bodies.

`POST /v1/flags/exposures` request:

```json
{
  "exposure_id": "uuid",
  "flag_key": "checkout.button_copy.variant",
  "revision_no": 7,
  "salt_version": 1,
  "variant": "primary",
  "surface": "customer_expo",
  "context": { "actor_type": "customer", "surface": "customer_expo", "device_os": "android" },
  "occurred_at": "2026-06-15T00:00:00Z",
  "sdk_manifest_version": "1.4.2+flags.12"
}
```

Exposure response is `202`:

```json
{
  "request_id": "req_123",
  "accepted": true,
  "deduped": false,
  "rollup_date": "2026-06-15"
}
```

`POST /v1/flags/conversions` is the SDK `tagConversion` endpoint. The request requires the V2-004 `Idempotency-Key` header for HTTP replay; the body `conversion_id` is analytics event identity only and must not be used as replay authority. Request body:

```json
{
  "conversion_id": "uuid",
  "conversion_event_name": "checkout_create_order_tapped",
  "flag_key": "checkout.button_copy.variant",
  "exposure_id": "uuid optional",
  "context": { "actor_type": "customer", "surface": "customer_expo", "device_os": "android" },
  "business_object_ref": "opaque optional business reference",
  "occurred_at": "2026-06-15T00:05:00Z"
}
```

Conversion response is `202` with `accepted`, `deduped`, `attributed`, `matched_exposure_id`, and `rollup_date`. The API returns `422 feature_experiment.conversion_not_allowed` for events absent from the metric contract. Duplicate `conversion_id` values are analytics duplicates governed by the metric contract, not HTTP replays; conflicting immutable analytics identity fields return `409 feature_experiment.conversion_identity_conflict`. Reuse of the same `Idempotency-Key` header with a different canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`.

### Admin APIs

Admin writes require the V2-004 `Idempotency-Key` header, `If-Match` or `expected_revision_no`, reason text, and capability checks.

| Method | Path | Action | Required capability | Approval |
|---|---|---|---|---|
| GET | `/v1/admin/feature-flags` | List definitions | `feature_flags.read` | None |
| GET | `/v1/admin/feature-flags/{key}` | Read definition and active revision | `feature_flags.read` | None |
| GET | `/v1/admin/feature-flags/{key}/status` | Support-safe status and fallback view | `feature_flags.status.read` plus case/ticket reference | None |
| POST | `/v1/admin/feature-flags` | Create draft flag | `feature_flags.write` | Required for prod platform scope |
| POST | `/v1/admin/feature-flags/{key}/revisions` | Create draft revision | `feature_flags.write` | Based on risk |
| POST | `/v1/admin/feature-flags/{key}/revisions/{revision_no}/activate` | Activate revision | `feature_flags.activate` | Required in prod |
| POST | `/v1/admin/feature-flags/{key}/pause` | Pause flag to default | `feature_flags.write` | Required for money/auth/privacy/compliance; optional for low-risk staging |
| POST | `/v1/admin/feature-flags/{key}/archive` | Archive inactive flag | `feature_flags.archive` | Required for compliance-critical |
| POST | `/v1/admin/feature-flags/{key}/emergency-disable` | Safe-off disable | `feature_flags.emergency_disable` | Post-action review for low/money/operational; pre-approval for compliance weakening is forbidden through normal flags |
| POST | `/v1/admin/feature-flags/{key}/approvals` | Request approval | `feature_flags.write` | Based on risk |
| POST | `/v1/admin/feature-flags/{key}/approvals/{approval_id}/decisions` | Approve or reject | `feature_flags.approve` | Approver must differ from requester |
| GET | `/v1/admin/feature-flags/{key}/diff` | Compare env/revision | `feature_flags.read` | None |
| GET | `/v1/admin/feature-flags/{key}/evaluations` | Read sampled telemetry | `feature_flags.telemetry.read` | Step-up for tenant detail |

Common mutation headers:

```json
{
  "Idempotency-Key": "uuid",
  "If-Match": "config_etag or revision etag",
  "X-Step-Up-Token": "single-use token for prod/high-risk actions"
}
```

Common mutation response:

```json
{
  "request_id": "req_123",
  "idempotency_replayed": false,
  "flag_key": "platform.kill_switch.checkout_create_order_enabled",
  "env": "prod",
  "revision_no": 8,
  "state": "active",
  "config_etag": "sha256:...",
  "audit_event_id": "uuid",
  "approval_id": "uuid optional",
  "propagation": {
    "required_by": "2026-06-15T00:01:00Z",
    "observed_pods": 0,
    "target_pods": 12
  }
}
```

An HTTP replay is authorized only by the `Idempotency-Key` header and the shared V2-004 `idempotency_record (tenant_id, scope, key)`: the same key and canonical `request_hash` replays the stored status code/body with `idempotency_replayed = true`, while the same key with a different canonical `request_hash` returns `409 idempotency.key_reuse`.

Create flag body:

```json
{
  "key": "checkout.button_copy.variant",
  "env": "staging",
  "display_name": "Checkout button copy experiment",
  "description": "Tests checkout button label copy.",
  "flag_type": "multivariate",
  "lifecycle_class": "experiment",
  "scope": "experiment",
  "risk_class": "low",
  "client_exposure": "all_client_safe",
  "default_value_json": "control",
  "fail_closed": false,
  "owner_team": "Checkout",
  "owner_contact": "checkout-oncall@example.com",
  "fallback_behavior": "Use existing checkout button copy.",
  "created_reason": "Experiment launch request EXP-123",
  "experiment_ends_at": "2026-07-15T00:00:00Z"
}
```

Create revision body:

```json
{
  "base_revision_no": 6,
  "default_value_json": "control",
  "salt_version": 1,
  "rules": [
    {
      "priority": 100,
      "predicate_json": { "schema_version": 1, "all": [{ "field": "traffic", "op": "percentage", "basis_points": 5000, "bucket_by": "customer_id" }] },
      "value_json": "primary"
    }
  ],
  "variant_schema_json": {
    "variants": [
      { "name": "control", "weight_basis_points": 50000 },
      { "name": "primary", "weight_basis_points": 50000 }
    ]
  },
  "metric_contract": {
    "primary_conversion_event_name": "checkout_create_order_tapped",
    "allowed_conversion_events": ["checkout_create_order_tapped"],
    "attribution_window_hours": 168,
    "exposure_dedupe_window_hours": 24,
    "conversion_dedupe_policy": "first_per_context_per_event",
    "exclude_internal_traffic": true,
    "exclude_test_tenants": true,
    "bot_filter_policy": "standard_web_bot_filter"
  },
  "privacy_review_status": "approved",
  "legal_basis": "legitimate_interest",
  "opt_out_policy": "assign_control_no_logging",
  "reason": "EXP-123 approved launch"
}
```

Activate body:

```json
{
  "expected_revision_no": 7,
  "approval_id": "uuid required in prod",
  "reason": "Ramp to 5 percent after staging checks",
  "rollout_note": "Dashboards healthy for 24h",
  "ticket_id": "REL-123"
}
```

Pause/archive body:

```json
{
  "expected_revision_no": 7,
  "reason": "Rollback after metric regression",
  "ticket_id": "INC-123",
  "target_state": "paused"
}
```

Emergency disable body:

```json
{
  "expected_revision_no": 7,
  "incident_id": "INC-123",
  "reason": "Payment provider incident",
  "target_value_json": false,
  "verify_existing_recovery_visible": true,
  "post_action_review_required": true
}
```

Approval request body:

```json
{
  "revision_no": 7,
  "action": "activate",
  "reason": "Production rollout",
  "ticket_id": "REL-123",
  "expires_at": "2026-06-15T00:30:00Z"
}
```

Approval decision body:

```json
{
  "decision": "approved",
  "reason": "Controls and dashboards verified",
  "step_up_token": "single-use token"
}
```

Status response for support:

```json
{
  "request_id": "req_123",
  "flag_key": "platform.kill_switch.checkout_create_order_enabled",
  "env": "prod",
  "status": "active",
  "current_value_summary": "enabled",
  "fallback_behavior": "New checkout confirmations blocked; existing orders visible.",
  "last_changed_at": "2026-06-15T00:00:00Z",
  "incident_id": "INC-123 optional",
  "support_message_code": "feature.disabled"
}
```

Telemetry query supports `from`, `to`, `variant`, `conversion_event_name`, and optional `tenant_id` only with step-up. Responses are aggregate unless the requester has an active incident/case-bound approval; raw PII is never returned.

Admin API namespace is owned here. V2-030 owns pages that call these routes.

## API-Only Admin and Support Runbooks Before V2-030

The implementation must ship a `zapna-flags` CLI wrapper over the protected admin API and a curl-equivalent runbook. The CLI may not bypass API authorization, idempotency, approval, audit, or step-up checks.

### Release Activation Runbook

1. Inspect current state:
   ```text
   zapna-flags get --env prod --key checkout.button_copy.variant
   zapna-flags diff --env prod --key checkout.button_copy.variant --from-revision 6 --to-revision 7
   ```
2. Request approval:
   ```text
   zapna-flags approval request --env prod --key checkout.button_copy.variant --revision 7 --action activate --ticket REL-123 --reason "Ramp to 5 percent"
   ```
3. Separate approver decides with step-up:
   ```text
   zapna-flags approval decide --env prod --key checkout.button_copy.variant --approval-id <approval_id> --decision approved --step-up-token <token>
   ```
4. Activate with idempotency and expected revision:
   ```text
   zapna-flags activate --env prod --key checkout.button_copy.variant --revision 7 --approval-id <approval_id> --idempotency-key <uuid> --reason "Ramp to 5 percent"
   ```
5. Wait for propagation and attach evidence to the release ticket:
   ```text
   zapna-flags propagation wait --env prod --key checkout.button_copy.variant --etag <config_etag> --timeout-seconds 60
   zapna-flags telemetry summary --env prod --key checkout.button_copy.variant --window 15m
   ```

### Emergency Disable Runbook

1. Incident commander confirms the disabled behavior has a safe fallback and existing records/recovery actions remain visible.
2. Execute emergency safe-off:
   ```text
   zapna-flags emergency-disable --env prod --key platform.kill_switch.checkout_create_order_enabled --expected-revision <n> --target-value false --incident INC-123 --idempotency-key <uuid> --step-up-token <token> --reason "Provider capture incident"
   ```
3. Verify propagation and fallback:
   ```text
   zapna-flags propagation wait --env prod --key platform.kill_switch.checkout_create_order_enabled --etag <config_etag> --timeout-seconds 60
   zapna-flags evaluate --env prod --key platform.kill_switch.checkout_create_order_enabled --context-file safe-server-context.json --strict
   ```
4. Open post-action review if pre-approval was not present:
   ```text
   zapna-flags approval request --env prod --key platform.kill_switch.checkout_create_order_enabled --revision <emergency_revision> --action emergency_disable --ticket INC-123 --reason "Post-action review"
   ```
5. If propagation exceeds 60 seconds, keep the kill-switch value in force, disable non-emergency admin writes with `feature_flags.admin_writes_enabled`, and escalate P1 to SRE/Security.

### Support Status Lookup

Support may not mutate flags. With `feature_flags.status.read` and a case/ticket reference, support can run:

```text
zapna-flags status --env prod --key platform.kill_switch.checkout_create_order_enabled --ticket CASE-123
```

The response may show current enabled/disabled status, fallback behavior, last changed time, support message code, and incident ID. It must not show rule predicates, raw evaluation context, raw actor IDs, or tenant-wide telemetry. If status explains a customer-visible disabled action, support links the case to the owning incident or escalates to Platform/SRE.

### Rollback Runbook

Rollback order is deterministic:

1. Pause the unsafe non-critical rollout flag to default.
2. If the surface still presents risk, call the owning `platform.kill_switch.*` emergency flag.
3. Disable production admin writes only when mutation safety is in question.
4. Revert SDK manifest only when parity or salt mismatch is the root cause.
5. Leave audit, evaluation logs, support status, and recovery routes available.

## State Machines

### Flag Definition

| State | Allowed transitions | Guard |
|---|---|---|
| `draft` | `active`, `archived` | Active requires valid active revision and approvals. |
| `active` | `paused`, `archived` | Archive requires no downstream release gate depends on it. |
| `paused` | `active`, `archived` | Reactivation uses latest approved revision. |
| `archived` | terminal | Archived flags evaluate to default only and cannot receive new revisions. |

### Revision

| State | Allowed transitions | Guard |
|---|---|---|
| `draft` | `pending_approval`, `active`, `rejected` | Direct active allowed only in non-prod low-risk with no approval required. |
| `pending_approval` | `active`, `rejected`, `expired` | Approver differs from requester; approval not expired. |
| `active` | `superseded` | New active revision promoted atomically. |
| `rejected` | terminal | No mutation after rejection. |
| `superseded` | terminal | Historical evaluation/audit reference only. |

### Emergency Disable

1. Caller provides `incident_id`, reason, target safe value, expected revision, and step-up proof.
2. Service validates target value is safer than current behavior.
3. Service writes emergency revision, approval record, audit event, and invalidation message in one transaction.
4. Service records propagation checks from every API pod.
5. If the action did not have pre-approval, it enters `post_emergency_review_required` and must receive second-person review within 15 minutes.
6. Failure to review in time pages Security/SRE and blocks non-emergency production flag changes by the requester.

Compliance weakening, tenant isolation weakening, audit weakening, and two-person-rule weakening cannot use this flow. Those require sealed incident controls outside ordinary flags.

## Background Jobs and Async Work

| Job | Trigger | Behavior | Retry/DLQ | Metrics |
|---|---|---|---|---|
| `feature_flag_cache_invalidator` | flag write transaction | Publishes invalidation and verifies each API pod observed `config_etag`. | Retry 1s/5s/15s; P1 alert after 60s. | invalidation lag, failed pod count. |
| `flag_experiment_rollup` | Nightly 02:00 IST | Applies metric contract allowlist, dedupe, attribution window, sampling correction, internal/test/bot exclusion, and aggregates by flag/revision/variant/date/event. | DLQ after 5 attempts; analyst/SRE alert. | rollup lag, rows processed, rejected conversion count. |
| `flag_stale_audit` | Monthly, first day 06:00 IST | Opens stale findings for expired remove-by, ended experiments, overdue compliance reviews, missing owner, and no evaluation in 30 days. | Retry daily until complete. | stale open total by owner/severity. |
| `flag_registry_lint` | CI and nightly | Validates flag registry entries, remove-by dates, owners, fallbacks, downstream release gates, and archived-key usage. | CI blocks; nightly opens findings. | registry failures by repo/spec. |
| `sdk_parity_vector_check` | CI and release | Runs golden vectors across the Go evaluator package and TypeScript web/Expo packages. | CI blocks release on mismatch. | parity mismatch total. |
| `flag_event_schema_lint` | CI and deployment | Validates every introduced event payload against registered V2-051 schema and producer validation fixtures. | CI/deploy blocks on mismatch. | event schema failure total. |
| `sdk_manifest_publisher` | CI release | Generates signed SDK manifest from Postgres, embeds salt version, publishes manifest, and records `feature_flag.sdk_parity_passed.v1`. | Blocks release on signing/parity failure. | manifest publish total, rollback total. |

## Permissions Matrix

| Action | Allowed actor and capability | Explicitly denied | High-risk control | Audit event | Tests |
|---|---|---|---|---|---|
| Evaluate client-safe flag | Anonymous or authenticated actor for own surface; service derives scope | Cross-tenant object spoof; request for server-only flag | Rate limit; no server-only predicates returned | sampled evaluation log only | public safe, server-only denied, spoofed tenant denied |
| Evaluate server-only flag | Backend service with scoped service token | Client SDKs; user-supplied tenant/body context | Server-derived context required | sampled evaluation log | client cannot request, service context tests |
| Create draft flag | Platform member with `feature_flags.write` | Tenant owner, operator, support, platform member without capability | Fresh step-up in prod | `feature_flag.created` | positive, missing capability denied |
| Activate prod revision | Platform release manager with `feature_flags.activate` plus second approver | Requester approving own change; inactive platform member | Two-person; fresh step-up; expected revision | `feature_flag.activated` | self-approval denied, stale revision denied |
| Launch experiment revision | Experiment owner with `feature_flags.write` plus Analytics/Privacy approval | Product-only launch; missing metric contract; opted-out cohort logging | Approved metric contract; legal basis; opt-out policy; event allowlist | `feature_flag.high_risk_changed` and `feature_experiment.exposure_recorded` | privacy gate, event allowlist, opted-out control |
| Change money/auth/privacy/compliance flag | Owner with specific capability plus Security approval | Product-only approver; tenant owner; support | Two-person; reason; ticket; step-up | `feature_flag.high_risk_changed` | missing security approver denied |
| Emergency safe-off disable | On-call SRE or incident commander with `feature_flags.emergency_disable` | Non-on-call actor; client; tenant operator | Fresh step-up; incident ID; post-action review unless pre-approved | `feature_flag.emergency_disabled` | propagation, post-review, no hide recovery |
| Disable or weaken compliance invariant | No ordinary flag actor | Everyone through normal flag API | Must use sealed incident process outside this spec | `feature_flag.compliance_disable_denied` | normal API always denied |
| Support status lookup | Support/platform member with `feature_flags.status.read` and case reference | Mutation, rule diff, raw telemetry, tenant-wide browsing | Case/ticket required; redacted response only | `feature_flag.status_read` | support redaction, missing ticket denied |
| Read telemetry | Platform member with `feature_flags.telemetry.read` | Tenant/operator/customer | Step-up for tenant-level filters | `feature_flag.telemetry_read` | aggregate allowed, raw PII absent |
| Tag exposure/conversion | SDK with client-safe flag or backend service token | Unknown event, no metric contract, raw PII body, bot/internal traffic in prod rollup | Event allowlist; dedupe; attribution; privacy filters | `feature_experiment.exposure_recorded`, `feature_experiment.conversion_tagged` | dedupe, attribution, allowlist, PII rejection |
| Resolve stale finding | Flag owner with `feature_flags.write` or release manager | Other teams without capability | Reason required; extension max 30 days for non-compliance | `feature_flag.stale_resolved` | extension bounds |
| SDK parity release | Release engineering CI service | Human bypass without release waiver | CI required | `feature_flag.sdk_parity_passed` | mismatch blocks |

## Security and Privacy

- Evaluation contexts must never include phone, email, address, exact GPS, payment tokens, free-form notes, or raw identity documents.
- Evaluation logs store hashes for context and bucketing keys. They never store raw customer IDs.
- Admin diffs redact secrets and long free-form values before audit.
- Web and Expo clients receive only client-safe flag values and TTL metadata, never server-only predicates.
- Admin writes cannot bypass RLS or tenant isolation. Platform cross-tenant reads for telemetry require aggregate mode or case-bound step-up per V2-052.
- Compliance-critical flags are protected by schema constraints and API validation. Any attempt to add traffic percentage, multivariate variants, customer targeting, or client exposure returns `flag.compliance_policy_violation`.
- Normal flag writes cannot disable security invariants. The old evidence key `withtenant_enforcement_enabled` is rejected as an ordinary flag and reclassified as a sealed incident control.
- Experiment events are analytics events. They do not change order/payment/refund source-of-truth state.
- Evaluation endpoint rate limits are keyed by actor where authenticated and by IP/device where anonymous. Abuse spikes produce SRE and fraud/risk signals.
- Every production experiment revision must have `privacy_review_status = approved`, a legal basis, an opt-out policy, and a metric contract before activation. If the user/account/session is opted out and policy is `assign_control_no_logging`, evaluator returns the control/default variant and suppresses exposure/conversion logging.
- Stable anonymous experiments require an opaque `anonymous_bucket_id` generated without raw phone, email, address, or device advertising identifiers. If absent, anonymous percentage or multivariate clauses do not match.
- Internal staff, test tenants, synthetic monitors, known bots, and fraud-filtered traffic are excluded from experiment rollups in prod even if evaluations occur.
- Conversion events must be allowlisted per experiment revision. Unknown conversion events are rejected; known events outside the attribution window are accepted for audit counters but not attributed to experiment conversion counts.

## Experiment Metric Integrity

Experiment assignment is deterministic, but metric attribution is separately governed by `feature_experiment_metric_contract`.

- Exposure identity: one exposure is uniquely identified by `(env, flag_key, revision_no, variant, context_hash, exposure_dedupe_window)`. Duplicate exposures inside the window are ignored for rollup and return `deduped = true`.
- Conversion identity: the API requires `conversion_id` as analytics event identity only. Duplicate IDs are deduped or counted according to `conversion_dedupe_policy`; they never authorize HTTP replay, and conflicting immutable analytics identity fields return `409 feature_experiment.conversion_identity_conflict`.
- Attribution: conversions attach to the most recent eligible exposure for the same `context_hash`, flag, revision, and variant within `attribution_window_hours`.
- Revision changes: exposure and conversion counts do not cross revision boundaries. A conversion after a revision change attributes only to an exposure from the same revision.
- Sampling: `sampling_rate_basis_points` affects exposure persistence only, not assignment. Rollup uses inverse-probability correction for exposure denominators and labels dashboards as estimated when sampling is below 100000.
- Repeated conversions: the metric contract's `conversion_dedupe_policy` decides whether only the first event per context, one event per business object, or all unique conversion IDs count.
- Dashboard formulas: `estimated_exposure_count = sampled_exposure_count * 100000 / sampling_rate_basis_points`; `conversion_rate = conversion_count / estimated_exposure_count`; `unique_context_count_estimate` is a HyperLogLog estimate over deduped `context_hash` values after the same exclusion filters.
- Guardrails: experiment launch must name at least one guardrail metric and rollback threshold. Rollup stores guardrail status as `healthy`, `warning`, or `breached`; breached guardrails block further traffic increases until the owner records a rollback or signed exception.

## Failure Modes

| Failure | Expected behavior | Recovery | Required tests |
|---|---|---|---|
| Redis unavailable | Evaluator uses in-process cache or database; high-risk defaults fail closed if no active revision can be loaded. | Restore Redis; cache invalidator replays latest etag. | Redis outage integration. |
| Database unavailable | Existing in-process/Redis snapshots may serve low-risk flags until TTL; high-risk server decisions fail closed if stale. | API health degraded; SRE alert. | DB outage fail-closed test. |
| Cache invalidation lost | TTL bounds stale behavior; invalidator verification alerts if pod etag lags. | Replay invalidation by etag. | Lost pubsub message test. |
| Client offline | Expo/web SDK returns unexpired client-safe last-known-good; otherwise default. Server-only decisions require API. | Refresh on reconnect/foreground. | Offline Expo/web test. |
| SDK parity drift | CI blocks release on golden-vector mismatch. | Fix SDK or vector manifest before release. | Parity mismatch fixture. |
| Unknown predicate clause | Clause evaluates false and emits fallback metric. | Reject unknown clause at write time; runtime false protects old clients. | Unknown clause unit test. |
| Missing bucketing key | Percentage/multivariate rule does not match; default returned. | Caller supplies stable key or uses default. | Missing-key test. |
| Two admins race activation | Expected revision/CAS rejects stale activation. | Loser reloads diff and retries with new revision. | Concurrent activation test. |
| Audit write fails | Admin mutation fails before activation. | Retry idempotency key after audit store recovers. | Audit-failure transaction test. |
| Emergency disable propagation exceeds 60s | P1 alert fires; incident commander pauses rollout and can disable admin writes. | Investigate pod/cache; manually verify flag etags. | Propagation drill. |
| Stale flag owner missing | Stale finding escalates to Platform/SRE; new promotions for ownerless namespace blocked. | Assign owner or archive flag. | Owner-missing audit test. |
| Salt/SDK manifest mismatch | Bootstrap returns 426 for affected clients; production experiment launches pause. | Republish last known safe manifest or roll forward with regenerated parity vectors. | Salt manifest stale-client and rollback test. |
| Event schema registration missing | Deployment and production activation block before event emission. | Register schema with V2-051 and re-run producer fixtures. | Event schema lint fixture. |
| Experiment metric contract missing or expired | Activation and exposure/conversion logging are denied. | Owner creates approved metric contract and privacy review. | Metric contract activation denial test. |
| Conversion event not allowlisted | Conversion API returns 422 and rollup excludes it. | Add event through approved revision if valid. | Conversion allowlist test. |
| API-only runbook command fails during incident | CLI prints equivalent curl command and request_id; incident commander can retry with same idempotency key. | SRE uses stored idempotency response and API logs to continue. | API-only emergency drill. |

## Edge Cases

- App version pre-release strings are rejected unless V2-050 explicitly allows them.
- `anonymous_bucket_id` reset changes anonymous experiment assignment; experiments requiring stability must use authenticated IDs.
- Variant weight change during active experiment creates a new revision and `bucketing_impact` audit event.
- A flag archived while clients still cache it evaluates to default after TTL and is included in stale-client compatibility tests.
- A user changes tenant/store while a client cache is live; SDK must include tenant/outlet in cache key.
- Time-window rules use server time only; client clock is ignored.
- Multiple matching rules return the first by priority. Equal priority is rejected at write time.
- A tenant is suspended while a tenant-targeted rollout is active; server callers must fail closed based on tenant status before evaluating product flags.

## UI/UX Requirements

Core V2-048 has no route-level admin UI ownership. It still defines UI-facing API semantics:

- V2-030 admin pages must show definition, active revision, draft diff, environment diff, approval state, stale findings, audit history, kill-switch fallback, and propagation status using this API.
- Consuming UIs must not hide existing records or recovery routes when a feature flag is disabled.
- Disabled customer/operator/admin actions must show a stable disabled/error state mapped from `feature.disabled`, not a blank screen.
- Any new surface spec must define fallback UI copy and screenshot coverage for its kill-switch-off state.

## Observability

### Metrics

| Metric | Type | Labels | Purpose |
|---|---|---|---|
| `feature_flag_evaluation_total` | counter | `env`, `flag_key`, `surface`, `source`, `result` | Evaluation volume and source. |
| `feature_flag_evaluation_latency_ms` | histogram | `env`, `surface`, `source` | Evaluator latency. |
| `feature_flag_default_fallback_total` | counter | `env`, `flag_key`, `reason` | Fail-closed/default behavior. |
| `feature_flag_cache_hit_total` | counter | `env`, `tier` | L1/Redis/database source mix. |
| `feature_flag_cache_invalidation_lag_seconds` | histogram | `env`, `pod` | Propagation lag. |
| `feature_flag_admin_write_total` | counter | `env`, `action`, `risk_class`, `result` | Admin mutation tracking. |
| `feature_flag_emergency_disable_total` | counter | `env`, `flag_key`, `review_state` | Emergency safe-off usage. |
| `feature_flag_stale_open_total` | gauge | `env`, `owner_team`, `severity` | Stale hygiene backlog. |
| `feature_flag_sdk_parity_mismatch_total` | counter | `sdk`, `version` | Golden-vector failures. |
| `feature_experiment_exposure_total` | counter | `env`, `flag_key`, `revision_no`, `variant` | Exposure counts. |
| `feature_experiment_estimated_exposure_total` | gauge | `env`, `flag_key`, `revision_no`, `variant` | Sampling-corrected exposure denominator. |
| `feature_experiment_conversion_total` | counter | `env`, `flag_key`, `revision_no`, `variant`, `event_name` | Conversion counts after dedupe and attribution. |
| `feature_experiment_event_rejected_total` | counter | `env`, `flag_key`, `reason` | Unknown event, PII body, stale revision, metric contract missing, or bot/internal exclusion. |
| `feature_flag_event_schema_lint_total` | counter | `event_name`, `result` | Producer schema validation. |
| `feature_flag_runbook_command_total` | counter | `env`, `command`, `result` | API-only runbook execution evidence. |

### Logs

Structured logs include `request_id`, `actor_id_hash`, `tenant_id` where lawful, `env`, `flag_key`, `revision_no`, `source`, `result`, `fallback_reason`, `config_etag`, and `latency_ms`. Admin logs include safe JSON diff digests, not raw sensitive payloads.

Exposure/conversion logs include `exposure_id` or `conversion_id`, `context_hash`, `dedupe_key_hash`, `metric_contract_id`, `sampling_rate_basis_points`, and exclusion reason when applicable. They do not include raw user identifiers, phone, email, address, exact GPS, payment data, or free-form text.

### Traces

Required spans:

- `flags.evaluate`
- `flags.load_snapshot`
- `flags.rule_match`
- `flags.cache_get`
- `flags.cache_invalidate`
- `flags.admin_write`
- `flags.approval_decide`
- `flags.stale_audit`
- `flags.experiment_rollup`

### Alerts

| Alert | Severity | Threshold |
|---|---|---|
| `FeatureFlagEvaluationErrorRateHigh` | P1 | `feature_flag_default_fallback_total{reason!="flag_not_found"}` > 0.5% of evaluations for 5 minutes in prod. |
| `FeatureFlagEmergencyPropagationSlow` | P1 | Any prod emergency disable not observed by all API pods within 60 seconds. |
| `FeatureFlagAuditWriteFailure` | P0 | Any prod admin write fails because audit cannot be persisted. |
| `FeatureFlagSdkParityMismatch` | P1 | Any parity mismatch on release branch. |
| `FeatureFlagComplianceReviewOverdue` | P1 | Any compliance-critical flag past `review_by`. |
| `FeatureFlagStaleBacklogHigh` | P2 | More than 20 open stale findings or any owner with stale P1 older than 1 business day. |
| `FeatureExperimentRollupLag` | P2 | Rollup lag exceeds 24 hours. |
| `FeatureExperimentRejectedEventSpike` | P2 | Rejected experiment events exceed 2% of accepted events for 15 minutes. |
| `FeatureFlagEventSchemaMismatch` | P1 | Any production event schema lint failure. |
| `FeatureFlagSdkManifestStale` | P1 | Any active client-safe flag requires a salt/manifest version not accepted by bootstrap. |

### Dashboards

Dashboards must show evaluation rate/latency, cache source mix, default fallback reasons, invalidation lag by pod, emergency disable history, stale findings by owner, admin writes by risk class, parity gate status, SDK manifest/salt version status, runbook command outcomes, event schema lint status, experiment sampled exposures, estimated exposures, conversions, conversion rate, rejected-event reasons, guardrail status, and rollup lag.

## Testing Plan

### Unit Tests

- Rule schema validation for every allowed clause and rejection case.
- Unknown clauses fail closed.
- Flag key regex and namespace validation.
- Seed inventory fixture validating every core and reserved key against the final regex and approved namespace list.
- `flag_type` value validation.
- Lifecycle date validation for `remove_by`, `review_by`, `experiment_ends_at`, and emergency kill-switch review interval.
- Compliance-critical constraints.
- Deterministic bucketing golden vectors, including boundary buckets.
- Salt version lookup, stale salt rejection, and no active experiment during salt rotation.
- Variant weight sum and selection.
- Semver and runtimeVersion comparisons.
- Context canonicalization and hash stability.
- Fallback behavior mapping by risk class.
- Exposure/conversion dedupe key construction and attribution-window boundary tests.

### Integration Tests

- Migrations, indexes, constraints, and monthly partitions.
- Admin write idempotency and request-hash mismatch.
- Expected revision/CAS conflict.
- Audit write in same transaction as active revision promotion.
- Redis invalidation and pod etag propagation.
- RLS on evaluation logs and telemetry reads.
- Stale audit finding creation/resolution.
- Experiment rollup from sampled exposure and conversion events, including inverse-probability exposure correction.
- Salt manifest publication, SDK manifest rollback, and stale-client 426 behavior.
- Metric contract activation denial when privacy review, event allowlist, legal basis, opt-out policy, or internal/test exclusion is missing.
- API-only runbook staging drill for release activation, emergency disable, support status lookup, propagation wait, and rollback.

### Contract Tests

- OpenAPI schemas for evaluate, bootstrap, exposure, conversion, admin create/revision/activate/pause/archive/emergency-disable, approval request/decision, support status, telemetry query, idempotency replay, and strict-mode error responses.
- JSON fixtures for every request/response body in the API Contract section.
- Problem-envelope error codes.
- Event payload schema fixtures for every introduced `feature_flag.*` and `feature_experiment.*` event.
- Generated TypeScript web/Expo clients compile.
- SDK parity golden vectors run in Go backend evaluator runtime, TypeScript web runtime, and Expo React Native test runtime.
- Old client compatibility for cache TTL and unknown flags.

### E2E Tests

- Staging tenant rollout from default off to one tenant to percentage ramp.
- Emergency safe-off disables new checkout/order entry point while existing order recovery remains visible.
- Approval flow prevents self-approval and enforces fresh step-up.
- Client SDK receives client-safe flags and never receives server-only predicates.
- Experiment exposure/conversion rollup produces aggregate counts without raw PII, rejects unknown conversion events, applies attribution/dedupe rules, excludes internal/test/bot traffic, and labels sampled counts.
- Stale flag audit opens and resolves a finding.

### Permission and Security Tests

- Anonymous client cannot request server-only flags.
- Tenant/operator/customer cannot write or list flag definitions.
- Cross-tenant context spoof does not change server-only evaluation.
- Platform member without `feature_flags.write` cannot mutate.
- Compliance invariant disable through normal API returns `flag.compliance_disable_forbidden`.
- Telemetry raw PII absence test scans stored logs/events.
- Experiment consent/opt-out test verifies opted-out users receive control/default with no exposure or conversion logging.
- Support status lookup returns redacted status only and denies missing case/ticket references.

### Concurrency Tests

- Two simultaneous revision activations produce one winner and one 409.
- Duplicate admin write idempotency key with matching canonical `request_hash` replays stored response.
- Same idempotency key with a different canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`.
- Cache invalidation lost then recovered by TTL/etag replay.
- Worker crash during stale audit resumes without duplicate open findings.
- Duplicate exposure/conversion IDs dedupe deterministically under the metric contract; same `Idempotency-Key` with a different canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`.

### Mobile/Web Tests

- Expo SDK uses tenant/outlet/surface/app version/runtimeVersion/update-channel in cache key.
- Expo SDK returns last-known-good only before TTL and safe default after TTL.
- Web SDK refreshes on focus and handles 426 min-version response.
- No direct component fetches bypass generated flag client in V2-010/V2-013/V2-015/V2-016 consuming apps.

### Observability Tests

- Metrics emitted with bounded labels.
- Alert fixtures fire for fallback spike, propagation lag, audit failure, parity mismatch, and overdue compliance review.
- Trace spans link admin write, audit, invalidation, and evaluation path by `request_id`.
- Dashboard smoke screenshots are attached before production enablement.
- Experiment dashboard fixture validates sampled exposure, estimated exposure, conversion rate, unique-context estimate, rejected-event reasons, and guardrail status formulas.
- Event schema lint fixture rejects unregistered or incompatible producer payloads.
- API-only runbook fixture records `feature_flag_runbook_command_total` for activation, emergency disable, support status, and rollback commands.

## Acceptance Criteria

- [ ] Database schema, constraints, indexes, and partitions match this spec.
- [ ] Seed inventory fixture proves every core and reserved key matches the final regex, namespace allowlist, lifecycle class, and remove/review date policy.
- [ ] Evaluation context, rule predicate, evaluate, bootstrap, exposure, conversion, admin write, approval, support status, telemetry, strict-mode, and idempotency replay schemas are published in OpenAPI and SDK packages.
- [ ] Go backend evaluator and TypeScript web/Expo SDKs pass the same golden bucketing vectors.
- [ ] Bucketing salt source of truth, SDK manifest publication, stale-client 426 handling, rotation approval, and rollback procedure pass deterministic tests.
- [ ] Admin write APIs enforce idempotency, expected revision, reason capture, capability checks, audit, approvals, and cache invalidation.
- [ ] Event payload schemas for every introduced `feature_flag.*` and `feature_experiment.*` event are registered, producer-validated, and covered by contract tests.
- [ ] Emergency safe-off drill in staging proves server propagation under 60 seconds and verifies existing recovery flows remain accessible.
- [ ] Compliance-critical constraints cannot be bypassed through normal flag APIs.
- [ ] Stale-flag audit opens findings for expired remove-by dates, ended experiments, and overdue compliance reviews.
- [ ] Experiment exposure/conversion rollup stores aggregate counts without raw PII and proves dedupe, attribution window, conversion allowlist, sampling correction, bot/internal/test exclusion, revision-boundary behavior, opt-out handling, and dashboard formulas.
- [ ] Metrics, logs, traces, dashboards, alerts, and runbooks exist and are verified in staging.
- [ ] API-only admin/support runbook drill passes in staging before production admin write API is enabled.
- [ ] Experiment analytics readiness gate blocks A/B launches until metric contract, privacy review, legal basis, opt-out policy, event allowlist, guardrails, and rollup dashboards are approved.
- [ ] New-surface release gate lint blocks any major surface without a flag key, fallback, owner, remove-by/review date, tests, observability, and rollback instructions.

## Rollout Plan

1. Add schema, migrations, partitions, constraints, seed inventory, `feature_flag_salt_manifest`, SDK manifest, event schema registrations, and metric-contract tables with all flags inactive except safe defaults.
2. Run pre-rollout registry lint proving every seed and reserved key matches the final regex, namespace allowlist, lifecycle policy, owner, fallback, and concrete remove/review date.
3. Deploy the Go `services/core` evaluator in shadow mode. Server callers compare configured defaults to local hardcoded behavior and emit mismatch metrics without changing behavior.
4. Publish signed SDK manifests and packages from the persisted salt manifest, then run parity vectors in CI for the Go backend evaluator, web, and Expo.
5. Enable `/v1/flags/evaluate`, `/v1/flags/bootstrap`, `/v1/flags/exposures`, and `/v1/flags/conversions` in staging for seeded tenants. Verify cache TTL, invalidation, stale audit, telemetry, event schema validation, experiment dedupe/attribution/sampling, and privacy filters.
6. Run the API-only admin/support runbook drill in staging: release activation, approval decision, emergency disable, support status lookup, propagation wait, telemetry summary, and rollback.
7. Enable production read-only evaluation for internal staff surfaces with client-safe flags only.
8. Enable server-side safe-off kill switches for platform-owned emergency flags.
9. Run emergency-disable drill and attach dashboard evidence.
10. Enable production admin write API for platform release managers behind step-up and two-person approvals. V2-030 UI remains optional until shipped.
11. Enable experiment launches only after analytics readiness gate passes for the specific experiment metric contract and dashboard.
12. Require release gate lint for all new major surfaces.
13. Roll back by disabling admin writes, pausing non-critical flags to defaults, retaining audit/evaluation logs, and leaving emergency kill switches callable. If salt or SDK manifest mismatch is involved, republish the last known safe manifest, return stale clients to 426-safe behavior, block new experiment launches, and re-run parity vectors before reopening writes. Schema rollback is forward-fix only after production data exists.

## Flag Inventory

### Core Flags Owned By V2-048

| Key | Type | Default | Risk | Lifecycle | Owner | Required date | Fallback |
|---|---|---:|---|---|---|---|---|
| `feature_flags.remote_evaluation_enabled` | boolean | `false` | operational | temporary_rollout | Platform/SRE | remove_by `2026-09-30` | SDKs use compiled defaults. |
| `feature_flags.admin_writes_enabled` | boolean | `false` | operational | permanent_operational | Platform/SRE | review_by `2026-07-15` | Reads continue; writes return `feature.disabled`. |
| `feature_flags.experiment_logging_enabled` | boolean | `false` | privacy | permanent_operational | Platform/SRE + Privacy | review_by `2026-07-15` | Evaluation still works; exposure logging disabled. |
| `platform.kill_switch.checkout_create_order_enabled` | boolean | `true` | emergency_kill_switch | emergency_kill_switch | Platform/SRE | review_by `2026-07-15` | New checkout confirmations blocked; existing orders visible. |
| `platform.kill_switch.payment_capture_enabled` | boolean | `true` | emergency_kill_switch | emergency_kill_switch | Platform/SRE + Finance | review_by `2026-07-15` | New prepaid capture blocked; non-payment recovery remains. |
| `platform.kill_switch.order_fulfillment_mutations_enabled` | boolean | `true` | emergency_kill_switch | emergency_kill_switch | Platform/SRE + Ops | review_by `2026-07-15` | Non-recovery fulfillment actions blocked; support recovery allowed. |
| `platform.kill_switch.provider_webhook_processing_enabled` | boolean | `true` | emergency_kill_switch | emergency_kill_switch | Platform/SRE | review_by `2026-07-15` | Webhooks are received into ledger but tenant mutation pauses. |

### Reserved Downstream Flag Keys

| Key | Owner spec | Default before owner spec ships | Lifecycle before activation | Notes |
|---|---|---:|---|---|
| `wallet.enabled` | V2-044 | `false` | temporary_rollout with owner-provided `remove_by` | Deferred unless reclassified. |
| `subscriptions.enabled` | V2-045 | `false` | temporary_rollout with owner-provided `remove_by` | Deferred unless reclassified. |
| `restricted_sku.enforcement_required` | V2-046 | `true` where legally required | compliance_control with owner-provided `review_by` | Compliance-critical; cannot be percentage or multivariate. |
| `reorder_hints.enabled` | V2-047 | `false` | temporary_rollout with owner-provided `remove_by` | Deferred analytics UI. |
| `ondc.channel_enabled` | V2-031 | `false` | temporary_rollout with owner-provided `remove_by` | Deferred/legal-commercial gated. |
| `operator_dashboard.v2_enabled` | V2-013/V2-030 | `false` | temporary_rollout with owner-provided `remove_by` | UI rollout flag. |
| `surge_pricing.enabled` | V2-060 | `false` | temporary_rollout with owner-provided `remove_by` | Deferred unless product approves. |
| `rider_tipping.enabled` | V2-058 | `false` | temporary_rollout with owner-provided `remove_by` | Deferred tax/payout gated. |
| `tenant_data_export.enabled` | V2-061 | `false` | compliance_control with owner-provided `review_by` | High-risk export gate. |
| `phone_change.self_service_enabled` | V2-055 | `false` | temporary_rollout with owner-provided `remove_by` | Support-assisted path may ship first. |
| `substitution_policy.enabled` | V2-059 | `false` unless substitutions are in pilot | temporary_rollout with owner-provided `remove_by` | Must be launch-gated if used. |
| `multi_outlet.routing_enabled` | V2-062 | `false` | temporary_rollout with owner-provided `remove_by` | Deferred until outlet dependencies are ready. |

## Introduced Events

Events must be registered with V2-051 before production. Producer validation is owned by the Feature Flag API or named background job. Consumers are audit storage, release gates, dashboards, analytics rollup, and incident/support tooling. Event payloads must use this common envelope:

```json
{
  "event_id": "uuid",
  "event_name": "feature_flag.activated.v1",
  "schema_version": 1,
  "producer": "feature-flag-api",
  "occurred_at": "2026-06-15T00:00:00Z",
  "env": "prod",
  "request_id": "req_123",
  "actor_id_hash": "sha256 optional",
  "service_actor": "feature-flag-api optional",
  "idempotency_record_scope": "feature_flags.admin.write optional",
  "idempotency_record_ref_hash": "sha256 optional",
  "tenant_id": "uuid optional only when lawful and required",
  "privacy_class": "audit_safe"
}
```

No event payload may contain phone, email, exact address, exact GPS, payment token, raw customer ID, raw actor ID, raw bucketing key, or free-form customer/support text. Actor and context identifiers are hashed unless a V2-052 audit class explicitly requires a case-bound identifier.

| Event | Producer | Consumers | Required payload fields |
|---|---|---|---|
| `feature_flag.created.v1` | Feature Flag API | Audit, release gate | `flag_key`, `flag_id`, `env`, `flag_type`, `lifecycle_class`, `risk_class`, `owner_team`, `client_exposure`, `remove_by`, `review_by`, `created_reason_digest` |
| `feature_flag.revision_created.v1` | Feature Flag API | Audit, diff UI, release gate | `flag_key`, `flag_id`, `revision_id`, `revision_no`, `base_revision_no`, `rules_digest`, `salt_version`, `metric_contract_id`, `risk_class`, `safe_diff_digest` |
| `feature_flag.approval_requested.v1` | Feature Flag API | Audit, approval queue | `approval_id`, `flag_key`, `revision_no`, `action`, `requested_by_actor_hash`, `risk_class`, `ticket_id`, `expires_at` |
| `feature_flag.approval_decided.v1` | Feature Flag API | Audit, approval queue | `approval_id`, `flag_key`, `revision_no`, `decision`, `decided_by_actor_hash`, `requester_actor_hash`, `ticket_id`, `decision_reason_digest` |
| `feature_flag.activated.v1` | Feature Flag API | Audit, cache invalidator, dashboards | `flag_key`, `flag_id`, `revision_id`, `revision_no`, `previous_revision_no`, `config_etag`, `salt_version`, `approval_id`, `rollout_note_digest` |
| `feature_flag.paused.v1` | Feature Flag API | Audit, dashboards | `flag_key`, `revision_no`, `previous_status`, `new_status`, `reason_digest`, `ticket_id`, `config_etag` |
| `feature_flag.archived.v1` | Feature Flag API | Audit, release gate, stale audit | `flag_key`, `revision_no`, `archived_by_actor_hash`, `reason_digest`, `downstream_dependency_count` |
| `feature_flag.rule_changed.v1` | Feature Flag API | Audit, diff UI | `flag_key`, `revision_no`, `rules_digest_before`, `rules_digest_after`, `safe_diff_digest`, `bucketing_impact` |
| `feature_flag.high_risk_changed.v1` | Feature Flag API | Audit, Security, dashboards | `flag_key`, `revision_no`, `risk_class`, `approval_id`, `ticket_id`, `step_up_proof_hash`, `safe_diff_digest` |
| `feature_flag.emergency_disabled.v1` | Feature Flag API | Audit, incident tooling, dashboards | `flag_key`, `revision_no`, `incident_id`, `target_value_digest`, `previous_value_digest`, `post_action_review_required`, `config_etag`, `propagation_deadline_at` |
| `feature_flag.cache_invalidated.v1` | Cache invalidator | Dashboards, SRE | `config_etag`, `flag_key`, `revision_no`, `target_pod_count`, `observed_pod_count`, `lag_ms`, `result` |
| `feature_flag.status_read.v1` | Feature Flag API | Audit, support QA | `flag_key`, `case_id_hash`, `reader_actor_hash`, `redaction_level`, `support_message_code` |
| `feature_flag.stale_detected.v1` | Stale audit job | Audit, release gate | `finding_id`, `flag_key`, `finding_type`, `severity`, `owner_team`, `remove_by`, `review_by`, `opened_at` |
| `feature_flag.stale_resolved.v1` | Feature Flag API | Audit, release gate | `finding_id`, `flag_key`, `resolution`, `resolved_by_actor_hash`, `extension_until`, `reason_digest` |
| `feature_flag.sdk_parity_passed.v1` | SDK parity CI | Release gate, dashboards | `manifest_version`, `salt_version`, `sdk_versions`, `golden_vector_digest`, `runtime_matrix`, `result` |
| `feature_flag.sdk_manifest_published.v1` | SDK manifest publisher | Release gate, dashboards | `manifest_version`, `salt_version`, `config_etag`, `signed_payload_digest`, `surface`, `state` |
| `feature_experiment.exposure_recorded.v1` | Feature Flag API | Experiment rollup | `exposure_id`, `flag_key`, `revision_no`, `salt_version`, `variant`, `context_hash`, `dedupe_key_hash`, `sampling_rate_basis_points`, `sampled_in`, `metric_contract_id`, `excluded_reason` |
| `feature_experiment.conversion_tagged.v1` | Feature Flag API | Experiment rollup | `conversion_id`, `conversion_event_name`, `flag_key`, `revision_no`, `variant`, `matched_exposure_id`, `context_hash`, `dedupe_key_hash`, `metric_contract_id`, `attributed`, `excluded_reason` |
| `feature_experiment.rollup_completed.v1` | Rollup job | Analytics, dashboards | `flag_key`, `revision_no`, `date`, `metric_contract_id`, `sampled_exposure_count`, `estimated_exposure_count`, `conversion_count`, `unique_context_count_estimate`, `rejected_event_count`, `guardrail_status` |

Version compatibility: adding optional fields is allowed in `.v1`; removing or changing type requires a new event version. Producers must validate payloads before enqueue and deployment blocks if `flag_event_schema_lint` fails.

## Implementation Notes

- Build evaluator core as a Go package/runtime under `services/core` for authoritative backend decisions.
- TypeScript implementations are web/Expo SDK parity consumers only; backend runtime must not depend on a TypeScript/Node evaluator package.
- Compile active flag snapshots into deterministic in-memory structures; do not interpret arbitrary JSON expressions dynamically at hot path beyond this schema.
- Use Redis for L2 cache and pubsub invalidation; Postgres remains source of truth.
- Evaluation uses server-supplied context for authoritative Go backend decisions.
- Generate SDK manifests from `feature_flag_sdk_manifest`; do not embed ad hoc salt or flag defaults from environment variables.
- SDKs expose `getBoolean`, `getVariant`, `getJson`, `isInRollout`, `refresh`, `getSource`, and `tagConversion`.
- Every SDK method returns value plus metadata: `source`, `servedAt`, `revisionNo`, `cacheTtlSeconds`, and `fallbackReason`.
- `tagConversion` calls `POST /v1/flags/conversions` with a required `Idempotency-Key` header, a required body `conversion_id` used only as analytics event identity, and an allowlisted `conversion_event_name`; SDKs must expose no API for raw free-form conversion payloads.
- Do not use old mobile SDK assumptions as implementation input.

## Open Questions

No V2-048 product behavior decisions remain open in this repaired spec.

External dependency verification remains a production gate: V2-001, V2-004, V2-026, V2-050, V2-051, V2-052, and V2-030 contracts must be verified by their owners before production enablement. That verification is outside this worker scope and is not a hidden approval in this spec.

Non-blocking follow-ups:

- Whether to evaluate a self-hosted third-party flag product after six months if maintenance exceeds one engineer-week per quarter.
- Whether V2-030 should expose significance calculations later or keep raw exposure/conversion counts only.
- Whether later experiment tooling should add statistical-significance analysis; v1 remains deterministic assignment plus aggregate metric integrity only.

## Definition of Done

- The implemented system satisfies all acceptance criteria in this spec.
- Admin UI work is explicitly handed to V2-030 and is not a hidden dependency for evaluator, SDK, cache, audit, stale audit, or emergency disable delivery.
- No ordinary flag can weaken tenant isolation, audit, two-person approval, DPDP obligations, or legally required compliance enforcement.
- Release gate lint prevents new major surfaces from shipping without concrete flag, fallback, owner, lifecycle date, test, observability, and rollback evidence.
- Production enablement remains blocked until upstream dependency verification, event schema registration, seed inventory lint, salt/SDK manifest tests, experiment metric-integrity tests, and API-only runbook drills pass.
