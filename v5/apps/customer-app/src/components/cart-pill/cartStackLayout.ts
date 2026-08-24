const SCALES = [1, 0.92, 0.85] as const;

const BIASES = {
  1: [1],
  2: [0.531, 1],
  3: [0, 0.531, 1],
} as const;

export interface CartStackLayoutFrame {
  bias: number;
  scale: number;
  zIndex: number;
}

export function cartStackLayout(count: number): CartStackLayoutFrame[] {
  const normalizedCount = Number.isFinite(count) ? Math.trunc(count) : 0;
  const visible = Math.min(3, Math.max(0, normalizedCount));
  if (visible === 0) return [];

  const biases = BIASES[visible as 1 | 2 | 3];
  return biases.map((bias, index) => ({
    bias,
    scale: SCALES[index],
    zIndex: visible - index,
  }));
}

export function findDecrementIndex(
  items: readonly { productId: string; variantId: string }[],
  productId: string,
  variantId: string
): number {
  return items.findLastIndex(
    (item) => item.productId === productId && item.variantId === variantId
  );
}
