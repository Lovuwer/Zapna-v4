import { afterEach, beforeAll, describe, expect, test } from 'bun:test';
import { ApiError, __setLatencyForTests, setFailureMode } from '../client';
import { getCategories, getCategory, getCategoryProducts, getProduct, getProductsByIds } from '../catalog';
import { getLanding } from '../landing';
import { useSession } from '../../store/session';

beforeAll(() => {
  __setLatencyForTests(0, 0);
});

afterEach(() => {
  setFailureMode(false);
});

describe('catalog: categories', () => {
  test('getCategories returns all 5 categories', async () => {
    const categories = await getCategories();
    expect(categories.map((c) => c.id).sort()).toEqual([
      'beauty-wellness',
      'fresh-items',
      'grocery-kitchen',
      'household-lifestyle',
      'snacks-drinks',
    ]);
  });

  test('getCategory returns the matching category', async () => {
    const category = await getCategory('fresh-items');
    expect(category.name).toBe('Fresh items');
  });

  test('getCategory rejects not_found for an unknown id', async () => {
    await expect(getCategory('nope')).rejects.toMatchObject({ code: 'not_found' });
  });
});

describe('catalog: getCategoryProducts', () => {
  test('filters by categoryId only', async () => {
    const products = await getCategoryProducts('grocery-kitchen');
    expect(products.map((p) => p.id).sort()).toEqual([
      'basmati-rice',
      'besan',
      'chana-dal',
      'moong-dal',
      'ragi-flour',
      'rajma',
      'sona-masuri-rice',
      'suji',
      'toor-dal',
      'whole-wheat-atta',
    ]);
  });

  test('filters by subcategoryId when provided', async () => {
    const products = await getCategoryProducts('beauty-wellness', { subcategoryId: 'hair-care' });
    expect(products.map((p) => p.id).sort()).toEqual(['hair-oil', 'shampoo']);
  });

  test('returns [] for an unknown categoryId', async () => {
    const products = await getCategoryProducts('nope-category');
    expect(products).toEqual([]);
  });

  test('sort price_asc orders by variants[0].price ascending', async () => {
    const products = await getCategoryProducts('snacks-drinks', { subcategoryId: 'sweet-corner', sort: 'price_asc' });
    // elaichi-soan-papdi: 89, gulab-jamun-tin: 129, kaju-katli-box: 225
    expect(products.map((p) => p.id)).toEqual(['elaichi-soan-papdi', 'gulab-jamun-tin', 'kaju-katli-box']);
  });

  test('sort price_desc orders by variants[0].price descending', async () => {
    const products = await getCategoryProducts('snacks-drinks', { subcategoryId: 'sweet-corner', sort: 'price_desc' });
    expect(products.map((p) => p.id)).toEqual(['kaju-katli-box', 'gulab-jamun-tin', 'elaichi-soan-papdi']);
  });

  test('sort discount orders by (mrp-price)/mrp of variants[0] descending', async () => {
    const products = await getCategoryProducts('snacks-drinks', { subcategoryId: 'biscuits-cakes', sort: 'discount' });
    // discounts: tutti-fruit-cake 0.292 > choco-cream-biscuits 0.220 > little-hearts-biscuits 0.200
    // > morning-glucose-biscuits 0.184 (price_asc would give a different order, so the wrong
    // sort key cannot pass this by accident)
    expect(products.map((p) => p.id)).toEqual([
      'tutti-fruit-cake',
      'choco-cream-biscuits',
      'little-hearts-biscuits',
      'morning-glucose-biscuits',
    ]);
  });
});

describe('catalog: getProduct / getProductsByIds', () => {
  test('getProduct returns the matching product', async () => {
    const product = await getProduct('ginger');
    expect(product.name).toBe('Fresh Ginger');
  });

  test('getProduct rejects not_found for an unknown id', async () => {
    await expect(getProduct('nope')).rejects.toMatchObject({ code: 'not_found' });
  });

  test('getProductsByIds preserves input order and skips unknown ids', async () => {
    const products = await getProductsByIds(['eggs', 'does-not-exist', 'ginger']);
    expect(products.map((p) => p.id)).toEqual(['eggs', 'ginger']);
  });
});

describe('home', () => {
  // Force offline rather than relying on no control plane listening — a dev machine usually
  // has one running, and this would then assert against live data.
  test('getLanding fails closed without a last-good envelope when offline', async () => {
    const realFetch = globalThis.fetch;
    useSession.setState({ lastFeeds: {} });
    globalThis.fetch = (() => {
      throw new Error('offline');
    }) as unknown as typeof fetch;
    try {
      await expect(getLanding('all')).rejects.toMatchObject({
        kind: 'transport',
      });
    } finally {
      globalThis.fetch = realFetch;
    }
  });
});

describe('client: failure mode', () => {
  test('setFailureMode(true) makes calls reject with ApiError(unserviceable)', async () => {
    setFailureMode(true);
    await expect(getCategories()).rejects.toBeInstanceOf(ApiError);
    await expect(getCategories()).rejects.toMatchObject({ code: 'unserviceable' });
    setFailureMode(false);
    await expect(getCategories()).resolves.toBeDefined();
  });
});

describe('client: clone isolation', () => {
  test('mutating a returned product does not affect the next call', async () => {
    const first = await getProduct('ginger');
    first.name = 'MUTATED';
    first.variants[0]!.price = -1;
    const second = await getProduct('ginger');
    expect(second.name).toBe('Fresh Ginger');
    expect(second.variants[0]!.price).toBe(57);
  });

  test('mutating a returned categories array does not affect the next call', async () => {
    const first = await getCategories();
    first.pop();
    first[0]!.name = 'MUTATED';
    const second = await getCategories();
    expect(second).toHaveLength(5);
    expect(second.find((c) => c.id === 'fresh-items')!.name).toBe('Fresh items');
  });
});
