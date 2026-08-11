import { describe, expect, test } from 'bun:test';
import { createOrder, type OrderInput } from '../orderBook';
import { SERVER_BILL } from '../../api/__tests__/cartFixture';
import type { Address } from '../addressBook';
import type { DeliverySlot } from '../deliverySlots';

// Regression tests for the pre-Phase-3 hardening pass (correctness bugs surfaced by the
// GPT-5.5 logic review). See Zapna V5/02-decisions/build-standard.md.
//
// The `computeBill` and `discountPct` suites that used to live here went with the modules they
// covered: the device no longer holds a bill calculator or a percentage helper to regress.

describe('createOrder: snapshots the input (immutable order record)', () => {
  const address: Address = {
    id: 'addr-1', type: 'house', receiverName: 'A', receiverPhone: '9', building: '1',
    area: 'Chungam', saveAs: 'Home', lat: 9.6, lng: 76.52,
  };
  const slot: DeliverySlot = {
    id: '2026-07-08-12', date: '2026-07-08', startHour: 12, endHour: 14,
    dayLabel: 'Today', timeLabel: '12 – 2 PM', label: 'Today, 12 – 2 PM',
  };
  const makeInput = (): OrderInput => ({
    lines: [{ productId: 'p', variantId: 'v', name: 'Milk', image: '', label: '1 L', qty: 2, displayLineTotal: '₹120' }],
    // A fresh copy per input: one test mutates it, and SERVER_BILL is shared module state.
    bill: { ...SERVER_BILL, lines: SERVER_BILL.lines.map((line) => ({ ...line })) },
    address,
    deliverySlot: slot,
    placedAt: '2026-07-08T09:30:00.000Z',
  });

  test('mutating the input lines after placing does not rewrite the stored order', () => {
    const input = makeInput();
    const order = createOrder(input, 1);
    input.lines[0].qty = 99; // user keeps shopping; the live cart line mutates
    expect(order.lines[0].qty).toBe(2);
  });

  test('the stored line is a distinct object from the input line', () => {
    const input = makeInput();
    const order = createOrder(input, 1);
    expect(order.lines[0]).not.toBe(input.lines[0]);
    expect(order.address).not.toBe(input.address);
    expect(order.deliverySlot).not.toBe(input.deliverySlot);
  });

  test('the stored bill rows survive the live bill being replaced in place', () => {
    const input = makeInput();
    const order = createOrder(input, 1);
    input.bill.lines[0]!.displayValue = '₹999';
    expect(order.bill.lines[0]!.displayValue).toBe('₹179');
  });
});
