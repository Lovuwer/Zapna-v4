import { expect, test } from 'bun:test';
import products from '../fixtures/products.json';
import categories from '../fixtures/categories.json';
import home from '../fixtures/home.json';
import type { Product, Category, HomeFeed } from '../types';

const P = products as Product[];
const C = categories as Category[];
const H = home as HomeFeed;

/** Known captured marks: a targeted tripwire for regressions and code review. */
export const REAL_BRAND_MARKS = [
  'Amul', 'Britannia', 'Coca-Cola', 'Colgate', "Lay's", 'Parle', 'Oreo', 'Cadbury', 'Dabur',
  'Himalaya', 'Oral-B', 'Mother Dairy', 'Lizol', 'Whisper', 'Harpic', 'Vim', 'Nivea', 'Santoor',
  'Scotch-Brite', "Haldiram's", "Kwality Wall's", 'Tata Sampann', 'MTR', 'Milky Mist', 'Havmor',
  'Fiama', 'Modern', 'McCain', 'HyFun', 'ITC Master Chef', 'Prasuma', 'Godrej Yummiez', 'Nestle a+',
  'Aashirvaad', 'India Gate', 'Daawat', 'Clinic Plus', '24 Mantra Organic', 'Eggoz', 'Presto', 'Navya Farms',
] as const;

/** Every non-empty fixture brand must be one we coined; unknown values fail closed. */
export const INVENTED_BRANDS = [
  'Bakeora', 'Bathora', 'Biskora', 'Cacaoora', 'Chillora', 'Cleanora', 'Comforta', 'Crispello',
  'Crispora', 'Crumbora', 'Dairora', 'Earthora', 'Eggora', 'Farmly', 'Fizzora', 'Frostora', 'Glowora',
  'Grainora', 'Herbora', 'Nutri Eggs', 'Pulseora', 'Ricora', 'Scrubora', 'Silkora', 'Smilemint',
  'Snackora', 'Steamora', 'Suvida', 'Tidyora',
] as const;

const realBrandPattern = new RegExp(REAL_BRAND_MARKS.map((mark) => mark.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|'), 'i');

function productText(product: Product): string[] {
  return [
    product.id, product.name, product.brand, product.tagline, product.seller?.name, product.returnsPolicy,
    ...product.highlights?.flatMap((highlight) => [highlight.label, highlight.value]) ?? [],
    ...product.keyFeatures ?? [],
    ...product.variants.flatMap((variant) => [variant.id, variant.label, variant.displayPrice, variant.displayOriginalPrice, variant.displayDiscount, variant.unitLabel]) ?? [],
  ].filter((value): value is string => typeof value === 'string');
}

export function assertDeBrandedCatalog(catalog: Product[]): void {
  for (const product of catalog) {
    for (const value of productText(product)) expect(value).not.toMatch(realBrandPattern);
    if (product.brand) expect(INVENTED_BRANDS as readonly string[]).toContain(product.brand);
  }
}

test('every product references a real category and subcategory', () => {
  for (const p of P) {
    const cat = C.find((c) => c.id === p.categoryId);
    expect(cat).toBeDefined();
    expect(cat!.subcategories.some((s) => s.id === p.subcategoryId)).toBe(true);
  }
});
test('every variant is priced below MRP and has a label', () => {
  for (const p of P) for (const v of p.variants) {
    expect(v.price).toBeLessThanOrEqual(v.mrp);
    expect(v.label.length).toBeGreaterThan(0);
  }
});
test('every product carries an isVeg boolean', () => {
  for (const p of P) {
    expect(typeof p.isVeg).toBe('boolean');
  }
});
test('optional PDP fields, when present, are well-formed', () => {
  for (const p of P) {
    if (p.rating) {
      expect(p.rating.value).toBeGreaterThan(0);
      expect(p.rating.value).toBeLessThanOrEqual(5);
      expect(p.rating.count).toBeGreaterThanOrEqual(0);
    }
    if (p.seller) {
      expect(p.seller.name.length).toBeGreaterThan(0);
      expect(p.seller.fssai).toMatch(/^\d{14}$/);
    }
  }
});
test('home feed references only existing ids', () => {
  for (const s of H.rails) {
    if (s.type === 'popularity') for (const id of s.productIds) expect(P.some((p) => p.id === id)).toBe(true);
    // Home grids may reference a top-level category or any subcategory (W3-2 density).
    if (s.type === 'deptGrid')
      for (const id of s.categoryIds)
        expect(
          C.some((c) => c.id === id || c.subcategories.some((sub) => sub.id === id))
        ).toBe(true);
  }
});

// blueprint/plp.md — PLP first-visible lineups, transcribed verbatim from footage
// (real brands substituted per docs/blueprint/ASSET-MANIFEST.md's brand map).
test('Fresh Vegetables PLP first-visible lineup matches blueprint order, names, prices', () => {
  const freshVeg = P.filter((p) => p.categoryId === 'fresh-items' && p.subcategoryId === 'fresh-vegetables');
  const firstFour = freshVeg.slice(0, 4);
  expect(firstFour.map((p) => p.name)).toEqual(['Fresh Ginger', 'Ooty Carrot', 'Red Amaranthus', 'Green Amaranthus']);
  expect(firstFour.map((p) => [p.variants[0]!.price, p.variants[0]!.mrp])).toEqual([
    [57, 71],
    [39, 49],
    [22, 28],
    [19, 24],
  ]);
});

test('Frozen Food ("Veg Frozen Snacks") PLP lineup matches blueprint verbatim (rebranded), in order', () => {
  const frozen = P.filter((p) => p.categoryId === 'snacks-drinks' && p.subcategoryId === 'frozen-food');
  expect(frozen.map((p) => p.name)).toEqual([
    'Frostora French Fries',
    'Suvida Mini Punjabi Samosa (No Palm Oil) | Ready To Cook',
    'Crispello Chilli Cheesy Nuggets',
    'Crispello French Fries',
    'Suvida Lebanese Falafel (No Palm Oil & No Added Preservatives)',
    'Crispello Cheese Pizza Mini Samosa',
    'Chefkraft Chilli Garlic Potato Shots Nuggets, 52 Pieces',
    'Steamora Classic Darjeeling Veg Momos, Fresh Veggies | No Preservatives',
  ]);
  expect(frozen.map((p) => [p.variants[0]!.price, p.variants[0]!.mrp])).toEqual([
    [106, 125],
    [109, 149],
    [132, 165],
    [223, 223],
    [109, 150],
    [119, 155],
    [109, 140],
    [243, 270],
  ]);
});

test('the entire catalog contains only invented brands and no captured marks in product text', () => {
  assertDeBrandedCatalog(P);
});

test('a real mark in brand alone fails the catalog guard', () => {
  expect(() => assertDeBrandedCatalog([{ ...P[0]!, name: 'Clean product name', brand: 'McCain' }])).toThrow();
});

test('home rails carry the blueprint-named items (blueprint/home.md rails 10 & 17)', () => {
  const rails = H.rails.filter((s): s is Extract<HomeFeed['rails'][number], { type: 'popularity' }> => s.type === 'popularity');
  const mostShopped = rails.find((r) => r.title === 'Most shopped near you')!;
  const trending = rails.find((r) => r.title === 'Trending near you')!;
  expect(mostShopped.productIds.slice(0, 3)).toEqual(['milk-bread', 'coriander-leaves', 'little-hearts-biscuits']);
  expect(trending.productIds.slice(0, 3)).toEqual(['green-chilli', 'cowpea-beans', 'slim-curd']);
});
