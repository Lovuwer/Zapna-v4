import { beforeEach, describe, expect, test } from 'bun:test';

import { serverCart } from '../../api/__tests__/cartFixture';
import type { Product } from '../../api/types';
import type { DeliverySlot } from '../../lib/deliverySlots';
import { desiredLinesFromSnapshot, useCart } from '../cart';

const ginger: Product = {
  id: 'ginger',
  name: 'Fresh Ginger',
  images: ['https://assets.zapna.app/products/ginger.jpg'],
  categoryId: 'fresh-items',
  subcategoryId: 'fresh-vegetables',
  etaMins: 15,
  isVeg: true,
  variants: [
    {
      id: 'ginger-200g',
      label: '200 g',
      price: 57,
      mrp: 71,
      unitLabel: '₹28.5/100 g',
      inStock: true,
    },
    {
      id: 'ginger-2x200g',
      label: '2 x 200 g',
      price: 112,
      mrp: 142,
      unitLabel: '₹28/100 g',
      inStock: true,
    },
  ],
};

const ginger200g = ginger.variants[0]!;
const ginger2x200g = ginger.variants[1]!;

beforeEach(() => {
  useCart.setState({
    lines: [],
    mutation: undefined,
    slot: undefined,
    gstin: undefined,
    generation: 0,
  });
});

describe('cart desired-list intent', () => {
  test('add denormalizes a new line and merges the same variant', () => {
    useCart.getState().add(ginger, ginger200g);
    useCart.getState().add(ginger, ginger200g);

    expect(useCart.getState().lines).toEqual([
      {
        productId: 'ginger',
        variantId: 'ginger-200g',
        name: 'Fresh Ginger',
        image: 'https://assets.zapna.app/products/ginger.jpg',
        label: '200 g',
        qty: 2,
      },
    ]);
  });

  test('different variants remain distinct', () => {
    useCart.getState().add(ginger, ginger200g);
    useCart.getState().add(ginger, ginger2x200g);
    expect(useCart.getState().lines.map((line) => line.variantId)).toEqual([
      'ginger-200g',
      'ginger-2x200g',
    ]);
  });

  test('unique product-surface increment and decrement update the intended line', () => {
    useCart.getState().add(ginger, ginger200g);
    useCart.getState().increment('ginger', 'ginger-200g');
    expect(useCart.getState().lines[0]?.qty).toBe(2);
    useCart.getState().decrement('ginger', 'ginger-200g');
    expect(useCart.getState().lines[0]?.qty).toBe(1);
    useCart.getState().decrement('ginger', 'ginger-200g');
    expect(useCart.getState().lines).toEqual([]);
  });

  test('missing line mutations are no-ops', () => {
    useCart.getState().increment('ginger', 'ginger-200g');
    useCart.getState().decrement('ginger', 'ginger-200g');
    expect(useCart.getState().lines).toEqual([]);
    expect(useCart.getState().generation).toBe(0);
  });

  test('duplicate product variants are mutated only by opaque line id', () => {
    useCart.setState({
      lines: [
        {
          lineId: 'line-a',
          shipmentId: 'shipment-a',
          storeId: 'store-a',
          productId: 'ginger',
          variantId: 'ginger-200g',
          name: 'Ginger A',
          image: '',
          label: '200 g',
          qty: 1,
        },
        {
          lineId: 'line-b',
          shipmentId: 'shipment-b',
          storeId: 'store-b',
          productId: 'ginger',
          variantId: 'ginger-200g',
          name: 'Ginger B',
          image: '',
          label: '200 g',
          qty: 4,
        },
      ],
    });

    useCart.getState().increment('ginger', 'ginger-200g');
    expect(useCart.getState().lines.map((line) => line.qty)).toEqual([1, 4]);
    useCart.getState().add(ginger, ginger200g);
    expect(useCart.getState().lines.map((line) => line.qty)).toEqual([1, 4]);

    useCart.getState().increment('ginger', 'ginger-200g', 'line-b');
    expect(useCart.getState().lines.map((line) => line.qty)).toEqual([1, 5]);

    useCart.getState().decrement('ginger', 'ginger-200g', 'line-a');
    expect(useCart.getState().lines.map((line) => line.lineId)).toEqual([
      'line-b',
    ]);
  });

  test('remove_line removes only its opaque line', () => {
    useCart.setState({
      lines: [
        {
          lineId: 'line-a',
          productId: 'ginger',
          variantId: 'ginger-200g',
          name: 'A',
          image: '',
          label: '',
          qty: 1,
        },
        {
          lineId: 'line-b',
          productId: 'ginger',
          variantId: 'ginger-200g',
          name: 'B',
          image: '',
          label: '',
          qty: 1,
        },
      ],
    });

    useCart
      .getState()
      .removeLine('ginger', 'ginger-200g', 'line-b');
    expect(useCart.getState().lines.map((line) => line.lineId)).toEqual([
      'line-a',
    ]);
  });

  test('every accepted intent mutation advances generation', () => {
    useCart.getState().add(ginger, ginger200g);
    useCart.getState().increment('ginger', 'ginger-200g');
    useCart.getState().decrement('ginger', 'ginger-200g');
    expect(useCart.getState().generation).toBe(3);
  });
});

describe('reconciled identity adoption', () => {
  test('the complete snapshot supplies opaque line, shipment, and store identity', () => {
    const snapshot = serverCart();
    snapshot.shipments[0]!.storeId = 'store-a';
    snapshot.shipments[0]!.lines[0]!.storeId = 'store-a';
    const lines = desiredLinesFromSnapshot(snapshot);

    expect(lines[0]).toMatchObject({
      lineId: snapshot.shipments[0]!.lines[0]!.lineId,
      shipmentId: snapshot.shipments[0]!.shipmentId,
      storeId: 'store-a',
      productId: 'ginger',
      qty: 2,
    });
  });

  test('a current reconciliation may normalize intent without changing generation', () => {
    const snapshot = serverCart();
    useCart.getState().adoptReconciledSnapshot(snapshot, 0);
    expect(useCart.getState().lines).toEqual(
      desiredLinesFromSnapshot(snapshot)
    );
    expect(useCart.getState().generation).toBe(0);
  });

  test('a stale reconciliation cannot overwrite newer intent', () => {
    useCart.getState().add(ginger, ginger200g);
    const current = useCart.getState().lines;
    useCart.getState().adoptReconciledSnapshot(serverCart(), 0);
    expect(useCart.getState().lines).toBe(current);
  });
});

describe('cart auxiliary intent', () => {
  test('qtyOf sums product variants and can address an exact variant', () => {
    useCart.getState().add(ginger, ginger200g);
    useCart.getState().add(ginger, ginger2x200g);
    useCart.getState().add(ginger, ginger200g);
    expect(useCart.getState().qtyOf('ginger')).toBe(3);
    expect(useCart.getState().qtyOf('ginger', 'ginger-200g')).toBe(2);
  });

  test('clear resets lines, slot, gstin, and advances generation', () => {
    const slot: DeliverySlot = {
      id: 'slot',
      version: 1,
      date: '2026-08-04',
      startsAt: '2026-08-04T12:00:00+05:30',
      endsAt: '2026-08-04T14:00:00+05:30',
      startHour: 12,
      endHour: 14,
      dayLabel: 'Today',
      timeLabel: '12–2 PM',
      label: 'Today, 12–2 PM',
    };
    useCart.getState().add(ginger, ginger200g);
    useCart.getState().setSlot(slot);
    useCart.getState().setGstin('GSTIN');
    useCart.getState().clear();

    expect(useCart.getState()).toMatchObject({
      lines: [],
      slot: undefined,
      gstin: undefined,
      generation: 2,
    });
  });
});
