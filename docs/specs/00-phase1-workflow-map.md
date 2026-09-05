# Legacy Retained-Stack Phase 1 Workflow And Authority Map

- **Status:** Legacy retained-stack reference; not v5 phase authority.
- **Updated:** 2026-09-05.
- **Canonical specifications:** `docs/specs`.
- **Pilot boundary:** one invite-only supermarket, one owner-bound store, and
  exactly one outlet.

## Precedence

For the isolated v5 reboot, this document does **not** override V5-002 or the v5 phase boundary. v5 Phase 1 is the catalog/import tracer bullet defined by `docs/specs/V5-002-catalog-import-and-canonical-enrichment.md`, and its completion authority is `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`. Commerce/fulfilment implementation begins only after that Owner Run passes.

The remainder of this map is retained as historical/retained-stack product reference for the broader pre-v5 pilot flow. A legacy `Phase 1 Pilot Disposition` may still explain that older stack, but it does not redefine v5 Phase 1.

Root `specs/` remains legacy and excluded. Already-working implementation may
remain in place, but it does not make a deferred capability a launch dependency
and must not be expanded until an accepted future scope reopens it.

## Product Outcome

The legacy retained-stack flow considered its broader Phase 1 complete only when one real supermarket could:

```text
receive an invitation and create its owner account
-> configure one outlet and one service radius
-> upload a real CSV/XLSX workbook
-> deterministically or manually map its columns and rows
-> approve and atomically publish image-ready products, prices, and stock
-> expose those products through the full donor-derived customer application
-> accept one atomic COD delivery order
-> let a picker claim, resolve, and pack it
-> let a rider claim, navigate, collect COD, and deliver it
-> show the same canonical state to customer, picker, rider, and operator
```

No dashboard-only, fixture-only, API-only, or manual database handoff proves
this outcome.

## Current Authority Rules

- V2-074 owns invite-only bootstrap for the single pilot supermarket. Initial
  owner eligibility remains deployment-provisioned; public supermarket signup
  remains forbidden.
- V2-014 owns one confirmed center/radius and the server-side serviceability
  decision. Multi-supermarket overlap, touching-boundary, global activation
  serialization, and active-radius reapproval are future scope.
- V2-029/V2-033 own safe upload and deterministic CSV/XLSX parsing. Existing
  malware scanning, type/size validation, checksums, metadata removal, and
  parser safety remain enabled.
- V2-035 owns deterministic and operator-authored mapping for Phase 1. Gemini is
  optional implemented code only and is not a launch dependency.
- V2-025 alone validates, approves, and atomically publishes to V2-024. A
  product without one ready safe primary image remains hidden and not orderable.
- V2-067 owns customer identity and confirmed addresses. V2-068 owns the one
  active pilot cart, quote, atomic COD order, stock commitments, and one
  delivery-window booking.
- V2-003 owns the legal order lifecycle. V2-016 owns online picker commands.
  V2-028 owns the simple delivery task and atomic rider claim. V2-015 owns the
  online rider adapter. V2-013 remains a thin operator adapter.
- V2-039 supplies integer-paise minimum and delivery-fee configuration. V2-040
  supplies a minimal supermarket-issued completed-order invoice.
- V2-004, V2-026, and V2-050 remain the existing transaction/RLS/idempotency,
  auth/capability, and OpenAPI/generated-client foundations. Phase 1 does not
  expand those foundations merely to support deferred capabilities.
- The `specs/...` value recorded inside the hash-accepted V2-004 amendment is
  historical provenance for its legacy base document, not current product
  authority. The acceptance JSON and implemented safeguards are retained
  unchanged; ordinary Phase 1 work must not reopen that foundation.

## Customer Application Contract

The complete intentional design and interaction language in
`C:\Users\Joel\Downloads\UI designs V2\zapna` is required source material for
the canonical `apps/customer-app`.

Every donor screen, component, state, and interaction must be inventoried.
Anything that implements an active Phase 1 capability must be migrated and
connected to generated clients and canonical backend state; it may not be
replaced by a blank shell, generic redesign, or fixture-backed imitation.
Donor surfaces whose product capability is explicitly deferred are preserved
for later reuse but remain hidden until their real backend behavior exists.
There are no fake buttons or mock terminal flows.

## Active Phase 1 Capabilities

| Area | Current Phase 1 capability |
| --- | --- |
| Onboarding | One deployment invitation, owner MSG91 OTP, one tenant/store/outlet shell, private activation, pause. |
| Staff | Individual owner/operator/picker/rider identities; initial staff may be provisioned through a private pilot command. |
| Import | Real ordinary or fresh-produce CSV/XLSX upload, safe parse/stage, deterministic/manual mapping, review, atomic publish. |
| Catalog | One-outlet products/listings, integer-paise prices, fixed-pack stock, stable categories, one safe primary image gate. |
| Customer | Full donor-derived active UI, OTP, address, serviceability, browse/search/PDP, cart, COD checkout, order detail/status. |
| Scheduling | One or a small configured set of delivery windows with atomic capacity consumption. |
| Picking | Online atomic self-claim, `Picked`/`Unavailable`, pack, delivery handoff. |
| Delivery | Online atomic rider self-claim, external Google navigation, pickup, COD collected, delivered or failed. |
| Operator | Import control room, essential configuration, canonical order/picker/rider/exception projections. |
| Safety | Tenant isolation, PII/secret scrubbing, integer paise, critical idempotency, atomic stock/order/window, focused audit. |

## Explicitly Deferred

These capabilities are not launch blockers and must not receive new
implementation work until a future accepted scope reopens them:

- a second supermarket fixture, customer store switching, cross-store carts,
  service-radius overlap/touching rules, and shared taxonomy-version proving;
- public supermarket registration, platform-admin onboarding UI, reject/
  resubmit/close workflow, and self-service staff-management product;
- Razorpay, prepaid expiry, provider webhooks, automatic provider refunds,
  pickup, and pay-at-pickup;
- V2-057 physical stock counts and adjustment review;
- V2-059 substitutions and substitution relationships;
- enforced picker barcode evidence, picked weight, and automatic repricing;
- encrypted picker/rider offline queues and conflict-replay protocols;
- V2-072 customer rider tracking;
- delivery POD media, COD deposit/cash-custody confirmation, and automated
  returned-stock disposition;
- V2-075 FleetOps/VROOM, multi-delivery grouping, route optimization, and its
  command/fact bridge;
- Gemini as a required mapper, autonomous image generation/regeneration, and
  AI evaluation/governance platforms;
- configurable storefront banners/rails/related products, personalization,
  ratings, wishlist, membership, coupons, voice, and notifications;
- advanced storage-provider certification, shared media caching, and new
  migration/auth/versioning infrastructure beyond what already works;
- live POS/ERP/Tally, reconciliation, writeback, multi-outlet, chains, 3PL,
  wallet, payout, settlement, and finance-close systems.

## Integration And Completion

Component tests establish only component completion. Phase 1 needs one
candidate-bound retained-stack receipt:

- `CROSS_APP_JOURNEY_VERIFIED`

The receipt must prove the ordered product outcome above through public/
generated clients and persisted side effects. Existing focused import, picker,
rider, or operator receipts may be retained as supporting evidence, but missing
secondary receipts cannot block that retained-stack integration journey.

Independent review remains required for the final meaningful diff and for
auth, tenant, order/stock, and money boundaries. It is not repeated per
ordinary screen, adapter, or already-proven stage.
