import { describe, expect, test } from 'bun:test';
import categoriesFixture from '../../api/fixtures/categories.json';
import productsFixture from '../../api/fixtures/products.json';
import type { Category, Product } from '../../api/types';
import { searchCatalog } from '../search-catalog';

const categories = categoriesFixture as Category[];
const products = productsFixture as Product[];

describe('searchCatalog', () => {
  test('indexes category and subcategory names, not only product copy', () => {
    const hits = searchCatalog('snacks', products, categories);

    expect(hits.length).toBeGreaterThan(20);
    expect(hits.some((product) => product.id === 'salted-chips')).toBe(true);
  });

  test('maps screenshot vocabulary to the equivalent local catalog products', () => {
    expect(searchCatalog('Sprite Zero', products, categories)[0]?.id).toBe('lime-soda');
    expect(searchCatalog('Shower Gel', products, categories)[0]?.id).toBe('body-wash');
    expect(searchCatalog('sprite z', products, categories)[0]?.id).toBe('lime-soda');
    expect(searchCatalog('shower g', products, categories)[0]?.id).toBe('body-wash');
  });

  test('keeps exact product matches ahead of broad category matches', () => {
    expect(searchCatalog('salted chips', products, categories)[0]?.id).toBe('salted-chips');
  });
});
