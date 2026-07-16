spec_id: V2-014
title: Phase 1 Simple Serviceability
status: Phase 1 reset contract
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-04

# V2-014: Phase 1 Simple Serviceability

## Status

V2-014 is rewritten as simple serviceability for one supermarket. It no longer
authorizes a live Mappls/MapmyIndia geocoding platform, OSRM routing platform,
ETA engine, or polygon editor for Phase 1.

## Purpose

Decide whether a customer address is serviceable for the pilot store using
simple, explainable store-owned rules before checkout and delivery assignment.

## Phase 1 Scope

- Store/outlet address and optional latitude/longitude for internal reference.
- Serviceability by allowed pincodes.
- Optional distance radius from store if coordinates are available.
- Optional manual named delivery areas maintained by operator/owner.
- Deterministic reason codes for unserviceable addresses.
- Server-side serviceability check used by customer checkout, operator board,
  and delivery assignment.
- Manual address correction or override only by authorized operator/owner.

## Out Of Scope

- Live geocoding provider integration, reverse geocoding, OSRM route/table
  calls, route optimization, ETA promises, H3, PostGIS polygons, polygon editor,
  Mapbox/Mappls tokens, multi-outlet routing, 3PL, delivery-zone marketplace,
  and customer-visible route geometry.
- Address quality scoring beyond basic required fields and configured service
  area checks.

## Dependencies And Foundation

- V2-004: API envelope, idempotency, RLS, request IDs.
- V2-010: customer app address and checkout flow consumes serviceability result.
- V2-013: operator settings page for pincode/radius/manual area.
- V2-028: delivery assignment checks serviceability before rider assignment.
- V2-026: capability checks for serviceability config and manual overrides.
- V2-050: `/v1` routes and generated clients.
- Serviceability-owned pause and override controls.

## Core Data Model

| Record | Purpose |
|---|---|
| `store_location` | Store/outlet address, optional lat/lng, pincode, and version. |
| `serviceability_rule_set` | Active rules for allowed pincodes, radius meters, manual area names, and default decision. |
| `serviceability_rule_version` | Immutable version of rule changes with actor, reason, and audit ref. |
| `customer_address_snapshot` | Address fields used at checkout: line summary, pincode, optional lat/lng, and version. |
| `serviceability_decision` | Result for a checkout/order: serviceable boolean, rule version, reason code, and evaluated_at. |

Coordinates are optional. When absent, pincode/manual-area rules decide. Raw
free-text address is not copied into logs or analytics.

## API Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/location/serviceability/check` | Check a customer address or address id against active rules. |
| `GET` | `/v1/operator/serviceability/rules` | Read active pincode/radius/manual-area rules. |
| `POST` | `/v1/operator/serviceability/rules` | Create a new rule version. Requires `Idempotency-Key`, expected version, capability, and reason. |
| `POST` | `/v1/operator/orders/{order_id}/serviceability-override` | Record a manual operator override where policy allows. |

Decision response:

```json
{
  "serviceable": true,
  "reason_code": "serviceable",
  "rule_version": 3,
  "pincode_match": true,
  "radius_match": null,
  "manual_area_match": null,
  "evaluated_at": "2026-07-04T00:00:00Z"
}
```

Reason codes:

```text
serviceable
missing_pincode
pincode_not_served
outside_radius
manual_area_not_served
address_incomplete
serviceability_paused
operator_override_required
```

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Customer | Check own address serviceability and see safe reason. |
| Operator | View rules and request manual override where granted. |
| Owner/manager | Edit pincode/radius/manual area rules. |
| Rider/picker | Read serviceability result attached to assigned order only. |
| Support actor | Case-scoped read of serviceability reason if later enabled. |

## Serviceability Guards

| Guard | Default | Effect |
|---|---|---|
| `serviceability.phase1.enabled` | off | Enables serviceability checks. |
| `serviceability.pincode.enabled` | on | Enables pincode allowlist. |
| `serviceability.radius.enabled` | off | Enables radius check when coordinates exist. |
| `serviceability.manual_area.enabled` | off | Enables named area matching. |
| `serviceability.operator_override.enabled` | off | Allows audited manual override. |

Serviceability guards may pause new checkout/delivery decisions but must not
hide decisions already attached to orders.

## State Machine

Rule version lifecycle:

```text
draft
-> active
-> superseded
```

Decision lifecycle:

```text
evaluated
-> attached_to_order
```

Serviceability decisions are snapshots. Changing rules does not mutate old
orders; new checkout attempts re-evaluate.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Address pincode is not configured. | Checkout returns `pincode_not_served`; no delivery order proceeds. |
| Address is on a rough boundary. | Phase 1 uses configured pincode/manual/radius rule, not a polygon boundary. |
| Store wants to serve one apartment complex outside pincode. | Add a manual named area or audited order override if enabled. |
| Radius check lacks coordinates. | Fall back to pincode/manual-area rules; do not call a live geocoder. |
| Operator changes service area during active orders. | Existing order decisions remain snapshots; new orders use new rule version. |
| Delivery assignment sees serviceability paused. | New delivery assignment is blocked, existing order remains visible for manual recovery. |

## Verification Evidence Required

- Unit tests for pincode, radius, manual-area, and missing-field decisions.
- Contract tests for serviceability check and operator rule update routes.
- Permission tests for customer, operator, owner, rider/picker read scope, and
  wrong outlet.
- Idempotency and expected-version tests for rule updates and overrides.
- Integration tests proving checkout and delivery assignment call the backend
  serviceability check.
- Redaction tests proving raw address text is not logged in metrics/analytics.
- Rollback tests for serviceability pause and rule supersession.

## Definition Of Done

- Phase 1 serviceability works through pincode, optional radius, and/or manual
  area rules.
- Checkout and delivery assignment receive deterministic backend decisions.
- Operator/owner rule changes are versioned, audited, and idempotent.
- No live geocoding, OSRM routing, polygon editor, route optimization, H3,
  PostGIS polygon dependency, or 3PL behavior is introduced.
