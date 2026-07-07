spec_id: V2-030
title: V2-030: Admin Dashboard, Platform Config UI, and Team Management
contract_status: Blocked Pending Upstream Readiness Gates
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-030-admin-dashboard-platform-config-ui-and-team-management.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-030: Admin Dashboard, Platform Config UI, and Team Management

## Status

Not production-ready. V2-030 can move to implementation only after the dependency readiness gates in this spec have passing evidence for every listed upstream contract and the OpenAPI/event/audit schemas below are registered.

This is a hand-authored production contract for the platform-admin web surface. It replaces the generic V2 scaffold for V2-030 and uses `specs/30-admin-dashboard-platform-config.md` only as historical evidence.

## Owner

- Primary owner: Frontend platform owner.
- Required reviewers: Security owner, SRE owner, finance owner, and privacy/compliance owner.
- Runtime owner: Storefront API owner for `/v1/admin/*` routes; admin-dashboard owner for `apps/admin-dashboard/*`.

## Summary

V2-030 defines `apps/admin-dashboard`, a platform-team-only Next.js App Router web app for platform configuration, platform team management, approval workflows, revenue reporting, audit review for this surface, and read-only store-owner visibility.

The platform admin dashboard is not the operator dashboard and is not the owner portal. Store owners, store operators, pickers, riders, and customers cannot sign in to this app. Store-owner data is visible to platform members only through purpose-bound read routes with masking, case capture where required, and audit.

## Problem

The old spec had useful evidence for platform config, revenue dashboards, team management, and two-person approvals, but it left route ownership, permission-denied behavior, admin network controls, owner visibility, form validation, visual tests, and production rollout under-specified. It also used role labels in places where the production model must use capability checks.

## Goals

- Define the exact admin-dashboard route inventory and the APIs each route consumes.
- Keep platform members, store owners, operators, and support/admin staff as separate personas.
- Use capability-based access only; role labels are display and assignment bundles, not authorization predicates.
- Make config changes safe with schema validation, optimistic concurrency, fresh step-up, approval workflows, audit, and cache invalidation.
- Provide platform team management without allowing self-approval, self-escalation, or last-admin lockout.
- Define read-only store-owner visibility without creating an owner-portal route or store-owner admin login.
- Require per-route loading, empty, error, stale, conflict, validation, permission-denied, and visual/a11y states.
- Provide testable rollout, rollback, observability, and audit requirements.

## Non-Goals

- `apps/operator-dashboard` routes, store operations workflows, and operator staff management; those remain outside V2-030.
- `apps/owner-portal` base shell or owner self-service routes. V2-030 only defines what the platform admin dashboard can display about store owners.
- Feature flag engine semantics, SDK evaluation, and bucketing. V2-030 consumes the flag engine and owns only admin-dashboard gating around V2-030 routes.
- Payment, refund, payout, tax, GST filing, order mutation, fraud decision execution, DPDP erasure execution, tenant export execution, and ONDC flows. This spec may render approval requests from those domains but does not execute their domain actions.
- A generic admin template, packaged admin theme, server-driven UI framework, role-string authorization, or any admin database pool that bypasses RLS for interactive web requests.
- Admin UI saved views are deferred from the V2-030 MVP. Filters may persist only in URL/query state until a later spec defines saved-view APIs, permissions, retention, rollout, and tests.

## Users and Personas

| Persona | Definition | Admin-dashboard access |
|---|---|---|
| Platform member | A Zapna employee or contractor with an active `platform_member` record and explicit capabilities. | Allowed only when network, device, session, and capability checks pass. |
| Platform config steward | Platform member allowed to read or write selected platform config namespaces. | Config routes only for granted namespaces. |
| Platform finance viewer | Platform member allowed to read and export revenue aggregates. | Revenue routes only. Tenant detail requires explicit capability and audit. |
| Platform team manager | Platform member allowed to invite, grant, revoke, or suspend platform members. | Team routes only, with high-risk changes protected by step-up and approvals. |
| Approver | Platform member with an approval capability for a specific protected action type. | Approval routes only for eligible requests; requester cannot approve own request. |
| Store owner | Tenant-side business principal. | Denied from admin-dashboard. May appear as a masked, read-only tenant-owner record. |
| Store operator | Tenant staff operating store workflows. | Denied from admin-dashboard. Uses operator surfaces owned elsewhere. |
| Customer, picker, rider | End-user and field app personas. | Denied from admin-dashboard. |
| System worker | Trusted backend job processing admin outbox, approvals, expiry, and exports. | No UI access; service tokens scoped per job. |

`platform_admin`, `finance_analyst`, `sre`, and similar labels can exist as assignable bundles, but UI and API authorization must evaluate `effective_capabilities`.

## Assumptions

- V2-004 provides authenticated Storefront API, generated OpenAPI clients, tenant isolation, RLS, idempotency records, standard error envelopes, and request correlation.
- V2-026 provides staff authentication, fresh-factor step-up, session revocation, the canonical high-risk action registry, the protected two-person approval source-of-truth table `auth_two_person_approval`, and the shared protected-action guard.
- V2-050 owns API namespace policy. V2-030 uses only `/v1/admin/*` for admin-dashboard consumed APIs.
- V2-052 owns audit retention and immutable audit storage. V2-030 emits audit events and exposes scoped audit views.
- V2-048 provides feature flag evaluation and rollout controls; no V2-030 security invariant can be disabled by an ordinary feature flag.
- All admin-dashboard data calls use generated TypeScript clients. React components do not call `fetch` directly.
- Upstream contracts are not assumed ready by this spec. Each dependency must pass the readiness gate table in the rollout section before any staging or production route flag is enabled.

## Dependencies

| Type | Dependency | Contract consumed |
|---|---|---|
| Upstream | V2-004 Storefront API base | `/v1` routing, auth envelope, idempotency, RLS, generated clients, standard errors. |
| Upstream | V2-011 Notifications | Platform invitation and approval notifications through approved channels. |
| Upstream | V2-012 PhonePe PG | Revenue event source and payout config protected-action requests, not payment execution. |
| Upstream | V2-013 Operator Dashboard Base | Shared web design tokens and component patterns only; no persona inheritance. |
| Upstream | V2-021 Provisioning | Tenant and store-owner activation/readiness fields. |
| Upstream | V2-026 Auth Step-Up | Fresh factor, target-bound step-up proof/token references, session posture, action registry, `auth_two_person_approval`, and shared guard enforcement. |
| Upstream | V2-048 Feature Flags | Route rollout flags and admin-dashboard kill switches. |
| Upstream | V2-050 API Versioning | `/v1/admin/*` namespace, generated TypeScript client compatibility. |
| Upstream | V2-051 Event Registry | Event names and schema versions emitted by V2-030. |
| Upstream | V2-052 Audit Retention | Audit table storage, retention classes, sealed evidence access. |
| Upstream | V2-040 GST/Invoicing | Revenue report invoice summary fields where present. |
| Downstream | V2-049 Cost Guards | May add admin cost routes under `/admin/costs`, but not owned here. |
| Downstream | V2-052, V2-053, V2-061 | May render approval/audit links, but execution belongs to those specs. |

## Route Ownership

V2-030 owns these `apps/admin-dashboard` routes and no other web app routes.

| Route | Owned by V2-030 | Purpose | Required read capability | Mutations on route | Primary data dependencies |
|---|---|---|---|---|---|
| `/admin` | Yes | Shell landing and capability-aware redirect. | `admin.shell.access` | None | `/v1/admin/session/bootstrap` |
| `/admin/platform-config` | Yes | Platform config registry, grouped editor, safe diff preview. | `admin.config.read` | Config change request create. | Config APIs, approval APIs, audit APIs |
| `/admin/platform-config/:key/audit` | Yes | Config-key audit timeline. | `admin.config.audit.read` | None | V2-052 audit view |
| `/admin/approvals` | Yes | Pending, completed, rejected, expired protected-action queue. | `admin.approvals.read` | Bulk none; row approve/reject links. | Approval APIs |
| `/admin/approvals/:requestId` | Yes | Approval detail, diff preview, eligible action controls. | `admin.approvals.read` | Approve, reject, cancel own pending request. | Approval APIs, originating spec summary |
| `/admin/team` | Yes | Platform team list, filters, status, capability bundles. | `admin.team.read` | Invite drawer, bulk none. | Team APIs |
| `/admin/team/invite` | Yes | Dedicated invite route for deep links and reload-safe form state. | `admin.team.invite` | Create platform invitation. | Team APIs, notifications |
| `/admin/team/:memberId` | Yes | Platform member detail, capability grants, revoke, suspend. | `admin.team.read` | Grant/revoke capabilities, suspend/reactivate. | Team APIs, approval APIs |
| `/admin/team/:memberId/audit` | Yes | Platform-member audit timeline. | `admin.team.audit.read` | None | V2-052 audit view |
| `/admin/revenue` | Yes | Summary, by-tenant, and by-stream revenue dashboards. | `admin.revenue.read` | CSV export request. | V2-012/V2-040 revenue APIs |
| `/admin/revenue/tenants/:tenantId` | Yes | Tenant revenue drilldown with masked tenant context. | `admin.revenue.tenant.read` | CSV export request if allowed. | Revenue APIs, tenant directory |
| `/admin/tenants` | Yes | Platform tenant directory for supportable owner visibility entry. | `admin.tenants.read` | None | V2-021 tenant summaries |
| `/admin/tenants/:tenantId/owners` | Yes | Read-only store-owner visibility with masking and purpose capture. | `admin.tenant_owner.read` | Purpose-bound PII unmask request only. | V2-021 owner records, V2-026 step-up, audit |
| `/admin/audit` | Yes, scoped | Audit search for V2-030 resources only. | `admin.audit.read` | Export denied in MVP. | V2-052 audit view |
| `/admin/access-denied` | Yes | Stable denied state for known authenticated users. | None | None | Bootstrap error only |

Routes not in this table require a separate owning spec before implementation. Feature-flag admin routes, cost-guard routes, legal-hold routes, tenant export routes, support routes, and risk-rule routes may mount under `/admin/*` later, but V2-030 only owns the shared shell and approval deep-link behavior for external protected actions.

## Capability Model

### Capability Rules

- The server derives `effective_capabilities` from active capability grants, active bundles, member status, network posture, device posture, and session state.
- Client code must check capabilities only to render, disable, or hide controls. The server repeats authorization for every API action.
- A platform member cannot grant a capability they do not have unless an approval request with the matching grant action is approved.
- A platform member cannot grant, revoke, suspend, reactivate, or approve actions for themself.
- At least two active members must retain the combined ability to approve high-risk admin actions before any team mutation can be applied.
- Store-owner, operator, picker, rider, and customer roles never map to platform capabilities.

### Capabilities Introduced by V2-030

| Capability | Scope | Allows | High-risk controls |
|---|---|---|---|
| `admin.shell.access` | Platform member | Load admin shell after network and session checks. | Network allowlist/private access required. |
| `admin.config.read` | Platform config | Read non-sensitive config values and metadata. | Sensitive values remain masked. |
| `admin.config.audit.read` | Platform config audit | View config audit timelines. | PII-safe audit fields only. |
| `admin.config.write.copy` | Platform config copy | Request customer-facing copy changes. | Version check, reason, audit. |
| `admin.config.write.ops` | Platform config ops | Request operational config changes that are not protected. | Version check, reason, audit. |
| `admin.config.write.pricing` | Platform config pricing | Request pricing config changes. | Fresh step-up plus two-person approval. |
| `admin.config.network_policy.write` | Admin network policy | Request allowed CIDR/VPN/private access changes. | Fresh step-up plus two-person approval. |
| `admin.approvals.read` | Approval queue | View approval requests relevant to held approval capabilities. | Mask payload fields by sensitivity. |
| `admin.approvals.approve.<action>` | Per action type | Approve or reject matching protected action request envelopes through the V2-026 approval workflow. | Fresh V2-026 step-up proof; requester cannot approve. |
| `admin.team.read` | Platform team | View platform members and active capability summaries. | Sensitive contact fields masked unless allowed. |
| `admin.team.invite` | Platform team | Invite platform members with allowed bundles/capabilities. | Duplicate guard, audit, invitation TTL. |
| `admin.team.capability.write` | Platform team | Request capability grant/revoke changes. | High-risk grants require approval. |
| `admin.team.suspend.request` | Platform team | Request suspension of platform member. | Fresh step-up plus two-person approval. |
| `admin.team.suspend.approve` | Platform team | Approve another member suspension. | Fresh step-up; no self-approval. |
| `admin.team.reactivate.request` | Platform team | Request reactivation of suspended platform members. | Fresh step-up plus two-person approval when high-risk capabilities would become active. |
| `admin.team.audit.read` | Platform team audit | View platform member audit timelines. | PII-safe audit fields. |
| `admin.revenue.read` | Platform revenue | View aggregate revenue metrics. | No raw order/customer PII. |
| `admin.revenue.tenant.read` | Platform revenue | View tenant-level revenue drilldown. | Tenant detail audit. |
| `admin.revenue.export` | Platform revenue | Create CSV export job for allowed revenue scope. | Reason required; export audit. |
| `admin.tenants.read` | Tenant directory | View tenant summaries. | No customer/order detail. |
| `admin.tenant_owner.read` | Tenant owners | View masked store-owner records. | Purpose capture for tenant detail. |
| `admin.tenant_owner.pii.read` | Tenant owners | Temporarily unmask owner email/phone. | Fresh step-up, active case, audit, short TTL. |
| `admin.recovery.replay` | Admin recovery | Request replay of failed V2-030 config apply or export jobs. | Fresh step-up; approval for protected namespaces or export artifacts. |
| `admin.recovery.reconcile` | Admin recovery | Record reconciliation findings for config version skew or export job state. | Fresh step-up; no direct value/content override without approval. |
| `admin.audit.read` | V2-030 audit | Search V2-030 audit events. | No general compliance export. |

## User Journeys

1. Platform member opens `/admin`; network, device, session, and capability bootstrap succeed; the shell redirects to the first route the member can read.
2. Platform config steward edits a non-sensitive copy key, sees a diff preview, submits with `expected_version`, and receives applied state plus audit link.
3. Finance lead requests a pricing key change, completes fresh step-up, sees the request move to pending approval, and cannot self-approve it.
4. Eligible approver opens `/admin/approvals/:requestId`, reviews the masked diff, completes fresh step-up for that request, approves, and the backend applies the change exactly once.
5. Team manager invites a platform member with a capability bundle, handles duplicate invitation or expired link states, and sees audit rows for invite and activation.
6. Team manager requests suspension of a member; last-admin and self-suspension guards are enforced before the request enters the approval queue.
7. Finance viewer opens revenue dashboard, filters a valid date range, exports allowed aggregate CSV, and sees export job progress, success, or failure.
8. Platform support member opens tenant owner visibility, sees masked owner records, enters a support case and fresh step-up to temporarily reveal owner contact fields, and all reveals are audited.

## Functional Requirements

- FR-030-001: `apps/admin-dashboard` must be a separate Next.js App Router app from operator, owner, customer, picker, and rider surfaces.
- FR-030-002: The admin app must block route data requests until `/v1/admin/session/bootstrap` returns `member_status=active`, `network_access=allowed`, and at least one route capability.
- FR-030-003: Production admin-dashboard must require two restricted-access layers before authentication: private/VPN or identity-aware proxy access, plus an infrastructure allowlist for approved identities, devices, or CIDRs. Public internet access must be denied before authentication and denied again at the app/API layer with `admin.network_denied`; exceptions require SRE and security approval, an expiry <= 4 hours, and audit.
- FR-030-004: All admin-dashboard API calls must use generated TypeScript clients from the OpenAPI contract; direct component-level transport calls are forbidden.
- FR-030-005: All admin-dashboard endpoints consumed by this spec must live under `/v1/admin/*`.
- FR-030-006: Platform config must be driven by a server-owned key registry with type, namespace, sensitivity, validation schema, write policy, owner spec, default, rollback behavior, and cache invalidation channel.
- FR-030-007: Config writes must use `expected_version`, server validation, server diff calculation, idempotency key, audit reason, and immutable audit event before any cache invalidation or notification.
- FR-030-008: Pricing, network policy, provider lock, high-risk team, payout-config, erasure-override, and tenant-force-cancel action requests must require fresh V2-026 step-up proof and a second eligible approver through `auth_two_person_approval` when rendered by this app. V2-030 may show the request, diff, and domain payload but must not treat a local row as approval authority.
- FR-030-009: Provider selection locks are read-only. PhonePe PG, MSG91, Twilio WhatsApp, Mailgun, FCM, Gemini, MapmyIndia, and OSRM cannot be replaced through V2-030 UI.
- FR-030-010: Native ERPNext/Frappe auto-update controls are future-only and must not render as current V2-030 controls. If legacy cleanup metadata exposes `erpnext_auto_update_enabled`, it must render read-only blocked/false and attempts to set true return `admin.config.auto_update_prohibited`.
- FR-030-011: Platform team management must store platform members separately from store owners and tenant staff.
- FR-030-012: Team invite, capability grant/revoke, suspend, reactivate, and invitation resend actions must audit actor, target, reason, request id, idempotency key, and result.
- FR-030-013: A platform member cannot approve their own request, mutate their own capabilities, suspend themself, or create a state with fewer than two active high-risk approvers.
- FR-030-014: Revenue dashboard must expose only aggregate financial data needed for platform revenue analysis. Raw customer PII, payment instrument data, and order item detail are not returned to this UI.
- FR-030-015: Revenue export must be an audited job when the estimated row count exceeds the synchronous export limit; completed exports expire within 24 hours.
- FR-030-016: Store-owner visibility must return masked owner contact fields by default and must never grant store owners admin-dashboard access.
- FR-030-017: Store-owner PII reveal requires `admin.tenant_owner.pii.read`, active purpose/case id, fresh step-up, a maximum 15 minute reveal TTL, and audit of both denied and successful reveals.
- FR-030-018: Every route must implement the state matrix in this spec, including permission-denied and partial-permission states.
- FR-030-019: Real-time events and cache invalidation are hints only; TanStack Query remains the source for refreshed server state.
- FR-030-020: Visual, accessibility, permission, validation, and denial tests listed here must pass before any production enablement flag is turned on.
- FR-030-021: High-risk team invitations and reactivations must require requester fresh V2-026 step-up proof, create or link an `auth_two_person_approval` request, return that V2-026 `approval_request_id` and `status=awaiting_approval`, withhold invitation delivery or reactivation until the shared guard returns an approved/executed result, and audit all denied, pending, approved, rejected, expired, and applied states.
- FR-030-022: Revenue dashboards must compute metrics only from the finance source contract defined in this spec, expose formula/provenance metadata in every response, and fail closed with `admin.revenue.source_unavailable` when source freshness or reconciliation evidence is missing.
- FR-030-023: Store-owner PII copy actions must be blocked unless a copy-intent API call succeeds first. Copy intent, clipboard success, clipboard failure, denied copy, and retry events must be audited without raw PII in the event, log, metric, or telemetry payload.
- FR-030-024: Manual replay, override, and reconciliation operations must use explicit recovery capabilities, fresh target-bound V2-026 step-up proof, approval through `auth_two_person_approval` when protected data or exports are affected, immutable audit events, named runbook owners, and reconciliation evidence before closure.
- FR-030-025: Product analytics for V2-030 must use the privacy-safe event schemas in this spec. Raw PII, tenant names, emails, phone numbers, config values, approval payloads, export URLs, and free-text reasons are forbidden in analytics.

## Non-Functional Requirements

- Admin shell bootstrap p95 latency must be <= 300 ms excluding identity provider latency.
- Config, team, and approval read endpoints must have p95 <= 400 ms for pages of 50 rows.
- Config/team mutation acknowledgement must have p95 <= 800 ms excluding notification dispatch.
- Revenue summary and by-stream queries must have p95 <= 1500 ms for date ranges up to 366 days; if not, the API must return async job state rather than timing out.
- Admin-dashboard must meet WCAG 2.2 AA, keyboard-only operation, visible focus, 200 percent zoom, high contrast, reduced motion, and long localized string tests.
- Logs, metrics, traces, crash reports, and analytics must not contain raw secrets, raw config values marked sensitive, OTPs, tokens, payment identifiers beyond approved opaque IDs, CSV contents, or unnecessary PII.
- The UI must remain usable at desktop 1440 px, tablet 834 px, and mobile-width 390 px, even though the app is platform-team-only.

## Domain Invariants

- A platform member is not a store owner. A store owner is not a platform member.
- Authorization uses capabilities, object predicates, session posture, and network posture; role labels do not authorize.
- Interactive admin web/API traffic must not use a broad RLS-bypass pool.
- Cross-tenant tenant detail reads require a platform-scoped API path, explicit capability, object predicate, reason where required, and audit.
- Config cache invalidation occurs only after the config value transaction commits.
- Protected actions are applied only once, after the V2-026 shared guard validates the step-up proof, `auth_two_person_approval` requirement, target binding, and current capability, by the owning domain executor.
- Approval requester and approver separation is enforced by V2-026 and must require different active actors, sessions, and device bindings for protected two-person approvals.
- Expired approval requests cannot be approved or extended; a new request is required through the V2-026 approval workflow.
- Sensitive config values are never rendered in clear text. The UI can display masked current value, last changed metadata, and validation hints.
- Store-owner visibility is read-only in V2-030. Store-owner team/staff management belongs to owner/operator specs.
- Feature flags can disable route entry points but cannot disable server-side authorization, audit, fresh step-up, approval enforcement, RLS, admin network restrictions, or the V2-026 shared guard.
- The generated OpenAPI contract is the source of truth for `/v1/admin/*` operationIds, DTO names, pagination, error codes, and idempotency behavior. UI code cannot hand-author alternate DTO shapes.
- V2-030-owned tables are source of truth only for admin membership, admin capability grants, admin config registry/value/change requests, admin action request envelopes, admin access cases, and admin export jobs. They are not the security source of truth for two-person approval; V2-026 owns `auth_two_person_approval` and the shared guard. Upstream commerce, payment, invoice, provisioning, identity, feature flag, event, and audit data remains source-owned by the upstream specs.
- Revenue values displayed by V2-030 are projections from the finance source contract in this spec and cannot be recomputed in the browser.
- A PII reveal identifier is not a bearer authorization token. It is bound server-side to the member, session, device posture, case, tenant, owner, step-up proof, and expiry, and can only be used for remask/copy-audit correlation.
- Manual recovery APIs cannot directly edit config values, audit rows, export contents, revenue facts, or upstream records. They may replay idempotent jobs or record reconciliation outcomes only through the contracts in this spec.

## Data Model

V2-030 owns the admin-specific tables below. Tables that already belong to V2-004, V2-011, V2-012, V2-021, V2-026, V2-048, V2-051, or V2-052 remain owned by those specs.

| Entity | Required fields | Constraints and indexes | Ownership |
|---|---|---|---|
| `platform_member` | `id`, `email`, `name`, `phone_e164`, `status`, `identity_subject`, `created_at`, `activated_at`, `suspended_at`, `deactivated_at` | Unique active `email`; `status in ('invited','active','suspended','deactivated')`; index `(status, created_at desc)` | V2-030 |
| `platform_member_invitation` | `id`, `email`, `name`, `invited_by_member_id`, `capability_bundle_ids`, `capability_ids`, `status`, `approval_request_id`, `requester_step_up_proof_ref`, `token_hash`, `expires_at`, `accepted_at`, `revoked_at` | Unique active invitation per email; token stored as hash only; TTL <= 24 hours; high-risk invitations remain `awaiting_approval` and cannot send tokens until linked V2-026 approval applies | V2-030 + V2-011 notification |
| `platform_capability_grant` | `id`, `member_id`, `capability`, `scope_json`, `granted_by_member_id`, `grant_request_id`, `granted_at`, `revoked_at`, `revoked_by_member_id` | Unique active `(member_id, capability, scope_hash)`; high-risk grants reference approved request | V2-030 |
| `platform_capability_bundle` | `id`, `name`, `description`, `capabilities`, `created_at`, `retired_at` | Bundle names are display labels only; authorization expands to capabilities | V2-030 |
| `platform_config_key_registry` | `key`, `namespace`, `value_type`, `schema_json`, `sensitivity`, `write_policy`, `owner_spec_id`, `cache_scope`, `rollback_behavior`, `invalidation_channel`, `revert_eligibility_json`, `default_value_json`, `read_only_reason` | `write_policy in ('read_only','single_writer','step_up','two_person','sealed')`; `rollback_behavior in ('none','previous_version','explicit_target_version','owner_executor')`; `invalidation_channel in ('admin_config','pricing_rules','network_policy','provider_lock','none')`; registry changes are protected actions | V2-030 |
| `platform_config_value` | `key`, `value_json`, `version`, `updated_by_member_id`, `updated_at`, `effective_at`, `previous_value_hash` | PK `key`; optimistic writes require matching `version`; sensitive values encrypted or stored by reference | V2-030 |
| `platform_config_change_request` | `id`, `key`, `old_value_hash`, `new_value_json_encrypted`, `new_value_hash`, `expected_version`, `status`, `requested_by_member_id`, `approval_request_id`, `reason`, `requester_step_up_proof_ref`, `created_at`, `applied_at` | No domain idempotency columns or uniqueness; HTTP replay state is owned by V2-004 `idempotency_record` keyed by `(tenant_id, scope, key)`; `approval_request_id` links to V2-026 `auth_two_person_approval` when required; status indexed with created time | V2-030 |
| `platform_admin_action_request` | `id`, `action_type`, `origin_spec_id`, `requested_by_member_id`, `status`, `payload_encrypted`, `payload_hash`, `reason`, `expires_at`, `resolved_at`, `approval_request_id`, `approval_result_ref`, `requester_step_up_proof_ref`, `approver_step_up_proof_ref`, `execution_result` | UI/domain envelope only; `approval_request_id` links to V2-026 `auth_two_person_approval`; pending envelopes expire or mirror V2-026 terminal results; index `(status, expires_at)` | V2-030 owns table and UI envelope only; V2-026 owns approval authority; originating spec owns action execution |
| `admin_access_case` | `id`, `case_type`, `external_ticket_ref`, `tenant_id`, `opened_by_member_id`, `reason`, `status`, `expires_at`, `closed_at` | Required for owner PII reveal; TTL <= 24 hours unless legal hold spec extends | V2-030 + V2-052 audit |
| `admin_export_job` | `id`, `export_type`, `requested_by_member_id`, `filters_json`, `status`, `object_ref`, `expires_at`, `row_count`, `error_code`, `source_provenance_json`, `created_at`, `completed_at` | Export files expire <= 24 hours; sensitive exports are not in V2-030 MVP; revenue exports retain source provenance hash | V2-030 for revenue exports |

Audit data is not duplicated in these tables. All state changes emit V2-052 audit events.

### Source of Truth and Ownership

| Domain object | Source of truth | Producer | Consumer | Privacy and retention |
|---|---|---|---|---|
| Admin member identity link | `platform_member.identity_subject` plus V2-026 session subject | V2-030 team APIs and V2-026 auth | Admin bootstrap, team UI, audit | Member email/phone masked outside team detail; audit stores safe ids and hashes. |
| Effective admin capabilities | Active `platform_capability_grant` expanded through `platform_capability_bundle`, session/network/device posture, and object predicates | V2-030 API at request time | Admin UI route guards and all `/v1/admin/*` server authorization | Role labels are display-only and never logged as the authorization reason. |
| Platform config registry/value | `platform_config_key_registry` and `platform_config_value` | V2-030 config APIs and config apply worker | Admin config UI, approval executor, cache reconciler | Sensitive values encrypted or referenced; browser receives masks/hashes only. |
| Protected admin actions | V2-026 `auth_two_person_approval` plus V2-030 `platform_admin_action_request` UI/domain envelope | V2-026 protected requester/approval routes create and resolve approval authority; V2-030 or originating specs create masked envelopes and payload summaries | Approval UI, domain executors, audit views | `platform_admin_action_request` is not an alternate approval authority; payload display uses sensitivity metadata; full payload remains encrypted/sealed. |
| Owner access cases and reveals | `admin_access_case` plus V2-052 audit evidence | V2-030 access-case and PII reveal APIs | Tenant-owner visibility route and support audit | Case-scoped, time-limited, masked by default; no owner PII in analytics/telemetry. |
| Revenue dashboard facts | `admin_revenue_fact_v1` read model produced from V2-012 payment/settlement facts and V2-040 invoice/GST summaries | Finance data pipeline owned by finance owner with V2-012/V2-040 reviewers | V2-030 revenue APIs and exports | Aggregate financial data only; no customer PII, payment instrument data, or order item details. |
| Audit events | V2-052 immutable audit store | V2-030 APIs/workers | Scoped audit routes, support review, compliance evidence | Retention class and sealed evidence access are owned by V2-052. |

### Config Rollback and Invalidation Rules

`platform_config_key_registry` is the source of truth for rollback and invalidation behavior. The OpenAPI response for every config key must include these fields.

| Key class or namespace | Required `rollback_behavior` | Required `invalidation_channel` | Revert eligibility | Approval and audit |
|---|---|---|---|---|
| Customer-facing copy | `previous_version` | `admin_config` | Any retained prior version from the last 30 days when the current schema still validates it | Single-writer unless key policy says otherwise; audit `admin.config.revert_requested` and final state. |
| Operational non-sensitive config | `previous_version` | `admin_config` | Any retained prior version from the last 7 days when owner spec does not mark the key non-revertible | Single-writer or step-up by key policy; audit required. |
| Pricing config | `explicit_target_version` | `pricing_rules` | Prior version retained by pricing policy and approved by eligible non-requester | Fresh requester V2-026 step-up proof plus `auth_two_person_approval`; fail closed if V2-012/V2-040 compatibility evidence or V2-026 runtime execution is absent. |
| Admin network policy | `explicit_target_version` | `network_policy` | Only target versions that preserve at least two active high-risk approvers with network access | Fresh requester V2-026 step-up proof plus `auth_two_person_approval` by the shared guard; SRE runbook review required. |
| Provider selection locks | `none` | `provider_lock` | Not revertible in V2-030 because provider changes are read-only | Attempts return `admin.config.read_only`; audit denied write. |
| Legacy `erpnext_auto_update_enabled` cleanup metadata | `none` | `none` | Not revertible because native ERPNext/Frappe config controls are future-only and absent from current V2-030 writes | Attempts to set true return `admin.config.auto_update_prohibited`; audit denied write. |
| Sealed/high-risk owner-spec keys | `owner_executor` | Channel named by owner spec | V2-030 can request only; owner executor determines revert safety | Fresh V2-026 step-up proof and approval; V2-030 records request/audit envelope and owner executor records domain outcome. |

If the registry omits `rollback_behavior`, `invalidation_channel`, or `revert_eligibility_json`, the config route must render the key as blocked and the API must return `admin.config.registry_incomplete` for write or revert attempts.

### Revenue Source Contract and Formulas

V2-030 does not calculate revenue from orders, payment captures, refunds, or invoices directly. It consumes `admin_revenue_fact_v1`, a finance-owned read model with one immutable row per finance event grain and the fields below. The finance owner is accountable for daily reconciliation with V2-012 and V2-040.

Required fact fields: `fact_id`, `source_event_id`, `source_event_type`, `source_spec_id`, `tenant_id`, `order_id?`, `invoice_id?`, `payout_id?`, `event_time_utc`, `business_date_ist`, `currency`, `gross_order_total_minor`, `refund_principal_minor`, `platform_commission_minor`, `customer_fee_minor`, `merchant_subscription_fee_minor`, `adjustment_minor`, `gateway_fee_minor`, `gst_output_tax_minor`, `merchant_payout_minor`, `settlement_status`, `invoice_status`, `source_provenance_hash`, and `reconciled_at`.

Metric formulas:

- `gross_gmv_minor = sum(gross_order_total_minor)` for captured, non-voided commerce facts in the requested `business_date_ist` range.
- `refunds_minor = sum(refund_principal_minor)` for refunds effective in the requested `business_date_ist` range.
- `gmv_minor = gross_gmv_minor - refunds_minor`. Dashboard label `GMV` must use this net formula and expose gross/refund components in provenance metadata.
- `platform_revenue_minor = sum(platform_commission_minor + customer_fee_minor + merchant_subscription_fee_minor + adjustment_minor)`. GST collected on platform fees is shown separately as `gst_output_tax_minor` and is not counted in platform revenue.
- `order_count = count(distinct order_id)` where `gross_order_total_minor > 0` and the source event is captured in the range. Fully refunded orders remain counted and are visible through refund components.
- `aov_minor = round_half_up(gmv_minor / order_count)`; when `order_count = 0`, AOV is `null`, not zero.
- `comparison_delta_percent = ((current_period_metric - comparison_period_metric) / abs(comparison_period_metric)) * 100`, rounded to two decimals; when the comparison denominator is zero, the delta is `null` and `comparison_state='no_comparison_base'`.
- `merchant_payout_minor` and `gateway_fee_minor` are reporting/provenance fields, not platform revenue unless an upstream finance contract explicitly reclassifies them.

Rules:

- Currency is `INR` in V2-030 MVP. A mixed-currency response must fail with `admin.revenue.currency_not_supported`.
- Date filters are inclusive of `from` and exclusive of `to` using `business_date_ist`; event timestamps remain stored in UTC.
- Every revenue API response must include `source_provenance` with `source_model='admin_revenue_fact_v1'`, `source_specs=['V2-012','V2-040']`, `freshness_as_of`, `reconciled_at`, `source_provenance_hash`, `formula_version='admin_revenue_formula_v1'`, and `reconciliation_status`.
- If `reconciliation_status` is `missing`, `failed`, or older than 24 hours for completed prior business days, the API returns `admin.revenue.reconciliation_missing` instead of a normal dashboard response unless the route is explicitly rendering a degraded freshness state.
- Finance owner reviews golden fixtures before production: no orders, single captured order, partial refund, full refund, GST fee split, subscription fee, gateway fee, payout pending, invoice missing, and reconciliation mismatch.

## API Contract

All errors use the V2-050 problem envelope with `type`, `code`, `message`, `correlation_id`, and field errors where relevant. All mutating endpoints require the `Idempotency-Key` header unless explicitly listed as read-only. Clients may send an optional `X-Request-ID`; the server generates one when it is absent or invalid. `X-Request-ID` is correlation-only and cannot dedupe, replay, authorize, or conflict a mutation. The OpenAPI document for V2-030 must expose the exact `operationId` and component schema names in this section; generated TypeScript clients are the only allowed transport path for the admin-dashboard UI.

### OpenAPI Common Components

- `AdminProblem`: `type`, `code`, `message`, `correlation_id`, `field_errors?`, `retry_after_seconds?`, `safe_details?`. `safe_details` cannot contain raw PII, raw config values, tokens, cookies, approval payloads, export URLs, or CSV contents.
- `AdminFieldError`: `field`, `code`, `message`.
- `AdminCursorPageMeta`: `next_cursor?`, `limit`, `result_count`, `server_time`, `freshness_as_of?`.
- `AdminCursorPage<T>`: `data`, `page`.
- `AdminMutationResult`: `status`, `resource_id`, `audit_event_id`, `approval_request_id?`, `job_id?`, `server_time`.
- `AdminSourceProvenance`: `source_model`, `source_specs`, `freshness_as_of`, `reconciled_at?`, `source_provenance_hash`, `formula_version?`, `reconciliation_status`.
- `AdminSafeActor`: `member_id`, `display_name`, `email_masked?`, `status`.
- `AdminStepUpProof`: `step_up_proof_ref`, `target_action`, `target_resource_id`, `expires_at`. The reference is opaque to V2-030 clients and is consumed through the V2-026 shared guard; API handlers store only safe proof references or hashes and never authorize from decoded token fields alone.
- Request correlation: mutating and read calls may include the optional `X-Request-ID` header. The server returns and audits the supplied or generated `correlation_id`, but this value is never part of idempotency, authorization, or conflict checks.

Required enums:

- `AdminNetworkAccess`: `allowed`, `denied`.
- `AdminDevicePosture`: `allowed`, `needs_review`, `denied`.
- `AdminMemberStatus`: `invited`, `active`, `suspension_requested`, `suspended`, `reactivation_requested`, `deactivated`.
- `AdminInvitationStatus`: `awaiting_approval`, `pending_acceptance`, `accepted`, `revoked`, `expired`, `approval_rejected`.
- `AdminApprovalStatus`: `pending`, `approved`, `rejected`, `expired`, `cancelled`, `executing`, `applied`, `execution_failed_retriable`, `execution_failed_terminal`.
- `AdminConfigWritePolicy`: `read_only`, `single_writer`, `step_up`, `two_person`, `sealed`.
- `AdminConfigRollbackBehavior`: `none`, `previous_version`, `explicit_target_version`, `owner_executor`.
- `AdminConfigInvalidationChannel`: `admin_config`, `pricing_rules`, `network_policy`, `provider_lock`, `none`.
- `AdminExportStatus`: `queued`, `running`, `ready`, `downloaded`, `expired`, `failed_retriable`, `failed_terminal`, `cancelled`.
- `AdminCaseStatus`: `open`, `closed`, `expired`.
- `AdminPiiCopyPhase`: `intent`, `clipboard_success`, `clipboard_failed`, `denied`.
- `AdminRecoveryAction`: `config_apply_replay`, `export_replay`, `config_reconcile`, `export_reconcile`.

Idempotency semantics:

- Mutating endpoints require the `Idempotency-Key` header unless the endpoint is explicitly read-only. Replay state is written only to the shared V2-004 `idempotency_record` with primary key `(tenant_id, scope, key)`, where `scope` is server-derived from the admin operation and `key` is the header value.
- The server computes and stores `request_hash` in `idempotency_record` from the normalized method, path, canonical request body, tenant, actor, and authorization context. The request body must not carry a replay or dedupe identifier.
- Reusing the same `Idempotency-Key` for the same tenant and scope with the same server-computed `request_hash` returns the stored response and does not create a second audit event.
- Reusing the same `Idempotency-Key` for the same tenant and scope with a different server-computed `request_hash` returns `admin.idempotency_payload_mismatch`.
- Reusing `X-Request-ID` with a different `Idempotency-Key` or payload remains correlation-only and must not return a replay, dedupe, or conflict result.
- Missing header returns `admin.idempotency_key_required`.
- Read endpoints ignore an accidental `Idempotency-Key` header and never create idempotency records.

Pagination semantics:

- Cursor endpoints accept `cursor?` and `limit`; `limit` defaults to 50 and must be `1..100`.
- Cursor tokens are opaque, scoped to actor, operationId, filters, and expiry <= 15 minutes.
- Invalid or expired cursors return `admin.pagination.cursor_invalid`.

### Endpoint Operation Matrix

| `operationId` | Method and path | Request schema | Response schema | Idempotency | Owner and privacy |
|---|---|---|---|---|---|
| `adminGetSessionBootstrap` | GET `/v1/admin/session/bootstrap` | `AdminSessionBootstrapQuery` | `AdminSessionBootstrapResponse` | Read-only | Storefront API owner; no route data until member/network/device checks pass. |
| `adminListConfigKeys` | GET `/v1/admin/config` | `AdminListConfigKeysQuery` | `AdminCursorPage<AdminConfigKeySummary>` | Read-only | V2-030 config owner; values masked by sensitivity. |
| `adminGetConfigKey` | GET `/v1/admin/config/{key}` | `AdminConfigKeyPath` | `AdminConfigKeyDetail` | Read-only | V2-030 config owner; sensitive values are masks/hashes only. |
| `adminCreateConfigChangeRequest` | POST `/v1/admin/config/{key}/change-requests` | `AdminCreateConfigChangeRequest` | `AdminConfigChangeRequestResponse` | Required | V2-030 config owner; encrypted new value stored backend-only. |
| `adminListConfigAuditEvents` | GET `/v1/admin/config/{key}/audit` | `AdminConfigAuditQuery` | `AdminCursorPage<AdminAuditEventSummary>` | Read-only | V2-052 audit owner; scoped safe summaries only. |
| `adminCreateConfigRevertRequest` | POST `/v1/admin/config/{key}/revert-requests` | `AdminCreateConfigRevertRequest` | `AdminConfigChangeRequestResponse` | Required | V2-030 config owner; follows registry rollback behavior. |
| `adminListApprovals` | GET `/v1/admin/approvals` | `AdminListApprovalsQuery` | `AdminCursorPage<AdminApprovalSummary>` | Read-only | V2-030 approval UI owner over V2-026-linked envelopes; payload fields masked by sensitivity. |
| `adminGetApproval` | GET `/v1/admin/approvals/{requestId}` | `AdminApprovalPath` | `AdminApprovalDetail` | Read-only | V2-030 approval UI owner; object visibility predicate required and source result comes from linked V2-026 approval state. |
| `adminApproveApproval` | POST `/v1/admin/approvals/{requestId}/approve` | `AdminApproveRequest` | `AdminApprovalResolutionResponse` | Required | V2-030 approval UI/domain envelope owner; V2-026 shared guard consumes approver proof and updates `auth_two_person_approval`. |
| `adminRejectApproval` | POST `/v1/admin/approvals/{requestId}/reject` | `AdminRejectRequest` | `AdminApprovalResolutionResponse` | Required | V2-030 approval UI/domain envelope owner; rejection reason safe-audited after V2-026 approval result. |
| `adminCancelApproval` | POST `/v1/admin/approvals/{requestId}/cancel` | `AdminCancelApprovalRequest` | `AdminApprovalResolutionResponse` | Required | V2-030 approval UI/domain envelope owner; requester-only cancel links to V2-026 pending request. |
| `adminListTeamMembers` | GET `/v1/admin/team` | `AdminListTeamMembersQuery` | `AdminCursorPage<AdminTeamMemberSummary>` | Read-only | V2-030 team owner; contact fields masked unless detail capability allows. |
| `adminCreateTeamInvitation` | POST `/v1/admin/team/invitations` | `AdminCreateTeamInvitationRequest` | `AdminTeamInvitationResponse` | Required | V2-030 team owner; high-risk grants create approval and do not send invite until approved. |
| `adminResendTeamInvitation` | POST `/v1/admin/team/invitations/{id}/resend` | `AdminResendInvitationRequest` | `AdminTeamInvitationResponse` | Required | V2-030 team owner and V2-011 notification; no raw token returned. |
| `adminRevokeTeamInvitation` | POST `/v1/admin/team/invitations/{id}/revoke` | `AdminRevokeInvitationRequest` | `AdminTeamInvitationResponse` | Required | V2-030 team owner; token hash invalidated. |
| `adminGetTeamMember` | GET `/v1/admin/team/{memberId}` | `AdminTeamMemberPath` | `AdminTeamMemberDetail` | Read-only | V2-030 team owner; object predicate by member id. |
| `adminCreateCapabilityGrant` | POST `/v1/admin/team/{memberId}/capability-grants` | `AdminCreateCapabilityGrantRequest` | `AdminCapabilityMutationResponse` | Required | V2-030 team owner; high-risk grant returns approval request. |
| `adminDeleteCapabilityGrant` | DELETE `/v1/admin/team/{memberId}/capability-grants/{grantId}` | `AdminDeleteCapabilityGrantRequest` | `AdminCapabilityMutationResponse` | Required | V2-030 team owner; last-approver guard enforced. |
| `adminCreateMemberSuspendRequest` | POST `/v1/admin/team/{memberId}/suspend-requests` | `AdminCreateMemberSuspendRequest` | `AdminTeamProtectedActionResponse` | Required | V2-030 team owner; requester step-up plus approval required. |
| `adminCreateMemberReactivateRequest` | POST `/v1/admin/team/{memberId}/reactivate` | `AdminCreateMemberReactivateRequest` | `AdminTeamProtectedActionResponse` | Required | V2-030 team owner; high-risk capability restoration requires requester step-up plus approval. |
| `adminListTeamMemberAuditEvents` | GET `/v1/admin/team/{memberId}/audit` | `AdminTeamAuditQuery` | `AdminCursorPage<AdminAuditEventSummary>` | Read-only | V2-052 audit owner; safe summaries only. |
| `adminGetRevenueSummary` | GET `/v1/admin/revenue/summary` | `AdminRevenueQuery` | `AdminRevenueSummaryResponse` | Read-only | Finance owner; aggregate facts and source provenance only. |
| `adminListRevenueByTenant` | GET `/v1/admin/revenue/by-tenant` | `AdminRevenueTenantRowsQuery` | `AdminCursorPage<AdminRevenueTenantRow>` | Read-only | Finance owner; tenant identifiers masked unless tenant detail capability applies. |
| `adminListRevenueByStream` | GET `/v1/admin/revenue/by-stream` | `AdminRevenueStreamQuery` | `AdminRevenueStreamResponse` | Read-only | Finance owner; aggregate stream values only. |
| `adminGetTenantRevenue` | GET `/v1/admin/revenue/tenants/{tenantId}` | `AdminTenantRevenueQuery` | `AdminTenantRevenueResponse` | Read-only | Finance owner; no customer/order item PII. |
| `adminCreateRevenueExport` | POST `/v1/admin/revenue/exports` | `AdminCreateRevenueExportRequest` | `AdminRevenueExportResponse` | Required | V2-030 export owner; CSV object expires <= 24 hours. |
| `adminGetExportJob` | GET `/v1/admin/exports/{jobId}` | `AdminExportJobPath` | `AdminExportJobDetail` | Read-only | V2-030 export owner; download URL is short-lived and never logged. |
| `adminListTenants` | GET `/v1/admin/tenants` | `AdminListTenantsQuery` | `AdminCursorPage<AdminTenantSummary>` | Read-only | V2-021 provisioning owner; no customer/order detail. |
| `adminListTenantOwners` | GET `/v1/admin/tenants/{tenantId}/owners` | `AdminTenantOwnersQuery` | `AdminTenantOwnersResponse` | Read-only | V2-021 owner read model plus V2-030 masking; owner PII masked by default. |
| `adminRevealTenantOwnerPii` | POST `/v1/admin/tenants/{tenantId}/owners/pii-reveal` | `AdminRevealTenantOwnerPiiRequest` | `AdminRevealTenantOwnerPiiResponse` | Required | V2-030 owner visibility; no bearer reveal token, no cache storage. |
| `adminRecordTenantOwnerPiiCopy` | POST `/v1/admin/tenants/{tenantId}/owners/pii-copy-events` | `AdminTenantOwnerPiiCopyEventRequest` | `AdminTenantOwnerPiiCopyEventResponse` | Required | V2-030 owner visibility and V2-052 audit; no raw PII in payload. |
| `adminCreateAccessCase` | POST `/v1/admin/access-cases` | `AdminCreateAccessCaseRequest` | `AdminAccessCaseResponse` | Required | V2-030 access-case owner; case-scoped support purpose. |
| `adminListAuditEvents` | GET `/v1/admin/audit/events` | `AdminAuditEventsQuery` | `AdminCursorPage<AdminAuditEventSummary>` | Read-only | V2-052 audit owner; V2-030 resource scope only. |
| `adminReplayConfigApplyJob` | POST `/v1/admin/recovery/config-apply-replays` | `AdminReplayConfigApplyRequest` | `AdminRecoveryActionResponse` | Required | SRE runbook owner with config owner review; no direct value edit. |
| `adminReplayRevenueExportJob` | POST `/v1/admin/recovery/revenue-export-replays` | `AdminReplayRevenueExportRequest` | `AdminRecoveryActionResponse` | Required | SRE runbook owner with finance review; no CSV content edit. |
| `adminRecordConfigReconciliation` | POST `/v1/admin/recovery/config-reconciliations` | `AdminConfigReconciliationRequest` | `AdminRecoveryActionResponse` | Required | SRE runbook owner and config owner; records finding only. |
| `adminRecordExportReconciliation` | POST `/v1/admin/recovery/export-reconciliations` | `AdminExportReconciliationRequest` | `AdminRecoveryActionResponse` | Required | SRE runbook owner and finance owner; records finding only. |

### Request and Response Schema Field Requirements

- `AdminSessionBootstrapResponse`: `member: AdminSafeActor`, `effective_capabilities: string[]`, `routes: {route_id,path,read_capability,enabled,denied_reason?}[]`, `network_access`, `device_posture`, `step_up_methods: {method,available,targetable_actions[]}[]`, `feature_flags: Record<string, boolean>`, `server_time`.
- `AdminConfigKeySummary`: `key`, `namespace`, `value_type`, `sensitivity`, `write_policy`, `rollback_behavior`, `invalidation_channel`, `revert_eligible`, `version`, `masked_value`, `value_hash`, `last_changed_at`, `last_changed_by`, `read_only_reason?`.
- `AdminConfigKeyDetail`: summary fields plus `schema_json`, `cache_scope`, `owner_spec_id`, `default_value_masked`, `allowed_actions`, `revert_eligibility`.
- `AdminCreateConfigChangeRequest`: `expected_version`, `new_value`, `reason`, `effective_at?`, `requester_step_up_proof_ref?`.
- `AdminCreateConfigRevertRequest`: `target_version`, `reason`, `requester_step_up_proof_ref?`.
- `AdminConfigChangeRequestResponse`: `change_request_id`, `key`, `status`, `approval_request_id?`, `expected_version`, `server_version?`, `audit_event_id`, `idempotency_replayed`, `server_time`.
- `AdminApprovalSummary`: `request_id`, `action_type`, `origin_spec_id`, `requested_by`, `status`, `created_at`, `expires_at`, `masked_summary`, `eligible_actions`.
- `AdminApprovalDetail`: summary fields plus `payload_hash`, `safe_diff`, `sensitivity_map`, `requester_is_actor`, `requires_step_up`, `audit_summary`.
- `AdminApproveRequest`: `approver_step_up_proof_ref`, `comment?`.
- `AdminRejectRequest`: `approver_step_up_proof_ref`, `reason`.
- `AdminCancelApprovalRequest`: `reason`.
- `AdminApprovalResolutionResponse`: `request_id`, `status`, `execution_status?`, `audit_event_id`, `idempotency_replayed`, `server_time`.
- `AdminTeamMemberSummary`: `member_id`, `display_name`, `email_masked`, `phone_masked?`, `status`, `capability_bundle_ids`, `capability_count`, `last_active_bucket?`, `version`.
- `AdminTeamMemberDetail`: summary fields plus `active_grants`, `assignable_actions`, `active_sessions_summary`, `pending_requests`.
- `AdminCreateTeamInvitationRequest`: `email`, `name`, `phone_e164?`, `bundle_ids`, `capability_ids`, `reason`, `requester_step_up_proof_ref?`.
- `AdminTeamInvitationResponse`: `invitation_id?`, `email_masked`, `status`, `expires_at?`, `approval_request_id?`, `requires_approval`, `notification_status?`, `audit_event_id`, `idempotency_replayed`.
- `AdminCreateCapabilityGrantRequest`: `capability`, `scope`, `reason`, `requester_step_up_proof_ref?`.
- `AdminDeleteCapabilityGrantRequest`: `reason`, `requester_step_up_proof_ref?`.
- `AdminCapabilityMutationResponse`: `member_id`, `status`, `grant_id?`, `approval_request_id?`, `audit_event_id`, `idempotency_replayed`.
- `AdminCreateMemberSuspendRequest`: `reason`, `requester_step_up_proof_ref`.
- `AdminCreateMemberReactivateRequest`: `reason`, `requester_step_up_proof_ref?`, `restore_capability_grant_ids?`.
- `AdminTeamProtectedActionResponse`: `member_id`, `member_status`, `approval_request_id?`, `status`, `audit_event_id`, `session_revocation_status?`, `idempotency_replayed`.
- `AdminRevenueQuery`: `from`, `to`, `granularity in ('day','week','month')`, `comparison?`.
- `AdminRevenueSummaryResponse`: `currency`, `gross_gmv_minor`, `refunds_minor`, `gmv_minor`, `platform_revenue_minor`, `gst_output_tax_minor`, `order_count`, `aov_minor`, `comparison`, `source_provenance`.
- `AdminRevenueTenantRow`: `tenant_id`, `tenant_display_masked`, `gross_gmv_minor`, `refunds_minor`, `gmv_minor`, `platform_revenue_minor`, `order_count`, `aov_minor`, `source_provenance`.
- `AdminRevenueStreamResponse`: `currency`, `series: {bucket_start,bucket_end,stream,gross_gmv_minor,refunds_minor,platform_revenue_minor,gst_output_tax_minor,order_count}[]`, `source_provenance`.
- `AdminTenantRevenueResponse`: `tenant_id`, `tenant_display_masked`, `summary`, `rows: AdminRevenueStreamResponse.series`, `source_provenance`.
- `AdminCreateRevenueExportRequest`: `scope`, `filters`, `format='csv'`, `reason`.
- `AdminRevenueExportResponse`: `mode in ('sync_metadata','async_job')`, `job_id?`, `row_count_estimate`, `expires_at?`, `source_provenance`, `audit_event_id`, `idempotency_replayed`.
- `AdminExportJobDetail`: `job_id`, `export_type`, `status`, `row_count?`, `download_url?`, `expires_at?`, `error_code?`, `source_provenance`, `audit_event_ids`.
- `AdminTenantSummary`: `tenant_id`, `tenant_display_name_masked`, `status`, `launch_status`, `owner_count`, `billing_summary_safe`, `updated_at`.
- `AdminTenantOwnersResponse`: `tenant_id`, `case_required`, `owners: {owner_id,display_name,role_label,activation_status,email_masked,phone_masked,last_login_bucket,pii_reveal_allowed}[]`.
- `AdminRevealTenantOwnerPiiRequest`: `owner_id`, `case_id`, `reason`, `step_up_proof_ref`.
- `AdminRevealTenantOwnerPiiResponse`: `reveal_id`, `owner_id`, `case_id`, `expires_at`, `email?`, `phone_e164?`, `copy_allowed`, `cache_control='no-store'`, `audit_event_id`. It must not include a reusable bearer token.
- `AdminTenantOwnerPiiCopyEventRequest`: `reveal_id`, `owner_id`, `case_id`, `field in ('email','phone_e164')`, `copy_phase`, `copy_action_id`, `failure_code?`. It must not contain the copied value.
- `AdminTenantOwnerPiiCopyEventResponse`: `copy_event_id`, `audit_event_id`, `copy_allowed`, `expires_at`, `idempotency_replayed`.
- `AdminCreateAccessCaseRequest`: `tenant_id`, `case_type`, `external_ticket_ref?`, `reason`.
- `AdminAccessCaseResponse`: `case_id`, `tenant_id`, `case_type`, `status`, `expires_at`, `audit_event_id`, `idempotency_replayed`.
- `AdminAuditEventSummary`: `audit_event_id`, `event_name`, `actor_member_id`, `resource_type`, `resource_id`, `occurred_at`, `safe_summary`, `correlation_id`.
- `AdminReplayConfigApplyRequest`: `change_request_id`, `dlq_event_id`, `reason`, `requester_step_up_proof_ref`.
- `AdminReplayRevenueExportRequest`: `job_id`, `dlq_event_id`, `reason`, `requester_step_up_proof_ref`.
- `AdminConfigReconciliationRequest`: `key`, `expected_version`, `observed_version`, `subscriber_id?`, `finding`, `reason`, `requester_step_up_proof_ref`.
- `AdminExportReconciliationRequest`: `job_id`, `observed_status`, `finding`, `reason`, `requester_step_up_proof_ref`.
- `AdminRecoveryActionResponse`: `recovery_action_id`, `status in ('approval_required','queued','recorded','rejected')`, `approval_request_id?`, `audit_event_id`, `runbook_url`, `idempotency_replayed`.

Query and path schemas:

- `AdminSessionBootstrapQuery`: no query fields.
- `AdminConfigKeyPath`: `key`.
- `AdminListConfigKeysQuery`: `namespace?`, `cursor?`, `limit?`, `sensitivity?`, `q?`.
- `AdminConfigAuditQuery`: `key`, `cursor?`, `limit?`, `from?`, `to?`.
- `AdminApprovalPath`: `requestId`.
- `AdminListApprovalsQuery`: `status?`, `action_type?`, `mine?`, `cursor?`, `limit?`.
- `AdminTeamMemberPath`: `memberId`.
- `AdminListTeamMembersQuery`: `status?`, `capability?`, `q?`, `cursor?`, `limit?`.
- `AdminTeamAuditQuery`: `memberId`, `cursor?`, `limit?`, `from?`, `to?`.
- `AdminRevenueTenantRowsQuery`: `from`, `to`, `cursor?`, `limit?`, `sort?`.
- `AdminRevenueStreamQuery`: `from`, `to`, `granularity in ('day','week','month')`.
- `AdminTenantRevenueQuery`: `tenantId`, `from`, `to`, `cursor?`, `limit?`.
- `AdminExportJobPath`: `jobId`.
- `AdminListTenantsQuery`: `q?`, `status?`, `cursor?`, `limit?`.
- `AdminTenantOwnersQuery`: `tenantId`, `include_masked=true`, `case_id?`.
- `AdminAuditEventsQuery`: `resource_type?`, `resource_id?`, `actor_id?`, `from?`, `to?`, `cursor?`, `limit?`.

### Session and Capability Bootstrap

| Method | Path | Capability | Request | Response | Errors |
|---|---|---|---|---|---|
| GET | `/v1/admin/session/bootstrap` | Active platform member plus network posture | None | `member`, `effective_capabilities`, `routes`, `network_access`, `device_posture`, `step_up_methods`, `feature_flags`, `server_time` | `admin.network_denied`, `admin.member_inactive`, `admin.no_route_capability`, `auth.session_expired` |

### Platform Config

| Method | Path | Capability | Request | Response | Errors |
|---|---|---|---|---|---|
| GET | `/v1/admin/config` | `admin.config.read` | `namespace`, `cursor`, `limit<=100`, `sensitivity`, `q` | Cursor page of keys, masked values, versions, write policy, last-change metadata | `admin.config.read_denied` |
| GET | `/v1/admin/config/{key}` | `admin.config.read` | Path key | Key detail, masked value, schema, version, allowed actions | `admin.config.not_found`, `admin.config.read_denied` |
| POST | `/v1/admin/config/{key}/change-requests` | Key-specific write capability | `expected_version`, `new_value`, `reason`, `effective_at?`, `requester_step_up_proof_ref?` | `change_request`, `status`, optional V2-026 `approval_request_id` | `admin.config.validation_failed`, `admin.config.version_conflict`, `admin.config.read_only`, `admin.step_up_required`, `admin.approval_required` |
| GET | `/v1/admin/config/{key}/audit` | `admin.config.audit.read` | `cursor`, `limit<=100`, `from`, `to` | Cursor page of audit summaries | `admin.audit.read_denied` |
| POST | `/v1/admin/config/{key}/revert-requests` | Key-specific write capability | `target_version`, `reason`, `requester_step_up_proof_ref?` | Revert request or V2-026 approval request | `admin.config.revert_not_allowed`, `admin.step_up_required`, `admin.approval_required` |

### Approvals

| Method | Path | Capability | Request | Response | Errors |
|---|---|---|---|---|---|
| GET | `/v1/admin/approvals` | `admin.approvals.read` | `status`, `action_type`, `mine`, `cursor`, `limit<=100` | Cursor page of masked approval requests | `admin.approvals.read_denied` |
| GET | `/v1/admin/approvals/{requestId}` | `admin.approvals.read` | Path id | Approval detail, masked payload, diff summary, eligibility, audit summary | `admin.approval.not_found`, `admin.approval.not_visible` |
| POST | `/v1/admin/approvals/{requestId}/approve` | `admin.approvals.approve.<action>` | `approver_step_up_proof_ref`, `comment?` | V2-026 approval result plus applied or queued execution result | `admin.approval.self_approval_denied`, `admin.approval.expired`, `admin.step_up_required`, `admin.approval.not_eligible` |
| POST | `/v1/admin/approvals/{requestId}/reject` | `admin.approvals.approve.<action>` | `approver_step_up_proof_ref`, `reason` | V2-026 rejected result mirrored to request envelope | Same as approve plus `admin.approval.reason_required` |
| POST | `/v1/admin/approvals/{requestId}/cancel` | Request owner | `reason` | Cancelled request | `admin.approval.cancel_denied`, `admin.approval.not_pending` |

### Platform Team

| Method | Path | Capability | Request | Response | Errors |
|---|---|---|---|---|---|
| GET | `/v1/admin/team` | `admin.team.read` | `status`, `capability`, `q`, `cursor`, `limit<=100` | Cursor page of platform members | `admin.team.read_denied` |
| POST | `/v1/admin/team/invitations` | `admin.team.invite` | `email`, `name`, `phone_e164?`, `bundle_ids`, `capability_ids`, `reason`, `requester_step_up_proof_ref?` | Invitation status and expiry, or `status=awaiting_approval` with V2-026 `approval_request_id` for high-risk grants | `admin.team.duplicate_invitation`, `admin.team.capability_not_assignable`, `admin.step_up_required`, `admin.approval_required`, `admin.validation_failed` |
| POST | `/v1/admin/team/invitations/{id}/resend` | `admin.team.invite` | `reason` | Resent notification timestamp | `admin.team.invitation_expired`, `admin.rate_limited` |
| POST | `/v1/admin/team/invitations/{id}/revoke` | `admin.team.invite` | `reason` | Revoked invitation | `admin.team.invitation_not_pending` |
| GET | `/v1/admin/team/{memberId}` | `admin.team.read` | Path id | Member detail, active grants, assignable actions | `admin.team.member_not_found` |
| POST | `/v1/admin/team/{memberId}/capability-grants` | `admin.team.capability.write` | `capability`, `scope`, `reason`, `requester_step_up_proof_ref?` | Grant applied or V2-026 approval request | `admin.team.self_mutation_denied`, `admin.step_up_required`, `admin.approval_required`, `admin.team.last_approver_guard` |
| DELETE | `/v1/admin/team/{memberId}/capability-grants/{grantId}` | `admin.team.capability.write` | `reason`, `requester_step_up_proof_ref?` | Grant revoked or V2-026 approval request | Same as grant |
| POST | `/v1/admin/team/{memberId}/suspend-requests` | `admin.team.suspend.request` | `reason`, `requester_step_up_proof_ref` | V2-026 approval request | `admin.team.self_suspend_denied`, `admin.team.last_admin_guard`, `admin.step_up_required` |
| POST | `/v1/admin/team/{memberId}/reactivate` | `admin.team.reactivate.request` | `reason`, `requester_step_up_proof_ref?`, `restore_capability_grant_ids?` | Reactivated, or `status=awaiting_approval` with V2-026 `approval_request_id` when high-risk grants would reactivate | `admin.team.reactivate_denied`, `admin.step_up_required`, `admin.approval_required`, `admin.team.last_approver_guard` |
| GET | `/v1/admin/team/{memberId}/audit` | `admin.team.audit.read` | `cursor`, `limit<=100`, `from`, `to` | Cursor page of audit summaries | `admin.audit.read_denied` |

### Revenue

| Method | Path | Capability | Request | Response | Errors |
|---|---|---|---|---|---|
| GET | `/v1/admin/revenue/summary` | `admin.revenue.read` | `from`, `to`, `granularity in day/week/month` | GMV, platform revenue, order count, AOV, comparison, freshness, source provenance | `admin.revenue.invalid_range`, `admin.revenue.read_denied`, `admin.revenue.source_unavailable`, `admin.revenue.reconciliation_missing`, `admin.revenue.currency_not_supported` |
| GET | `/v1/admin/revenue/by-tenant` | `admin.revenue.read` | `from`, `to`, `cursor`, `limit<=100`, `sort` allowlist | Tenant rows with masked tenant identifiers if needed | Same as summary |
| GET | `/v1/admin/revenue/by-stream` | `admin.revenue.read` | `from`, `to`, `granularity` | Revenue stream rows and chart series | Same as summary |
| GET | `/v1/admin/revenue/tenants/{tenantId}` | `admin.revenue.tenant.read` | `from`, `to`, `cursor`, `limit<=100` | Tenant revenue drilldown without customer/order PII | `admin.revenue.tenant_denied` |
| POST | `/v1/admin/revenue/exports` | `admin.revenue.export` | `scope`, filters, `format='csv'`, `reason` | Sync CSV metadata or async `admin_export_job` | `admin.export.too_large_sync`, `admin.export.denied`, `admin.validation_failed` |
| GET | `/v1/admin/exports/{jobId}` | Export owner or `admin.revenue.export` | Path id | Job state and download link if ready | `admin.export.expired`, `admin.export.not_ready` |

### Tenant and Store-Owner Visibility

| Method | Path | Capability | Request | Response | Errors |
|---|---|---|---|---|---|
| GET | `/v1/admin/tenants` | `admin.tenants.read` | `q`, `status`, `cursor`, `limit<=100` | Tenant summaries, launch status, owner count, billing summary | `admin.tenants.read_denied` |
| GET | `/v1/admin/tenants/{tenantId}/owners` | `admin.tenant_owner.read` | `include_masked=true`, `case_id?` | Masked owner list, roles, activation status, last login bucket | `admin.tenant_owner.denied`, `admin.case_required` |
| POST | `/v1/admin/tenants/{tenantId}/owners/pii-reveal` | `admin.tenant_owner.pii.read` | `owner_id`, `case_id`, `reason`, `step_up_proof_ref` | Server-bound `reveal_id`, unmasked fields, copy policy, and expiry; no reusable bearer token | `admin.step_up_required`, `admin.case_required`, `admin.tenant_owner.pii_denied` |
| POST | `/v1/admin/tenants/{tenantId}/owners/pii-copy-events` | `admin.tenant_owner.pii.read` | `reveal_id`, `owner_id`, `case_id`, `field`, `copy_phase`, `copy_action_id`, `failure_code?` | Copy event id and audit id; raw copied value is forbidden | `admin.tenant_owner.reveal_expired`, `admin.tenant_owner.copy_denied`, `admin.validation_failed` |
| POST | `/v1/admin/access-cases` | `admin.tenant_owner.read` | `tenant_id`, `case_type`, `external_ticket_ref?`, `reason` | Case id and expiry | `admin.case.validation_failed` |

### Scoped Audit

| Method | Path | Capability | Request | Response | Errors |
|---|---|---|---|---|---|
| GET | `/v1/admin/audit/events` | `admin.audit.read` | `resource_type`, `resource_id`, `actor_id`, `from`, `to`, `cursor`, `limit<=100` | Cursor page of V2-030 audit summaries | `admin.audit.read_denied`, `admin.audit.scope_denied` |

### Recovery Operations

These APIs are runbook-only and do not have route entry points in the V2-030 MVP. They exist so DLQ replay and reconciliation are permissioned, approved where required, audited, and testable.

| Method | Path | Capability | Request | Response | Errors |
|---|---|---|---|---|---|
| POST | `/v1/admin/recovery/config-apply-replays` | `admin.recovery.replay` | `change_request_id`, `dlq_event_id`, `reason`, `requester_step_up_proof_ref` | Recovery action queued or V2-026 approval request | `admin.recovery.not_in_dlq`, `admin.step_up_required`, `admin.approval_required`, `admin.recovery.denied` |
| POST | `/v1/admin/recovery/revenue-export-replays` | `admin.recovery.replay` | `job_id`, `dlq_event_id`, `reason`, `requester_step_up_proof_ref` | Recovery action queued or V2-026 approval request | `admin.recovery.not_in_dlq`, `admin.step_up_required`, `admin.approval_required`, `admin.recovery.denied` |
| POST | `/v1/admin/recovery/config-reconciliations` | `admin.recovery.reconcile` | `key`, `expected_version`, `observed_version`, `subscriber_id?`, `finding`, `reason`, `requester_step_up_proof_ref` | Reconciliation finding recorded | `admin.recovery.validation_failed`, `admin.step_up_required`, `admin.recovery.denied` |
| POST | `/v1/admin/recovery/export-reconciliations` | `admin.recovery.reconcile` | `job_id`, `observed_status`, `finding`, `reason`, `requester_step_up_proof_ref` | Reconciliation finding recorded | `admin.recovery.validation_failed`, `admin.step_up_required`, `admin.recovery.denied` |

## State Machines

### Platform Member

| State | Allowed transitions | Guard | Side effects |
|---|---|---|---|
| `invited` | `active`, `invitation_revoked`, `invitation_expired` | Valid token, active invitation, no duplicate active member | Audit, session bootstrap allowed only after active |
| `active` | `suspension_requested`, `suspended`, `deactivated` | No self-suspend; last-admin guard; high-risk approval where required | Session revocation on suspend/deactivate |
| `suspension_requested` | `active`, `suspended`, `request_expired`, `request_rejected` | Approval request state | No access change until approved |
| `suspended` | `reactivation_requested`, `active`, `deactivated` | Reactivation permission; requester V2-026 step-up proof and approval when high-risk capabilities would become active | Force logout remains active until approved reactivation |
| `deactivated` | Terminal | Security owner manual data-retention path | No sign-in |

### Platform Member Invitation

| State | Allowed transitions | Guard | Side effects |
|---|---|---|---|
| `draft_validated` | `awaiting_approval`, `pending_acceptance`, `rejected` | Duplicate, assignability, last-approver, and high-risk checks pass | Audit validation result; no notification yet |
| `awaiting_approval` | `pending_acceptance`, `approval_rejected`, `expired`, `revoked` | High-risk invite has requester target-bound V2-026 step-up proof and linked `auth_two_person_approval` approved by non-requester | On V2-026 approval result, create token hash and send V2-011 notification |
| `pending_acceptance` | `accepted`, `expired`, `revoked` | Valid token, active invitation, no duplicate active member | Audit notification and acceptance; activate member after V2-026 identity link |
| `accepted` | Terminal | Identity subject bound | Member can bootstrap only after active status and route capabilities |
| `approval_rejected`, `expired`, `revoked` | Terminal | None | Token invalidated or never created; no sign-in |

### Platform Config Change Request

| State | Allowed transitions | Guard | Side effects |
|---|---|---|---|
| `submitted` | `validation_failed`, `awaiting_approval`, `applying`, `rejected` | Server validates key schema, write policy, expected version, and capability | Audit submission |
| `awaiting_approval` | `applying`, `rejected`, `expired`, `cancelled` | Linked V2-026 `auth_two_person_approval` is approved, rejected, expired, or cancelled; requester and approver are distinct | Mirror V2-026 approval result and audit |
| `applying` | `applied`, `apply_failed_retriable`, `apply_failed_terminal` | DB transaction locks key and verifies version again | Write config value and audit |
| `applied` | Terminal | Source transaction committed | Publish invalidation and notification after commit |
| `validation_failed`, `rejected`, `expired`, `cancelled`, `apply_failed_terminal` | Terminal | None | Audit final state |
| `apply_failed_retriable` | `applying`, `apply_failed_terminal` | Worker retry with same request id | No duplicate config write |

### Admin Action Request Envelope

`platform_admin_action_request` is a V2-030 UI/domain envelope for masked diffs, origin metadata, and domain payload references. It is not the protected approval source of truth. Any state below that refers to approval mirrors the linked V2-026 `auth_two_person_approval` row and shared guard result.

| State | Allowed transitions | Guard | Side effects |
|---|---|---|---|
| `pending` | `approved`, `rejected`, `expired`, `cancelled` | Linked V2-026 approval row is pending and unexpired; requester cannot approve; approver has matching action capability | Audit mirrored state change |
| `approved` | `executing`, `execution_failed` | V2-026 shared guard has consumed approver proof and returned an approved result for the linked approval id | Domain executor called with request id |
| `executing` | `applied`, `execution_failed_retriable`, `execution_failed_terminal` | Originating spec executor idempotent by request id and consumes the V2-026 approval result; no local approval authority | Domain audit plus V2-030 audit |
| `applied` | Terminal | Domain executor confirmed | Notification and route invalidation |
| `rejected`, `expired`, `cancelled`, `execution_failed_terminal` | Terminal | None | No domain mutation |

### Revenue Export Job

| State | Allowed transitions | Guard | Side effects |
|---|---|---|---|
| `queued` | `running`, `cancelled` | Export permission still valid | Audit job queued |
| `running` | `ready`, `failed_retriable`, `failed_terminal` | Query limit and redaction checks | Object written only after manifest complete |
| `ready` | `downloaded`, `expired` | Download requester authorized | Download audit |
| `downloaded` | `expired` | 24 hour max TTL | Object deleted or retention policy applied |
| `failed_retriable` | `running`, `failed_terminal` | Retry budget | Alert after repeated failure |

Forbidden transitions:

- Any self-approval, self-suspension, or self capability mutation.
- Any protected action execution before V2-026 shared guard approval/proof consumption.
- Any config cache invalidation before commit.
- Any sensitive value cleartext render to the browser.
- Any store-owner PII reveal without active case, capability, fresh step-up, and audit.
- Any role-string authorization branch.

## Background Jobs and Async Work

| Job | Trigger | Payload | Retry policy | Idempotency | DLQ and recovery | Observability |
|---|---|---|---|---|---|---|
| `admin_config_apply_worker` | Approved or single-writer config request | `change_request_id` | 1m, 5m, 15m, max 8 | `change_request_id` | DLQ with `apply_failed_terminal`; replay only through `adminReplayConfigApplyJob` with `admin.recovery.replay`, fresh V2-026 step-up proof, protected-key approval, audit, and SRE/config-owner runbook | apply latency, failures, invalidation lag |
| `admin_approval_projection_reaper` | V2-026 approval events or expiry poll | None | Must be safe to rerun | `approval_request_id` | Mirrors expired/cancelled linked approval results into V2-030 envelopes; no domain mutation | pending age, expired count |
| `admin_invitation_expiry_reaper` | Every 15 minutes | None | Safe to rerun | Invitation id | Marks expired; no email retry | expired invitations |
| `admin_revenue_export_builder` | Export job queued | `job_id` | 1m, 5m, 30m, max 6 | `job_id` | Failed job visible on route; replay only through `adminReplayRevenueExportJob` with `admin.recovery.replay`, fresh V2-026 step-up proof, finance/SRE approval when object storage or source provenance is affected, audit, and runbook evidence | export duration, rows, failures |
| `admin_export_cleanup` | Hourly | Expired objects | 3 retries | `job_id` | Alert if object deletion fails | expired object count |
| `admin_config_cache_reconcile` | Every 5 minutes | Registry/version cursor | 3 retries | `key:version` | Alert on stale subscriber > 5 minutes | cache version skew |
| `admin_recovery_reconciliation_recorder` | Recovery API request | `recovery_action_id` | Safe to rerun | `recovery_action_id` | Records config/export reconciliation finding only; cannot mutate source values or CSV contents | recovery actions, approval-required count, closure SLA |

## Permissions Matrix

| Action | Allowed actor and capability | Explicitly denied | Tenant/object predicate | High-risk control | Audit event | Required tests |
|---|---|---|---|---|---|---|
| Load admin shell | Active platform member with `admin.shell.access`, allowed network, allowed device posture | Store owner, operator, customer, picker, rider, inactive member, public network | Member id from authenticated session | Network allowlist/private access plus app-layer check | `admin.shell.access_granted` or `admin.shell.access_denied` | Allowed member, inactive member, external network, missing capability |
| Read config list | `admin.config.read` | Any non-member or member without capability | Platform-scoped config registry only | Sensitive values masked | `admin.config.list_viewed` | Missing cap denied; sensitive value not present in response |
| Request copy config write | `admin.config.write.copy` | Finance-only, team-only, store owner, operator | Key namespace `copy`; version matches | Reason, idempotency, optimistic concurrency | `admin.config.change_requested` | Invalid schema, stale version, replay, hash mismatch |
| Request pricing config write | `admin.config.write.pricing` | Same as above plus requester without pricing cap | Key namespace `pricing`; version matches | Fresh V2-026 step-up proof and `auth_two_person_approval` | `admin.config.pricing_change_requested` | Step-up missing, self-approval denied, expiry |
| Request network policy change | `admin.config.network_policy.write` | All without network policy cap | Key namespace `network_policy` | Fresh V2-026 step-up proof and `auth_two_person_approval` by the shared guard | `admin.network_policy.change_requested` | CIDR validation, external lockout prevention |
| View approval queue | `admin.approvals.read` | Members with no approval visibility | Approval visible if requester or eligible approver or audit reader | Mask sensitive payload | `admin.approval.list_viewed` | Payload masked; unrelated action hidden |
| Approve protected action | `admin.approvals.approve.<action>` | Requester, expired request, suspended member, wrong capability | Approval request action type matches capability and linked V2-026 approval row | Fresh target-bound V2-026 step-up proof consumed by shared guard | `admin.approval.approved` | Self denied, stale step-up denied, duplicate approve idempotent |
| Invite platform member | `admin.team.invite` | Store owner, operator, customer, member lacking assignable capabilities | Invite email not active member; capabilities assignable | High-risk grants require requester V2-026 step-up proof and create approval before notification token exists | `admin.team.invitation_created`, `admin.team.invitation_approval_requested` | Duplicate invitation, invalid email, overbroad grant, high-risk approval pending, step-up missing |
| Grant/revoke capability | `admin.team.capability.write` | Self mutation, missing assignable cap, last-approver removal | Target member exists and not deactivated | Approval for high-risk grant/revoke | `admin.team.capability_grant_requested` | Self denied, last approver guard, high-risk approval |
| Suspend platform member | `admin.team.suspend.request` | Self, last critical approver, inactive requester | Target active member | Fresh V2-026 step-up proof and approval | `admin.team.suspension_requested` | Last admin guard, self denied, request expiry |
| Reactivate platform member | `admin.team.reactivate.request` | Self, member lacking permission, deactivated target without security owner path | Target suspended member; restored grants still assignable | Fresh V2-026 step-up proof and approval when high-risk grants reactivate | `admin.team.reactivation_requested` | High-risk approval, stale step-up, last approver guard, denied target state |
| Read revenue summary | `admin.revenue.read` | Team-only member, store owner, operator | Platform aggregate only | No raw PII | `admin.revenue.summary_viewed` | Missing cap denied, response PII scan |
| Export revenue | `admin.revenue.export` | Read-only finance viewer without export cap | Filtered export rows only | Reason and audited job | `admin.revenue.export_requested` | Range too large, denied export, expired object |
| View tenant owner list | `admin.tenant_owner.read` | Store owner, operator, customer, unrelated member | Tenant id exists; masked fields default | Case required when configured for support purpose | `admin.tenant_owner.list_viewed` | Cross-tenant spoof, masking, missing case |
| Reveal owner PII | `admin.tenant_owner.pii.read` | Any member without PII cap, no case, no fresh step-up | Owner belongs to tenant; case active | Fresh V2-026 step-up proof, 15 minute TTL | `admin.tenant_owner.pii_revealed` or denied event | Missing case, expired step-up, reveal expiry |
| Copy revealed owner PII | `admin.tenant_owner.pii.read` | Missing active reveal, expired case, unsupported field, telemetry scrub failure | `reveal_id` bound to same member/session/device/case/tenant/owner | Successful copy intent required before clipboard write | `admin.tenant_owner.pii_copy_intent`, `admin.tenant_owner.pii_copy_completed`, `admin.tenant_owner.pii_copy_failed` | Intent failure blocks copy, retry idempotency, telemetry scrub assertion |
| Replay failed config/export job | `admin.recovery.replay` | Missing recovery cap, not in DLQ, stale step-up, unapproved protected data replay | DLQ object belongs to V2-030 worker and source state still matches replay precondition | Fresh V2-026 step-up proof; two-person approval for protected config/export artifact replay | `admin.recovery.replay_requested`, `admin.recovery.replay_queued`, `admin.recovery.replay_denied` | DLQ recovery, approval required, idempotent replay, reconciliation evidence |
| Record config/export reconciliation | `admin.recovery.reconcile` | Missing recovery cap, unsupported object, direct value/content override attempt | Object belongs to V2-030 and finding includes source evidence ids | Fresh V2-026 step-up proof; no source mutation | `admin.recovery.reconciliation_recorded` | Override denied, audit emitted, owner closure required |
| Search V2-030 audit | `admin.audit.read` | General team member, store owner, operator | Resource type in V2-030 allowlist | No raw payload export | `admin.audit.search_performed` | Scope denied, no export button |

## Store Owner Visibility Contract

Store-owner visibility is a read-only admin support tool, not an owner-facing portal.

Fields returned by default on `/admin/tenants/:tenantId/owners`:

- Tenant id, tenant display name, provisioning status, owner count.
- Owner id, owner display name, owner role label, invitation or activation status.
- Masked email (`j***@domain`) and masked phone (`******1234`).
- Last login bucket (`never`, `last_24h`, `last_7d`, `last_30d`, `older`) rather than exact timestamp unless `admin.tenant_owner.pii.read` is active.
- Billing/subscription status summary from owning billing/provisioning specs, without payment instrument or bank details.

V2-030 must not expose:

- Customer personal data, customer order history, payment instruments, full addresses, support conversation contents, or owner portal private documents.
- Store-owner staff-management actions.
- Store-owner impersonation or "login as owner".
- Bulk export of owner PII.

PII reveal behavior:

- Reveal requires an active `admin_access_case`, `admin.tenant_owner.pii.read`, fresh V2-026 step-up proof bound to `tenant_owner_pii_reveal`, and reason.
- Reveal returns a server-bound `reveal_id`, unmasked fields, copy policy, and TTL. `reveal_id` is not a bearer token and cannot authorize a separate read; the server binds it to actor member, session, device posture, tenant, owner, case, step-up proof reference, and expiry.
- Reveal responses must set `Cache-Control: no-store`, must not be written to local storage/session storage/IndexedDB, and must be scrubbed from logs, analytics, traces, crash reports, and replay tooling.
- The UI must remask automatically when the TTL expires, when the route changes, when the session changes, or when `admin.tenant_owner.reveal_expired.v1` arrives.
- Copy controls are disabled unless a reveal is active. Before writing to the clipboard, the UI must call `adminRecordTenantOwnerPiiCopy` with `copy_phase=intent`; if the intent response fails, the clipboard write is blocked.
- After a clipboard attempt, the UI must send `copy_phase=clipboard_success` or `copy_phase=clipboard_failed` with the same `copy_action_id`. Exact retries for the same phase reuse the same `Idempotency-Key`; different phases or payloads require a different key and are checked against the shared V2-004 `idempotency_record`.
- Every reveal, failed reveal, denied copy, copy intent, clipboard success, and clipboard failure must be audited without the raw email or phone value in the event payload.

## Security and Privacy

- Admin-dashboard production must require two restricted-access layers before authentication: private/VPN or identity-aware proxy access, plus an infrastructure allowlist for approved identities, devices, or CIDRs. A public internet path is not allowed for production admin routes.
- Network exceptions are break-glass only: SRE owner and security owner approval, reason, actor, CIDR or identity group, expiry <= 4 hours, immutable audit, and post-expiry review are required.
- The API must repeat network posture checks so a misconfigured web deployment does not become sufficient for access.
- Session cookies must be `HttpOnly`, `Secure`, `SameSite=Lax` or stricter. CSRF protection is required for all mutations.
- Fresh step-up must require a fresh factor from V2-026, expressed to V2-030 only as an opaque step-up proof reference and consumed through the shared guard. A normal access token alone is not sufficient for protected actions.
- Any route that requires two-person approval must fail closed or remain disabled when V2-026 runtime execution for `auth_two_person_approval` or the shared guard is deferred, unavailable, disabled, or not in enforce mode. V2-030 must not fall back to `platform_admin_action_request`, feature flags, role labels, or client state as an alternate approval authority.
- Sensitive config values are write-only/masked. The UI can show hashes, last changed actor, and schema hints.
- `payload_encrypted` and `new_value_json_encrypted` fields are decrypted only in trusted backend paths. Browser responses contain masked values and safe diffs.
- General audit logs store safe summaries, hashes, opaque IDs, reasons, and case ids. Full sensitive payloads belong only in sealed evidence stores owned by compliance specs.
- Sentry/browser telemetry scrubbers must remove member emails/phones, owner emails/phones, tenant contact details, tokens, cookies, config values, approval payloads, CSV contents, and export URLs.
- Rate limits: config writes 20/hour/member, approval attempts 60/hour/member, invitation sends 30/day/member, PII reveals 30/day/member with security alert over 10/hour, owner PII copy intents 60/day/member, revenue exports 10/day/member, recovery actions 20/day/member.
- Rate-limit responses use HTTP 429 with `AdminProblem.code='admin.rate_limited'`, `Retry-After`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`, and `X-RateLimit-Reset`. Mutations denied by rate limit must not partially apply and must emit a denied audit event for protected actions.
- Security escalation: more than 10 PII reveals/hour/member, more than 20 denied PII copy attempts/hour/member, more than 10 self-approval attempts/day/member, or more than 5 network-denied bootstrap attempts/hour/member triggers security alert, forced fresh step-up for subsequent protected actions, and optional member suspension review by security owner.
- No admin route may query tenant-scoped detail by trusting a client-supplied tenant id alone; the backend resolves object scope and authorizes the route.

## Failure Modes

| Failure | Expected behavior | User-visible state | Recovery | Required test |
|---|---|---|---|---|
| Admin opened from denied network | Bootstrap returns `admin.network_denied`; no route data loads. | Network denied page. | Connect through approved network; SRE validates allowlist. | E2E with simulated header/IP denial. |
| Session expires during form edit | Mutation returns `auth.session_expired`; unsaved form kept locally without secrets. | Session expired banner and sign-in action. | Re-authenticate; form revalidates version. | Playwright expiry during submit. |
| Missing read capability | Route renders `/admin/access-denied`; no data request after bootstrap route check. | Permission denied state. | Admin asks team manager outside app. | Negative route test. |
| Missing write capability | Page renders read-only data; write buttons disabled or hidden by action policy. | Disabled action state. | No local override. | Partial permission visual test. |
| Stale config version | API returns `admin.config.version_conflict`; server returns latest version metadata. | Conflict panel with reload diff. | Reload latest and resubmit new request. | Two-editor concurrency test. |
| Approval expires | Reaper marks expired; approve returns `admin.approval.expired`. | Expired request state. | Submit a new request. | Time-travel approval test. |
| Approver is requester | API returns `admin.approval.self_approval_denied`. | Action disabled with denial reason. | Another approver must act. | Permission test. |
| Notification delivery fails | Domain action remains applied if source transaction committed; notification job retries and alerts. | Non-blocking notification warning in audit only. | Retry notification job. | Worker retry test. |
| Config invalidation delayed | UI shows stale indicator from version mismatch; backend reconciler alerts. | Stale config banner. | Reconcile subscriber cache. | Redis/pubsub outage test. |
| Revenue query too slow | API returns async export/job recommendation or partial freshness metadata, not timeout page. | Data delayed state. | Narrow filters or wait for export job. | Large date range test. |
| Revenue source or reconciliation missing | API returns `admin.revenue.source_unavailable` or `admin.revenue.reconciliation_missing`; no stale finance totals are shown as normal. | Degraded freshness or blocked finance state with source provenance. | Finance owner restores `admin_revenue_fact_v1` or marks reconciliation complete. | Source-unavailable and reconciliation-missing contract tests. |
| Export object expired | Download returns `admin.export.expired`. | Expired export state. | Start a new export. | Expiry test. |
| PII reveal TTL expires | UI remasks values and disables copy. | Revealed fields remasked. | Repeat step-up if still justified. | Timer test. |
| PII copy intent audit fails | Copy endpoint fails or times out before clipboard write. | Copy blocked with retry action; field remains visible only until reveal TTL. | Retry copy intent with same payload or remask. | Clipboard-not-called-before-intent test. |
| High-risk team invite lacks step-up | Invitation API returns `admin.step_up_required`; no invitation token or notification is created. | Step-up-required state on invite form. | Complete target-bound step-up and resubmit. | High-risk invite missing-step-up contract test. |
| High-risk reactivation requires approval | Reactivation API returns `status=awaiting_approval`; member remains suspended. | Reactivation pending state. | Eligible different approver approves before expiry. | Reactivation approval E2E and self-approval denial. |
| Recovery replay requested for non-DLQ job | Recovery API returns `admin.recovery.not_in_dlq`; no worker replay is queued. | Recovery denied runbook state. | Use normal retry path or record reconciliation finding. | Manual replay denial test. |
| Audit write fails | Mutation fails closed for config/team/protected actions. | Service unavailable for action. | Retry after audit service recovers. | Audit-failure integration test. |

## Edge Cases

- Platform member has read capability but no route remains enabled because flags disable all readable routes.
- Capability grant is revoked while the member has an open form.
- Two eligible approvers exist, but one is suspended during pending approval.
- Config key is retired while a change request is pending.
- Sensitive config diff is requested by a member allowed to approve but not allowed to view unmasked payload.
- Tenant owner changes email between masked list load and PII reveal request.
- Revenue export filter references a tenant that becomes suspended.
- Browser back button reopens an expired approval request.
- Admin-dashboard deployment and API version are incompatible.
- High-risk invitation is approved after the invite email becomes associated with a newly active member.
- Reactivation approval is pending while one restored high-risk capability is retired.
- Owner PII reveal is active but copy intent audit fails or the reveal expires between intent and clipboard success.
- Revenue source provenance hash changes while a CSV export job is queued.
- Recovery replay is requested after the worker has already succeeded through automated retry.

## UI/UX Requirements

- Use `packages/zapna-ui-web` and generated design tokens. Hard-coded visual constants require a token-gap note in the implementation plan.
- Use TanStack Query for server state and TanStack Table for all pageable tables.
- Use React Hook Form plus Zod for all forms listed in this spec. Server validation remains authoritative.
- Use route-level suspense/skeletons, not blank pages.
- Icon-only controls require accessible names and tooltips.
- Dense tables must support keyboard row navigation, sticky headers/actions on desktop, horizontal scroll on tablet, and priority-column stacking on mobile width.
- Approval diffs must distinguish old value, new value, masked sensitive value, field validation errors, and execution status without relying on color alone.
- All modals/drawers must trap focus, restore focus to trigger, and submit on explicit button only.
- Form errors must focus an error summary first, then allow jumping to the field.
- Destructive actions require reason capture and a confirmation step; protected destructive actions require fresh step-up and approval request creation.

## Per-Route UI State Matrix

State IDs:

- `S0`: Shell loading/bootstrap pending.
- `S1`: Ready with data.
- `S2`: Empty data set.
- `S3`: Filtered empty.
- `S4`: Route read denied.
- `S5`: Partial permission/read-only.
- `S6`: Network or server error with retry.
- `S7`: Stale data or realtime disconnect.
- `S8`: Client/server validation error.
- `S9`: Optimistic version or conflict error.
- `S10`: Fresh step-up required.
- `S11`: Approval pending.
- `S12`: Async job queued/running.
- `S13`: Async job failed.
- `S14`: Network posture denied before route data.
- `S15`: Expired object/request.

| Route | Data dependencies | Required states and exact behavior | Visual/a11y fixtures |
|---|---|---|---|
| `/admin` | Session bootstrap | `S0` full-shell skeleton; `S1` redirect to first readable route; `S4` if no readable route; `S14` network denied; `S6` retry bootstrap. | Desktop/tablet/mobile shell, denied page, 200 percent zoom. |
| `/admin/platform-config` | Config list, registry, current values | `S0`; `S1` grouped rows; `S2` "registry seed missing" blocking state; `S3` no keys after filter; `S4`; `S5` read-only rows; `S6`; `S7` stale version banner; `S8` field errors; `S9` version conflict diff; `S10` step-up prompt; `S11` pending approval panel. | Normal, masked sensitive values, read-only provider locks, validation errors, conflict panel, approval pending, high contrast. |
| `/admin/platform-config/:key/audit` | Audit cursor page | `S0`; `S1` timeline; `S2` no audit rows; `S3` filter empty; `S4`; `S6`; `S7` delayed audit write banner. No export control. | Timeline keyboard navigation, long reason text, masked payload. |
| `/admin/approvals` | Approval list | `S0`; `S1` pending/completed tabs; `S2` no visible approvals; `S3`; `S4`; `S5` visible but no approve controls; `S6`; `S7` websocket stale indicator; `S15` expired badges. | Queue empty, pending >25m warning, masked payload, mobile stacked cards. |
| `/admin/approvals/:requestId` | Approval detail, eligibility | `S0`; `S1` detail and diff; `S4` hidden request; `S5` not eligible; `S6`; `S10` step-up before approve/reject; `S11` execution queued; `S13` execution failed; `S15` expired/cancelled/rejected terminal state. | Diff view, self-approval denied, expired state, focus trap in approve modal. |
| `/admin/team` | Member list, capability filters | `S0`; `S1` table; `S2` impossible seed-missing state with support code; `S3`; `S4`; `S5` no invite/action buttons; `S6`; `S7` capability cache stale. | Table columns, suspended rows, long names/emails, read-only state. |
| `/admin/team/invite` | Bundle/capability registry | `S0`; `S1` form; `S4`; `S8` invalid email/phone/capability; `S10` if high-risk capability selected; `S11` approval pending for high-risk grant; `S6` invite send failure. | Form error summary, duplicate email, approval-required branch. |
| `/admin/team/:memberId` | Member detail, grants, active sessions summary | `S0`; `S1`; `S4`; `S5` read-only detail; `S6`; `S8` reason missing; `S9` grant already changed; `S10` step-up for suspend; `S11` suspension pending; `S15` deactivated terminal. | Grant editor, suspend confirmation, self-mutation denied, last-admin guard. |
| `/admin/team/:memberId/audit` | Member audit page | `S0`; `S1`; `S2`; `S3`; `S4`; `S6`; no export. | Audit timeline, masked contact changes, long capability names. |
| `/admin/revenue` | Summary/by-tenant/by-stream APIs | `S0`; `S1` charts/tables; `S2` no revenue in period; `S3`; `S4`; `S5` export disabled; `S6`; `S7` freshness delayed; `S8` invalid date range; `S12` export running; `S13` export failed. | Chart keyboard summary table, CSV export states, date validation. |
| `/admin/revenue/tenants/:tenantId` | Tenant drilldown | `S0`; `S1`; `S2` no tenant revenue; `S4` tenant detail denied; `S5` no export; `S6`; `S7` partial freshness; `S8` invalid range; `S12` export running. | Masked tenant context, no customer PII fixture, filter drawer. |
| `/admin/tenants` | Tenant summaries | `S0`; `S1`; `S2` no tenants provisioned; `S3`; `S4`; `S6`; `S7` provisioning freshness warning. | Tenant table, status chips with text labels, long tenant names. |
| `/admin/tenants/:tenantId/owners` | Owner list, access case, PII reveal | `S0`; `S1` masked owner list; `S2` no owners; `S4`; `S5` masked-only; `S6`; `S8` case/reason invalid; `S10` step-up for PII; `S15` reveal TTL expired and remasked. | Masked/unmasked toggle, remask timer, denied reveal, copy audit indicator. |
| `/admin/audit` | Scoped audit search | `S0`; `S1`; `S2`; `S3`; `S4`; `S6`; `S8` invalid filter; no export; `S5` route hidden if only team/config audit caps exist. | Search form, result list, no-export assertion. |
| `/admin/access-denied` | Bootstrap denial | `S1` denial reason from safe code only; no sensitive route data. | Keyboard reachable sign-out/help actions, no route breadcrumbs with hidden names. |

## Form Validation

| Form | Client schema | Server validation and mapping | Idempotency and conflict |
|---|---|---|---|
| Config value edit | Key-specific Zod schema generated from registry; reason 10-500 chars; `expected_version` required | Server registry schema, capability, write policy, version, sensitivity, rollback fields, step-up, approval policy | `Idempotency-Key` header with shared V2-004 replay; stale version maps to conflict panel |
| Config revert | `target_version`, reason 10-500 chars | Server checks retained prior version and write policy | Same as edit |
| Approval approve/reject | Comment <= 1000 chars; reject reason 10-500 chars; V2-026 step-up proof required | Server checks eligibility, requester mismatch, pending state, expiry, target binding through the shared guard | Duplicate request returns stored result |
| Team invite | Email RFC-valid; name 2-120 chars; E.164 optional; capabilities from assignable list; reason 10-500 chars; requester step-up required when any selected capability is high-risk | Server checks duplicate active member/invite, assignable capabilities, high-risk approval policy, and last-approver guard | Duplicate idempotency returns same invite or same pending approval |
| Capability grant/revoke | Capability from registry; scope matches capability schema; reason required | Server checks self-mutation, last-admin guard, high-risk approval | Version/conflict maps to grant changed state |
| Suspend/reactivate | Reason 20-1000 chars; fresh step-up for suspend and for reactivation that restores high-risk grants | Server checks self-suspend, last-admin guard, target state, restored grant assignability, approval policy | Pending approval returned when required |
| Revenue filters/export | ISO dates; `from <= to`; max 366 days; granularity allowlist; reason for export | Server validates range, export cap, row limit, PII suppression | Export replay is controlled by `Idempotency-Key` and server `request_hash`; filters are hash input, not authority |
| Access case | Tenant id, case type allowlist, reason 20-1000 chars, optional external ticket ref pattern | Server validates tenant visibility and case TTL | Duplicate `Idempotency-Key` with matching `request_hash` returns the stored case response |
| Owner PII reveal | Owner id, case id, reason, fresh step-up | Server validates owner belongs to tenant, case active, reveal cap, rate limit | `reveal_id` is server-bound, non-bearer, and invalid after TTL |
| Owner PII copy audit | `reveal_id`, owner id, case id, field allowlist, copy phase, UUID `copy_action_id`; no copied value field exists | Server validates reveal binding, case active, TTL, copy phase transition, telemetry scrub state | Intent must succeed before clipboard write; duplicate phase returns stored audit event |
| Recovery replay/reconciliation | Target id, DLQ or observed state evidence id, reason 20-1000 chars, fresh step-up | Server validates recovery capability, object ownership, replay preconditions, approval requirement, and no direct value/content override | Duplicate idempotency returns same recovery action or approval request |

## Realtime, Cache, Events, and Data Freshness

Realtime events are cache invalidation hints only. TanStack Query refetches authoritative state from `/v1/admin/*`; browser code must not mutate cached objects directly from event payloads.

| Event | Producer | Consumer | Payload schema | Query keys invalidated | Error behavior | Owner and privacy |
|---|---|---|---|---|---|---|
| `admin.config_change.applied.v1` | Config apply worker | Admin dashboard query client, config cache reconciler | `event_id`, `change_request_id`, `key`, `version`, `invalidation_channel`, `occurred_at` | `admin.config`, `admin.config.key.{key}`, `admin.config.audit.{key}` | Missing/late event leaves stale banner until polling confirms version; duplicate event dedupes by `change_request_id:version` | V2-030 config owner; no config value in payload. |
| `admin.approval.state_changed.v1` | V2-030 envelope API, V2-026 approval result sync, executor | Approval routes, notification adapters | `event_id`, `approval_request_id`, `action_type`, `status`, `origin_spec_id`, `occurred_at` | `admin.approvals`, `admin.approvals.{requestId}` | Unknown request id triggers refetch; duplicate dedupes by `approval_request_id:status` | V2-030 approval UI owner; payload summary only, no encrypted payload. |
| `admin.team.member_changed.v1` | Team API | Team routes, session revocation watcher | `event_id`, `member_id`, `status`, `version`, `changed_capability_count?`, `occurred_at` | `admin.team`, `admin.team.{memberId}`, `admin.team.audit.{memberId}` | Open forms compare version and show conflict | V2-030 team owner; member contact fields excluded. |
| `admin.revenue_export.state_changed.v1` | Export builder | Revenue export job UI, cleanup worker | `event_id`, `job_id`, `status`, `row_count?`, `error_code?`, `occurred_at` | `admin.exports.{jobId}` | Unknown job id triggers safe no-op; duplicate dedupes by `job_id:status` | V2-030 export owner; no download URL or CSV content. |
| `admin.tenant_owner.reveal_expired.v1` | Server timer and client TTL guard | Tenant-owner route | `event_id`, `reveal_id`, `tenant_id`, `owner_id`, `expired_at` | `admin.tenant_owner.{tenantId}` | UI remasks immediately; event miss still handled by local TTL | V2-030 owner visibility owner; no email or phone. |
| `admin.recovery.action_state_changed.v1` | Recovery API and worker | Runbook dashboard, alerts | `event_id`, `recovery_action_id`, `recovery_action`, `status`, `target_resource_id`, `occurred_at` | `admin.recovery.{recovery_action_id}` | Unknown action id safe no-op; alerts rely on metrics if event delivery fails | SRE owner; target ids are opaque/safe. |

Event publication failure for state-changing operations is treated as an outbox failure. The source transaction may commit only if the durable outbox row is written; dispatch can retry after commit. If the outbox write fails, the mutation fails closed and returns `admin.event_outbox_unavailable`.

### Audit Event Contract

All state-changing APIs and denied protected actions emit immutable V2-052 audit events with `audit_event_id`, `event_name`, `actor_member_id`, `target_resource_type`, `target_resource_id`, `capability_checked`, `object_predicate_result`, `result`, `reason_code`, `request_id` from the optional/generated `X-Request-ID`, `idempotency_key_hash`, `correlation_id`, and `safe_summary`.

Additional required audit event names:

- Config: `admin.config.change_requested`, `admin.config.revert_requested`, `admin.config.change_applied`, `admin.config.change_failed`, `admin.config.registry_incomplete_denied`.
- Approvals: `admin.approval.created`, `admin.approval.approved`, `admin.approval.rejected`, `admin.approval.cancelled`, `admin.approval.expired`, `admin.approval.self_approval_denied`.
- Team: `admin.team.invitation_created`, `admin.team.invitation_approval_requested`, `admin.team.invitation_sent`, `admin.team.capability_grant_requested`, `admin.team.suspension_requested`, `admin.team.reactivation_requested`, `admin.team.last_approver_guard_denied`.
- Revenue/export: `admin.revenue.summary_viewed`, `admin.revenue.export_requested`, `admin.revenue.export_completed`, `admin.revenue.export_downloaded`, `admin.revenue.reconciliation_missing`.
- Owner visibility: `admin.tenant_owner.list_viewed`, `admin.tenant_owner.pii_revealed`, `admin.tenant_owner.pii_reveal_denied`, `admin.tenant_owner.pii_copy_intent`, `admin.tenant_owner.pii_copy_completed`, `admin.tenant_owner.pii_copy_failed`.
- Recovery: `admin.recovery.replay_requested`, `admin.recovery.replay_queued`, `admin.recovery.replay_denied`, `admin.recovery.reconciliation_recorded`.

Audit payloads must use safe ids, hashes, masks, and reason codes. Raw PII, copied PII values, config values, encrypted payloads, CSV content, export URLs, tokens, and cookies are forbidden outside sealed evidence paths owned by V2-052.

## Product Analytics

Product analytics are for internal workflow adoption and dropoff only. They are not authorization, audit, finance, or compliance evidence. Producer is `apps/admin-dashboard`; consumer is the product analytics pipeline; owner is the frontend platform owner with privacy/compliance review. If the analytics pipeline is unavailable, product actions continue but analytics failures are counted by operational metrics and never block protected audits.

Common analytics fields for every event: `event_name`, `event_version`, `occurred_at`, `route_id`, `actor_member_hash`, `capability_bucket`, `session_age_bucket`, `network_access`, `device_posture`, `result`, `correlation_id_hash`, and `feature_flag_snapshot_hash`.

Forbidden analytics fields: raw member email/phone/name, owner email/phone/name, tenant display name, config key value, config payload, approval payload, free-text reason/comment, case reason, external ticket ref, export URL, CSV content, token, cookie, exact IP, or exact geolocation.

| Event | Trigger | Additional payload | Privacy label | Failure behavior |
|---|---|---|---|---|
| `admin.dashboard.route_viewed.v1` | Route reaches `S1`, `S2`, `S4`, or `S5` | `route_id`, `state_id`, `visible_action_count_bucket` | Internal behavioral metadata | Drop event and increment analytics failure metric. |
| `admin.workflow.started.v1` | User opens a config, team, revenue export, approval, owner reveal, or recovery workflow | `workflow_type`, `entry_route_id`, `requires_step_up`, `requires_approval` | Internal behavioral metadata | Does not block workflow. |
| `admin.workflow.step_completed.v1` | User completes a non-terminal step such as validation, step-up prompt shown, or diff reviewed | `workflow_type`, `step_id`, `elapsed_bucket`, `validation_error_count_bucket` | Internal behavioral metadata | Does not block workflow. |
| `admin.workflow.completed.v1` | Workflow reaches applied, queued, exported, revealed, copied, rejected, or cancelled terminal state | `workflow_type`, `terminal_state`, `approval_required`, `async_job_used`, `elapsed_bucket` | Internal behavioral metadata | Does not replace audit; audit remains mandatory. |
| `admin.workflow.failed.v1` | Workflow ends in validation, permission, conflict, stale, rate-limited, or server error state | `workflow_type`, `state_id`, `problem_code`, `retry_present` | Internal behavioral metadata | Problem code only; no field values. |
| `admin.permission_denied.viewed.v1` | `/admin/access-denied` or route `S4` renders | `denial_code`, `attempted_route_id` | Internal security metadata | Does not expose hidden route data beyond route id. |
| `admin.revenue.report_viewed.v1` | Revenue summary, tenant, or stream report renders | `report_type`, `granularity`, `date_range_bucket`, `reconciliation_status`, `source_model` | Aggregate finance metadata | No metric amounts in analytics; amounts stay in API/audit if allowed. |
| `admin.owner_visibility.reveal_flow.v1` | Owner reveal flow starts or ends | `phase in ('case_opened','step_up_required','revealed','remasked','copy_intent','copy_failed')`, `case_type`, `ttl_bucket` | Internal privacy-sensitive metadata | No owner id, email, phone, or copied value. |

Analytics acceptance requires schema registration, browser scrubber tests, network payload snapshots proving forbidden fields are absent, and event-count dashboards for funnel/dropoff by `workflow_type` and `route_id`.

## Observability

### Metrics

| Metric | Type | Labels | Alert |
|---|---|---|---|
| `admin_dashboard_bootstrap_total` | Counter | `result`, `denial_code` | Denial spike by `admin.network_denied` over baseline for 10m. |
| `admin_dashboard_route_load_seconds` | Histogram | `route_id`, `result` | p95 > target for 15m. |
| `admin_config_change_requests_total` | Counter | `namespace`, `write_policy`, `status` | Terminal failure > 0 for protected namespaces. |
| `admin_config_apply_seconds` | Histogram | `namespace`, `result` | p95 > 800 ms for 15m. |
| `admin_approval_pending_total` | Gauge | `action_type` | Any pending request older than 25 minutes. |
| `admin_approval_expired_total` | Counter | `action_type` | Expiry count > 0 for protected money/security actions in 1h. |
| `admin_team_mutations_total` | Counter | `action`, `status` | Suspension/capability failure spike. |
| `admin_revenue_queries_total` | Counter | `report_type`, `reconciliation_status`, `source_model`, `result` | `source_unavailable` or `reconciliation_missing` > 0 for 15m. |
| `admin_revenue_export_jobs_total` | Counter | `status`, `source_model`, `reconciliation_status` | Failed terminal > 0 in 1h. |
| `admin_tenant_owner_pii_reveals_total` | Counter | `result`, `case_type` | Reveals > 10/member/hour or denied spike. |
| `admin_tenant_owner_pii_copy_events_total` | Counter | `phase`, `result`, `case_type` | Denied or failed copy intent spike. |
| `admin_recovery_actions_total` | Counter | `action`, `status`, `approval_required` | Any protected replay without approval is page-critical. |
| `admin_product_analytics_emit_total` | Counter | `event_name`, `result` | Failure rate > 5 percent for 15m. |
| `admin_permission_denied_total` | Counter | `route_id`, `action`, `code` | Cross-tenant/object spoof attempt spike. |

### Logs

Structured logs must include `request_id`, `correlation_id`, `actor_member_id`, `route_id` or `api_route`, `action`, `result`, `reason_code`, and safe resource ids. Tenant id is included only for tenant directory/owner/revenue actions. Raw values and PII are forbidden unless a sealed evidence path explicitly owns them.

### Traces

Required spans:

- `admin.bootstrap`
- `admin.config.list`
- `admin.config.change_request.create`
- `admin.config.apply`
- `admin.approval.resolve`
- `admin.team.invite`
- `admin.team.capability_change`
- `admin.revenue.query`
- `admin.revenue.export.build`
- `admin.tenant_owner.pii_reveal`
- `admin.tenant_owner.pii_copy`
- `admin.recovery.action`
- `admin.audit.search`

### Dashboards and Alerts

Dashboards must show route latency/error rate, permission denials, config changes, approval queue age, team mutations, revenue query provenance/reconciliation status, revenue export jobs, owner PII reveal/copy counts, recovery actions, analytics emit health, audit write failures, and feature flag rollout state. Alert runbooks must identify first responder, rollback flag, data preservation steps, finance/config/manual reconciliation owner, and support escalation path.

## Testing Plan

- Unit tests: capability predicates, route guard mapping, config schema rendering, Zod schemas, approval eligibility as a V2-026-linked envelope, state-machine transitions, masked value helpers, date-range validation, reveal TTL behavior.
- Integration tests: `/v1/admin/*` API authorization, RLS behavior for tenant owner/revenue reads, config transaction plus audit plus invalidation, invitation lifecycle, high-risk invite/reactivation step-up and approval contracts through the V2-026 shared guard, approval execution idempotency, export job lifecycle, owner PII copy audit, manual recovery APIs, audit failure fail-closed behavior.
- E2E tests: platform config read/write, pricing config approval, network policy approval, provider lock read-only display, team invite, high-risk invite approval, capability grant approval, member suspension, high-risk reactivation approval, revenue filtering/export, tenant owner PII reveal and copy audit, route denied states, and disabled/fail-closed states when V2-026 two-person runtime is unavailable.
- Permission tests: every matrix row has positive, missing capability, same-tenant denied where applicable, cross-tenant denied, stale step-up denied, inactive member denied, external network denied, and audit emitted.
- Concurrency tests: two config editors, duplicate idempotency keys with same and different payloads, two approvers racing, grant revoked while form open, approval expiry during submit, export job retry.
- Contract tests: OpenAPI schemas for all consumed routes, problem codes, pagination cursors, generated TypeScript clients, event schemas, backward-compatible response additions.
- Revenue golden fixture tests: no orders, single captured order, partial refund, full refund, GST fee split, subscription fee, gateway fee, payout pending, invoice missing, mixed currency denial, reconciliation missing, and source provenance hash mismatch.
- Owner PII copy tests: intent success before clipboard call, intent retry idempotency, denied copy for expired reveal, clipboard failure audit, telemetry/log/analytics scrub snapshots, and no raw copied value in request payload.
- Manual recovery tests: config DLQ replay with V2-026 approval, export DLQ replay with finance approval, non-DLQ replay denial, stale precondition denial, direct override denial, reconciliation finding recorded, audit emitted, idempotent replay, and fail-closed denial when the shared guard or approval runtime is disabled.
- Canary gate tests: dependency gate missing blocks staging, canary metrics below threshold pass, audit completeness below threshold fails, p95 latency above threshold rolls back, and flag rollback preserves recovery/audit access.
- Migration tests: forward migration, idempotent seed of config registry and default platform members, rollback/safe-disable for route flags, partial seed resume, indexes present.
- Visual regression: each route in the state matrix at desktop 1440, tablet 834, mobile 390, 200 percent zoom, high contrast, long names/reasons, masked values, modal open, error state, permission denied state.
- Accessibility: Playwright plus axe for every route state fixture; keyboard-only flows for tables, filters, drawers, modals, approval diff, export job status, and PII reveal/remask.
- Observability tests: metrics emitted with low-cardinality labels, logs scrubbed, trace spans linked, alerts configured, runbook links present.

## Acceptance Criteria

- AC-030-001: `apps/admin-dashboard` implements only the V2-030 route table and redirects/denies based on bootstrap capabilities.
- AC-030-002: Public-network and app-layer network-denied tests pass without route data being loaded.
- AC-030-003: Generated clients compile and include all `/v1/admin/*` endpoints in this spec.
- AC-030-004: No UI or API authorization branch checks a role label as the final authority.
- AC-030-005: Config registry seed includes pricing, copy, operational, network policy, and provider lock keys with schemas, write policies, `rollback_behavior`, `invalidation_channel`, and `revert_eligibility_json`; native ERPNext/Frappe auto-update controls are future-only and may appear only as blocked legacy cleanup metadata.
- AC-030-006: Pricing and network policy changes create V2-026 `auth_two_person_approval` requests linked from V2-030 envelopes and cannot be applied by the requester alone.
- AC-030-007: Config change apply writes value, audit, and outbox/invalidation in correct transaction order.
- AC-030-008: Platform team invite, high-risk invite, grant, revoke, suspend, and high-risk reactivate flows pass positive, negative, requester V2-026 step-up proof, approval pending, denial, expiry, self-approval, and V2-026 runtime-disabled fail-closed tests.
- AC-030-009: Last-admin/last-approver guard prevents platform team lockout.
- AC-030-010: Revenue dashboard returns aggregate data only, passes PII response scanning, and every revenue response includes formula version, source provenance, reconciliation status, currency, timezone/date-bucket rule, and freshness metadata.
- AC-030-011: Revenue export jobs audit request, completion, download, failure, and expiry.
- AC-030-012: Store-owner list is masked by default; PII reveal requires case, capability, fresh V2-026 step-up proof, TTL, non-bearer `reveal_id`, no-store caching, and audit.
- AC-030-013: Every route has the exact state fixtures listed in the state matrix and all fixtures pass visual and axe checks.
- AC-030-014: All problem codes in this spec have client mappings and tested user states.
- AC-030-015: Dashboards, alerts, and runbooks exist before production enablement.
- AC-030-016: Rollback flags disable V2-030 route entry points while preserving read-only audit, approval-envelope, and recovery visibility for already-started protected actions; rollback cannot bypass V2-026 shared guard enforcement.
- AC-030-017: OpenAPI generation fails CI unless every endpoint in the operation matrix has the exact `operationId`, request schema, response schema, pagination envelope where applicable, error codes, and idempotency semantics defined in this spec.
- AC-030-018: Idempotency tests prove `Idempotency-Key` replay, payload mismatch, `X-Request-ID` reuse as correlation-only, shared `idempotency_record` storage, and duplicate audit prevention for every mutating endpoint.
- AC-030-019: Revenue golden fixtures match the formulas in this spec and reconcile against the V2-012/V2-040 source contract before revenue route flags can be enabled.
- AC-030-020: Owner PII copy audit tests prove copy intent is recorded before clipboard write, success/failure phases are audited, retry behavior is idempotent, and telemetry/analytics/log payloads contain no raw copied value.
- AC-030-021: Manual recovery acceptance requires explicit `admin.recovery.*` permissions, target-bound V2-026 step-up proof, required approvals through `auth_two_person_approval`, immutable audit events, runbook owner evidence, denied direct override tests, and reconciliation closure evidence.
- AC-030-022: Product analytics schemas are registered and snapshot tests prove V2-030 analytics contain only allowed fields while route/workflow funnel dashboards render by `route_id` and `workflow_type`.
- AC-030-023: Production network baseline tests prove public internet access is denied before authentication and app/API network checks return `admin.network_denied` without route data.
- AC-030-024: Canary exit tests enforce quantified thresholds for cohort size, duration, error rate, p95 latency, audit completeness, permission-denial spikes, PII-copy failures, and rollback triggers.

## Rollout Plan

### Dependency Readiness Gates

No staging or production V2-030 route flag may be enabled until every applicable dependency gate below has attached evidence in the release checklist.

| Dependency | Required readiness evidence | Blocks |
|---|---|---|
| V2-004 Storefront API base | Auth envelope, RLS behavior, standard error envelope, request correlation, idempotency record behavior, generated client pipeline, and tenant isolation tests pass for `/v1/admin/*`. | All V2-030 APIs. |
| V2-011 Notifications | Invitation and approval notification templates, recipient rules, delivery audit, retry behavior, and deep-link invalidation are approved. | Team invitations and approval notifications. |
| V2-012 PhonePe PG | Finance source events/read model fields used by `admin_revenue_fact_v1`, refund/payout status mapping, and settlement freshness evidence are available. | Revenue dashboard and exports. |
| V2-013 Operator Dashboard Base | Shared web tokens/components compatibility evidence only; no persona inheritance or operator route dependency. | UI build and visual regression. |
| V2-021 Provisioning | Tenant summary and store-owner read model fields, tenant status semantics, and owner activation/readiness fields are available. | Tenant directory and owner visibility. |
| V2-026 Auth Step-Up | Staff auth, session revocation, fresh target-bound step-up proof validation, high-risk action registry, `auth_two_person_approval`, shared guard enforcement, stale/replay denial, disabled-row denial, and deferred-runtime fail-closed tests pass. | Bootstrap, protected actions, PII reveal/copy, recovery, and approval execution. |
| V2-048 Feature Flags | Route flag defaults off, kill-switch propagation, flag audit, and rollback behavior evidence exists. | Staging and production route enablement. |
| V2-050 API Versioning | `/v1/admin/*` namespace, operationIds, component schemas, problem envelope, pagination, generated TypeScript client compatibility, and version mismatch behavior pass. | Generated client release. |
| V2-051 Event Registry | Realtime event schemas in this spec are registered with producers, consumers, payloads, privacy labels, and retry/outbox behavior. | Cache invalidation, async status, and event-driven UI freshness. |
| V2-052 Audit Retention | Audit event schemas, retention classes, immutable storage, sealed evidence access, safe-field rules, and audit failure fail-closed tests pass. | Any state-changing endpoint and owner PII visibility. |
| V2-040 GST/Invoicing | Invoice/GST fields used by `admin_revenue_fact_v1`, tax split semantics, formula fixtures, and finance reconciliation evidence are approved. | Revenue dashboard and exports. |

If a gate lacks evidence, the corresponding route flag remains off and the spec remains blocked for that surface.

### Release-Cut Build-Start Patch - 2026-06-16

For the first stable release slice, V2-030 admin surfaces may expose only boundary controls that are owned by their source specs: suspend or revoke QR campaigns through the QR owning spec, view redacted QR/BYO diagnostics, manage BYO gates/status through onboarding/import owner APIs, and audit those actions through V2-052/V2-030 scoped audit views. V2-030 does not own QR campaign semantics, BYO import authority, ERP connectivity, catalog canonical apply, or orderability enablement.

These admin routes must use capability predicates and generated `/v1/admin/*` clients only. Role-label authorization, interactive RLS bypass, broad service pools, direct owner-spec table writes, raw customer QR identity, raw ERP rows, ERP credentials, secrets, signed upload URLs, or unredacted source payloads are forbidden. Any QR or BYO action shown in the admin dashboard must fail closed unless the owning spec returns an allowed state, safe diagnostics, and audit evidence.

1. Ship database migrations for platform member, capability grant, config registry/value, approval envelope, access case, and admin export tables with feature flags off; V2-026 ships `auth_two_person_approval` migrations and shared guard separately.
2. Seed a minimal internal platform team and config registry in staging. Verify no production secrets are seeded in source or migration files.
3. Deploy `/v1/admin/session/bootstrap` and read-only route APIs only after V2-004, V2-026, V2-048, V2-050, V2-051, and V2-052 gates pass. Keep all write flags disabled.
4. Enable `admin_dashboard.enabled` in staging for an internal cohort. Run route, permission, visual, a11y, analytics scrub, and PII-scrub tests.
5. Enable config read and team read in staging; then enable non-sensitive config writes and invitations after config rollback/invalidation seed checks pass.
6. Enable approval workflows in staging only after V2-026 approval runtime execution and shared guard are in enforce mode; otherwise keep approval mutations disabled/fail-closed and run disabled-route denial drills. When enabled, run fresh step-up, self-approval denial, high-risk invite/reactivation, expiry, and idempotent execution drills.
7. Enable revenue read/export and tenant-owner masked visibility in staging only after V2-012, V2-021, and V2-040 gates pass. Run revenue golden fixtures and PII reveal/copy tests with synthetic tenants only.
8. Production canary: 2 to 5 internal platform members for 48 hours of read-only routes, then 24 hours per write namespace or workflow (`config_copy`, `team_invite`, `approvals`, `revenue_export`, `owner_visibility`) before widening.
9. Production smoke for each enablement: bootstrap, denied permission, config read, config write or request, high-risk approval denied, V2-026 shared guard proof consumption, idempotency replay, audit row, analytics event scrub, dashboard metric, alert route, and rollback flag.
10. Rollback: turn off route flags, pause new write requests, keep approval/audit/recovery routes readable for already-started protected actions, stop export builder if needed, preserve all audit rows, and run config/version or export reconciliation.

### Canary Success and Rollback Criteria

| Gate | Success threshold | Rollback trigger |
|---|---|---|
| Cohort and duration | 2 to 5 internal platform members complete the required 48h read-only and 24h per-write-workflow windows. | Any unapproved external member gains access, or canary duration is shortened without SRE/security approval. |
| Availability | Admin API 5xx rate < 0.1 percent over 30 minutes; route load error state < 1 percent. | 5xx rate >= 1 percent for 10 minutes or route load error state >= 5 percent for 10 minutes. |
| Latency | p95 stays within NFR targets: bootstrap <= 300 ms, config/team/approval reads <= 400 ms, mutations <= 800 ms, revenue <= 1500 ms. | p95 exceeds 2x target for 15 minutes or revenue queries time out instead of returning async/degraded state. |
| Authorization | Zero successful unauthorized route/data loads; permission-denied spikes have explained test actors. | Any store owner/operator/customer reaches admin route data, any role-label authorization branch found, or any public-network request loads route data. |
| Audit completeness | 100 percent of protected mutations, denied protected actions, PII reveals/copies, and recovery actions have immutable audit events within 60 seconds. | Any missing protected audit event, audit write failure, or copied PII event without copy-intent audit. |
| Revenue correctness | Golden fixtures pass; `reconciliation_status='complete'` for prior completed business day; source freshness <= 24h. | Formula mismatch, missing provenance, mixed currency, reconciliation missing/failed for completed prior business day, or finance owner rejects fixture output. |
| Privacy/telemetry | PII/log/analytics scrub snapshots pass; zero raw PII/config/export URL/token findings. | Any raw PII, config value, approval payload, export URL, token, or copied value appears in logs, telemetry, analytics, traces, or client storage. |
| Recovery | DLQ replay and reconciliation smoke tests pass; direct override denied. | Protected replay queues without V2-026 approval, non-DLQ replay succeeds, or recovery API directly mutates source values/content. |

Rollback owner is SRE owner. Domain reconciliation owners are config owner for config/version skew, finance owner for revenue/export discrepancies, security owner for network/session/privacy incidents, and privacy/compliance owner for PII reveal/copy incidents. Rollback completion requires audit preservation, runbook entry, incident link, reconciliation status, and support-facing explanation.

## Rollout Flags

| Flag | Default | Disables | Cannot disable |
|---|---|---|---|
| `admin_dashboard.enabled` | Off | Admin app route entry except access-denied and health shell. | API authorization, audit, network checks. |
| `admin_platform_config_ui.enabled` | Off | `/admin/platform-config` route entry. | Server config write policy. |
| `admin_platform_config_writes.enabled` | Off | New config write requests. | Existing approval-envelope recovery/audit and V2-026 guard enforcement. |
| `admin_team_management.enabled` | Off | Team invite/grant/suspend route actions. | Session revocation for already suspended members. |
| `admin_approvals_ui.enabled` | Off | Approval route entry. | V2-026 server-side two-person enforcement. |
| `admin_revenue_dashboard.enabled` | Off | Revenue routes. | Existing audit records. |
| `admin_tenant_owner_visibility.enabled` | Off | Tenant owner visibility route. | Server PII denial controls. |
| `admin_recovery_actions.enabled` | Off | New manual recovery replay/reconciliation requests. | Read access to existing recovery/audit state needed for rollback and incident closure. |

## Implementation Notes

- Use `route_id` constants for metrics, analytics, tests, and state fixtures.
- Use OpenAPI `operationId` constants from this spec for client hooks, analytics workflow mapping, and contract tests.
- Keep capability names in one generated registry shared by API and UI.
- Use server-supplied validation schemas only to build forms; never trust client validation as final.
- Approval payload display must use field-level sensitivity metadata from the action registry.
- Admin-dashboard can link to originating spec routes only when those routes are registered and capability-visible.
- Avoid broad admin table exports in MVP. Exports allowed here are revenue CSV only.
- Keep revenue formulas server-side. The browser can render values and source provenance but cannot recompute finance metrics.
- Recovery APIs are runbook-only. Adding a recovery UI route requires a separate route ownership update, visual states, permissions, and rollout tests.

## Open Questions

No V2-030-local product question remains for route inventory, capability predicates, UI states, or V2-030-owned data. Implementation and production enablement remain blocked by the decisions below and by the dependency readiness gates in this spec.

## BLOCKED DECISION

| Owner | Required decision | Engineering gate |
|---|---|---|
| Release owner with V2-004, V2-011, V2-021, V2-026, V2-048, V2-050, V2-051, and V2-052 owners | Confirm each upstream contract has passing readiness evidence for the exact APIs, auth, flags, events, audit, notification, and tenant/owner read models consumed by V2-030. | No V2-030 staging or production route flag may be enabled until the relevant dependency gate row is attached to release evidence. |
| Finance owner with V2-012 and V2-040 owners | Confirm `admin_revenue_fact_v1`, `admin_revenue_formula_v1`, GST/tax split semantics, refund/payout treatment, source provenance, and reconciliation SLA are the approved finance contract for V2-030. | `admin_revenue_dashboard.enabled` and revenue export APIs remain off until golden fixtures and reconciliation evidence pass. |
| SRE owner with security owner | Confirm the production restricted network implementation, break-glass approval path, allowlist ownership, and monitoring hooks for `admin.network_denied`. | `admin_dashboard.enabled` remains off in production until public-network pre-auth denial and app/API network-denial smoke tests pass. |

## Definition of Done

- All routes, APIs, data models, events, flags, permissions, and state fixtures in this spec are implemented or explicitly feature-flagged off.
- All acceptance criteria have automated evidence in CI or staging smoke evidence.
- Security review confirms no role-string authorization, no interactive RLS bypass, no store-owner admin access, no bearer PII reveal, and no ordinary flag that disables protected controls.
- SRE review confirms dashboards, alerts, runbooks, rollback flags, and production smoke tests.
- Finance review confirms revenue dashboard/export fields match V2-012/V2-040 source contracts.
- Privacy/compliance review confirms store-owner visibility masking, PII reveal case handling, audit, and retention behavior.
- Release review confirms every dependency readiness gate and BLOCKED DECISION row has dated evidence before any staging or production enablement.
- OpenAPI review confirms operationIds, component schemas, idempotency, pagination, problem codes, and generated TypeScript clients match this spec exactly.
