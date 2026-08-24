import { expect, test } from 'bun:test';
import catalog from '../fixtures/products.json';
import homeEnvelope from '../fixtures/home-envelope.json';
import type { Product, Variant } from '../types';

function displayMoney(amount: number): string {
  return `₹${Number.isInteger(amount) ? amount : String(amount)}`;
}

function expectAuthoredDisplayStrings(variant: Variant): void {
  expect(variant.displayPrice).toBe(displayMoney(variant.price));
  expect(variant.displayPrice?.trim()).not.toBe('');

  if (variant.mrp > variant.price) {
    expect(variant.displayOriginalPrice).toBe(displayMoney(variant.mrp));
    expect(variant.displayDiscount).toBe(
      `${Math.round(((variant.mrp - variant.price) / variant.mrp) * 100)}% OFF`
    );
    return;
  }

  expect(variant.displayOriginalPrice).toBeUndefined();
  expect(variant.displayDiscount).toBeUndefined();
}

function collectEmbeddedProducts(value: unknown, products: Product[] = []): Product[] {
  if (Array.isArray(value)) {
    value.forEach((entry) => collectEmbeddedProducts(entry, products));
    return products;
  }
  if (value && typeof value === 'object') {
    const record = value as Record<string, unknown>;
    if (Array.isArray(record.variants)) {
      products.push(record as unknown as Product);
      return products;
    }
    Object.values(record).forEach((entry) => collectEmbeddedProducts(entry, products));
  }
  return products;
}

test('catalog preserves complete server-authored product-tile display strings', () => {
  for (const product of catalog) {
    for (const variant of product.variants) {
      expectAuthoredDisplayStrings(variant as Variant);
    }
  }
});

test('home fallback embeds display strings for every product variant', () => {
  const products = collectEmbeddedProducts(homeEnvelope);
  expect(products.length).toBeGreaterThan(0);

  for (const product of products) {
    for (const variant of product.variants) {
      expectAuthoredDisplayStrings(variant);
    }
  }
});
