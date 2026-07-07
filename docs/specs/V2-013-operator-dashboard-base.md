spec_id: V2-013
title: Phase 1 Operator Control Room
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-04

# V2-013: Phase 1 Operator Control Room

## Status

V2-013 is rewritten as the Phase 1 operator control room for one supermarket.
It is not a platform admin product and not a broad support console.

## Purpose

Give store staff one web surface to upload stock, review mapping suggestions,
publish catalog/stock, watch incoming orders, assign picker/rider work, and
recover simple payment, stock, picking, and delivery exceptions.

## Phase 1 Scope

- Stock upload entry point and import-run visibility.
- Staged-row review: accepted rows, rows needing attention, missing price,
  missing stock, duplicates, suspicious units, category suggestions, and
  storefront preview.
- Publish approved catalog/stock rows.
- Order board showing payment, pick, pack, delivery, unavailable-item, and
  exception state.
- Manual picker assignment and rider assignment.
- Manual payment received marker when manual mode is enabled.
- Simple recovery notes and status timeline.
- Owner/operator team membership for the pilot store only.

## Out Of Scope

- Standalone platform admin, `/v1/admin/*` platform governance, global team
  management, settlement dashboards, broad support platform, returns/RTO,
  wallet, loyalty, promotions, GST invoice automation, route optimization, 3PL,
  marketplace policy, POS writeback control, and provider finance operations.
- Final UI polish beyond route/state/data contracts; detailed visual design can
  be handled by the app implementation/design pass.

## Dependencies And Foundation

- V2-004: API envelope, idempotency, RLS, request IDs.
- V2-026: auth, roles, capabilities, step-up where needed.
- V2-050: generated `/v1/operator/*` clients.
- Operator-owned route/action guard and emergency-stop status.
- Stock import specs: upload, staging, Gemini suggestions, approved publish.
- V2-003: order lifecycle and legal transitions.
- V2-012 Razorpay: payment status.
- V2-014: serviceability reason.
- V2-016: picker tasks.
- V2-015/V2-028: rider/delivery tasks.
- V2-011: pending-feed or notification events for staff alerts.

## Core Data Model

| Record | Purpose |
|---|---|
| `operator_workspace` | Active store/outlet scope and available modules for the signed-in actor. |
| `operator_saved_filter` | Optional local queue filters for upload, catalog, orders, picking, and delivery views. |
| `operator_action_request` | Idempotent staff command envelope with reason, target type/id, expected version, state, and audit ref. |
| `operator_exception_note` | Safe internal note linked to import run, order, unavailable item, or delivery task. |
| `staff_assignment` | Store-local staff membership for owner, operator, picker, and rider assignment visibility. |

Domain source-of-truth records stay in their owning specs. V2-013 can display
and request actions; it does not directly own catalog, order, payment, picker,
or delivery state.

## API And Route Contract

Frontend routes:

| Route | Purpose |
|---|---|
| `/operator` | Dense queue board and current blockers. |
| `/operator/uploads` | Stock upload list and import state. |
| `/operator/uploads/{import_run_id}` | Mapping review, row decisions, and publish action. |
| `/operator/catalog` | Published catalog/listing/stock visibility. |
| `/operator/orders` | Incoming orders and fulfillment board. |
| `/operator/orders/{order_id}` | Order detail, timeline, payment, pick, delivery, and recovery actions. |
| `/operator/staff` | Pilot team membership and assignment availability. |
| `/operator/settings/serviceability` | Simple pincode/radius/manual-area config owned by V2-014. |

Backend routes:

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/operator/bootstrap` | Active scope, capabilities, route/action status, and store/outlet context. |
| `GET` | `/v1/operator/import-runs` | Upload/import queue. |
| `GET` | `/v1/operator/import-runs/{id}` | Staged rows and mapping/publish state. |
| `POST` | `/v1/operator/import-runs/{id}/row-decisions` | Accept/edit/reject staged rows. |
| `POST` | `/v1/operator/import-runs/{id}/publish` | Publish approved rows. |
| `GET` | `/v1/operator/orders` | Order board projection. |
| `POST` | `/v1/operator/orders/{id}/actions` | Legal operator actions routed to owning domain. |
| `GET` | `/v1/operator/staff` | Store-local staff list and assignment eligibility. |

All mutating routes require `Idempotency-Key`, expected version, capability,
object predicate, reason code, and audit.

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Owner | Manage pilot staff, publish catalog, view orders, assign work, view safe payment state. |
| Operator | Upload/review/publish where granted, manage order board, assign picker/rider, record manual recovery. |
| Picker lead | View picking queue and picker workload, assign/reassign picker tasks if granted. |
| Rider lead | View delivery queue and rider workload, assign/reassign rider tasks if granted. |
| Support actor | Case-scoped read-only access if later enabled; no broad Phase 1 support platform. |

Authorization is capability based. Role labels are display bundles, not final
authorization predicates.

## Operator Guards

| Guard | Default | Effect |
|---|---|---|
| `operator.phase1.enabled` | off | Enables operator shell. |
| `operator.upload_review.enabled` | off | Enables import review routes. |
| `operator.catalog_publish.enabled` | off | Enables publish action. |
| `operator.order_board.enabled` | off | Enables order board routes. |
| `operator.picker_assignment.enabled` | off | Enables picker assignment action. |
| `operator.rider_assignment.enabled` | off | Enables rider assignment action. |
| `operator.manual_payment.enabled` | off | Enables manual payment received action. |
| `operator.staff_management.enabled` | off | Enables pilot team membership edits. |

Rollback must preserve read-only orders, import evidence, published catalog
state, action audit, and recovery visibility.

## State Machine

V2-013 does not own catalog, order, payment, picker, or delivery state machines.
It owns only operator command envelopes:

```text
draft
-> submitted
-> accepted_by_domain
-> applied
```

Failure states:

```text
rejected_by_permission
rejected_by_version
rejected_by_domain
expired
```

The operator UI renders domain state returned by owning specs and submits
commands with expected version, idempotency key, actor capability, and reason.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Operator rejects half the staged rows. | Only accepted rows publish; rejected rows remain visible as evidence and never reach storefront. |
| Gemini maps MRP as selling price. | Review screen shows price/MRP warning; operator must fix or reject before publish. |
| New order arrives while publish is running. | Order board uses existing published catalog/stock snapshots; import publish is separate and auditable. |
| Picker cannot find one paid item. | Order detail shows unavailable item and recovery path; operator can contact customer or continue manual fallback. |
| No rider is available. | Operator reassigns later or marks delivery exception; no route optimization or 3PL fallback is implied. |
| Operator lacks publish capability. | Publish control is hidden/disabled and backend denies without existence leak. |
| Incident disables ordering. | Operator still sees existing orders, status events, and recovery queues. |

## Verification Evidence Required

- Generated client compile for `/v1/operator/*` routes.
- Permission tests for owner, operator, picker lead, rider lead, wrong outlet,
  missing capability, and revoked staff.
- Idempotency tests for row decisions, publish, order actions, and assignments.
- Import review tests for accept/edit/reject, duplicate row, missing price,
  missing stock, and suspicious unit states.
- Order board tests for payment/manual payment, picker assignment, rider
  assignment, unavailable item, delivery failed, and stale expected version.
- Rollback tests for every route/action flag.
- PII redaction tests for notes, logs, analytics, and audit summaries.

## Definition Of Done

- The operator control room supports upload/review/publish and order board
  workflows for the one-supermarket pilot.
- All actions route through owning backend domains and generated clients.
- Capability, idempotency, audit, and expected-version checks exist for every
  mutation.
- Useful admin/team/config ideas are folded in only where they support the
  Phase 1 store operation.
- No standalone platform admin, full support platform, settlement/finance
  dashboard, 3PL, route optimization, or broad marketplace behavior is added.
