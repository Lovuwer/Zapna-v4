import type { CartMutation } from '../../store/cartMutation';
import type { CartSnapshotRow } from '../../lib/cartSnapshot';

export interface CartStackItem {
  key: string;
  productId: string;
  variantId: string;
  /** Carries the name, not an image: the thumb renders artwork, never photography (F-007). */
  name: string;
}

export interface CartPillSnapshotBase {
  /** Unit count from the desired lines — a count is not money. */
  itemCount: number;
  // The pill carries no amount of its own. Its copy is the server offer's nudge text, addressed
  // by the reconciled `cartId`, so there is nothing here for the device to format (cart.md C10).
}

export interface DerivedCartPillSnapshot extends CartPillSnapshotBase {
  lines: readonly CartSnapshotRow[];
  stackItems: readonly CartStackItem[];
  mutation?: CartMutation;
}

export type CartPillMode =
  | 'hidden'
  | 'firstEntering'
  | 'progressExpanded'
  | 'compact'
  | 'unlockCelebrating'
  | 'unlockHolding'
  | 'exiting';

export type CartPillSurfaceMode = 'expanded' | 'compact';
