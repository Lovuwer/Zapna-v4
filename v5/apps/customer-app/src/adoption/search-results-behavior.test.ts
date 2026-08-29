import assert from 'node:assert/strict';
import { mock, test } from 'node:test';

const catalogCalls: Array<{ query: string; options: Record<string, unknown> }> = [];
const product = {
  id: 'product:premium-tea',
  name: 'Premium Tea',
  images: [],
  categoryId: 'snacks-drinks',
  subcategoryId: 'tea-coffee-milk-drinks',
  etaMins: 0,
  brand: 'Mountain Leaf',
  soldOut: false,
  variants: [{
    id: 'listing:premium-tea',
    label: 'Premium Tea',
    price: 12000,
    mrp: 15000,
    displayPrice: '₹120',
    displayOriginalPrice: '₹150',
    displayDiscount: '20% OFF',
    unitLabel: 'Premium Tea',
    inStock: true,
  }],
};

mock.module(new URL('../api/catalog.ts', import.meta.url).href, {
  namedExports: {
    searchProducts: async () => [],
    searchProductPage: async (query: string, options: Record<string, unknown>) => {
      catalogCalls.push({ query, options });
      return {
        products: [product],
        total: 7,
        browse: [
          { value: null, label: 'All', count: 7 },
          { value: 'tea-coffee-milk-drinks', label: 'Tea, Coffee and Milk drinks', count: 3 },
        ],
        facets: {
          brands: [{ value: 'Mountain Leaf', label: 'Mountain Leaf', count: 3 }],
          priceCaps: [{ value: 12000, label: 'Up to ₹120' }],
        },
        page: { has_more: true, next_cursor: '36' },
      };
    },
  },
});

test('customer search forwards server-authored sort/filter selections and adopts the returned page', async () => {
  catalogCalls.length = 0;
  const { getSearchResults } = await import('../api/search.ts');

  const result = await getSearchResults({
    query: 'premium tea',
    offset: 24,
    limit: 12,
    browseId: 'tea-coffee-milk-drinks',
    filters: {
      sort: 'price_desc',
      bestseller: true,
      brand: 'Mountain Leaf',
      maxPrice: 12000,
    },
  });

  assert.deepEqual(catalogCalls, [{
    query: 'premium tea',
    options: {
      offset: 24,
      limit: 12,
      categoryId: 'tea-coffee-milk-drinks',
      sort: 'price_desc',
      brand: 'Mountain Leaf',
      maxPrice: 12000,
      bestseller: true,
    },
  }]);
  assert.deepEqual(result.items, [product]);
  assert.equal(result.total, 7);
  assert.equal(result.nextOffset, 36);
  assert.deepEqual(result.browse, [
    { value: null, label: 'All', count: 7 },
    { value: 'tea-coffee-milk-drinks', label: 'Tea, Coffee and Milk drinks', count: 3 },
  ]);
  assert.deepEqual(result.facets, {
    brands: [{ value: 'Mountain Leaf', label: 'Mountain Leaf', count: 3 }],
    priceCaps: [{ value: 12000, label: 'Up to ₹120' }],
  });
});
