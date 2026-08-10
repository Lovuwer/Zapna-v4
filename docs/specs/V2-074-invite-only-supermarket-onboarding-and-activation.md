spec_id: V2-074
title: Invite-Only Supermarket Onboarding And Platform Activation
status: Contract pending implementation
production_readiness: Not self-approved; requires independent review
implementation_status: Pending; specification publication does not authorize runtime enablement
updated_for: Phase 1 multi-supermarket fulfillment contract
updated_at: 2026-08-10

# V2-074: Invite-Only Supermarket Onboarding And Activation

## Purpose And Authority

V2-074 defines the lifecycle that permits multiple independently approved
supermarket tenants to join Zapna. Each supermarket has exactly one outlet.
Deployment authority provisions an expiring, single-use invitation bound to an
approved supermarket reference and owner phone digest. The invited owner proves
that phone through MSG91 OTP, receives the initial owner membership, and then
self-serves setup and configuration. A platform operator activates the
supermarket through the existing `/v1/admin` namespace or the private
onboarding CLI. The HTTP and CLI activation writers invoke the same application
service and transaction boundary. Neither path writes catalog, stock, cart,
order, payment, or customer records directly.

There is no public supermarket-registration or invitation-request endpoint.
Customer identity, an arbitrary verified phone, or possession of a Zapna
session never grants eligibility to create a supermarket. This invite-only
rule overrides earlier Phase 1 text that described public or applicant-driven
self-registration.

V2-004 owns transactions, RLS, idempotency, request context, and audit.
V2-026 owns identity, capabilities, step-up actions, and protected-action
policy. V2-039 owns commercial pricing configuration. V2-050 owns route,
OpenAPI, compatibility, and generated-client publication. V2-024/V2-025/V2-033/
V2-035 own catalog, import, parser, and mapping facts.

The product term “supermarket” maps to the existing canonical `store_id`.
There is no `supermarket_id` column, wire field, or mapping table. `tenant_id`
is the isolation scope and `outlet_id` identifies that store's sole physical
outlet. All V2-074 consumers use this same triple.

## Lifecycle Contract

```text
draft -> configured -> activation_pending -> active -> paused -> active
                                      \-> rejected
rejected -> configured -> activation_pending
active -> closed
paused -> closed
```

These values belong to the separate V2-074 `onboarding_state`. They do not
extend V2-024 `store.status` or `outlet.status`. The exact projection is:

| `onboarding_state` | V2-024 store/outlet status |
| --- | --- |
| `draft`, `configured`, `activation_pending`, `rejected` | `setup` |
| `active` | `active` |
| `paused` | `paused` |
| `closed` | `closed` |

Reject/edit/resubmit changes only onboarding state while store/outlet remain
`setup`. Activation, pause, resume, and close update onboarding plus the
projected store/outlet status in the same V2-004 transaction; no consumer may
infer or write a different mapping.

The supermarket aggregate is immutable in identity and owner binding after
activation. Activation requires exactly one outlet, a valid serviceability
center/radius, an owner membership, a current global taxonomy version, and no
global service-area overlap. `paused` blocks new order admission while accepted
orders remain readable and recoverable. `closed` is terminal and blocks new
catalog publication, carts, quotes, and orders; retained legal/order evidence is
not deleted by closure.

The minimum owner-supplied onboarding data is verified account/phone,
supermarket display name, contact phone, one structured address, confirmed 2D
map pin, and radius. GST/KYC, bank account, payout/settlement, chain, and
multi-outlet onboarding are later scope and cannot block this milestone.
Rejected owners may edit and resubmit. An active center/radius edit creates a
pending revision; the prior approved radius remains authoritative until the new
revision is accepted.

## Ownership And Isolation

- A supermarket is an independent tenant; owner, operator, catalog, import,
  serviceability, and commercial facts never cross tenant boundaries.
- Exactly one outlet belongs to each supermarket. A second outlet request is a
  deterministic `onboarding.one_outlet_only` failure.
- An owner, operator, picker, or rider staff membership belongs to exactly one
  supermarket. Cross-supermarket staff pooling is forbidden.
- Customer identity is global to Zapna, but customer data is never a tenant
  bypass. A customer receives a supermarket-scoped context and one active cart
  per supermarket.
- Platform reads/writes use the audited V2-004 platform context and V2-026
  `platform_member` capability. Tenant owner actions use tenant context and
  cannot activate or inspect another tenant.
- Before a tenant exists, the only bootstrap authority is a deployment-created
  invitation. It is not a tenant-null customer capability or a new V2-026 actor
  class, and it cannot invoke tenant or admin routes.
- The invitation is bound to one approved supermarket reference, one normalized
  owner-phone digest, an expiry, and one pending-to-consumed transition. The raw
  secret is write-only and is never stored, logged, or returned after creation.
- Successful signup completion atomically consumes the invitation and creates
  the tenant, store shell, sole outlet shell, exactly one owner membership, and
  the required owner capability grants. It then requires session/membership
  refresh before any authenticated `/v1/owner` action.

## Invite Bootstrap, Owner Setup, And Activation API

The deployment-only `cmd/owner-invite` command creates the invitation through
the dedicated database authority; it has no public HTTP equivalent. Signup
start is enumeration-safe and accepts only the opaque invitation secret and its
matching owner phone. Signup completion verifies the invite-bound MSG91 proof,
consumes the invitation, and commits the initial owner bootstrap. Subsequent
owner setup routes use `/v1/owner/onboarding/supermarkets` and require
`Idempotency-Key` plus expected aggregate version. Platform activation uses:

| Method | Route | Authority |
|---|---|---|
| `POST` | `/v1/owner/signup/start` | unauthenticated but invitation-bound, enumeration-safe MSG91 OTP start |
| `POST` | `/v1/owner/signup/complete` | invite-bound OTP proof atomically creates tenant, store/outlet shell, draft, and owner membership |
| `GET` | `/v1/owner/store-shell` | authenticated initial owner reads the safe server-issued bootstrap projection |
| `GET` | `/v1/owner/onboarding/supermarkets/{store_id}` | bound owner with `supermarket.onboarding.read` resumes their own draft/readiness/decision state |
| `PUT` | `/v1/owner/onboarding/supermarkets/{store_id}` | bound owner with `supermarket.onboarding.write` updates display/contact fields only |
| `POST` | `/v1/owner/onboarding/supermarkets/{store_id}/submit` | bound owner with `supermarket.onboarding.write` requests activation |
| `GET` | `/v1/admin/onboarding/supermarkets?state=&cursor=` | platform operator with `platform.supermarket.read` reads the bounded onboarding queue |
| `GET` | `/v1/admin/onboarding/supermarkets/{store_id}` | platform operator with `platform.supermarket.read` reads bounded readiness detail |
| `POST` | `/v1/admin/onboarding/supermarkets/{store_id}/activate` | protected platform activation |
| `POST` | `/v1/admin/onboarding/supermarkets/{store_id}/reject` | protected rejection with controlled reason |
| `POST` | `/v1/admin/onboarding/supermarkets/{store_id}/pause` | protected platform pause |
| `POST` | `/v1/admin/onboarding/supermarkets/{store_id}/close` | protected terminal close |

Activation, rejection, pause, and close require V2-026 step-up/protected actions,
audited actor/request IDs, expected version, and idempotency. `/v1/platform/*`
and direct database/SQL activation are forbidden. The private CLI
`cmd/supermarket-onboarding` calls the same service using the audited platform
context; it is not a second writer or an HTTP bypass. The CLI must present the
same registered action key/capability, target-bound single-use step-up token,
expected version, and idempotency key as the corresponding HTTP mutation. A
service credential or local shell cannot substitute for the platform actor's
fresh TOTP/WebAuthn proof.

Owner edit and submit are routine draft operations. They require the current
paired owner session, `supermarket.onboarding.write`, server-loaded
tenant/store/outlet ownership, `expected_version`, V2-004 idempotency, and
immutable audit. They do not require fresh step-up because neither route can
activate, pause, close, write serviceability, or grant membership. Customer,
other-tenant, service-actor, stale, and non-owner writes fail closed.
The owner GET uses the same server-loaded membership/object predicate under
`supermarket.onboarding.read` and returns only display/contact, onboarding
state/version, V2-014 serviceability-readiness status/version, V2-024
catalog-readiness status, controlled rejection reason, and permitted next
actions. It never exposes platform notes, neighboring stores, overlap geometry,
other invitations or owners, or raw provider data.

Platform queue/detail reads require a current staff session,
`platform.supermarket.read`, bounded pagination/filtering, field-level
redaction, and immutable access audit. They return only the data needed to
decide readiness and never expose neighboring-store geometry, auth secrets,
provider payloads, or another tenant's catalog/stock. They use no RLS bypass.

Signup accepts no caller-supplied tenant, store, outlet, actor, role, or
capability ID. The server binds the bootstrap to the invitation's approved
supermarket reference and normalized phone digest and issues every canonical
identifier. Phone numbers and mutable request payload fields never influence
identifier authority.

The command uses the normal V2-004 transaction and idempotency boundary; it
creates no global or parallel idempotency authority. Matching replay returns the
same bootstrap result, conflicting reuse fails, a phone/invitation mismatch
fails closed, and a consumed, revoked, expired, unknown, or mismatched
invitation returns the same enumeration-safe
`onboarding.invite_unavailable` problem. Any failure rolls back invitation
consumption, tenant, store/outlet shell, draft, owner membership, capability
grants, audit, and idempotency result together. A completed bootstrap that
requires a fresh tenant session returns
`onboarding.membership_refresh_required`.

The signup requests contain only the opaque invite secret, normalized owner
phone, client surface, and server-issued OTP attempt/proof fields. The V2-074
owner update may change `supermarket_display_name` and `contact_phone_e164` and
requires `expected_version`; it cannot write serviceability fields.

V2-014 is the sole owner of the outlet address, pin, radius, and
`serviceability_config_version`. After membership refresh the owner configures
`structured_address`, `center_lat_e7`, `center_lng_e7`, and positive `radius_m`
only through `PUT /v1/owner/serviceability/config`. V2-074 activation reads
that V2-014-owned configuration and never duplicates its writer. No coordinate
alias such as `lat_e7`/`lng_e7` is accepted.

## Serviceability And Non-Overlap

Each outlet stores WGS84 center coordinates as integer `center_lat_e7`/
`center_lng_e7` and a positive integer `radius_m`. The activation transaction takes a global
serialization lock, computes canonical geodesic distance, and rejects actual
overlap when `distance < radius_a + radius_b`. Touching circles are allowed,
but the exact shared point is unserved because customer eligibility is strict
interior (`distance < radius_m`).
The result is versioned as `serviceability_config_version` and every decision
stores the immutable reason, center/radius version, and request ID.

## Shared Taxonomy And Mapping Contract

V2-024 owns a Zapna platform master taxonomy with exactly two levels and stable
IDs. All stores read the same active taxonomy version; stores may map listings
to those IDs but cannot create, rename, reorder, or delete master categories.
V2-035 deterministic/Gemini mapping may return only active IDs from the
versioned taxonomy snapshot supplied to the mapping run. V2-025 approval
revalidates that snapshot and rejects stale, inactive, unknown, or cross-version
IDs. Gemini remains advisory and cannot publish.

## Customer Consumption Contract

The generated customer contract exposes supermarket discovery/context, global
address ownership with a selected address version, strict serviceability, the
shared taxonomy, and supermarket-keyed cart/quote/order resources. There is no
customer UI design or store-selector implementation requirement in this spec;
V2-010 consumes the generated contract. A cart request without a resolved
supermarket context fails closed and cannot select another tenant by raw header.

The checkout contract requires the explicit boolean
`substitution_allowed`. Legacy/omitted input fails safe as `false`. When true,
V2-059 permits only catalog-approved candidates within its price/quantity
bounds; when false, the picker records unavailable and follows the existing
refund path. No live customer approval is required during picking.

## Security, Failure, And Observability

- RLS is forced for tenant tables; all owner/operator reads bind authenticated
  tenant, supermarket, and sole outlet context. Platform global actions use the
  existing `WithPlatformGlobal` and `WithTenant` transaction boundaries with
  audited action, actor, and request.
- Idempotency replays return the original result for the same fingerprint;
  conflicting reuse and stale expected versions fail without mutation.
- Concurrent activation is serialized. Any taxonomy, overlap, owner-binding,
  or outlet invariant failure rolls back the entire transaction.
- Provider outage, CLI interruption, or ambiguous HTTP response leaves the
  aggregate unchanged; retrying the same key is safe. Pause/close never cancels
  accepted orders.
- Audit records contain action, actor, tenant/store/outlet IDs, prior and
  next state, config/taxonomy versions, reason code, request/correlation ID,
  and outcome. Logs/metrics exclude addresses, coordinates, OTPs, raw imports,
  and customer PII.

## Exact E2E Acceptance

The implementation is accepted only when one retained integration fixture proves:

1. Two deployment-provisioned invitations let two distinct owners create two
   independent tenants, each with one outlet; public signup without an invite,
   a second outlet, and a cross-owner read all fail with stable problem codes.
2. Each invite bootstrap atomically consumes one single-use invitation and
   creates one tenant/owner binding; owner setup, submit, protected platform
   reject/resubmit/activate, idempotent replay, and private-CLI activation replay
   produce one audited state transition each.
3. Overlapping radii are rejected, touching radii are accepted, strict-interior
   points are serviceable only for their own outlet, and the touching boundary
   is denied.
4. A customer identity and address are global, while two supermarket contexts
   expose two independent carts and cannot cross-read listings or orders.
5. Both stores read the same two-level taxonomy version; Gemini receives only
   active snapshot IDs, and approval rejects a deliberately stale snapshot.
6. Both substitution choices are preserved on admitted orders; false prevents
   substitution and true permits only a V2-059-approved bounded candidate.
7. A forced transaction failure leaves no consumed invite, partial tenant,
   outlet, owner binding, overlap reservation, audit result, or activation
   state.

The completion receipt publishes command, exit code, fixture/digest, migration
head, API/OpenAPI hash, generated-client hash, audit IDs, and trace IDs. Missing
receipt means `INTEGRATION_PENDING`; implementation remains pending until the
focused unit/integration gates and independent slice review pass.

## Dependencies, Forbidden Authorities, And Completion

Implementation dependencies are V2-004, V2-026, merged V2-039, V2-050,
V2-014's reviewed configuration/geometry contract, and V2-024's reviewed
taxonomy reader. V2-025/V2-033/V2-035/V2-059/V2-067/V2-068 are downstream
consumers or retained-journey participants, not prerequisites for invitation
bootstrap or lifecycle persistence. Forbidden authorities are any public
supermarket-registration or invitation-request API, tenant-null customer
application capability, parallel tenant registry, `/v1/platform` API, direct
SQL/CLI writer, live POS/ERP/Tally,
Frappe/ERPNext/POSNext, feature-flag platform, customer-local taxonomy/cart,
AI direct publish, or multi-outlet routing.

Implementation is pending. The contract-integration owner must publish the
OpenAPI snapshot, generated client, fixtures, route registry, and compatibility
receipt through V2-050; implementation owners must publish focused verification
evidence, and an independent review decides review cleanliness. This spec does
not claim repository or production readiness.

## Foundation Usage Evidence

- V2-004 owns migration/RLS/idempotency/context/audit.
- V2-026 owns capabilities, step-up actions, and protected audit.
- V2-039 owns three commercial configuration facts.
- V2-050 owns `/v1` routes, OpenAPI, compatibility, and generated clients.
- V2-024/V2-025/V2-033/V2-035 own catalog/import/mapping contracts.
- New foundation introduced: No; implementation status: Pending.
