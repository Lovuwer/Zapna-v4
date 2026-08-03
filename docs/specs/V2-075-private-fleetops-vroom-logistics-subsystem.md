spec_id: V2-075
title: Private FleetOps/VROOM Logistics Subsystem
status: Implementation pending
production_readiness: Not self-approved; requires independent review and external staging evidence
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-075: Private FleetOps/VROOM Logistics Subsystem

## Purpose And Authority

V2-075 defines a private backend logistics sidecar for automatic rider
assignment advice, multi-delivery grouping, VROOM route ordering, tracking
projection, POD metadata, COD/failure/return facts, and replay/fallback. Zapna
Core remains the only authority for catalog, stock, order, payment, customer,
authentication, delivery state, and money. FleetOps is never an app dependency
and never receives customer credentials.

This is a contract specification, not a runtime implementation. A reviewed
implementation plan and ready capsules must exist before production edits;
until then this spec remains explicitly `Implementation pending`.

## Scope

- Core emits versioned, tenant/outlet-scoped commands for packed delivery work,
  rider availability, accepted assignment acknowledgements, bounded tracking, POD receipts,
  COD collection, failure, return disposition, and cancellation.
- FleetOps groups compatible active tasks and requests VROOM route advice. Its
  response is advisory and may be accepted, partially accepted, rejected, or
  superseded by Core.
- Core stores the accepted assignment/route provenance and serves rider,
  operator, and customer-safe projections through generated `/v1` clients.
- If FleetOps/VROOM is unavailable, late, invalid, or over capacity, Core uses
  V2-028's canonical deterministic fallback comparator. V2-075 does not publish
  another ordering rule. The accepted fallback remains valid until a newer
  Core-validated advisory fact is accepted.

## Forbidden Dependencies And Imports

- Apps import only the V2-050 generated client and shared session/device
  runtime. They must not import Fleetbase/FleetOps SDKs, HTTP clients, VROOM,
  OSRM, Google/MapmyIndia secrets, or donor app state machines.
- FleetOps cannot write Core order, stock, payment, customer, auth, or delivery
  tables; it consumes private commands and returns facts through this contract.
- No manual dispatch, 3PL, multi-outlet authority, wallet/settlement, raw
  location stream, or provider webhook is introduced.

## Private Boundary

The boundary is intentionally small and transport-neutral:

```text
type LogisticsPort interface {
  Sync(context.Context, SyncRequest) (SyncReceipt, error)
  Receive(context.Context, ReceiveRequest) (DecisionBatch, error)
}
```

`Sync` publishes one canonical projection for exactly one tenant, supermarket,
and outlet. `Receive` returns durable, versioned advisory/fact batches with a
cursor. HTTP, queue, outbox/inbox, leases, mTLS, retries, and storage remain
private implementation details; apps never see this port.

The interface/fake-adapter capsule must publish these concrete version-1 types;
transport adapters may serialize them but cannot widen their authority:

```text
LogisticsEnvelope {
  tenant_id, store_id, outlet_id, aggregate_id,
  aggregate: delivery_task|rider|route|assignment_advice|decision_batch|logistics_system,
  core_version, event_id, idempotency_key, occurred_at,
  schema_version: 1, kind, payload, payload_hash
}

SyncRequest { envelope: LogisticsEnvelope }
SyncReceipt {
  event_id, payload_hash,
  status: accepted|duplicate|rejected,
  accepted_core_version, persisted_at,
  problem: LogisticsProblem|null
}

ReceiveRequest {
  tenant_id, store_id, outlet_id,
  after_cursor, limit, accepted_schema_versions: [1]
}
DecisionBatch {
  batch_id, from_cursor, next_cursor, has_more,
  schema_version: 1, facts: [DecisionFact], batch_hash
}
DecisionFact {
  tenant_id, store_id, outlet_id, aggregate_id, aggregate,
  fleetops_version, decision_id, causation_event_ids,
  occurred_at, schema_version: 1, kind, payload, payload_hash
}
LogisticsProblem {
  code, retryable, expected_core_version|null,
  expected_cursor|null
}
```

All IDs are lowercase UUIDs except the opaque cursor; times are UTC RFC3339;
versions are positive integers; `ReceiveRequest.limit` is `1..100`; payload and
batch hashes are lowercase SHA-256 over canonical UTF-8 JSON. `payload` is the
closed kind-specific object below. Unknown fields, kinds, schema versions,
hashes, scopes, or non-canonical values fail closed.

Aggregate mapping is closed and validated before payload handling:

- `task_released`, `tracking_sample`, `pod_committed`, `cod_collected`,
  `delivery_failed`, `return_disposition`, and `task_cancelled` use
  `aggregate=delivery_task`, `aggregate_id=task_id`.
- `rider_availability` uses `aggregate=rider`, `aggregate_id=rider_id`.
- `assignment_acknowledged` uses `aggregate=route`,
  `aggregate_id=route_id`; the task and rider IDs are validated payload
  bindings, not alternate aggregate IDs.
- `decision_batch_acknowledged` uses `aggregate=decision_batch`,
  `aggregate_id=batch_id`, and `core_version` equal to Core's positive
  monotonic receive-cursor version for that scope.
- `fleetops_health` uses `aggregate=logistics_system` and
  `aggregate_id=outlet_id`; the envelope scope prevents cross-outlet aliasing.
- `assignment_advice` uses `aggregate=assignment_advice` and
  `aggregate_id=advice_id`; its `task_ids` remain a sorted non-empty payload
  collection and never masquerade as one task aggregate.
- `route_advice` uses `aggregate=route`, `aggregate_id=route_id`;
  `tracking_projection` uses `aggregate=delivery_task`,
  `aggregate_id=task_id`.
- `fact_rejected` and `fact_superseded` repeat the `aggregate` and
  `aggregate_id` of the source event/decision they reference.
- Every other command/fact uses the aggregate named by its task, rider, or
  route payload. Any kind/aggregate/ID mismatch is
  `logistics.aggregate_mismatch`; it is never coerced.

Cursor semantics are exact: `after_cursor` is an opaque ASCII token of at most
256 bytes scoped to `(tenant_id, store_id, outlet_id, schema_version)`.
FleetOps returns facts in stable `(fleetops_version, decision_id)` order and
retries of the same cursor return the same `batch_id`, facts, `next_cursor`,
and `batch_hash`. Core verifies and persists the entire batch and its
accept/reject results transactionally before advancing its local cursor. It
then sends one idempotent `decision_batch_acknowledged` `SyncRequest` whose
payload is `{batch_id, next_cursor, batch_hash}`. FleetOps may release that
batch only after this acknowledgement. Empty batches keep
`next_cursor = from_cursor`; invalid, expired, or wrong-scope cursors return
`logistics.cursor_invalid` and never silently reset.

## Commands And Facts

| Direction | Contract facts |
|---|---|
| Core -> FleetOps | `task_released`, `rider_availability`, `assignment_acknowledged`, `tracking_sample`, `pod_committed`, `cod_collected`, `delivery_failed`, `return_disposition`, `task_cancelled`, `decision_batch_acknowledged`. |
| FleetOps -> Core | `assignment_advice`, `route_advice`, `tracking_projection`, `fleetops_health`, `fact_rejected`, `fact_superseded`. |
| Core-owned result | `core_fallback_assignment`, `core_fallback_route`, `advice_accepted`, `advice_rejected`, `replay_receipt`. |

The closed payload schemas are:

| Kind | Required payload fields |
| --- | --- |
| `task_released` | `task_id`, `task_version`, `release_at`, `window_start`, `window_end`, `capacity_units`, `service_duration_s`, `pickup_lat_e7`, `pickup_lng_e7`, `dropoff_lat_e7`, `dropoff_lng_e7` |
| `rider_availability` | `rider_id`, `rider_version`, `available`, `capacity_units`, `start_lat_e7`, `start_lng_e7` |
| `assignment_acknowledged` | `task_id`, `route_id`, `rider_id`, `route_revision` |
| `tracking_sample` | `task_id`, `route_id`, `rider_id`, `captured_at`, `lat_e7`, `lng_e7`, `accuracy_m` |
| `pod_committed` | `task_id`, `proof_receipt_id`, `media_type`, `byte_size`, `sha256`, `captured_at`, `recipient_confirmation` |
| `cod_collected` | `task_id`, `amount_paise`, `method: cash\|store_qr`, `collected_at` |
| `delivery_failed` | `task_id`, `controlled_reason`, `failed_at`, `return_required: true` |
| `return_disposition` | `task_id`, `return_fact_id`, `returned_at`; no quantities or stock disposition |
| `task_cancelled` | `task_id`, `task_version`, `controlled_reason`, `cancelled_at` |
| `decision_batch_acknowledged` | `batch_id`, `next_cursor`, `batch_hash` |
| `assignment_advice` | `advice_id`, `input_core_versions`, `rider_id`, `task_ids`, `capacity_units`, `unassigned_task_ids` |
| `route_advice` | `advice_id`, `route_id`, `rider_id`, `route_revision`, `ordered_stops[{task_id, position}]`, `distance_m`, `duration_s`, `unassigned_task_ids` |
| `tracking_projection` | `task_id`, `route_id`, `freshness: live\|stale`, `last_sample_at`, `coarse_progress` |
| `fleetops_health` | `observed_at`, `status: healthy\|degraded\|unavailable`, `lag_ms`, `controlled_reason` |
| `fact_rejected` | `source_event_id`, `controlled_reason`, `current_version` |
| `fact_superseded` | `source_decision_id`, `superseding_decision_id`, `controlled_reason` |

Coordinates in FleetOps payloads are private scheduling inputs, never
addresses or receiver contact, and are not exposed in customer/operator
projections or as raw FleetOps app payloads. V2-028 may independently expose
the assigned rider's bounded, Core-owned frozen destination pin through the
V2-015 generated-client projection; that pin is not sourced from FleetOps.
Private scheduling coordinates are encrypted in transport/storage and
forbidden from logs, metrics, traces, receipts, and operator raw-provider
views. POD includes receipt metadata only, never media.

An advisory fact can never transition an order or delivery task. Only the Core
delivery module may commit `assigned`, `acknowledged`, `picked_up`, `out_for_delivery`,
`delivered`, `failed_return_required`, or terminal return states.

## Assignment, Routing, And Tracking Rules

- Multi-delivery advice may contain only tasks in the same outlet, compatible
  delivery window, rider capacity, and serviceability policy. Core revalidates
  every task/version before acceptance.
- VROOM route advice is a route order/distance hint, not an ETA promise. Invalid
  stops, unassigned jobs, timeout, or capacity mismatch produce a rejected
  advice fact and deterministic Core fallback.
- Tracking is foreground/battery-bounded and consented. Store coarse/freshness
  projections with short retention; do not expose raw coordinates, route
  geometry, receiver phone, or rider identity to customers.
- POD is a signed-upload receipt (type, size, hash, capture time, recipient
  confirmation) with media retention/redaction owned by the V2-029 upload
  contract. FleetOps receives metadata only.

## Security, RLS, And Privacy

- All commands and facts are tenant/outlet RLS-scoped. A service identity has
  least-privilege access to the private bridge only; no FleetOps token is
  accepted from a mobile or browser client.
- Authenticated private transport, secret rotation, replay-window checks, and
  transport encryption are required; production may use mTLS without changing
  the port. Logs/metrics/traces contain IDs, versions,
  reason codes, latency, and freshness—not addresses, phones, coordinates,
  POD media, secrets, or customer text.
- Device pairing and actor capability are validated by Core before publishing
  rider facts. Privacy cleanup revokes receiver/POD/tracking access at terminal
  state and at account deletion.

## Failure, Replay, And Recovery

- Sync is durable and idempotent. Receive cursors advance only after a batch is
  persisted; duplicate and out-of-order facts are acknowledged without replay
  side effects.
- A transient outage retries with bounded backoff. A persistent outage marks
  FleetOps stale and activates Core fallback without blocking accepted delivery
  state, COD custody, failure, return, or offline replay.
- A conflicting `core_version` produces a replay receipt with current state and
  halts the affected mobile queue until refresh. No stale success is shown.
- Operators see health, lag, fallback reason, and last accepted version, not
  private raw provider payloads. Recovery is append-only and auditable.

## Required Acceptance Evidence

1. Two riders and at least three packed tasks produce one deterministic
   multi-delivery assignment; concurrent advice/fallback/replay still has one
   accepted Core assignment revision.
2. A VROOM response with shipments, capacity, unassigned tasks, duplicate
   stops, timeout, and malformed geometry is mapped to accepted/rejected facts;
   each rejected case proves Core fallback ordering.
3. FleetOps is unavailable for a full retry window: rider apps continue with
   the accepted Core fallback, no app calls FleetOps, and recovery replay does
   not duplicate assignments or status transitions.
4. Tracking samples enforce consent, frequency, RLS, terminal deletion, coarse
   customer projection, and stale/freshness behavior.
5. Official `expo-camera` POD upload validates type/size/hash, idempotently
   replays, redacts media from logs, and gates delivery completion with COD
   sequencing.
6. Offline picker/rider queues replay in task order; duplicate/out-of-order
   receipts are safe and version conflicts halt with a refresh problem.
7. Cross-tenant/outlet, invalid signature, secret leakage, and raw PII probes
   fail closed. OpenAPI/generated-client contract and observability evidence are
   published with command exit codes and artifact paths.

## Upstream Provenance (Selective Behavior Only)

- FleetOps `fleetbase/fleetops@df0ed096c152a753daa39198bf73aaaba991af7f`:
  `server/src/Orchestration/Engines/VroomOrchestrationEngine.php`,
  `DriverAssignmentEngine.php`, `RouteSequencingEngine.php`, and tests
  `server/tests/VroomOrchestrationEngineTest.php` are behavior references for
  shipment/job mapping, capacity, unassigned handling, and timeout fallback.
  No FleetOps SDK, model, migration, or API is imported.
- Navigator at revision `36292d369f4a314381db21985a82526d9eaefef3` is
  a UI/proof reference only; donor navigation, live location, QR/signature,
  and provider clients are not copied. Zapna uses official Expo Camera.
- Enatega `enatega/food-delivery-multivendor@7bbfbcc73946cb2698b98f036c3d20ee44b6654b`
  is a status/UI reference only; GraphQL/Apollo, manual dispatch, wallets, and
  multi-vendor behavior are forbidden.
- InvenTree `inventree/InvenTree@5e9a840e41c51264b642f6089e018c174bd83912`
  and app `inventree/inventree-app@73b8de565a6ec8a959ff4bb3b2160576fde89940`
  inform barcode validation and scan-result handling only; no stock authority
  or mobile code is imported.
- OCA Shopfloor provenance requested at `0e0a8ac511846229b5efe5c87b15816842c20f32`
  could not be resolved for the referenced repositories. This unresolved ref is
  recorded for audit; no OCA runtime is a dependency.

## Dependencies And Definition Of Done

- The interface/fake-adapter capsule depends on V2-004/V2-026 and publishes the
  stable port before V2-028 consumes it. The runtime adapter then consumes
  reviewed V2-028/V2-072 task/tracking contracts. V2-003, V2-013, V2-014,
  V2-015, V2-016, V2-029, V2-050, V2-059, V2-067, and V2-071 remain
  consumer/fixture/release dependencies rather than reasons to duplicate their
  authorities.
- The separately maintained local `zapna-fleetops` fork uses its own
  `codex/zapna-logistics-engine` branch and commit history. It is merged into
  neither the Zapna monorepo nor `main`; the retained manifest pins its SHA.
- Completion requires the published interface/schema, generated clients,
  outbox/inbox or equivalent durable evidence, focused unit/integration/device
  acceptance results, security/privacy review, and independent slice review.
- This spec is repository-complete only when those artifacts are attached; it
  is not a production-readiness approval and does not authorize external
  FleetOps deployment.
