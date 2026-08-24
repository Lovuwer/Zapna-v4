import { describe, expect, test } from 'bun:test';

import { cartStackLayout, findDecrementIndex } from '../cartStackLayout';

describe('authoritative cart stack layout', () => {
  test('renderer requires the authoritative per-unit stack', async () => {
    const source = await Bun.file(
      new URL('../CartThumbStack.tsx', import.meta.url)
    ).text();

    expect(source).toContain('stackItems: readonly CartStackItem[]');
    expect(source).not.toContain('lines?:');
    expect(source).not.toContain('stackItemsFromLines');
  });

  test('uses recovered bias, scale and z order', () => {
    expect(cartStackLayout(3)).toEqual([
      { bias: 0, scale: 1, zIndex: 3 },
      { bias: 0.531, scale: 0.92, zIndex: 2 },
      { bias: 1, scale: 0.85, zIndex: 1 },
    ]);
  });

  test('caps visible frames at three', () => {
    expect(cartStackLayout(7)).toHaveLength(3);
  });

  test('returns no frames for empty and invalid counts', () => {
    expect(cartStackLayout(0)).toEqual([]);
    expect(cartStackLayout(-1)).toEqual([]);
    expect(cartStackLayout(Number.NaN)).toEqual([]);
  });

  test('finds a decrement by product and variant identity', () => {
    const items = [
      { productId: 'a', variantId: '1' },
      { productId: 'a', variantId: '1' },
      { productId: 'b', variantId: '2' },
    ];

    expect(findDecrementIndex(items, 'a', '1')).toBe(1);
    expect(findDecrementIndex(items, 'missing', 'x')).toBe(-1);
  });
});
