import { afterEach, beforeEach, describe, expect, test } from 'bun:test';

import { useOrders } from '../orders';
import { resetLocalSession } from '../../features/account/session';
import { composeOrderSeed } from '../../../server/orders-demo';
import { orderStatusLabel } from '../../lib/accountView';
import {
  JOURNEY_MS,
  journeyEndsAt,
  nextJourneyEndAt,
  stageIndexAt,
  TRACKING_STEPS,
} from '../../lib/orderTracking';

const realFetch = globalThis.fetch;
const SEED = composeOrderSeed(new Date());

/** Stands in for the control plane. Returns the URLs it was asked for. */
function mockSeedFetch(impl: () => Response | Promise<Response>) {
  const calls: string[] = [];
  globalThis.fetch = ((input: RequestInfo | URL) => {
    calls.push(typeof input === 'string' ? input : input.toString());
    return Promise.resolve(impl());
  }) as typeof fetch;
  return calls;
}

const servedSeed = (orders: unknown = SEED) =>
  new Response(JSON.stringify({ request_id: 'req-orders', success: { orders } }), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  });

beforeEach(() => useOrders.setState({ orders: [], nextSeq: 1 }));
afterEach(() => {
  globalThis.fetch = realFetch;
});

describe('useOrders.hydrateSeed', () => {
  test('replaces the book with the served history and clears the id sequence past it', async () => {
    const calls = mockSeedFetch(() => servedSeed());
    await useOrders.getState().hydrateSeed();

    expect(calls[0]).toContain('/orders');
    expect(useOrders.getState().orders.map((o) => o.id)).toEqual(['order-2', 'order-1']);
    // A later `place()` mints `order-${nextSeq}`; if the counter were left at 1 it would reissue a
    // seeded id and `byId` would resolve the wrong order.
    expect(useOrders.getState().nextSeq).toBe(SEED.length + 1);
    expect(
      useOrders.getState().place({
        placedAt: new Date().toISOString(),
        storeName: 'Test Store',
        address: SEED[0].address,
        deliverySlot: SEED[0].deliverySlot,
        lines: SEED[0].lines,
        bill: SEED[0].bill,
      }).id
    ).toBe('order-3');
  });

  test('an unknown id is still unknown after seeding', async () => {
    mockSeedFetch(() => servedSeed());
    await useOrders.getState().hydrateSeed();
    // The exact condition `app/order/[id].tsx` keys its "Order not found." branch off.
    expect(useOrders.getState().byId('order-2')).toBeDefined();
    expect(useOrders.getState().byId('order-404')).toBeUndefined();
    expect(useOrders.getState().byId('')).toBeUndefined();
  });

  test('an unreachable control plane leaves the persisted history alone', async () => {
    mockSeedFetch(() => servedSeed());
    await useOrders.getState().hydrateSeed();

    mockSeedFetch(() => {
      throw new Error('ECONNREFUSED');
    });
    await useOrders.getState().hydrateSeed();
    expect(useOrders.getState().orders.map((o) => o.id)).toEqual(['order-2', 'order-1']);

    mockSeedFetch(() => new Response('boom', { status: 500 }));
    await useOrders.getState().hydrateSeed();
    expect(useOrders.getState().orders).toHaveLength(2);
  });

  test('a malformed row is dropped rather than stored for a screen to crash on', async () => {
    mockSeedFetch(() => servedSeed([SEED[0], { ...SEED[1], lines: [] }]));
    await useOrders.getState().hydrateSeed();
    expect(useOrders.getState().orders.map((o) => o.id)).toEqual(['order-2']);
  });
});

describe('settleElapsed — the two order surfaces agree', () => {
  const placedAgo = (ms: number) => [
    { ...SEED[0], placedAt: new Date(Date.now() - ms).toISOString() },
    SEED[1],
  ];
  /** What `/order/[id]` would say, derived the way that screen derives it. */
  const trackerSaysDelivered = (order: { placedAt: string }) =>
    stageIndexAt(Date.now() - Date.parse(order.placedAt)) === TRACKING_STEPS.length - 1;

  test('a finished journey advances the record the account list renders', () => {
    useOrders.setState({ orders: placedAgo(JOURNEY_MS + 1_000), nextSeq: 3 });
    useOrders.getState().settleElapsed();
    const live = useOrders.getState().orders[0];
    expect(orderStatusLabel(live.status)).toBe('Delivered');
    expect(trackerSaysDelivered(live)).toBe(true);
  });

  test('a running journey is left alone, and the same array comes back', () => {
    const before = placedAgo(1_000);
    useOrders.setState({ orders: before, nextSeq: 3 });
    useOrders.getState().settleElapsed();
    const live = useOrders.getState().orders[0];
    expect(orderStatusLabel(live.status)).toBe('On the way');
    expect(trackerSaysDelivered(live)).toBe(false);
    // Identity preserved, so a no-op settle cannot re-render every subscriber.
    expect(useOrders.getState().orders).toBe(before);
  });

  test('the two surfaces never disagree across the whole journey', () => {
    const placedAt = new Date().toISOString();
    for (const elapsed of [0, 14_999, 15_000, 34_999, 35_000, 54_999, 55_000, 120_000]) {
      useOrders.setState({ orders: [{ ...SEED[0], placedAt }], nextSeq: 2 });
      const at = Date.parse(placedAt) + elapsed;
      useOrders.getState().settleElapsed(at);
      const listSaysDelivered =
        orderStatusLabel(useOrders.getState().orders[0].status) === 'Delivered';
      const trackerDelivered = stageIndexAt(elapsed) === TRACKING_STEPS.length - 1;
      expect({ elapsed, listSaysDelivered }).toEqual({
        elapsed,
        listSaysDelivered: trackerDelivered,
      });
    }
  });

  test('a delivered order has no journey left to schedule', () => {
    expect(journeyEndsAt(SEED[1])).toBeNull();
    expect(nextJourneyEndAt([SEED[1]])).toBeNull();
    expect(nextJourneyEndAt(SEED)).toBe(Date.parse(SEED[0].placedAt) + JOURNEY_MS);
  });
});

describe('sign-out', () => {
  test('clears the previous session synchronously, then re-seeds', async () => {
    mockSeedFetch(() => servedSeed());
    await useOrders.getState().hydrateSeed();

    // The control plane is down for the sign-out itself: the clear has to stand on its own, or a
    // failed re-seed would leave the previous user's history on screen.
    mockSeedFetch(() => {
      throw new Error('ECONNREFUSED');
    });
    resetLocalSession();
    expect(useOrders.getState()).toMatchObject({ orders: [], nextSeq: 1 });

    // And when it is up, the next session opens on the seeded history again.
    mockSeedFetch(() => servedSeed());
    await useOrders.getState().hydrateSeed();
    expect(useOrders.getState().orders.map((o) => o.id)).toEqual(['order-2', 'order-1']);
  });
});
