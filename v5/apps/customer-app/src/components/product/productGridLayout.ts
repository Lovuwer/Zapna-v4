import type { Product } from '../../api/types';
import { tokens } from '../../theme/tokens';

/** Group a product sequence into visual rows without changing its server-authored order. */
export function productGridRows(products: Product[], columns: number): Product[][] {
  const count = Math.max(1, columns);
  return products.reduce<Product[][]>((rows, product, index) => {
    const rowIndex = Math.floor(index / count);
    (rows[rowIndex] ??= []).push(product);
    return rows;
  }, []);
}

export function productGridCardWidth(width: number, columns: number) {
  const count = Math.max(1, columns);
  return (
    (width -
      tokens.space.plpRailGap -
      tokens.space.feedEdge -
      tokens.space.plpGridColumnGap * (count - 1)) /
    count
  );
}

export function productGridColumnOffset(columnIndex: number, columns: number) {
  const count = Math.max(1, columns);
  return (
    tokens.space.plpRailGap +
    (columnIndex *
      (tokens.space.plpGridColumnGap -
        tokens.space.plpRailGap -
        tokens.space.feedEdge)) /
      count
  );
}
