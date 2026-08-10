spec_id: V2-014
title: Phase 1 Map Pin And Exclusive Radius Serviceability
status: Active Phase 1 contract pending implementation
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-014: Phase 1 Map Pin And Exclusive Radius Serviceability

## Purpose And Authority

V2-014 owns one simple serviceability shape: a confirmed WGS84 center and
positive radius in meters for each supermarket's sole outlet. Google Maps/
Places provides 2D map, place-search, pin, and reverse-geocoding UX. Provider
output is untrusted; Zapna's deterministic server decision alone decides whether
a customer address can order.

There are no polygons, manual geographic overrides, H3 cells, or client-side
serviceability decisions in this milestone.

## Configuration And Activation

The supermarket owner may configure:

- confirmed `center_lat_e7` and `center_lng_e7`;
- `radius_m`; and
- a human-readable outlet address.

The operator dashboard renders the center and circle on a 2D map and submits
the versioned values through generated Core clients. V2-074 owns activation:

- a new supermarket cannot become active until its radius is valid and does not
  overlap any active supermarket;
- actual overlap is `distance_between_centers < radius_a + radius_b`;
- touching circles are allowed;
- customer eligibility is strict interior, `distance_to_center < radius_m`, so
  every radius edge and a touching shared point are unserved;
- overlap validation and activation are serialized globally; and
- an active radius edit becomes pending and requires platform reapproval.

An accepted order retains its immutable serviceability configuration/decision
snapshot. Reapproval affects only new contexts, carts, quotes, and orders.

## Routes

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/v1/customer/locations/search?q=&session_token=` | Server-mediated Google place suggestions under `location.geocode.self`. |
| `GET` | `/v1/customer/locations/place/{place_id}?session_token=` | Safe place detail under `location.geocode.self`. |
| `POST` | `/v1/customer/locations/reverse-geocode` | Safe address candidate under `location.geocode.self`. |
| `POST` | `/v1/customer/serviceability/resolve` | Resolve zero or one active supermarket for the caller's confirmed address version under `location.serviceability.read`. |
| `GET` | `/v1/owner/serviceability/config` | Read the owner's one-outlet radius/version/status under `location.zone.read`. |
| `PUT` | `/v1/owner/serviceability/config` | Submit a versioned center/radius edit for activation/reapproval under `location.zone.write`. |
| `GET` | `/v1/admin/onboarding/supermarkets/{store_id}` | Read the V2-074 activation/overlap preview under `platform.supermarket.read`. V2-074 owns this handler; V2-014 supplies readiness data. |

The owner `PUT` request is exactly
`{expected_version, structured_address, center_lat_e7, center_lng_e7,
radius_m}`. Coordinates are bounded signed integers in WGS84 E7 units and
`radius_m` is a positive integer. Success returns
`{serviceability_config_version, status:"pending_activation"|"pending_reapproval",
structured_address, center_lat_e7, center_lng_e7, radius_m}`. Unknown fields,
coordinate aliases, stale versions, invalid coordinates, and non-positive
radii fail without mutation. V2-074 does not expose a second serviceability
writer.

The owner write requires a current paired tenant-owner session,
`location.zone.write`, server-loaded ownership of the sole outlet,
`expected_version`, V2-004 idempotency, and immutable audit. It is not a
high-risk V2-026 step-up action because it only creates a pending proposal:
it cannot activate serviceability or replace the currently active version.
V2-074's separately protected platform activation/reapproval is the only
promotion path. Customer, other-tenant, service-actor, unpaired, stale, and
second-outlet writes fail closed.
The owner GET requires the same paired membership and server-loaded sole-outlet
predicate under `location.zone.read`; it returns only the caller's configured
address/center/radius, active/pending versions, readiness status, and permitted
next action. It is bounded, rate-limited, audited, and exposes no neighboring
store, overlap distance/geometry, provider payload, or another tenant.

Provider keys are server-restricted and never returned to clients. Public
requests cannot choose tenant/supermarket/outlet IDs through raw headers.
Customer geocode routes require a current customer session,
`location.geocode.self`, bounded query/session-token ownership, rate limits,
and redacted audit. Serviceability resolution additionally requires
`location.serviceability.read` and a server-loaded V2-067 address version owned
by that customer; callers cannot submit or choose a tenant/store/outlet.

## Resolver Contract

The resolver uses only active, approved radius versions. It returns:

- `serviceable: true|false`;
- resolved `tenant_id`, `store_id`, and `outlet_id` only when serviceable;
- address version, configuration version, decision ID, and controlled reason;
- no neighboring store details, raw distance, or private configuration.

Zero matches is a normal unserved result. More than one match is an invariant
violation: fail closed, emit a high-severity operational signal, and admit no
new order.

## Security, Privacy, And Failure

- Owner reads/writes are forced-RLS/object-predicate scoped. V2-074 platform
  activation uses audited V2-026 protected `/v1/admin` capability.
- Configuration writes require expected version and idempotency. Retry of the
  same fingerprint returns the original result; conflict/stale version mutates
  nothing.
- Place queries, addresses, coordinates, provider payloads, and navigation URLs
  are absent from logs/metrics/traces. Store only confirmed address/pin and
  minimal provider provenance.
- Google outage blocks new search/reverse-geocode but does not change saved
  addresses, active radii, accepted orders, or existing decisions. A user may
  retry; the server never guesses.
- V2-075 owns private VROOM route advice and external-navigation fallback.
  V2-014 owns no route optimizer or delivery-state mutation.

## Exact Acceptance

1. Two independent owners configure sole-outlet radii; cross-tenant reads/writes
   fail.
2. Actual overlap is rejected atomically; touching is accepted; both edges and
   the touching point are unserved.
3. Strict interior resolves exactly one active supermarket; outside resolves
   zero; a synthetic two-match invariant fails closed.
4. Active radius edits become pending, require reapproval, and affect only new
   order contexts while existing orders retain their snapshot.
5. Google response validation, timeout/quota/error, key restriction, session,
   address confirmation, and PII-redaction tests pass.
6. Idempotent replay/conflict, expected version, global activation concurrency,
   RLS, and rollback tests pass.
7. Generated clients, operator 2D radius interaction, customer resolver
   contract, completion receipt, and independent review are published.

Implementation dependencies are V2-004, V2-026, and V2-050. The reviewed
configuration/geometry/resolver module publishes before V2-074 activation
consumes it. V2-067/V2-068 later consume its resolver decisions; they are not
dependencies of this authority. Generated route/runtime integration may bind
those reviewed heads later without changing the serviceability rules. This
spec creates no alternate tenant, map, routing, cart, or order authority.
