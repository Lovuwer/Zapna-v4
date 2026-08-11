export type CartMutationInput =
  | {
      type: 'increment';
      productId: string;
      variantId: string;
      image: string;
      lineId?: string;
    }
  | {
      type: 'decrement';
      productId: string;
      variantId: string;
      lineId?: string;
    };

export type CartMutation = CartMutationInput & { id: number };

export function nextCartMutation<T extends CartMutationInput>(
  previous: CartMutation | undefined,
  input: T
): T & { id: number } {
  return { ...input, id: (previous?.id ?? 0) + 1 };
}
