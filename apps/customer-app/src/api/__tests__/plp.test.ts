import { beforeAll, describe, expect, test } from 'bun:test';
import { __setLatencyForTests } from '../client';
import { getCategory, getCategoryProducts } from '../catalog';
import categoriesFixture from '../fixtures/categories.json';
import type { Category } from '../types';

const categories = categoriesFixture as Category[];

beforeAll(() => {
  __setLatencyForTests(0, 0);
});

// Post-Task-10, Home grid and Categories-tab tiles link to SUBCATEGORY ids: every
// one of the 36 tile ids must resolve to a renderable PLP payload (no dead links).
describe('PLP resolution: every subcategory id owns a PLP', () => {
  const allSubs = categories.flatMap((c) => c.subcategories);

  test('taxonomy still has the 36 tiles across 5 categories', () => {
    expect(categories).toHaveLength(5);
    expect(allSubs).toHaveLength(36);
  });

  for (const sub of allSubs) {
    test(`/category/${sub.id} resolves to a renderable PLP payload`, async () => {
      const plp = await getCategory(sub.id);
      expect(plp.name).toBe(sub.name);
      expect(plp.image.length).toBeGreaterThan(0);
      // A PLP always has a sidebar to render; the PLP itself is one of its entries.
      const sidebar = plp.sidebar ?? [];
      expect(sidebar.length).toBeGreaterThan(0);
      expect(sidebar.some((e) => e.id === sub.id)).toBe(true);
      // Its grid is that subcategory's products (Task 11 data), possibly empty.
      const products = await getCategoryProducts(sub.id);
      expect(Array.isArray(products)).toBe(true);
      for (const p of products) expect(p.subcategoryId).toBe(sub.id);
    });
  }

  test('parent category ids keep resolving (sidebar switching on the 5 roots)', async () => {
    for (const c of categories) {
      const cat = await getCategory(c.id);
      expect(cat.name).toBe(c.name);
      const products = await getCategoryProducts(c.id);
      for (const p of products) expect(p.categoryId).toBe(c.id);
    }
  });
});

// blueprint/plp.md §Sidebar entries — verbatim names + order ("nectr" is rebranded
// "necta" per ASSET-MANIFEST's binding brand map.
describe('PLP blueprint sidebars (plp.md verbatim)', () => {
  test('Fresh Vegetables PLP sidebar: 7 entries, category itself first, no "All"', async () => {
    const plp = await getCategory('fresh-vegetables');
    const sidebar = plp.sidebar ?? [];
    expect(sidebar.map((e) => e.name)).toEqual([
      'Fresh Vegetables',
      'Leafy and Seasonings',
      'Exotic Vegetables',
      'necta',
      'Certified Organics',
      'Frozen Vegetables',
      'Bouquet & Plants',
    ]);
    // First entry IS this PLP (selected by default) — never an "All" tile.
    expect(sidebar[0]!.id).toBe('fresh-vegetables');
    expect(sidebar.some((e) => /^all$/i.test(e.name))).toBe(false);
  });

  test('Frozen Food PLP sidebar: leads with "Veg Frozen Snacks" (the PLP itself)', async () => {
    const plp = await getCategory('frozen-food');
    const sidebar = plp.sidebar ?? [];
    expect(sidebar.map((e) => e.name)).toEqual([
      'Veg Frozen Snacks',
      'Non Veg Frozen Snacks',
      'Cold Cuts',
      'Kebabs',
      'Regional Favourites',
      'Seafood',
    ]);
    expect(sidebar[0]!.id).toBe('frozen-food');
  });

  test('blueprint-only sidebar entries (e.g. necta store) resolve as PLPs too', async () => {
    const plp = await getCategory('necta-store');
    expect(plp.name).toBe('necta');
    expect((plp.sidebar ?? []).map((e) => e.id)).toContain('necta-store');
    // No lineup fixture for these — an empty grid renders the empty state, not an error.
    const products = await getCategoryProducts('necta-store');
    expect(products).toEqual([]);
  });

  test('sidebar tile art uses distinct asset ids (blueprint §C tiles)', async () => {
    const plp = await getCategory('fresh-vegetables');
    const images = (plp.sidebar ?? []).map((e) => e.image);
    expect(images.some((src) => src.includes('leafy-seasonings'))).toBe(true);
    expect(images.some((src) => src.includes('bouquet-plants'))).toBe(true);
  });
});
