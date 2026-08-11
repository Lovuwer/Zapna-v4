// src/lib/__tests__/orderBook.test.ts
import { describe, expect, test } from 'bun:test';
import { createOrder, insertOrder, type OrderInput } from '../orderBook';
import { SERVER_BILL } from '../../api/__tests__/cartFixture';
import type { Address } from '../addressBook';
import type { DeliverySlot } from '../deliverySlots';

const address: Address = {
  id: 'addr-1', type: 'house', receiverName: 'A', receiverPhone: '9', building: '1',
  area: 'Chungam', saveAs: 'Home', lat: 9.6, lng: 76.52,
};
const slot: DeliverySlot = {
  id: '2026-07-08-12', date: '2026-07-08', startHour: 12, endHour: 14,
  dayLabel: 'Today', timeLabel: '12 – 2 PM', label: 'Today, 12 – 2 PM',
};
const input = (): OrderInput => ({
  lines: [{ productId: 'p', variantId: 'v', name: 'Milk', image: '', label: '1 L', qty: 2, displayLineTotal: '₹120' }],
  // The order is placed against the reconciled server bill, never a local computation.
  bill: SERVER_BILL,
  address,
  deliverySlot: slot,
  placedAt: '2026-07-08T09:30:00.000Z',
});

describe('orderBook', () => {
  test('createOrder builds a Placed order with a stable id and snapshots', () => {
    const o = createOrder(input(), 3);
    expect(o.id).toBe('order-3');
    expect(o.status).toBe('placed');
    expect(o.storeName).toBeTruthy();
    expect(o.lines).toHaveLength(1);
    expect(o.deliverySlot.label).toBe('Today, 12 – 2 PM');
    expect(o.bill.displayTotal).toBe('₹240');
    expect(o.lines[0]!.displayLineTotal).toBe('₹120');
  });
  test('createOrder honours an explicit status', () => {
    expect(createOrder({ ...input(), status: 'cancelled' }, 1).status).toBe('cancelled');
  });
  test('insertOrder prepends (newest first)', () => {
    const a = createOrder(input(), 1);
    const b = createOrder(input(), 2);
    const list = insertOrder(insertOrder([], a), b);
    expect(list.map((o) => o.id)).toEqual(['order-2', 'order-1']);
  });
  test('createOrder copies optional GSTIN when provided', () => {
    const withGstin = createOrder({ ...input(), gstin: '27AAPFU0939F1ZV' }, 3);
    expect(withGstin.gstin).toBe('27AAPFU0939F1ZV');
    expect(createOrder(input(), 4).gstin).toBeUndefined();
  });
});
