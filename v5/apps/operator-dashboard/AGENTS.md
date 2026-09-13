# V5 Operator Dashboard Agent Instructions

These rules extend `v5/AGENTS.md` for `v5/apps/operator-dashboard/`.

## V5-003 UX authority

- The V5-003 contracts and the production implementation under `src/` are authoritative for shipped behavior. The prototype on branch `prototype/operator-onboarding-stripe` is a historical executable reference for validated visual/interaction decisions, not a parallel application to extend.
- Preserve validated prototype decisions that have been folded into production; do **not** copy its seeded state or fake backend into production.
- For the current first-catalog journey, production UI must render through the deep `src/components/catalog-setup-ui.tsx` seam. `CatalogSetupShell` owns the focused Variant-A setup composition and that module owns canonical setup controls such as progress, file upload, disclosure, selects, preview frames, and step motion.
- Do not recreate a parallel control-room shell, a second onboarding app, or one-off raw versions of those controls inside `src/imports/`.

## Authority boundary

- `src/imports/` controllers, gateways, API clients, and server-issued state remain authoritative. The UI projects and orchestrates that state; it does not create a second workflow authority.
- Keep commerce truth such as Item Code, GTIN, price, MRP, stock, publication state, and durable progress sourced from existing server contracts.
- Keep first-catalog review product-first and exception-first: server-authored Ready / Needs attention / Excluded outcomes and representative Ready products first, genuine attention/excluded evidence next, then the continuation action; implementation-level name/category/family evidence belongs behind secondary inspection.

## Scope discipline

- Do not productionize deferred prototype screens merely because they exist. Permanent Overview/Orders/Catalog/Inventory/Fulfilment/Settings workspace, recurring inventory, serviceability, payments, printing, and other deferred surfaces require their own approved runtime contract/ticket.
- Before changing the current catalog setup UX, compare the rendered public behavior against V5-003 specs and the prototype reference. Tests should lock the user-visible seam rather than prototype implementation details.
- Run `pnpm ui:guard`, the smallest affected behavior tests, and the operator typecheck; run `pnpm check` from `v5/` before completion when the environment supports it.
