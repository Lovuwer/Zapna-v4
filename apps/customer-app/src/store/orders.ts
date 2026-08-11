// src/store/orders.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { persistStorage } from './persist';
import { getOrderSeed } from '../api/orders';
import { createOrder, insertOrder, type Order, type OrderInput } from '../lib/orderBook';
import { journeyEndsAt } from '../lib/orderTracking';

export interface OrderStore {
  orders: Order[];
  /** Sequence counter for stable order ids. */
  nextSeq: number;
  place(input: OrderInput): Order;
  byId(id: string): Order | undefined;
  clear(): void;
  /**
   * Replaces the book with the server's order history. The counterpart of
   * `useAddresses.hydrateSeed()`, and a replace for the same reason: it is the server's list, not
   * a merge target. Resolves either way — an unreachable control plane leaves whatever is
   * persisted rather than emptying the three surfaces that read this store.
   */
  hydrateSeed(): Promise<void>;
  /**
   * Marks every order whose journey has finished as `delivered`. No-op when nothing has.
   *
   * `/order/[id]` derives its stage from elapsed time and the account list renders the stored
   * `status`; without this the two disagree from the moment a journey ends. Advancing the record
   * is what keeps `accountView.ts` §3.7's "render `order.status`, not an elapsed-time guess" true
   * rather than making it a second, competing derivation.
   */
  settleElapsed(now?: number): void;
}

export const useOrders = create<OrderStore>()(
  persist(
    (set, get) => ({
      orders: [],
      nextSeq: 1,
      place: (input) => {
        const { orders, nextSeq } = get();
        const order = createOrder(input, nextSeq);
        set({ orders: insertOrder(orders, order), nextSeq: nextSeq + 1 });
        return order;
      },
      byId: (id) => get().orders.find((o) => o.id === id),
      clear: () => set({ orders: [], nextSeq: 1 }),
      hydrateSeed: async () => {
        try {
          const orders = await getOrderSeed();
          // The seed's ids are the same `order-N` sequence `createOrder` mints, so `nextSeq` has to
          // clear them or a later placement would collide with a seeded order and `byId` would
          // resolve the wrong one.
          set({ orders, nextSeq: orders.length + 1 });
        } catch {
          // Deliberately silent and deliberately non-destructive. The control plane being down is
          // already visible on every other surface; wiping the history on top of that would turn a
          // transport blip into "your orders are gone".
        }
      },
      settleElapsed: (now = Date.now()) => {
        const { orders } = get();
        const settled = orders.map((order) => {
          const end = journeyEndsAt(order);
          return end !== null && !Number.isNaN(end) && now >= end
            ? { ...order, status: 'delivered' as const }
            : order;
        });
        // Same array identity when nothing moved, so subscribers do not re-render on every tick.
        if (settled.some((order, i) => order !== orders[i])) set({ orders: settled });
      },
    }),
    {
      name: 'zapna-orders',
      storage: persistStorage,
      // v1 moved order bills from numeric amounts to server display strings. A v0 record holds
      // numbers this build has no authority to format, so it is dropped rather than rendered
      // through device arithmetic (SYS-20). Nothing else can migrate it: the strings it would
      // need were never stored.
      version: 1,
      migrate: (persisted, version) =>
        version >= 1 ? (persisted as OrderStore) : { orders: [], nextSeq: 1 },
    }
  )
);
