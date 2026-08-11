import { describe, expect, test } from 'bun:test';
import type { CartLine } from '../../api/types';
import type { CartSnapshot } from '../../api/cart-contract';
import { serverCart } from '../../api/__tests__/cartFixture';
import {
  cartLocationKey,
  cartSnapshotIdentity,
  cartSnapshotItemCount,
  cartSnapshotMatchesLocation,
  cartSnapshotRows,
  orderPayloadFromSnapshot,
  sameCartSnapshotIdentity,
} from '../cartSnapshot';

const desired: CartLine[] = [
  {
    productId: 'ginger',
    variantId: 'ginger-200g',
    name: 'Local Ginger metadata',
    image: 'local-ginger.jpg',
    label: '200 g',
    qty: 9,
  },
  {
    productId: 'milk',
    variantId: 'milk-1l',
    name: 'Local Milk metadata',
    image: 'local-milk.jpg',
    label: '1 L',
    qty: 1,
  },
];

const locationOne = { lat: 9.6, lng: 76.52 };
const locationTwo = { lat: 9.61, lng: 76.53 };

/** Replace the fixture's single line, keeping the rest of the snapshot intact. */
const withLine = (patch: Partial<CartSnapshot['shipments'][number]['lines'][number]>) => {
  const snapshot = serverCart();
  const shipment = snapshot.shipments[0]!;
  return {
    ...snapshot,
    shipments: [{ ...shipment, lines: [{ ...shipment.lines[0]!, ...patch }] }],
  };
};

describe('cart snapshot identity', () => {
  test('identity changes for either the item generation or requested location', () => {
    const first = cartSnapshotIdentity(4, locationOne);

    expect(sameCartSnapshotIdentity(first, cartSnapshotIdentity(4, locationOne))).toBe(true);
    expect(sameCartSnapshotIdentity(first, cartSnapshotIdentity(5, locationOne))).toBe(false);
    expect(sameCartSnapshotIdentity(first, cartSnapshotIdentity(4, locationTwo))).toBe(false);
  });

  test('a snapshot is placeable only for the coordinates it was reconciled for', () => {
    const snapshot = serverCart();

    expect(cartSnapshotMatchesLocation(snapshot, locationOne, locationOne)).toBe(true);
    expect(cartSnapshotMatchesLocation(snapshot, locationOne, locationTwo)).toBe(false);
    expect(cartSnapshotMatchesLocation(undefined, locationOne, locationOne)).toBe(false);
    expect(cartSnapshotMatchesLocation(snapshot, undefined, locationOne)).toBe(false);
  });

  test('the fulfillment partition is an opaque key, never the coordinates themselves', () => {
    const key = cartLocationKey(locationOne);

    expect(key).toMatch(/^loc_[0-9a-f]{8}$/);
    expect(key).not.toContain('9.6');
    expect(key).not.toContain('76.52');
    expect(cartLocationKey(locationOne)).toBe(key);
    expect(cartLocationKey(locationTwo)).not.toBe(key);
    // GPS jitter below 4dp resolves to the same partition, so a cart is not re-keyed mid-shop.
    expect(cartLocationKey({ lat: 9.600001, lng: 76.520002 })).toBe(key);
  });
});

describe('reconciled cart snapshot projection', () => {
  test('a desired line the server did not return has no cart row or order line', () => {
    const snapshot = serverCart();

    const rows = cartSnapshotRows(snapshot, desired);
    const payload = orderPayloadFromSnapshot(snapshot, desired);

    expect(rows.map((row) => row.productId)).toEqual(['ginger']);
    expect(payload.lines.map((line) => line.productId)).toEqual(['ginger']);
  });

  test('a server-clamped quantity drives the row, pill count, and order line', () => {
    const snapshot = withLine({ reconciledQuantity: 2, availability: 'unserviceable' });

    const rows = cartSnapshotRows(snapshot, desired);
    const payload = orderPayloadFromSnapshot(snapshot, desired);

    expect(rows[0]).toMatchObject({ qty: 2, stockLimited: true, displayPrice: '₹114' });
    expect(cartSnapshotItemCount(snapshot)).toBe(2);
    expect(payload.lines[0]).toMatchObject({ qty: 2, stockLimited: true, displayLineTotal: '₹114' });
  });

  test('a line the server priced with no string is stored without one', () => {
    const snapshot = withLine({
      reconciledQuantity: 0,
      availability: 'out_of_stock',
      availabilityDisplay: 'Out of stock',
      displayPrice: undefined,
    });

    const row = cartSnapshotRows(snapshot, desired)[0]!;

    expect(row).toMatchObject({
      productId: 'ginger',
      qty: 0,
      outOfStock: true,
      // The server names the line; the desired line only supplies artwork it omitted.
      name: 'Ginger',
      image: 'local-ginger.jpg',
      availabilityDisplay: 'Out of stock',
    });
    expect(row.displayPrice).toBeUndefined();
    expect(orderPayloadFromSnapshot(snapshot, desired).lines[0]!.displayLineTotal).toBeUndefined();
  });

  test('the order payload copies the snapshot bill, never a desired-line amount', () => {
    const snapshot = serverCart();

    const payload = orderPayloadFromSnapshot(snapshot, desired);

    expect(payload.bill).toBe(snapshot.bill);
    expect(payload.bill.displayTotal).toBe('₹240');
    expect(payload.lines).toEqual([
      {
        productId: 'ginger',
        variantId: 'ginger-200g',
        name: 'Ginger',
        image: 'local-ginger.jpg',
        label: '200 g',
        qty: 2,
        displayLineTotal: '₹114',
      },
    ]);
  });
});
