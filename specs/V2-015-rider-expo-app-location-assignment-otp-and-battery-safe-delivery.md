spec_id: V2-015
title: Rider Expo App - Location, Assignment, OTP, and Battery-Safe Delivery
contract_status: Repaired Contract - Blocked Decisions Remain
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-015-rider-expo-app-location-assignment-otp-and-battery-safe-delivery.md
generated_at: 2026-06-13
repaired_at: 2026-06-15

# V2-015 Rider Expo App - Location, Assignment, OTP, and Battery-Safe Delivery

## Status

Implementation status: blocked for live engineering start until the blocked decisions in this spec are resolved and the upstream foundation owners approve the versioned contracts consumed by this app.

Non-production design, contract review, and fixture authoring may continue, but no build may connect to live production assignment traffic. Production rider assignment traffic, public app-store release, production background location, OEM/battery production eligibility, and live customer delivery operations are disabled until every production gate in this spec passes.

This spec is not production-ready. It deliberately keeps unresolved decisions explicit instead of inheriting readiness from external references.

## Owners

- Primary: Mobile platform owner.
- Product: Field operations product owner.
- Operations: Dispatch/rider operations owner.
- Security/privacy: Mobile security and location privacy owner.
- Release: EAS, TestFlight, Google Play, app-store evidence, and device-lab owner.
- Backend: Storefront API, notifications, upload, post-delivery exceptions, maps/routing, audit, and event registry owners.
- Support: Rider support operations owner.
- Analytics: Delivery operations analytics owner.

## Roles And Permissions

| Role | Allowed actions | Denied actions | Audit requirement |
|---|---|---|---|
| Rider | Authenticate, view assigned work, set availability, accept/reject own offers, submit legal delivery mutations, submit proof, view own queue/device health, contact support. | Mutate another rider assignment, browse raw customer data outside active assignment, finalize delivery locally, collect COD, access 3PL states, override server dispositions. | All state-changing actions write `rider_action_audit`. |
| Dispatch operator | View assignment status, stale liveness, support-required queue items, rider availability, sanitized location recency, and escalation state. | Read raw OTP, raw tokens, push tokens, unsigned proof URLs, unrelated rider/customer data, or manually mark delivered without backend-approved override flow. | All reads of sensitive case data and all overrides write `support_case_audit`. |
| Support agent | Open rider support cases, view sanitized proof metadata, request re-upload/retry, escalate to operations. | Browse raw location history or proof photos without case-scoped capability and approved retention class. | Case-scoped access writes `support_case_audit`. |
| Store handoff staff | Confirm pickup/return handoff only through server-owned handoff APIs. | Mutate rider app local state or delivery terminal state. | Handoff proof writes `handoff_audit`. |
| Release operator | Enable staged flags after gate approval, pause rollout, force upgrade, roll back flags. | Enable production assignment without approved gate artifacts. | Flag changes write `flag_change_audit`. |

Permission model:

- Rider JWT/session claims must include `sub`, `tenant_id`, `role=rider`, `rider_id`, `device_id`, `session_id`, and `auth_strength`.
- Support and dispatch claims must include case-scoped capabilities before viewing proof, location, or support-required queue details.
- Object-level authorization is mandatory on every assignment, proof, upload, support case, event, and device-health read/write.

## Defaults And Non-Goals

- First-party delivery is the only implementation mode.
- 3PL delivery is disabled and stays V2-019 scope.
- COD is disabled. Rider app must not collect, confirm, reconcile, or deposit cash.
- Push, websocket, polling, and deep links are hints only; server state is authoritative.
- iOS production assignment is disabled until a separate approval explicitly enables it.
- Local delivery finalization is forbidden. The app can display `delivered` only after the server returns that state.
- Raw location/proof support browsing is forbidden until V2-052 retention classes, case capabilities, and purge evidence are approved.
- Cold-chain/substitution production claims are out of scope.

## Dependency Compatibility Matrix

The app may integrate only with approved versions of the dependencies below. If a dependency is not approved, production and live engineering start stay blocked under `BD-015-001`.

| Area | Owner | Local contract required by V2-015 | Production gate |
|---|---|---|---|
| API envelope, RLS, idempotency | V2-004 | Generated `/v1` client, stable error envelope, `Idempotency-Key`, expected assignment version, request hash conflict handling. | Contract fixture approval. |
| Realtime updates | V2-005 | `rider.assignment.updated` websocket topic only triggers refetch; reconnect falls back to pending feed and polling. | Topic/schema approval. |
| Notifications | V2-011 | Privacy-safe push payload with TTL and schema version; payload never mutates state. | Push fixture approval. |
| Routing/coordinates | V2-014 | Server-approved destination coordinates and external navigation handoff; no client serviceability decision. | Destination schema approval. |
| Picker handoff | V2-016 | Pickup allowed only after server readiness/handoff facts are accepted. | Handoff schema approval. |
| Auth/device posture | V2-026 | Rider OTP login, refresh, force logout, app integrity, session/device binding, step-up where required. | Route/session failure approval. |
| Upload/proof objects | V2-029 | Signed upload URL, object authorization, upload expiry, retry, and offline queued upload handling. | Upload fixture approval. |
| Post-delivery exceptions | V2-038 | Customer unavailable/refused/RTO/manual-review dispositions and customer notification side effects. | Disposition schema approval. |
| Flags and kill switches | V2-048 | All production-risky features default off with audited flag changes and rollback path. | Flag registry approval. |
| Version policy | V2-050 | Minimum version, runtimeVersion, update channel, generated-client compatibility, force upgrade. | Compatibility matrix approval. |
| Events | V2-051 | Event names, schemas, fixture assertions, privacy allowlist. | Event registry approval. |
| Retention/audit | V2-052 | Location, OTP metadata, proof, device-health, event, and support-case retention classes. | Retention and purge approval. |

### Release-Cut Build-Start Patch - 2026-06-16

For the first stable release slice, rider app implementation may start only as a default-off staging/internal build against approved dependency fixtures, generated clients, and backend-owned assignment/proof/location/device-health APIs. This does not enable production assignment traffic, public app-store release, production background location, or live customer delivery operations.

The rider app depends on backend services to produce canonical order, store, serviceability, assignment, handoff, proof, and device-eligibility facts. The app must not receive QR attribution, merchant campaign identity, BYO ERP metadata, raw ERP rows, or campaign reconciliation state. Any QR or BYO-originated order effects must be reduced by backend services to canonical order/store/serviceability facts before they reach `/v1/rider` responses, push payloads, realtime topics, offline queues, analytics, or support-safe summaries.

## Source Of Truth, Data, And Retention

Server APIs are the source of truth for assignment, availability, proof disposition, location acceptance, device eligibility, support cases, events, and rollout flags. The app may cache data for UI responsiveness only. Cached data cannot authorize an action that the current server state rejects.

| Data object | Source of truth | App storage | Required fields | Retention and purge |
|---|---|---|---|---|
| Rider availability | Backend rider availability service | TanStack Query cache and SecureStore only for session-dependent bootstrap state. | `rider_id`, `availability_state`, `assignment_id?`, `server_version`, `updated_at`. | Client cache purged on logout, force logout, tenant switch, or session invalidation. Server retention blocked by `BD-015-006`. |
| Assignment | Backend assignment/order lifecycle service | Query cache plus encrypted offline queue references where needed. | `assignment_id`, `tenant_id`, `rider_id`, `state`, `version`, `eligible_actions[]`, `destination_ref`, `pickup_ref`, `server_time`. | Client cache purged when terminal and no pending queue item remains. Server retention blocked by `BD-015-006`. |
| Rider mutation | Backend assignment service | Pending operation metadata in encrypted queue only when offline or retrying. | Optional `client_operation_ref`, `idempotency_key_hash` (hash-by-default for local SQLite/offline queue metadata), `assignment_id`, `expected_version`, `action`, server canonical `request_hash` when returned by V2-004 idempotency handling, `created_at`, and optional `replay_header_exception_ref` only under the owner-approved short-lived raw-header replay exception. | Accepted/rejected queue items purged after server acknowledgement and local receipt confirmation. Max age/backoff blocked by `BD-015-004`; raw opaque `Idempotency-Key` header values may be stored only when the owning API contract explicitly requires replay of the original header value, must be redacted from diagnostics/support bundles/analytics/crash reports, excluded from request bodies, and purged after replay or terminal failure. |
| Proof object | Upload/proof service | Encrypted local file reference before upload; signed object reference after upload. | `proof_id`, `assignment_id`, `upload_object_ref`, `capture_timestamp`, `capture_location_ref?`, `reason`, `integrity_metadata`. | Local raw file purged after upload success and proof disposition receipt. Server retention blocked by `BD-015-006`. |
| Location sample | Location ingestion service | In-memory buffer until acknowledgement; no raw coordinates in logs/analytics/crash breadcrumbs. | `sample_id`, `assignment_id?`, `rider_id`, `accuracy_m`, `captured_at`, `runtime_mode`, `permission_state`, `battery_state`. | Client buffer purged after acknowledgement or terminal rejection. Cadence, retention, and purge windows blocked by `BD-015-002` and `BD-015-006`. |
| Device health | Device-health service | Query cache and encrypted last-known self-test result. | `device_id`, `platform`, `runtime_version`, `location_runtime_mode`, `foreground_service_state`, `battery_optimization_state`, `push_token_state`, `last_self_test_at`. | Client result invalidated on app upgrade, OS upgrade, permission change, or flag change. Server retention blocked by `BD-015-006`. |
| Support case | Support/admin backend | No app-side raw case storage; rider sees case summary and next action. | `case_id`, `assignment_id`, `rider_id`, `case_type`, `status`, `support_required_reason`, `sla_due_at`, `capabilities_required`. | Case retention blocked by `BD-015-006`; case-scoped access mandatory. |
| Analytics/event | Event registry | Buffered event queue with allowlisted fields only. | `event_name`, `schema_version`, `tenant_id`, `rider_id_hash`, `assignment_id`, `client_operation_ref?`, `timestamp`, `privacy_class`. | Client event buffer purged after ack or terminal rejection. Server retention blocked by `BD-015-006`; the optional client reference is correlation only. |

## Rider Local Persistence And Native Module Contract

The rider app must use Expo SDK-compatible native modules only. Local storage and background work are implementation aids; they do not change the source-of-truth rule above, the production gates, or the location privacy restrictions in this spec.

Approved local/native modules:

| Module | Approved use | Explicit limits |
|---|---|---|
| `expo-sqlite` | Durable rider-local metadata for offline queue rows, assignment references, idempotency key hashes by default, server canonical request hashes, retry/backoff state, queue status, replay dispositions, and support-safe diagnostics. | SQLite is not assignment authority and must not store raw OTP, raw tokens, raw coordinates, raw customer phone/address, unencrypted proof media, client-asserted terminal delivery state, or raw opaque `Idempotency-Key` header values except under the owner-approved short-lived replay exception. |
| `expo-file-system` | Temporary proof, support, and upload files using the modern `File`, `Directory`, and `Paths` API. | Local files must be short-lived, encrypted or stored behind an encrypted reference where required, tied to queue/support metadata, and purged after upload/disposition or approved support closure. |
| `expo-secure-store` | Small secrets only: session bootstrap material, encryption-key references, device/session binding references, and versioned migration markers. | SecureStore must not hold queue payloads, proof files, assignment objects, raw OTP, raw location history, or large JSON blobs. |
| `expo-battery` | Battery level, charging state, low-power/power-saver mode, battery optimization, and device-health self-test inputs. | Battery signals can block or warn through server/device-health eligibility only; they cannot locally override assignment or delivery state. |
| `expo-location` + `expo-task-manager` | Foreground location and staging/internal location evidence where platform permissions, flags, and privacy gates allow it. | Raw coordinates remain prohibited in logs, analytics, crash breadcrumbs, push payloads, and support summaries. Production cadence/accuracy/liveness/purge values remain blocked by `BD-015-002` and `BD-015-006`. |
| `expo-background-task` | Best-effort deferrable sync, replay, purge, and diagnostics attempts. | Never use background tasks for offer acceptance, pickup, arrival, OTP/POD, proof finalization, terminal state changes, or any assignment-critical transition. Foreground websocket, polling, and reconciliation remain the authority for assignment-critical state. |

Forbidden or legacy dependencies and APIs:

- Do not add `expo-background-fetch`; it is deprecated and replaced by `expo-background-task`.
- Do not call old `FileSystem.*Async` legacy APIs outside an owner-approved compatibility/migration adapter with recorded owner, reason, UTC expiry or waiver reference, and release evidence. New proof/support/upload file code must use `File`, `Directory`, and `Paths` from `expo-file-system`.
- Do not add `react-native-fs`; file work stays on Expo FileSystem and the Expo New Architecture-compatible module baseline.
- Do not add `sentry-expo`; crash/error monitoring must use a current Expo/RN-compatible integration and still satisfy this spec's privacy denylist.
- Do not add `expo-av` for new media. Any future audio/video feature must use the current Expo media modules and must be separately approved; V2-015 proof upload remains governed by V2-029.
- Do not set `newArchEnabled: false` in app config or native project settings. SDK 55+ New Architecture behavior is the baseline for this app.

## Assignment Lifecycle

Server-owned availability states:

- `offline`
- `online_idle`
- `offer_pending`
- `active_delivery`
- `break`
- `suspended`
- `permission_blocked`

Server-owned assignment states:

- `offered`
- `accepted`
- `arrived_at_store`
- `picked_up`
- `en_route`
- `arrived_at_customer`
- `delivered_pending_validation`
- `delivered`
- `customer_unavailable`
- `reattempt_scheduled`
- `rto_initiated`
- `returned_to_store`
- `failed_manual_review`
- `cancelled_reassigned`
- `cancelled`

Legal rider transitions:

| From | Rider action | To | Guard | Rollback/compensation |
|---|---|---|---|---|
| `offered` | `accept_offer` | `accepted` | Offer active, assigned rider, current version, `Idempotency-Key` header, device eligible. | Duplicate same server canonical `request_hash` returns original response; same key with different server canonical `request_hash` returns `idempotency.key_reuse`. |
| `offered` | `reject_offer` | Terminal for rider offer | Structured reason, current version. | Server may move rider to `break` or `suspended`; app only displays returned availability. |
| `accepted` | `confirm_store_arrival` | `arrived_at_store` | GPS accepted or server-approved manual reason. | Conflict refetches state; no local state change. |
| `arrived_at_store` | `confirm_pickup` | `picked_up` | V2-016 readiness and handoff proof accepted or explicitly deferred by server. | Server rejects if readiness revoked; app displays returned correction. |
| `picked_up` | `start_route` | `en_route` | Server confirms pickup state. | Conflict refetches state. |
| `en_route` | `arrive_customer` | `arrived_at_customer` | GPS accepted or server-approved manual reason. | Conflict refetches state. |
| `arrived_at_customer` | `submit_otp_pod` | `delivered_pending_validation` then server-selected terminal state | OTP/proof bound to assignment, rider, device, expected assignment version, and server challenge. | Validation failure returns reason and next eligible action. Optional operation/correlation refs do not authorize proof acceptance. |
| `arrived_at_customer` | `submit_proof_alternate` | `failed_manual_review` or server-selected next state | Reason, required proof, anti-forgery checks, V2-038 routing. | Support-required cases block online eligibility until resolved. |
| `arrived_at_customer` | `submit_delivery_exception` | `customer_unavailable`, `reattempt_scheduled`, `rto_initiated`, or server-selected state | Structured exception accepted by V2-038. | App displays server-confirmed next action only. |
| `rto_initiated` | `confirm_return_to_store` | `returned_to_store` | Operator/store handoff proof accepted. | Conflict routes to support-required case. |

Forbidden transitions:

- Any local transition to `delivered` without server acceptance.
- `offered -> picked_up`.
- `accepted -> delivered`.
- `picked_up -> returned_to_store` without RTO initiation.
- Any COD-specific state.
- Any 3PL provider state.
- Any mutation using stale assignment version after the server rejects it.

## Versioned API Contract

Common request requirements:

- Base path: `/v1/rider`.
- Auth: rider session from V2-026 with `role=rider`, `rider_id`, `tenant_id`, `device_id`, and object-level assignment authorization.
- Headers on every state-changing request: `Authorization`, `Idempotency-Key`, `X-Assignment-Version`, `X-Client-Version`, `X-Runtime-Version`, `X-Device-Id`.
- Optional correlation headers: `X-Request-Id`, `X-Correlation-Id`, and `X-Client-Operation-Id`. Ingress generates and returns missing request/correlation values. These headers are excluded from idempotency scope, server `request_hash`, replay, and conflict authority.
- Body on every state-changing request includes `assignment_id`, `client_created_at`, and `client_context`. It may include an optional `client_operation_ref` for diagnostics only; servers must ignore it for idempotency and authorization. Raw `Idempotency-Key` header values are excluded from request bodies, including offline replay bodies.
- `client_context` includes `platform`, `app_version`, `runtime_version`, `device_id`, `network_state`, `location_permission_state`, `battery_saver_state`, and `queue_replay=false|true`.
- The generated TypeScript `/v1` client is the only app HTTP transport outside generated internals.

Common success envelope:

```json
{
  "ok": true,
  "server_time": "ISO-8601",
  "assignment": {
    "assignment_id": "string",
    "state": "accepted",
    "version": 42,
    "eligible_actions": ["confirm_store_arrival"]
  },
  "availability": {
    "state": "active_delivery",
    "version": 7
  },
  "events": [
    {
      "event_name": "rider.assignment.accepted",
      "schema_version": 1,
      "event_id": "string"
    }
  ]
}
```

Common error envelope:

```json
{
  "ok": false,
  "error": {
    "code": "assignment_version_conflict",
    "message_key": "rider.assignment.version_conflict",
    "retryable": false,
    "support_required": false,
    "current_assignment": {
      "assignment_id": "string",
      "state": "cancelled_reassigned",
      "version": 43,
      "eligible_actions": []
    }
  }
}
```

Required error codes:

- `auth_required`
- `force_upgrade_required`
- `device_posture_failed`
- `feature_disabled`
- `permission_blocked`
- `assignment_not_found`
- `assignment_not_owned`
- `assignment_state_invalid`
- `assignment_version_conflict`
- `idempotency.key_reuse`
- `offer_expired`
- `pickup_readiness_missing`
- `otp_invalid`
- `otp_expired`
- `otp_attempts_exhausted`
- `proof_required`
- `proof_rejected`
- `proof_support_required`
- `location_accuracy_rejected`
- `offline_replay_expired`
- `rate_limited`
- `server_unavailable`

State-changing endpoints:

| Endpoint | Method | Producer | Consumer | Request additions | Success | Error/compensation |
|---|---|---|---|---|---|---|
| `/v1/rider/availability` | `PUT` | Rider app | Availability service | `target_state`, `reason?`, `device_health_snapshot_id`, `location_permission_state`. | Returns availability and eligible assignment. | `permission_blocked` or `device_posture_failed` keeps rider offline. |
| `/v1/rider/assignments/{assignment_id}/accept` | `POST` | Rider app | Assignment service | `offer_id`, `offer_seen_at`. | `offered -> accepted`. | `offer_expired`, `assignment_version_conflict`, or `idempotency.key_reuse`. |
| `/v1/rider/assignments/{assignment_id}/reject` | `POST` | Rider app | Assignment service | `reason_code`, `reason_note?`. | Offer removed for rider; availability returned. | Server may return `suspended` or `break`. |
| `/v1/rider/assignments/{assignment_id}/store-arrival` | `POST` | Rider app | Assignment service | `arrival_location_ref?`, `manual_reason?`. | `accepted -> arrived_at_store`. | `location_accuracy_rejected` or manual reason rejection keeps state unchanged. |
| `/v1/rider/assignments/{assignment_id}/pickup` | `POST` | Rider app | Handoff/assignment service | `handoff_fact_id`, `pickup_proof_ref?`, `defer_reason?`. | `arrived_at_store -> picked_up`. | `pickup_readiness_missing` refetches handoff facts. |
| `/v1/rider/assignments/{assignment_id}/route-start` | `POST` | Rider app | Assignment service | `navigation_app?`, `destination_ref`. | `picked_up -> en_route`. | Conflict refetches assignment. |
| `/v1/rider/assignments/{assignment_id}/customer-arrival` | `POST` | Rider app | Assignment service | `arrival_location_ref?`, `manual_reason?`. | `en_route -> arrived_at_customer`. | `location_accuracy_rejected` or conflict keeps state unchanged. |
| `/v1/rider/assignments/{assignment_id}/otp-pod` | `POST` | Rider app | Proof service | `otp_entry_ref`, `challenge_id`, `proof_metadata`, `location_ref?`. | `delivered_pending_validation` then server-selected terminal or review state. | OTP/proof errors return next eligible action. |
| `/v1/rider/assignments/{assignment_id}/proof-alternate` | `POST` | Rider app | Proof/V2-038 service | `reason_code`, `proof_object_ref`, `integrity_metadata`, `location_ref?`. | Server-selected support/review/terminal state. | `proof_support_required` creates support case. |
| `/v1/rider/assignments/{assignment_id}/exception` | `POST` | Rider app | V2-038 service | `exception_reason`, `proof_object_ref?`, `location_ref?`. | Server-selected reattempt/RTO/manual-review/cancel state. | Support-required or conflict route returned. |
| `/v1/rider/assignments/{assignment_id}/return-to-store` | `POST` | Rider app | Assignment/handoff service | `handoff_fact_id`, `return_proof_ref?`. | `rto_initiated -> returned_to_store`. | Conflict routes to support-required case. |
| `/v1/rider/location-samples` | `POST` | Rider app | Location ingestion service | `samples[]` with accuracy/runtime/permission metadata. | Accepted sample ids and liveness status. | Rejected samples never block mutation unless gate requires location. |
| `/v1/rider/device-health` | `POST` | Rider app | Device-health service | `self_test_results`, `runtime_mode`, `permission_states`, `battery_optimization_state`. | Device eligibility and reason codes. | Failed eligibility blocks online state. |
| `/v1/rider/offline-queue/replay` | `POST` | Rider app | Assignment/proof services | `queued_operations[]` with operation order, payload/request hashes, expected versions, `idempotency_key_hash` by default, and optional client operation reference. Raw opaque `Idempotency-Key` header values are replay inputs only under the owner-approved short-lived exception and never per-operation request-body fields. | Per-item dispositions. | Conflict/support-required matrix below applies. |

Idempotency behavior:

- Same `Idempotency-Key` header and same server canonical `request_hash`: return the original response, including original error.
- Same `Idempotency-Key` header with a different server canonical `request_hash`: return V2-004 `idempotency.key_reuse`; app must stop replay and show support if local evidence cannot be safely discarded. Operation IDs, client operation refs, request IDs, and correlation IDs are never replay or conflict authority.
- Local SQLite/offline queue metadata stores idempotency key hashes by default. Raw opaque `Idempotency-Key` header values may be stored only under an owner-approved short-lived replay exception when the owning API contract explicitly requires replay of the original header value; raw values must be redacted from diagnostics/support bundles/analytics/crash reports, excluded from request bodies, and purged after replay or terminal failure.
- Expected version mismatch: return `assignment_version_conflict` with current assignment state and eligible actions.
- Server-side rollback is represented only by a new server state/event. The app never compensates by mutating local terminal state.

## Events, Push, Websocket, Polling, And Deep Links

Event ownership:

- Producer for rider app events: Rider app through generated event client or backend mutation service.
- Consumer: V2-051 event registry, operations analytics dashboard, support/admin case system.
- Privacy: events may include assignment id and hashed rider id, but must not include OTP, raw phone, raw address, raw GPS, proof URL, access token, refresh token, raw `Idempotency-Key` value, or free-form customer notes.

Assignment funnel event names:

- `rider.assignment.offered`
- `rider.assignment.accepted`
- `rider.assignment.rejected`
- `rider.assignment.store_arrived`
- `rider.assignment.picked_up`
- `rider.assignment.en_route`
- `rider.assignment.customer_arrived`
- `rider.assignment.delivered_pending_validation`
- `rider.assignment.delivered`
- `rider.assignment.exception_submitted`
- `rider.assignment.rto_initiated`
- `rider.assignment.returned_to_store`
- `rider.assignment.cancelled`

Health and replay event names:

- `rider.location.sample_acknowledged`
- `rider.location.sample_rejected`
- `rider.location.liveness_stale`
- `rider.device.self_test_completed`
- `rider.device.production_eligibility_changed`
- `rider.offline_queue.item_queued`
- `rider.offline_queue.replay_attempted`
- `rider.offline_queue.item_accepted`
- `rider.offline_queue.item_rejected`
- `rider.offline_queue.support_required`
- `rider.privacy.redaction_violation_detected`

Common event schema:

```json
{
  "event_name": "rider.assignment.accepted",
  "schema_version": 1,
  "event_id": "string",
  "tenant_id": "string",
  "assignment_id": "string",
  "rider_id_hash": "string",
  "client_operation_ref": "string",
  "assignment_state": "accepted",
  "availability_state": "active_delivery",
  "runtime_mode": "foreground_service",
  "timestamp": "ISO-8601",
  "privacy_class": "delivery_operations"
}
```

Websocket:

- Topic: `tenant/{tenant_id}/rider/{rider_id}/assignments`.
- Message schema: `event_id`, `schema_version`, `assignment_id`, `assignment_version`, `event_type`, `created_at`.
- The app must treat every message as a refetch trigger, not as state.
- On reconnect, the app calls `/v1/rider/pending-feed?since_event_id={last_acknowledged_event_id}` and then resumes polling until websocket health is restored.

Polling:

- Endpoint: `/v1/rider/pending-feed`.
- Response: `server_time`, `assignments[]`, `availability`, `unread_support_cases[]`, `last_event_id`.
- Polling interval and stale thresholds are blocked by `BD-015-002`.

Allowed push payload fields:

- `notification_id`
- `event_type`
- `schema_version`
- `tenant_id`
- `recipient_user_id`
- `assignment_id`
- `priority`
- `ttl_seconds`
- `deep_link`
- `created_at`

Allowed push event types:

- `assignment_offered`
- `assignment_updated`
- `assignment_cancelled`
- `proof_support_required`
- `offline_queue_attention_required`
- `force_upgrade_required`
- `permission_action_required`

Push handling:

- Expired TTL: discard payload, navigate to home, refetch pending feed.
- Duplicate notification id: ignore duplicate side effects and refetch once.
- Auth failure: navigate to login, then refetch intended route after authentication.
- Assignment no longer eligible: show server state on assignment detail or home if not visible.

Deep links allowed:

- `zapna-rider://home`
- `zapna-rider://assignments/{assignmentId}`
- `zapna-rider://assignments/{assignmentId}/pickup`
- `zapna-rider://assignments/{assignmentId}/otp`
- `zapna-rider://assignments/{assignmentId}/rto`
- `zapna-rider://queue/{operationId}`
- `zapna-rider://permissions/location`
- `zapna-rider://permissions/battery`
- Mapped HTTPS app links for the same routes.

Deep-link resolver output:

```json
{
  "route": "/assignments/{assignmentId}/otp",
  "requires_auth": true,
  "requires_assignment_refetch": true,
  "required_eligible_action": "submit_otp_pod",
  "fallback_route": "/assignments/{assignmentId}",
  "safe_message_key": "rider.route.no_longer_available"
}
```

## Auth, Session, And Device Posture UX

- Route guards must block every authenticated route until bootstrap confirms session, role, tenant, rider id, device id, minimum version, runtimeVersion, generated-client compatibility, and device posture.
- Refresh races must use a single-flight refresh lock. Pending requests wait for the refresh result and then retry once if the request is safe and idempotent.
- Force logout clears query cache, SecureStore session material, offline non-proof state, push token binding, and websocket subscriptions. Pending encrypted proof queue items remain inaccessible until re-authentication by the same rider/device or support recovery.
- App-integrity failure routes to `/permissions/native-runtime-blocked` or `/force-upgrade` with no assignment actions enabled.
- SecureStore key migration must be versioned. Migration failure locks protected routes and reports `rider.device.self_test_completed` with failure reason.

## Mobile Platform, Location, And Battery Rules

Location collection:

- Starts only when the rider is server-online or has an active assignment.
- Stops after the server confirms offline or a terminal assignment state.
- Requires precise location for production assignment eligibility. Approximate-only location sets availability to `permission_blocked`.
- Must never write raw latitude/longitude to production logs, metrics, crash breadcrumbs, analytics, push payloads, or support summaries.
- Sampling cadence, accuracy threshold, stale threshold, and purge duration are blocked by `BD-015-002`.

Android production rules:

- Production online eligibility requires native runtime mode `foreground_service`.
- Foreground service notification must clearly state active delivery tracking when location is being collected.
- Managed-only `expo-location` + `expo-task-manager` mode is allowed for foreground internal testing only and reports `location_runtime_mode=foreground_test`.
- Background `expo-task-manager` handlers, `expo-background-task` jobs, background notifications, and background sync are best-effort. Assignment-critical state requires foreground websocket, polling fallback, and launch-time reconciliation against server state.
- If app process is killed, the app cannot claim success. On next launch it must authenticate, refetch assignment, reconcile pending queue, and disable actions until reconciliation completes.
- OEM battery onboarding is required before production online eligibility, but opening OEM settings is not enough. Device-lab pass criteria are blocked by `BD-015-002`.

iOS rules:

- iOS internal evidence may cover TestFlight/internal launch, login, push, deep link, foreground assignment flow, SecureStore persistence, and foreground location warning.
- iOS production assignment remains disabled by flag and route guard until `BD-015-005` production rollout approval explicitly includes iOS.

## OTP, POD, Proof Alternate, And Fraud Controls

- OTP generation and challenge policy are owned by the accepted delivery-proof backend and V2-026 identity/session controls.
- The app accepts OTP input only on `arrived_at_customer` and only when the latest server state includes `submit_otp_pod` in `eligible_actions`.
- OTP input is submitted as an ephemeral value; it is never persisted to durable local storage, logs, analytics, crash breadcrumbs, push payloads, or support case summaries.
- OTP/POD requests must bind `assignment_id`, `rider_id`, `device_id`, `challenge_id`, expected assignment version, and server-issued challenge timestamp. Optional operation/correlation refs are recorded only for diagnostics.
- OTP expiry, attempt threshold, replay window, and manual-review thresholds are blocked by `BD-015-003`.
- Wrong OTP attempts return server error codes and remaining eligible actions. After server says attempts are exhausted, the app may show proof alternate only if returned in `eligible_actions`.

Proof alternate must include:

- Structured reason code.
- Signed upload object reference.
- Capture timestamp.
- Assignment id.
- Optional client operation reference.
- Device id.
- Integrity metadata from camera/session runtime.
- Location reference when available and accepted.
- User-visible statement that support/backend will validate the proof.

Proof authenticity controls:

- Proof upload must use V2-029 signed upload and object authorization.
- The app must submit integrity metadata, not raw verification claims.
- Server validates tamper signals, replay binding, duplicate object reference, assignment ownership, and proof freshness.
- Rejection/support-required/manual-review routing criteria are blocked by `BD-015-003`.

Supported exception reasons:

- `customer_not_reachable`
- `customer_absent`
- `customer_refused`
- `unsafe_location`
- `address_wrong`
- `otp_unavailable`
- `payment_method_unsupported`
- `store_or_operator_requested_return`

The app submits the structured exception and optional proof. V2-038 decides whether the next state is reattempt, RTO, failed manual review, refund/restock workflow, cancellation, or support-required case.

## Offline Proof Queue

Queue item schema:

```json
{
  "queue_item_id": "string",
  "client_operation_ref": "string",
  "idempotency_key_hash": "sha256:ab12...",
  "replay_header_exception_ref": null,
  "assignment_id": "string",
  "assignment_version": 42,
  "intended_mutation": "submit_proof_alternate",
  "request_hash": "server-canonical-string",
  "original_timestamp": "ISO-8601",
  "encrypted_payload_ref": "string",
  "local_evidence_ref": "string",
  "upload_object_ref": "string",
  "retry_count": 0,
  "queue_status": "queued",
  "last_error_code": null,
  "server_disposition": null
}
```

The queue may store:

- Optional client operation reference.
- `Idempotency-Key` header hash-by-default for local SQLite/offline queue metadata.
- Short-lived replay header exception reference only when the owning API contract explicitly requires replay of the original raw opaque `Idempotency-Key` header value and the owner-approved exception is active.
- Assignment id.
- Intended mutation.
- Original timestamp.
- Encrypted payload reference.
- Upload object reference.
- Retry count.
- Queue status.
- Server error/disposition summary.

The queue must not store:

- Raw OTP.
- Raw token.
- Raw push token.
- Unencrypted proof photo.
- Raw customer phone/address.
- Raw opaque `Idempotency-Key` header values outside the owner-approved short-lived replay exception, or in diagnostics/support bundles/analytics/crash reports/request bodies.
- Final delivered/RTO state asserted by the client.

Queue states:

- `queued`
- `upload_pending`
- `syncing`
- `server_accepted_pending_validation`
- `accepted`
- `rejected_retryable`
- `rejected_terminal`
- `support_required`
- `purged`

Replay rules:

- Replay preserves the optional client operation reference, `idempotency_key_hash`, server canonical `request_hash`, and original timestamp.
- Replay may use a raw opaque `Idempotency-Key` header value only under the owner-approved short-lived replay exception when the owning API contract explicitly requires original header replay. The raw value remains out of request bodies, diagnostics, support bundles, analytics, and crash reports and is purged immediately after accepted replay, rejected replay, or terminal failure.
- Replay must upload missing proof objects before state mutation replay.
- Replay sends items in original assignment/action order for the same assignment.
- Replay pauses on `idempotency.key_reuse`, `assignment_version_conflict`, `proof_support_required`, or auth/device-posture failure.
- Queue retry/backoff, max retry count, max age, and purge timing are blocked by `BD-015-004`.

Conflict matrix:

| Server state during replay | Queue item | Server response | App behavior |
|---|---|---|---|
| Same assignment version and eligible action | Any queued mutation | Accept or reject by normal validation. | Show returned state/disposition. |
| Newer assignment version but action still eligible | Any queued mutation | `assignment_version_conflict` with current eligible action. | Refetch, prompt rider to retry using current state if server allows. |
| Assignment terminal delivered by same operation | Duplicate replay | Original success response. | Mark queue item `accepted` and purge when allowed. |
| Assignment terminal by different operation | Proof/exception replay | `proof_support_required` or terminal rejection. | Create/display support case; block online eligibility if required. |
| Assignment cancelled/reassigned | Any replay | `assignment_state_invalid` with current state. | Stop replay and route to support if proof object exists. |
| Upload object expired/missing | Proof replay | `proof_required` or `proof_rejected`. | Request re-upload if possible; otherwise support-required. |

Support-required queue item:

- Creates or links a support case with `case_type=offline_replay_support_required`.
- Blocks production online eligibility until the support case is closed or server returns a non-blocking disposition.
- Shows rider-safe summary and next action.
- Exposes sanitized support fields: queue item id, assignment id, client operation reference, intended mutation, timestamps, retry count, last error code, disposition, proof object ref, device health snapshot id.
- Never exposes raw OTP, raw coordinates, raw tokens, or unscoped proof URLs.

## Support And Admin Operations

Required admin/support surfaces:

- `/admin/rider-ops/assignments/{assignment_id}` for dispatch status, stale liveness, eligible actions, and support case links.
- `/admin/rider-ops/queue/{queue_item_id}` for support-required queue disposition.
- `/admin/rider-ops/devices/{device_id}` for device self-test, runtime mode, battery optimization state, app version, and push token state.
- `/admin/rider-ops/cases/{case_id}` for proof/support workflow.

Capabilities:

- `rider_ops.assignment.read`
- `rider_ops.device.read`
- `rider_ops.support_case.read`
- `rider_ops.support_case.resolve`
- `rider_ops.proof.scoped_read`
- `rider_ops.location.scoped_read`
- `rider_ops.flag.rollback`

Operator override rules:

- No support/admin surface may directly mark an assignment delivered unless the backend exposes an audited, case-bound, server-owned override action approved by V2-038 and retention/audit owners.
- Any override must require reason code, case id, actor id, before/after state, customer-impact classification, and notification effect.
- If override ownership is not approved, the only support action is escalation and rider/customer communication through existing backend workflows.

Audit logs:

- `rider_action_audit`: rider id, assignment id, action, client operation reference, request hash, result, error code, device id, created at.
- `support_case_audit`: actor id, case id, capability, viewed fields class, action, before/after disposition, reason, created at.
- `flag_change_audit`: actor id, flag name, scope, old value, new value, reason, ticket, created at.
- `privacy_access_audit`: actor id, case id, data class, legal basis/capability, retention class, created at.

Support staffing, SLA, hours, escalation, and incident workflow thresholds are blocked by `BD-015-005`.

## Security And Privacy

Data inventory for app-store and privacy disclosures:

| Data class | Purpose | App-store disclosure mapping | User/support visibility | Restrictions |
|---|---|---|---|---|
| Precise location | Active delivery routing, liveness, proof context. | Location collected for app functionality and delivery operations. | Rider sees permission/device status; support sees scoped recency unless approved case grants raw access. | No raw coordinates in logs/analytics/crashes/push. |
| Proof photo/object | Delivery proof/manual review. | Photos/media or user content for app functionality. | Rider sees submitted status; support sees scoped proof only with capability. | Signed object URLs only; no unscoped browsing. |
| OTP metadata | Delivery proof validation. | App functionality/security metadata. | Rider sees validation result only; support never sees raw OTP. | Raw OTP not stored or logged. |
| Device health | Runtime eligibility, push, foreground service, battery state. | Device identifiers/diagnostics for app functionality. | Rider and support see sanitized device state. | Device id is scoped to tenant/rider/device binding. |
| Assignment events | Operations analytics and audit. | App activity/diagnostics. | Dashboards use aggregate or role-scoped views. | Analytics allowlist only. |
| Support cases | Operational recovery. | Customer support/app functionality. | Case-scoped access only. | Audit every sensitive read. |

Negative privacy requirements:

- Push payloads cannot contain OTP, raw phone, raw address, raw GPS, proof URL, access token, refresh token, or customer free-form notes.
- Analytics cannot contain raw location, raw phone, raw address, raw OTP, raw tokens, raw opaque `Idempotency-Key` header values, or unscoped proof URLs.
- Crash breadcrumbs cannot include request/response bodies for OTP, proof, location, tokens, or raw opaque `Idempotency-Key` header values.
- Logs must redact assignment proof object URLs, auth headers, upload signatures, phone, address, OTP, raw coordinates, and raw opaque `Idempotency-Key` header values.
- Diagnostics, support bundles, and support exports must aggregate or case-scope data, redact raw opaque `Idempotency-Key` header values, and honor retention/deletion rules approved by V2-052.

## Analytics, KPIs, And Dashboards

Dashboard owners:

- Assignment funnel and SLA: Delivery operations analytics owner.
- Location/liveness and device health: Mobile platform owner.
- Offline queue and support-required cases: Support operations owner.
- Privacy redaction violations: Security/privacy owner.

Operational KPIs:

- Offer acceptance rate.
- Offer rejection rate by reason.
- Pickup completion time.
- En-route to customer-arrival time.
- OTP/POD success rate.
- Proof alternate rate.
- Proof support-required rate.
- Customer unavailable/RTO rate.
- Offline queue depth and age buckets.
- Replay accepted/rejected/support-required rates.
- Liveness stale rate.
- Foreground service uptime during active delivery.
- App-kill recovery count.
- Device eligibility failure rate by OEM/device class.
- Privacy redaction violation count.

Analytics allowlist:

- Event name.
- Schema version.
- Tenant id.
- Assignment id.
- Hashed rider id.
- Client operation reference.
- Assignment state.
- Availability state.
- Reason code enum.
- Error code enum.
- Runtime mode enum.
- Device class enum.
- Network state enum.
- Queue status enum.
- Retry count.
- Age bucket.
- Timestamp.

Analytics denylist:

- Raw OTP.
- Raw customer phone.
- Raw address.
- Raw latitude/longitude.
- Raw proof URL.
- Access token.
- Refresh token.
- Push token.
- Customer free-form notes.
- Upload signature.

Every analytics fixture must assert both the allowlist and the denylist.

## Feature Flags, Rollout, Rollback, And Monitoring

All flags default to `false` in production and require audited approval before enablement.

| Flag | Owner | Default | Enables | Rollback action |
|---|---|---|---|---|
| `rider_app_internal_preview_enabled` | Release owner | `false` | Internal non-production build access. | Set false and revoke preview channel. |
| `rider_app_production_binary_submit_enabled` | Release owner | `false` | Production binary submission workflow. | Set false and halt submission/review. |
| `rider_app_live_assignment_enabled` | Operations owner | `false` | Live production assignment feed/actions. | Set false; app routes to disabled state and refetches. |
| `rider_location_foreground_service_enabled` | Mobile platform owner | `false` | Android foreground service production mode. | Set false; online eligibility blocked. |
| `rider_background_location_production_enabled` | Security/privacy owner | `false` | Production background location. | Set false; background location stops. |
| `rider_otp_pod_enabled` | Proof/backend owner | `false` | OTP/POD submission. | Set false; server eligible actions remove OTP path. |
| `rider_proof_alternate_enabled` | Proof/backend owner | `false` | Proof alternate route. | Set false; route hidden unless support-required returned. |
| `rider_offline_replay_enabled` | Mobile/backend owner | `false` | Offline queue replay. | Set false; replay pauses and support path remains visible. |
| `rider_ios_production_assignment_enabled` | Release/security owner | `false` | iOS production assignment. | Set false; iOS route guard disables assignments. |

Enablement order:

1. Approve dependency contracts and blocked decisions.
2. Enable internal preview build.
3. Enable production binary submission only after privacy/app-store evidence.
4. Enable foreground service/device eligibility for an internal production-like cohort.
5. Enable OTP/proof/offline replay for controlled cohort.
6. Enable live assignment for staged cohorts.
7. Consider iOS production assignment only after separate iOS evidence and approval.

Rollback order:

1. Disable `rider_app_live_assignment_enabled`.
2. Disable `rider_background_location_production_enabled`.
3. Disable `rider_location_foreground_service_enabled`.
4. Disable `rider_otp_pod_enabled`, `rider_proof_alternate_enabled`, and `rider_offline_replay_enabled` if proof or replay errors triggered rollback.
5. Force pending-feed refetch and route riders to disabled/support-safe state.
6. Pause app-store phased rollout or revoke staged release if release owner confirms binary risk.
7. Open incident and export audit/event evidence.

Monitoring alerts:

- Live assignment error rate above approved threshold.
- Version conflict rate above approved threshold.
- OTP invalid/exhausted spike above approved threshold.
- Proof support-required spike above approved threshold.
- Offline queue depth/age above approved threshold.
- Location liveness stale above approved threshold.
- Foreground service crash or stop above approved threshold.
- Push/deep-link stale fallback spike above approved threshold.
- Privacy redaction violation greater than zero.

Numerical thresholds for rollout cohorts, halt criteria, and support staffing are blocked by `BD-015-005`.

## Production Gates

No production gate may pass while a blocked decision remains open.

| Gate | Required evidence | Approvers | Pass criteria | Rollback/halt criteria |
|---|---|---|---|---|
| Dependency contract gate | Approved versions and fixtures for V2-004, V2-005, V2-011, V2-014, V2-016, V2-026, V2-029, V2-038, V2-048, V2-050, V2-051, V2-052. | Backend owner, mobile owner, release owner. | `BD-015-001` closed and fixtures passing. | Any dependency owner withdraws approval or generated-client compatibility fails. |
| API/event fixture gate | Contract tests for every endpoint, error envelope, websocket topic, push payload, pending feed, deep-link resolver, and analytics event. | Mobile owner, backend owner, QA owner. | All required tests pass with no skipped required fixture. | Any state-changing mutation lacks fixture or conflict assertion. |
| Location/background/battery gate | Device-lab evidence for every required Android device class and location runtime mode. | Mobile owner, security/privacy owner, release owner. | `BD-015-002` closed and thresholds passing. | Stale liveness, foreground service, battery, app-kill, or permission downgrade failures exceed approved threshold. |
| OTP/proof fraud gate | OTP/proof fixtures for expiry, attempts, replay, tamper, liveness, manual review, and fraud metrics. | Proof/backend owner, security/privacy owner, operations owner. | `BD-015-003` closed and all negative tests pass. | Any replay/forgery accepted outside approved server disposition. |
| Offline replay/support gate | Queue conflict matrix tests, retry/backoff tests, purge tests, support case handoff, and admin audit evidence. | Mobile owner, backend owner, support owner. | `BD-015-004` closed and support-required SLA path approved. | Any support-required item cannot be viewed, audited, or resolved. |
| Privacy/app-store gate | Apple privacy details, Google Play Data safety, background-location declaration, foreground-service declaration, prominent disclosure, privacy policy, testing-track evidence. | Security/privacy owner, release owner, legal/privacy approver. | `BD-015-006` closed and store evidence attached. | Privacy disclosure mismatch or redaction violation. |
| Operations rollout gate | Support staffing, on-call escalation, runbooks, incident workflow, dashboard alerts, staged cohort plan, rollback drill. | Operations owner, support owner, release owner. | `BD-015-005` closed and rollback drill completed. | Staffing below threshold, alert owner missing, rollback drill failure, or incident open. |

## App-Store Evidence Checklist

Required before public release:

- Apple privacy details mapped to the data inventory in this spec.
- Google Play Data safety mapped to the data inventory in this spec.
- Background-location declaration with active-delivery purpose and prominent disclosure.
- Android foreground-service declaration and notification copy.
- Privacy policy section covering location, proof media, device diagnostics, assignment events, support cases, retention, deletion, and support access.
- TestFlight/internal evidence for iOS if iOS production assignment is requested.
- Google Play closed-testing or testing-track evidence as required for the account.
- Screenshots/video of permission prompts, foreground service notification, battery guidance, disabled production states, and force-upgrade route.
- Release approval record linking flags, runtimeVersion, generated-client version, and rollback owner.

## Device Test Matrix

Production Android assignment requires physical evidence for:

- Xiaomi/Redmi/POCO.
- OPPO/Realme.
- Vivo/iQOO.
- Samsung.
- OnePlus.
- Low-end Android with 2-3 GB RAM class.
- Current Android OS release class.

Each device class must test:

- Login and token restore.
- Notification permission and push token registration.
- Foreground service start/stop.
- Background location while active delivery is ongoing.
- App kill/restart recovery.
- Doze/battery saver.
- OEM battery guide.
- Location freshness and liveness alert.
- Deep-link cold start.
- SecureStore persistence.
- Encrypted queue reboot recovery.
- EAS Update compatibility.
- Privacy redaction scanner for logs, analytics, crash breadcrumbs, and push payloads.

iOS internal evidence must cover TestFlight/internal launch, login, push, deep link, foreground assignment flow, SecureStore persistence, and foreground location warning. iOS production assignment remains disabled until approved.

## Testing And Acceptance Criteria

Required CI/device-lab commands must exist before implementation close:

- `pnpm --filter rider-app test:unit`
- `pnpm --filter rider-app test:contracts`
- `pnpm --filter rider-app test:e2e:offline-queue`
- `pnpm --filter rider-app test:e2e:push-deeplink`
- `pnpm --filter rider-app test:privacy-redaction`
- `pnpm --filter rider-app test:device-health`
- `pnpm --filter rider-app build:development`
- `pnpm --filter rider-app build:preview`
- Device-lab runbook command or job for each Android class in the matrix.

Acceptance criteria:

| Area | Fixture/test | Expected outcome |
|---|---|---|
| Generated client | Every endpoint in the API table has success, stable error, idempotency duplicate, idempotency conflict, and assignment-version conflict fixtures. | All requests use generated client; no ad hoc HTTP transport; expected envelopes match this spec. |
| Lifecycle transitions | Legal and forbidden transition fixtures. | Legal transitions return server state; forbidden transitions return stable errors and do not mutate local terminal state. |
| Auth/session/device posture | Refresh race, force logout, app integrity failure, SecureStore migration failure. | Protected routes locked or recovered exactly as specified; no stale assignment action remains enabled. |
| Location/background | Permission downgrade, app kill, foreground service stop, stale liveness, approximate location, battery saver. | Production eligibility is blocked or restored only by server/device-health response; thresholds use closed `BD-015-002` values. |
| OTP/proof | Valid OTP, expired OTP, attempts exhausted, replayed challenge, duplicate proof object, tampered proof metadata, proof support-required. | Server-selected disposition displayed; raw OTP never persisted; proof fraud tests use closed `BD-015-003` values. |
| Offline replay | Conflict matrix, upload expiry, duplicate operation, terminal reassignment, support-required handoff, queue purge, hash-by-default idempotency metadata, and narrow raw-header replay exception. | Per-item dispositions match matrix; queue persistence stores `idempotency_key_hash` by default; any contract-required raw header exception is owner-approved, short-lived, redacted from diagnostics/support bundles/analytics/crash reports, excluded from request bodies, and purged after replay or terminal failure; blocked online eligibility when support-required; retry/purge uses closed `BD-015-004` values. |
| Support/admin | Case-scoped access, capability denial, support resolution, audit log, forbidden direct delivered override. | Unauthorized access denied; audit rows written; direct delivery override unavailable unless approved owner contract exists. |
| Push/deep links | Cold start, expired TTL, duplicate notification, auth failure, stale assignment, schema mismatch. | Resolver authenticates/refetches/falls back safely; no payload state mutation. |
| Analytics/privacy | Allowlist/denylist scanner on events, logs, metrics, crash breadcrumbs, push payloads, diagnostics, and support bundles. | Denylisted fields absent, including raw opaque `Idempotency-Key` header values; any privacy redaction violation fails CI and blocks release. |
| Rollout/rollback | Flag enablement order, rollback order, force-upgrade, phased release pause. | Flags default off; audited changes recorded; rollback routes riders to disabled/support-safe state. |
| App-store evidence | Privacy declarations, prominent disclosure, Data safety, foreground-service declaration, testing-track evidence. | Evidence attached before public release; mismatch blocks production gate. |

No acceptance criterion may be marked passed using mocked production thresholds while the corresponding blocked decision remains open.

## BLOCKED DECISION BD-015-001 - Dependency Readiness And Version Alignment

Owner: Release owner with V2-004, V2-005, V2-011, V2-014, V2-016, V2-026, V2-029, V2-038, V2-048, V2-050, V2-051, and V2-052 owners.

Required decision: Approve exact dependency versions, generated client version, schema versions, event registry entries, retention classes, flag registry entries, and compatibility matrix consumed by V2-015.

Engineering gate: No live engineering start, production binary submission, or production rider assignment traffic until this approval is recorded and contract fixtures pass.

## BLOCKED DECISION BD-015-002 - Location, Background, Battery, And Liveness Thresholds

Owner: Mobile platform owner with security/privacy and operations owners.

Required decision: Approve production location sampling cadence, accuracy threshold, stale-liveness threshold, polling interval, app-kill recovery timing, OEM battery eligibility pass criteria, background failure fallback timing, and location purge windows.

Engineering gate: No Android production online eligibility, background location production mode, or liveness SLA claim until approved values are encoded in config and device-lab tests.

## BLOCKED DECISION BD-015-003 - OTP/Proof Fraud Thresholds

Owner: Proof/backend owner with security/privacy and operations owners.

Required decision: Approve OTP expiry, max failed attempts, replay window, challenge binding policy, proof freshness window, tamper/liveness signals, manual-review thresholds, fraud metric thresholds, and rider/customer messaging for failures.

Engineering gate: No production OTP/POD or proof alternate enablement until approved values are encoded in backend fixtures and mobile contract tests.

## BLOCKED DECISION BD-015-004 - Offline Replay Retry, Purge, And Support SLA

Owner: Mobile platform owner with backend assignment/proof and support owners.

Required decision: Approve queue retry/backoff schedule, max retry count, max queue age, purge timing after acceptance/rejection/support closure, support-required SLA, and rider online-eligibility recovery criteria.

Engineering gate: No production offline replay enablement until conflict matrix, support handoff, audit, and purge tests pass with approved values.

## BLOCKED DECISION BD-015-005 - Production Rollout, Support Staffing, And Incident Thresholds

Owner: Operations owner with support, release, and mobile platform owners.

Required decision: Approve staged rollout cohorts/percentages, halt thresholds, support staffing level and hours, on-call escalation, incident workflow, dashboard alert thresholds, and rollback drill evidence.

Engineering gate: No public app-store release, live assignment flag, or staged production cohort until approved staffing and rollout evidence is attached.

## BLOCKED DECISION BD-015-006 - Server Retention, Raw Data Access, And Privacy Disclosure Approval

Owner: Security/privacy owner with legal/privacy, support, analytics, and V2-052 retention owners.

Required decision: Approve server retention durations, purge schedules, deletion behavior, raw location/proof access classes, support export rules, Apple privacy details, Google Play Data safety mapping, privacy policy language, and case-scoped access policy.

Engineering gate: No production collection of raw location/proof evidence, no raw support browsing, and no public store release until approved retention/privacy evidence is attached.

## Repair Traceability

| Packet item | Resolution in this spec |
|---|---|
| B1 state-changing API contracts | Added versioned endpoint table, common request/response/error envelopes, idempotency, conflicts, and compensation rules. |
| B2 production gates undefined | Added production gates, app-store checklist, feature flags, rollout/rollback, approvers, pass criteria, and blocked decisions. |
| B3 location/background/battery nondeterminism | Added platform rules, device matrix, device-health contract, and blocked threshold decision. |
| B4 offline proof replay conflicts | Added queue schema, replay rules, conflict matrix, support-required contract, audit, and blocked retry/SLA decision. |
| B5 OTP/proof anti-replay/anti-forgery | Added OTP binding, proof schema, fraud controls, server validation failures, and blocked security thresholds. |
| B6 support/admin visibility | Added roles, capabilities, admin routes, case workflow, audit logs, and override restrictions. |
| B7 broad acceptance/tests | Replaced broad criteria with fixture-oriented acceptance table and required CI/device-lab commands. |
| H1 external dependency fan-out | Added dependency compatibility matrix and blocked dependency readiness decision. |
| H2 auth/device posture delegation | Added local route/session failure behavior, refresh race, force logout, app-integrity failure, and SecureStore migration rules. |
| H3 notification/deep-link field-only contracts | Added push event types, TTL/duplicate/auth handling, websocket/pending-feed contract, and deep-link resolver output. |
| H4 privacy disclosures not mapped | Added data inventory, privacy disclosure mapping, redaction requirements, and privacy/app-store gate. |
