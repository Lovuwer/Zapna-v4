import productsFixture from '../api/fixtures/products.json';
import type { CartLine, Product } from '../api/types';

const soldOutProductIds = new Set(
  (productsFixture as Product[]).filter((product) => product.soldOut).map((product) => product.id)
);

export function isCartLinePayable(line: Pick<CartLine, 'productId'>): boolean {
  return !soldOutProductIds.has(line.productId);
}

export function payableCartLines(lines: CartLine[]): CartLine[] {
  return lines.filter(isCartLinePayable);
}
