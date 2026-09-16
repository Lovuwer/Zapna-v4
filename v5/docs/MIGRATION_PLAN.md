# Zapna V5 delivery plan

> This document is a planning aid only. Architecture authority comes from `v5/AGENTS.md` and current `docs/specs/V5-*` specifications.

## Goal

Prove that a real supermarket can import its inventory export, publish a trustworthy customer catalog, receive a customer COD order, fulfil it, mark it delivered, and keep stock behavior correct through the real V5 product surfaces.

## Delivery rule

Implement V5 from current V5 requirements and current V5 code. Do not use historical architecture, services, schemas, APIs, auth systems, workers, queues, repositories, adapters, module boundaries, or deployment topology as V5 design precedent.

Work in vertical slices behind the V5 HTTP application. Keep parsing/import work in-process where practical, keep persistence simple, and add seams or infrastructure only when a demonstrated product or operating requirement requires them.

## Phase 1 — catalog

The authoritative behavior is `docs/specs/V5-002-catalog-import-and-canonical-enrichment.md`, with Operator experience in V5-003 and the real completion gate in `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`.

Deliver the complete V5 path:

- real CSV/XLSX upload;
- table/header detection;
- explicit Mapping Profile confirmation;
- deterministic Source SKU materialization and commerce validation;
- bounded durable enrichment where required;
- Ready / Needs attention / Excluded review;
- customer preview from the same publication facts;
- explicit Ready-only publication;
- verification through the real Customer app;
- recurring snapshot behavior only when the current accepted Phase 1 scope requires it.

The Regression Corpus is supporting evidence; it cannot replace the Owner Run.

## Phase 2 — cart and COD order

- Add/remove exact catalog variants from cart.
- Validate quantities against current Store Listing stock.
- Create a COD order transactionally.
- Show the order in the Operator app.

Exit: a customer can place a real local order without payment-gateway complexity.

## Phase 3 — fulfilment

- Accept order.
- Mark picking progress.
- Mark ready/out-for-delivery/delivered using the smallest workflow the pilot actually needs.
- Reflect committed/delivered quantities in stock.

Dedicated picker/rider surfaces remain deferred until operational testing proves they are necessary.

## Phase 4 — pilot hardening

Add only controls required by the pilot or observed failures: authentication, idempotency, reconciliation, object storage, background work, notifications, serviceability, and payments. Each addition must have a current V5 requirement before introducing a new seam.

## Review gates for every slice

1. Spec — does behavior match the current V5 specification and acceptance contract?
2. Product — does it move a real supermarket closer to the customer commerce loop?
3. Standards — is the module deep, the interface small, and speculative architecture avoided?
4. Verification — focused behavior tests first, then the full V5 check.
5. Scope — no production-readiness work without a current requirement.
