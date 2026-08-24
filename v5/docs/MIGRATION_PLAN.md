# Zapna v5 migration plan

## Goal

Prove that a real supermarket can import stock, publish products, receive a customer COD order, fulfil it, mark it delivered, and see stock reflected — without rebuilding v4's production platform first.

## Migration rule

No whole-repository Go-to-TypeScript conversion. For each slice, use v4 handlers, tests, migrations, and golden-run operations as behavioral source material, then reimplement the behavior idiomatically behind the v5 HTTP seam.

## Phase 0 — foundation (this PR)

- Create isolated `v5/` pnpm workspace.
- Clone customer app, operator dashboard, TypeScript API client, and TS config.
- Add minimal TypeScript Fastify backend with a health behavior tested at the HTTP seam.
- Record salvage decisions and scope exclusions.

Exit: v5 can be installed independently; the API seam has one behavior test; v4 is untouched.

## Phase 1 — catalog tracer bullet

- Accept a simple spreadsheet upload.
- Parse rows in-process.
- Infer or accept a column mapping.
- Let operator confirm the mapping.
- Publish listings.
- Return published listings to the customer surface.

Use v4 catalog import and golden-run behavior as the independent source of truth. Do not recreate parser service identities, queue handoffs, upload attestation, or distributed jobs.

Exit: one supermarket spreadsheet becomes customer-visible products through the v5 interfaces.

## Phase 2 — cart and COD order

- Add/remove cart items.
- Validate quantities against current stock.
- Create a COD order transactionally.
- Show the order in the operator dashboard.

Exit: a customer can place a real local order without payment-gateway complexity.

## Phase 3 — fulfilment

- Accept order.
- Mark picking progress.
- Mark ready/out-for-delivery/delivered using the smallest workflow the pilot actually needs.
- Reflect committed/delivered quantities in stock.

Picker/rider apps remain deferred until operational testing proves dedicated surfaces are necessary.

## Phase 4 — pilot hardening

Add only failures observed or required by the pilot: authentication, idempotency for order submission, reconciliation, object storage, background work, notifications, serviceability, and payments. Each addition must have a real second implementation or operational requirement before introducing a new seam.

## Review gates for every slice

1. Spec: does the behavior match the originating issue and v4 source-of-truth examples?
2. Standards: is the module deep, is the interface small, and did we avoid speculative seams?
3. Verification: typecheck, focused behavior tests, then the full v5 test command.
4. Scope: no production-readiness work unless required to prove the slice.
