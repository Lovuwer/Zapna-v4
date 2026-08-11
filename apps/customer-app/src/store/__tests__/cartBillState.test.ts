import { describe, expect, test } from 'bun:test';

import { serverCart } from '../../api/__tests__/cartFixture';
import { cartPillBillInputs } from '../../components/cart-pill/cartPillPresentation';
import {
  cartBillState,
  type CartBillStateInput,
} from '../cartBillState';

const input = (
  patch: Partial<CartBillStateInput> = {}
): CartBillStateInput => ({
  snapshot: serverCart(),
  syncing: false,
  syncFailed: false,
  currentFingerprint: 'desired-v3',
  confirmedFingerprint: 'desired-v3',
  ...patch,
});

describe('cartBillState', () => {
  test('a snapshot confirming current desired intent is ready verbatim', () => {
    const state = cartBillState(input());
    expect(state.kind).toBe('ready');
    expect(state.kind === 'ready' && state.bill.displayTotal).toBe('₹240');
  });

  test('an in-flight replacement is pending over a previous snapshot', () => {
    expect(cartBillState(input({ syncing: true })).kind).toBe('pending');
  });

  test('a failed replacement is unavailable', () => {
    expect(cartBillState(input({ syncFailed: true })).kind).toBe(
      'unavailable'
    );
  });

  test('an absent snapshot is pending', () => {
    expect(cartBillState(input({ snapshot: undefined })).kind).toBe('pending');
  });

  test('a snapshot for different desired intent is stale and pending', () => {
    expect(
      cartBillState(input({ currentFingerprint: 'desired-v4' })).kind
    ).toBe('pending');
  });
});

describe('one query snapshot feeds Cart and the pill', () => {
  test('the pill addresses the ready snapshot and carries no amount', () => {
    const state = cartBillState(input());
    expect(cartPillBillInputs(state)).toEqual({ cartId: 'cart-1' });
  });

  test('the pill receives no cart address without a ready bill', () => {
    expect(
      cartPillBillInputs(cartBillState(input({ syncing: true })))
    ).toEqual({});
    expect(
      cartPillBillInputs(cartBillState(input({ syncFailed: true })))
    ).toEqual({});
    expect(
      cartPillBillInputs(
        cartBillState(input({ currentFingerprint: 'new-intent' }))
      )
    ).toEqual({});
  });
});
