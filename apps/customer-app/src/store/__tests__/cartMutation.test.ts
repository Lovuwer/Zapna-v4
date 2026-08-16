import { describe, expect, test } from 'bun:test';
import { nextCartMutation } from '../cartMutation';

describe('cart mutation metadata', () => {
  test('increments the generation and preserves increment image data', () => {
    const first = nextCartMutation(undefined, {
      type: 'increment',
      productId: 'p1',
      variantId: 'v1',
      image: 'p1.webp',
    });
    const second = nextCartMutation(first, {
      type: 'increment',
      productId: 'p1',
      variantId: 'v1',
      image: 'p1.webp',
    });

    expect(first.id).toBe(1);
    expect(second.id).toBe(2);
    expect(second.image).toBe('p1.webp');
  });

  test('creates a decrement hint without pretending it owns quantity', () => {
    expect(
      nextCartMutation(undefined, {
        type: 'decrement',
        productId: 'p1',
        variantId: 'v1',
      })
    ).toEqual({
      id: 1,
      type: 'decrement',
      productId: 'p1',
      variantId: 'v1',
    });
  });
});
