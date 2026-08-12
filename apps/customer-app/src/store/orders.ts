import { create } from 'zustand';

import { listCustomerOrders } from '../api/orders';
import type { Order } from '../lib/orderBook';

export type OrderLoadState = 'idle' | 'loading' | 'ready' | 'error';

export interface OrderStore {
  orders: Order[];
  loadState: OrderLoadState;
  byId(id: string): Order | undefined;
  refresh(): Promise<void>;
  clear(): void;
}

let refreshGeneration = 0;

/**
 * Session-memory projection cache only. PostgreSQL remains the order authority and every
 * customer screen refreshes it; no order can be minted or advanced on the device.
 */
export const useOrders = create<OrderStore>()((set, get) => ({
  orders: [],
  loadState: 'idle',
  byId: (id) => get().orders.find((order) => order.id === id),
  refresh: async () => {
    const generation = ++refreshGeneration;
    set({ loadState: 'loading' });
    try {
      const orders = await listCustomerOrders();
      if (generation !== refreshGeneration) return;
      set({ orders, loadState: 'ready' });
    } catch {
      if (generation !== refreshGeneration) return;
      set({ loadState: 'error' });
    }
  },
  clear: () => {
    refreshGeneration += 1;
    set({ orders: [], loadState: 'idle' });
  },
}));
