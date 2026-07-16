# Single-Supermarket V3 Reset Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rewrite the active Zapna planning direction into a one-supermarket Phase 1 vertical slice while preserving completed platform foundations and long-term mobile app product vision.

**Architecture:** This packet is a planning and spec-rewrite coordination layer. It does not implement product code. It assigns dispositions to old V2 specs, gives future spec-writing agents strict prompts, and defines a repeatable thought-experiment review loop that must run before any rewritten spec is treated as ready for implementation planning.

**Tech Stack:** Existing Zapna repo, Go `services/core`, Postgres, V2-050 OpenAPI/generated TypeScript clients, Expo apps in `apps/customer-app`, `apps/picker-app`, and `apps/rider-app`, Razorpay as the active prepaid provider direction, and domain-owned default-off guards.

---

## Source Precedence

1. `AGENTS.md` controls collaboration discipline, non-destructive work, verification evidence, and independent review.
2. `report.md` and `docs/plans/single-supermarket-phase1-checklist.md` define the current one-supermarket reset.
3. Completed foundation stays active: `V2-001`, `V2-004`, `V2-050`, and `V2-026`. V2-048 is partial/non-default and is not a Phase 1 dependency.
4. `specs/_implementation_order.md` and `specs/_mvp_boundary.md` are historical where they conflict with this reset.
5. Any old spec that defers customer ordering, Razorpay/manual payment, picker fulfillment, rider delivery, or the operator order board must be rewritten before use.

## Non-Negotiable Reset Rules

- Phase 1 is one named supermarket, one outlet modeled explicitly, one Go backend, one operator surface, one customer app/storefront, one picker app, and one rider app.
- The mobile product specs are not reduced. `V2-010`, `V2-015`, and `V2-016` keep their long-term app vision and get a Phase 1 slice inside that vision.
- Zapna checkout uses Zapna published catalog and stock only. No live POS checkout authority.
- Gemini may propose mappings only. Operator/backend approval publishes catalog or stock.
- Razorpay is the only active prepaid payment-provider naming. PhonePe and multi-provider abstractions are not active Phase 1 scope.
- Phase 2 POS adapter/source snapshot/writeback work is deferred and cannot block Phase 1.
- Do not introduce Frappe, ERPNext, POSNext, native ERP runtime scaffolding, connector marketplaces, generic BYO ERP writeback, ONDC, 3PL, route optimization, wallet, loyalty, automated refunds, GST invoice automation, or broad platform analytics into Phase 1.
- Feature flags can disable risky surfaces, but cannot weaken RLS, tenant isolation, idempotency, audit, auth, step-up, or privacy controls.

## Packet Files

- `01-spec-rewrite-map.md`: disposition and reduction estimate for each spec lane.
- `02-agent-prompts.md`: prompts for future spec-writing agents and the independent reviewer.
- `03-thought-experiment-review-loop.md`: review loop, invariants, and required end-to-end thought experiments.
- `04-review-run-2026-07-04.md`: first planning-level thought-experiment review result.

## Recommended Spec-Writing Order

1. Stock import to publish: `V2-029`, `V2-033`, `V2-035`, `V2-024`, `V2-025`, with `V2-032` as a guardrail reference.
2. Order and payment lifecycle: `V2-003`, Razorpay slice of `V2-012`, and active manual payment mode.
3. Operator control room and order board: `V2-013` plus useful admin pieces from `V2-030`.
4. Customer, picker, and rider app specs: `V2-010`, `V2-016`, `V2-015`, preserving long-term vision and adding Phase 1 slices.
5. Serviceability and delivery assignment: `V2-014` plus reduced `V2-028`.
6. Minimal notifications and Postgres-first search: reduced `V2-011` and `V2-018`.
7. Final review pass across all rewritten specs using `03-thought-experiment-review-loop.md`.

## Tool Research Anchors

Future spec-writing agents must search current official docs when choosing tools. Current useful anchors:

- Go CSV parsing: [encoding/csv](https://pkg.go.dev/encoding/csv)
- Go XLSX parsing: [Excelize](https://pkg.go.dev/github.com/xuri/excelize/v2)
- Razorpay: [Orders API](https://razorpay.com/docs/api/orders/?preferred-country=US), [webhooks](https://razorpay.com/docs/webhooks/?preferred-country=US), and [webhook validation/testing](https://razorpay.com/docs/webhooks/validate-test/?preferred-country=US)
- Expo apps: [Expo Router](https://docs.expo.dev/router/introduction/) and [Expo SQLite](https://docs.expo.dev/versions/latest/sdk/sqlite/)
- App data/mutations: [TanStack Query mutations](https://tanstack.com/query/v5/docs/framework/react/guides/mutations)
- Catalog search: [PostgreSQL full text search](https://www.postgresql.org/docs/current/textsearch.html)
