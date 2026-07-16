spec_id: V2-067
title: Customer Context, Profile, Address Book, And Bootstrap
contract_status: approved_direction_pending_implementation
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: BLOCKED_PENDING_IMPLEMENTATION_VERIFICATION_AND_INDEPENDENT_REVIEW
updated_at: 2026-07-13

# V2-067: Customer Context, Profile, Address Book, And Bootstrap

## Status And Purpose

V2-067 closes the customer-context gap in the one-supermarket journey. It owns
the minimal commerce profile, saved addresses, selected address, and the
customer bootstrap projection consumed by `apps/customer-app`.

V2-026 remains the identity, authentication, session, OTP, and phone-change
authority. V2-067 never verifies identity proof, changes an auth phone number,
or creates a parallel session system. V2-014 remains serviceability authority.

## Launch-Core Scope

- Return one aggregated customer bootstrap projection containing the V2-050
  client/version decision, V2-026 session summary, store/outlet summary,
  selected address, latest V2-014 serviceability summary, domain-owned guard
  states, and server time.
- Store a minimal customer commerce profile: display name, locale, profile
  version, and consent-document references already accepted through approved
  flows.
- Create, list, update, archive, and select customer-owned addresses.
- Preserve immutable address snapshots already attached to quotes and orders.
- Return masked receiver data to normal customer reads and minimize receiver
  data exposed to operator, picker, rider, support, logs, and events.
- Signal when an address/context change requires V2-068 cart reconciliation.

## Rich-Commerce Follow-On Scope

- Consume a customer-confirmed pin and normalized address candidate from V2-070.
- Expose account settings needed by V2-045 grocery subscriptions and V2-073
  supporter membership without owning either aggregate.
- Preserve safe deep-link/bootstrap admission decisions for later V2-010 routes.

## Out Of Scope

- OTP delivery or verification, login, session refresh, phone-number change,
  account recovery, staff roles, or capability evaluation owned by V2-026.
- Live geocoding, reverse geocoding, map provider calls, serviceability rules,
  ETA, scheduled capacity, cart totals, orders, payments, support cases,
  multi-store discovery, or stored payment instruments.
- Trusting tenant, store, outlet, customer, or phone identity from request-body
  fields.

## Dependencies, Consumers, And Foundation

| Dependency | Use |
|---|---|
| V2-004 | Postgres, RLS, request context, idempotency, problem envelope, audit plumbing. |
| V2-026 | Authenticated customer actor, session assurance, OTP and phone-change ownership. |
| V2-050 | `/v1` lifecycle, version policy, OpenAPI and generated TypeScript clients. |
| V2-010 | Customer-app route and state consumer. |
| V2-014 | Serviceability decision for the selected address. |
| V2-068 | Optional downstream consumer that reconciles its cart after selected address/context changes. |
| V2-070 | Optional normalized candidate and customer-confirmed map pin. |

V2-067 core profile/address/context implementation does not depend on V2-068.
It emits a typed context-change result that V2-068 may consume later. V2-068
does depend on V2-067 before enabling checkout, so the implementation DAG is
acyclic.

## Module Design

The `customercontext` module has one interface: compose bootstrap context, read
profile/address state, execute a typed profile or address command, and select an
address. The existing bootstrap handler and customer HTTP routes are adapters
over that interface; masking, ownership, versioning, selection, retention, and
snapshot rules are not reimplemented in mobile or route handlers.

Postgres is local-substitutable. V2-014 and V2-070 are owned-module dependencies
reached through typed ports only where a real deployment seam exists. V2-068 is
a downstream consumer: the interface emits a typed context-change result for an
adapter to deliver, and `customercontext` never synchronously calls the cart
module. A nullable serviceability projection keeps launch-core reads available
during downstream failure. Tests use the module interface with a local database
and in-memory adapters, asserting customer-visible context, conflicts, masking,
snapshots, erasure, and emitted reconciliation facts rather than repositories or
bootstrap assembly helpers.

## Authority And Privacy Rules

- `customer_id` is derived from the authenticated V2-026 actor.
- `tenant_id`, `store_id`, and `outlet_id` are derived from persisted storefront
  context. Client-supplied identity fields are never authoritative.
- Profile name is commerce profile data, not identity proof.
- Changing the login phone number is rejected by V2-067 and must use the
  V2-026-owned verified phone-change flow.
- Every address is customer-owned, tenant-scoped, versioned, and protected by
  RLS plus object ownership checks. Same-tenant cross-customer access is denied.
- Referenced addresses are archived, not physically deleted, until retention
  policy permits deletion. Quote/order snapshots never change when the address
  book changes.
- Archiving immediately clears selection. An archived address-book row with no
  quote, order, return, or support reference has receiver fields and exact
  coordinates purged or irreversibly anonymized within 30 days. Referenced
  snapshots are separate purpose-bound copies with `retention_class` and
  `purge_after`; they follow the approved order/legal retention schedule and do
  not keep the mutable address-book row alive.
- Production address storage remains disabled until the address-book and
  snapshot retention classes, export/erasure behavior, deletion owner, and
  verification evidence are approved. An expiry/erasure worker remains active
  during rollback and records only non-PII deletion evidence.
- Raw phone, full address text, access tokens, provider payloads, and precise
  coordinates are forbidden in logs, metrics, analytics, push payloads, and
  general audit descriptions.

## Core Data Model

| Record | Purpose |
|---|---|
| `customer_profile` | Auth actor binding, display name, locale, version, timestamps. |
| `customer_address` | Customer-owned address, receiver fields, optional confirmed coordinates, source, version, archive state, retention class, and purge deadline. |
| `customer_storefront_context` | Selected store/outlet/address and monotonically increasing context version. |
| `customer_consent_reference` | Accepted document key/version/time without copying full legal text into profile rows. |
| `customer_bootstrap_projection` | Non-authoritative aggregation metadata or cache for the current bootstrap response. |

Address requirements:

- Coordinates use integer microdegrees, never floats.
- Receiver phone is normalized only through the approved phone utility, stored
  encrypted where persistence is required, and returned masked by default.
- Address source is `manual`, `saved`, or `geocoder_confirmed`; a geocoder
  candidate is not authoritative until the customer confirms it.
- `version` is required for update, archive, and selection.

## HTTP Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/mobile/customer/bootstrap` | Add V2-067 context facts to the existing V2-010/V2-050 customer bootstrap handler. |
| `GET` | `/v1/customer/me` | Read the authenticated customer's minimal commerce profile. |
| `PATCH` | `/v1/customer/me` | Update allowed profile fields with idempotency and expected version. |
| `GET` | `/v1/customer/addresses` | List active customer-owned saved addresses. |
| `POST` | `/v1/customer/addresses` | Create a manual or customer-confirmed address. |
| `PATCH` | `/v1/customer/addresses/{address_id}` | Update an owned address with expected version. |
| `DELETE` | `/v1/customer/addresses/{address_id}` | Archive an owned address with expected version. |
| `PUT` | `/v1/customer/context/address` | Select an owned address and return context/serviceability/reconciliation facts. |

Every mutation requires `Idempotency-Key`; revision-sensitive mutations also
require `If-Match` or `expected_version`. V2-067 extends the existing
V2-010/V2-050 `/v1/mobile/customer/bootstrap` response and must not register a
parallel bootstrap handler. It uses the existing V2-026 auth routes and does
not register `/v1/customer/auth/*` aliases.

Stable problem codes include:

- `customer.profile_stale`
- `customer.address_not_found`
- `customer.address_incomplete`
- `customer.address_stale`
- `customer.address_in_use`
- `customer.address_not_owned`
- `customer.context_stale`
- `customer.context_reconcile_required`
- `customer.bootstrap_unavailable`

## Roles And Capabilities

| Actor | Allowed | Forbidden |
|---|---|---|
| Customer | Read/update own profile; create/read/update/archive/select own addresses. | Access another customer, alter auth identity, override serviceability. |
| Operator/support | Case- or order-scoped masked snapshot only through owning order/support routes. | Browse the customer's address book or raw receiver phone. |
| Rider/picker | Order-assignment-scoped minimized snapshot only. | Address-book access or edits. |
| System bootstrap composer | Read current authoritative facts and compose a response. | Become an independent authority for auth, store, serviceability, cart, or order state. |

## Customer Context Guards

| Guard | Default | Effect |
|---|---|---|
| `customer_context.bootstrap.enabled` | off | Enables customer bootstrap aggregation. |
| `customer_context.profile.enabled` | off | Enables profile reads and allowed edits. |
| `customer_context.addresses.enabled` | off | Enables address-book mutations. |
| `customer_context.address_selection.enabled` | off | Enables selected-address changes. |

These are V2-067 domain controls, not V2-048 dependencies. Disabling mutations
must preserve bootstrap, owned reads, existing order snapshots, recovery, and
the address expiry/erasure worker.

## State And Conflict Rules

Address lifecycle:

```text
active -> archived
```

Selection lifecycle:

```text
unselected -> selected -> superseded
```

- Selecting an address increments context version even when the address was
  already saved.
- V2-014 is evaluated after selection; its decision is returned, not recomputed
  in V2-067.
- V2-068 decides whether the current cart can be reconciled or must be reviewed.
- An offline or stale mutation never overwrites a newer server version.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Customer includes another customer id in the body. | Ignore the body identity and bind to the authenticated actor; cross-customer lookup is denied. |
| Customer edits an address used by an order. | Create a new address version; the order keeps its immutable snapshot. |
| Customer selects an unserviceable address. | Context may be selected, V2-014 returns the denial, and V2-068 blocks checkout. |
| Geocoder candidate differs from the pin the customer confirms. | The confirmed pin wins; candidate metadata remains non-authoritative. |
| Customer tries to change login phone through profile PATCH. | Reject and route through the V2-026 phone-change flow. |
| Address changes while cart mutations are queued. | Selection returns reconciliation required; checkout stays blocked until V2-068 resolves it. |

## Verification Evidence Required

- RLS and object-ownership tests across customers, tenants, stores, and outlets.
- Idempotency and expected-version tests for every mutation.
- Bootstrap composition tests proving each field retains its owning authority.
- Address snapshot immutability tests across quote and order creation.
- Masking/redaction tests for logs, audit, metrics, analytics, errors, and events.
- Retention/export/erasure tests proving unreferenced archived data is purged
  within 30 days, referenced snapshots follow their own deadline, and rollback
  does not stop deletion.
- Generated-client and route-compatibility evidence through V2-050.
- Rollback tests proving mutation disable preserves owned reads and existing
  order/address snapshots.

## Foundation Usage Evidence

- Owning product/spec slice: V2-067 customer context.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, platform admin, multi-store,
  live POS/ERP, PhonePe.
- New foundation introduced: No.

## Definition Of Done

- One `customercontext` module interface is the caller and test surface; bootstrap and customer HTTP adapters contain no ownership, masking, or retention decisions.
- Customer bootstrap, profile, address CRUD, and selected address have one
  explicit backend owner and generated contracts.
- Auth identity and phone verification remain exclusively V2-026-owned.
- Address/serviceability/cart/order facts retain their respective authorities.
- Cross-customer and cross-tenant access is denied and covered by tests.
- Address snapshots, masking, idempotency, version conflicts, rollback, and
  generated-client compatibility have fresh evidence.
- The existing mobile bootstrap route has one handler, and address-book versus
  referenced-snapshot retention is bounded and verifiably erasable.
- Runtime production enablement remains blocked until implementation,
  verification, privacy review, and independent production-readiness approval.
