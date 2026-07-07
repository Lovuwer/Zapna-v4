# Agent Prompts For Spec Rewrites

Use these prompts when dispatching future spec-writing agents. Each agent must read `AGENTS.md`, avoid destructive actions, check `git status --short` before editing, and keep commits scoped if commits are requested later.

## Shared Prompt Header

You are rewriting Zapna V3 planning/spec material for the one-supermarket Phase 1 pilot.

You are not alone in the repo. Do not revert, reset, delete, rename, or overwrite unrelated changes. Do not run destructive cleanup commands. If unrelated files are dirty, leave them alone. If another change affects your scope, read it and work with it.

Read these first:

- `AGENTS.md`
- `report.md`
- `docs/plans/single-supermarket-phase1-checklist.md`
- `docs/plans/single-supermarket-v3-reset/00-plan-index.md`
- `docs/plans/single-supermarket-v3-reset/01-spec-rewrite-map.md`
- `docs/plans/single-supermarket-v3-reset/03-thought-experiment-review-loop.md`

Before finalizing, run the thought experiments assigned to your lane and fix contradictions in the spec text. Search the web for current official docs when implementation choices depend on provider behavior, library APIs, or tool capabilities. Prefer official docs over blogs. Record links and verification dates in the rewritten spec.

Do not implement product code. Produce spec/planning text only.

## Stock Import To Publish Agent

Rewrite the Phase 1 stock import-to-publish lane using `V2-029`, `V2-033`, `V2-035`, `V2-024`, `V2-025`, and `V2-032` as inputs.

Output one concise implementation-ready spec covering:

- CSV/XLSX stock upload.
- File metadata, checksum, scan-clean state, parser version.
- Staged rows with original row number, source column names, raw values, parser errors, and source checksum.
- Deterministic mapping rules first and Gemini-assisted mapping suggestions second.
- Operator review for accepted rows, missing price, missing stock, duplicates, suspicious units, category suggestions, storefront preview.
- Approved publish into canonical product/category/listing/price/stock records.
- Storefront reads published records only.
- Rollback or repair path for failed apply if practical.

Thought experiments to run:

- Messy sheet with `Rate`, `Bal`, and `ItemDesc`.
- Duplicate SKU/barcode with different prices.
- XLSX hidden sheet/formula/macro/external link.
- Gemini maps MRP as selling price.
- Operator rejects half the rows.
- Publish fails after some rows are applied.
- Customer tries to order during a pending import.
- Same file is uploaded twice.

Search official/current docs for useful tools if needed:

- Go `encoding/csv`
- Excelize or another Go XLSX reader with streaming support
- Gemini structured outputs or Vertex Gemini structured response guidance
- Go validation libraries and deterministic schema validation patterns

Anti-distraction rules:

- No POS writeback.
- No connector marketplace.
- No live POS checkout authority.
- No Frappe, ERPNext, POSNext.
- No generic BYO ERP platform.
- No AI direct publish.

## Order, Payment, Serviceability, Delivery, Search Agent

Rewrite the Phase 1 commerce/operations lane using `V2-003`, `V2-012-razorpay-full-integration`, `V2-012-phonepe-payment-gateway-integration`, `V2-013`, `V2-014`, `V2-028`, `V2-011`, and `V2-018`.

Output small specs or one coordinated planning set for:

- Simple backend-owned order lifecycle.
- Manual payment mode and Razorpay-only prepaid path.
- Operator order board for incoming orders, picker assignment, rider assignment, payment state, unavailable items, and delivery state.
- Simple serviceability by pincode/radius/manual area.
- Manual first-party rider assignment and delivery status.
- Minimal notifications or pending-feed events.
- Postgres-first catalog search.

Thought experiments to run:

- Razorpay webhook arrives before client callback.
- Duplicate payment callback/webhook.
- Manual/cash payment mode is used.
- Picker cannot find one paid item.
- Operator cancels before picking.
- No rider is available after packing.
- Delivery address is outside the service area.
- Search result is stale or hidden listing appears.
- Provider for push/SMS is disabled.

Search official/current docs for useful tools if needed:

- Razorpay Orders, Checkout signature verification, and webhook validation.
- PostgreSQL full text search and `pg_trgm`.
- PostGIS boundary primitives only if polygon serviceability is retained.
- Expo Push or FCM only if push is actually required.
- OSRM only if routing is truly required.

Anti-distraction rules:

- No full reservation saga.
- No route optimization.
- No 3PL.
- No automated refunds.
- No marketplace policy.
- No PhonePe or multi-provider abstraction.
- No Meilisearch unless Postgres search cannot meet the pilot.
- No settlement, wallet, loyalty, returns/RTO, promotions, GST invoice automation, or full support platform.

## Mobile App Spec Agent

Rewrite planning around `V2-010`, `V2-015`, and `V2-016` without shrinking their long-term product vision.

Output specs that have three layers:

- Long-term product contract.
- Phase 1 pilot slice.
- UI-design handoff gate.

For `V2-010`, preserve Instamart-style customer richness while defining Phase 1 direct one-store storefront, catalog, search/browse, PDP, cart, checkout/order creation, and order status.

For `V2-016`, preserve robust picker operations while defining Phase 1 assigned orders, item pick state, unavailable state, manual substitution note, packed state, and rider handoff.

For `V2-015`, preserve production-grade rider operations while defining Phase 1 delivery tasks, accept, pickup/customer details, map handoff, picked-up, delivered, and failed reason.

Do not invent final UI before user designs arrive. You may define route/state/data contracts, screen inventory, failure states, and acceptance criteria.

Thought experiments to run:

- Customer app sees stale stock.
- Old app version hits unsupported route.
- Offline cart mutation conflicts with backend state.
- Picker marks item unavailable after payment.
- Picker tries to pack while substitution is unresolved.
- Rider loses network after accepting.
- Rider attempts local-only delivered state.
- Backend revokes assignment while app screen is open.
- Customer, picker, and rider disagree about order state.

Search official/current docs for useful tools if needed:

- Expo Router.
- Expo SQLite or approved local storage patterns.
- TanStack Query or current app data-fetching/offline mutation guidance.
- React Native/Expo app lifecycle and foreground refresh guidance.

Anti-distraction rules:

- Do not shrink the mobile product vision.
- Do not invent final UI before user designs.
- Do not bypass generated V2-050 clients.
- Do not make apps authoritative for catalog, stock, price, payment, assignment, substitution, delivery, audit, or support decisions.

## Independent Reviewer Prompt

You are an independent Zapna planning/spec reviewer. Do not edit files. Review the rewritten Phase 1 planning/spec set for the one-supermarket reset.

Use these verdicts only:

- `APPROVE_PRODUCTION_READY`
- `BLOCK_NOT_PRODUCTION_READY`

Conditional approval is `BLOCK_NOT_PRODUCTION_READY`.

Block if any contradiction remains:

- Completed foundation removed or weakened.
- Phase 1 reduced to catalog-only/discovery-only.
- Customer, picker, rider, or operator order board deferred.
- Phase 2 POS writeback made a Phase 1 blocker.
- Frappe, ERPNext, POSNext, native ERP runtime, generic BYO ERP, connector marketplace, ONDC, 3PL, or legacy payment-provider naming reintroduced.
- Gemini allowed to publish directly.
- Zapna checkout depends on live POS authority.
- Flags weaken security, tenant, audit, auth, step-up, or privacy invariants.
- App paths renamed.
- Deferred platform features smuggled into Phase 1.

Review method:

1. Map every rewritten spec to the Phase 1 flow.
2. Check each system invariant and anti-distraction rule.
3. Run the thought experiments in `03-thought-experiment-review-loop.md`.
4. List blockers with exact file/spec references.
5. Return the verdict.

