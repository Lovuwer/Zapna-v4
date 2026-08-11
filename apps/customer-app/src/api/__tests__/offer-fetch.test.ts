import { afterEach, expect, test } from 'bun:test';
import { getCartOffer } from '../offer';

const realFetch = globalThis.fetch;
const envelope = {
  request_id: 'req-offer',
  success: {
    progressBarData: {
      progressBarCount: 2,
      activeProgressBarPosition: 1,
      activeProgressBar: { colorRole: 'active', length: 1.6 },
      completedProgressBar: { colorRole: 'completed', length: 1 },
    },
    progressingNudges: [],
    postNudges: [],
    emptyCartTitle: { text: 'FREE DELIVERY on orders above ₹99', colorRole: 'nudgeText' },
    movCrossed: true,
  },
};

afterEach(() => {
  globalThis.fetch = realFetch;
});

test('a valid envelope returns its success payload', async () => {
  globalThis.fetch = (() =>
    Promise.resolve(new Response(JSON.stringify(envelope), { status: 200 }))) as unknown as typeof fetch;
  const offer = await getCartOffer('cart-1');
  expect(offer?.movCrossed).toBe(true);
});

test('a transport failure degrades to null, it does not throw', async () => {
  globalThis.fetch = (() => Promise.reject(new Error('offline'))) as unknown as typeof fetch;
  await expect(getCartOffer('cart-1')).resolves.toBeNull();
});

test('a malformed body degrades to null', async () => {
  globalThis.fetch = (() =>
    Promise.resolve(new Response(JSON.stringify({ success: { nope: true } }), { status: 200 }))) as unknown as typeof fetch;
  await expect(getCartOffer('cart-1')).resolves.toBeNull();
});

test('an abort is re-thrown, not swallowed as null', async () => {
  globalThis.fetch = (() => {
    const err = new Error('aborted');
    err.name = 'AbortError';
    return Promise.reject(err);
  }) as unknown as typeof fetch;
  await expect(getCartOffer('cart-1')).rejects.toThrow();
});

test('the request is addressed by cartId and carries no client total', async () => {
  let seen = '';
  globalThis.fetch = ((url: string) => {
    seen = String(url);
    return Promise.resolve(new Response(JSON.stringify(envelope), { status: 200 }));
  }) as unknown as typeof fetch;
  await getCartOffer('cart-abc');
  expect(seen).toContain('cartId=cart-abc');
  expect(seen).not.toContain('total=');
});
