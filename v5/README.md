# Zapna v5

Zapna v5 is an isolated TypeScript reboot focused on proving the supermarket commerce loop with the least architecture necessary.

V5 architecture and implementation are derived from current V5 requirements, current V5 specs/domain language, and current V5 code. Historical implementations are not design or implementation source material.

## Foundation product surfaces

- `apps/customer-app` — V5 Expo customer experience.
- `apps/operator-dashboard` — V5 Next.js operator experience.
- `packages/api-client-ts` — V5 frontend integration contracts and generated types.
- `packages/tsconfig` — shared V5 TypeScript configuration.

Existing V5 code is not automatically architectural authority either: each vertical slice follows the current V5 specs and keeps interfaces/modules only when they still fit the required behavior.

## Backend seam

The initial backend module lives at `apps/api`. Its public interface is the Fastify application returned by `buildApp()`. Tests observe behavior through HTTP injection rather than reaching into implementation details.

## Run

```bash
cd v5
pnpm install
pnpm check
pnpm dev:api
```

Prepare the local Open Food Facts reference index from the official
tab-separated export (plain or gzip-compressed):

```bash
pnpm off:prepare ./en.openfoodfacts.org.products.csv.gz ./data/open-food-facts.sqlite
```

The generated index is local reference data. Importing it does not create
Zapna Canonical Products or Canonical Variants.

Point the API at the prepared local index when OFF candidate enrichment is
enabled. The API never needs a live Open Food Facts request for product lookup:

```bash
ZAPNA_V5_OFF_INDEX_PATH=./data/open-food-facts.sqlite pnpm dev:api
```

## Delivery order

1. Catalog import -> publish -> customer browse.
2. Cart.
3. COD order -> operator sees order.
4. Fulfilment -> delivered.
5. Stock reflection/reconciliation.
6. Only then add authentication, serviceability, payments, jobs, or other infrastructure when the slice needs them.

See `docs/MIGRATION_PLAN.md` for the current delivery plan. `docs/SALVAGE_MANIFEST.md` is retained only as a non-authoritative historical warning.
