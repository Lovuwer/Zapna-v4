spec_id: V2-014
title: Phase 1 Google Map Pin And Radius Serviceability
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires focused integration evidence
updated_for: single-supermarket delivery pilot
updated_at: 2026-08-10

# V2-014: Phase 1 Google Map Pin And Radius Serviceability

## Purpose And Authority

Phase 1 uses one confirmed WGS84 outlet center and one positive delivery radius
in meters. Google Maps/Places supplies search, map, pin, and reverse-geocoding
UX. Provider output is untrusted; Zapna's server-side distance decision alone
decides whether a confirmed customer pin is serviceable.

The legacy filename does not activate MapmyIndia, OSRM, polygons, routing
optimization, or a geographic platform.

## Phase 1 Behavior

- The invited owner records the pilot outlet center and radius before
  activation.
- The customer searches for a Google place, inspects or moves the pin, corrects
  structured address text, and explicitly confirms it.
- The server validates coordinates and calculates deterministic geodesic
  distance from the single outlet center.
- A pin is serviceable only when its distance is less than or equal to the
  configured radius. The response includes a stable decision/version reference
  consumed by cart and V2-068 admission.
- Provider timeout or malformed data fails visibly. The client never guesses
  serviceability.

## Interfaces

- Customer: location search, place detail, reverse geocode, and serviceability
  resolve routes used by V2-070.
- Owner: authenticated read/update of the sole outlet center and radius.
- Internal: revalidation by V2-068 at order admission.

Exact paths are registered through V2-050 and generated clients; this document
does not authorize parallel handwritten transports.

## Deferred

Polygons, allow/deny overrides, overlapping-store arbitration, multi-outlet
selection, route ETA, traffic, route optimization, H3 indexing, boundary
editors, batch geocoding, and global configuration serialization are deferred.
Existing unused support code may remain, but none is a Phase 1 dependency.

## Safety And Acceptance

Google keys remain server-side or platform-restricted. Location text and
coordinates are PII and must be scrubbed from routine logs. Tests cover valid,
invalid, boundary, outside-radius, provider-failure, and stale-decision cases.
The cross-app journey must use a real confirmed address and prove admission is
accepted inside the radius and rejected outside it.
