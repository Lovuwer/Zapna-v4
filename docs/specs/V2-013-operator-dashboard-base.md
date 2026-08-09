spec_id: V2-013
title: Phase 1 Supermarket Operator Dashboard
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-08-10

# V2-013: Phase 1 Supermarket Operator Dashboard

## Purpose

Provide one responsive web control room for the supermarket owner/operator.
The dashboard configures the outlet, imports/publishes catalog and stock, sees
orders and exceptions, manages staff, and records narrow recovery facts.

It does not confirm normal orders, assign picker/rider work, operate payments,
or create a second domain authority.

## Phase 1 Scope

- Web-only responsive dashboard; mobile apps remain Android-only.
- The first owner completes the invite-protected bootstrap defined below.
  Every later owner/operator/picker/rider account is created by an authenticated
  owner and signs in with MSG91 SMS OTP.
- Four staff roles only: `owner`, `operator`, `picker`, `rider`.
- Create/disable staff accounts and assign one pilot outlet role.
- Configure supermarket legal/invoice/support details.
- Configure selling-price policy, minimum subtotal, delivery fee,
  free-delivery threshold, delivery/pickup windows and capacities, pickup
  toggle, preparation lead, store hours, service radius, and address overrides.
- Upload/review/approve/publish ordinary and fresh-produce imports.
- Curate allowlisted storefront sections, banners, categories, and related
  listing IDs.
- Read incoming orders, picker/rider pools, payment/refund state, COD custody,
  unavailable-line review, failed delivery/return state, and audit trail.
- Confirm rider COD deposit and returned-goods sellable disposition.

## Initial Owner Bootstrap

The pilot has no public supermarket self-registration. Zapna provisions one
opaque initial-owner invitation for the approved supermarket through
deployment-owned bootstrap tooling; no customer, dashboard, or retired
platform-admin route may create it.

The invitation:

- is single use, expires, is stored only as a digest, and is bound to one
  approved supermarket bootstrap record and one `+91` E.164 owner phone;
- may start only an enumeration-safe MSG91 OTP challenge for that bound phone;
- is consumed atomically with OTP verification, creation of the initial
  `owner` identity and tenant membership, and creation of the supermarket/store
  shell;
- creates no configured outlet, staff account, catalogue, payment credential,
  or launch-ready state by itself;
- returns the server-issued supermarket/store and owner identifiers needed to
  continue configuration without exposing the invitation or OTP; and
- cannot be replayed, reassigned to another phone/supermarket, used to create a
  second tenant, or converted into any role other than `owner`.

After bootstrap, the owner authenticates normally and configures the one outlet
before creating the remaining individual staff accounts. Expired, invalid,
used, mismatched, and unknown invitations return the same safe public problem;
rate limits, audit, PII scrubbing, idempotency, and tenant isolation remain
mandatory.

## Out Of Scope

- Manual order acceptance, picker assignment, rider dispatch/reassignment,
  route optimization, 3PL, platform-wide admin, generic page builder, direct
  payment/refund amount entry, stock edits outside approved import/recovery,
  customer impersonation, live rider map, promotions, membership, tips,
  handling fees, ratings, or behavioral analytics.

## Deep Module Boundary

The dashboard is an adapter. It uses generated V2-050 clients for owning domain
interfaces and contains no pricing, stock, order, payment, window, picker, or
rider state machine.

## Surfaces

| Route | Purpose |
|---|---|
| `/operator/overview` | Orders, capacity, fulfilment, and safe exception counts. |
| `/operator/imports` | Ordinary/fresh-produce upload, validation, review, approval, publish. |
| `/operator/catalog` | Published listings, stock, image readiness, and curated placement. |
| `/operator/orders` | Backend-owned order/payment/refund/status projection. |
| `/operator/fulfilment` | Picker/rider pools, active work, COD custody, failed-return recovery. |
| `/operator/windows` | Delivery/pickup templates, capacity, cutoff, and pickup toggle. |
| `/operator/serviceability` | Radius and manual allow/deny overrides. |
| `/operator/storefront` | Typed allowlisted categories/rails/banners ordering. |
| `/operator/staff` | Owner/operator/picker/rider accounts and active state. |
| `/operator/settings` | Store legal identity, invoice sequence, support phone, fees, store hours. |
| `/operator/audit` | Scoped immutable operational actions and recovery facts. |

## Roles

| Role | Allowed |
|---|---|
| Owner | All outlet configuration, staff management, and operator capabilities. |
| Operator | Imports/catalog/storefront/orders/windows/serviceability and recovery actions explicitly granted. |
| Picker/rider | No dashboard access unless separately assigned owner/operator role, which is not supported in the pilot. |

No `manager`, `picker lead`, `rider lead`, `dispatcher`, or platform-admin role
is introduced.

## Safety Rules

- Every mutation requires idempotency, expected version, scoped capability, and
  audit.
- Secret values are never returned; only configured/not-configured state.
- Raw customer phone/address is absent from lists, logs, metrics, and analytics.
- No behavioral analytics SDK/pipeline is added; only operational health and
  controlled reason codes.
- Staff accounts cannot self-register or share credentials. The one initial
  owner can exist only through the bounded invitation bootstrap above.
- Normal packed delivery tasks enter the rider pool automatically. Operators
  observe blockers but cannot choose a rider.

## Guards

Each owning domain guard remains authoritative. Dashboard route visibility may
hide unavailable surfaces but cannot enable a disabled domain action. Safe
reads, audit, expiry, refund reconciliation, COD custody, and return recovery
remain available during rollback.

## Verification Evidence Required

- Invitation expiry, single-use/replay, bound-phone, enumeration-safe failure,
  atomic owner/store-shell creation, cross-tenant denial, idempotency, audit,
  and secret/PII-scrub tests.
- Owner/operator capability, cross-outlet denial, and staff role tests.
- Proof that no manual order-confirm, picker-assign, or rider-assign route is
  exposed.
- Generated-client-only mutation and expected-version/idempotency tests.
- Secret/PII redaction and operational-only telemetry tests.
- Configuration invariant tests, including free-delivery threshold at least the
  minimum subtotal and separate delivery/pickup capacity.
- Accessibility and responsive web tests for critical surfaces.

## Definition Of Done

- The approved supermarket can redeem exactly one valid invitation and obtain
  its initial owner/store shell without a public signup or manual database
  mutation.
- The one-outlet supermarket can configure and operate the approved pilot.
- Self-claim flows require no routine operator confirmation or assignment.
- The dashboard remains a thin adapter over deep owning modules.
- No platform admin, generic UI builder, payment custody, dispatch engine, or
  deferred customer feature is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-013 operator dashboard.
- Foundation owners: V2-004 runtime, V2-026 auth/capabilities/audit, V2-050
  OpenAPI/generated clients, and V2-001 release evidence.
- Forbidden/deferred: V2-048, standalone platform admin, manual dispatch,
  payment operations, generic page builder, and behavioral analytics.
- New foundation introduced: No.
