import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

const read = (path) => readFile(new URL(path, import.meta.url), 'utf8');

test('customer orders use the generated persisted projection without a demo seed', async () => {
  const [api, store] = await Promise.all([
    read('../api/orders.ts'),
    read('../store/orders.ts'),
  ]);
  assert.match(api, /GET\('\/v1\/customer\/orders'/);
  assert.doesNotMatch(api, /ORDER_SEED_ROUTE|GET\('\/orders'|globalThis\.fetch/);
  assert.match(store, /listCustomerOrders/);
  assert.doesNotMatch(store, /persist\(|hydrateSeed|settleElapsed|place:/);
});

test('donor order screens render and poll server status instead of elapsed time', async () => {
  const [tracking, screen, account] = await Promise.all([
    read('../lib/orderTracking.ts'),
    read('../../app/order/[id].tsx'),
    read('../../app/account.tsx'),
  ]);
  assert.match(tracking, /orderTrackingPresentation/);
  assert.doesNotMatch(tracking, /STAGE_DURATIONS_MS|Date\.now|setTimeout/);
  assert.match(screen, /useOrders\.getState\(\)\.refresh/);
  assert.doesNotMatch(screen, /Demo order|stageIndexAt|stageProgressAt/);
  assert.match(account, /useOrders\.getState\(\)\.refresh/);
  assert.doesNotMatch(account, /settleElapsed|nextJourneyEndAt/);
});

test('customer checkout previews server facts and admits the returned quote', async () => {
  const [transport, payment] = await Promise.all([
    read('../api/checkout.ts'),
    read('../features/cart/PaymentMethodsRoute.tsx'),
  ]);
  assert.match(transport, /POST\('\/v1\/customer\/checkout\/preview'/);
  assert.match(transport, /POST\('\/v1\/customer\/orders'/);
  assert.match(transport, /quote_id: quote\.quote_id/);
  assert.match(payment, /submitCustomerCODOrder/);
  assert.match(payment, /router\.replace\(`\/order\/\$\{order\.orderId\}\?celebrate=1`\)/);
  assert.doesNotMatch(payment, /study build|No order will be submitted|useCheckoutPaymentMethods/);
});
