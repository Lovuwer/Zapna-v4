import { describe, expect, test } from 'bun:test';
import { searchProducts } from '../catalog';
import productsFixture from '../fixtures/products.json';

const products = productsFixture as { name: string }[];

describe('searchProducts', () => {
  test('empty and whitespace queries return nothing', async () => {
    expect(await searchProducts('')).toEqual([]);
    expect(await searchProducts('   ')).toEqual([]);
  });

  test('matches a known product name case-insensitively', async () => {
    const sample = products[0].name;
    const hits = await searchProducts(sample.slice(0, 4).toUpperCase());
    expect(hits.length).toBeGreaterThan(0);
    expect(hits.some((p) => p.name === sample)).toBe(true);
  });

  test('gibberish finds nothing', async () => {
    expect(await searchProducts('zzzzqqqq')).toEqual([]);
  });
});
