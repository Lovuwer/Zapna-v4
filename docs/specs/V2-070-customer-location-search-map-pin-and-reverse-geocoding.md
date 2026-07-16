spec_id: V2-070
title: Customer Location Search, Map Pin, And Reverse Geocoding
status: Rich-commerce extension contract; local/fake implementation may begin; live provider production egress gated
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review
updated_at: 2026-07-13

# V2-070: Customer Location Search, Map Pin, And Reverse Geocoding

## Status

V2-070 adds the customer location-discovery flow needed by the richer storefront:
typed location search, map-pin movement, reverse geocoding, and explicit pin
confirmation. It does not reopen the legacy V2-014 routing, ETA, polygon, or
multi-outlet platform.

Local adapters, deterministic fixtures, schemas, and generated-client contracts
may be implemented. Live provider egress and production collection of exact
coordinates remain disabled until provider credentials, commercial terms,
privacy/retention approval, rate limits, and rollback evidence are accepted.

## Purpose And Authority

The customer can find a location, inspect or move a pin, and explicitly confirm
the destination point before saving an address.

Authority boundaries are strict:

- V2-070 owns provider lookup sessions, candidate normalization, and immutable
  short-lived pin confirmations.
- Provider candidates, device GPS, map position, cache entries, and client text
  are hints. None is a saved address or serviceability decision.
- V2-067 alone creates and updates saved customer addresses by consuming a
  current V2-070 pin confirmation.
- Current V2-014 remains the only serviceability decision authority. V2-070
  must not label an address serviceable, choose an outlet, calculate a route,
  or promise an ETA.

## Scope

- Forward search against a backend-owned provider adapter.
- Reverse geocoding for a device or manually moved map pin.
- At most five normalized, customer-safe candidates per lookup.
- Explicit confirmation of a selected candidate or manually placed pin.
- Accuracy and locality-conflict states that require customer confirmation.
- Stable candidate and confirmation tokens rather than provider payloads in
  public APIs.
- Backend-only rate limiting, provider timeout, cost/quota, cache, and redaction
  controls.
- A manual-pin path that remains usable when reverse geocoding is unavailable;
  the customer must then provide the address label fields V2-067 requires.

## Out Of Scope

- Saved-address persistence, selected-address state, receiver details, or
  address deletion; V2-067 owns them.
- Pincode/radius/manual-area serviceability; current V2-014 owns it.
- OSRM, routes, distance matrices, ETA, delivery promises, polygons, H3,
  PostGIS zones, operator polygon editors, or route optimization.
- Multi-outlet discovery, outlet selection, 3PL, or provider calls from a
  mobile client.
- Retaining raw provider payloads, raw search text, or a customer location
  history.

## Dependencies And Consumers

| Spec | Relationship |
|---|---|
| V2-004 | Existing API envelope, request context, idempotency, rate-limit primitives, Postgres, RLS, workers, and problem responses. |
| V2-026 | Customer session, object ownership, protected operator/support access, and audit discipline. |
| V2-050 | `/v1` lifecycle, OpenAPI, generated TypeScript clients, and compatibility gates. |
| V2-067 | Consumes an unexpired pin confirmation when persisting a saved address. |
| V2-014 | Consumes the saved/snapshotted address later and remains serviceability authority. |
| V2-010 | Customer app consumes generated lookup, reverse-geocode, and confirmation contracts. |

V2-048 is not a dependency. All controls below are V2-070 domain configuration
returned through existing bootstrap/status patterns.

## Module Design

The `customerlocation` module presents one interface: search, reverse geocode,
and confirm a pin. Customer HTTP handlers are adapters over it. Normalization,
privacy scrubbing, provider quotas, candidate tokens, locality conflicts,
expiry, and confirmation idempotency stay inside the module rather than leaking
into V2-067 or the mobile client.

Postgres/cache stand-ins are local-substitutable. A live geocoder is a true
external dependency behind one provider port with production, deterministic
local, and mock adapters; this is a real seam. The clock is an internal seam
with system and deterministic test adapters. Tests cross the module interface
and assert normalized candidates, safe failures, expiring confirmations, quota
behavior, and retained data, never raw provider payloads or adapter internals.

## Data Contract

| Record | Required purpose and fields |
|---|---|
| `location_lookup` | Customer/session scope, operation, scrubbed query hash or rounded input-point hash, locale, adapter mode, state, expiry, request ID, and safe failure code. Raw query text is not retained. |
| `location_candidate` | Lookup ID, opaque candidate token, normalized label parts, exact candidate point as integer microdegrees, provider/candidate hash, confidence bucket, locality-conflict flag, rank, and expiry. Raw provider payload is prohibited. |
| `location_pin_confirmation` | Immutable customer-scoped confirmation ID, point as integer microdegrees, normalized label parts, source (`provider_candidate`, `device_pin`, or `manual_pin`), accuracy bucket, candidate hash when present, confirmed timestamp, expiry, and consumption state. |
| `location_provider_call` | Backend-only operation, request hash, adapter mode, outcome, cache status, latency bucket, cost/quota result, and redaction class; no raw query, address, or coordinates. |

Confirmation rules:

- Public latitude and longitude are separate numeric fields and must be within
  `[-90, 90]` and `[-180, 180]` respectively. The server converts accepted
  values to signed integer microdegrees with deterministic rounding before
  persistence or V2-067 handoff.
- A provider candidate can be confirmed only through its opaque token while the
  owning lookup is current.
- A moved/manual pin always requires explicit customer confirmation; it cannot
  inherit confirmation from the prior candidate.
- A confirmation expires after 30 minutes unless V2-067 consumes it first.
  Consumption is idempotent and bound to exactly one customer address mutation.
- After consumption, V2-067 owns the copied address point. V2-070 removes its
  exact candidate/confirmation point and label, retaining only a non-reversible
  hash, consumed state, address-mutation reference, and safe audit facts for 30
  days.
- Unconsumed exact candidate and confirmation points are deleted by the expiry
  worker. The provider-call aggregate may remain without customer linkage under
  the approved operational retention policy.

## HTTP Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/customer/locations/search` | Search a scrubbed query and return normalized candidate tokens. |
| `POST` | `/v1/customer/locations/reverse-geocode` | Resolve a device or moved pin into normalized candidate label fields. |
| `POST` | `/v1/customer/locations/pin-confirmations` | Explicitly confirm a candidate or manual pin. Requires `Idempotency-Key`. |

Search accepts `query`, `locale`, and optional coarse country/region context.
Reverse geocode accepts `lat`, `lng`, optional `accuracy_meters`, and `locale`.
Both responses return an expiring `lookup_id`, `candidates[]`, safe confidence,
and conflict fields; they never return raw provider payloads.

Pin confirmation accepts either a `candidate_token`, or a manual point plus the
normalized address label fields required by V2-067. It returns
`pin_confirmation_id`, `source`, normalized display fields, `confirmed_at`, and
`expires_at`. It never writes a saved address.

Stable problem codes include:

```text
location.lookup_disabled
location.provider_unavailable
location.rate_limited
location.no_candidates
location.lookup_expired
location.candidate_invalid
location.locality_conflict
location.pin_invalid
location.pin_confirmation_expired
location.manual_label_required
```

## Roles And Capabilities

| Actor | Allowed behavior |
|---|---|
| Customer | Search, reverse geocode, and confirm a point only for their authenticated session. |
| Operator/support | No normal access to customer lookup history or exact candidates. A later case-scoped diagnostic may expose safe reason codes only. |
| System worker | Expire unconsumed lookup/candidate/confirmation data and reconcile provider-call aggregates. |

Intended capabilities are `location.lookup.self` and
`location.pin_confirmation.self`; they extend the V2-026 registry rather than
creating a new auth system.

## Domain Guards

| Guard | Default | Effect |
|---|---|---|
| `location_discovery.enabled` | off | Enables the V2-070 surface for an approved tenant/outlet. |
| `location_discovery.forward_search.enabled` | off | Allows forward lookup. |
| `location_discovery.reverse_geocode.enabled` | off | Allows reverse lookup. |
| `location_discovery.pin_confirmation.enabled` | off | Allows new confirmations. |
| `location_discovery.live_provider_egress.enabled` | off | Allows the approved backend adapter to call the live provider. |

Disabling lookup stops new provider work. Expiry/deletion and audit workers stay
active. Existing saved addresses remain with V2-067 and are not removed or
mutated by V2-070 rollback.

## State Machines

```text
location_lookup:
requested -> candidates_ready -> expired
requested -> no_match
requested -> failed

location_pin_confirmation:
confirmed -> consumed
confirmed -> expired
```

Terminal state replay returns the same safe result. A consumed confirmation
cannot be rebound to a different address mutation.

## Failure, Privacy, And Rollback

| Failure | Required behavior |
|---|---|
| Provider timeout, malformed result, or quota denial | Return a stable safe failure; never fall back to an unapproved provider. Manual pin remains available when enabled. |
| Candidate selected after expiry | Reject and require a fresh lookup. |
| Pin moved after candidate selection | Require a new reverse lookup or manual-pin confirmation. |
| Locality conflict | Mark the conflict and require explicit manual confirmation; never silently move the pin. |
| Live egress disabled | Fakes remain usable in test; production returns `location.lookup_disabled` without egress. |
| Expiry worker replay | Deletion is idempotent and cannot delete a V2-067 saved-address snapshot. |

Exact coordinates and address text are sensitive personal data. They must not
appear in logs, metrics, traces, analytics, support bundles, screenshots, or
events. Mobile apps must not call provider APIs directly or receive provider
credentials. Search text is scrubbed for phone numbers, email, OTP, order IDs,
payment references, and delivery notes before backend egress.

## Verification Evidence Required

- Contract tests for all three routes, typed schemas, problem codes, auth,
  idempotency on confirmation, and generated-client drift.
- Adapter fixtures for success, no match, timeout, quota denial, malformed
  response, equal-ranked candidates, and live-egress disabled.
- Permission/RLS tests for wrong customer, wrong tenant, expired token, and
  cross-session candidate replay.
- Validation tests for coordinate bounds, poor accuracy, locality conflict,
  moved pin, and manual-label requirements.
- Redaction tests proving raw search text, exact coordinates, provider payloads,
  and credentials never enter logs/events/analytics.
- Expiry/consumption race tests proving a confirmation is consumed once and
  cleanup cannot alter a V2-067 address.
- Rollback tests proving lookup entry points stop while deletion and audit
  reconciliation continue.

## Definition Of Done

- One `customerlocation` module interface is the caller and test surface; HTTP and provider adapters contain no saved-address or serviceability decisions.
- The generated client can search, reverse geocode, and explicitly confirm a
  point without persisting an address.
- V2-067 can consume one current confirmation idempotently.
- Current V2-014 remains the only serviceability authority.
- No OSRM, ETA, polygon, multi-outlet, client-side provider, or V2-048
  dependency is introduced.
- Live provider production egress remains closed until its explicit provider,
  privacy, retention, and rollback evidence is accepted.

## Foundation Usage Evidence

- Owning product/spec slice: V2-070 customer location discovery and pin confirmation.
- Foundation dependencies read: V2-004, V2-026, V2-050, Phase 1 workflow map, and V2 foundation usage guide.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: legacy V2-014 OSRM/polygon platform, V2-048 flag platform, V2-062 multi-outlet routing, and 3PL are excluded.
- Existing files/routes/gates extended: existing `/v1`, request-context, RLS, idempotency, generated-client, and bootstrap-status patterns.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.
