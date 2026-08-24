import { expect, test } from 'bun:test';
import type { ImOfferData } from '../../../api/offer';
import { createOfferFetcher } from '../useCartOffer';

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));
// The offer's content is the server's business; the fetcher only has to deliver the right
// cart's answer. The server uses an id-less request for the empty-cart offer.
const offerFor = (cartId: string | undefined): ImOfferData =>
  ({ movCrossed: cartId === 'cart-crossed' } as ImOfferData);

test('count 0 fetches the server-defined empty-cart offer without a cart id', async () => {
  let fetched = 0;
  const seen: (string | undefined)[] = [];
  const results: (ImOfferData | null)[] = [];
  const fetcher = createOfferFetcher(
    async (cartId) => {
      fetched += 1;
      seen.push(cartId);
      return offerFor(cartId);
    },
    5,
    (offer) => results.push(offer)
  );
  fetcher.request('cart-a', 0);
  await wait(20);
  expect(fetched).toBe(1);
  expect(seen).toEqual([undefined]);
  expect(results).toEqual([offerFor(undefined)]);
});

test('a missing cartId short-circuits to null without fetching', async () => {
  let fetched = 0;
  const results: (ImOfferData | null)[] = [];
  const fetcher = createOfferFetcher(
    async () => {
      fetched += 1;
      return offerFor('cart-a');
    },
    5,
    (offer) => results.push(offer)
  );
  fetcher.request(undefined, 3);
  await wait(20);
  expect(fetched).toBe(0);
  expect(results).toEqual([null]);
});

test('rapid requests debounce — only the last one resolves', async () => {
  const seen: (string | undefined)[] = [];
  const results: (ImOfferData | null)[] = [];
  const fetcher = createOfferFetcher(
    async (cartId, { signal }) => {
      seen.push(cartId);
      return signal?.aborted ? null : offerFor(cartId);
    },
    10,
    (offer) => results.push(offer)
  );
  fetcher.request('cart-a', 1);
  fetcher.request('cart-b', 2);
  fetcher.request('cart-crossed', 3);
  await wait(40);
  expect(seen).toEqual(['cart-crossed']); // earlier requests never left the debounce window
  expect(results.at(-1)?.movCrossed).toBe(true);
});

test('a newer request aborts an in-flight fetch', async () => {
  const results: (ImOfferData | null)[] = [];
  const fetcher = createOfferFetcher(
    (cartId, { signal }) =>
      new Promise<ImOfferData | null>((resolve) => {
        setTimeout(() => resolve(signal?.aborted ? null : offerFor(cartId)), 30);
      }),
    0,
    (offer) => results.push(offer)
  );
  fetcher.request('cart-a', 1); // starts, resolves in 30ms
  await wait(5);
  fetcher.request('cart-crossed', 3); // aborts the first
  await wait(60);
  // The aborted first fetch must not push a stale result.
  expect(results).toEqual([offerFor('cart-crossed')]);
});
