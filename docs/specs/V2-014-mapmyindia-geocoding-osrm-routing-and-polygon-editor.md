spec_id: V2-014
title: Phase 1 Google Maps Provider And Zapna Serviceability
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-014: Phase 1 Google Maps Provider And Zapna Serviceability

## Purpose And Authority

Google Maps improves address UX through place search, map pin, reverse
geocoding, and external rider navigation. Google suggestions never decide
whether Zapna accepts an order.

Zapna serviceability is the authority: one configurable outlet radius plus
manual allow/deny overrides.

## Phase 1 Scope

- Server-mediated Google Places search/session details and reverse geocoding for
  customer address entry.
- Confirmed latitude/longitude pin plus structured customer-entered address.
- Distance from the one outlet using deterministic server geospatial math.
- Operator-configured delivery radius.
- Audited manual allow/deny overrides with deny taking precedence.
- Immutable serviceability decision id/version/reason attached to quote/order.
- External Google Maps navigation intent for the assigned rider.

## Out Of Scope

- MapmyIndia/Mappls, OSRM, route optimization, ETA promises, distance-matrix
  dispatch, polygons, H3, multi-outlet routing, client-side serviceability
  decisions, live rider tracking, or address inferred without confirmation.

## Deep Module Boundary

The `serviceability` module exposes place-provider adapters plus one
`decide_delivery` command. Google responses are untrusted provider input;
normalized coordinates/address candidates are validated before use.

The provider API key/secret is server-restricted and never accepted from the
client. Apps and Google cannot write serviceability decisions.

## Decision Order

```text
manual deny override
-> manual allow override
-> configured radius check
-> deny
```

- Overrides are bounded, versioned, outlet-scoped, and audited.
- Delivery requires a confirmed current pin and allowed decision.
- Store pickup does not require delivery serviceability.
- Quote/admission revalidates the decision version.

## HTTP Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/customer/locations/search?q=&session_token=` | Server-mediated Google place suggestions. |
| `GET` | `/v1/customer/locations/place/{place_id}?session_token=` | Safe place detail for pin confirmation. |
| `POST` | `/v1/customer/locations/reverse-geocode` | Safe candidate address for a supplied pin. |
| `POST` | `/v1/customer/serviceability/check` | Authoritative Zapna decision for confirmed pin/address version. |
| `GET/POST` | `/v1/operator/serviceability/config` | Versioned radius configuration. |
| `GET/POST` | `/v1/operator/serviceability/overrides` | Audited allow/deny overrides. |

## Privacy And Failure Rules

- Raw queries, addresses, coordinates, place payloads, and navigation URLs are
  absent from logs, metrics, and behavioral analytics.
- Store only confirmed customer address/pin and minimal provider provenance;
  discard suggestion payloads under the retention policy.
- Provider outage disables new search/reverse-geocode but never changes saved
  addresses, accepted orders, or existing serviceability facts.
- Customers may adjust the pin and structured address before confirming.

## Verification Evidence Required

- Provider response validation, key restriction, timeout, quota, and redaction
  tests.
- Radius-boundary and allow/deny precedence tests.
- Wrong-outlet/RLS and decision-version tests.
- Pickup bypass and admission revalidation tests.
- External Google Maps intent test without delivery-state mutation.

## Definition Of Done

- Google provides location UX; Zapna alone decides serviceability.
- Radius plus manual overrides support the one outlet.
- No MapmyIndia, OSRM, optimizer, live tracking, or multi-outlet router remains
  active.

## Foundation Usage Evidence

- Owning product/spec slice: V2-014 serviceability/provider boundary.
- Foundation owners: V2-004 runtime/RLS, V2-026 operator capability, V2-050
  OpenAPI/generated clients.
- Forbidden/deferred: MapmyIndia, OSRM, V2-048, polygons, route optimization,
  live tracking, and multi-outlet.
- New foundation introduced: No.
