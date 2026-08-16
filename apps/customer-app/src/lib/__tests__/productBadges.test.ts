import { describe, expect, test } from 'bun:test';
import type { Product, Variant } from '../../api/types';
import {
  BESTSELLER_MIN_COUNT,
  formatRatingCount,
  isBestseller,
  isChilled,
  productCardAccessibilityLabel,
} from '../productBadges';

const p = (over: Partial<Product>): Product => ({
  id: 'x',
  name: 'X',
  images: [],
  categoryId: 'c',
  subcategoryId: 's',
  etaMins: 15,
  isVeg: true,
  variants: [],
  ...over,
});

describe('badges', () => {
  test('bestseller keys off the rating-count bar', () => {
    expect(isBestseller(p({ rating: { value: 4.5, count: BESTSELLER_MIN_COUNT } }))).toBe(true);
    expect(isBestseller(p({ rating: { value: 4.9, count: BESTSELLER_MIN_COUNT - 1 } }))).toBe(false);
    expect(isBestseller(p({}))).toBe(false);
  });

  test('chilled keys off refrigerated subcategories', () => {
    expect(isChilled(p({ subcategoryId: 'cold-drinks-juices' }))).toBe(true);
    expect(isChilled(p({ subcategoryId: 'chips-namkeens' }))).toBe(false);
  });
});

describe('productCardAccessibilityLabel (F-063)', () => {
  const variant: Variant = {
    id: 'v1',
    label: '400 g',
    price: 42,
    mrp: 55,
    inStock: true,
    displayPrice: '₹42',
    displayOriginalPrice: '₹55',
    displayDiscount: '24% OFF',
    unitLabel: '₹10.5/100 g',
  };
  const bread = p({
    name: 'Bakeora Milk Bread',
    subcategoryId: 'dairy-bread-eggs',
    rating: { value: 4.5, count: 176 },
    variants: [variant],
  });

  test('reads as one sentence, with every money string exactly as displayed', () => {
    const label = productCardAccessibilityLabel(bread, variant);

    expect(label).toBe(
      'Bakeora Milk Bread, ₹42, original price ₹55, 24% OFF, ₹10.5/100 g, ' +
        'rated 4.5, 176 reviews, Chilled, Vegetarian'
    );
    // SYS-20: the card may only re-read what it displays. Nothing derived a total, a saving or a
    // per-unit figure, and no currency string was re-punctuated on the way through.
    expect(label).toContain(variant.unitLabel);
    expect(label).not.toMatch(/per 100|13\b|reduced/);
  });

  test('a sold-out card says so and drops the badges it no longer draws', () => {
    const label = productCardAccessibilityLabel({ ...bread, soldOut: true }, variant);

    expect(label).toStartWith('Bakeora Milk Bread, Sold out, ₹42');
    expect(label).not.toContain('Chilled');
  });

  test('omits any segment the card itself has nothing to show for', () => {
    expect(productCardAccessibilityLabel(p({ name: 'Plain', isVeg: false }))).toBe(
      'Plain, Non-vegetarian'
    );
  });
});

describe('formatRatingCount', () => {
  test('formats like the reference rating row', () => {
    expect(formatRatingCount(214)).toBe('214');
    expect(formatRatingCount(1700)).toBe('1.7k');
    expect(formatRatingCount(21_300)).toBe('21.3k');
    expect(formatRatingCount(213_000)).toBe('213k');
  });
});
