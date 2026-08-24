import type { CartBill, CartSnapshot } from '../api/cart-contract';

/**
 * The fail-closed bill projection. React Query supplies the authoritative snapshot and the
 * desired-list identity it confirms; Zustand contributes no server response state.
 */
export type CartBillState =
  | { kind: 'pending' }
  | { kind: 'unavailable' }
  | { kind: 'ready'; bill: CartBill; cart: CartSnapshot };

export interface CartBillStateInput {
  snapshot: CartSnapshot | undefined;
  currentFingerprint: string;
  confirmedFingerprint: string | undefined;
  syncing: boolean;
  syncFailed: boolean;
}

export function cartBillState({
  snapshot,
  currentFingerprint,
  confirmedFingerprint,
  syncing,
  syncFailed,
}: CartBillStateInput): CartBillState {
  if (syncing) return { kind: 'pending' };
  if (syncFailed) return { kind: 'unavailable' };
  if (
    snapshot === undefined ||
    confirmedFingerprint === undefined ||
    confirmedFingerprint !== currentFingerprint
  ) {
    return { kind: 'pending' };
  }
  return { kind: 'ready', bill: snapshot.bill, cart: snapshot };
}
