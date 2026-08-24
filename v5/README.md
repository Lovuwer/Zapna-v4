# Zapna v5

Zapna v5 is an isolated TypeScript reboot focused on proving the supermarket commerce loop with the least architecture necessary.

v4 is intentionally left untouched. This directory clones only product code that has already earned its keep and ports backend behavior vertically rather than translating Go line-for-line.

## What is cloned in the foundation

- `apps/customer-app` — existing Expo customer experience.
- `apps/operator-dashboard` — existing Next.js operator experience.
- `packages/api-client-ts` — existing frontend integration knowledge and generated contract types.
- `packages/tsconfig` — shared TypeScript configuration required by the cloned packages.

Everything else remains in v4 until a vertical slice proves it is required.

## Backend seam

The initial backend module lives at `apps/api`. Its public interface is the Fastify application returned by `buildApp()`. Tests observe behavior through HTTP injection rather than reaching into implementation details.

## Run

```bash
cd v5
pnpm install
pnpm check
pnpm dev:api
```

## Migration order

1. Catalog import -> publish -> customer browse.
2. Cart.
3. COD order -> operator sees order.
4. Fulfilment -> delivered.
5. Stock reflection/reconciliation.
6. Only then add authentication, serviceability, payments, jobs, or other infrastructure when the slice needs them.

See `docs/MIGRATION_PLAN.md` and `docs/SALVAGE_MANIFEST.md` for the decision record.
