# MVP Boundary

Updated: 2026-07-04.

This is the active scope-control baseline for the copied Zapna V3
single-supermarket pilot. Older lean-MVP planning remains historical evidence
where it conflicts with `report.md`,
`docs/plans/single-supermarket-phase1-checklist.md`, or
`docs/plans/single-supermarket-v3-reset/`.

## Phase 1 Core

- One named supermarket and one outlet modeled explicitly.
- One modular Go backend in `services/core` with Postgres/RLS, V2-004 API
  envelope/idempotency, V2-050 generated clients, V2-026 auth/permissions, and
  V2-048 flags/kill switches through plan 18.
- Existing supermarket POS/ERP stays the in-store operational system and does
  not become checkout authority.
- Zapna ingests CSV/XLSX stock sheets through safe upload.
- Deterministic parsing creates staged rows with source evidence.
- Gemini-assisted mapping proposes column, item, unit, and category mappings.
  Gemini never publishes catalog or stock.
- Operator review approves, edits, rejects, and publishes only accepted rows.
- Zapna published catalog/listing/price/stock records become the online
  customer-visible source after approval.
- Customer app/storefront supports direct one-store browse/search, product
  detail, cart, checkout/order creation, payment/manual payment state, and
  order status.
- Operator surface supports upload, mapping review, publish, catalog status,
  incoming orders, picker assignment, rider assignment, unavailable item
  handling, payment state, and delivery state.
- Picker app supports assigned orders, picked/unavailable item state, optional
  manual substitution note, packed state, and rider handoff.
- Rider app supports delivery assignment, pickup details, customer address
  details, map handoff, picked-up state, delivered state, and failed reason.
- Payment uses a small Razorpay-only prepaid slice when prepaid is required, or
  a manual/cash payment state when prepaid is not needed for the first run.

## Preserved Long-Term App Vision

`V2-010`, `V2-015`, and `V2-016` are not reduced to thin-only app specs. They
remain long-term customer, rider, and picker product specs. Phase 1 adds a thin
vertical slice inside each app while preserving future Instamart-style customer
richness, robust picker operations, and production-grade rider operations for
later design-driven specs.

## Explicitly Deferred Or Disabled By Default

POS source snapshots and order writeback, generic connector marketplace or BYO
ERP platform behavior, ERPNext/Frappe/POSNext runtime behavior, direct public
ERP access, merchant-local ERP agents, route optimization, batching, 3PL,
automated refunds, wallet/loyalty, recurring subscriptions, tipping, surge
pricing, live ONDC, GST invoice/IRP automation, returns/RTO, promotions/coupons,
broad analytics, cold-chain fulfillment, overnight prep, customer self-service
export, and multi-region warm standby.

## Non-Negotiable Guardrails

- No tenant table read/write without trusted tenant context and RLS where
  applicable.
- No tenant IDs from request bodies or queue payloads as authority.
- Mutating endpoints/jobs require tenant-scoped idempotency.
- Logs, audits, AI prompts, replay bodies, and diagnostics scrub PII and
  secrets.
- Money is stored as integer paise. Razorpay is the active prepaid provider
  direction. Legacy payment-provider naming must not appear in new active work.
- Zapna checkout uses Zapna published catalog and stock, not live POS authority.
- Feature flags may disable unsafe new actions, but cannot weaken RLS, tenant
  isolation, auth, audit, idempotency, step-up, or privacy invariants.
- Spec creation governance is allowed only as lightweight spec hygiene;
  generated all-spec readiness gates are not Phase 1 blockers.
