import { describe, expect, test } from 'bun:test';
import { resolveGridTiles } from '../home';
import categoriesFixture from '../fixtures/categories.json';
import homeFixture from '../fixtures/home.json';
import type { Category, HomeFeed } from '../types';

const categories = categoriesFixture as Category[];
const home = homeFixture as HomeFeed;

describe('resolveGridTiles', () => {
  test('resolves a subcategory id to a tile carrying its parent category', () => {
    const [tile] = resolveGridTiles(categories, ['masalas']);
    expect(tile).toEqual({
      id: 'masalas',
      name: 'Masalas',
      image: 'https://assets.zapna.app/tiles/masalas.jpg',
      categoryId: 'grocery-kitchen',
      subcategoryId: 'masalas',
    });
  });

  test('resolves a top-level category id with an empty subcategoryId', () => {
    const [tile] = resolveGridTiles(categories, ['snacks-drinks']);
    expect(tile.categoryId).toBe('snacks-drinks');
    expect(tile.subcategoryId).toBe('');
  });

  test('preserves order and drops unknown ids', () => {
    const tiles = resolveGridTiles(categories, ['makeup', 'not-real', 'fashion']);
    expect(tiles.map((t) => t.id)).toEqual(['makeup', 'fashion']);
  });

  test('every home deptGrid section fills complete rows of 4 with no dropped ids', () => {
    const grids = home.rails.filter((s) => s.type === 'deptGrid');
    expect(grids.length).toBeGreaterThan(0);
    for (const section of grids) {
      if (section.type !== 'deptGrid') continue;
      const tiles = resolveGridTiles(categories, section.categoryIds);
      // Every id must resolve (no dropped tiles) and rows must be dense (multiple of 4).
      expect(tiles).toHaveLength(section.categoryIds.length);
      expect(tiles.length % 4).toBe(0);
    }
  });
});

describe('home feed mirrors footage blueprint (blueprint/home.md)', () => {
  const grids = home.rails.filter(
    (s): s is Extract<typeof s, { type: 'deptGrid' }> => s.type === 'deptGrid'
  );

  test('category grid section titles appear in footage order', () => {
    expect(grids.map((s) => s.title)).toEqual([
      'Fresh items',
      'Grocery & kitchen',
      'Snacks & drinks',
      'Beauty & wellness',
      'Household & lifestyle',
    ]);
  });

  test('grid tile membership matches the blueprint verbatim', () => {
    expect(grids.map((s) => s.categoryIds)).toEqual([
      ['fresh-vegetables', 'fresh-fruits', 'dairy-bread-eggs', 'meat-seafood'],
      ['atta-rice-dal', 'masalas', 'oils-ghee', 'cereals-breakfast'],
      [
        'cold-drinks-juices',
        'ice-creams-frozen-desserts',
        'chips-namkeens',
        'chocolates',
        'biscuits-cakes',
        'tea-coffee-milk-drinks',
        'sauces-spreads',
        'sweet-corner',
        'noodles-pasta-vermicelli',
        'frozen-food',
        'dry-fruits-seeds-mix',
        'paan-corner',
      ],
      [
        'bath-body',
        'hair-care',
        'skincare',
        'makeup',
        'feminine-hygiene',
        'sexual-wellness',
        'health-pharma',
        'baby-care',
      ],
      [
        'home-kitchen',
        'puja-store',
        'cleaners-repellents',
        'toys-stationery',
        'electronics-appliances',
        'fashion',
        'pet-supplies',
        'sports-fitness',
      ],
    ]);
  });

  test('product rails carry the footage rail titles', () => {
    const rails = home.rails.filter(
      (s): s is Extract<typeof s, { type: 'popularity' }> => s.type === 'popularity'
    );
    expect(rails.map((s) => s.title)).toEqual(['Most shopped near you', 'Trending near you']);
  });
});
