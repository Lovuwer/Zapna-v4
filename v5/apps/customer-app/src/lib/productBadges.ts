// src/lib/productBadges.ts
// Corner-badge derivation for product cards. The reference app serves these from the
// backend; we derive them deterministically from catalog data.

import type { Product, Variant } from '../api/types';

export type CornerBadgeVariant = 'bestseller' | 'chilled';

/** Rating-count bar for the BESTSELLER pill (top ~14% of the baked catalog). */
export const BESTSELLER_MIN_COUNT = 15000;

/** Taxonomy nodes whose items ship refrigerated — they carry the CHILLED tag. */
const CHILLED_TAXONOMY_IDS = new Set([
  'cold-drinks-juices',
  'ice-creams-frozen-desserts',
  'dairy-bread-eggs',
  'frozen-food',
  'meat-seafood',
]);

export function isBestseller(product: Product): boolean {
  return (product.rating?.count ?? 0) >= BESTSELLER_MIN_COUNT;
}

export function isChilled(product: Product): boolean {
  return CHILLED_TAXONOMY_IDS.has(product.subcategoryId ?? product.categoryId);
}

/** ~"12.3k" formatting for rating counts, as in the reference rating row. */
export function formatRatingCount(count: number): string {
  if (count < 1000) return String(count);
  const k = count / 1000;
  return `${k >= 100 ? Math.round(k) : Math.round(k * 10) / 10}k`;
}

/**
 * F-063 — the one sentence a product card announces, in place of the thirteen fragments Android
 * used to concatenate out of its children ("name, blank, CHILLED, 1, blank, 4.5, (176), name,
 * ₹42, ₹55, 24% OFF, ₹10.5/100 g" — the name twice, two empty badge slots, and two prices with
 * nothing to tell them apart).
 *
 * SYS-20 holds: every money segment is the server's own display string, passed through
 * character-for-character. Nothing here computes, sums, converts or re-formats a price — the only
 * additions are the connective words that say which rendered string is which. `unitLabel` in
 * particular ships exactly as drawn ("₹10.5/100 g"), not respoken as "per".
 *
 * The struck-through figure is announced as "original price", the name of the field it comes from.
 * The report proposed "reduced from", which asserts a relationship between two numbers that this
 * function is not allowed to work out.
 */
export function productCardAccessibilityLabel(product: Product, variant?: Variant): string {
  const soldOut = Boolean(product.soldOut);
  return [
    product.name,
    // The stamp the card draws over the artwork, and the reason no price is actionable.
    soldOut ? 'Sold out' : null,
    variant?.displayPrice,
    variant?.displayOriginalPrice ? `original price ${variant.displayOriginalPrice}` : null,
    variant?.displayDiscount,
    variant?.unitLabel,
    product.rating
      ? `rated ${product.rating.value.toFixed(1)}, ${formatRatingCount(product.rating.count)} reviews`
      : null,
    // Corner badges are suppressed on a sold-out card, so they are not announced on one either.
    !soldOut && isBestseller(product) ? 'Bestseller' : null,
    !soldOut && isChilled(product) ? 'Chilled' : null,
    product.isVeg === undefined
      ? null
      : product.isVeg
        ? 'Vegetarian'
        : 'Non-vegetarian',
  ]
    .filter((part): part is string => Boolean(part))
    .join(', ');
}
