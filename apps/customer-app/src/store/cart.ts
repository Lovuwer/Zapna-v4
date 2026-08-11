import { create } from 'zustand';

import type { CartSnapshot } from '../api/cart-contract';
import type { CartLine, Product, Variant } from '../api/types';
import type { DeliverySlot } from '../lib/deliverySlots';
import {
  nextCartMutation,
  type CartMutation,
} from './cartMutation';

export interface CartStore {
  /** Local desired-list intent. React Query owns every authoritative server snapshot. */
  lines: CartLine[];
  mutation?: CartMutation;
  slot: DeliverySlot | undefined;
  gstin?: string;
  /** Bumped by every local intent mutation. */
  generation: number;
  add(product: Product, variant: Variant): void;
  increment(productId: string, variantId: string, lineId?: string): void;
  decrement(productId: string, variantId: string, lineId?: string): void;
  removeLine(productId: string, variantId: string, lineId: string): void;
  /**
   * Adopts the complete reconciled server list only when it still answers the supplied
   * generation. This normalizes opaque line/store identities without storing the snapshot.
   */
  adoptReconciledSnapshot(snapshot: CartSnapshot, generation: number): void;
  clear(): void;
  setSlot(slot: DeliverySlot | undefined): void;
  setGstin(gstin?: string): void;
  qtyOf(productId: string, variantId?: string): number;
}

export function desiredLinesFromSnapshot(snapshot: CartSnapshot): CartLine[] {
  return snapshot.shipments.flatMap((shipment) =>
    shipment.lines.flatMap((line) =>
      line.reconciledQuantity > 0
        ? [
            {
              lineId: line.lineId,
              shipmentId: line.shipmentId,
              ...(line.storeId === undefined ? {} : { storeId: line.storeId }),
              productId: line.productId,
              variantId: line.variantId ?? '',
              name: line.displayName,
              image: line.imageRef ?? '',
              label: line.displayVariant ?? '',
              qty: line.reconciledQuantity,
            },
          ]
        : []
    )
  );
}

function desiredLineForMutation(
  lines: readonly CartLine[],
  productId: string,
  variantId: string,
  lineId: string | undefined
): CartLine | undefined {
  if (lineId !== undefined) {
    return lines.find((line) => line.lineId === lineId);
  }
  const matches = lines.filter(
    (line) =>
      line.productId === productId && line.variantId === variantId
  );
  // Product surfaces omit an opaque line id. They may address a unique matching line, but
  // ambiguous split-shipment duplicates must be changed from their exact Cart row instead.
  return matches.length === 1 ? matches[0] : undefined;
}

export const useCart = create<CartStore>((set, get) => ({
  lines: [],
  mutation: undefined,
  slot: undefined,
  gstin: undefined,
  generation: 0,

  add(product, variant) {
    const { lines, mutation, generation } = get();
    const matches = lines.filter(
      (line) =>
        line.productId === product.id &&
        line.variantId === variant.id
    );
    // Product surfaces do not know which shipment an opaque duplicate belongs to.
    // Refuse the ambiguous mutation; an exact Cart row can still mutate by lineId.
    if (matches.length > 1) return;
    const existing = matches[0];
    const nextLines = existing
      ? lines.map((line) =>
          line === existing ? { ...line, qty: line.qty + 1 } : line
        )
      : [
          ...lines,
          {
            productId: product.id,
            variantId: variant.id,
            name: product.name,
            image: product.images[0] ?? '',
            label: variant.label,
            qty: 1,
          },
        ];

    set({
      lines: nextLines,
      generation: generation + 1,
      mutation: nextCartMutation(mutation, {
        type: 'increment',
        productId: product.id,
        variantId: variant.id,
        image: product.images[0] ?? '',
      }),
    });
  },

  increment(productId, variantId, lineId) {
    const { lines, mutation, generation } = get();
    const existing = desiredLineForMutation(
      lines,
      productId,
      variantId,
      lineId
    );
    if (!existing) return;

    set({
      lines: lines.map((line) =>
        line === existing ? { ...line, qty: line.qty + 1 } : line
      ),
      generation: generation + 1,
      mutation: nextCartMutation(mutation, {
        type: 'increment',
        productId,
        variantId,
        image: existing.image,
        ...(existing.lineId === undefined ? {} : { lineId: existing.lineId }),
      }),
    });
  },

  decrement(productId, variantId, lineId) {
    const { lines, mutation, generation } = get();
    const existing = desiredLineForMutation(
      lines,
      productId,
      variantId,
      lineId
    );
    if (!existing) return;

    set({
      lines:
        existing.qty <= 1
          ? lines.filter((line) => line !== existing)
          : lines.map((line) =>
              line === existing ? { ...line, qty: line.qty - 1 } : line
            ),
      generation: generation + 1,
      mutation: nextCartMutation(mutation, {
        type: 'decrement',
        productId,
        variantId,
        ...(existing.lineId === undefined ? {} : { lineId: existing.lineId }),
      }),
    });
  },

  removeLine(productId, variantId, lineId) {
    const { lines, mutation, generation } = get();
    const existing = lines.find((line) => line.lineId === lineId);
    if (!existing) return;

    set({
      lines: lines.filter((line) => line !== existing),
      generation: generation + 1,
      mutation: nextCartMutation(mutation, {
        type: 'decrement',
        productId,
        variantId,
        lineId,
      }),
    });
  },

  adoptReconciledSnapshot(snapshot, generation) {
    if (get().generation !== generation) return;
    set({ lines: desiredLinesFromSnapshot(snapshot) });
  },

  clear() {
    set({
      lines: [],
      mutation: undefined,
      slot: undefined,
      gstin: undefined,
      generation: get().generation + 1,
    });
  },

  setSlot: (slot) => set({ slot }),
  setGstin: (gstin) => set({ gstin }),

  qtyOf(productId, variantId) {
    return get()
      .lines.filter(
        (line) =>
          line.productId === productId &&
          (variantId === undefined || line.variantId === variantId)
      )
      .reduce((sum, line) => sum + line.qty, 0);
  },
}));

/** A unit count for first-load checkout messaging; rows and the pill use the snapshot count. */
export const cartItemCount = (lines: readonly CartLine[]): number =>
  lines.reduce((sum, line) => sum + line.qty, 0);
