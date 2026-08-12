import type { CartBill } from '../api/cart-contract';
import type { Address } from './addressBook';
import type { DeliverySlot } from './deliverySlots';

export type OrderStatus =
  | 'confirmed'
  | 'scheduled'
  | 'picking'
  | 'packed'
  | 'rider_claimed'
  | 'out_for_delivery'
  | 'delivered'
  | 'cancelled'
  | 'delivery_failed';

export type OrderLineState =
  | 'reserved'
  | 'picked'
  | 'unavailable'
  | 'released'
  | 'fulfilled';

export interface OrderLine {
  orderLineId: string;
  /** Listing identity is the supported PDP/reorder surface. */
  productId: string;
  variantId: string;
  name: string;
  image: string;
  label: string;
  qty: number;
  state: OrderLineState;
  displayLineTotal: string;
}

/**
 * Customer-safe, server-owned order projection adapted to the donor screen model.
 * No device-generated order IDs, totals, status clocks, or persistence authority live here.
 */
export interface Order {
  id: string;
  orderNumber: string;
  placedAt: string;
  updatedAt: string;
  status: OrderStatus;
  lines: OrderLine[];
  bill: CartBill;
  address: Address;
  deliverySlot: DeliverySlot;
  storeName: string;
  paymentMethod: 'cod';
  displayCODDue: string;
  displayCODCollected: string;
}
