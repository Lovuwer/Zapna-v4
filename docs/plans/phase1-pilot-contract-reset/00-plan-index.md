# Phase 1 Pilot Contract Reset Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reconcile the active Zapna specifications with the user-approved one-outlet pilot contract derived from the recovered customer UI and clean-room quick-commerce analysis.

**Architecture:** Preserve the accepted V2 foundations and one authority per domain. Ordering, Payments, Customer Context, Catalog, Cart/Commitments, Scheduling, Fulfilment, and Delivery expose one deep module interface each; HTTP routes, generated clients, mobile apps, workers, and the operator dashboard are adapters.

**Tech Stack:** Markdown specifications, existing V2-001/V2-004/V2-026/V2-050 foundations, repository spec/docs/source-truth gates.

---

## Foundation Usage Evidence

- Owning product/spec slices: V2-003, V2-010 through V2-018, V2-024/V2-025, V2-028/V2-029, V2-033/V2-035, V2-038/V2-040, V2-059, V2-066 through V2-073.
- Foundation owner for API/runtime/RLS/idempotency/workers: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates and canonical app paths: V2-001.
- Forbidden/deferred dependencies: V2-048, live POS/ERP, local agents, Tally writeback, PhonePe, platform admin, 3PL, route optimization, Meilisearch service, automatic reconciliation, marketplace settlement, personalization.
- Existing interfaces extended: canonical `/v1` routes, generated TypeScript clients, V2-024 listings/stock projection, V2-068 stock-account lock order, V2-003 order state, V2-028 delivery tasks.
- New foundation introduced: No.

## Decision-To-Spec Matrix

| Decision group | Owning specs | Required contract change |
|---|---|---|
| Supermarket seller/direct merchant | ADR-0001, V2-012, V2-040 | Store-scoped Razorpay secrets; no Zapna money custody; supermarket invoice identity. |
| Order/payment/stock timing | V2-003, V2-012, V2-068 | Create Awaiting payment order and all-line commitment before Razorpay; 10-minute expiry; COD enters fulfilment immediately. |
| Cancellation/refunds | V2-003, V2-012, V2-038 | Self-cancel until first Picked line; exact refund for cancellation or picker-unavailable lines; all-lines-unavailable cancels and refunds all charges. |
| Customer UI | V2-010 | Migrate approved donor UI into `apps/customer-app`; Android-only, English-only, authenticated entry, online-only mutations, hide deferred affordances. |
| Maps/serviceability | V2-014, V2-070 | Google place search/map pin/reverse geocode; Zapna radius plus allow/deny overrides remains authority. |
| Scheduling/pickup | V2-071, V2-068, V2-028 | Two-hour today/tomorrow windows, separate delivery/pickup capacity, cutoff at preparation lead, after-hours preorder, optional pickup. |
| Picker flow | V2-016 | Self-claim, Picked/Unavailable taps, no barcode requirement, cancelled-task convergence, 60-minute default release lead. |
| Rider flow | V2-015, V2-028 | Packed-task self-claim, no manual assignment/optimizer/live map/POD, direct Confirm delivered, bounded receiver phone reveal, COD custody. |
| Pricing | V2-068, V2-039 | Selling price/MRP, minimum subtotal, delivery fee, free-delivery threshold; no coupons, tips, handling, membership, bank offers, or surge. |
| Catalog/import/images | V2-024/V2-025/V2-029/V2-033/V2-035/V2-066/V2-069 | Separate fresh-produce template; fixed packs; optional produce MRP; AI-first allowlisted commodity image with operator-image fallback; one primary image. |
| Search/merchandising | V2-018, V2-069 | PostgreSQL search; fixed typed Home sections with operator ordering; curated related listings; no ratings/personalization/voice. |
| Notifications/tracking/support | V2-011, V2-072, V2-073, V2-010 | Poll/refetch only; status tracking; phone support; hide membership and unsupported secondary surfaces. |
| Invoice/privacy/roles | V2-040, V2-067, V2-026 consumers | Narrow post-completion invoice; alternate receiver; account deletion; owner/operator/picker/rider only; operational telemetry only. |

## Tasks

### Task 1: Record Commercial And Domain Decisions

**Files:**
- Create: `CONTEXT.md`
- Create: `docs/adr/0001-supermarket-direct-merchant-model.md`
- Create: `docs/plans/phase1-pilot-contract-reset/00-plan-index.md`

- [x] Record the supermarket direct-merchant ADR and canonical domain language.
- [x] Record foundation ownership, forbidden dependencies, and the decision-to-spec matrix.

### Task 2: Reconcile Core Commerce Contracts

**Files:**
- Modify: `docs/specs/00-phase1-workflow-map.md`
- Modify: `docs/specs/V2-003-reservation-saga.md`
- Modify: `docs/specs/V2-012-razorpay-full-integration.md`
- Modify: `docs/specs/V2-038-post-delivery-returns-and-refunds.md`
- Modify: `docs/specs/V2-040-customer-receipts-gst-invoices-and-credit-notes.md`
- Modify: `docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md`
- Modify: `docs/specs/V2-071-scheduled-delivery-windows-and-capacity.md`

- [x] Make order creation, stock commitment, payment expiry, cancellation, narrow refunds, delivery/pickup windows, and supermarket invoice ownership consistent.
- [x] Keep money fields integer paise and every mutation replay-safe through the V2-004 idempotency model.

### Task 3: Reconcile Customer, Storefront, And Location Contracts

**Files:**
- Modify: `docs/specs/V2-010-customer-expo-app-foundation.md`
- Modify: `docs/specs/V2-014-mapmyindia-geocoding-osrm-routing-and-polygon-editor.md`
- Modify: `docs/specs/V2-018-catalog-meilisearch-outbox.md`
- Modify: `docs/specs/V2-067-customer-context-profile-and-addresses.md`
- Modify: `docs/specs/V2-069-rich-storefront-product-experience.md`
- Modify: `docs/specs/V2-070-customer-location-search-map-pin-and-reverse-geocoding.md`
- Modify: `docs/specs/V2-072-customer-safe-live-rider-tracking.md`
- Modify: `docs/specs/V2-073-support-zapna-membership-and-contributions.md`

- [x] Make the Android/English/authenticated/online-only customer journey and hidden deferred surfaces explicit.
- [x] Preserve Google as a provider adapter while Zapna owns confirmed pins, serviceability, catalog, price, stock, and customer-visible state.

### Task 4: Reconcile Workforce And Operator Contracts

**Files:**
- Modify: `docs/specs/V2-013-operator-dashboard-base.md`
- Modify: `docs/specs/V2-015-rider-expo-app-location-assignment-otp-and-battery-safe-delivery.md`
- Modify: `docs/specs/V2-016-picker-expo-app-device-pairing-picking-substitution-and-handoff.md`
- Modify: `docs/specs/V2-028-express-delivery-and-scheduled-delivery.md`

- [x] Specify operator-created OTP staff, picker/rider self-claim, pickup handoff, COD custody, and failure recovery without manual dispatch or proof-of-delivery expansion.

### Task 5: Reconcile Import, Catalog, And Image Contracts

**Files:**
- Modify: `docs/specs/V2-024-universal-catalog-data-model.md`
- Modify: `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`
- Modify: `docs/specs/V2-029-upload-service.md`
- Modify: `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`
- Modify: `docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md`
- Modify: `docs/specs/V2-066-product-image-sourcing-and-autonomous-regeneration.md`

- [x] Add the separate fresh-produce template without creating a second catalog, stock authority, parser foundation, or AI publish lane.
- [x] Keep AI image autonomy bounded to one presentation image and require operator evidence when identity or appearance is uncertain.

### Task 6: Reconcile Deferred Contracts

**Files:**
- Modify: `docs/specs/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md`
- Modify: `docs/specs/V2-039-store-promotions-and-coupons.md`
- Modify: `docs/specs/V2-059-customer-approved-substitutions.md`

- [x] Keep push, marketing notifications, coupons, substitutions, ratings, memberships, live tracking, and secondary customer systems visibly deferred and hidden.

### Task 7: Verify And Review

**Files:**
- Review: every file above

- [x] Run `corepack pnpm repo:spec`.
- [x] Run `corepack pnpm repo:docs`.
- [x] Run `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json`.
- [x] Run focused contradiction searches for seller/payment custody, provider names, notifications, live tracking, barcode requirements, manual assignment, tips/fees, and fresh-produce authority.
- [x] Inspect `git diff --check`, `git diff --stat`, and the full scoped diff.
- [x] Obtain independent review; fix valid material findings and rerun verification.
