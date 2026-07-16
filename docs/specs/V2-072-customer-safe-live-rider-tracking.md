spec_id: V2-072
title: Customer-Safe Live Rider Tracking
status: Rich-commerce extension contract; local synthetic implementation allowed; production blocked on explicit privacy and retention approval
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: BLOCK_NOT_PRODUCTION_READY
updated_at: 2026-07-13

# V2-072: Customer-Safe Live Rider Tracking

## Status

V2-072 specifies rider location-sample ingestion, freshness classification, and
one customer-safe current point for an active delivery. Schemas, synthetic
fixtures, generated clients, and local behavior may be implemented.

Production raw-sample ingestion and customer map enablement are blocked until
Security/Privacy accepts an explicit artifact covering purpose, disclosure and
consent, exact precision, raw and derived retention durations, deletion/export,
support access, incident response, and mobile foreground/background policy. No
production retention duration is authorized by this spec.

## Purpose And Authority

- V2-072 owns raw rider location samples, freshness classification, and the
  privacy-reduced customer-safe latest-point projection.
- Current V2-028 remains the authority for task assignment and delivery-task
  state. A location sample never advances, revokes, completes, or repairs a
  task.
- V2-015 is the rider client that may submit samples only when the server says
  the assigned task and collection mode are eligible.
- V2-010 consumes the customer-safe projection for the customer's own active
  order. It never receives the raw sample or a rider history.
- Push, polling, websocket, pending-feed events, map animation, and cached
  points are refetch hints or presentation only.

## Scope

- Small idempotent batches of samples from an authorized rider's currently
  assigned delivery task.
- Server validation of assignment, task state/version, coordinate bounds,
  accuracy, collection time, replay, and impossible timestamps.
- Freshness buckets and a single coarsened customer-safe point while the task
  is `out_for_delivery`.
- Customer polling/refetch contract with stable unavailable/stale states.
- Operator access to the same latest safe projection for an active scoped task.
- Mandatory expiry/deletion and safe operational aggregates without location.

## Out Of Scope

- Delivery-task or order transitions, automatic dispatch, route optimization,
  route history, breadcrumbs, heatmaps, ETA, speed promises, geofencing, proof
  of delivery, fraud scoring, or rider performance scoring.
- Showing rider identity, phone, battery, exact accuracy, exact coordinates, or
  historical path to the customer.
- Collecting a rider's location without an active eligible assignment.
- 3PL tracking, multi-stop/batched routes, support browsing of raw points, or
  indefinite retention.
- Production background location until V2-015 platform evidence and the privacy
  approval named in this spec both pass.

## Dependencies And Consumers

| Spec | Relationship |
|---|---|
| V2-004 | API envelope, Postgres/RLS, idempotency, request context, workers, and problem responses. |
| V2-026 | Rider/customer authorization, object predicates, support restrictions, and audit. |
| V2-050 | `/v1` routes, OpenAPI, generated clients, old-client compatibility, and rollout metadata. |
| V2-028 | Supplies canonical assignment, task state/version, order link, and terminal-state facts. |
| V2-015 | Collects permitted device samples and submits them with the generated rider client. |
| V2-010 | Renders only the customer-safe latest-point response for the customer's own order. |
| V2-011 | May emit a privacy-safe `tracking_refetch_available` hint; it is not tracking authority. |

V2-048 is not a dependency. Tracking uses domain-owned, default-off controls.

## Module Design

The `deliverytracking` module presents one interface: ingest authorized samples,
apply a canonical task fact, and read customer-safe or operator-safe current
projections. Rider/customer/operator HTTP handlers and retention/rebuild jobs
are adapters; authorization predicates, ordering, coarsening, freshness,
visibility, and retention rules are not duplicated in clients or handlers.

Postgres is local-substitutable. V2-028 task state is an owned-module port with
production and in-memory adapters when not in-process. The clock is a private
internal seam with system and deterministic test adapters; coordinate
coarsening remains pure in-process implementation. Tests cross the module
interface and assert accepted/rejected batches, privacy-safe projections,
assignment changes, freshness, terminal hiding, deletion, and rebuild behavior.

## Data Model And Projection Rules

| Record | Required purpose and fields |
|---|---|
| `rider_location_sample` | Tenant/outlet derived from task, task ID/version, assigned rider ID, device sample sequence, exact point, accuracy meters, source, collected/received timestamps, batch/idempotency ref, and mandatory `expires_at`. |
| `delivery_tracking_projection` | Task/order ID, task version/state, latest accepted sample ref, freshness, coarsened point, observed timestamp, projection version, and visibility state. It contains no rider profile facts. |
| `delivery_tracking_event` | Safe lifecycle facts such as collection started/stopped, sample rejected reason, freshness changed, projection hidden, and deletion completed; never coordinates. |

Sample acceptance rules:

- The authenticated rider must be the current V2-028 assignee.
- Task state must be `picked_up` or `out_for_delivery`; customer visibility is
  allowed only for `out_for_delivery`.
- Latitude/longitude must be valid, `accuracy_meters` positive and within the
  approved collection policy, `collected_at` cannot be materially in the
  future, and stale samples cannot replace a newer accepted sample. Accepted
  points are converted to signed integer microdegrees with deterministic
  rounding before persistence.
- `(task_id, rider_id, device_sample_sequence)` is unique. Batch replay returns
  the prior acceptance/rejection result.
- The customer point is deterministically coarsened to at least a 100-metre
  grid, delayed by the approved safety interval, and exposes only the latest
  point. The accepted privacy artifact may require coarser precision or longer
  delay; it may not silently authorize finer precision.
- Projection visibility ends immediately when the task leaves
  `out_for_delivery`, assignment changes, the tracking guard closes, or the
  sample becomes stale.

Freshness from server receipt time:

| Age | Customer result |
|---|---|
| `0-30 seconds` | `fresh`; safe point may be returned after the safety delay. |
| `31-120 seconds` | `delayed`; latest safe point may be returned with delayed copy. |
| `121-300 seconds` | `stale`; point is hidden and refetch may continue. |
| `over 300 seconds` | `unavailable`; point remains hidden. |

Freshness does not change V2-028 task state or imply delivery progress.

## HTTP Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/rider/delivery-tasks/{task_id}/location-samples` | Submit at most 20 ordered samples for the rider's current assignment. Requires `Idempotency-Key` and expected task version. |
| `GET` | `/v1/customer/orders/{order_id}/live-tracking` | Read one customer-safe current projection or a stable unavailable state for the customer's own order. |
| `GET` | `/v1/operator/delivery-tasks/{task_id}/live-tracking` | Read the latest safe projection and collection health for an active scoped task. |

The customer response contains only:

```text
availability
task_state
safe_lat (nullable)
safe_lng (nullable)
observed_at (nullable)
freshness
refetch_after_ms
projection_version
```

It must not contain rider ID/name/phone, raw sample ID, raw coordinates,
accuracy, heading, speed, battery, device ID, path, pickup/store history, or
internal rejection reason.

Stable problems/results include:

```text
tracking.disabled
tracking.not_started
tracking.not_visible
tracking.assignment_changed
tracking.task_version_conflict
tracking.sample_invalid
tracking.sample_out_of_order
tracking.stale
tracking.unavailable
```

## Roles And Capabilities

| Actor | Allowed behavior |
|---|---|
| Assigned rider | Submit samples for the current eligible task only. |
| Customer | Read the safe latest projection for their own active order only. |
| Operator | Read safe projection/collection-health state for an active task in the scoped outlet. |
| Support | Safe reason codes only under a case/object predicate; no raw coordinate access. |
| Expiry worker | Delete raw and derived location data according to the accepted retention artifact. |

Intended capabilities are `delivery_tracking.sample.write`,
`delivery_tracking.self.read`, and `delivery_tracking.operator.read`; V2-026
owns registration and enforcement.

## Domain Guards And Production Block

| Guard | Default | Effect |
|---|---|---|
| `delivery_tracking.ingest.enabled` | off | Allows sample ingestion for an approved environment/outlet. |
| `delivery_tracking.customer_projection.enabled` | off | Allows customer-safe latest-point reads. |
| `delivery_tracking.operator_projection.enabled` | off | Allows operator safe-projection reads. |
| `delivery_tracking.background_collection.enabled` | off | Allows V2-015 approved background collection only after mobile/privacy gates pass. |

All four production guards must stay off until the explicit privacy/retention
artifact is accepted. Synthetic local and CI fixtures contain no real-person
coordinates and are deleted at suite completion.

Guard disablement immediately hides customer/operator projection reads and
stops new ingestion. It must not stop expiry/deletion, audit, security response,
or deletion verification.

## State Machine

```text
tracking_session:
ineligible -> eligible -> collecting -> stale -> collecting
eligible -> ended
collecting -> ended
stale -> ended
```

Eligibility and end state derive from V2-028. `ended` is immediate on delivered,
failed, cancelled, revoked, assignment change, or guard closure. It does not
mutate the delivery task.

## Privacy, Retention, Failure, And Rollback

Before production enablement, Security/Privacy must approve one dated artifact
that fixes the collection purpose, foreground/background modes, consent and
disclosure, precision/accuracy policy, safety delay, raw TTL, projection TTL,
terminal purge deadline, export/deletion behavior, lawful access roles,
incident process, and accountable owner. Absence or expiry of that artifact is
a hard production block, not a value for engineers to infer.

- Exact coordinates are encrypted using the repository-approved sensitive-data
  storage pattern and excluded from logs, metrics, traces, analytics, events,
  support bundles, crash reports, screenshots, and notification payloads.
- No raw-coordinate admin endpoint exists. Direct support access is denied.
- Metrics may contain tenant/outlet, task-state bucket, freshness, acceptance
  result, and safe reason only; rider/customer/order/task IDs are forbidden
  metric labels.
- The deletion worker is fail-visible: overdue deletion blocks tracking
  production guards and raises an operational incident.

| Failure | Required behavior |
|---|---|
| Permission denied or task reassigned | Reject the batch, hide projection, and refetch canonical task state. |
| Out-of-order or duplicate sample | Preserve the newest sample; duplicate replay is idempotent. |
| Poor accuracy or invalid timestamp | Reject safely without changing task state. |
| No sample or sample becomes stale | Return delayed/stale/unavailable without inventing movement or ETA. |
| Rider loses connectivity | V2-015 may retain only the approved bounded retry queue; customer sees freshness degradation. |
| Deletion job fails | Disable production ingest/projection and alert; do not extend retention silently. |
| Rollback | Stop ingestion and hide projections immediately; continue deletion and retain only non-location audit facts under approved policy. |

## Verification Evidence Required

- Contract tests for sample batch limits, generated clients, auth, idempotency,
  expected task version, projection response allowlist, and stable errors.
- RLS/object-predicate tests for assigned/unassigned rider, own/other customer,
  same-tenant wrong outlet, support without case, and task reassignment.
- Sequence/concurrency tests for duplicate batch, out-of-order samples,
  assignment change, terminal transition, and simultaneous reads.
- Freshness/coarsening/safety-delay fixtures proving no raw or finer-than-policy
  point reaches the customer.
- Privacy tests scanning logs, events, metrics, analytics, support bundles, and
  crash fixtures for coordinates and forbidden identities.
- Expiry tests proving exact and derived location deletion, replay safety,
  overdue-deletion guard closure, and no deletion of V2-028 task/audit facts.
- Rollback tests proving ingestion/projections stop while deletion continues.
- Independent privacy and production-readiness reviews before any real rider
  or customer traffic.

## Definition Of Done

- One `deliverytracking` module interface is the caller and test surface; HTTP, retention, and rebuild adapters contain no visibility, coarsening, or retention decisions.
- Local synthetic clients can submit samples and observe deterministic
  freshness and one customer-safe point.
- V2-028 remains assignment/task-state authority and V2-015 remains the rider
  app consumer/producer.
- The customer never receives exact location, rider identity, or history.
- Production raw tracking stays blocked until the explicit privacy/retention
  artifact and mobile collection evidence are accepted.
- No ETA, routing, geofence, performance scoring, 3PL, or V2-048 dependency is
  introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-072 customer-safe live rider tracking.
- Foundation dependencies read: V2-004, V2-026, V2-050, Phase 1 workflow map, and V2 foundation usage guide.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, ETA/routing, performance scoring, 3PL, indefinite retention, and unapproved background location are excluded.
- Existing files/routes/gates extended: existing rider/customer `/v1`, delivery-task object predicates, RLS, idempotency, generated-client, worker, and safe bootstrap-status patterns.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.
