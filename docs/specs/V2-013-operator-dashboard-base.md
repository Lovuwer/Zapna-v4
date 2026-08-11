spec_id: V2-013
title: Phase 1 Supermarket Operator Dashboard
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires the Phase 1 cross-app journey
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-013: Phase 1 Supermarket Operator Dashboard

## Purpose

Provide one responsive control room for the invited pilot supermarket. It
configures the minimum information needed to trade, imports and publishes the
real catalog, and observes the real order-to-delivery lifecycle. It is a thin
adapter over generated clients, not a second source of business state.

## Phase 1 Scope

- Owner and operator sign-in through their provisioned MSG91 identities.
- One store and one outlet workspace derived from the authenticated session,
  never from client-supplied tenant identifiers.
- Minimum order subtotal, delivery fee, free-delivery threshold, one delivery
  radius, and a small set of delivery windows.
- The existing upload, parse, mapping, validation, decision, protected
  approval, atomic apply, and published-catalog control room.
- Catalog visibility and image-readiness status.
- Read-only order board and fulfilment projection showing picker claim,
  picking, packed, rider claim, out-for-delivery, delivered, cancelled, and
  failed states.
- Narrow recovery actions explicitly owned by V2-003; the dashboard does not
  invent state transitions.

Suggested active routes are `/operator/overview`, `/operator/imports`,
`/operator/catalog`, `/operator/orders`, `/operator/fulfilment`, and
`/operator/settings`. Existing route names may be retained when their
observable behavior is equivalent.

## Simplifications

The initial owner invitation is created by deployment authority. Initial owner,
operator, picker, and rider accounts may be provisioned through private,
audited pilot commands. Phase 1 does not require a staff-management product,
platform-admin dashboard, approval queue, public supermarket signup, or
multi-store switching.

The operator does not manually confirm normal orders, assign picker/rider work,
operate payments, edit stock outside accepted import/picking transitions, or
become an alternate order authority. Picker and rider work is self-claimed.

## Deferred But Retained

Staff CRUD UI, advanced legal/invoice configuration, merchandising rails,
campaigns, payment/refund operations, pickup operations, fleet dispatch,
real-time tracking, proof-of-delivery media, cash-custody accounting, automated
returns, and multi-store analytics are deferred. Working implementation may
remain dormant; no new Phase 1 work or launch evidence is required for it.

## Security And Contract Rules

- Use generated V2-050 clients and exact server capabilities.
- Every mutation is authenticated, tenant-scoped, idempotent where retry can
  duplicate durable state, and audit-safe.
- No raw upload, OTP, phone, address, payment, or invitation material appears
  in logs or receipts.
- Backend route guards are authoritative; hiding a button is not authorization.

## Acceptance

The candidate-bound journey must prove that the operator can import a real
workbook, publish image-ready stock, see that product through the customer API,
and observe the same real COD order as picker and rider transitions it. A
dashboard-only walkthrough is insufficient.
