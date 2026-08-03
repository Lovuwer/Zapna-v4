spec_id: V2-013
title: Phase 1 Supermarket Operator Dashboard
status: Import control room merged; fulfilment/logistics surfaces pending
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-013: Phase 1 Supermarket Operator Dashboard

## Purpose

Provide one responsive web control room for the supermarket owner/operator.
The dashboard configures the outlet, imports/publishes catalog and stock, sees
orders and exceptions, manages staff, and records narrow recovery facts.

It does not confirm normal orders, assign picker/rider work, operate payments,
or create a second domain authority.

The existing import control room is a consumed foundation. New fulfilment UI
must preserve its routes and load the machine-readable
`OPERATOR_IMPORT_DASHBOARD_E2E_VERIFIED` receipt bound to exact dashboard/Core
SHAs; it must not reopen or redesign the import flow merely to add logistics.

## Phase 1 Scope

- Web-only responsive dashboard; mobile apps remain Android-only.
- Owner/operator sign-in through operator-created staff identity plus MSG91
  SMS OTP.
- Four staff roles only: `owner`, `operator`, `picker`, `rider`.
- Create/disable staff accounts and assign one pilot outlet role.
- Configure supermarket legal/invoice/support details.
- Configure selling-price policy, minimum subtotal, delivery fee,
  free-delivery threshold, delivery/pickup windows and capacities, pickup
  toggle, preparation lead, store hours, service radius, and confirmed outlet
  map pin/address.
- Upload/review/approve/publish ordinary and fresh-produce imports.
- Curate allowlisted storefront sections, banners, master-category references,
  and related listing IDs without creating or mutating the platform taxonomy.
- Read incoming orders, picker queues, automatic rider assignments,
  payment/refund state, COD custody,
  unavailable-line/substitution review, failed delivery/return state, FleetOps
  advisory assignment/route/tracking/POD projections, and audit trail.
- Confirm rider COD deposit and returned-goods sellable disposition.

## Out Of Scope

- Manual order acceptance, picker assignment, rider dispatch/reassignment,
  direct route editing or optimizer control, 3PL, platform-wide admin, generic
  payment/refund amount entry, stock edits outside approved import/recovery,
  customer impersonation, arbitrary live-location browsing, promotions, membership, tips,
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
| `/operator/fulfilment` | Picker queue, rider assignments/routes, active work, COD custody, failed-return recovery. |
| `/operator/logistics` | Read-only accepted FleetOps assignment/route/tracking/POD facts and Core fallback reason. |
| `/operator/windows` | Delivery/pickup templates, capacity, cutoff, and pickup toggle. |
| `/operator/serviceability` | 2D Google map pin/radius, active version, pending reapproval, and overlap preview. |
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
- Staff accounts cannot self-register or share credentials.
- Normal packed delivery tasks enter automatic assignment. Operators observe
  assignments/fallback/blockers but cannot choose a rider or edit an advisory
  route.
- FleetOps and VROOM are private backend integrations. The dashboard reads
  redacted projections only; it never calls FleetOps and cannot make its facts
  canonical.
- Tracking displays last-known, freshness, and fallback state only. Customer
  addresses, receiver phones, raw coordinates, and POD media are not exposed
  in lists, logs, or analytics.

## Guards

Each owning domain guard remains authoritative. Dashboard route visibility may
hide unavailable surfaces but cannot enable a disabled domain action. Safe
reads, audit, expiry, refund reconciliation, COD custody, and return recovery
remain available during rollback.

## Verification Evidence Required

- Owner/operator capability, cross-outlet denial, and staff role tests.
- Proof that no manual order-confirm, picker-assign, or rider-assign route is
  exposed.
- Projection tests for automatic multi-delivery assignment, VROOM advice,
  deterministic Core fallback, tracking freshness, POD metadata, and duplicate
  or out-of-order FleetOps facts.
- Generated-client-only mutation and expected-version/idempotency tests.
- Secret/PII redaction and operational-only telemetry tests.
- Configuration invariant tests, including free-delivery threshold at least the
  minimum subtotal and separate delivery/pickup capacity.
- 2D radius editor tests for owner scope, integer coordinates/meters, pending
  reapproval, overlap rejection, touching acceptance, and boundary denial.
- Accessibility and responsive web tests for critical surfaces.
- Retained-stack Playwright and computer-use walkthrough proving canonical
  picker/rider/logistics facts and `OPERATOR_WEB_E2E_VERIFIED`.

## Definition Of Done

- Every one-outlet supermarket can configure and operate its own approved
  workflow without cross-tenant access.
- Picker self-claim and automatic rider assignment require no routine operator
  confirmation or manual dispatch.
- The dashboard remains a thin adapter over deep owning modules.
- No platform admin, generic UI builder, payment custody, or second dispatch/
  order authority is introduced; FleetOps remains private and advisory.

## Foundation Usage Evidence

- Owning product/spec slice: V2-013 operator dashboard.
- Foundation owners: V2-004 runtime, V2-026 auth/capabilities/audit, V2-050
  OpenAPI/generated clients, and V2-001 release evidence.
- Forbidden/deferred: V2-048, standalone platform admin, manual dispatch,
  payment operations, generic page builder, behavioral analytics, and direct
  FleetOps app access.
- New foundation introduced: No.
