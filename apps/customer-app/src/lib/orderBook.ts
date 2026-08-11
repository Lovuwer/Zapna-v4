// src/lib/orderBook.ts
import { STORE } from '../api/store';
import type { CartBill } from '../api/cart-contract';
import type { Address } from './addressBook';
import type { DeliverySlot } from './deliverySlots';

export type OrderStatus = 'placed' | 'delivered' | 'cancelled';

export interface OrderLine {
  productId: string;
  variantId: string;
  name: string;
  image: string;
  label: string;
  qty: number;
  /** Reconciled stock flags, retained when the server returned them. */
  outOfStock?: boolean;
  stockLimited?: boolean;
  /**
   * The server's line amount, stored as the display string it arrived as. An order keeps what
   * the bill said at placement; nothing re-derives or re-formats it later.
   */
  displayLineTotal?: string;
}

export interface Order {
  id: string;
  /** ISO timestamp the order was placed. */
  placedAt: string;
  status: OrderStatus;
  lines: OrderLine[];
  bill: CartBill;
  address: Address;
  deliverySlot: DeliverySlot;
  storeName: string;
  gstin?: string;
}

export interface OrderInput {
  lines: OrderLine[];
  bill: CartBill;
  address: Address;
  deliverySlot: DeliverySlot;
  placedAt: string;
  status?: OrderStatus;
  storeName?: string;
  gstin?: string;
}

/**
 * Build an immutable order record. `seq` yields a stable, human-readable id.
 * Snapshots the input so later cart mutations (the live `lines`/`bill` keep changing as
 * the user shops on) can never rewrite a placed order.
 */
export function createOrder(input: OrderInput, seq: number): Order {
  return {
    id: `order-${seq}`,
    placedAt: input.placedAt,
    status: input.status ?? 'placed',
    lines: input.lines.map((l) => ({ ...l })),
    // The bill's rows are copied too: a shallow spread would leave the placed order sharing an
    // array the next reconciliation replaces in place.
    bill: { ...input.bill, lines: input.bill.lines.map((line) => ({ ...line })) },
    address: { ...input.address },
    deliverySlot: { ...input.deliverySlot },
    storeName: input.storeName ?? STORE.name,
    gstin: input.gstin,
  };
}

/** Prepend so the history list is newest-first. */
export function insertOrder(list: Order[], order: Order): Order[] {
  return [order, ...list];
}
