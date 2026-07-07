spec_id: V2-014
title: MapmyIndia/Mappls Geocoding, OSRM Routing, Service-Area Zones, and Polygon Editor
contract_status: Blocked - not production-ready
production_enablement_status: Disabled by default; production blocked pending inline gates and BLOCKED DECISION sign-offs
source_v2_spec: specs_v2/V2-014-mapmyindia-geocoding-osrm-routing-and-polygon-editor.md
worker_source: blocked_unblock_work/V2-014
generated_at: 2026-06-13

---
spec_id: V2-014
title: MapmyIndia/Mappls Geocoding, OSRM Routing, Service-Area Zones, and Polygon Editor
contract_status: Blocked - not production-ready
production_enablement_status: Disabled by default; production blocked pending inline gates and BLOCKED DECISION sign-offs
readiness_model: blocked until explicit gates, decisions, evidence, and generated contracts pass
mvp_classification: MVP
source_spec: specs_v2/V2-014-mapmyindia-geocoding-osrm-routing-and-polygon-editor.md
source_hardening_dir: spec_hardening_work/V2-014
resolved_at: 2026-06-13
repair_updated_at: 2026-06-15
owners:
  delivery_platform: serviceability, zones, provider adapters, ETA, APIs
  store_operations: pilot geography validation, zone approval policy
  operator_dashboard: route shell integration and UI mounting through V2-013
  sre: credentials, OSRM graph, provider incidents, dashboards, runbooks
  security_privacy: provider egress, PII minimization, retention, overlap privacy
upstream_contracts:
  - V2-001
  - V2-004
  - V2-013
  - V2-048
  - V2-049
  - V2-050
  - V2-051
  - V2-052
downstream_consumers:
  - V2-010
  - V2-015
  - V2-016
  - V2-028
  - V2-046
  - V2-059
  - V2-060
  - V2-062
  - V2-063
feature_flags:
  - location.geocoding.enabled
  - location.serviceability.enabled
  - location.osrm.routing.enabled
  - location.mapmyindia.route_fallback.enabled
  - location.polygon_editor.enabled
  - location.zone_publish.enabled
  - location.osrm_graph_promote.enabled
---

# V2-014: MapmyIndia/Mappls Geocoding, OSRM Routing, Service-Area Zones, and Polygon Editor

## Status

Contract status: Blocked - not production-ready.

Production enablement status: Disabled by default; production traffic, live provider egress, OSRM graph promotion, polygon publishing, and checkout binding remain blocked until the inline production gates and BLOCKED DECISION sign-offs in this spec pass.

This spec is a repair contract, not a production-ready implementation approval. Non-production design, generated contract work, local fakes, and fixture tests may proceed only behind disabled flags. Production-bound engineering starts only after the gates below have current artifacts and the unresolved decisions are closed.

## Owner

Delivery Platform owns location service APIs, serviceability, zones, provider adapters, ETA, cache behavior, source-of-truth rules, and data model. Store Operations owns launch geography, zone business approval, pilot evidence, and overlap policy. Operator Dashboard owns V2-013 shell integration and Mapbox editor isolation. SRE owns provider credentials, OSRM graph lifecycle, dashboards, alerts, runbooks, emergency disable drills, and incident response. Security/Privacy owns provider egress minimization, retention, audit, support redaction, raw-payload exceptions, and cross-tenant overlap privacy.

## Source of Truth and State-Changing Paths

| Domain fact | Source of truth | Read path | Write path | Audit/event | Rollback/support visibility |
|---|---|---|---|---|---|
| Confirmed address pin | `customer_address.location`, `pin_confirmed_at`, `version` | customer address API, serviceability API, support redacted view | `POST/PATCH /v1/users/me/addresses` with the `Idempotency-Key` header and `expected_version` | `location.address.pin_confirmed`, `location.address.save_failed`, address audit row | user edit creates a new version; support can view masked diagnostics only with case predicate |
| Provider candidate facts | Parsed redacted fields plus `provider_candidate_hash` and `location_provider_call` ledger | backend-only adapter diagnostics, support masked view | geocode adapter writes ledger after cost reservation | `location.geocode.candidate_shown`, `location.provider_call.reconciled` | raw provider payload is not retained unless raw-payload gate passes; stale provider facts never override confirmed pin |
| Serviceability decision | Active `delivery_zone.active_zone_version_id`, immutable zone payload, canonical address point, active OSRM graph, and fresh quote | `POST /v1/location/serviceability/check` and checkout quote validation | serviceability API creates `serviceability_quote`; zone publish/rollback and graph promotion invalidate quotes | `location.serviceability_quote.created`, `location.serviceability_quote.invalidated` | cached ETA/H3 projections are non-authoritative; support explanation matrix shows reason code without exposing other tenants |
| Zone geometry/business rules | Immutable `delivery_zone_version` payload and append-only lifecycle events | operator routes and support/admin history | draft/validate/request approval/approve/publish/rollback endpoints | zone workflow events and audit rows | rollback reactivates a prior valid version through a new lifecycle event and invalidates cache/quotes |
| ETA and routing graph | One active `osrm_graph` per region/profile plus graph validation evidence | ETA adapter and SRE graph dashboard | SRE promote/rollback protected endpoints | `location.osrm_graph.promoted`, `location.osrm_graph.rolled_back` | stale or unhealthy graph disables routing and blocks ETA-dependent checkout when no safe quote exists |
| Provider cost and quota | V2-049 reservation/debit/deny state plus `location_provider_call` reconciliation | SRE/cost dashboard and sealed support case | provider adapter reserves before egress and debits after response | `location.provider_call.reconciled`, cost dashboard rollups | quota/cost failure returns stable errors and never leaks credentials or raw provider payload |

## Summary

V2-014 defines Zapna's server-authoritative location contract: customer address geocoding, reverse geocoding, confirmed address pins, serviceability, stable delivery zones, immutable zone versions, OSRM ETA quotes, ETA cache behavior, and the operator polygon editor. Mappls/MapmyIndia is the only geocoding provider in scope. OSRM is the primary ETA/routing engine. Mapbox GL JS is editor-only and never a customer/rider/picker dependency.

The contract is repaired by making live provider, token, graph, retention, launch, rollback, and support evidence explicit gates. Until those gates pass, the product remains blocked for production and all state-changing behavior must fail closed behind disabled flags.

## Problem

The earlier V2-014 contract correctly identified Mappls, OSRM, PostGIS, H3, and polygon editing, but it treated provider account facts and launch evidence as blockers for all implementation. That blocks useful work such as schemas, adapters, fixtures, serviceability logic, UI scaffolding, and tests.

This repaired spec separates deterministic contract requirements from decisions that remain unknowable from the reviewed inputs. Unresolved items are listed as BLOCKED DECISION entries with owners and engineering gates.

## Goals

- Provide backend-only Mappls forward/reverse geocoding through typed adapters and pluggable auth strategies.
- Keep live provider egress disabled by default and guarded by secrets, flags, cost guard, rate limits, privacy scrub, and account evidence.
- Persist confirmed address pins and run server-authoritative serviceability checks.
- Define stable `zone_id`, immutable `zone_version_id`, polygon approval, publish, rollback, and cache invalidation.
- Use OSRM route/table semantics through a Zapna-controlled production deployment and local fixture server for tests.
- Produce ETA quotes with graph ID, expiry, confidence, bucket, and cache behavior.
- Define operator polygon editor routes, states, keyboard alternative, token-failure fallback, and visual/a11y tests.
- Define observability, tests, rollout, rollback, and production evidence gates.

## Non-Goals

- Google Maps, Google geocoding, Google Directions, Mapbox geocoding, and Mapbox routing.
- Client-side provider calls from customer, rider, picker, owner, or operator applications.
- Live rider tracking, rider assignment, proof of delivery, or navigation deep-link behavior; V2-015 owns those.
- Checkout, payment, reservation, inventory, tax, refunds, express SLA, and delivery-option authority; V2-003/V2-012/V2-024/V2-028 own those.
- Multi-outlet automatic routing; V2-062 owns that expansion.
- 3PL dispatch, ONDC logistics, cold-chain SLA, and surge pricing policy.
- Raw provider payload retention unless V2-052/DPO approves it.

## Users and Personas

- Customer: enters an address, confirms a pin, and receives serviceability/ETA facts from the server.
- Store operator: drafts, validates, submits, approves where allowed, publishes, and rolls back service-area polygons.
- Store owner: reviews active zones and coverage without direct provider access.
- Support agent: explains serviceability failures under a case and privacy constraints.
- Platform admin/SRE: configures credentials, promotes OSRM graphs, responds to provider incidents, and replays safe jobs.
- System worker: validates polygons, warms/prunes caches, processes graph evidence, invalidates affected cells, and reconciles provider-call facts.

## Assumptions

- V2-004 supplies API envelope, auth audiences, idempotency, request IDs, RLS, rate-limit primitives, and problem-code format.
- V2-013 supplies operator dashboard shell, route registry, capability consumption, generated client, and visual/a11y baseline before production mount.
- V2-048 supplies flag evaluation, targeting, audit, and emergency disable.
- V2-049 supplies cost guard reserve/debit/deny/reconcile for metered provider calls before live Mappls egress.
- V2-050 supplies API versioning, route metadata, and generated TypeScript client drift gates.
- V2-051 supplies event schema registry and PII classification.
- V2-052 supplies retention/redaction classes for addresses, coordinates, provider facts, raw payload hashes, polygons, approvals, and audits.
- Launch default is a single pilot tenant with one primary outlet unless V2-062 is accepted.
- Public API boundaries use separate `lat` and `lng` fields. GeoJSON polygon coordinates use `[lng, lat]`.
- If a required upstream contract, gate artifact, or audit proof is unavailable, all live egress and state-changing production actions fail closed.

## Dependencies

| Spec | Relationship | Required Before |
|---|---|---|
| V2-001 | Release, migration, smoke, rollback, artifact evidence. | Production deploy. |
| V2-004 | API/RLS/idempotency/rate-limit/error baseline. | API and worker implementation. |
| V2-010 | Customer app consumes address/serviceability facts. | Public mobile rollout. |
| V2-013 | Operator dashboard shell/capabilities/visual baseline. | Production polygon editor mount. |
| V2-015 | Rider navigation consumes vetted destination facts. | Rider route consumption. |
| V2-028 | Delivery options bind zone/ETA quote facts. | Checkout delivery quote authority. |
| V2-048 | Feature flags and kill switches. | Any tenant/outlet rollout. |
| V2-049 | Provider cost guard. | Live Mappls egress. |
| V2-050 | API versioning and generated clients. | Public/stable clients. |
| V2-051 | Event schema registry. | Production event emission. |
| V2-052 | Audit/retention. | Production PII/provider fact storage. |
| V2-062 | Multi-outlet serviceability/routing. | Automatic multi-outlet routing. |

## User Journeys

1. Customer reverse geocodes GPS: app sends `lat`, `lng`, accuracy, source, and language. Server checks cache, calls Mappls through backend adapter if allowed, returns a suggestion, and requires pin confirmation before saving.
2. Customer enters text: server normalizes and scrubs text, rate-limits, checks cost guard for live egress, calls fake/staging/live adapter as configured, returns at most three candidates, and saves only after confirmation.
3. Serviceability check: server reloads address, verifies tenant/customer/object permission, checks active zone versions with PostGIS `ST_Covers`, resolves deterministic tie-breaks, computes or retrieves ETA, and returns a quote.
4. Operator drafts polygon: dashboard loads service-area routes, supports map and vertex table editing, submits GeoJSON to server validation, receives field errors or `ready_to_submit`.
5. Operator publishes zone: server validates approval, `expected_version`, overlap policy, advisory lock, immutable version, event emission, audit, and cache invalidation atomically.
6. OSRM outage: serviceability can identify zones, but ETA uses fresh exact cache, then H3 last-known-good low-confidence cache, then blocks ETA-dependent checkout.
7. SRE promotes graph: graph is imported, fixture-tested, staged, promoted behind flag, monitored, and rolled back if route failures or ETA drift breach thresholds.

## Functional Requirements

### Provider Adapter Interfaces

- FR-001: Domain services depend only on `GeocodingProviderAdapter`, `RoutingProviderAdapter`, `ProviderCostGuard`, and `ProviderCallLedger`.
- FR-002: `GeocodingProviderAdapter` exposes `forwardGeocode`, `reverseGeocode`, `healthCheck`, and `quotaProbe`.
- FR-003: `RoutingProviderAdapter` exposes `route`, `table`, `healthCheck`, and `graphInfo`.
- FR-004: `ProviderCostGuard` exposes `reserve`, `debit`, `deny`, and `reconcile`.
- FR-005: `MapplsAuthStrategy` supports `static_access_token_query` and `oauth_client_credentials`; production evidence selects active mode.
- FR-006: Live provider egress requires provider mode `mappls`, flag enabled, secret refs present, rate-limit pass, cost reservation, privacy scrub pass, and active production evidence.
- FR-007: Local and CI use fake Mappls adapters and OSRM fixture server; no live keys are required.
- FR-008: Every live provider call records `location_provider_call` with provider, operation, auth mode, credential environment, request hash, cache status, result, latency, cost units, error class, and redaction class.
- FR-008A: Launch rate limits are enforced before cost reservation and provider egress: customer geocode burst 5/minute and 30/hour, customer address save 10/hour, support sealed-case geocode 10/minute and 60/hour per case, and service principal geocode 120/hour per tenant. Exceeding any limit returns `location.rate_limited` without provider egress.
- FR-008B: Cost guard defaults are deny-by-default until V2-049 supplies a tenant/outlet daily budget, per-operation unit price, 80 percent warning threshold, 95 percent hard-deny threshold, reconciliation cadence, and sealed support override policy. A hard deny returns `location.provider_quota_exceeded`; sealed support override requires case ID, reason, step-up, audit, and a maximum 15 minute TTL.
- FR-008C: Provider cache keys use normalized operation, tenant, language, rounded coordinate precision of 6 decimal places for exact point lookups, scrubbed query hash for forward geocode, auth environment, and provider version. Provider cache entries older than 7 days or whose scrubber/provider parser version changed are recomputed or denied if live egress is disabled.

### Address and Geocoding

- FR-009: Forward geocoding strips phone numbers, emails, OTPs, order IDs, payment references, support notes, and delivery instructions before provider egress.
- FR-010: Reverse geocoding sends coordinates, language, and optional accuracy metadata only.
- FR-011: Address save requires confirmed pin, `source`, optional `accuracy_meters`, provider candidate hash or manual-pin reason, the `Idempotency-Key` header, and `expected_version`.
- FR-012: Manual geocode returns at most three candidates except sealed support tools.
- FR-013: Provider response parsing uses explicit schemas. Unknown fields are ignored or stored only as redacted facts per retention policy.
- FR-013A: GPS accuracy outcomes are deterministic: `accuracy_meters <= 50` may preselect the pin; `50 < accuracy_meters <= 100` must show low-accuracy copy and require explicit pin confirmation; `accuracy_meters > 100` cannot auto-confirm and must require manual pin placement or typed address confirmation.
- FR-013B: Provider candidate conflict outcomes are deterministic: a candidate within 150 meters of the confirmed pin and matching normalized locality may be linked through `provider_candidate_hash`; a candidate more than 150 meters away, missing locality, or with conflicting locality must require manual confirmation, store `manual_pin_reason=provider_pin_conflict` or `manual_pin_reason=text_locality_conflict`, and must not overwrite the confirmed point.
- FR-013C: Address text locality conflict blocks one-tap save. The API returns `location.address_locality_conflict` with redacted locality labels and requires either candidate selection, pin movement, or explicit manual override. Manual override is audit logged and excluded from provider quality scoring.

### Serviceability and ETA

- FR-014: Serviceability uses active `delivery_zone_version.polygon_geography` and PostGIS `ST_Covers`; boundary points are covered.
- FR-015: Serviceability response includes `serviceable`, `reason_code`, `tenant_id`, `outlet_id`, `zone_id`, `zone_version_id`, `zone_code`, `distance_meters`, `eta_minutes_bucket`, `eta_confidence`, `serviceability_quote_id`, `quote_expires_at`, and `osrm_graph_id` when ETA exists.
- FR-016: Reason codes include `outside_service_area`, `zone_inactive`, `outlet_closed`, `tenant_suspended`, `eta_unavailable`, `provider_quota_exceeded`, `address_unconfirmed`, `address_invalid`, `multi_outlet_routing_disabled`, and `serviceability_disabled`.
- FR-017: ETA formula is `prep_time_minutes + travel_time_minutes + buffer_minutes`.
- FR-018: Launch defaults are `prep_time_minutes=12`, `buffer_minutes=3`, and customer buckets `25`, `30`, `35`, `40`, `45`, `60+`.
- FR-019: Exact quote cache TTL is 5 minutes. H3 last-known-good degraded ETA TTL is 60 minutes.
- FR-020: Zone publish, graph promotion, outlet prep-time change, and address pin change invalidate affected ETA/serviceability caches.
- FR-020A: H3 cells are only prefilter and cache hints. If a point is within 50 meters of any active zone boundary, if the H3 cell intersects more than one active zone, or if the H3 cache was generated from a different `zone_version_id`, the serviceability API must run PostGIS `ST_Covers` before returning authority.
- FR-020B: Same-tenant overlap tie-break is deterministic: exclusive zones win over non-exclusive zones; then lowest numeric `priority`; then newest `published_at`; then lexicographically smallest `zone_id`. Cross-tenant overlap never participates in tenant-facing tie-break detail and requires sealed platform access.
- FR-020C: OSRM graph freshness defaults are hard-gated: active graph age must be <= 7 days for production ETA, health probe must pass within 60 seconds, and route/table fixture drift must be within 10 percent duration and 100 meters distance for golden routes. If freshness fails, `location.osrm.routing.enabled` is disabled and ETA-dependent checkout is blocked unless a fresh exact quote already exists.

### Zone Versioning and Polygon Approval

- FR-021: `zone_id` is stable and never reused.
- FR-022: `zone_version_id` is immutable and stored by downstream quotes/orders.
- FR-023: `delivery_zone_version` geometry, bbox, centroid, service policy snapshot, validation inputs, and approval inputs are immutable after creation. Lifecycle changes are represented by append-only lifecycle events and derived materialized state; active versions are never mutated in place.
- FR-024: Production publish requires server validation, overlap check, approval policy pass, audit, and publish lock.
- FR-025: Same-tenant non-exclusive overlap is allowed only by priority. Exclusive overlap blocks publish.
- FR-026: Cross-tenant overlap details are hidden from tenant operators and exposed only through sealed platform cases.
- FR-027: Publishing one version supersedes prior active version atomically and emits cache invalidation.
- FR-028: Launch polygon validation rejects holes, multipolygons, self-intersections, duplicate adjacent points, unclosed rings, antimeridian crossing, area below 0.01 square kilometers, area above 250 square kilometers, more than 5,000 submitted vertices, more than 2,000 post-simplification vertices, simplification tolerance above 10 meters, and perimeter above 200 kilometers.
- FR-029: Polygon validation warning, not rejection, occurs for 2,001 to 5,000 submitted vertices if simplification brings the final version to <= 2,000 vertices and all boundary drift is <= 10 meters. Operators must accept the simplification diff before approval request.

## Non-Functional Requirements

- Geocode API total deadline is 5 seconds with provider deadline 3 seconds.
- Serviceability check p95 is <= 300 ms excluding OSRM/provider calls and <= 1200 ms including OSRM under normal load.
- Polygon validation p95 is <= 1500 ms for launch-size polygons.
- Provider metrics use low-cardinality labels and no raw tenant/customer/address labels.
- Production live provider egress must be globally disableable within 2 minutes.
- OSRM graph health is checked at least every 60 seconds in production.

## Domain Invariants

- Clients never compute serviceability authority.
- Provider cache hits still require auth, RLS, rate limit, and retention checks.
- Serviceability authority is the canonical address/geocode, published zone version, graph/ETA freshness, provider projection rules, and deterministic overlap/tie-break behavior.
- Cached provider projections, ETA cache entries, and H3 cells never become source of truth.
- Serviceability never uses H3 alone near boundaries.
- One active version per active zone.
- Historical quotes/orders retain their `zone_id` and `zone_version_id`.
- A tenant or outlet suspension fails new serviceability closed.
- A production Mapbox token incident cannot disable non-map polygon editing.
- Raw provider secrets and payloads are never logged.

## Data Model

| Entity | Required Fields | Key Constraints |
|---|---|---|
| `customer_address` | `tenant_id`, `customer_id`, `address_id`, display fields, `location geography(Point,4326)`, `location_h3_res_9`, `location_h3_res_10`, `pin_confirmed_at`, `provider_candidate_hash`, `serviceability_status`, `last_zone_id`, `version` | RLS by tenant/customer; idempotent mutations; archive not hard delete while referenced. |
| `location_provider_call` | `call_id`, `tenant_id`, provider, operation, auth mode, credential environment, request hash, response hash, cache status, result, latency, cost units, redaction class | No raw secret or raw PII; consumed by V2-049. |
| `delivery_zone` | `zone_id`, `tenant_id`, `outlet_id`, `zone_code`, name, priority, exclusive flag, status, active version ref, version | Unique `zone_code` per tenant/outlet; stable ID. |
| `delivery_zone_version` | `zone_version_id`, `zone_id`, polygon geometry/geography, bbox, centroid, service policy snapshot, validation input hash, validation result, created_by, created_at | Immutable payload after creation; exactly one active version is referenced by `delivery_zone.active_zone_version_id`. |
| `delivery_zone_version_event` | `event_id`, `zone_version_id`, lifecycle state, actor, reason, case_id, `idempotency_record_scope`, `idempotency_record_ref_hash`, created_at | Append-only lifecycle authority; idempotency reference fields are non-authoritative support metadata and materialized state can be rebuilt. |
| `polygon_approval` | `approval_id`, `zone_version_id`, requested_by, approved_by, decision, reason, case_id, created_at | Maker/checker in production when policy requires. |
| `serviceability_quote` | `quote_id`, tenant, outlet, address, address version, zone, zone version, ETA, confidence, graph ID, status, expires_at | Bound to address/zone/graph snapshots; revalidated on checkout. |
| `eta_cache_entry` | key, tenant, outlet, zone, origin H3, destination H3, graph ID, profile, duration, distance, confidence, expires_at | Not authority for serviceability; invalidated on graph/zone/outlet changes. |
| `osrm_graph` | `osrm_graph_id`, source URI/hash/date, profile checksum, image digest, lifecycle state, promoted_at, rollback target, validation summary, last_health_at, freshness_expires_at | Only one active graph per region/profile; lifecycle transitions are audit logged. |

## API Contract

All endpoints use the V2-004 envelope, problem-code format, `Authorization`, generated/returned request correlation, and `X-Client-Version`. `X-Request-Id` and `X-Correlation-Id` are optional correlation headers; ingress generates them when absent and excludes them from idempotency scope, `request_hash`, replay, and conflict authority. State-changing endpoints require the opaque `Idempotency-Key` header, `expected_version` where a mutable aggregate is touched, and generated V2-050 route metadata. Generated clients must fail CI when request/response schemas, enum values, nullable fields, or problem codes drift from the OpenAPI source.

Common enums:

- `address_source`: `gps`, `typed`, `provider_candidate`, `manual_pin`, `support_corrected`.
- `geocode_direction`: `forward`, `reverse`.
- `serviceability_reason_code`: `serviceable`, `outside_service_area`, `zone_inactive`, `outlet_closed`, `tenant_suspended`, `eta_unavailable`, `provider_quota_exceeded`, `address_unconfirmed`, `address_invalid`, `multi_outlet_routing_disabled`, `serviceability_disabled`.
- `eta_confidence`: `high`, `medium`, `low`, `unavailable`.
- `zone_version_state`: `draft`, `validating`, `ready_to_submit`, `pending_approval`, `approved`, `publishing`, `active`, `superseded`, `rejected`, `archived`, `rolled_back`.
- `osrm_graph_state`: `imported`, `validating`, `staged`, `active`, `retired`, `failed`, `rolled_back`.

Component schemas:

- `AddressView`: `{address_id, label, masked_display_text, lat, lng, source:address_source, accuracy_meters?, pin_confirmed_at, provider_candidate_hash?, manual_pin_reason?, serviceability_status, last_zone_id?, version, archived_at?}`. `masked_display_text` is safe for support; customer self responses may include full user-entered display text.
- `ServiceabilityView`: `{serviceable:boolean, reason_code:serviceability_reason_code, outlet_id?, zone_id?, zone_version_id?, eta_minutes_bucket?, eta_confidence, serviceability_quote_id?, quote_expires_at?, osrm_graph_id?}`.
- `ZoneSummary`: `{zone_id, outlet_id, zone_code, name, priority, exclusive, active_zone_version_id?, current_state:zone_version_state, last_published_at?, redacted_overlap_status?}`. Tenant operators never receive cross-tenant overlap geometry or tenant names.
- `ValidationError`: `{code, field_path?, message_key, severity:"error", vertex_index?, ring_index?}`. Codes include `polygon.self_intersection`, `polygon.hole_unsupported`, `polygon.multipolygon_unsupported`, `polygon.antimeridian_unsupported`, `polygon.too_small`, `polygon.too_large`, `polygon.too_many_vertices`, and `polygon.overlap_conflict`.
- `ValidationWarning`: `{code, message_key, before_value?, after_value?, requires_operator_acceptance:boolean}`. Warnings include `polygon.simplification_available` and `polygon.near_boundary_review`.

| Method and path | Auth and idempotency | Request schema | Success response schema | Stable errors and events |
|---|---|---|---|---|
| `POST /v1/location/geocode/forward` | customer/support; no idempotency; rate and cost guard before egress | `{query:string 3..200, language?:string, country_hint?:"IN", bias?:{lat:number,lng:number,radius_meters?:number}, max_candidates?:1..3}` | `{candidates:[{candidate_id, display_label, locality_label?, lat,lng, distance_from_bias_meters?, provider_candidate_hash, confidence:"high"|"medium"|"low"}], provider_mode:"fake"|"staging"|"live", cache_status}` | `location.provider_disabled`, `location.rate_limited`, `location.provider_quota_exceeded`, `location.provider_payload_invalid`; emits `location.geocode.candidate_shown` |
| `POST /v1/location/geocode/reverse` | customer/support; no idempotency; rate and cost guard before egress | `{lat:number,lng:number, accuracy_meters?:number, source:"gps"|"manual_pin", language?:string}` | `{suggestion?:{display_label, locality_label?, provider_candidate_hash, distance_from_pin_meters?}, accuracy_policy:"trusted"|"low_accuracy_confirm"|"manual_required", cache_status}` | prior errors plus `location.coordinate_invalid`; emits `location.geocode.candidate_shown` |
| `GET /v1/users/me/addresses` | customer self; read-only | query `{include_archived?:boolean}` | `{addresses:[AddressView]}` where `AddressView` masks provider facts and includes `serviceability_status`, `last_zone_id`, `version` | `auth.required`, `tenant.denied`; no event |
| `POST /v1/users/me/addresses` | customer self; `Idempotency-Key` required | `{label, address_lines, lat,lng, source:address_source, accuracy_meters?, provider_candidate_hash?, manual_pin_reason?, pin_confirmed:true}` | `{address:AddressView, serviceability?:ServiceabilityView}` | `location.address_unconfirmed`, `location.address_locality_conflict`, `idempotency.key_reuse` for same key with different server canonical `request_hash`; emits `location.address.pin_confirmed` or `location.address.save_failed` |
| `PATCH /v1/users/me/addresses/{address_id}` | customer self; `Idempotency-Key` and `expected_version` required | partial address fields plus optional new confirmed pin | `{address:AddressView, invalidated_quote_ids:[string]}` | `location.address_version_conflict`, `location.address_referenced`; emits `location.address.pin_moved`, `location.serviceability_quote.invalidated` |
| `DELETE /v1/users/me/addresses/{address_id}` | customer self; `Idempotency-Key` and `expected_version` required | `{delete_reason?}` | `{address_id, state:"archived"|"deleted", retained_references:[string]}` | `location.address_referenced`, `location.address_version_conflict`; emits address audit event |
| `POST /v1/location/serviceability/check` | customer/system consumer; `Idempotency-Key` required whenever the request creates `serviceability_quote`, validation, or event state | `{address_id?, lat?, lng?, customer_id?, delivery_mode:"standard", require_eta?:boolean}` | `{serviceable:boolean, reason_code, tenant_id,outlet_id?,zone_id?,zone_version_id?,zone_code?, distance_meters?, eta_minutes_bucket?, eta_confidence, serviceability_quote_id?, quote_expires_at?, osrm_graph_id?}` | `serviceability_disabled`, `outside_service_area`, `eta_unavailable`, `location.address_unconfirmed`; quote/event side effects use shared V2-004 `idempotency_record` keyed by the header |
| `GET /v1/operator/service-areas` | operator/owner/support capability; read-only | query `{outlet_id,status?,include_history?:boolean}` | `{zones:[ZoneSummary]}` with cross-tenant overlap redacted | `location.outlet_scope_denied`; no event |
| `POST /v1/operator/service-areas` | operator capability; `Idempotency-Key` required | `{outlet_id, zone_code, name, priority:int, exclusive:boolean}` | `{zone_id, version, state:"draft"}` | `zone.duplicate_code`, `location.outlet_scope_denied`; emits `location.delivery_zone.draft_created` |
| `POST /v1/operator/service-areas/{zone_id}/versions/{version_id}/validate` | operator capability; `Idempotency-Key` required because validation may persist validation results and emit events | `{expected_version, geojson:Polygon, simplification_accepted?:boolean}` | `{state:"ready_to_submit"|"draft", validation:{errors:[ValidationError], warnings:[ValidationWarning], area_sq_km, vertex_count, simplified_vertex_count?}, overlap:{result:"clear"|"warning"|"blocked", redacted_details?}}` | `polygon.invalid`, `polygon.overlap_conflict`, `zone.version_conflict`; validation state/events use shared V2-004 `idempotency_record` keyed by the header |
| `POST /v1/operator/service-areas/{zone_id}/versions/{version_id}/request-approval` | operator capability; `Idempotency-Key` and `expected_version` required | `{reason, case_id?}` | `{state:"pending_approval", approval_id}` | `polygon.not_ready`, `zone.version_conflict`; emits `location.delivery_zone.approval_requested` |
| `POST /v1/operator/service-areas/{zone_id}/versions/{version_id}/approve` | approver capability; `Idempotency-Key`, `expected_version`, production step-up required | `{decision:"approved"|"rejected", reason, case_id?}` | `{state:"approved"|"rejected", approval_id}` | `approval.same_actor_denied`, `approval.policy_denied`; emits `location.delivery_zone.approved` or `location.delivery_zone.rejected` |
| `POST /v1/operator/service-areas/{zone_id}/versions/{version_id}/publish` | publisher capability; `Idempotency-Key`, `expected_version`, production step-up required | `{approval_id, publish_reason, case_id?}` | `{zone_id, active_zone_version_id, superseded_zone_version_id?, invalidated_quote_count, cache_invalidation_event_id}` | `zone.version_conflict`, `zone.publish_locked`, `polygon.overlap_conflict`; emits `location.delivery_zone.published` and cache invalidation event |
| `POST /v1/operator/service-areas/{zone_id}/versions/{version_id}/rollback` | publisher/platform admin; `Idempotency-Key`, `expected_version`, production step-up, case required | `{target_zone_version_id, rollback_reason, case_id}` | `{zone_id, active_zone_version_id:target_zone_version_id, rolled_back_from_version_id, invalidated_quote_count, cache_invalidation_event_id}` | `zone.rollback_target_invalid`, `zone.publish_locked`, `zone.version_conflict`; emits `location.delivery_zone.rolled_back` |
| `POST /v1/admin/location/osrm-graphs/{osrm_graph_id}/promote` | SRE/admin protected action; `Idempotency-Key`, step-up, evidence refs required | `{region, profile, validation_artifact_uri, rollback_graph_id, promote_reason}` | `{osrm_graph_id, previous_graph_id, state:"active", freshness_expires_at, invalidated_quote_count}` | `osrm_graph.validation_failed`, `osrm_graph.rollback_missing`, `osrm_graph.stale`; emits `location.osrm_graph.promoted` |
| `POST /v1/admin/location/osrm-graphs/{osrm_graph_id}/rollback` | SRE/admin protected action; `Idempotency-Key`, step-up, case required | `{target_osrm_graph_id, rollback_reason, case_id}` | `{active_osrm_graph_id:target_osrm_graph_id, rolled_back_from_graph_id, invalidated_quote_count}` | `osrm_graph.rollback_target_invalid`, `osrm_graph.health_failed`; emits `location.osrm_graph.rolled_back` |

Example forward geocode request/response:

```json
{
  "request": {
    "query": "12 MG Road Bengaluru",
    "language": "en",
    "country_hint": "IN",
    "bias": {"lat": 12.9716, "lng": 77.5946, "radius_meters": 5000},
    "max_candidates": 3
  },
  "response": {
    "data": {
      "candidates": [
        {
          "candidate_id": "cand_1",
          "display_label": "MG Road, Bengaluru",
          "locality_label": "Bengaluru",
          "lat": 12.975,
          "lng": 77.606,
          "distance_from_bias_meters": 1320,
          "provider_candidate_hash": "pch_abc",
          "confidence": "high"
        }
      ],
      "provider_mode": "fake",
      "cache_status": "miss"
    },
    "meta": {"api_version": "2026-06-15", "request_id": "req_456"}
  }
}
```

Example serviceability response:

```json
{
  "data": {
    "serviceable": true,
    "reason_code": "serviceable",
    "tenant_id": "ten_123",
    "outlet_id": "out_456",
    "zone_id": "zon_789",
    "zone_version_id": "zver_20260615_001",
    "zone_code": "PILOT_CORE",
    "distance_meters": 1840,
    "eta_minutes_bucket": "35",
    "eta_confidence": "high",
    "serviceability_quote_id": "squote_abc",
    "quote_expires_at": "2026-06-15T12:35:00+05:30",
    "osrm_graph_id": "osrm_blr_car_20260615"
  },
  "meta": {"api_version": "2026-06-15", "request_id": "req_123"}
}
```

## State Machines

### Delivery Zone Version

`draft -> validating -> ready_to_submit -> pending_approval -> approved -> publishing -> active -> superseded`

Terminal alternates: `rejected`, `archived`, `rolled_back`.

The state machine is an append-only lifecycle event stream for `delivery_zone_version_event`; immutable geometry and business snapshots do not change after version creation. Invalid transitions fail with `zone.invalid_transition`. Production publish from `ready_to_submit` without approval is denied. A rollback is not an in-place mutation: it appends `rolled_back` to the outgoing active version, appends `active` to the selected prior valid version, updates `delivery_zone.active_zone_version_id`, invalidates affected caches/quotes, emits rollback/cache events, and writes an audit row under the same transaction.

### Serviceability Quote

`created -> bound -> expired`

Alternates: `superseded`, `invalidated`, `blocked`. Checkout consumers must reject expired, invalidated, stale address, stale zone, stale graph, or changed outlet state.

### OSRM Graph

`imported -> validating -> staged -> active -> retired`

Alternates: `failed`, `rolled_back`. Promotion requires validation evidence, active health, rollback target, freshness expiry, emergency disable proof, and flag approval. Graph rollback appends lifecycle events for outgoing and target graphs, swaps the active graph pointer atomically, invalidates ETA caches and stale quotes, emits `location.osrm_graph.rolled_back`, and disables `location.osrm.routing.enabled` if no healthy target graph exists.

## Event Contracts and Analytics Events

All events are registered through V2-051 before production emission. Event payloads use IDs instead of raw address text or full coordinates. Coordinates are either omitted, represented as H3 indexes, or rounded only where V2-052 allows. Every event includes `event_id`, `schema_version`, `occurred_at`, `producer`, `tenant_id`, `request_id`, `actor_type`, `actor_id_hash`, `idempotency_record_scope` and `idempotency_record_ref_hash` when applicable, and `pii_class`.

| Event | Producer | Consumers | Trigger and idempotency | Payload fields | Privacy/retention/replay |
|---|---|---|---|---|---|
| `location.geocode.candidate_shown.v1` | location API | analytics, support diagnostics, cost dashboard | forward/reverse response returned; key `request_id:candidate_hash` | `direction`, `provider_mode`, `cache_status`, `candidate_count`, `provider_candidate_hashes`, `accuracy_policy`, `rate_limit_bucket` | no raw query/address; retain 90 days; replay safe for analytics only |
| `location.geocode.candidate_selected.v1` | customer app via address API | analytics, quality scoring | user selects a candidate; key `address_id:provider_candidate_hash:version` | `address_id`, `provider_candidate_hash`, `distance_from_pin_meters_bucket`, `locality_match` | no raw coordinates; retain 180 days |
| `location.address.pin_moved.v1` | address API | analytics, quote invalidator, support | confirmed pin changes; key `address_id:old_version:new_version` | `address_id`, `old_version`, `new_version`, `source`, `accuracy_bucket`, `invalidated_quote_ids` | address ID is personal data; retain per address audit policy; replay invalidates idempotently |
| `location.address.pin_confirmed.v1` | address API | analytics, serviceability precompute | address created or pin confirmed; key `address_id:version` | `address_id`, `source`, `manual_pin_reason?`, `provider_candidate_hash?`, `accuracy_bucket`, `serviceability_status` | no raw address; retain per address audit policy |
| `location.address.save_failed.v1` | address API | analytics, support diagnostics | validation/provider/locality conflict failure; key `request_id:error_code` | `error_code`, `source`, `accuracy_bucket`, `provider_mode`, `conflict_type?` | no raw rejected text; retain 90 days |
| `location.serviceability_quote.created.v1` | serviceability API | checkout, analytics, support | quote row inserted; key `quote_id` | `quote_id`, `address_id`, `zone_id?`, `zone_version_id?`, `osrm_graph_id?`, `reason_code`, `eta_confidence`, `expires_at` | personal data by address ID; retain quote lifetime plus 90 days unless order-bound |
| `location.serviceability_quote.bound.v1` | checkout consumer | analytics, support | checkout binds quote; key `quote_id:order_id` | `quote_id`, `order_id`, `zone_version_id`, `osrm_graph_id`, `bound_at` | follows order retention; replay idempotent |
| `location.serviceability_quote.expired.v1` | quote expiry worker | checkout, analytics | quote expires; key `quote_id:expired` | `quote_id`, `expired_at`, `reason_code` | retain 90 days; replay idempotent |
| `location.serviceability_quote.invalidated.v1` | zone/cache/address/graph worker | checkout, support, analytics | address pin, zone, outlet prep, graph, or suspension change; key `quote_id:invalidator_event_id` | `quote_id`, `invalidator_type`, `zone_version_id?`, `osrm_graph_id?`, `invalidated_at` | retain 180 days; replay idempotent |
| `location.serviceability_quote.superseded.v1` | serviceability API | checkout, analytics | newer quote replaces prior quote; key `old_quote_id:new_quote_id` | `old_quote_id`, `new_quote_id`, `address_id`, `reason_code` | retain 90 days |
| `location.delivery_zone.draft_created.v1` | operator service-area API | operator dashboard, audit | zone metadata created; key `zone_id:first_version_id` | `zone_id`, `zone_version_id`, `outlet_id`, `zone_code`, `exclusive`, `priority` | tenant-scoped; retain with zone history |
| `location.delivery_zone.validation_failed.v1` | zone validation worker | operator dashboard, analytics | validation returns errors; key `zone_version_id:validation_hash` | `zone_id`, `zone_version_id`, `error_codes`, `warning_codes`, `area_sq_km_bucket`, `vertex_count_bucket` | no geometry payload; retain 180 days |
| `location.delivery_zone.approval_requested.v1` | operator API | approver queue, audit | approval requested; key `approval_id` | `zone_id`, `zone_version_id`, `requested_by_hash`, `case_id?` | retain with approval audit |
| `location.delivery_zone.approved.v1` / `location.delivery_zone.rejected.v1` | approval API | operator dashboard, audit | approver decision; key `approval_id:decision` | `zone_id`, `zone_version_id`, `decision`, `reason_code`, `case_id?` | retain with approval audit |
| `location.delivery_zone.published.v1` | publish API | cache invalidator, checkout, analytics, support | successful publish transaction commits; key `zone_id:zone_version_id:published_at` | `zone_id`, `zone_version_id`, `superseded_zone_version_id?`, `outlet_id`, `invalidated_quote_count` | no geometry payload; retain with zone history; replay cache invalidation idempotently |
| `location.delivery_zone.rolled_back.v1` | rollback API | cache invalidator, checkout, support | rollback transaction commits; key `zone_id:target_zone_version_id:case_id` | `zone_id`, `rolled_back_from_version_id`, `active_zone_version_id`, `case_id`, `invalidated_quote_count` | no geometry payload; retain with zone history |
| `location.delivery_zone.cache_invalidated.v1` | cache invalidator | serviceability, ETA cache, analytics | affected cells/quotes invalidated; key `source_event_id:cache_kind` | `source_event_id`, `cache_kind`, `h3_resolution`, `affected_cell_count`, `invalidated_quote_count` | aggregate only; retain 180 days |
| `location.provider_call.reconciled.v1` | provider ledger reconciler | V2-049, SRE, finance dashboard | scheduled reconciliation closes provider ledger window; key `provider:operation:date` | `provider`, `operation`, `call_count`, `cost_units`, `denied_count`, `cache_hit_count`, `mismatch_count` | aggregate, tenant/outlet IDs allowed; retain 400 days |
| `location.osrm_graph.promoted.v1` | SRE graph API | ETA cache, checkout, SRE dashboard | graph promotion commits; key `region:profile:osrm_graph_id` | `osrm_graph_id`, `previous_graph_id`, `region`, `profile`, `freshness_expires_at`, `validation_artifact_uri` | no customer PII; retain 400 days |
| `location.osrm_graph.rolled_back.v1` | SRE graph API | ETA cache, checkout, SRE dashboard | graph rollback commits; key `region:profile:target_graph_id:case_id` | `rolled_back_from_graph_id`, `active_osrm_graph_id`, `case_id`, `invalidated_quote_count` | no customer PII; retain 400 days |

## Background Jobs and Async Work

| Job | Trigger | Payload | Idempotency | Recovery |
|---|---|---|---|---|
| `location-provider-ledger-reconciler` | scheduled/V2-049 | provider/date window | provider/date hash | mark mismatch and alert |
| `zone-validation-worker` | version submitted | `zone_version_id` | version ID | rerun validation |
| `zone-cache-invalidator` | publish/rollback | zone/version/cell hints | publish event ID | scan affected H3/bbox and invalidate |
| `eta-cache-pruner` | scheduled | cache kind/window | window hash | safe rerun |
| `osrm-graph-validator` | graph import | graph ID | graph ID | fail graph and keep previous active |
| `osrm-health-prober` | scheduled | active graph ID | graph ID/window | alert and disable routing flag if needed |
| `location-job-replay` | protected admin action | job ID/reason | original job key | replay only terminal safe jobs |

Worker payloads carry IDs only. Workers reload rows, derive tenant/outlet from persisted state, ignore spoofed payload tenant values, and clear tenant context after execution.

## Permissions Matrix

| Action | Allowed Actor | Object Predicate | High-Risk Controls | Denied Tests |
|---|---|---|---|---|
| Geocode own address | customer | authenticated customer tenant and self | rate limit, PII scrub | anonymous, other tenant |
| Manage own address | customer | address customer equals actor | idempotency, expected version | same tenant wrong customer |
| Check serviceability | customer/system | address/customer or service principal scope | cache auth check | unconfirmed address, wrong tenant |
| Read zones | owner/operator/support | tenant/outlet membership or case | redaction | wrong outlet |
| Draft zone | operator | outlet-scoped capability | expected version | read-only role |
| Approve zone | approver/operator manager | same tenant/outlet and not maker where policy requires | step-up for production | same actor approval |
| Publish zone | operator publisher | approved version, outlet scope | advisory lock, audit | stale version, wrong outlet |
| Roll back zone version | operator publisher/platform admin | prior valid version, outlet scope, sealed case for production | step-up, idempotency, audit, cache and quote invalidation | missing case, stale version, wrong outlet, invalid target |
| View cross-tenant overlap details | platform admin | sealed case | step-up, audit | tenant operator, support without case |
| Promote OSRM graph | SRE/admin | graph validation passed | protected action, rollback target | missing rollback |
| Roll back OSRM graph | SRE/admin | healthy rollback target and active incident/change case | protected action, step-up, cache and quote invalidation | missing case, unhealthy target |
| Replay job | SRE/admin | job row tenant matches case | reason, step-up | non-terminal job without approval |

## Support/Admin Visibility

Support and admin diagnostics are read-only unless a separate protected action is listed in the permission matrix.

| View or workflow | Actor | Fields visible | Required case/audit | User-facing explanation |
|---|---|---|---|---|
| Address diagnostic | support agent | address label masked to first 12 characters, H3 res 9/10, accuracy bucket, source, pin confirmation status, provider candidate hash prefix, serviceability status | case ID, customer predicate, audit event | "We could not verify the saved pin" or "The pin is outside the current delivery area" |
| Serviceability diagnostic | support agent | quote ID, reason code, zone ID/code, zone version ID, ETA confidence, graph ID, expiry, invalidator type | case ID, object predicate, audit event | reason-code mapped copy; no cross-tenant overlap detail |
| Cross-tenant overlap detail | platform admin only | conflicting tenant/outlet IDs, geometry relationship summary, validation artifact URI | sealed case, step-up, audit event | not exposed to tenant operators or customers |
| Provider call diagnostic | SRE/security/privacy | provider, operation, mode, request/response hash, cache status, latency, cost units, error class | incident/change case, step-up for raw exception request | "Provider unavailable" or "Address lookup is temporarily limited" |
| Rollback runbook execution | SRE/operator publisher | target version/graph, invalidated cache/quote counts, emitted event IDs | case ID, step-up, audit, post-action verification artifact | support can explain that delivery coverage/ETA was restored to the prior approved version |

Support correction of a customer's address requires the customer to confirm the corrected pin in the app unless a legal/safety exception is approved by Security/Privacy and audited as `support_corrected`.

## Security and Privacy

- Provider secrets are secret-manager refs only.
- `NEXT_PUBLIC_MAPBOX_TOKEN` is public config but restricted to operator-dashboard origins and excluded from customer/rider/picker bundles.
- Provider egress is minimized and scrubbed before call.
- Coordinates are exact only in authoritative address/order records. Caches use H3 or rounded representative coordinates where possible.
- Raw provider payloads are off by default. Store hashes and redacted parsed facts.
- Support access requires a case and object predicate.
- Cross-tenant overlap details require sealed platform access.
- Logs, metrics, traces, analytics, and screenshots must not include raw address text, full coordinates, provider tokens, full provider payloads, phone numbers, OTPs, payment data, or other tenant names.

### Retention, Deletion, Export, and Redaction

| Data class | Default retention | Export/delete behavior | Support masking | Production gate |
|---|---|---|---|---|
| Customer address display text and exact point | Active account lifetime; archived on user delete unless referenced by order/quote evidence | export includes user-entered address and exact point; delete redacts display text and archives exact point unless legal/order retention requires snapshot | display text masked after first 12 characters; exact point hidden from support map by default | V2-052/DPO approval required before production |
| Provider candidate parsed facts | 30 days from candidate display unless saved as `provider_candidate_hash` link | export includes selected candidate label only if saved; delete removes unsaved candidate facts | hash prefix and confidence only | raw payload gate must remain closed unless DPO approves exception |
| `location_provider_call` ledger | 400 days aggregate/ledger facts for reconciliation | no raw query/address in export; delete retains aggregate cost facts without customer/address linkage | provider, operation, status, latency bucket, cost units only | V2-049 and V2-052 sign-off |
| Serviceability quotes | quote lifetime plus 90 days; order-bound quote follows order retention owner | export includes quote ID, reason code, zone/version IDs, ETA bucket; delete detaches customer ID when no order reference remains | reason code and IDs only | V2-052 sign-off |
| Zone geometry and lifecycle events | retained with tenant/outlet operational history | tenant export includes own geometry/history; cross-tenant overlap details excluded | overlap detail redacted except sealed platform case | overlap privacy gate |
| Audit events and protected action logs | 400 days minimum or V2-052 audit retention, whichever is longer | not deleted while security/legal retention applies; export includes actor/action metadata where allowed | actor IDs hashed unless security admin | V2-052 sign-off |
| Raw provider payload exception | prohibited by default | never exported to normal users; deletion and retention must follow exception artifact | inaccessible to support; DPO/security only | BLOCKED DECISION BD-014-005 |

Raw provider payload exception workflow:

1. Security/Privacy and DPO approve a dated exception artifact with purpose, provider operation, exact fields, retention duration, access roles, redaction, and deletion plan.
2. SRE enables the scoped raw-payload flag for the approved tenant/environment only.
3. Every raw access requires sealed case, step-up, audit event fields `case_id`, `purpose`, `payload_hash`, `actor_id_hash`, and expiry.
4. Expiry job deletes the raw payload and keeps only the hash plus approval artifact reference.

Provider import isolation:

- Backend provider adapters may import Mappls/OSRM clients only from `server/location/providers/mappls/**`, `server/location/providers/osrm/**`, and fixture/test directories.
- Operator dashboard may import `mapbox-gl` only from the service-area editor module path owned by V2-013; customer, rider, picker, checkout, and support bundles must not import Mapbox, Mappls, or OSRM client packages.
- CI must include `lint:location-provider-boundaries`, failing on forbidden imports, `NEXT_PUBLIC_MAPBOX_TOKEN` outside operator dashboard config, public OSRM demo URLs, or provider secrets in client bundles.
- Production Mapbox tokens must use an exact allowlist of operator dashboard origins. Wildcards, localhost, customer domains, rider domains, picker domains, and checkout domains fail the production gate.

## Failure Modes

| Failure | Behavior | Recovery | Required Test |
|---|---|---|---|
| Mappls disabled | no egress; stable disabled error or fake fixture | enable only after gates | flag-off test |
| Provider auth/quota failure | stable provider error; no credential leak | rotate or quota/cost runbook | 401/403/limit fixture |
| Provider timeout | return retryable stable error, no Google/Mapbox fallback | provider outage runbook | timeout fixture |
| OSRM `NoRoute` | `eta_unavailable` or low confidence if cache safe | no-route support path | no-route fixture |
| OSRM outage | exact cache, then H3 LKG, then block ETA-dependent checkout | OSRM outage runbook | outage E2E |
| Bad graph promotion | promotion blocked or rolled back | restore previous graph | graph rollback drill |
| Invalid polygon | field errors; publish disabled | operator fixes/imports | self-intersection fixture |
| Overlap conflict | generic tenant error; sealed details only | adjust polygon or platform case | privacy test |
| Concurrent publish | one wins; one gets conflict | retry latest version | advisory-lock test |
| Mapbox token missing | vertex table/import path works; map canvas disabled | token runbook | visual fallback test |
| Cache invalidation missed | recovery job replays invalidation | rerun by event ID | crash-after-commit test |

## Edge Cases

- Point exactly on a polygon boundary.
- Multiple same-tenant zones cover one point.
- H3 cell crosses a polygon boundary.
- GPS accuracy worse than 100 meters.
- Provider returns candidate far from confirmed pin.
- Address text locality conflicts with coordinate locality.
- Operator submits hole, multipolygon, unclosed ring, antimeridian crossing, duplicate adjacent point, too many vertices, too small polygon, or too large polygon.
- Graph promotion races with ETA computation.
- Customer changes address pin between quote and checkout.
- Tenant or outlet is suspended after quote creation.

## UI/UX Requirements

| Route | Purpose | Required States |
|---|---|---|
| `/(operator)/service-areas` | List zones by outlet/status/priority. | first load, empty, filtered empty, permission denied, outlet switch, stale data, API error, read-only role |
| `/(operator)/service-areas/new` | Create zone metadata. | duplicate code, wrong outlet denied, unsaved changes, submit replay |
| `/(operator)/service-areas/[zoneId]` | Edit/validate/submit/publish polygon version. | map load failure, token missing, invalid polygon, overlap conflict, pending approval, approved, publish conflict, keyboard mode |
| `/(operator)/service-areas/[zoneId]/history` | View versions, approvals, validation, audits. | no history, redacted overlap, archived version, permission denied |

UI must include a keyboard vertex table with add/remove/reorder/paste CSV/validate/focus-first-error. Map canvas controls require accessible alternatives. Publish controls remain disabled until server validation and approval policy pass.

## Observability

Metrics:

- `location_geocode_requests_total{provider,direction,result,cache_status}`
- `location_geocode_duration_seconds{provider,direction,result}`
- `location_provider_rate_limited_total{provider,operation,reason}`
- `location_provider_cache_hit_total{provider,operation,cache_kind}`
- `location_serviceability_checks_total{result,reason_code,delivery_mode}`
- `location_serviceability_duration_seconds{result}`
- `location_eta_requests_total{provider,result,confidence}`
- `location_eta_duration_seconds{provider,result}`
- `location_osrm_up{profile,region}`
- `location_osrm_graph_age_seconds{profile,region}`
- `location_osrm_route_failures_total{reason}`
- `location_delivery_zone_publish_total{result}`
- `location_delivery_zone_invalid_total{reason,active}`
- `location_delivery_zone_overlap_total{policy,result}`
- `location_cache_invalidation_lag_seconds{cache_kind}`

Traces: `location.geocode.forward`, `location.geocode.reverse`, `location.provider.rate_limit`, `location.provider.cache_lookup`, `location.address.save`, `location.serviceability.check`, `location.postgis.st_covers`, `location.eta.compute`, `location.osrm.route`, `location.zone.validate`, `location.zone.overlap_check`, `location.zone.approval`, `location.zone.publish`, `location.cache.invalidate`, `location.osrm_graph.promote`.

Alerts:

- P0: cross-tenant/outlet service-area mutation succeeds.
- P1: OSRM active route health down for more than 2 minutes.
- P1: `eta_unavailable` exceeds 5 percent for 10 minutes on active checkout traffic.
- P1: active zone validation failure count > 0.
- P1: Mappls geocode timeout/error rate exceeds 10 percent for 10 minutes excluding client rate limits.
- P1: cost guard/quota denials affect more than 3 percent of authenticated geocode attempts for 10 minutes.
- P2: graph age exceeds freshness target.
- P2: Mapbox token missing/rejected in production operator dashboard.
- P2: cache invalidation lag exceeds 5 minutes after zone publish.

Dashboards:

| Dashboard | Owner | Required panels | Privacy constraints | Support action |
|---|---|---|---|---|
| Location funnel | Delivery Platform/Product Analytics | candidate shown, candidate selected, pin moved, pin confirmed, address save failed by reason, accuracy bucket, provider mode | no raw address text, no full coordinates, actor IDs hashed | investigate save-failure spikes by reason code |
| Serviceability quote lifecycle | Delivery Platform/Checkout | quote created, bound, expired, invalidated, superseded, ETA confidence, graph ID, zone version ID, checkout rejection reason | address IDs hashed outside sealed support | compare invalidation spikes with zone/graph events |
| Polygon workflow | Store Operations/Operator Dashboard | draft created, validation failed by code, approval requested, approved/rejected, published, rolled back, cache invalidated, invalidation lag | no geometry payload in analytics; own-tenant only | coach operators and detect risky rollback volume |
| Provider cost and quota | SRE/Finance/V2-049 | calls by provider/operation/cache status, denied count, cost units, budget burn, 80 percent warning, 95 percent hard deny, reconciliation mismatches | aggregate by tenant/outlet; no raw query/address | rotate key, adjust budget gate, or keep egress disabled |
| OSRM graph health | SRE | active graph age, freshness expiry, route health, drift fixture result, rollback target status, routing flag state, ETA unavailable rate | no customer PII | promote/rollback/disable routing runbook |

Monitoring ownership:

- SRE owns alert routing, dashboards, graph health probes, emergency disable drill evidence, and incident response.
- Delivery Platform owns serviceability, geocode, ETA, cache, quote, and event-schema correctness.
- Store Operations owns pilot geography pass/fail, polygon workflow acceptance, and overlap policy review.
- Security/Privacy owns retention, raw payload exceptions, support redaction, and sealed overlap access audits.

## Testing Plan

Unit tests:

- PII scrubber, coordinate validator, provider auth strategy selection, cache keys, ETA bucket logic, zone version lifecycle event reducer, polygon validator thresholds, permission predicates, provider conflict reason selection, retention class resolver.

Integration tests:

- PostGIS `ST_Covers` inside/outside/boundary fixtures, `ST_IsValidDetail`, RLS isolation, fake Mappls success/timeout/quota/malformed/equal-rank/language fixtures, OSRM `Ok`/`NoRoute`/`NoTable`/null cell/timeout/malformed/snap-distance fixtures, publish transaction, rollback transaction, cost guard deny, H3 prefilter near-boundary forcing PostGIS authority.
- Address conflict tests: GPS `<=50`, `51..100`, and `>100` meter accuracy paths; provider candidate within 150 meters; provider candidate beyond 150 meters; normalized locality mismatch; manual override audit; save failure event without raw text.
- Retention/redaction tests: candidate expiry, provider ledger aggregate retention, raw payload denial, DPO exception expiry deletion, user export payload, user deletion redaction, support masked fields, sealed-case raw access audit.

Contract tests:

- OpenAPI request/response examples, nullable fields, enum values, problem codes, idempotency headers, generated TypeScript client drift, Mappls account fixtures, OSRM v5.24 route/table fixtures, V2-051 event schemas, event idempotency record references, PII class labels, replay behavior.
- Provider import boundary CI test `lint:location-provider-boundaries` fails on Mappls/OSRM/Mapbox imports outside allowed backend/editor modules, public OSRM demo URLs, provider secrets in client bundles, or `NEXT_PUBLIC_MAPBOX_TOKEN` usage outside operator dashboard config.

E2E tests:

- Customer GPS save serviceable, low-accuracy GPS confirmation, provider-pin conflict manual override, manual address outside zone, expired quote revalidation, operator polygon validate/publish/rollback, wrong-outlet deny, OSRM outage fallback ladder, Mapbox token missing fallback, graph promote/rollback.

Permission/abuse tests:

- Same-tenant wrong customer deny, same-tenant wrong outlet deny, support without case deny, sealed overlap access audit, queue payload tenant spoof ignored, rate/cost denies before provider egress, support correction requires step-up.

Concurrency/crash tests:

- Concurrent publish, publish rollback race, publish crash before cache invalidation, rollback crash after active pointer swap, quote during publish, provider timeout after success, graph promotion race with ETA, graph rollback while quotes are expiring, cache invalidation replay idempotency.

UI/a11y/visual tests:

- Playwright/axe for all routes, keyboard-only polygon creation, invalid polygon states, pending approval, conflict, token-missing fallback, high contrast, 200 percent zoom, long localized strings, read-only mobile width.

## Acceptance Criteria

- [ ] Data model migrations, indexes, constraints, RLS, and validation SQL pass in CI/staging.
- [ ] Mappls and OSRM adapters compile against fakes and fixtures without live keys.
- [ ] Live provider egress is disabled by default and fails closed without evidence.
- [ ] Address save requires confirmed server-validated pin and returns serviceability status.
- [ ] Address conflict rules pass for GPS accuracy buckets, provider candidate distance over 150 meters, locality mismatch, manual override audit, and redacted failure events.
- [ ] Serviceability returns stable zone/version IDs, reason code, quote ID, ETA bucket, ETA confidence, and graph ID where applicable.
- [ ] Serviceability proves PostGIS, not H3, is authoritative for boundary-near points, multi-zone H3 cells, stale zone versions, and cache misses.
- [ ] OSRM route/table parser handles `Ok`, `NoRoute`, `NoTable`, null cells, malformed payloads, timeouts, and snap-distance downgrade.
- [ ] OSRM graph production gate proves source, owner, cadence, freshness expiry, golden-route drift thresholds, health probes, and rollback artifact.
- [ ] Polygon publish is versioned, approval-checked, idempotent, overlap-checked, cache-invalidating, event-emitting, and audit logged.
- [ ] Polygon validator enforces exact thresholds for holes, multipolygons, antimeridian crossing, area min/max, vertex counts, simplification tolerance, and perimeter.
- [ ] Rollback contracts pass for zone version rollback and OSRM graph rollback, including endpoint permissions, idempotency, lifecycle events, audit rows, cache invalidation, quote invalidation, and support runbook evidence.
- [ ] Operator editor has map and non-map keyboard paths with visual/a11y tests.
- [ ] Permission matrix allow/deny tests pass.
- [ ] OpenAPI examples, request/response schemas, enum values, nullable fields, stable errors, idempotency headers, and generated client drift gates pass.
- [ ] Event schemas are registered with producer, consumer, schema version, trigger timing, payload fields, idempotency record references, PII classes, retention, and replay behavior.
- [ ] Provider cost and quota analytics prove call counts, cache hits, denial thresholds, budget burn, reconciliation mismatches, and sealed support overrides without raw address text.
- [ ] Retention/redaction/deletion/export tests pass for addresses, provider facts, quotes, audit rows, raw payload denial, raw-payload exception expiry, and support masking.
- [ ] Provider import boundary CI rejects forbidden Mappls/OSRM/Mapbox imports and token leaks outside backend/operator editor boundaries.
- [ ] Dashboards, alerts, and runbooks are linked in release evidence.
- [ ] Rollback drills pass for provider disable, OSRM outage, bad graph, invalid active polygon, and editor kill switch.
- [ ] Pilot geography validation artifact includes dataset composition, pass/fail thresholds, boundary review, owner sign-offs, failed-case triage, and rollout decision.
- [ ] Inline production gate checklist has dated artifacts and required sign-offs for Mappls, OSRM, Mapbox, cost guard, H3 tuning, overlap policy, pilot geography, raw payload retention, emergency disable, and migration rollback.

## Rollout Plan

1. Ship schemas, RLS, OpenAPI, event schemas, fake adapters, OSRM fixtures, and flags disabled.
2. Run local/CI PostGIS, H3 boundary, OpenAPI, event, import-boundary, retention, and OSRM fixture contract tests.
3. Build operator service-area routes against mocks and vertex table fallback with Mapbox disabled by default.
4. Configure staging Mappls credentials and cost guard with live egress limited to tenant-internal test accounts.
5. Configure staging OSRM graph and run golden route/no-route/boundary/drift fixtures.
6. Configure Mapbox staging token and verify exact origin allowlist, revoke drill, and missing-token fallback.
7. Publish and roll back one pilot outlet zone in staging, validating approvals, overlaps, audit, events, quote invalidation, cache invalidation, and support diagnostics.
8. Run pilot geography validation against the deterministic criteria below.
9. Enable production per tenant/outlet only after every inline production gate is passed and no BLOCKED DECISION remains open.
10. Roll back by disabling provider/OSRM/polygon flags, preserving reads and snapshots, invalidating stale quotes/caches, restoring the previous zone version or OSRM graph where healthy, and blocking ETA-dependent checkout when no safe quote exists.

## Production Gate Checklist

No item in this table is satisfied by reference to an external `remaining_gates.md`; production readiness requires the inline gate to have current artifacts. "Evidence status: missing" means the spec remains blocked as of 2026-06-15.

| Gate ID | Owner | Pass criteria | Artifact path or link | Required sign-offs | Evidence date/status |
|---|---|---|---|---|---|
| LOC-GATE-001 Mappls commercial/auth/quota/cache/SLA | SRE, Security/Privacy, Delivery Platform | commercial account active, selected auth mode documented, quota visible, cache permission approved, SLA/outage runbook linked, provider egress dry run passes without raw PII | `release_evidence/V2-014/mappls-provider-gate.md` | SRE, Security/Privacy, Delivery Platform | missing as of 2026-06-15 |
| LOC-GATE-002 Cost guard thresholds | V2-049 owner, SRE, Finance | tenant/outlet daily budget, unit costs, 80 percent warning, 95 percent hard deny, support override TTL, reconciliation dashboard, deny test | `release_evidence/V2-014/provider-cost-guard.md` | V2-049 owner, SRE, Finance | missing as of 2026-06-15 |
| LOC-GATE-003 OSRM graph source/cadence/freshness/rollback | SRE, Delivery Platform | graph source URI/hash, profile checksum, build cadence, owner, <= 7 day freshness target, golden-route drift report, health probe, rollback target, rollback drill | `release_evidence/V2-014/osrm-graph-gate.md` | SRE, Delivery Platform | missing as of 2026-06-15 |
| LOC-GATE-004 Mapbox token isolation | Operator Dashboard, Security | exact production/staging operator origins, no wildcard origins, token scope, revoke drill, bundle import lint, missing-token fallback screenshot | `release_evidence/V2-014/mapbox-token-gate.md` | Operator Dashboard, Security | missing as of 2026-06-15 |
| LOC-GATE-005 H3 tuning and boundary QA | Delivery Platform, QA | H3 resolution selection, boundary-near PostGIS test pass, multi-zone cell test pass, false serviceable rate 0 in pilot boundary set | `release_evidence/V2-014/h3-boundary-qa.md` | Delivery Platform, QA | missing as of 2026-06-15 |
| LOC-GATE-006 Overlap policy | Store Operations, Security/Privacy | same-tenant priority policy approved, exclusive overlap block tested, cross-tenant redaction tested, sealed-case access audited | `release_evidence/V2-014/overlap-policy.md` | Store Operations, Security/Privacy | missing as of 2026-06-15 |
| LOC-GATE-007 Pilot geography validation | Store Operations, QA, Delivery Platform | at least 200 labeled points per pilot outlet: 80 inside, 80 outside, 40 within 50 meters of boundary; 100 percent correct for boundary-critical cases; >= 98 percent overall serviceability classification; all failures triaged | `release_evidence/V2-014/pilot-geography-validation.md` | Store Operations, QA, Delivery Platform | missing as of 2026-06-15 |
| LOC-GATE-008 Raw provider payload retention | Security/Privacy, DPO, V2-052 owner | raw payload retention remains disabled or DPO exception artifact defines fields, purpose, retention, access, deletion, and expiry job; export/delete behavior tested | `release_evidence/V2-014/raw-provider-payload-retention.md` | Security/Privacy, DPO, V2-052 owner | missing as of 2026-06-15 |
| LOC-GATE-009 Emergency disable drill | SRE, Release | proof command or runbook disables live Mappls egress, OSRM routing, polygon publish, and editor Mapbox token within 2 minutes; measured drill artifact and alert silence policy attached | `release_evidence/V2-014/emergency-disable-drill.md` | SRE, Release | missing as of 2026-06-15 |
| LOC-GATE-010 Migration/backfill/rollback | DBA/Platform, Release, SRE | expand/contract plan, concurrent index proof, backfill dry run, snapshot restore procedure, rollback limits, and no-data-loss proof attached | `release_evidence/V2-014/migration-backfill-rollback.md` | DBA/Platform, Release, SRE | missing as of 2026-06-15 |

## Release-Cut Build-Start Patch - 2026-06-16

This patch permits build-start work only for default-off, local, and fake-backed serviceability and routing paths. Implementations may add schemas, generated clients, fixture adapters, fake Mappls/OSRM responders, deterministic H3/PostGIS boundary tests, and disabled flags, but must not enable live provider egress, production OSRM graph promotion, polygon publish, checkout quote binding, or production tenant/outlet rollout before the production gates above pass.

QR suggested or preferred store selection is a lookup hint only. Any QR-derived store, outlet, address, or zone preference must be revalidated through V2-014 serviceability before cart, checkout, fulfillment, or routing use. QR cannot override zone membership, polygon coverage, Mappls/OSRM/H3 constraints, slot eligibility, cart constraints, checkout validation, or fulfillment routing authority.

## Migration, Backfill, and Data Rollback

Migration sequence:

1. Expand: create new tables, nullable columns, constraints marked `NOT VALID`, RLS policies in deny-by-default mode, and indexes concurrently.
2. Backfill: populate H3, provider hashes, quote status, and graph references in batches of <= 5,000 rows with tenant-scoped checkpoints and idempotent retry keys.
3. Validate: run `VALIDATE CONSTRAINT`, RLS deny tests, count reconciliation, sample point verification, and quote invalidation dry run.
4. Cutover: enable read paths first, then write paths behind disabled production flags, then tenant/outlet rollout only after gates pass.
5. Contract: remove deprecated nullable paths only after no clients use the old schema and V2-050 client drift checks pass.

Rollback limits:

- Before cutover, rollback may drop unused new tables/columns after snapshot verification.
- After cutover, rollback must not hard-delete address, zone, graph, quote, or audit rows. It disables writes, restores previous active zone/graph pointers through rollback endpoints, invalidates affected quotes/caches, and uses snapshot restore only under SRE/DBA incident approval.
- Backfill rollback uses checkpoint reversal where possible; otherwise it writes compensating rows and marks affected derived fields for recomputation.

Emergency disable commands must be captured as release evidence:

- Disable `location.geocoding.enabled`, `location.serviceability.enabled`, `location.osrm.routing.enabled`, `location.mapmyindia.route_fallback.enabled`, `location.polygon_editor.enabled`, `location.zone_publish.enabled`, and `location.osrm_graph_promote.enabled`.
- Verify API behavior returns stable fail-closed errors, support diagnostics show the disabled reason, provider egress count remains zero, and checkout blocks ETA-dependent paths without a safe quote.

## Implementation Notes

- Use PostGIS geometry validation before geography storage.
- Keep provider adapters small and fixture-first.
- Do not use public OSRM demo endpoints in production.
- Do not expose route geometry to clients unless a consuming spec explicitly requires it.
- Keep Mapbox imports isolated to operator service-area editor modules.
- Build lint should reject Mappls/Mapbox provider imports outside allowed backend/editor boundaries.
- Treat provider docs as evidence to refresh before launch, not as proof of Zapna commercial terms.

## BLOCKED DECISIONS

### BD-014-001 Production Gate Evidence

- Owner: Release, SRE, Delivery Platform, Store Operations, Security/Privacy.
- Required decision/evidence: every LOC-GATE row must have a dated artifact, pass/fail result, and required sign-offs.
- Engineering gate: production-bound V2-014 work, live provider egress, OSRM graph promotion, zone publish, checkout quote binding, and tenant/outlet rollout remain blocked until all gate artifacts pass.

### BD-014-002 Mappls Commercial, Auth, Cache, and SLA

- Owner: SRE, Security/Privacy, Delivery Platform.
- Required decision/evidence: selected Mappls SKU, auth mode, quota, commercial cache permission, routing fallback permission if used, SLA/outage response, credential environment, and privacy approval.
- Engineering gate: `location.geocoding.enabled` and any live provider mode stay disabled until LOC-GATE-001 passes.

### BD-014-003 OSRM Graph Source, Cadence, and Rollback Owner

- Owner: SRE and Delivery Platform.
- Required decision/evidence: graph source, build cadence, graph owner, golden fixture set, rollback graph policy, graph freshness artifact, and incident owner.
- Engineering gate: `location.osrm.routing.enabled` and `location.osrm_graph_promote.enabled` stay disabled until LOC-GATE-003 passes.

### BD-014-004 Mapbox Production Origin Allowlist

- Owner: Operator Dashboard and Security.
- Required decision/evidence: exact production and staging operator dashboard origins for Mapbox token scope, token owner, revoke runbook, and proof no customer/rider/picker/checkout bundle contains the token or Mapbox imports.
- Engineering gate: production polygon editor map canvas stays disabled until LOC-GATE-004 passes; vertex table fallback must remain available.

### BD-014-005 Raw Provider Payload Retention

- Owner: Security/Privacy, DPO, and V2-052 owner.
- Required decision/evidence: either explicit decision to keep raw payload retention prohibited, or a DPO exception artifact naming exact fields, purpose, retention, access, deletion, and expiry job.
- Engineering gate: raw provider payload storage remains prohibited until LOC-GATE-008 passes.

### BD-014-006 Multi-Outlet Routing

- Owner: Delivery Platform and V2-062 owner.
- Required decision/evidence: if V2-062 is accepted, define multi-outlet serviceability routing authority, overlap/tie-breaks, checkout quote binding, and support explanation.
- Engineering gate: automatic multi-outlet routing remains out of scope; V2-014 returns `multi_outlet_routing_disabled` where a single pilot outlet cannot be selected deterministically.

## Definition of Done

Spec repair done means V2-014 no longer claims production readiness, includes source-of-truth, role/permission, OpenAPI, event, analytics, security/privacy, support, testing, rollout, rollback, monitoring, and blocked-decision sections, and names all remaining gates explicitly.

Implementation done means V2-014 schemas, adapters, APIs, serviceability, ETA cache, polygon approval/publish, UI routes, observability, and tests pass against fake/local/staging fixtures with all live provider flags disabled by default and every generated contract registered.

Production done means every inline LOC-GATE row has current passing evidence, no BD-014 decision remains open, live egress is cost-guarded and audited, a Zapna-controlled OSRM graph is active and rollback-tested, pilot geography passes, support runbooks exist, and tenant/outlet rollout has emergency disable proof.

## Source References

- Mappls Geocoding API, accessed 2026-06-13: https://developer.mappls.com/documentation/sdk/rest-apis/mappls-maps-geocoding-rest-api-example/Readme/
- Mappls Reverse Geocoding API, accessed 2026-06-13: https://developer.mappls.com/documentation/sdk/rest-apis/mappls-maps-reverse-geocoding-rest-api-example/Readme/
- Mappls Token Generation API, accessed 2026-06-13: https://developer.mappls.com/documentation/sdk/Legacy/rest-apis%20Legacy/mappls-token-generation-api/readme/
- Mappls Route / Driving Directions API, accessed 2026-06-13: https://developer.mappls.com/documentation/sdk/rest-apis/mappls-routing-api/readme/
- Mappls Predictive Routing API, accessed 2026-06-13: https://developer.mappls.com/documentation/sdk/rest-apis/mappls-predictive-routing-api/readme/
- OSRM API v5.24.0, accessed 2026-06-13: https://project-osrm.org/docs/v5.24.0/api/
- Project-OSRM HTTP API docs, accessed 2026-06-13: https://github.com/Project-OSRM/osrm-backend/blob/master/docs/http.md
- Project-OSRM repository README, accessed 2026-06-13: https://github.com/Project-OSRM/osrm-backend
