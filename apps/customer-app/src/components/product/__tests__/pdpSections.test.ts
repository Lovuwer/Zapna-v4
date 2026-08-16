import { describe, expect, test } from 'bun:test';
import { pdpSections } from '../pdpSections';
import type { Product } from '../../../api/types';

const base: Product = {
  id: 'x', name: 'X', images: [], categoryId: 'c', subcategoryId: 's',
  etaMins: 0, isVeg: true, variants: [],
};

describe('pdpSections', () => {
  test('bare product → every flag false', () => {
    expect(pdpSections(base)).toEqual({
      hasRating: false, hasTagline: false, hasHighlights: false,
      hasKeyFeatures: false, hasReturns: false, hasSeller: false, hasAnyDetails: false,
    });
  });

  test('rating with zero count does not count', () => {
    expect(pdpSections({ ...base, rating: { value: 4, count: 0 } }).hasRating).toBe(false);
    expect(pdpSections({ ...base, rating: { value: 4, count: 3 } }).hasRating).toBe(true);
  });

  test('blank strings do not count as present', () => {
    const f = pdpSections({ ...base, tagline: '  ', returnsPolicy: '', seller: { name: ' ', fssai: '1' } });
    expect(f.hasTagline).toBe(false);
    expect(f.hasReturns).toBe(false);
    expect(f.hasSeller).toBe(false);
  });

  test('highlights or keyFeatures drive hasAnyDetails', () => {
    expect(pdpSections({ ...base, highlights: [{ label: 'a', value: 'b' }] }).hasAnyDetails).toBe(true);
    expect(pdpSections({ ...base, keyFeatures: ['x'] }).hasAnyDetails).toBe(true);
    expect(pdpSections({ ...base, returnsPolicy: 'r' }).hasAnyDetails).toBe(false);
  });
});
