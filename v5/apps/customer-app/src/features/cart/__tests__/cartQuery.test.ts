import { describe, expect, test } from 'bun:test';
import { QueryClient } from '@tanstack/react-query';

import { serverCart } from '../../../api/__tests__/cartFixture';
import type { CartLine } from '../../../api/types';
import { cartLocationKey } from '../../../lib/cartSnapshot';
import {
  cartDesiredFingerprint,
  cartQueryKey,
  reconciliationOwnsCacheWrite,
  shouldAdoptReconciliation,
  type CartQueryData,
} from '../cartQuery';

const CACHE_IDENTITY = 'session:test';

const line = (
  lineId: string,
  storeId: string,
  qty: number
): CartLine => ({
  lineId,
  shipmentId: `shipment:${storeId}`,
  storeId,
  productId: 'ginger',
  variantId: 'ginger-200g',
  name: 'Ginger',
  image: '',
  label: '200 g',
  qty,
});

describe('cart React Query ownership', () => {
  test('opaque line/store identity prevents duplicate variants from collapsing', () => {
    expect(cartDesiredFingerprint([line('line-a', 'store-a', 1)])).not.toBe(
      cartDesiredFingerprint([line('line-b', 'store-b', 1)])
    );
  });

  test('location A and B have disjoint authoritative cache keys', () => {
    const a = { lat: 9.6, lng: 76.52 };
    const b = { lat: 9.61, lng: 76.53 };
    expect(cartQueryKey(CACHE_IDENTITY, a)).not.toEqual(
      cartQueryKey(CACHE_IDENTITY, b)
    );
    expect(cartQueryKey('session:other', a)).not.toEqual(
      cartQueryKey(CACHE_IDENTITY, a)
    );
  });

  test('a late A response updates A only and never becomes B bill', () => {
    const client = new QueryClient();
    const a = { lat: 9.6, lng: 76.52 };
    const b = { lat: 9.61, lng: 76.53 };
    const aKey = cartQueryKey(CACHE_IDENTITY, a);
    const bKey = cartQueryKey(CACHE_IDENTITY, b);
    const aCart = { ...serverCart(), cartId: 'cart-a' };
    const bCart = { ...serverCart(), cartId: 'cart-b' };

    client.setQueryData<CartQueryData>(bKey, {
      snapshot: bCart,
      confirmedFingerprint: 'b',
    });
    // Simulates a delayed A callback after the UI has already selected B.
    client.setQueryData<CartQueryData>(aKey, {
      snapshot: aCart,
      confirmedFingerprint: 'a',
    });

    expect(client.getQueryData<CartQueryData>(bKey)?.snapshot.cartId).toBe(
      'cart-b'
    );
    expect(client.getQueryData<CartQueryData>(aKey)?.snapshot.cartId).toBe(
      'cart-a'
    );
  });

  test('A→B→A adoption accepts only the currently active partition and intent', () => {
    const a = cartLocationKey({ lat: 9.6, lng: 76.52 });
    const b = cartLocationKey({ lat: 9.61, lng: 76.53 });
    const variables = {
      cacheIdentity: CACHE_IDENTITY,
      locationKey: a,
      generation: 4,
      fingerprint: 'intent-4',
    };

    expect(
      shouldAdoptReconciliation(
        CACHE_IDENTITY,
        b,
        4,
        'intent-4',
        variables
      )
    ).toBe(false);
    expect(
      shouldAdoptReconciliation(
        CACHE_IDENTITY,
        a,
        5,
        'intent-5',
        variables
      )
    ).toBe(false);
    expect(
      shouldAdoptReconciliation(
        'session:other',
        a,
        4,
        'intent-4',
        variables
      )
    ).toBe(false);
    expect(
      shouldAdoptReconciliation(
        CACHE_IDENTITY,
        a,
        4,
        'intent-4',
        variables
      )
    ).toBe(true);
  });

  test('a late same-partition response loses cache ownership to the newer intent', () => {
    const data: CartQueryData = {
      snapshot: serverCart(),
      reconcilingFingerprint: 'intent-2',
    };
    expect(
      reconciliationOwnsCacheWrite(data, { fingerprint: 'intent-1' })
    ).toBe(false);
    expect(
      reconciliationOwnsCacheWrite(data, { fingerprint: 'intent-2' })
    ).toBe(true);
  });
});
