spec_id: V2-005
title: V2-005: Storefront API Realtime WebSocket Shim - Resolved Contract
contract_status: Minimum Implementation Contract After Repair - Production Gates Blocked
production_enablement_status: Blocked - Disabled by Default Until Explicit Production Gates Pass
source_v2_spec: specs_v2/V2-005-storefront-api-websocket-shim.md
worker_source: blocked_unblock_work/V2-005
generated_at: 2026-06-13

# V2-005: Storefront API Realtime WebSocket Shim - Resolved Contract

## Status

Contract status: `minimum_implementation_contract_after_repair_production_gates_blocked`.

Production enablement status: `blocked_disabled_by_default_pending_rollout_gates`.

V2-005 is a disabled-by-default implementation contract for the server-side realtime transport, event projection, auth refresh, revocation, channel authorization, REST backfill, observability, and contract tests. It is not production-ready. Production traffic remains blocked behind the flags and production gate artifacts in this spec until client, push, smoke, dashboard, alert, approval, and rollback evidence pass.

No traffic-bearing realtime flag may be enabled in production until every production gate in this spec is satisfied and recorded. If any gate evidence is missing, the engineering gate is failed closed and the feature remains disabled.

## Owner

Realtime platform owner.

Required reviewers:

- Identity/Security owner for token validation, session lifecycle, refresh rotation, revocation, and force logout.
- API platform owner for V2-004 route metadata, problem envelopes, RLS, tenant context, and generated client behavior.
- Mobile platform owner for V2-050 compatibility fields consumed by mobile clients.
- Event platform owner for V2-051 consumer registration and schema validation.
- SRE/QA owner for Redis, Socket.io adapter, load, chaos, dashboards, alerts, and rollback drills.

## Summary

V2-005 defines the Storefront API realtime transport contract for authenticated Socket.io sessions on `/ws`, in-band auth refresh, force logout, tenant-scoped channel authorization, event projection from the V2-051 outbox, at-least-once delivery, REST backfill, polling fallback, rate limits, observability, tests, and rollout controls.

The transport is a compatibility shim and delivery surface. It is not the domain source of truth and does not own order, rider, picker, payment, substitution, support, or notification state machines. Domain specs publish registered V2-051 events; V2-005 consumes those events, authorizes recipients, stores local delivery metadata, and emits sanitized realtime frames.

## Problem

The prior V2-005 hardening text was feature-specific but remained classified as blocked because it asked other specs to confirm exact handshake, auth, revocation, version, event, push, and flag details and omitted several local contracts. This repaired version defines the local V2-005 contracts for sequence allocation, server frames, support case context, rate limits, flags, revocation reconciliation, backfill limits, analytics, and rollout evidence.

The production risks this spec prevents are:

- Bearer tokens leaking through WebSocket query strings.
- Long-lived sockets surviving session revocation, refresh-token reuse, tenant membership removal, or force logout.
- Clients subscribing to objects by guessing channel names.
- Tenant context bypass in WebSocket handlers.
- Mobile/web client version skew accepting protected realtime traffic after V2-050 would reject HTTP traffic.
- Unregistered or PII-heavy outbox events being forwarded to clients.
- Reconnect or push gaps causing stale client state without deterministic backfill.

## Goals

- Provide one implementable Storefront API realtime contract for customer, operator, picker, rider, owner, support, and platform-admin surfaces.
- Use V2-004 request IDs, tenant context, RLS, problem error taxonomy, rate limits, object authorization, and route metadata.
- Use the approved auth boundary: Kratos owns session continuation, session/refresh lifecycle, rotation, and reuse detection; V2-026 owns ZapnaAuthAdapter outputs, protected-action/step-up decisions, device/risk/capability context, safe adapter references, and revocation decisions without duplicating auth algorithms.
- Use V2-050 app/runtime/API-client compatibility decisions for WebSocket handshakes and REST backfill.
- Use V2-051 event identity, consumer contracts, PII classification, idempotency, and replay rules.
- Keep production enablement disabled by default until consumers and push strategy are ready.
- Guarantee deterministic recovery through REST backfill and domain snapshots even when realtime delivery is unavailable.

## Non-Goals

- Choosing direct FCM/APNs versus Expo Push Service. V2-011 owns provider selection and visible notification copy.
- Defining domain payload bodies or state transitions.
- Defining ONDC/Beckn realtime behavior.
- Allowing WebSocket messages to mutate domain state.
- Allowing cross-tenant multiplexing on a single socket.
- Allowing auth, revocation, tenant isolation, or force logout to be bypassed by ordinary feature flags.

## Users and Personas

- Customer app user viewing active order status.
- Store operator, owner, or support agent viewing a live order queue.
- Picker app user receiving assignment and picking-state hints.
- Rider app user receiving assignment and delivery-state hints.
- Platform support/admin user revoking sessions or triaging realtime incidents.
- System realtime dispatcher consuming V2-051 outbox deliveries.
- QA/SRE validating multi-instance force logout, reconnect, backfill, and rollback.

## Assumptions

- V2-004 provides Storefront API middleware, request IDs, stable problem responses, tenant context, RLS requirements, `withTenant(tenant_id, fn)`, rate-limit policy, and route metadata.
- Kratos owns session continuation, session/refresh lifecycle, refresh-token rotation, and reuse detection behind the approved auth boundary.
- V2-026 provides ZapnaAuthAdapter access-token verification output, safe adapter session references, device binding, risk/capability context, protected-action and step-up decisions, and revocation decisions/events. It does not own token issuance, refresh rotation, or durable session/refresh authority.
- V2-050 provides `/v1/_meta/version-policy`, mobile compatibility decision service, force-upgrade behavior, and generated TypeScript client compatibility policy.
- V2-051 provides registered event schemas, outbox envelope, consumer contracts, field-level PII classification, replay rules, and delivery idempotency.
- V2-048 provides feature flag evaluation. V2-005 defines required realtime flags here because the shared registry has not yet been edited.
- V2-011 owns notification provider dispatch. V2-005 writes provider-neutral resume intents only.

## Dependencies

| Spec | Contract consumed by V2-005 | Readiness impact |
|---|---|---|
| V2-004 | `/v1` route metadata, `Authorization`, `X-Request-ID`, problem envelope, `withTenant`, RLS, audit, object-auth, rate-limit patterns. | Required for implementation; readiness not re-verified in this worker scope. |
| V2-026 | ZapnaAuthAdapter verification output, safe adapter session references, device/risk/capability context, step-up and protected-action decisions, revocation decisions/events, `auth.session.revoke_any`. Kratos remains the session/refresh lifecycle authority behind the adapter. | Required for implementation; readiness not re-verified in this worker scope. |
| V2-048 | Flag evaluator, audit, emergency disable, cache, SDK behavior. | Required before production rollout; registry evidence is a production gate. |
| V2-050 | Version-policy fields, compatibility decisions, HTTP 426 problem body, generated TypeScript client policy, EAS runtime/channel rules. | Required for implementation; readiness not re-verified in this worker scope. |
| V2-051 | Outbox envelope, `(event_type, schema_version)`, consumer contracts, PII classes, idempotent delivery, DLQ and replay rules. | Required for implementation; operational event registration is a production gate. |
| V2-011 | Provider dispatch for `realtime_resume` intents. | Production gate for push dispatch only; not a V2-005 implementation blocker. |
| V2-010, V2-013, V2-015, V2-016 | Client consumption of `/ws`, backfill, cursors, stale states, and query invalidation. | Production rollout gates, not server implementation blockers. |
| V2-023 | Launch readiness smoke, support staffing, rollout and rollback evidence. | Pilot enablement gate. |

## User Journeys

1. Customer app opens an active order. The app fetches V2-050 version policy, restores auth through the shared secure auth adapter, connects to `/ws`, subscribes to `orders.customer.<order_id>`, receives event projections, and refetches the authorized order snapshot before rendering protected details.
2. Operator web opens live orders. The web client connects with a bearer token, sends `client_surface=operator_web`, passes compatibility/web-build checks, and auto-subscribes to `tenant.<tenant_id>.orders` only when `orders.live.read` and tenant membership checks pass.
3. Picker or rider app starts a shift. The app subscribes to `picker.<user_id>.assignments` or `rider.<user_id>.assignments`; events are hints and the app backfills before trusting cached state after reconnect.
4. A socket needs token refresh. The client sends `auth.refresh`; V2-005 calls the approved auth boundary through ZapnaAuthAdapter, which delegates continuation, rotation, and reuse detection to Kratos, then maps the boundary outcome to `auth.refreshed`, `auth.failed`, or close code `4001`.
5. Admin revokes a session. The approved auth boundary records the Kratos-backed revocation; V2-026 publishes safe revocation events and `auth:v2:force_logout`; each Storefront API instance disconnects matching sockets and stops processing further frames.
6. Realtime dispatch is disabled. Domain outbox publication continues through V2-051; V2-005 may shadow-write delivery logs but emits no client frames. HTTP snapshots and `/v1/realtime/events` remain the recovery path when enabled.

## Functional Requirements

- RT-001: Mount Socket.io namespace `/ws` on the Storefront API origin over TLS in non-local environments.
- RT-002: Production clients must send access tokens only through the Socket.io `auth` payload or `Authorization: Bearer` header. Query-string bearer tokens are rejected outside local test harnesses.
- RT-002a: A production handshake with both Socket.io `auth.access_token` and an `Authorization: Bearer` header is rejected even when the tokens match. The rejection uses `auth.dual_token_source`, records a redacted security audit event, and does not attempt token precedence.
- RT-003: Accept only ordinary access-token verification results from ZapnaAuthAdapter/V2-026 with audiences `customer`, `operator`, `picker`, `rider`, `owner`, or `platform`. Reject `step_up` and refresh-token audiences in the handshake.
- RT-004: The access-token verifier result must include `actor_id`, `actor_type`, `audience`, `adapter_session_ref`, `kratos_session_ref_hash`, `device_binding_id`, `jti_hash`, `expires_at`, `tenant_memberships`, `capability_version`, and the risk/capability context needed for protected-action decisions. V2-005 stores no raw Kratos token or session identifiers.
- RT-005: Select exactly one active tenant per socket. If `tenant_id` is omitted and the actor has exactly one active tenant membership, select it. If multiple memberships exist, reject with `tenant.context_ambiguous`.
- RT-006: Run the V2-050 compatibility decision before accepting protected sockets when mobile compatibility fields are present.
- RT-007: Persist one `realtime_ws_session` row per accepted socket and update it on disconnect, refresh, forced logout, protocol violation, and server restart cleanup.
- RT-008: Subscribe every accepted socket to internal revocation and force-logout channels before sending `connection.accepted`.
- RT-009: Before every application frame, read V2-005 Redis revocation keys for JTI, adapter session reference, Kratos session reference hash, device, actor, and tenant membership. Redis unavailable for this check fails closed.
- RT-010: `auth.refresh` must call the approved auth boundary through ZapnaAuthAdapter/Kratos. V2-005 must not implement independent token rotation, reuse detection, or session/refresh state transitions, and must not store raw Kratos tokens or session ids.
- RT-011: Server-side token expiry timer closes sockets with code `4002` after a 60-second grace window.
- RT-012: Channel subscription authorization must evaluate actor type, tenant, capability, object predicate, assignment, and current object state inside V2-004 tenant context.
- RT-013: WebSocket handlers must not directly query tenant tables outside `withTenant(tenant_id, fn)`.
- RT-014: The realtime dispatcher consumes only V2-051 registered `(event_type, schema_version)` pairs through consumer contract `storefront-api.realtime-dispatcher`.
- RT-015: Outgoing frames are at-least-once, dedupeable by `(tenant_id, channel_key, event_id)`, and ordered by `channel_sequence` allocated by the V2-005 Postgres sequence transaction within `(tenant_id, channel_key)`.
- RT-016: Maintain `GET /v1/realtime/events` for authorized cursor backfill.
- RT-017: Create provider-neutral `realtime_resume` intents when configured, but dispatch to push providers only after V2-011 production gates.
- RT-018: Enforce connect, refresh, subscribe, ack, backfill, unauthorized subscribe, and protocol-violation rate limits.
- RT-019: Emit metrics, logs, traces, dashboards, alerts, and audit events before any production traffic flag is enabled.
- RT-020: Traffic-bearing flags default false. Rollback disables connection, dispatch, or channel-group flags and preserves durable evidence.

## Non-Functional Requirements

- Successful handshake p95 <= 250 ms excluding external auth/provider calls.
- `auth.refresh` p95 <= 400 ms when Redis and Postgres are healthy.
- Event publish-to-socket p95 <= 2 seconds for active foreground subscribers under pilot load.
- Force logout publish-to-disconnect p95 <= 2 seconds and p99 <= 5 seconds for active sockets.
- REST backfill p95 <= 500 ms for default or requested pages up to 100 events and response body <= 1 MB.
- Realtime projection payload size <= 8 KB. Larger data must be fetched by authorized REST snapshot routes.
- Auth, tenant isolation, revocation, permission, PII policy, and audit failures fail closed.
- Logs, metrics, traces, client-visible errors, and crash reports must not contain raw bearer tokens, refresh tokens, OTPs, phone numbers, addresses, exact coordinates, payment instruments, raw IPs, private keys, provider secrets, or raw outbox payloads.

## Domain Invariants

- WebSocket events are invalidation and resume hints, not source-of-truth state.
- Every socket has exactly one selected tenant context.
- A channel string is never sufficient authorization.
- Force logout and revocation outrank availability.
- Refresh boundary outcomes that change actor, adapter session reference, Kratos session reference hash, device binding, selected tenant, audience, or capability context invalidate the socket.
- V2-051 `event_id` is the durable event identity. V2-005 `channel_sequence` is local delivery ordering metadata.
- V2-005 Postgres is the only source of truth for `channel_sequence`; Redis, Socket.io adapters, and in-memory counters are never sequence allocators.
- Cross-channel ordering is not guaranteed.
- Realtime payload projections may include only fields allowed by V2-051 PII classification and the channel authorizer.
- Provider-neutral resume intents are not correctness storage. Correctness comes from V2-051 outbox, V2-005 delivery log, REST backfill, and authoritative domain snapshots.

## Source of Truth and State Changes

| State or decision | Source of truth | Read path | Write path | Audit and support visibility | Rollback behavior |
|---|---|---|---|---|---|
| Auth/session/device/revocation state | Kratos is the session/refresh lifecycle authority. V2-026 owns ZapnaAuthAdapter outputs, protected-action/step-up decisions, device/risk/capability context, safe adapter references, and revocation decisions/events. Redis keys are cache/projection only. | Handshake, `auth.refresh`, revocation adapter, backfill auth middleware. | Approved auth boundary/Kratos flow only; V2-005 never mutates auth state and only maps boundary outcomes to WebSocket frames. | Redacted `realtime.auth.*` logs with request id, hashed actor/adapter-session/device, reason code. | If the auth boundary, Kratos proof, or Redis proof is unavailable, fail closed and keep traffic flags disabled. |
| Selected tenant for a socket | ZapnaAuthAdapter tenant memberships plus V2-004 tenant context. | Handshake tenant resolver and per-frame revocation checks. | One `realtime_ws_session` row per accepted socket. | Support can inspect selected tenant and denial reason, not raw token or payload. | Disable connect/channel flags; existing sockets close if membership becomes invalid. |
| Channel authorization | V2-004 object authorization and domain object predicates. | Subscribe and backfill re-run authorization at request time. | `realtime_subscription` records the authorized channel and snapshot hash. | `realtime.subscription.changed` event and structured logs. | Disable channel-group flags; subscriptions become denied/revoked without deleting evidence. |
| Event identity and payload validity | V2-051 outbox, schema registry, consumer contract, and PII classification. | `realtime_outbox_dispatcher` lease. | V2-005 writes only sanitized projections to `realtime_event_delivery_log`. | Projection rejects and PII rejects are visible in dashboards and DLQ logs. | Disable dispatch while retaining delivery log and backfill evidence. |
| Channel ordering | `realtime_channel_sequence` plus `realtime_event_delivery_log` in Postgres. | Backfill ordered by `channel_sequence`; emit uses committed log rows. | Single transaction described in `Channel Sequence Allocation`. | Sequence conflicts and duplicate replays emit operational metrics. | No sequence rollback; retry or dead-letter preserves prior committed order. |
| Resume hints | `realtime_resume_hint` rows. | Resume enqueuer and V2-011 handoff. | V2-005 writes provider-neutral intents only. | Support sees state/reason without notification copy or PII. | Disable `realtime.resume_hints.enqueue.enabled`; correctness remains HTTP snapshot/backfill. |

## Data Model

### `realtime_ws_session`

| Field | Requirement |
|---|---|
| `session_id` | UUID primary key for realtime session, distinct from adapter auth references and raw Kratos session ids. |
| `adapter_session_ref` | Opaque safe session reference returned by ZapnaAuthAdapter for equality and revocation matching; not a raw Kratos session id. |
| `kratos_session_ref_hash` | HMAC/hash of the approved Kratos session reference when the boundary returns one; raw Kratos ids are not stored. |
| `socket_id` | Socket.io socket id, unique while connected. |
| `tenant_id` | Selected tenant; required after accept. |
| `actor_id`, `actor_type`, `audience` | From verified ZapnaAuthAdapter/V2-026 access-token result. |
| `client_surface` | One of `customer_app`, `operator_web`, `admin_web`, `picker_app`, `rider_app`, `owner_web`, `support_web`. |
| `device_binding_id` | ZapnaAuthAdapter/V2-026 device binding id when present. |
| `jti_hash` | HMAC/hash of access-token JTI; raw JTI is not stored. |
| `access_expires_at` | Server time derived from verified token. |
| `capability_version` | Opaque version from auth/capability snapshot. |
| `native_version`, `build_number`, `runtime_version`, `update_channel`, `api_client_version`, `install_id`, `web_build_id` | Version metadata from handshake; raw install id is opaque only. |
| `compatibility_decision` | Last V2-050 decision used for accept. |
| `status` | `connecting`, `connected`, `refresh_pending`, `force_logout_pending`, `disconnected`, `expired`, `rejected`. |
| `connected_at`, `last_seen_at`, `disconnected_at` | Server timestamps. |
| `close_code`, `close_reason` | Stable close information. |
| `ip_hash`, `user_agent_hash` | Safe telemetry only. |

Retention: keep detailed rows for 30 days, then aggregate into `realtime_ws_session_daily_aggregate` or anonymize unless an incident hold is opened by the Security/Privacy owner. Incident holds must include `hold_id`, owner, reason, affected time range, expiry date, and approval ticket; expired holds are released by `realtime_retention_cleanup`.

Daily aggregate schema after detailed retention:

| Field | Requirement |
|---|---|
| `aggregate_date` | UTC date bucket. |
| `surface`, `actor_type`, `close_reason_code` | Low-cardinality dimensions only; no tenant, user, device, IP, order, or raw channel identifiers. |
| `connection_count`, `auth_refresh_count`, `force_logout_count` | Counts only. |
| `connection_duration_ms_p50`, `connection_duration_ms_p95` | Aggregated duration percentiles. |
| `stale_state_dwell_ms_p95`, `fallback_recovery_success_count`, `snapshot_required_count` | User freshness and fallback recovery counters. |
| `created_at` | Aggregate creation timestamp. |

### `realtime_subscription`

| Field | Requirement |
|---|---|
| `subscription_id` | UUID primary key. |
| `session_id` | References `realtime_ws_session.session_id`. |
| `tenant_id` | Must match selected socket tenant. |
| `channel_key`, `channel_type`, `resource_id` | Authorized channel identity. |
| `authorization_snapshot_hash` | Hash of actor, capability, object predicate, and relevant state version. |
| `status` | `active`, `unsubscribed`, `revoked`, `session_closed`. |
| `last_sent_sequence`, `last_ack_sequence` | Monotonic per channel. |
| `subscribed_at`, `unsubscribed_at` | Server timestamps. |

Constraint: unique active `(session_id, channel_key)`.

### `realtime_channel_sequence`

This table is the authoritative sequence allocator for V2-005.

| Field | Requirement |
|---|---|
| `tenant_id`, `channel_key` | Composite primary key and allocation scope. |
| `channel_type` | Normalized channel type used for flag and metrics mapping. |
| `next_sequence` | Next sequence to allocate; starts at `1` for each `(tenant_id, channel_key)`. |
| `last_event_id` | Last event id successfully allocated for the channel, nullable. |
| `updated_at` | Server timestamp from the committing transaction. |

Indexes and constraints:

- Primary key: `(tenant_id, channel_key)`.
- Foreign/reference integrity: every committed `realtime_event_delivery_log` row must have a matching `realtime_channel_sequence` row.
- `next_sequence` must be greater than `0`.

### `realtime_event_delivery_log`

| Field | Requirement |
|---|---|
| `event_id` | V2-051 durable event id. |
| `tenant_id` | Required and RLS-scoped. |
| `event_type`, `schema_version` | V2-051 event identity. |
| `aggregate_type`, `aggregate_id` | Copied from V2-051 outbox event. |
| `partition_key`, `partition_sequence` | Copied from V2-051 outbox event. |
| `channel_key`, `channel_type`, `channel_sequence` | Local realtime delivery identity; unique `(tenant_id, channel_key, channel_sequence)`. |
| `payload_projection` | Sanitized client-facing projection, not raw outbox payload. |
| `payload_visibility` | `reference_only`, `customer_summary`, or `staff_operational_summary`. |
| `payload_hash`, `schema_hash` | Copied or derived for validation. |
| `occurred_at`, `published_at`, `projected_at` | Server timestamps. |
| `trace_id` | Correlation trace id. |
| `status` | `shadow_written`, `emitted`, `skipped_no_subscriber`, `rejected`, `dead_lettered`. |

Indexes and constraints:

- Unique `(tenant_id, channel_key, event_id)` for idempotent replay of the same V2-051 event to the same channel.
- Unique `(tenant_id, channel_key, channel_sequence)` for ordered backfill.
- Index `(tenant_id, channel_key, channel_sequence ASC)` for `/v1/realtime/events`.
- Index `(tenant_id, event_id)` for duplicate replay and incident lookup.
- A replay with the same `(tenant_id, channel_key, event_id)` and the same `payload_hash` returns the existing row and does not allocate a new sequence.
- A replay with the same `(tenant_id, channel_key, event_id)` but a different `payload_hash`, `schema_hash`, `event_type`, or `schema_version` is rejected, dead-lettered, and alerts as projection drift.

Retention: hot backfill for 7 days. Longer event retention belongs to V2-051/V2-052.

### `realtime_delivery_ack`

| Field | Requirement |
|---|---|
| `tenant_id`, `channel_key`, `event_id` | Ack identity. |
| `actor_id`, `device_binding_id`, `session_id` | Acking actor/device/session. |
| `channel_sequence` | Acked local sequence. |
| `acked_at` | Server timestamp. |
| `ack_source` | `websocket`, `backfill`, or `test_fixture`. |

Constraint: idempotent unique `(event_id, actor_id, device_binding_id)`.

### `realtime_resume_hint`

| Field | Requirement |
|---|---|
| `hint_id` | UUID primary key. |
| `tenant_id`, `actor_id`, `device_binding_id` | Recipient scope. |
| `channel_key`, `event_id`, `channel_sequence` | Resume target. |
| `aggregate_type`, `aggregate_id` | Domain reference. |
| `reason` | `missed_event`, `background`, `no_active_socket`, or `stale_ack`. |
| `provider_payload` | Provider-neutral JSON with no notification copy and no raw PII. |
| `state` | `queued`, `blocked_by_flag`, `handed_to_notifications`, `cancelled`, `expired`. |
| `created_at`, `expires_at` | Server timestamps. |

Dispatch to providers is disabled until V2-011 accepts production strategy.

## Channel Sequence Allocation

Producer: `realtime_outbox_dispatcher`. Consumer: active WebSocket sessions and `GET /v1/realtime/events`. Owner: Realtime platform owner. Privacy: only sanitized `payload_projection` is stored; raw V2-051 payloads are never persisted in V2-005 tables.

Allocation transaction for each projected `(event_id, tenant_id, channel_key)`:

1. Lease a committed V2-051 outbox delivery for consumer `storefront-api.realtime-dispatcher`.
2. Resolve target channels and authorize projection using the current channel authorizer. Rejected channels write a `rejected` delivery result without allocating a sequence.
3. Begin a Postgres transaction at `READ COMMITTED` or stricter isolation.
4. Try to insert the `(tenant_id, channel_key)` row in `realtime_channel_sequence` with `next_sequence=1`; ignore conflict.
5. Lock the sequence row with `SELECT ... FOR UPDATE`.
6. Check `realtime_event_delivery_log` for existing `(tenant_id, channel_key, event_id)`.
7. If an identical replay exists, return the existing `channel_sequence` and update only safe delivery status fields.
8. If no replay exists, allocate `channel_sequence = next_sequence`, increment `next_sequence` by `1`, and insert `realtime_event_delivery_log`.
9. Commit the transaction before emitting to Socket.io or making the row visible to backfill.
10. Emit only committed rows. A socket emit failure never rolls back the sequence or delivery log.

Multi-instance concurrency guarantees:

- Postgres row locking on `realtime_channel_sequence` is the only allocator. Redis adapter ordering, process memory, and V2-051 partition ordering are not used as sequence sources.
- Concurrent dispatchers targeting the same `(tenant_id, channel_key)` serialize on the locked sequence row.
- Dispatchers targeting different channels may allocate independently; cross-channel ordering is intentionally undefined.
- Unique constraints catch any duplicate allocation; the dispatcher retries allocation once on serialization or unique-conflict errors and then dead-letters with `reason_code=realtime.sequence_conflict`.
- Backfill returns committed rows ordered by `channel_sequence ASC`; clients dedupe by `event_id` and treat gaps as `snapshot_required=true`.

## API Contract

### WebSocket Namespace

Namespace: `/ws`

Transport: Socket.io over TLS outside local development.

Token source rules:

- Production handshakes must present exactly one bearer token source: Socket.io `auth.access_token` or `Authorization: Bearer`.
- Query-string bearer tokens are always rejected outside local test harnesses.
- Dual token sources are rejected with `auth.dual_token_source`, even if values match, to keep audit and precedence deterministic.
- Token values, token hashes, and refresh tokens are never logged in problem details, WebSocket frames other than `auth.refreshed`, metrics, traces, crash reports, or delivery logs.

Handshake auth payload:

```json
{
  "access_token": "<jwt>",
  "tenant_id": "<uuid optional when exactly one active membership exists>",
  "client_instance_id": "<uuid>",
  "device_binding_id": "<uuid from V2-026 when available>",
  "client_surface": "customer_app|operator_web|admin_web|picker_app|rider_app|owner_web|support_web",
  "app": "customer|picker|rider|null",
  "platform": "android|ios|web",
  "native_version": "2.7.1",
  "build_number": "207010",
  "runtime_version": "2.7.0",
  "update_channel": "production",
  "api_client_version": "1.14.2",
  "install_id": "<server-issued opaque install id>",
  "web_build_id": "<web build id when platform=web>",
  "last_seen": [
    { "channel": "orders.customer.<order_id>", "sequence": 1042 }
  ],
  "save_data": false
}
```

`save_data` behavior:

- Default is `false`.
- When `true`, V2-005 still performs the same auth, revocation, ordering, ack, and backfill work, but outgoing event frames for that socket use `delivery_mode=reference_only` and omit optional summary fields from `payload`.
- `save_data=true` does not disable force logout notices, rate limits, support audits, revocation checks, or required backfill. It is an advisory bandwidth mode, not a permission or freshness mode.

Accept frame:

```json
{
  "type": "connection.accepted",
  "request_id": "<uuid>",
  "session_id": "<realtime session uuid>",
  "tenant_id": "<uuid>",
  "server_time": "<iso8601>",
  "access_expires_at": "<iso8601>",
  "capability_version": "<opaque version>",
  "compatibility_decision": "allow|soft_upgrade|deadline_upgrade",
  "heartbeat_interval_ms": 25000,
  "max_background_ms": 300000,
  "resume_required": true,
  "delivery_mode": "normal|reference_only"
}
```

Connect rejection uses a Socket.io connect error with the V2-004 problem envelope fields. Mobile compatibility rejection uses `code=mobile.force_upgrade_required` and `compatibility_decision` from V2-050.

### Server Frame Schema Catalog

All WebSocket DTOs must be committed as AsyncAPI or JSON Schema fixtures before implementation. Every server frame uses this envelope unless the frame is a Socket.io connect error:

| Field | Requirement |
|---|---|
| `type` | Stable frame type. |
| `request_id` | Echoes client `request_id` when responding to a command; server-generated UUID for asynchronous server events. |
| `server_time` | ISO-8601 timestamp. |
| `trace_id` | Correlation id for logs/traces. |
| `code` | Stable reason code for failure frames. |
| `message_key` | Client-localizable key; no raw object identifiers or PII. |
| `retry_after_ms` | Present only when retry is permitted. |

Stable server frame types:

| Frame type | Producer | Consumer | Required payload fields | Error behavior | Privacy |
|---|---|---|---|---|---|
| `connection.accepted` | Storefront API `/ws` namespace | Realtime clients | `session_id`, `tenant_id`, `access_expires_at`, `capability_version`, `compatibility_decision`, `heartbeat_interval_ms`, `max_background_ms`, `resume_required`, `delivery_mode` | Not used for failures; connect failures use V2-004 problem envelope. | No token values. |
| `auth.refreshed` | V2-005 refresh bridge after approved auth boundary renewal | Current socket only | `token_response_id`, `access_token`, `refresh_token`, `expires_at`, `capability_version`, `requires_storage_ack=true` | If secure-storage ack is not received in 10 seconds, close `4001` with `auth.refresh_storage_unconfirmed`. | Tokens appear only in this frame and are redacted everywhere else. |
| `auth.failed` | V2-005 refresh bridge or auth middleware | Current socket only | `code`, `message_key`, optional `retry_after_ms`, optional `close_code` | Closes when `close_code` is present. | No token values or object identifiers. |
| `auth.refresh.stored.ok` | V2-005 refresh bridge | Current socket only | `token_response_id`, `access_expires_at`, `capability_version` | Missing/unknown token response id returns `auth.failed`. | No token values. |
| `subscribe.ok` | Channel authorizer | Requesting socket | `channel`, `channel_type`, `current_sequence`, `snapshot_required` | None. | Channel id may be present only after authorization succeeds. |
| `subscribe.failed` | Channel authorizer | Requesting socket | `channel_type` when derivable, `code`, `message_key`, optional `retry_after_ms` | Never reveals whether a protected object exists; repeated denial may close `4429`. | Avoids resource id echo on unauthorized requests. |
| `unsubscribe.ok` | Subscription manager | Requesting socket | `channel`, `status=unsubscribed`, `last_sent_sequence` | None. | Only for existing authorized or idempotently removed subscription. |
| `unsubscribe.failed` | Subscription manager | Requesting socket | `code`, `message_key`, optional `retry_after_ms` | Malformed/repeated abuse may close `4004` or `4429`. | No object existence leak. |
| `ack.ok` | Ack manager | Requesting socket | `channel`, `event_id`, `sequence`, `ack_status=recorded|duplicate` | None. | Event id is allowed because client already received or backfilled it. |
| `ack.failed` | Ack manager | Requesting socket | `code`, `message_key`, optional `retry_after_ms` | Invalid channel/event pairs do not reveal object existence; repeated invalid ack may close `4004`. | No payload echo. |
| `event` | Realtime dispatcher | Authorized subscribed sockets | Event frame fields in this spec plus `delivery_mode` | Emit failure leaves committed delivery log for backfill. | Payload is sanitized projection only. |
| `force_logout.notice` | Revocation adapter | Matching socket before disconnect when possible | `scope`, `reason_code`, `message_key`, `effective_at`, `close_code=4001` | Socket closes even if notice emit fails. | No admin note, raw case text, or sensitive reason detail. |
| `error` | Protocol/rate-limit middleware | Current socket | `code`, `message_key`, optional `retry_after_ms`, optional `close_code` | Closes when `close_code` is present. | No raw frame payload. |

Auth failure codes:

| Code | Close code | Retry |
|---|---:|---|
| `auth.invalid_token` | `4001` | Sign in again. |
| `auth.expired` | `4002` | Refresh or sign in again. |
| `auth.revoked` | `4001` | Sign in again. |
| `auth.force_logged_out` | `4001` | Sign in again or contact support. |
| `auth.refresh_race_retry` | none | Retry after `retry_after_ms`. |
| `auth.refresh_reuse_detected` | `4001` | Sign in again; security review. |
| `auth.refresh_storage_unconfirmed` | `4001` | Sign in again. |
| `auth.dual_token_source` | connect reject | Send exactly one token source. |

Close codes and client-facing reason taxonomy:

| Code | Reason |
|---|---|
| `4001` | Auth failed or force logout. Clients must use the preceding `auth.failed` or `force_logout.notice.reason_code` to distinguish `force_logged_out`, `refresh_reuse`, `membership_removed`, `tenant_suspended`, and generic auth failure. |
| `4002` | Access token expired without refresh. |
| `4003` | Retryable server transient error. |
| `4004` | Protocol violation or malformed repeated frames. |
| `4005` | Tenant selection required or invalid. |
| `4006` | Background session expired by server policy. |
| `4007` | App/runtime/API-client update required by V2-050 compatibility decision. |
| `4429` | Rate limited. |

### `auth.refresh`

Client frame:

```json
{
  "type": "auth.refresh",
  "request_id": "<uuid>",
  "refresh_token": "<refresh jwt>"
}
```

V2-005 calls the approved auth boundary through ZapnaAuthAdapter. The adapter delegates continuation, rotation, and reuse detection to Kratos and returns only the boundary outcome plus client-bound token material needed for the existing WebSocket frames:

```text
ZapnaAuthAdapter.renewRealtimeSession(refresh_token, expected_actor_id, expected_adapter_session_ref, expected_kratos_session_ref_hash, expected_device_binding_id, request_id, source="websocket")
```

Outcome mapping:

| Auth boundary outcome | WebSocket behavior |
|---|---|
| `RENEWED` | Send `auth.refreshed`, update socket context from safe adapter output, and persist only redacted renewal evidence. |
| `DUPLICATE_CONFIRMED` | Send byte-equivalent `auth.refreshed` only when ZapnaAuthAdapter returns the approved duplicate response for the same boundary request; V2-005 does not replay tokens from local durable state. |
| `RENEWAL_IN_PROGRESS` | Send `auth.failed` with `code=auth.refresh_race_retry` and `retry_after_ms=1000`; do not update local context. |
| `REUSE_DETECTED` | Consume the Kratos-backed reuse decision through the adapter, send `auth.failed` with `code=auth.refresh_reuse_detected`, publish/consume force logout for matching safe session references, and close `4001`. |

Success frame:

```json
{
  "type": "auth.refreshed",
  "request_id": "<uuid>",
  "token_response_id": "<uuid>",
  "access_token": "<new access jwt>",
  "refresh_token": "<new refresh jwt>",
  "expires_at": "<iso8601>",
  "server_time": "<iso8601>",
  "capability_version": "<opaque version>",
  "requires_storage_ack": true
}
```

Secure-storage acknowledgement:

```json
{
  "type": "auth.refresh.stored",
  "request_id": "<uuid>",
  "token_response_id": "<uuid>",
  "stored_at": "<iso8601>"
}
```

Refresh response handling:

- After sending `auth.refreshed`, V2-005 marks the socket `refresh_pending_storage` and processes only `auth.refresh.stored` or `auth.refresh.storage_failed` frames until acknowledgement.
- The client must acknowledge durable secure storage within 10 seconds.
- On valid acknowledgement, V2-005 emits `auth.refresh.stored.ok`, updates local socket context to the new access-token metadata, and resumes application frames.
- On `auth.refresh.storage_failed`, timeout, unknown `token_response_id`, actor/adapter-session/device mismatch, or replay from another socket, V2-005 emits `auth.failed` with `code=auth.refresh_storage_unconfirmed`, closes `4001`, and requires full reauthentication. V2-005 does not replay tokens from local storage or logs.
- `DUPLICATE_CONFIRMED` may return a byte-equivalent response only through ZapnaAuthAdapter for the same actor, adapter session reference, Kratos session reference hash, device, idempotency key, and server request hash. V2-005 adds no independent replay cache and still requires secure-storage acknowledgement.
- `auth.refreshed` and `auth.refresh.stored` fixtures must prove that logs, traces, metrics, error frames, and crash reports redact token values.

### Revocation Adapter

Redis keys read before each application frame:

| Key | Meaning | Match rule |
|---|---|---|
| `auth:v2:jti:{jti_hash}` | Access token JTI revoked. | Match current socket `jti_hash`. |
| `auth:v2:adapter-session:{adapter_session_ref_hash}` | Adapter session reference revoked. | Match current socket adapter session reference hash. |
| `auth:v2:kratos-session:{kratos_session_ref_hash}` | Kratos-backed session reference revoked. | Match current socket Kratos session reference hash. |
| `auth:v2:device:{actor_id}:{device_binding_id}` | Actor device binding revoked. | Match actor and device. |
| `auth:v2:actor:{actor_id}:revoked_after` | Actor all-device revocation cutoff. | Socket `connected_at` or token `iat` before cutoff. |
| `auth:v2:tenant:{tenant_id}:member:{actor_id}:revoked_after` | Tenant membership revocation cutoff. | Socket selected tenant and actor before cutoff. |

Value schema version 1:

```json
{
  "schema_version": 1,
  "scope": "jti|adapter_session|kratos_session|device|all_devices|tenant_membership",
  "actor_id": "<uuid optional>",
  "tenant_id": "<uuid optional>",
  "device_binding_id": "<uuid optional>",
  "adapter_session_ref_hash": "<hash optional>",
  "kratos_session_ref_hash": "<hash optional>",
  "reason": "user_logout|admin_revoked|refresh_reuse|tenant_suspended|membership_removed|risk_locked",
  "revoked_at": "<iso8601>",
  "request_id": "<uuid>"
}
```

Pubsub channel: `auth:v2:force_logout`.

Pubsub payload is the same schema plus `target_realtime_session_id` when a single realtime socket is targeted. Every Storefront API instance must disconnect matching sockets even if clients do not acknowledge the frame.

Redis TTL and reconciliation rules:

| Key scope | TTL rule | Durable reconciliation |
|---|---|---|
| JTI | Until access-token expiry plus 5 minutes, minimum 15 minutes, maximum 24 hours. | Rebuilt from ZapnaAuthAdapter/V2-026 revoked-JTI output during process bootstrap and Redis reconnect. |
| Adapter session reference | 30 days from revocation or adapter-provided expiry, whichever is later. | Rebuilt from ZapnaAuthAdapter/V2-026 revoked-session output for every active realtime socket before accepting new sockets. |
| Kratos session reference | 30 days from revocation or Kratos-provided expiry, whichever is later. | Rebuilt through the approved auth boundary; continuation reuse detection always fails closed if Kratos proof is unavailable. |
| Device binding | 30 days from revocation or device-binding expiry, whichever is later. | Rebuilt from ZapnaAuthAdapter/V2-026 device-binding output. |
| Actor all-devices cutoff | 30 days from cutoff, extended while any active socket for actor exists. | Rebuilt from ZapnaAuthAdapter/V2-026 actor revocation watermark. |
| Tenant membership cutoff | 30 days from cutoff, extended while any active socket for tenant/actor exists. | Rebuilt from ZapnaAuthAdapter/V2-026 membership revocation watermark. |

Bootstrap and Redis-loss behavior:

- A Storefront API instance must run `realtime_revocation_reconciler` before accepting `/ws` connections.
- On process start, Redis reconnect, Redis restart detection, or Redis flush detection, the instance marks revocation state `degraded`, disables new `/ws` accepts locally, emits `force_logout.notice` with `reason_code=revocation_state_unavailable` when possible, and closes existing sockets before processing further application frames.
- The reconciler rebuilds required Redis keys from ZapnaAuthAdapter/Kratos boundary proof for active adapter session references, Kratos session reference hashes, devices, actors, and tenant memberships observed in `realtime_ws_session`.
- If auth boundary proof cannot be read, the instance remains fail-closed for `/ws`; `/v1/realtime/events` may proceed only through normal HTTP auth middleware when ZapnaAuthAdapter/V2-026 can validate the request directly.
- Successful reconciliation emits `realtime.revocation_reconciled` operational evidence with counts by scope and no raw identifiers.

### Subscribe, Unsubscribe, Ack

Subscribe:

```json
{
  "type": "subscribe",
  "request_id": "<uuid>",
  "channel": "orders.customer.<order_id>",
  "since_sequence": 1042,
  "support_context": {
    "case_id": "<uuid required for support/admin case channels>",
    "case_reason": "customer_support|incident_response|fraud_review|legal_request|security_investigation",
    "legal_basis": "customer_request|contracted_support|fraud_prevention|legal_obligation|vital_interest",
    "case_owner_team": "support|trust_and_safety|security|legal",
    "expires_at": "<iso8601>"
  }
}
```

`support_context` is forbidden for ordinary customer, picker, rider, and merchant operator self-service use. It is required when support/admin actors subscribe to `support.<tenant_id>.incidents` or any downstream case/legal-basis channel, and when support/admin actors access a customer/order channel through a case path.

Unsubscribe:

```json
{
  "type": "unsubscribe",
  "request_id": "<uuid>",
  "channel": "orders.customer.<order_id>"
}
```

Ack:

```json
{
  "type": "ack",
  "request_id": "<uuid>",
  "channel": "orders.customer.<order_id>",
  "event_id": "<uuid>",
  "sequence": 1043
}
```

Channel matrix:

| Channel | Subscriber | Tenant source | Object predicate |
|---|---|---|---|
| `orders.customer.<order_id>` | Customer who owns order; support only with valid audited `support_context`. | Selected tenant must match order tenant. | `order.customer_user_id = auth.actor_id`, or support/admin case authorization for the order. |
| `tenant.<tenant_id>.orders` | Operator/owner/support with `orders.live.read`. | Channel tenant must equal selected tenant. | Active membership plus capability; outlet filters enforced by domain route/payload. |
| `picker.<user_id>.assignments` | Picker for self. | Selected tenant. | `auth.actor_id = user_id` and active assignment membership. |
| `rider.<user_id>.assignments` | Rider for self. | Selected tenant. | `auth.actor_id = user_id` and active assignment membership. |
| `support.<tenant_id>.incidents` | Support/admin with explicit incident capability and valid `support_context`. | Selected tenant plus case context. | Capability plus case id, legal basis, non-expired case, and no raw customer PII in projection. |

Unauthorized subscribe returns `permission.denied` without object existence leakage and increments unauthorized-subscribe rate limits.

Support/admin case-context rules:

- Required fields: `case_id`, `case_reason`, `legal_basis`, `case_owner_team`, and `expires_at`.
- `case_id` must reference an open support/security/legal case that is authorized for the selected tenant and actor capability; V2-005 records only the case id and normalized reason fields.
- `expires_at` must be in the future and no more than 24 hours after subscription time unless the Security/Privacy owner has placed an incident hold.
- Denials use `subscribe.failed` with `code=permission.denied` or `support.case_context_required`; they never reveal whether the order, incident, or tenant object exists.
- Accepted support/admin subscriptions write an audit log with `request_id`, `session_id`, `tenant_id`, hashed actor id, `channel_type`, `case_id`, `case_reason`, `legal_basis`, and expiry. Audit logs must not include free-text case notes or raw customer PII.

### Event Frame

```json
{
  "type": "event",
  "event_id": "<v2-051 event uuid>",
  "event_type": "order.state_changed",
  "schema_version": 1,
  "tenant_id": "<uuid>",
  "channel": "orders.customer.<order_id>",
  "channel_type": "order_customer",
  "channel_sequence": 1043,
  "aggregate_type": "order",
  "aggregate_id": "<uuid>",
  "partition_key": "<v2-051 partition key>",
  "partition_sequence": 17,
  "occurred_at": "<iso8601>",
  "published_at": "<iso8601>",
  "payload_visibility": "reference_only|customer_summary|staff_operational_summary",
  "payload": {},
  "trace_id": "<trace id>"
}
```

V2-005-owned event registration requests for future V2-051 source contracts:

| Event type | Schema version | Producer | Consumer | Schema/payload | Error behavior | Owner/privacy |
|---|---:|---|---|---|---|---|
| `realtime.session.connected` | 1 | `/ws` connection accept path. | Observability, support audit. | Session id, selected tenant, actor hash, surface, compatibility decision, request id. | If emit fails, connection may proceed but production gate fails until registration/emit is healthy. | Realtime owner; no raw tokens or PII. |
| `realtime.session.disconnected` | 1 | Disconnect/reaper paths. | Observability, support audit. | Session id, close code, reason code, duration, request id. | Best effort during crash; reaper must backfill missing disconnect rows. | Realtime owner; no raw tokens. |
| `realtime.subscription.changed` | 1 | Subscribe/unsubscribe/revoke paths. | Observability, support audit. | Session id, channel type, status, reason code, support case fields when applicable. | Subscription still follows DB truth if event emit fails; production gate fails. | Realtime and Support owners; no object existence leak on denial. |
| `realtime.force_logout.delivered` | 1 | Revocation adapter. | Security/SRE dashboards. | Scope, reason code, target session id, delivery attempt outcome, latency. | Socket closes even if operational event emit fails; alert records failure. | Identity/Security owner; no admin notes. |
| `realtime.resume_hint.created` | 1 | Resume hint enqueuer. | V2-011 handoff and observability. | Hint id, tenant id, actor hash, device hash, channel type, event id, reason, state. | If event emit fails, hint row remains source of truth. | Realtime and Notifications owners; provider payload has no PII/copy. |

These events are not required for domain event delivery to work; they are observability/audit events. They must be registered and emitting before any production traffic-bearing flag is enabled.

### `GET /v1/realtime/events`

Auth: bearer access token.

Tenant source: V2-004 `jwt_membership` plus channel object lookup.

Support/admin case context for backfill uses headers, not query parameters:

- `X-Support-Case-Id`
- `X-Support-Case-Reason`
- `X-Support-Legal-Basis`
- `X-Support-Case-Owner-Team`
- `X-Support-Case-Expires-At`

These headers are required for support/admin backfill of `support.<tenant_id>.incidents` and downstream case/legal-basis channels. Missing or invalid headers return the V2-004 problem envelope with `code=support.case_context_required` or `permission.denied`.

Query:

- `channel`: required channel key.
- `after_sequence`: optional integer cursor.
- `after_event_id`: optional event id; server resolves to sequence if retained.
- `limit`: default 100, max 100.

Pagination and body-size rules:

- The response body cap is 1 MB including JSON envelope.
- If the requested page would exceed 1 MB, the server returns fewer than `limit` events, sets `has_more=true`, and sets `next_sequence` to the next unread sequence.
- If an individual stored projection would make the page exceed the cap, the event is returned as `payload_visibility=reference_only` with `snapshot_required=true`.
- The 500 ms p95 SLO applies only to pages with `limit <= 100` and final response body `<= 1 MB`.

Response:

```json
{
  "data": {
    "channel": "orders.customer.<order_id>",
    "events": [],
    "next_sequence": 1044,
    "snapshot_required": false,
    "has_more": false
  },
  "meta": {
    "request_id": "<uuid>",
    "served_at": "<iso8601>",
    "api_version": "v1"
  }
}
```

Errors use the V2-004 problem envelope:

- `request.validation_failed` for invalid cursor.
- `auth.missing` or `auth.invalid_token`.
- `tenant.context_ambiguous` or `tenant.scope_mismatch`.
- `permission.denied`.
- `realtime.cursor_expired` with HTTP 410.
- `rate.limit_exceeded`.
- `mobile.force_upgrade_required` with HTTP 426 when V2-050 blocks protected calls.

REST backfill API ownership:

| API | Producer | Consumer | Schema/payload | Error behavior | Ownership/privacy |
|---|---|---|---|---|---|
| `GET /v1/realtime/events` | Storefront API V2-005 route. | Customer, picker, rider, operator, owner, support/admin clients. | OpenAPI 3.1 response with `events`, `next_sequence`, `snapshot_required`, `has_more`, and V2-004 `meta`; event payloads are sanitized projections only. | V2-004 problem envelope with stable codes listed above; no object existence leak on denied channels. | Realtime platform owner; API platform owner for route metadata; no raw tokens/PII/raw payloads. |

## Rate Limits

Owner: API platform owner with Realtime platform owner approval. Source of truth: V2-004 rate-limit storage keyed by hashed actor/adapter-session/device/IP values. Producer: `/ws` middleware and `/v1/realtime/events`. Consumers: realtime clients, SRE dashboards, abuse investigations. Privacy: no raw IP, token, tenant, user, order, or device identifiers in labels or logs.

| Bucket | Applies to | Dimensions | Threshold and window | Reset behavior | Response and close mapping | Audit/escalation |
|---|---|---|---|---|---|---|
| `realtime.ws.connect.actor` | `/ws` connect attempts after token parse. | `actor_id_hash`, `device_binding_id_hash`, `tenant_id_hash`, `client_surface`. | 30 attempts / 1 minute. | Fixed window; reset at `reset_at`. | Socket.io connect error `rate.limit_exceeded`; no socket accepted. | Audit after threshold; P2 alert if >5x baseline. |
| `realtime.ws.connect.ip` | `/ws` connect attempts before token parse. | `ip_hash`, `user_agent_hash`. | 120 attempts / 1 minute. | Fixed window. | Socket.io connect error `rate.limit_exceeded`. | Abuse log only; no raw IP. |
| `realtime.ws.auth_refresh.session` | `auth.refresh`. | `realtime_session_id`, `adapter_session_ref_hash`, `kratos_session_ref_hash`. | 6 attempts / 1 minute and 12 attempts / 5 minutes. | Sliding window; `retry_after_ms` until oldest hit exits window. | `error` frame `rate.limit_exceeded`; close `4429` after second consecutive limited refresh. | Security audit if limited and the auth boundary also reports reuse/risk. |
| `realtime.ws.subscribe.session` | `subscribe`. | `realtime_session_id`, `channel_type`. | 120 attempts / 1 minute. | Fixed window. | `subscribe.failed` `rate.limit_exceeded`; no object existence leak. | P1 alert if denied subscribe also spikes. |
| `realtime.ws.subscribe.unauthorized` | Unauthorized `subscribe`. | `actor_id_hash`, `tenant_id_hash`, `channel_type`. | 10 denials / 5 minutes. | Sliding window. | `subscribe.failed` `permission.denied`; at threshold send `error` `rate.limit_exceeded` and close `4429`. | Security audit and abuse queue entry. |
| `realtime.ws.unsubscribe.session` | `unsubscribe`. | `realtime_session_id`. | 180 attempts / 1 minute. | Fixed window. | `unsubscribe.failed` `rate.limit_exceeded`; close `4429` if repeated. | Operational log. |
| `realtime.ws.ack.session_channel` | `ack`. | `realtime_session_id`, `channel_type`. | 600 acks / 1 minute. | Fixed window. | `ack.failed` `rate.limit_exceeded`; no delivery-log mutation. | P2 alert if sustained >80% for 15 minutes. |
| `realtime.ws.protocol_violation.session` | Malformed frames, unknown `type`, schema violations. | `realtime_session_id`, `client_surface`. | 5 violations / 1 minute. | Sliding window. | `error` `protocol.violation`; close `4004` at threshold. | Audit with redacted frame shape only. |
| `realtime.events.backfill.actor_channel` | `GET /v1/realtime/events`. | `actor_id_hash`, `tenant_id_hash`, `channel_type`. | 60 requests / 1 minute and 300 / 15 minutes. | Sliding window; HTTP `Retry-After`. | V2-004 problem envelope `rate.limit_exceeded`, HTTP 429. | P2 alert if >1% of backfill requests are limited for 15 minutes. |

WebSocket rate-limit error frame:

```json
{
  "type": "error",
  "request_id": "<uuid>",
  "server_time": "<iso8601>",
  "trace_id": "<trace id>",
  "code": "rate.limit_exceeded",
  "message_key": "realtime.rate_limit_exceeded",
  "bucket": "realtime.ws.subscribe.session",
  "retry_after_ms": 30000,
  "reset_at": "<iso8601>",
  "close_code": 4429
}
```

## State Machines

### Realtime Session

| State | Allowed transitions |
|---|---|
| `connecting` | `connected`, `rejected` |
| `connected` | `refresh_pending`, `force_logout_pending`, `disconnected`, `expired` |
| `refresh_pending` | `refresh_pending_storage`, `force_logout_pending`, `disconnected` |
| `refresh_pending_storage` | `connected`, `force_logout_pending`, `disconnected` |
| `force_logout_pending` | `disconnected` |
| `expired` | `disconnected` |
| `rejected` | terminal |
| `disconnected` | terminal |

### Subscription

| State | Allowed transitions |
|---|---|
| `active` | `unsubscribed`, `revoked`, `session_closed` |
| `unsubscribed` | terminal |
| `revoked` | terminal |
| `session_closed` | terminal |

### Resume Hint

| State | Allowed transitions |
|---|---|
| `queued` | `blocked_by_flag`, `handed_to_notifications`, `cancelled`, `expired` |
| `blocked_by_flag` | `queued`, `expired` |
| `handed_to_notifications` | terminal |
| `cancelled` | terminal |
| `expired` | terminal |

## Background Jobs and Async Work

| Job | Trigger | Behavior |
|---|---|---|
| `realtime_outbox_dispatcher` | V2-051 outbox delivery lease for `storefront-api.realtime-dispatcher`. | Validates consumer contract, authorizes channel projection, allocates `channel_sequence` through Postgres, writes `realtime_event_delivery_log`, emits committed rows to active sockets when flags allow. |
| `realtime_revocation_reconciler` | Process start, Redis reconnect, Redis restart/flush detection, and every five minutes. | Rebuilds Redis revocation keys from ZapnaAuthAdapter/Kratos boundary proof for active realtime sessions; fails closed when boundary proof is unavailable. |
| `realtime_session_reaper` | Every minute. | Marks stale sessions disconnected after server restart, missed heartbeats, or expired background policy. |
| `realtime_ack_rollup` | Every five minutes. | Aggregates ack lag, stale ack, and resume-hint candidates without raw PII. |
| `realtime_resume_hint_enqueuer` | Event delivery with no active foreground subscriber or stale ack. | Writes provider-neutral `realtime_resume` intent when flag allows; otherwise records `blocked_by_flag`. |
| `realtime_retention_cleanup` | Daily. | Purges or aggregates data past V2-005 retention windows without deleting V2-051 source events. |

V2-005 operational events must be registered in the V2-051 registry before production observability gates pass. Missing registration for any `realtime.*` operational event blocks production canary even when domain event delivery works.

## Feature Flag Registry

Owner for every flag: Realtime platform owner. Evaluator: V2-048. Default for every flag: `false` in all environments until explicitly enabled. Evaluation failure: fail closed as `false`. Cache behavior: SDK cache TTL <= 30 seconds for non-emergency changes; emergency disable must propagate within 5 seconds and be rechecked before every handshake, subscribe, dispatch, resume-hint enqueue, and backfill response. Privacy: flag targeting may use environment, tenant id, hashed actor id, surface, and channel type only.

| Flag | Scope | Enables | Dependencies | Emergency-disable behavior |
|---|---|---|---|---|
| `realtime.event_log.shadow_write.enabled` | environment, tenant | Writes sanitized delivery-log rows without socket emit. | Migrations, V2-051 consumer contract, projection validators. | Stops new shadow writes; keeps existing logs. |
| `realtime.ws.connect.enabled` | environment, tenant, surface | Accepts new `/ws` connections. | Revocation reconciler healthy, ZapnaAuthAdapter/V2-026 output, Kratos session proof, V2-050, V2-004 route metadata. | Rejects new connects; existing sockets remain subject to revocation and may be drained. |
| `realtime.ws.auth_refresh.enabled` | environment, tenant, surface | Allows `auth.refresh` frames and secure-storage ack flow. | Connect flag, approved auth boundary, ZapnaAuthAdapter, Kratos continuation flow. | Rejects refresh with `auth.failed` and requires HTTP/session recovery. |
| `realtime.event_dispatch.enabled` | environment, tenant, surface | Emits committed delivery-log rows to sockets. | Shadow write, connect, channel flag for target channel. | Stops socket emits; delivery log/backfill remain. |
| `realtime.channel.orders_customer.enabled` | environment, tenant, surface | `orders.customer.<order_id>` subscriptions. | Connect, channel authorizer, backfill route. | Denies new subscriptions and marks active subscriptions revoked. |
| `realtime.channel.tenant_orders.enabled` | environment, tenant, surface | `tenant.<tenant_id>.orders` subscriptions. | Connect, `orders.live.read`, channel authorizer. | Denies/revokes tenant orders subscriptions. |
| `realtime.channel.picker_assignments.enabled` | environment, tenant, surface | `picker.<user_id>.assignments` subscriptions. | Connect, assignment authorizer. | Denies/revokes picker subscriptions. |
| `realtime.channel.rider_assignments.enabled` | environment, tenant, surface | `rider.<user_id>.assignments` subscriptions. | Connect, assignment authorizer. | Denies/revokes rider subscriptions. |
| `realtime.channel.support_incidents.enabled` | environment, tenant, support/admin surface | `support.<tenant_id>.incidents` and downstream case/legal-basis subscriptions. | Connect, support capability, valid `support_context`, audit sink. | Denies/revokes support subscriptions and preserves audit evidence. |
| `realtime.polling_fallback.enabled` | environment, tenant, surface | `GET /v1/realtime/events`. | V2-004 route metadata, backfill authorization, delivery log. | HTTP 503 `realtime.backfill_disabled`; authoritative domain snapshots remain. |
| `realtime.resume_hints.enqueue.enabled` | environment, tenant, surface | Writes provider-neutral `realtime_resume_hint` rows. | Shadow write, V2-011 handoff readiness, retention cleanup. | Writes `blocked_by_flag` only; no provider handoff. |

Channel group mapping:

| Channel type | Subscription pattern | Required flag |
|---|---|---|
| `order_customer` | `orders.customer.<order_id>` | `realtime.channel.orders_customer.enabled` |
| `tenant_orders` | `tenant.<tenant_id>.orders` | `realtime.channel.tenant_orders.enabled` |
| `picker_assignments` | `picker.<user_id>.assignments` | `realtime.channel.picker_assignments.enabled` |
| `rider_assignments` | `rider.<user_id>.assignments` | `realtime.channel.rider_assignments.enabled` |
| `support_incidents` | `support.<tenant_id>.incidents` | `realtime.channel.support_incidents.enabled` |

Flag dependency order for rollout: `shadow_write` -> `connect` -> `auth_refresh` -> one channel flag -> `event_dispatch` -> `polling_fallback` -> `resume_hints`.

## Permissions Matrix

| Action | Allowed actor/capability | Explicitly denied | Required tests |
|---|---|---|---|
| Connect to `/ws` | Authenticated actor with active ZapnaAuthAdapter auth context, compatible V2-050 decision, and selected active tenant. | Anonymous, expired token, step-up audience, revoked JTI/adapter session/Kratos session/device, inactive tenant, unsupported app/client. | Missing token, expired token, wrong audience, revoked JTI, ambiguous tenant, force-upgrade. |
| `auth.refresh` | Same actor, adapter session reference, Kratos session reference hash, and device as current socket plus secure-storage acknowledgement. | Different actor, reused refresh token, revoked adapter or Kratos session reference, expired refresh, removed tenant membership, storage ack timeout/replay. | Renewed, duplicate-confirmed, in-progress, reuse, device mismatch, membership removed, storage ack success/failure/timeout. |
| Subscribe order customer channel | Customer owning order, or support/admin with valid audited `support_context`. | Other customer, operator without valid support case, cross tenant. | Own order allowed; support case allowed; other order denied without existence leak. |
| Subscribe tenant orders channel | Operator/owner/support with `orders.live.read`. | Customer, picker, rider, same-tenant staff without capability, cross tenant. | Capability allow/deny, revoked membership, tenant mismatch. |
| Subscribe picker/rider assignment channel | Picker/rider for self. | Peer picker/rider, operator direct personal channel, cross tenant. | Self allowed, peer denied, assignment revoked. |
| Backfill channel events | Actor who could subscribe at request time; support/admin must also provide valid support-case headers. | Former subscriber after permission revoke; support/admin missing/expired case context. | Backfill after revoke denied; support headers positive/negative; cursor expired returns 410. |
| Force logout delivery | V2-026 auth service pubsub or user own logout; admin actions require `auth.session.revoke_any` and case/step-up per V2-026. | Staff without capability, stale step-up, cross-tenant admin without case. | All devices, device only, session only, tenant membership removal. |
| Publish realtime projection | System dispatcher consuming committed V2-051 delivery. | Client-originated publish, unknown schema, missing tenant, forbidden PII. | Missing tenant, unknown version, PII rejection, duplicate event idempotency. |

## Security and Privacy

- Production query-string bearer tokens are forbidden.
- Dual production token sources are rejected and audited; V2-005 never chooses precedence between header and auth payload tokens.
- Socket.io auth payloads are redacted before logging.
- Raw tokens are stored only on clients through approved secure auth storage. Server stores hashes and verified metadata only.
- `auth.refreshed` is the only WebSocket server frame allowed to carry token values, and it requires `auth.refresh.stored` acknowledgement before more application frames are processed.
- Raw V2-051 payloads are not forwarded to clients. V2-005 emits sanitized projections.
- `sensitive_personal` fields from V2-051 metadata are forbidden in realtime payload projections.
- Metrics must not use raw tenant, user, order, device, IP, phone, address, or install identifiers as labels.
- Support/admin tenant-detail channels require validated `support_context` with case id, reason, legal basis, owner team, expiry, and audit evidence; V2-005 transport alone grants no case access.
- Feature flags may disable connect, dispatch, channel groups, backfill, or resume hints, but cannot bypass auth, revocation, tenant isolation, or PII rejection.

## Support and Admin Visibility

Support/admin tooling may expose only operational metadata needed to triage realtime incidents:

- Search by `request_id`, `trace_id`, realtime `session_id`, hashed actor id, hashed device id, tenant id, channel type, event id, close code, and reason code.
- Display current socket state, selected tenant, client surface, compatibility decision, last heartbeat, last sent sequence, last ack sequence, and active flag decisions.
- Display support-context audit metadata for support/admin subscriptions: `case_id`, `case_reason`, `legal_basis`, `case_owner_team`, `expires_at`, and authorizer outcome.
- Never display raw bearer tokens, refresh tokens, raw outbox payloads, customer phone/address/exact location, payment data, free-text case notes, or provider secrets.
- Force-disconnect support action requires V2-026 `auth.session.revoke_any` or equivalent own-session logout path; V2-005 can disconnect sockets but does not own durable auth revocation.
- Every support/admin inspection and force-disconnect action writes an audit event with actor, case context when required, target session, reason code, and request id.

## Transport Compatibility and Platform Constraints

| Surface | Supported transport | Background behavior | Required verification |
|---|---|---|---|
| Expo iOS customer/picker/rider apps | Socket.io `websocket` transport only; REST backfill for polling fallback. | Background sockets may be closed after `max_background_ms=300000`; foreground resumes must call `/v1/realtime/events` before trusting cached state. | Device/emulator fixture for foreground, background, resume, force-upgrade, and network drop. |
| Expo Android customer/picker/rider apps | Socket.io `websocket` transport only; REST backfill for polling fallback. | Same as iOS. | Device/emulator fixture plus Doze/background reconnect case. |
| Operator/owner/support/admin web | Browser WebSocket through Storefront API origin. | Page visibility changes may suspend timers; reconnect must backfill before rendering protected details. | Evergreen Chrome/Edge/Safari/Firefox contract smoke. |
| Local/test harness | Query-string tokens may be allowed only in explicit local test mode. | Not production behavior. | Test must prove production mode rejects query-string tokens. |

Load balancer and proxy requirements:

- TLS is required outside local development.
- Proxy must support WebSocket upgrade, preserve `X-Request-ID`, and redact token-bearing headers from access logs.
- Idle timeout must be at least 65 seconds, greater than `heartbeat_interval_ms=25000` plus network jitter.
- Socket.io long-polling transport is disabled in production unless SRE approves a separate sticky-session plan; V2-005 polling fallback is REST `/v1/realtime/events`, not Socket.io polling.
- Sticky sessions are not required for correctness with the Redis adapter and Postgres sequence allocator, but if long-polling is ever enabled the load balancer must pin polling requests by Socket.io session id.

## Failure Modes

| Failure | Expected behavior | Recovery |
|---|---|---|
| Redis revocation unavailable | Reject or drop socket fail-closed. | SRE restores Redis; clients use authorized HTTP snapshot/backfill only if HTTP auth remains healthy. |
| Redis restart or flush detected | Mark revocation state degraded, stop accepting `/ws`, close existing sockets before application frames, rebuild keys from ZapnaAuthAdapter/Kratos boundary proof. | Reconciler emits `realtime.revocation_reconciled`; SRE verifies counts and reenables connect flag. |
| V2-050 compatibility service unavailable | Use V2-050 cached allow decision rules; enforced block paths fail closed. | Restore compatibility service; rollback active policy if needed. |
| Dual token source in handshake | Reject connection with `auth.dual_token_source`; do not choose precedence. | Client retries with exactly one token source. |
| Refresh reuse detected | Consume the Kratos-backed reuse decision through ZapnaAuthAdapter, send `auth.failed`, close `4001`, and force logout matching safe session references. | User signs in again; security event review. |
| Refresh response not securely stored | Stop application frames, send `auth.failed` `auth.refresh_storage_unconfirmed`, close `4001`. | Client signs in again through normal auth. |
| Membership revoked during socket | Force logout matching tenant socket. | Client clears tenant state and reauthenticates or switches tenant. |
| Unauthorized channel guessed | Return non-leaking denial, audit, rate limit repeated attempts. | Abuse investigation and throttling. |
| Support/admin missing case context | Return non-leaking denial and audit `support.case_context_required`. | Support/admin opens or selects a valid case and retries. |
| Event emitted before client ack | Event remains in delivery log and backfill returns it. | Client dedupes by `event_id`. |
| Concurrent sequence allocation conflict | Retry once through Postgres sequence transaction; if still conflicting, dead-letter with `realtime.sequence_conflict`. | SRE investigates allocator health; backfill uses committed rows only. |
| Cursor older than retention | Return 410 `realtime.cursor_expired`. | Client fetches domain snapshot and resets cursor. |
| Unknown event type/version | V2-051 delivery dead-letters or V2-005 projection rejects. | Register schema/consumer or fix producer. |
| Realtime dispatch disabled | No socket frames emitted. | Backfill/snapshot paths remain authoritative when enabled; dispatcher can shadow-write. |
| Resume hint dispatch disabled | Intent remains blocked by flag or expires. | No correctness loss because clients recover by backfill. |

## Edge Cases

- One actor opens multiple sockets from the same device.
- Actor belongs to multiple tenants and omits tenant selection.
- Tenant is suspended while a socket is connected.
- V2-050 policy changes while a socket is connected.
- Access token expires while `auth.refresh` is pending.
- Refresh succeeds but selected tenant is no longer active.
- Domain snapshot is newer than the last realtime event delivered.
- Outbox replay reuses an existing `event_id`.
- Client sends old ack after reconnect.
- Server restarts while events are being emitted.

## UI/UX Requirements

V2-005 owns no UI screens. Consumers must represent these states:

- `connected`
- `connecting`
- `reconnecting`
- `stale`
- `polling_fallback`
- `offline`
- `permission_denied`
- `force_logged_out`
- `update_required`
- `snapshot_required`

Consumers must treat event frames and resume hints as prompts to backfill or refetch authorized snapshots before rendering protected details or enabling mutations.

## Observability

Metrics:

- `realtime_ws_connection_attempts_total{surface,actor_type,outcome,reason}`
- `realtime_ws_connections_active{surface,actor_type}`
- `realtime_ws_connection_duration_seconds{surface,close_code,close_reason}`
- `realtime_ws_auth_refresh_total{outcome}`
- `realtime_ws_force_logout_total{scope,reason,outcome}`
- `realtime_ws_messages_total{direction,type,outcome}`
- `realtime_ws_subscription_total{channel_type,outcome}`
- `realtime_event_projection_total{channel_type,event_type,outcome}`
- `realtime_event_delivery_lag_seconds{channel_type}`
- `realtime_event_backfill_requests_total{channel_type,outcome}`
- `realtime_event_cursor_gap_total{channel_type,reason}`
- `realtime_resume_hint_total{reason,state}`
- `realtime_rate_limited_total{bucket_type}`
- `realtime_client_stale_state_seconds{surface,channel_type,recovery_source}`
- `realtime_fallback_recovery_total{surface,channel_type,outcome}`
- `realtime_snapshot_required_recovery_total{surface,channel_type,outcome}`
- `realtime_force_logout_notice_total{surface,reason_code}`
- `realtime_revocation_reconciliation_total{outcome,scope}`

Structured logs include `event_name`, `request_id`, `trace_id`, `session_id`, `tenant_id`, `actor_id_hash`, `actor_type`, `surface`, `channel_type`, `event_id`, `event_type`, `schema_version`, `channel_sequence`, `outcome`, `close_code`, `reason_code`, and `duration_ms` where applicable.

Support/admin structured logs may include `case_id`, `case_reason`, `legal_basis`, and `case_owner_team` only for audited support/admin actions; they must not include free-text case notes.

User-facing freshness SLO:

- For active order, picker assignment, and rider assignment surfaces under pilot load, p95 user-visible stale dwell after reconnect or foreground resume must be <= 30 seconds.
- `snapshot_required` recovery success rate must be >= 99% for authorized clients during canary.
- `force_logout.notice` delivery attempt rate must be >= 99% before forced disconnect, measured separately from mandatory server-side close.

Required traces:

- `realtime.connect`
- `realtime.compatibility_check`
- `realtime.jwt_verify`
- `realtime.revocation_check`
- `realtime.auth_refresh`
- `realtime.channel_authorize`
- `realtime.event_project`
- `realtime.socket_emit`
- `realtime.backfill`
- `realtime.force_logout`
- `realtime.resume_hint_enqueue`

Alerts:

| Alert | Severity | Threshold |
|---|---|---|
| Revocation check unavailable | P0 | Any production auth-critical Redis check failure rate > 0.1% for 2 minutes. |
| Force logout latency high | P0 | p99 > 5 seconds for 5 minutes. |
| Critical event delivery lag | P1 | p95 > 5 seconds for customer/order, picker, or rider channels for 5 minutes. |
| Unauthorized subscribe spike | P1 | 5x baseline or >100 denied/minute. |
| Realtime PII rejection | P1 | Any forbidden payload projection in production. |
| Backfill cursor expired spike | P2 | >1% of backfill requests for 15 minutes. |
| Version compatibility rejection spike | P2 | >10% rejected for compatible clients for 10 minutes. |

Required dashboard IDs:

| Dashboard ID | Owner | Must show |
|---|---|---|
| `dash-v2-005-realtime-health` | SRE/QA owner | Active sockets, connection attempts, duration, message volume, delivery lag, dispatch state, channel flags. |
| `dash-v2-005-auth-revocation` | Identity/Security owner | Auth refresh outcomes, force logout latency, revocation reconciliation, Redis degradation, close reason taxonomy. |
| `dash-v2-005-client-freshness` | Mobile/Web platform owners | Stale dwell, fallback recovery, snapshot-required recovery, cursor gaps by surface/channel type. |
| `dash-v2-005-support-audit` | Support/Admin owner | Support-context allows/denies, support incident subscriptions, admin disconnect actions, audit evidence counts. |

Dashboard and alert data contract:

| Artifact | Producer | Consumer | Schema/payload | Error behavior | Ownership/privacy |
|---|---|---|---|---|---|
| `dash-v2-005-realtime-health` | V2-005 metrics/traces/logs. | SRE/QA, Realtime owner. | Low-cardinality metrics listed in this spec, grouped by surface/channel type/outcome. | Missing panels or stale data >5 minutes blocks production gate. | SRE owns dashboard; no raw identifiers. |
| `dash-v2-005-auth-revocation` | V2-005 revocation adapter, V2-026 bridge, Redis reconciler. | Identity/Security, SRE. | Auth refresh outcomes, force logout latency, revocation reconciliation counts, reason codes. | Missing Redis/revocation data blocks connect flag enablement. | Identity/Security owns content; hashed identifiers only. |
| `dash-v2-005-client-freshness` | Client fixtures, backfill route, V2-005 metrics. | Mobile/Web owners, SRE. | Stale dwell histograms, fallback recovery totals, snapshot-required success/failure. | Missing freshness data blocks canary entry. | Mobile/Web owners; no order/customer labels. |
| `dash-v2-005-support-audit` | Support-context authorizer and admin actions. | Support/Admin, Privacy, Security. | Counts by case reason/legal basis/outcome/channel type; no case notes. | Missing audit data blocks support-channel enablement. | Support/Admin and Privacy owners; case id access restricted to audit tooling. |
| `ap-v2-005-*` alert policies | Metrics backend. | On-call SRE and owning domain team. | Threshold expressions named in this spec. | Test-fire failure blocks production gate. | SRE owns routing; alert payloads include reason codes, not raw identifiers. |

Required alert policy IDs:

| Alert policy ID | Maps to alert |
|---|---|
| `ap-v2-005-revocation-check-unavailable` | Revocation check unavailable. |
| `ap-v2-005-force-logout-latency` | Force logout latency high. |
| `ap-v2-005-delivery-lag` | Critical event delivery lag. |
| `ap-v2-005-unauthorized-subscribe-spike` | Unauthorized subscribe spike. |
| `ap-v2-005-pii-rejection` | Realtime PII rejection. |
| `ap-v2-005-backfill-cursor-expired` | Backfill cursor expired spike. |
| `ap-v2-005-version-rejection-spike` | Version compatibility rejection spike. |
| `ap-v2-005-fallback-recovery-failure` | `snapshot_required` or fallback recovery success rate below canary gate. |

## Testing Plan

Unit tests:

- Query-string token rejected in production.
- Dual token source rejected in production even when the header and auth payload values match.
- Access-token verifier rejects missing, expired, wrong audience, step-up audience, revoked JTI, revoked adapter session reference, revoked Kratos session reference, revoked device, and inactive tenant.
- Tenant resolver covers explicit tenant, omitted sole tenant, omitted multi-tenant, inactive membership, and suspended tenant.
- `auth.refresh` covers approved auth boundary outcomes `RENEWED`, `DUPLICATE_CONFIRMED`, `RENEWAL_IN_PROGRESS`, `REUSE_DETECTED`, secure-storage acknowledgement success, storage failure, timeout, and replayed `token_response_id`.
- V2-050 decisions map to accepted, warning, rejected, close `4007`, and HTTP 426 paths.
- Channel authorizers cover every matrix row.
- Support/admin authorizers require `support_context` and reject missing, expired, wrong tenant, wrong legal basis, and insufficient capability cases without object existence leakage.
- Event projection rejects unknown `(event_type, schema_version)`, missing consumer contract, missing tenant, and forbidden PII.
- Rate-limit buckets and close-code mapping.
- Backfill pagination caps `limit` at 100, caps response bodies at 1 MB, and downgrades oversized projections to `reference_only` with `snapshot_required=true`.
- Retention cleanup creates only `realtime_ws_session_daily_aggregate` fields allowed by this spec and honors incident holds.

Integration tests:

- Real Redis plus Postgres plus Socket.io connect, subscribe, emit, ack, disconnect.
- Multi-instance Redis adapter force logout reaches sockets on different Storefront API instances.
- Redis revocation outage drops connection before message processing.
- Redis restart/flush causes revocation degraded mode, disconnects active sockets, rebuilds keys from ZapnaAuthAdapter/Kratos boundary proof, and blocks new `/ws` accepts until reconciliation succeeds.
- `withTenant` lint/test fixture fails direct tenant-table access in gateway files.
- Backfill returns ordered events and re-runs current authorization.
- Cursor expiry returns HTTP 410.
- V2-051 replay of same `event_id` is idempotent in `realtime_event_delivery_log`.
- Concurrent dispatcher instances allocating different `event_id` values to the same `(tenant_id, channel_key)` produce contiguous unique `channel_sequence` values; duplicate replay returns the existing sequence; duplicate replay with projection drift dead-letters.
- V2-050 force-upgrade rejects `/ws` and `/v1/realtime/events`.
- V2-005 operational events are registered and emitted before production observability gates.

Client/contract tests:

- Generated AsyncAPI/JSON Schema fixtures for handshake, connect rejection, accepted, `auth.refreshed`, `auth.failed`, `auth.refresh.stored.ok`, force logout notice, subscribe ok/failed, unsubscribe ok/failed, ack ok/failed, event, protocol error, rate-limit error, and close codes.
- Customer, picker, rider, and operator fixture clients persist cursors outside token storage and backfill before trusting cached state.
- Secure auth storage failure after refresh response causes reauthentication rather than partial token use.
- Support/admin fixture covers valid case context, missing case context, expired case, wrong tenant, and denied legal basis for subscribe and backfill headers.
- After repeated reconnect failures, fixture client uses `/v1/realtime/events` and stops polling after reconnect.
- `save_data=true` fixture receives `delivery_mode=reference_only` without bypassing revocation, ack, ordering, or backfill.

Load and chaos tests:

- 10,000 pilot-shaped sockets per instance or a documented lower capacity target with SRE approval.
- 2,000 messages/second through revocation-check path within Redis and API latency budget.
- Instance restart during event emission results in reconnect/backfill without durable event loss.
- Redis pubsub interruption triggers alert and no application frame is processed without revocation check.
- Load balancer/proxy smoke proves WebSocket upgrade, 65-second idle timeout, no token logging, no Socket.io polling in production, and successful REST backfill after mobile/web background resume.

## Acceptance Criteria

- [ ] `/ws` handshake, connect rejection, auth refresh, secure-storage ack, force logout notice, subscribe ok/failed, unsubscribe ok/failed, ack ok/failed, event, protocol error, rate-limit error, and close-code AsyncAPI/JSON Schema fixtures are committed.
- [ ] Query-string bearer tokens are rejected in production mode.
- [ ] Dual token-source handshakes are rejected and audited in production mode.
- [ ] Approved auth boundary renewal outcomes are tested through the WebSocket frame path without V2-005 owning refresh rotation or storing raw Kratos tokens/session ids.
- [ ] V2-005 Redis revocation keys, TTLs, pubsub payloads, bootstrap reconciliation, Redis restart/flush behavior, and durable V2-026 fallback checks are implemented and fail closed.
- [ ] Secure-storage acknowledgement is required after `auth.refreshed`, and storage failure/timeout/replay closes the socket without token replay.
- [ ] V2-050 compatibility decisions are enforced before protected sockets are accepted.
- [ ] Every channel has positive, same-tenant denied, cross-tenant denied, missing-capability denied, stale-auth denied, and flag-disabled tests.
- [ ] Support/admin subscribe and backfill require valid case id, reason, legal basis, owner team, and expiry; missing/expired/wrong-tenant contexts are denied and audited.
- [ ] V2-051 consumer contract and projection tests reject unknown versions and forbidden PII.
- [ ] Channel sequence allocation is deterministic under concurrent multi-instance dispatch; replay is idempotent; projection drift dead-letters.
- [ ] Full rate-limit table buckets, thresholds, reset behavior, WebSocket error frames, HTTP 429 mapping, close-code behavior, and escalation audits are implemented and tested.
- [ ] Full V2-005 flag registry entries exist in V2-048 or approved launch configuration with owner, default false, scope, dependency order, cache behavior, emergency-disable behavior, and channel-group mapping.
- [ ] REST backfill works after network drop, server restart, and client foreground/resume fixture with `limit<=100`, body `<=1 MB`, `has_more`, `snapshot_required`, and support headers.
- [ ] User-facing freshness, fallback recovery, snapshot-required recovery, force-logout notice, and revocation reconciliation metrics are emitted without raw identifiers.
- [ ] V2-005 operational events are registered in V2-051 before production observability gates.
- [ ] Retention cleanup aggregate schema, incident hold process, and privacy verification tests pass.
- [ ] Required dashboard IDs, alert policy IDs, smoke checklist, approvers, canary entry/exit criteria, and rollback drill evidence exist before production.
- [ ] Rollback to disabled connect, channel groups, dispatch, resume hints, and REST backfill is exercised without dropping migrations or evidence.

## Rollout Plan

1. Add expand-only migrations for V2-005 realtime tables, including `realtime_channel_sequence`. Keep all traffic flags false.
2. Register route metadata for `/v1/realtime/events` and internal `/ws` transport metadata.
3. Register V2-005 AsyncAPI/JSON Schema fixtures and V2-005 operational events with V2-051.
4. Register V2-005 flags with V2-048 or approved launch configuration with default `false`.
5. Implement revocation adapter, reconciler, auth boundary renewal bridge, secure-storage ack flow, V2-050 compatibility check, channel authorizers, support-context audit, and V2-051 consumer projection.
6. Enable `realtime.event_log.shadow_write.enabled` in staging for synthetic events only.
7. Enable `realtime.ws.connect.enabled` for internal staff/test tenants in staging.
8. Enable `realtime.ws.auth_refresh.enabled` and run refresh race/reuse/storage-ack tests.
9. Enable one channel group flag at a time in staging using the channel group mapping in this spec.
10. Enable `realtime.event_dispatch.enabled` in staging after delivery-log/backfill parity passes.
11. Enable `realtime.polling_fallback.enabled` in staging and validate REST backfill.
12. Keep `realtime.resume_hints.enqueue.enabled=false` until V2-011 accepts provider strategy; then stage provider-neutral intent handoff.
13. Canary production to one internal tenant and one surface only after every production gate below passes.

Production gate artifacts:

| Gate | Required artifact |
|---|---|
| Smoke commands | Stored output for `pnpm test realtime:contract`, `pnpm test realtime:integration`, `pnpm test realtime:redis-reconcile`, `pnpm test realtime:sequence-concurrency`, `pnpm test realtime:support-context`, `pnpm test realtime:rate-limits`, `pnpm test realtime:transport-smoke`, and `pnpm test realtime:rollback-drill`. |
| Dashboard evidence | Screenshots or exported JSON for `dash-v2-005-realtime-health`, `dash-v2-005-auth-revocation`, `dash-v2-005-client-freshness`, and `dash-v2-005-support-audit`. |
| Alert evidence | Alert policy IDs in monitoring system for every `ap-v2-005-*` policy listed in Observability, with test-fire output for P0/P1 alerts. |
| Flag registry evidence | V2-048 or approved launch configuration entries for every flag in this spec, default false, with emergency-disable proof. |
| Event registry evidence | V2-051 registration evidence for every `realtime.*` operational event in this spec. |
| Support evidence | Support/admin runbook section showing allowed search fields, denied raw fields, case-context audit, and escalation path. |
| Rollback evidence | Timestamped drill proving connect, channel, dispatch, backfill, and resume-hint disable paths preserve migrations, logs, revocation, and backfill/snapshot recovery. |
| Privacy evidence | Log/trace/metric redaction test output for tokens, PII, support notes, raw payloads, and identifiers. |

Required approvers before production canary:

- Realtime platform owner.
- Identity/Security owner.
- API platform owner.
- Event platform owner.
- Mobile platform owner for native surfaces in canary.
- Web/operator owner for web surfaces in canary.
- Support/Admin owner when support channels or support tooling are enabled.
- SRE/QA owner.
- Privacy owner for support-context and retention evidence.

Canary entry criteria:

- All flags default false and emergency-disable proof exists.
- Dashboards and alerts are live with no missing panels.
- Staging smoke commands pass twice: once with normal Redis and once after Redis restart/reconciliation.
- Backfill parity proves no durable event loss after instance restart and network drop.
- Client fixtures prove stale dwell p95 <= 30 seconds and snapshot-required recovery success >= 99%.
- Support/admin case-context fixtures pass if any support surface is included.

Canary exit criteria:

- Minimum 24 hours or agreed pilot window with no P0/P1 realtime incidents.
- Force logout p99 <= 5 seconds.
- Event publish-to-socket p95 <= 2 seconds for canary channel types.
- Backfill p95 <= 500 ms for pages `<=100` and `<=1 MB`.
- `snapshot_required` recovery success >= 99%.
- Unauthorized subscribe spike, PII rejection, revocation reconciliation failure, and sequence conflict alerts remain below thresholds.

Rollback:

- Disable `realtime.ws.connect.enabled` to reject new sockets.
- Disable channel group flags to stop new subscriptions.
- Disable `realtime.event_dispatch.enabled` to stop socket emission while preserving shadow writes.
- Disable `realtime.polling_fallback.enabled` only if backfill itself is the incident source; otherwise keep it available for recovery.
- Disable `realtime.resume_hints.enqueue.enabled` to stop provider-neutral resume hint creation.
- Keep revocation and force logout enforcement active for already accepted sockets.
- Keep tables and logs; do not roll back migrations during incident response.
- Verify HTTP snapshots and `/v1/realtime/events` before closing rollback.

## Implementation Notes

- Use Socket.io with Redis adapter unless implementation spike proves an alternative with equal Expo/web compatibility and operational maturity.
- Keep WebSocket DTOs in JSON Schema or AsyncAPI fixtures and REST backfill in OpenAPI 3.1.
- Use V2-004 operation IDs and route metadata for `/v1/realtime/events`.
- Use V2-051 generated validators for outbox event payloads before projection.
- Do not dispatch directly from domain handlers; consume committed V2-051 deliveries only.
- Do not manually edit shared registries in this worker directory; see `cross_spec_changes.md`.

## Open Questions

No BLOCKED DECISION is added in this repair: the repair packet gaps are resolved locally as deterministic V2-005 requirements.

Production enablement remains blocked until the gates in this spec pass: V2-011 provider dispatch readiness for resume-hint handoff, downstream client release evidence, V2-048 flag registry evidence, V2-051 operational event registration, V2-023-style launch smoke, observability evidence, support/privacy evidence, approver signoff, and rollback drill evidence.

## Definition of Done

V2-005 implementation is complete when the disabled-by-default server transport, refresh bridge, secure-storage ack flow, revocation adapter and reconciler, version gate, channel authorization, support-context audit, V2-051 projection consumer, channel sequence allocator, REST backfill route, resume-intent queue, flags, metrics, alerts, tests, and rollback drill are implemented and verified without enabling external production traffic.

Production enablement is complete only when every production gate and canary criterion in this spec passes. Until then, V2-005 remains disabled by default and must not be described as production-ready.

