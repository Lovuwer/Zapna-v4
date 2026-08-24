import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { resolveSearchResults } from '../../../../server/search';

/**
 * SYS-20: price-filter labels are server display authority. The device echoes an opaque `value`
 * back as a filter token and renders `label` verbatim — it never wraps a number in `₹`.
 */
describe('search price facets are server-authored', () => {
  const page = resolveSearchResults({ query: 'milk' });

  test('every price facet ships its own display label', () => {
    expect(page.facets.priceCaps.length).toBeGreaterThan(0);
    for (const cap of page.facets.priceCaps) {
      expect(cap.label.length).toBeGreaterThan(0);
      expect(cap.label).toContain('₹');
      expect(Number.isFinite(cap.value)).toBe(true);
    }
  });

  test('the pill renderer composes no currency string of its own', () => {
    const source = readFileSync(join(import.meta.dir, '../SearchFilterPills.tsx'), 'utf8');
    // A template literal that interpolates into a ₹ string is the exact breach this replaced.
    expect(source).not.toMatch(/₹\$\{/);
    expect(source).toContain('label={cap.label}');
  });

  test('the search screen manufactures no price caps when the server sends none', () => {
    const source = readFileSync(join(import.meta.dir, '../../../../app/search.tsx'), 'utf8');
    expect(source).toContain('resultPage?.facets.priceCaps ?? []');
  });
});
