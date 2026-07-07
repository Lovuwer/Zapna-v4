spec_id: V2-013
title: Store Operations Console - Routes and Operational States
contract_status: Blocked for production; ready only as a mock/sandbox route-shell specification after the listed blockers and shared readiness gates are cleared
production_enablement: Disabled by default; production data mode and live mutations must fail closed until the deterministic gate verifier passes
source_v2_spec: specs_v2/V2-013-operator-dashboard-base.md
worker_source: specs/operator_dashboard_remaining_gates.md
generated_at: 2026-06-15
readiness_model: production enablement is separate from mock/sandbox route implementation and remains blocked while BLOCKED DECISION items are unresolved
owners:
  frontend_platform: apps/operator-dashboard, route registry, route-state screens, generated-client integration, mock/sandbox adapters, visual/accessibility tests, observability
  store_operations: workflow approval, queue meaning, support staffing, operating hours, refund authority, stock correction authority, runbooks
  domain_specs: authoritative order, payment, picker, rider, return/RTO, stock, substitution, support, notification, and settlement state machines and production commands
route_namespace:
  tenant_operations: /v1/operator/*
  platform_governance: /v1/admin/* owned outside V2-013
production_data_modes:
  - mock
  - sandbox
  - production_gated
---

# V2-013: Store Operations Console - Routes and Operational States

## Status

V2-013 is not production-ready. It defines a minimum implementation slice for the Store Operations Console route shell, route-state screens, mock/sandbox adapters, capability guards, disabled production actions, route/action flags, visual regression fixtures, accessibility tests, and observability instrumentation.

Production data mode and live production mutations remain blocked. Accept/reject/cancel, picker/rider reassignment, substitution resolution, return/RTO approval, stock correction apply/approve, settlement export, notification preference update, and external support provider sync must fail closed or remain disabled until every upstream domain contract, support operations gate, monitoring gate, and blocked decision in this spec has passed.

The minimum ready version is: ready only for mock/sandbox route shell and route-state screens with production actions disabled, after R-016 notification preferences are implemented exactly as specified here, case-scoped support/admin authorization is enforced, and the `specs/operator_dashboard_remaining_gates.md` verifier is available. This spec does not authorize production data mode or live mutations.

## Summary

V2-013 defines the tenant Store Operations Console for live supermarket operations. It is not a generic dashboard shell and it is not the platform admin dashboard. It gives authorized store staff one place to monitor orders, picking, rider assignment, substitutions, cancellations, returns/RTO, stock corrections, settlement status, support handoffs, audit rows, and store operational notification settings.

The implementation boundary is:

- Build route-state screens with deterministic mock and sandbox data.
- Use `/v1/operator/*` only for tenant store operations.
- Keep `/v1/admin/*` for platform governance owned by V2-030 and other admin specs.
- Use generated TypeScript clients only; ad hoc production fetches are forbidden.
- Disable production mutations until capability, flag, audit, support staffing, monitoring, and upstream commerce API gates pass.
- Preserve route-state, visual, accessibility, permission, idempotency, realtime, scrubber, rollback, and production-gate tests.

MVP QR/BYO alignment: V2-013 is the web-first operator console. It may show default-off QR/BYO panels for operational visibility, but those panels must consume backend contracts and generated `/v1/operator/*` clients from the owning specs. The frontend must not invent APIs, create direct ERP side effects, expose raw ERP rows or raw QR attribution, or trigger live campaign actions outside V2-064.

## Scope

- Next.js App Router routes R-001 through R-016 under `/operator`.
- Mock and sandbox data adapters that satisfy production DTO shapes and error envelopes.
- Capability guards, object predicates, route/action feature flags, disabled production action states, and denied-state UX.
- UI-owned saved views, command trace logs, analytics events, and deterministic fixture scenarios.
- Support-agent and platform-admin case-scoped read paths for support and investigation contexts.
- R-016 notification preference read/write UI contract backed by the V2-011 notification preference source of truth.
- Release-gate schema, verifier requirements, alert thresholds, dashboards, runbooks, smoke tests, and rollback rules.

## Non-Goals

- Platform admin dashboard, platform config, pricing admin, team management, global feature-flag UI, and platform revenue admin.
- A separate owner portal. For the MVP default, owners use this console for settlement, audit, and stock visibility if granted capabilities.
- Customer app, picker app, rider app, mobile release behavior, or device-specific workflows.
- Authoritative order, payment, inventory, refund, settlement, picker, rider, substitution, return/RTO, support, or notification preference state machines.
- COD, 3PL marketplace mode, ONDC, BYO-ERP live operations/writeback/connector control, wallet, subscriptions, rider tipping, surge pricing, restricted SKUs, overnight prep, or full cold-chain controls unless reclassified elsewhere. Default-off read-only BYO import/reconciliation visibility and QR campaign aggregate/admin status are allowed only through the owning V2-037/V2-064 read models and generated clients.
- Delivery-zone polygon editing. V2-014 owns that.
- Executive BI or decorative KPI dashboards that do not support live store operations.
- AI, RAG, model inference, embeddings, or LLM-driven operator assistance.

## Roles And Permissions

Capability checks are mandatory. Role-string checks are forbidden in access logic. Server authorization is authoritative; client checks only hide unavailable UI affordances.

| Persona | Allowed Access | Required Scope Predicate | Exclusions |
|---|---|---|---|
| Store operator | Queue board, order visibility, cancellation workflow, picking/rider visibility, support handoff. | Active tenant/outlet membership from bootstrap. | Settlement export unless separately granted. |
| Store manager | Operator access plus picker/rider reassignment and stock correction within outlet scope. | Active tenant/outlet membership and action-specific capability. | Platform admin config. |
| Store owner | Settlement visibility, stock corrections, audit view, high-impact approvals if enabled. | Active tenant/outlet membership and owner capabilities. | Platform-wide admin work. |
| Picker lead | Read order/picking queue and reassign picker tasks if granted. | Active outlet predicate for task/order. | Settlement, returns approval, stock correction unless separately granted. |
| Support agent | Case-scoped order lookup, returns/RTO visibility, and support handoff queue. | Assigned active support case from V2-042, linked source object, and permitted field set. | Broad queue browsing, direct refund, or unrestricted tenant read. |
| Platform admin | Case-scoped tenant support and audited investigation only. | Active investigation ID, explicit reason, expiry, and object IDs linked to that investigation. | Ordinary operator access, RLS bypass, or unscoped search. |
| System worker | Sends realtime/event projections and command results. | Service identity constrained to producer contract. | Interactive UI use. |

### Case-Scoped Support And Admin Authorization

Support and platform-admin access uses the same route components but a different bootstrap access mode. `GET /v1/operator/bootstrap` returns one of `tenant_operator`, `support_case`, or `platform_investigation`.

| Access Mode | Required Inputs | Object Predicate | Allowed Routes | Audit Policy |
|---|---|---|---|---|
| `tenant_operator` | active organization, tenant, outlet, capabilities. | Target object belongs to active `(organization_id, tenant_id, outlet_id)`. | All routes permitted by capabilities and flags. | Sampled list read audit plus full audit for detail, export, money, stock, support, and audit routes. |
| `support_case` | `case_id`, assigned support actor or team, active case state, V2-042 source-object links. | Target object ID and type must be present in the case source-object list; only permitted fields may render. | `/operator/orders/[orderId]`, `/operator/returns`, `/operator/rto`, `/operator/support-handoffs`, `/operator/audit` in read-only or handoff-note mode. | Full read audit for every page load, detail expansion, evidence access attempt, and note submit. No sampling. |
| `platform_investigation` | `investigation_id`, actor capability, reason code, expiry, approved object scope. | Target object must match investigation scope and reason; access expires automatically. | Same as `support_case`, plus `/operator/settlement` read-only if investigation scope includes settlement. | Full read audit before data is returned. No sampling. |

Support/admin contexts cannot use `/operator/select-scope` to expand scope. Missing or expired case/investigation context returns `403 authorization_scope_required` without revealing whether the target object exists.

## Assumptions

- The default pilot is single tenant/single outlet.
- COD is not in pilot scope. COD filters and cash exception routes are hidden.
- First-party riders are the default delivery model. 3PL fallback is hidden.
- Owners use this console for settlement/audit/stock visibility behind owner capabilities.
- Support handoff starts as an internal queue until V2-042 provider sync is accepted.
- English and Malayalam are launch languages for UI fixture coverage.
- Cold-chain-specific action controls are hidden until V2-059/V2-038 production gates pass; generic substitution and quality alerts may still render.
- All console pages derive tenant/outlet scope from server bootstrap, never from a client-provided tenant ID alone.
- Operator tokens use the audience defined by V2-026. Customer, picker, and rider tokens cannot access this console.
- Generated TypeScript clients from OpenAPI are the only transport used by route loaders and components.
- TanStack Query owns server state. Realtime events are invalidation hints and never directly mutate canonical cached objects.

## Dependencies And Source Of Truth

V2-013 owns console-local UI state only. It consumes upstream state and submits commands to owning domains; it never becomes the domain source of truth.

| Spec Or Artifact | Relationship | Required Before |
|---|---|---|
| V2-004 | API envelope, RLS, idempotency, cursor pagination, generated client, error taxonomy. | Production API calls. |
| V2-026 | Operator auth, capability registry, step-up, session revocation, token audience. | Production route/action authorization. |
| V2-048 | Route/action flags and kill switches. | Production route/action rollout. |
| V2-050 | Namespace registry and generated TypeScript client compatibility. | Production route exposure. |
| V2-051 | Event names/schemas for order, picking, rider, return/RTO, stock, settlement, support, and notification projections. | Production realtime and async command results. |
| V2-052 | Audit retention, safe payloads, export restrictions. | Production mutations, audit, export, support/admin read audit. |
| V2-003 | Central order projection and legal operator transitions. | Live order actions. |
| V2-012 | Payment, refund, settlement, provider ledger, reconciliation projection. | Live money/settlement flows. |
| V2-015 | Rider assignment, delivery, failed delivery, location display policy. | Live rider visibility/assignment. |
| V2-016 | Picking task, item exception, substitution handoff, bag/handoff projection. | Live picking visibility/assignment. |
| V2-028 | Dispatch, delivery capacity, and stock-validation-unknown blockers. | Live dispatch/rider assignment controls. |
| V2-038 | Return/RTO queues, evidence, approval, refund, restock/disposal, failed delivery states. | Live returns/RTO actions. |
| V2-040 | Tax invoice, credit-note, and settlement blocker projection consumed by return and settlement routes. | Return action correctness and settlement blocker correctness. |
| V2-042 | Support handoff API, Freshdesk-safe payloads, retry/idempotency, case source-object links. | External support sync and case-scoped support/admin access. |
| V2-057 | Stock correction commands and reconciliation projections. | Live stock corrections. |
| V2-059 | Substitution policy, customer consent states, cold-chain/substitution alerts. | Live substitution resolution. |
| V2-011 | Store operational notification preference source of truth, allowed preference keys, channel rules, and delivery semantics. | R-016 preference reads/writes. |
| V2-023 | Pilot launch staffing, support hours, refund/stock authority. | Production enablement. |
| `specs/operator_dashboard_remaining_gates.md` | Production gate evidence file read by the deterministic verifier. | Production data mode and live mutation enablement. |

| Domain Data | Source Of Truth | V2-013 Role | Support/Admin Visibility | Rollback Owner |
|---|---|---|---|---|
| Order lifecycle and reservation | V2-003 | Read projection, submit legal operator commands. | Case/investigation object IDs only. | V2-003. |
| Payment, refund, settlement | V2-012 and V2-040 where applicable | Read masked ledger/blockers, request exports. | Full read audit; masked values unless scope allows. | V2-012/V2-040. |
| Inventory/listing/stock correction | V2-057 plus catalog/inventory owner | Read mismatch projection, submit correction requests. | Case/investigation object IDs only. | V2-057. |
| Picking | V2-016 | Read tasks, request reassignment. | Case/investigation only when linked to order. | V2-016. |
| Rider assignment/delivery | V2-015/V2-028 | Read assignment and eligibility, request reassignment. | Precise location hidden unless policy permits. | V2-015/V2-028. |
| Returns/RTO | V2-038 | Read exception queue, request outcome. | Evidence is purpose-bound and fully audited. | V2-038. |
| Support handoff/case scope | V2-042 | Create internal handoff, display provider sync state. | Case source-object list defines predicate. | V2-042. |
| Notification preferences | V2-011 | Display and update allowed store operational alert preferences through `/v1/operator/notification-preferences`. | Read-only in support/admin contexts; no broad preference browsing. | V2-011. |
| Audit rows | V2-052 | Display and request masked exports. | Full audit for support/admin reads. | V2-052. |
| Saved views, UI command traces, fixture scenarios | V2-013 | Source of truth for console-local state only. | Never expands domain access. | V2-013. |

## OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | Web-first operator dashboard shell, route-state fixtures, dense operations tables, QR/BYO read-only panels, accessibility, visual regression, and generated-client discipline. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports and addendum: shadcn/ui, Radix Primitives, TanStack Table, TanStack Virtual, React Hook Form, Zod, MSW, Storybook, Playwright, axe-core, Recharts, Nivo, react-admin, and Refine. |
| Candidates | Use/adapt shadcn/ui and Radix; use TanStack Table/Virtual, React Hook Form, Zod, Recharts, MSW, Storybook, Playwright, and axe-core. Treat react-admin/Refine as reference or deferred only. |
| Fork/adapt/build decision | Build the Zapna console internally as a Next.js web app. Own copied shadcn components in the app component tree. Use libraries behind route/component wrappers; do not adopt a generic CRUD admin framework. |
| Reason for rejecting candidates | Generic admin frameworks risk bypassing capability/object predicates and pushing the console toward broad CRUD. Chart/UI libraries cannot own domain state, permissions, live mutations, or support visibility. |
| License/legal/security approval | Frontend platform, security, privacy, and legal approval required for copied UI code, runtime dependencies, and charting/data-display packages before production enablement. |
| Provenance/dependency/SBOM scan requirements | Lockfile review, SBOM, vulnerability scan, license-policy result, copied-component provenance, Storybook fixture review, and Playwright/axe evidence. |
| Abstraction boundary/wrapper requirement | Route loaders and components consume generated `/v1/operator/*` clients only. QR/BYO panels consume owning-spec read models only. Direct component fetches, ad hoc BFF routes, direct ERP access, raw QR attribution, and live campaign side effects are forbidden. |
| Rollback/replace plan | Disable route/action flags, keep read-only safe states, preserve audit/export/saved-view history, and remove or replace UI dependencies behind component wrappers. |
| Test fixture/adaptation plan | Route-state matrix, long text and 200 percent zoom, keyboard/focus, permission denial, generated-client compile, mock-leak smoke, QR/BYO read-only fixtures, and no raw data exposure tests. |
| Owner approval evidence | Frontend platform owner, V2-050 contract/codegen owner, V2-037/V2-064 owners for BYO/QR panels, security/privacy, and store operations owner approval. |

## Route Inventory

Each route has a read capability, route flag, screenshot fixture, route-state matrix row, analytics route key, and deny-state copy. Write actions also require an action flag, write capability, object predicate, audit event, rollback owner, monitoring, and tests.

| ID | Route | Purpose | Primary Data | Mutations | Read Capability | Route Flag |
|---|---|---|---|---|---|---|
| R-001 | `/operator/login` | Operator login and session-expired recovery. | Auth challenge/session. | login, refresh, logout. | none before auth | `operator_console_login_enabled` |
| R-002 | `/operator/select-scope` | Organization/outlet selection. | memberships, outlets, feature flags. | set active scope client-side only. | `op.console.access` | `operator_console_scope_select_enabled` |
| R-003 | `/operator` | Queue board with blockers and route shortcuts. | queue counts, oldest age, realtime state, settlement blockers. | none. | `op.console.access` | `operator_console_home_enabled` |
| R-004 | `/operator/orders` | Live order queue. | order projections, payment/stock/pick/delivery badges. | accept, reject, cancel, assign picker/rider when production gates pass. | `op.orders.read` | `operator_console_orders_enabled` |
| R-005 | `/operator/orders/[orderId]` | Order detail and timeline. | aggregate projection, audit/event timeline. | allowed order actions. | `op.orders.read` plus object predicate | `operator_console_order_detail_enabled` |
| R-006 | `/operator/picking` | Picking visibility and picker workload. | picker tasks, lines, exceptions, handoff state. | reassign picker, print pick slip. | `op.picking.read` | `operator_console_picking_enabled` |
| R-007 | `/operator/riders` | Rider assignment visibility. | assignment, ETA, delayed handoff, live status. | assign/reassign rider where allowed. | `op.riders.read` | `operator_console_riders_enabled` |
| R-008 | `/operator/substitutions` | Substitution and unavailable-item queue. | substitution events, policy, customer decision state. | nudge, remove/refund, escalate. | `op.substitutions.read` | `operator_console_substitutions_enabled` |
| R-009 | `/operator/cancellations` | Cancellation queue and force-cancel review. | cancellation requests, cutoff, refund/restock preview. | approve, reject, force-cancel. | `op.cancellations.read` | `operator_console_cancellations_enabled` |
| R-010 | `/operator/returns` | Return/RMA queue. | return requests, evidence, QC, refund/restock state. | approve, reject, request info, mark QC. | `op.returns.read` | `operator_console_returns_enabled` |
| R-011 | `/operator/rto` | Failed delivery and RTO queue. | delivery attempts, RTO evidence, refund/restock state. | approve RTO outcome, request review. | `op.rto.read` | `operator_console_rto_enabled` |
| R-012 | `/operator/stock-corrections` | Manual stock correction and mismatch queue. | stock mismatch, listing/outlet, pending adjustment. | submit correction, approve correction. | `op.stock.read` | `operator_console_stock_corrections_enabled` |
| R-013 | `/operator/settlement` | Settlement visibility and blockers. | day settlement summary, order ledger, blockers. | export statement only. | `op.settlement.read` | `operator_console_settlement_enabled` |
| R-014 | `/operator/support-handoffs` | Support handoff queue. | linked tickets, SLA, scrubbed context. | create handoff, add scrubbed note, retry send. | `op.support.read` | `operator_console_support_handoff_enabled` |
| R-015 | `/operator/audit` | Tenant/outlet audit timeline. | safe audit rows and tamper marker. | export where allowed. | `op.audit.read` | `operator_console_audit_enabled` |
| R-016 | `/operator/settings/notifications` | Store operational alert preferences allowed by V2-011. | preference rows, allowed keys, channel availability, version. | update preferences. | `op.notifications.read` | `operator_console_notifications_enabled` |

## Functional Requirements

- FR-001: Every route except `/operator/login` calls `GET /v1/operator/bootstrap` before page data fetch.
- FR-002: The console uses `/v1/operator/*` APIs only for tenant store operations.
- FR-003: `/v1/op/*`, unversioned operator APIs, and ad hoc production BFF routes are forbidden.
- FR-004: Every list route uses server cursor pagination with deterministic sort and filter allowlists.
- FR-005: Console domain mutations, excluding V2-026 auth login/refresh/logout, include `Idempotency-Key`, `expected_version`, reason where required, active outlet scope, route/action flag proof, and generated-client request type.
- FR-006: Every domain mutation result includes `command_id`, target resource ID, `state_before`, `state_after`, `version`, `audit_event_id`, and `reconciliation_state` when applicable.
- FR-007: Mock/sandbox commands return deterministic command-shaped results and conflict/error scenarios without writing domain state.
- FR-008: Production domain mutations are disabled until all required upstream gates pass.
- FR-009: A stale page may show read-only data for at most 60 seconds. After that, mutating controls disable and show "Refresh required".
- FR-010: Bulk actions are limited to read-safe or same-state operations: print pick slips, export current filtered view, and bulk accept placed orders up to 25 rows once production gates pass. Bulk reject, bulk refund, bulk cancel, bulk stock correction, and bulk support handoff are forbidden.
- FR-011: Destructive or money/inventory-affecting modals show refund amount, inventory movement, notification target, settlement blocker, and audit event before submit.
- FR-012: Client analytics are DPDP-safe and exclude raw names, phone numbers, addresses, GeoJSON, free-text notes, item-level PII, tokens, provider IDs, evidence URLs, and support note bodies.
- FR-013: Support-case and platform-investigation modes are read-only except for support handoff notes explicitly allowed by V2-042.
- FR-014: R-016 preference writes are disabled in support-case and platform-investigation modes.
- FR-015: A route/action flag disabling after page load removes the action before the next submit and requires a fresh bootstrap before the action can reappear.

## API Contracts

All production APIs use `/v1/operator/*`, V2-004 envelopes, generated TypeScript clients, cursor pagination, V2-050 namespace registration, V2-026 operator audience bearer auth, V2-052 audit policy, and V2-048 route/action flags. Direct `fetch` from UI components to production routes is forbidden.

### Shared API Schema Shapes

- `OperatorBootstrapV1`: `{ access_mode, organization_id_hash, tenant_id_hash, outlet_id_hash, actor_id_hash, capabilities[], flags[], locale, timezone, data_mode, realtime_endpoint, scope_version, support_case_context?, platform_investigation_context? }`. Raw IDs may be present only inside server-to-server auth context, not client analytics.
- `CursorPageV1<T>`: `{ data: T[], next_cursor: string|null, prev_cursor: string|null, page_size: 1..100, sort: string, filters_applied: object, total_count_available: false }`.
- `QueueQueryV1`: `{ cursor?, page_size, sort, filters, search_token?, expected_projection_version? }`. Filters must be allowlisted per route.
- `OperatorCommandRequestV1`: `{ target_type, target_id, expected_version, reason_code?, reason_text?, active_scope, route_key, action_key, action_flag_proof }`.
- Command correlation and idempotency: mutating command endpoints require the `Idempotency-Key` header. Clients may send `X-Request-ID` only as optional correlation metadata; the server generates one when absent and returns it in response/problem envelopes. `X-Request-ID` is excluded from request hashes, idempotency scope/key authority, replay decisions, and business dedupe. Clients do not send request hashes; the server computes and stores `request_hash` only in the shared V2-004 `idempotency_record` row for `(tenant_id, scope, key)`.
- `OperatorCommandResultV1`: `{ command_id, target_type, target_id, state_before, state_after, version, audit_event_id, reconciliation_state?, result, error_code?, recovery_action? }`.
- `NotificationPreferencesV1`: `{ outlet_id_hash, allowed_keys_version, preferences: [{ preference_key, channel, enabled, threshold_value?, quiet_hours?, escalation_target_ref? }], version, updated_at }`.
- `NotificationPreferencesUpdateV1`: `{ expected_version, allowed_keys_version, changes: [{ preference_key, channel, enabled, threshold_value?, quiet_hours?, escalation_target_ref?, reason_code }], active_scope }`.

Common error codes are `unauthenticated`, `authorization_scope_required`, `capability_missing`, `object_not_found_or_not_allowed`, `feature_disabled`, `production_gate_missing`, `validation_failed`, `stale_version`, `idempotency_replay`, `idempotency.key_reuse`, `audit_write_failed`, `upstream_unavailable`, `scrubber_rejected`, `rate_limited`, and `unsupported_state`.

| Endpoint | Producer | Consumer | Schema/Payload | Error Behavior | Ownership | Privacy Constraints |
|---|---|---|---|---|---|---|
| `GET /v1/operator/bootstrap` | V2-013 API with V2-026/V2-048/V2-042/V2-052 inputs. | Every route loader except login. | `OperatorBootstrapV1`. | Fail closed on missing auth, unsupported access mode, stale membership, suspended tenant, or invalid case/investigation context. | V2-013/V2-026. | Client receives only scoped hashes and permitted context. |
| `GET /v1/operator/{queue}` | Owning domain projection service through V2-013 route contract. | Queue routes R-003 through R-014. | `QueueQueryV1` -> `CursorPageV1<RouteProjectionV1>`. | Deny without existence leak; stale projection renders stale badge and disables mutation after 60 seconds. | Owning domain plus V2-013. | Mask customer, rider, evidence, provider, and payment identifiers. |
| `GET /v1/operator/orders/{order_id}` | V2-003 projection plus related domain projections. | R-005 and case-scoped support/admin views. | `OrderDetailProjectionV1` with legal actions and versions. | `object_not_found_or_not_allowed` for wrong tenant, outlet, case, or investigation scope. | V2-003/V2-013. | Full read audit for support/admin; evidence URLs not returned unless purpose-bound. |
| `POST /v1/operator/commands/{action_key}` | Owning domain command handler. | Mutating modals and sandbox adapter. | `OperatorCommandRequestV1` -> `OperatorCommandResultV1`. | Requires `Idempotency-Key`; V2-004 `idempotency_record` replays matching server canonical `request_hash`, rejects same-key different `request_hash` with `idempotency.key_reuse` or stale version, and audit failure fails closed. | Owning domain spec. | Request and response logs store hashes only. |
| `GET /v1/operator/notification-preferences` | V2-011 preference service through V2-013 route contract. | R-016 loader. | `NotificationPreferencesV1`. | Deny on missing `op.notifications.read`, invalid outlet, disabled route flag, or support/admin access mode. | V2-011/V2-013. | No customer PII, employee phone, or external provider tokens in payload. |
| `PUT /v1/operator/notification-preferences` | V2-011 preference service through V2-013 route contract. | R-016 submit action. | `NotificationPreferencesUpdateV1` -> `NotificationPreferencesV1` plus `audit_event_id`. | Requires `Idempotency-Key`, `op.notifications.write`, action flag, expected version, allowlisted key, audit write success. | V2-011/V2-013. | Logs and analytics include preference keys, channel enum, booleans, and hashes only. |
| `POST /v1/operator/support-handoffs` | V2-042. | R-014 and support/admin context where allowed. | Handoff create/retry with scrubbed structured fields and source object IDs. | Scrubber rejects unsafe text; provider outage saves internal pending sync; duplicate detection returns existing handoff. | V2-042/V2-013. | No raw PII leaves Zapna unless V2-042 processor contract allows it. |
| `POST /v1/operator/exports` | V2-012/V2-052 and domain owner for export type. | R-013 and R-015. | Export request with route, filters, reason, expected range, format. | Deny missing export capability, no reason, too broad range, gate missing, or audit failure. | V2-012/V2-052/V2-013. | Server-side, masked, short-lived, access-controlled exports only. |

## Event Contracts

Realtime events are invalidation hints. They do not directly mutate canonical cached objects.

| Event | Producer | Consumer | Payload | Error Behavior | Ownership | Privacy Constraints |
|---|---|---|---|---|---|---|
| `operator.order_projection_changed.v1` | V2-003. | Orders, detail, queue board. | `{ order_id_hash, outlet_id_hash, projection_version, changed_fields[], event_time }`. | Unknown version triggers full refetch; missing projection keeps row stale. | V2-003/V2-051. | No raw customer data. |
| `operator.picking_projection_changed.v1` | V2-016. | Picking and order detail. | `{ task_id_hash, order_id_hash, projection_version, state }`. | Full refetch on unsupported state. | V2-016/V2-051. | No picker device identifiers in analytics. |
| `operator.rider_projection_changed.v1` | V2-015/V2-028. | Riders and order detail. | `{ assignment_id_hash, order_id_hash, projection_version, status, location_precision }`. | Suppressed or unavailable location renders policy state. | V2-015/V2-028/V2-051. | No precise location in client logs. |
| `operator.exception_projection_changed.v1` | V2-038/V2-059/V2-057. | Returns, RTO, substitutions, stock corrections. | `{ exception_type, exception_id_hash, projection_version, state }`. | Refetch and disable illegal actions on state mismatch. | Owning domain/V2-051. | Evidence references are opaque. |
| `operator.support_handoff_changed.v1` | V2-042. | Support handoffs and linked detail views. | `{ handoff_id_hash, source_type, source_id_hash, provider_sync_state, version }`. | Retry affordance only when V2-042 marks retryable. | V2-042/V2-051. | Support note bodies excluded. |
| `operator.notification_preferences_changed.v1` | V2-011. | R-016 and settings indicator. | `{ outlet_id_hash, allowed_keys_version, version, changed_keys[], actor_id_hash }`. | R-016 refetches; stale version disables save until refreshed. | V2-011/V2-051. | No employee contact details or raw endpoints. |

## R-016 Notification Preferences Contract

R-016 remains in V2-013 scope. V2-011 owns the canonical notification preference state, allowed preference keys, channel eligibility, delivery semantics, and recovery history. V2-013 owns only the operator UI, route/action guard, generated-client integration, analytics, tests, and disabled/rollback states.

Required write contract:

- Read path: `GET /v1/operator/notification-preferences`.
- Write path: `PUT /v1/operator/notification-preferences`.
- Read capability: `op.notifications.read`.
- Write capability: `op.notifications.write`.
- Object predicate: actor is in active tenant/outlet membership, active access mode is `tenant_operator`, target preference outlet equals bootstrap outlet, and every `preference_key` is present in the V2-011 allowlist for `allowed_keys_version`.
- Route flag: `operator_console_notifications_enabled`.
- Action flag: `operator_console_notification_preferences_update_enabled`.
- Audit events: `operator.notification_preferences.viewed` for route load and `operator.notification_preferences.updated` for successful writes. Failed writes emit `operator.notification_preferences.update_denied` with safe error code.
- Idempotency: all updates require `Idempotency-Key`; V2-004 `idempotency_record` replays matching server canonical `request_hash`, stores the original response reference, and rejects same-key different `request_hash` with `idempotency.key_reuse`.
- Optimistic concurrency: updates require `expected_version`; stale version returns `stale_version` and displays a compare-and-refresh state.
- Rollback: disable the action flag first. V2-013 then renders read-only preferences with the last confirmed version and links to the V2-011 recovery runbook. V2-013 must not synthesize or silently restore preference values.
- Support/admin visibility: support-case and platform-investigation modes cannot edit preferences and can view only that notification settings exist when their case/investigation explicitly includes R-016.
- Monitoring: writes increment `operator_console_notification_preference_update_total`; stale conflicts, audit failures, and validation failures are dashboard panels and alert inputs.
- Tests: happy path, missing read/write capability, wrong outlet, support-case denial, platform-investigation denial, disabled route flag, disabled action flag, validation error for non-allowlisted key, stale version, idempotent replay, audit failure, rollback read-only state, and analytics privacy.

## Required Queues

- Order queue: priority, order ID, age, order state, payment state, stock state, pick state, rider state, masked customer first token, slot/mode, total, blockers, and row actions.
- Picking: picker workload, assigned orders, lines total, lines picked, exceptions, bagging state, handoff state, device online state, and oldest stuck pick.
- Riders: assignment pending, assigned, at store, picked up, out for delivery, customer unavailable, failed/RTO review, delivered pending validation, and delivered.
- Substitutions: original line, replacement, price delta, MRP/tax snapshot, policy, customer consent, timeout, refund impact, legal actions.
- Cancellations: source, cutoff, refund/restock preview, notification target, line disposition, approval state.
- Returns/RTO: evidence, QC, refund intent, credit note state, restock/dispose recommendation, rider/customer notes, support linkage.
- Stock corrections: mismatch source, listing/outlet, quantity precision, reason, evidence, approval, apply, reconciliation state.
- Settlement: gross value, refunds, platform fees, provider fees, credit notes pending, inventory adjustment pending, reconciliation mismatch, close blockers.
- Support handoffs: source object, scrubbed context, SLA, internal handoff state, provider sync state, duplicate-ticket detection.
- Notification settings: allowed preference key, channel, enabled state, threshold, quiet hours, escalation target reference, version, last updated by hash.

## Route State Matrix

| Surface | States | Disabled Controls | Recovery |
|---|---|---|---|
| Bootstrap/scope | first load, no membership, multiple outlets, tenant suspended, version unsupported, auth expired, case/investigation expired | all route links until scope is valid | retry bootstrap, login, select scope, request renewed case/investigation context |
| Orders/detail | loading, empty, filtered empty, stale realtime, action pending, conflict, denied, partial outage, unsupported state | mutations when stale, conflict, no capability, feature disabled, production gate missing, or case/admin read-only | refetch, conflict diff, retry same `Idempotency-Key` |
| Picking | no tasks, picker offline, task stale, offline pending picker mutations, reassign conflict | reassign when terminal or offline mutations pending | refetch, wait, supervisor handoff |
| Riders | no riders, pending assignment, rider offline, delayed handoff, location unavailable, dispatch blocked | assign/reassign when stock unknown, pick incomplete, rider not eligible, production gate missing | retry eligibility, choose rider, support handoff |
| Substitutions | no exceptions, customer pending, timeout, no replacement, policy forbids auto substitute, price delta changed | accept/replace when consent missing or policy denies | nudge, remove/refund, support handoff |
| Cancellations | no requests, cutoff passed, refund preview stale, disposition missing, approval pending | submit when preview stale or disposition missing | regenerate preview, request approval |
| Returns/RTO | empty, evidence unavailable, SLA breach, provider refund down, QC conflict, duplicate replay | approve/refund when evidence missing or provider unsafe | request info, retry, support handoff |
| Stock corrections | no mismatches, listing empty, stock version conflict, approval pending, apply reconcile failed | apply when version stale or approval required | refetch, approval, support handoff |
| Settlement | no rows, invalid range, export building, export too large, blockers present, reconciliation stale | export when denied, invalid, range too large, or production gate missing | reduce range, wait, finance/support handoff |
| Support handoffs | no tickets, provider down, duplicate ticket, scrubber rejected note, retry pending | send when scrubber rejects or provider gate missing | edit structured note, retry same handoff ID |
| Audit | no rows, loading old range, tamper warning, export denied, range too large | export when denied or range too large | narrow range, request capability |
| Notification preferences | loading, route disabled, action disabled, empty allowed-key set, stale version, validation error, audit failure, rollback read-only | save when no write capability, wrong outlet, support/admin mode, stale version, action flag off, or audit unavailable | refresh, fix validation, wait for flag/gate, use V2-011 recovery runbook |

## Background Jobs And Async Work

| Job/Event | Trigger | Console Requirement | Retry/Recovery | Owner |
|---|---|---|---|---|
| `operator_projection_refresh` | route load/refetch | Fetch current projections for active scope and route filters. | user retry | V2-013 consuming domain APIs |
| `operator_mock_scenario_load` | Storybook/Playwright/local dev | Load deterministic fixture state by route/state/locale/viewport. | fail test if fixture missing | V2-013 |
| `operator_realtime_event` | V2-051 event stream | Invalidate exact TanStack Query keys and mark stale until fresh fetch resolves. | reconnect and full refetch | V2-051/V2-013 |
| `operator_command_result` | mutation response or async command update | Replace pending action with result, conflict, or recovery link. | idempotency replay | owning domain spec |
| `operator_export_build` | settlement/audit export request | Show queued, building, ready, expired, failed. | retry with same export job or new reason | V2-012/V2-052 |
| `support_handoff_sync` | handoff create/retry | Show internal handoff before provider sync; avoid duplicate provider ticket. | retry with handoff ID | V2-042 |
| `notification_preferences_update` | R-016 save | Show pending, confirmed, stale, validation failed, audit failed, or rollback read-only. | refresh and retry same `Idempotency-Key` when safe | V2-011/V2-013 |

## Permissions Matrix

| Action | Capability | Object Predicate | High-Risk Control | Denied Cases To Test | Audit Event |
|---|---|---|---|---|---|
| Access console | `op.console.access` | active tenant/outlet membership or valid case/investigation context | none | customer token, picker token, rider token, wrong tenant, suspended tenant | `operator.console.accessed` |
| Read order queue/detail | `op.orders.read` | active tenant/outlet, support case source object, or investigation source object | full audit for support/admin detail reads | wrong outlet, cross tenant, missing capability, invalid case, expired investigation | `operator.orders.viewed` |
| Accept/reject order | `op.orders.transition` | legal state and active outlet | reason for reject | read-only actor, stale version, wrong state, cross tenant, support/admin mode | `operator.order.transition_requested` |
| Cancel pre-pick | `op.orders.cancel_pre_pick` | policy allows | reason, refund preview | missing preview, stale version, no capability | `operator.order.cancel_requested` |
| Cancel after pick | `op.orders.cancel_after_pick` | policy allows | blocked until step-up/two-person thresholds are approved | missing disposition, no step-up, stale version | `operator.order.cancel_after_pick_requested` |
| Reassign picker | `op.picking.assign` | task in active outlet | reason | terminal task, offline pending mutation, wrong outlet | `operator.picker.reassigned` |
| Reassign rider | `op.riders.assign` | rider eligible for outlet/order | reason | stock unknown, pick incomplete, rider not eligible | `operator.rider.reassigned` |
| Resolve substitution | `op.substitutions.resolve` | substitution in active order/outlet | V2-059 policy | consent missing, policy denies, price stale | `operator.substitution.action_requested` |
| Approve return/RTO | `op.returns.approve` or `op.rto.approve` | exception in active outlet | blocked until threshold authority is approved | evidence missing, self-approval, stale version | `operator.return.action_requested` |
| Create stock correction | `op.stock.correct` | listing/outlet in active scope | evidence if required | invalid UOM, stale stock, missing reason | `operator.stock_correction.created` |
| Approve stock correction | `op.stock.approve` | correction in active scope | blocked until threshold authority is approved | self approval, stale version, no capability | `operator.stock_correction.approved` |
| View settlement | `op.settlement.read` | tenant/outlet in active scope or approved investigation scope | sensitive view audit | manager not opted in, wrong tenant, invalid investigation | `operator.settlement.viewed` |
| Export settlement | `op.settlement.export` | same as settlement read | reason and approved step-up threshold | no reason, no step-up, range too large | `operator.settlement.export_requested` |
| Create support handoff | `op.support.handoff` | source object in active scope or assigned support case | scrubber pass | raw PII note, inaccessible source, provider disabled | `operator.support_handoff.created` |
| View audit | `op.audit.read` | tenant/outlet in active scope, linked support case, or investigation scope | optional step-up for export | wrong tenant, date too broad, invalid case | `operator.audit.viewed` |
| Read notification preferences | `op.notifications.read` | active tenant/outlet only unless case/investigation includes R-016 read | none | wrong outlet, support/admin without explicit R-016 scope | `operator.notification_preferences.viewed` |
| Update notification preferences | `op.notifications.write` | active tenant/outlet and V2-011 allowlisted keys | expected version and audit write | support/admin mode, wrong outlet, stale version, disabled action flag, invalid key | `operator.notification_preferences.updated` |

## Security, Privacy, And Audit

- Server rejects any endpoint request where tenant/outlet scope, support case scope, or platform investigation scope does not match the server-loaded target object.
- Browser storage may contain only UI preferences, saved views, fixture keys, and non-secret query cache.
- No evidence URLs, raw support notes, tokens, OTPs, location traces, payment provider IDs, employee contact endpoints, full names, phone numbers, or full addresses are stored in local storage, logs, metrics, analytics, or screenshots.
- Settlement, return/RTO evidence, support handoff, audit export, rider location, support-case, and platform-investigation routes disable session replay unless separately approved.
- Support handoff content leaving Zapna is scrubbed. Freshdesk private notes are external processor content and are not a raw PII store.
- Exports are generated server-side, short-lived, access-controlled, audited, and masked.
- Ordinary tenant-operator queue list reads may be sampled at the audit layer only when no detail expansion, export, support context, investigation context, money action, stock action, or evidence access occurs.
- Support-case and platform-investigation reads are never sampled. Every page load, row expansion, detail read, evidence access attempt, export attempt, and denial is audited before data is returned.
- Audit-write failure blocks all state-changing production commands and all support/admin data reads.

## Analytics

Client analytics use `operator_console_client_event` with allowlisted safe props and a 4 KB max payload. The producer is the operator dashboard client, the consumer is the privacy-safe analytics pipeline, the owner is Frontend Platform with Data Governance review, and all events exclude raw PII, free text, provider IDs, tokens, evidence URLs, support note bodies, raw IDs, and exact geolocation.

| Event | Trigger | Safe Props JSON Schema | Privacy/Error Behavior |
|---|---|---|---|
| `operator_console_route_viewed` | route content rendered | `{ route_key, access_mode, data_mode, outcome, flag_state, locale, viewport_bucket }` | Drop event if route key or access mode is unknown. |
| `operator_console_filter_changed` | queue filters applied | `{ route_key, filter_keys[], sort_key, result_bucket, saved_view_applied }` | Values are bucketed or enum only; no search text. |
| `operator_console_saved_view_changed` | saved view create/update/delete | `{ route_key, action, filter_keys[], actor_scope_hash }` | No raw filter values that can identify a person. |
| `operator_console_disabled_action_attempted` | disabled button/route clicked | `{ route_key, action_key, disabled_reason, gate_key?, access_mode }` | Gate key enum only. |
| `operator_console_modal_submitted` | modal submit clicked | `{ route_key, action_key, data_mode, validation_state, idempotency_present }` | No reason text or notes. |
| `operator_console_command_result_seen` | command result rendered | `{ route_key, action_key, result, error_code?, reconciliation_state? }` | Target IDs are omitted. |
| `operator_console_notification_preferences_updated` | R-016 update confirmed | `{ changed_keys[], changed_channels[], enabled_count_bucket, result }` | No employee contact, escalation endpoint, or raw threshold note. |
| `operator_console_support_case_viewed` | support-case route rendered | `{ route_key, case_scope_type, result, denied_reason? }` | Case ID is hashed server-side only if required by audit; client analytics omit it. |
| `operator_console_platform_investigation_viewed` | platform investigation route rendered | `{ route_key, investigation_scope_type, result, denied_reason? }` | Investigation ID omitted from analytics; audit stores safe hash. |
| `operator_console_export_requested` | export request submitted | `{ route_key, format, date_range_bucket, result, error_code? }` | Export URL and row contents omitted. |

## Observability, Monitoring, And Support

Structured logs include `request_id`, `trace_id`, `route_key`, `action_key`, `tenant_id_hash`, `outlet_id_hash`, `actor_id_hash`, `target_type`, `target_id_hash`, `capability`, `result`, `error_code`, `idempotency_key_hash`, `data_mode`, `access_mode`, `gate_key`, and `build_sha`. Raw PII is forbidden.

Required metrics:

| Metric | Type | Labels | Alert Threshold |
|---|---|---|---|
| `operator_console_route_load_seconds` | histogram | `route_key`, `outcome`, `data_mode` | page if p95 > 2.0s for 15 minutes in production read-only; ticket if p95 > 1.5s in staging gate runs. |
| `operator_console_action_total` | counter | `action_key`, `outcome`, `error_code`, `data_mode` | page on production mutation error rate > 2 percent for 10 minutes after actions are enabled. |
| `operator_console_permission_denied_total` | counter | `route_key`, `capability`, `access_mode` | ticket on 3x baseline for 30 minutes; page if support/admin denies spike after release. |
| `operator_console_realtime_state` | gauge | `route_key`, `state` | ticket if stale/disconnected > 5 minutes for any production route. |
| `operator_console_queue_oldest_age_seconds` | gauge | `queue_key`, `bucket` | page when configured SLA bucket exceeds store-operations threshold after V2-023 signoff. |
| `operator_console_conflict_total` | counter | `action_key` | ticket if conflict rate > 5 percent for 30 minutes. |
| `operator_console_export_total` | counter | `route_key`, `format`, `outcome` | ticket on failed export rate > 2 percent for 30 minutes. |
| `operator_console_support_handoff_total` | counter | `source_type`, `outcome` | page if provider sync failures > 10 percent for 15 minutes after provider sync is enabled. |
| `operator_console_scrubber_reject_total` | counter | `source_type` | ticket if rejection rate > 20 percent for 60 minutes. |
| `operator_console_production_gate_disabled_total` | counter | `route_key`, `action_key`, `gate_key` | dashboard only before production; ticket after a gate marked pass still rejects. |
| `operator_console_notification_preference_update_total` | counter | `outcome`, `error_code` | ticket if validation/audit/stale failure exceeds 5 percent for 30 minutes. |
| `operator_console_case_scope_read_total` | counter | `access_mode`, `route_key`, `outcome` | page on any audit-write failure; ticket on deny spike. |

Required spans are `operator.bootstrap`, `operator.route.load`, `operator.query.queue`, `operator.command.submit`, `operator.command.idempotency_replay`, `operator.mock_scenario.load`, `operator.realtime.reconnect`, `operator.export.request`, `operator.support_handoff.create`, and `operator.notification_preferences.update`.

Required dashboards:

| Dashboard | Owner | Panels | Release Gate |
|---|---|---|---|
| Operator Console Health | Frontend Platform | route p95, API errors, realtime stale state, permission denies, conflict rate, production gate denies. | Must exist in staging before read-only cohort. |
| Operator Actions And Rollback | Frontend Platform + Store Operations | action outcomes, idempotency replay, stale version, audit failure, flag state, rollback smoke result. | Must exist before any production action flag can pass. |
| Support/Admin Access Audit | Support Operations + Security | support-case reads, investigation reads, denials, audit-write failures, evidence access attempts. | Must exist before support-case or investigation mode reaches production data. |
| Notification Preferences | Frontend Platform + V2-011 owner | preference reads/writes, stale conflicts, validation failures, audit failures, rollback state. | Must exist before R-016 write action flag can pass. |

Runbooks must name the paging rotation, first responder, escalation owner, rollback flag, smoke command, customer/support impact, and audit query for each dashboard alert. Alert routes without a runbook fail the production gate verifier.

## Failure Modes

| Failure | Expected UI Behavior | Recovery | Required Test |
|---|---|---|---|
| Realtime disconnect | Banner within 5 seconds; stale badge; actions disable after 60 seconds without fresh read. | reconnect and full refetch | Playwright disconnect/reconnect |
| Duplicate mutation submit | Button remains pending; V2-004 `idempotency_record` returns the original command result for matching `request_hash`. | same `Idempotency-Key` | idempotency replay |
| Request mismatch on reused key | Blocks submit with `idempotency.key_reuse` message. | regenerate command after review | API/UI idempotency key reuse |
| Stale version | Conflict drawer shows current server state and removed actions. | review and resubmit if legal | stale version |
| Permission revoked | Next fetch/action denies and re-bootstraps. | re-bootstrap | revoked capability |
| Tenant/outlet suspended | Queues become read-only with suspension banner. | support/admin only if case/investigation allowed | suspended tenant |
| Case/investigation expired | Data hidden; route shows scope-expired state. | request new case or investigation approval | support/admin expiry |
| Stock unknown | Order/rider routes show blocker and disable dispatch/rider assignment. | retry validation or handoff | dispatch blocked |
| Support provider unavailable | Internal handoff saved as pending provider sync; no duplicate ticket. | retry with handoff ID | provider outage |
| Evidence URL expired | Viewer shows expired state without URL. | request new purpose-bound URL | expired URL |
| Settlement reconciliation stale | Settlement route shows stale provider ledger and blocks close/export if configured. | finance/support handoff | settlement stale |
| Audit write failure | Mutating action and support/admin read fail closed. | retry after audit recovery | audit fail-closed |
| Production gate missing | Action visible disabled with gate reason or server returns `feature_disabled`. | wait for gate evidence | production gate denied |
| Notification preference stale version | Save disabled after stale response; diff/refresh prompt appears. | refresh and resubmit allowed changes | R-016 stale version |
| Notification preference rollback | Route remains read-only and shows last confirmed version. | follow V2-011 recovery runbook | R-016 rollback |

## UI/UX Requirements

- Navigation is dense and operations-first: Orders, Picking, Riders, Substitutions, Cancellations, Returns, RTO, Stock, Settlement, Support, Audit, Notifications.
- The home route is a queue board, not an executive dashboard.
- Tables use sticky headers, sticky row action column on desktop, and priority column collapse on tablet/mobile.
- Every queue has default filters, saved views, clear filter chips, and visible result count.
- Every modal has error-summary focus, field-level validation, disabled submit until required fields pass, and conflict recovery.
- Row status cannot rely on color alone; include label, icon, and tooltip.
- New order and SLA breach alerts use visible banners and ARIA live regions.
- The UI renders at 200 percent zoom without horizontal page overflow except contained table scroll regions with accessible headers.
- Date/times display in IST with explicit dates for old entries.
- Client strings are localized through the web i18n system.

## Testing Plan

Unit tests:

- Route access map and route registry, including R-016 route/action flags.
- Mock/sandbox scenario loader and fixture schema.
- Filter schema validation for every queue.
- Action availability from server legal-actions payload.
- Error-code to UI-state mapping.
- Capability predicate helpers with no role-string checks.
- Support-case and platform-investigation object-predicate helpers.
- R-016 notification preference schema, allowlisted keys, version handling, and disabled state.
- PII scrubber allowlist.
- Table column priority and responsive collapse rules.

Integration tests:

- Generated TypeScript client compiles for `/v1/operator/*` endpoints.
- Mock/sandbox adapter satisfies the production client interface.
- TanStack Query keys invalidate by exact event types.
- Mutations send `Idempotency-Key`, expected version, active scope, action flag proof, and reason.
- Server denial renders denied/disabled state without existence leak.
- Support-case lookup allows linked source objects and denies unlinked same-tenant objects.
- Platform-investigation lookup requires investigation ID, reason, expiry, and scoped object IDs.
- R-016 update covers happy path, missing capability, wrong outlet, validation error, stale version, idempotent replay, audit failure, rollback read-only state, and privacy-safe analytics.
- Settlement export queued/building/ready/expired states.
- Production gate verifier parses `specs/operator_dashboard_remaining_gates.md` and fails closed on missing, expired, or non-pass gates.
- Observability dashboard definitions and alert thresholds exist before production gate pass.

E2E tests:

- Login rejects customer, picker, and rider tokens.
- Scope selection limits routes by outlet membership.
- Order accept simulation happy path and duplicate replay.
- Stale-version conflict drawer.
- Picker reassignment missing capability denied.
- Rider assignment blocked by `stock_validation_unknown`.
- Substitution consent pending disables replacement.
- Cancellation after pick requires line disposition.
- Return approval with evidence unavailable.
- RTO review creates support handoff.
- Stock correction version conflict.
- Settlement shows blockers from V2-012/V2-038/V2-040/V2-057 and denies manager export without opt-in.
- Support handoff scrubber rejects raw phone/address text.
- Support agent can view an assigned case source object and is denied an unlinked same-tenant object.
- Platform admin can view an approved investigation object and is denied after expiry.
- Audit route filters and export denial.
- R-016 preference update happy path, missing write capability, wrong outlet, support/admin denial, stale version, rollback read-only state, and audit failure.
- Production smoke proves real tenant traffic cannot load mock fixtures or sandbox command handlers.

Visual regression and accessibility:

- Storybook and Playwright screenshot fixtures for every route and modal.
- Required states: default populated, loading, empty, filtered empty, denied, feature disabled, stale realtime, action pending, conflict drawer, server validation error, destructive modal, R-016 rollback read-only, support/admin scope expired, long Malayalam, 200 percent zoom, high contrast, reduced motion, desktop 1440 px, tablet 768 px, mobile 390 px.
- `@axe-core/playwright` returns zero violations for every route and modal fixture.
- Keyboard can reach every row action, filter, menu, modal field, and confirmation control.
- Focus is trapped in modals and returned after close.
- ARIA live regions announce new order, stale realtime, export progress, handoff result, notification preference save result, and validation errors.

## Acceptance Criteria

- AC-001: Route inventory R-001 through R-016 exists with capabilities, route flags, action flags where applicable, and screenshot fixtures.
- AC-002: No implementation code references `/v1/op/*`, unversioned operator APIs, ad hoc production BFF routes, or direct component fetches to production routes.
- AC-003: Every list route uses `CursorPageV1`, deterministic sort, and filter allowlists.
- AC-004: Every non-auth mutation simulation and production command path sends `Idempotency-Key`, expected version, reason when required, active scope, action flag proof, and generated-client type.
- AC-005: Every route-state matrix row has Storybook or Playwright coverage.
- AC-006: Permission tests cover allowed, missing capability, same-tenant wrong outlet, cross-tenant, revoked membership, wrong token audience, suspended tenant, invalid support case, unlinked support object, invalid investigation, expired investigation, and support/admin read-only denials.
- AC-007: Visual tests cover default, empty, error, denied, stale, conflict, modal, long Malayalam, high contrast, 200 percent zoom, desktop, tablet, and mobile.
- AC-008: Axe tests pass with zero violations.
- AC-009: Support handoff tests prove raw PII is scrubbed before external sync.
- AC-010: Rider assignment UI disables when stock validation is unknown, pick handoff incomplete, rider not eligible, or production gate missing.
- AC-011: Settlement route displays blockers from V2-012/V2-038/V2-040/V2-057 and cannot show closed while blockers exist.
- AC-012: Observability dashboards, alert thresholds, paging policy, and runbook entries exist before production enablement.
- AC-013: Rollback drill disables each route/action flag without hiding audit trails, support tickets, settlement blockers, R-016 last confirmed preference version, or recovery queues.
- AC-014: Production data mode cannot be enabled until `specs/operator_dashboard_remaining_gates.md` exists, matches the schema in this spec, and the deterministic verifier reports pass for every gate.
- AC-015: R-016 notification preference update has read/write API contracts, `op.notifications.write`, object predicate, audit events, route/action flags, rollback behavior, analytics, and unit/integration/E2E coverage.
- AC-016: Support-agent and platform-admin access is case/investigation scoped, fully audited, denied without existence leak, and cannot expand scope through `/operator/select-scope`.
- AC-017: API/event/dashboard requirements name producer, consumer, schema or payload, error behavior, ownership, and privacy constraints.
- AC-018: Production smoke tests prove real tenant traffic cannot hit mock fixtures, sandbox adapters, or fake command handlers.
- AC-019: Step-up/two-person approval thresholds, refund authority, and stock correction authority remain production blockers until the BLOCKED DECISION gates are resolved.
- AC-020: The spec is not labeled production-ready while any BLOCKED DECISION remains unresolved.

## Rollout, Rollback, Monitoring, And Support

Feature flags default disabled in production:

- `operator_console_v2_enabled`
- `operator_console_login_enabled`
- `operator_console_scope_select_enabled`
- `operator_console_home_enabled`
- `operator_console_orders_enabled`
- `operator_console_order_detail_enabled`
- `operator_console_picking_enabled`
- `operator_console_riders_enabled`
- `operator_console_substitutions_enabled`
- `operator_console_cancellations_enabled`
- `operator_console_returns_enabled`
- `operator_console_rto_enabled`
- `operator_console_stock_corrections_enabled`
- `operator_console_settlement_enabled`
- `operator_console_support_handoff_enabled`
- `operator_console_audit_enabled`
- `operator_console_notifications_enabled`
- `operator_console_notification_preferences_update_enabled`
- `operator_console_support_case_mode_enabled`
- `operator_console_platform_investigation_mode_enabled`
- `operator_console_production_data_enabled`
- `operator_console_production_actions_enabled`
- `operator_console_support_provider_sync_enabled`

### Release-Cut Build-Start Patch - 2026-06-16

For the first stable release slice, V2-013 may build only a default-off mock route shell for QR campaign and BYO-ERP operations visibility. The route shell may show QR campaign aggregate/admin status and BYO import/reconciliation status only through the owning QR and BYO-ERP specs and their approved read models.

The operator dashboard must not expose direct ERP access, raw customer QR attribution, raw ERP rows, unsupported live campaign actions, unsupported live ERP actions, or any production mutation path outside the owning specs. QR and BYO panels remain disabled in production unless their owning specs, generated clients, route/action flags, audit policy, and production gates explicitly pass.

Stages:

1. Build route shell with mock data and no production tenant access.
2. Add Storybook, Playwright, axe, permission, support/admin predicate, R-016, scrubber, and observability fixtures.
3. Enable sandbox mode in staging with seeded tenant and fake domain APIs.
4. Replace fakes one queue at a time after owning spec contract tests pass.
5. Enable read-only console for one internal staff cohort after flags/routes/audit are registered and dashboards exist.
6. Enable one production route at a time, read-only first.
7. Enable support-case and platform-investigation mode only after full read-audit and runbook gates pass.
8. Enable R-016 preference writes only after V2-011 contract tests, audit tests, rollback tests, and dashboard gates pass.
9. Enable production actions only during staffed operating hours after support/refund/stock authority and step-up thresholds are signed off.
10. Expand by route and outlet, not by all-console toggle.

Per-stage smoke criteria:

- Route flag smoke: target route loads for allowed actor and shows feature-disabled state for denied actor.
- API smoke: route uses generated `/v1/operator/*` client and returns V2-004 envelope.
- Auth smoke: customer, picker, rider, wrong outlet, support unlinked object, and expired investigation are denied without existence leak.
- Mock isolation smoke: production data mode rejects any mock fixture ID, sandbox adapter marker, fake command handler, or fixture-only enum.
- Audit smoke: one read and one denied access produce V2-052 audit rows before data is returned.
- Observability smoke: route load, disabled action, permission denial, and R-016 update attempt appear on the required dashboards.
- Rollback smoke: disabling the affected route/action flag removes the route/action and preserves audit, support, export, saved-view, and preference history visibility.

### Production Gate Evidence File

Path: `specs/operator_dashboard_remaining_gates.md`.

Owner: Release Management owns the file format and verifier. Each gate row has a named product, engineering, security, support, or finance owner.

Required schema:

| Field | Requirement |
|---|---|
| `gate_key` | Stable enum matching a flag, dependency, or blocked decision. |
| `owner` | Accountable team or named release role. |
| `required_evidence` | Immutable CI run, approval record, runbook, dashboard link, audit query, contract-test result, or staffing schedule. |
| `status` | One of `blocked`, `pending`, `pass`, `expired`, or `rejected`. Only `pass` can satisfy production enablement. |
| `evidence_ref` | Immutable URI plus SHA-256 hash, or `none` while blocked. |
| `approved_by` | Eligible approver distinct from producer, or `none` while blocked. |
| `approved_at` | UTC timestamp, or `none` while blocked. |
| `expires_at` | UTC timestamp, or `none` while blocked; production verifier rejects expired rows. |
| `route_action_flags` | Exact route/action flags gated by this row. |
| `failure_mode` | Deterministic blocked behavior when the gate is missing, failed, or expired. |

Required gate keys:

- `domain_command_contracts`
- `production_route_action_flags`
- `operator_permissions_and_scope_tests`
- `production_support_staffing`
- `refund_stock_authority`
- `step_up_two_person_thresholds`
- `freshdesk_fallback_runbook`
- `audit_case_scope`
- `observability_dashboards_runbooks`
- `production_smoke_mock_isolation`
- `rollback_route_action_flags`

Deterministic verifier requirements:

- Input is only `specs/operator_dashboard_remaining_gates.md`, the registered route/action flags, and immutable CI/audit evidence references.
- Output is `pass` only when every required gate key exists once, status is `pass`, evidence is not expired, verifier can resolve evidence references, and no production flag is enabled without matching pass evidence.
- Missing file, duplicate gate key, expired evidence, `waived` status, unresolved evidence, unknown production flag, or failed smoke test returns `blocked`.
- The verifier emits a signed release record with build SHA, gate file hash, flag snapshot hash, approver, timestamp, and failed gate list.

Rollback:

- Disable affected route/action flag first.
- Keep read-only route access for in-flight data unless unsafe.
- Do not delete saved views, command logs, audit events, support handoffs, notification preference history, or export jobs.
- Pending domain commands remain under owning spec recovery rules.
- R-016 rollback disables `operator_console_notification_preferences_update_enabled` and displays the last confirmed preference version from V2-011.
- If realtime is unstable, force polling fallback before disabling all routes.
- Record rollback reason, actor, time, affected flags, gate file hash, and smoke result in audit.

Support operations:

- Store Operations must publish staffed operating hours, escalation roster, refund authority, stock correction authority, and closure process before production actions.
- Support Operations must publish Freshdesk availability or internal-queue fallback, support-case assignment rules, SLA handling, and provider outage runbook before external provider sync.
- Security must approve support/admin full-read-audit queries and investigation expiry behavior before support-case or platform-investigation production data.
- Finance and Security must approve step-up and two-person thresholds before money or inventory-affecting actions.

## BLOCKED DECISIONS

These decisions are unknowable from the assigned packet and target spec. They intentionally block production data mode and live mutations. Mock/sandbox route-state implementation can proceed only if the shared release process permits it, and it must keep production flags disabled.

| ID | Owner | Required Decision | Engineering Gate | Current Required Behavior |
|---|---|---|---|---|
| BD-001 | Store Operations + V2-023 owner | Staffed operating hours, support staffing schedule, escalation roster, refund authority, and stock correction authority. | `production_support_staffing` and `refund_stock_authority` must pass in `specs/operator_dashboard_remaining_gates.md`. | Production actions disabled outside mock/sandbox. |
| BD-002 | Finance + Security + V2-026 owner | Step-up and two-person approval thresholds for refunds, cancellations after pick, return/RTO approvals, settlement export, and stock corrections. | `step_up_two_person_thresholds` must pass in `specs/operator_dashboard_remaining_gates.md`. | Money/inventory actions disabled or read-only. |
| BD-003 | Support Operations + V2-042 owner | Freshdesk availability decision, processor constraints, duplicate-ticket policy, and internal-queue fallback runbook. | `freshdesk_fallback_runbook` must pass in `specs/operator_dashboard_remaining_gates.md`. | External provider sync disabled; internal handoff may be saved only when V2-042 allows it. |
| BD-004 | Release Management + Foundation spec owners | Shared final go/no-go for foundation APIs, auth, flags, events, audit, generated clients, and production approvals. | `domain_command_contracts`, `production_route_action_flags`, and `operator_permissions_and_scope_tests` must pass in `specs/operator_dashboard_remaining_gates.md`; global shared contract must no longer mark V2-013 as engineering-blocked. | Production data mode disabled. |
| BD-005 | Store Operations + Product | Explicit override, if any, to pilot assumptions: single outlet, no COD, first-party riders, owner uses this console, English and Malayalam, cold-chain actions hidden. | Any changed assumption requires a reviewed update to both V2-013 and `specs/operator_dashboard_remaining_gates.md` so the required gate-key contract remains exact. | Default pilot assumptions apply. |

## AI Usage

No AI feature is defined in V2-013. The console must not call an LLM, embedding service, RAG index, or AI tool under this spec. Any future AI assistant, summarizer, triage, or recommendation feature requires a separate spec that defines AI task type, source of truth, permission boundary, eval plan, failure/refusal behavior, audit logs, and LLM security controls.

## Definition Of Done

Mock/sandbox route-shell done means:

- R-001 through R-016 have route registry entries, capabilities, flags, fixtures, and tests.
- Every route has loading, empty, filtered empty, denied, stale, feature disabled, action pending, error, conflict, and recovery states as applicable.
- R-016 has complete read/write contracts, object predicates, audit events, analytics, rollback behavior, and tests.
- Support-case and platform-investigation access modes are implemented with object predicates and full read audit.
- Permission, visual, accessibility, idempotency, realtime, support scrubber, notification preference, production-gate verifier, mock-isolation, observability, and rollback tests pass.
- Observability metrics, logs, spans, dashboards, alerts, and runbook entries exist for the mock/sandbox and read-only stages.
- Production route/action flags remain disabled until every gate in `specs/operator_dashboard_remaining_gates.md` is satisfied with evidence and all BLOCKED DECISIONS are resolved.

Production done is explicitly out of scope while any blocked decision remains unresolved.
