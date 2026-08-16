import { describe, expect, test } from 'bun:test';
import type { Product } from '../../api/types';
import { buildSuggestions, splitByQuery } from '../searchSuggestions';

const product = (id: string, name: string, brand?: string): Product => ({
  id,
  name,
  images: [`${id}.webp`],
  categoryId: 'c',
  subcategoryId: 's',
  etaMins: 15,
  isVeg: true,
  brand,
  variants: [],
});

const CATALOG: Product[] = [
  product('p1', 'Necta Orange Juice 1L', 'Necta'),
  product('p2', 'Necta Mango Nectar', 'Necta'),
  product('p3', 'Necta Apple Juice', 'Necta'),
  product('p4', 'Orange Marmalade', 'Morrow'),
  product('p5', 'Fresh Oranges', undefined),
];

describe('splitByQuery', () => {
  test('the typed part is regular, the completion bold', () => {
    expect(splitByQuery('Necta Zero', 'necta')).toEqual([
      { text: 'Necta', bold: false },
      { text: ' Zero', bold: true },
    ]);
  });

  test('a leading completion is bold before the match', () => {
    expect(splitByQuery('Kerala Snacks', 'snacks')).toEqual([
      { text: 'Kerala ', bold: true },
      { text: 'Snacks', bold: false },
    ]);
  });

  test('no match renders fully bold; empty query fully regular', () => {
    expect(splitByQuery('Frozen Treats', 'zzz')).toEqual([{ text: 'Frozen Treats', bold: true }]);
    expect(splitByQuery('Frozen Treats', '  ')).toEqual([{ text: 'Frozen Treats', bold: false }]);
  });
});

describe('buildSuggestions', () => {
  test('brand prefix match creates a parent with indented children', () => {
    const { primary } = buildSuggestions('nec', CATALOG);
    expect(primary[0].kind).toBe('brand');
    expect(primary[0].term).toBe('Necta');
    expect(primary[0].children?.map((c) => c.term)).toEqual([
      'Necta Orange Juice 1L',
      'Necta Mango Nectar',
      'Necta Apple Juice',
    ]);
  });

  test('collections and non-brand products fill the flat rows', () => {
    const { primary } = buildSuggestions('orange', CATALOG, [
      { id: 'fresh-fruits', name: 'Orange Season Picks' },
      { id: 'juices', name: 'Orange Juices' },
    ]);
    expect(primary.map((s) => s.kind)).toEqual(['collection', 'collection', 'product', 'product']);
    expect(primary[0].term).toBe('Orange Season Picks');
    // Only the FIRST collection is the promoted trending row.
    expect(primary[0].trending).toBe(true);
    expect(primary[1].trending).toBe(false);
    // Necta Orange Juice matched by name — brand block only forms on brand-prefix queries.
    expect(primary.map((s) => s.term)).toContain('Necta Orange Juice 1L');
  });

  test('overflow beyond four rows lands in MORE SUGGESTIONS', () => {
    const many = [
      ...CATALOG,
      product('p6', 'Orange Soda', 'Fizzr'),
      product('p7', 'Orange Cookies', 'Bakewell'),
      product('p8', 'Orange Peel Tea', 'Chaya'),
    ];
    const { primary, more } = buildSuggestions('orange', many);
    expect(primary).toHaveLength(4);
    expect(more.length).toBeGreaterThan(0);
  });

  test('unbranded matches are not mistaken for children of a missing brand', () => {
    const { primary } = buildSuggestions('fresh', CATALOG);

    expect(primary.some((suggestion) => suggestion.productId === 'p5')).toBe(true);
  });

  test('empty query yields nothing', () => {
    expect(buildSuggestions('  ', CATALOG)).toEqual({ primary: [], more: [] });
  });
});
