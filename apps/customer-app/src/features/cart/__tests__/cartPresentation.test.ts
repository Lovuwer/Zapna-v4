import { describe, expect, test } from 'bun:test';

import type { CartSnapshot } from '../../../api/cart-contract';
import { serverCart } from '../../../api/__tests__/cartFixture';
import type { CartLine as DesiredCartLine } from '../../../api/types';
import type { CartBillState } from '../../../store/cartBillState';
import {
  deriveCartPresentation,
  verifiedCartDisplayTotal,
  type CartPresentationInput,
} from '../cartPresentation';

const desired: DesiredCartLine[] = [
  {
    productId: 'ginger',
    variantId: 'ginger-200g',
    name: 'Device metadata is not rendered',
    image: 'device-art.jpg',
    label: 'device label',
    qty: 2,
  },
];

function actionableSnapshot(): CartSnapshot {
  const snapshot = serverCart();
  const shipment = snapshot.shipments[0]!;
  const line = shipment.lines[0]!;
  return {
    ...snapshot,
    shipments: [
      {
        ...shipment,
        displayTitle: 'Store delivery',
        displayEta: '18–23 min',
        lines: [
          {
            ...line,
            allowedActions: [
              {
                actionId: 'line:qty',
                kind: 'set_desired_quantity',
                lineId: line.lineId,
              },
              {
                actionId: 'line:remove',
                kind: 'remove_line',
                lineId: line.lineId,
              },
              {
                actionId: 'line:open',
                kind: 'open_product',
                lineId: line.lineId,
                destination: {
                  kind: 'product',
                  productId: line.productId,
                },
              },
            ],
          },
        ],
      },
    ],
    footer: {
      ...snapshot.footer,
      allowedActions: [
        { actionId: 'cart:checkout', kind: 'checkout_handoff' },
      ],
    },
    availableActions: [
      { actionId: 'cart:clear', kind: 'clear_cart' },
    ],
  };
}

function ready(snapshot: CartSnapshot): CartBillState {
  return { kind: 'ready', bill: snapshot.bill, cart: snapshot };
}

function input(
  patch: Partial<CartPresentationInput> = {}
): CartPresentationInput {
  const snapshot = actionableSnapshot();
  return {
    desiredLines: desired,
    snapshot,
    billState: ready(snapshot),
    mutation: undefined,
    syncing: false,
    syncFailed: false,
    hasLocation: true,
    ...patch,
  };
}

describe('Cart presentation phases', () => {
  test('an empty desired list with no server items is empty', () => {
    const snapshot = actionableSnapshot();
    const emptySnapshot: CartSnapshot = {
      ...snapshot,
      shipments: snapshot.shipments.map((shipment) => ({
        ...shipment,
        lines: [],
      })),
    };
    expect(
      deriveCartPresentation(
        input({
          desiredLines: [],
          snapshot: emptySnapshot,
          billState: ready(emptySnapshot),
        })
      )
    ).toEqual({ phase: 'empty' });
  });

  test('first read loads before claiming an empty server cart', () => {
    expect(
      deriveCartPresentation(
        input({
          desiredLines: [],
          snapshot: undefined,
          billState: { kind: 'pending' },
          syncing: true,
        })
      )
    ).toEqual({ phase: 'loading' });
  });

  test('desired items wait for their first authoritative snapshot', () => {
    expect(
      deriveCartPresentation(
        input({ snapshot: undefined, billState: { kind: 'pending' } })
      )
    ).toEqual({ phase: 'loading' });
  });

  test('first-load failures and absent location are distinct recoverable errors', () => {
    expect(
      deriveCartPresentation(
        input({
          snapshot: undefined,
          billState: { kind: 'unavailable' },
          syncFailed: true,
        })
      )
    ).toMatchObject({ phase: 'error', retryable: true });

    expect(
      deriveCartPresentation(
        input({
          snapshot: undefined,
          billState: { kind: 'pending' },
          hasLocation: false,
        })
      )
    ).toMatchObject({ phase: 'error', retryable: false });
  });
});

describe('Cart authoritative content', () => {
  test('preserves server header, row copy, money, bill order, and action gates', () => {
    const snapshot = actionableSnapshot();
    snapshot.shipments[0]!.lines[0]!.imageRef = 'zapna-media:ginger';
    const result = deriveCartPresentation(input({ snapshot, billState: ready(snapshot) }));

    expect(result.phase).toBe('content');
    if (result.phase !== 'content') return;
    const row = result.listItems.find((item) => item.type === 'line');

    expect(result.listItems[0]).toMatchObject({
      type: 'shipment-header',
      title: snapshot.shipments[0]?.displayTitle ?? snapshot.header?.displayTitle,
    });
    expect(result.displayTotal).toBe(snapshot.bill.displayTotal);
    expect(result.bill?.lines.map((line) => line.lineId)).toEqual(
      snapshot.bill.lines.map((line) => line.lineId)
    );
    expect(result.canCheckout).toBe(true);
    expect(result.canClear).toBe(true);
    expect(row).toMatchObject({
      type: 'line',
      line: {
        displayName: snapshot.shipments[0]!.lines[0]!.displayName,
        imageRef: 'zapna-media:ginger',
        displayPrice: snapshot.shipments[0]!.lines[0]!.displayPrice,
        displayedQuantity: 2,
        canIncrement: true,
        canDecrement: true,
        canRemove: true,
      },
    });
  });

  test('a mismatched footer and bill total fails closed', () => {
    const snapshot = actionableSnapshot();
    const mismatched: CartSnapshot = {
      ...snapshot,
      footer: { ...snapshot.footer!, displayTotal: 'server mismatch' },
    };
    const result = deriveCartPresentation(
      input({ snapshot: mismatched, billState: ready(mismatched) })
    );

    expect(verifiedCartDisplayTotal(mismatched)).toBeUndefined();
    expect(result).toMatchObject({
      phase: 'content',
      canCheckout: false,
    });
    if (result.phase !== 'content') return;
    expect(result.displayTotal).toBeUndefined();
    expect(result.displayOriginalTotal).toBeUndefined();
    expect(result.bill).toBeUndefined();
  });

  test('an in-flight line shows desired intent but keeps confirmed money', () => {
    const snapshot = actionableSnapshot();
    const result = deriveCartPresentation(
      input({
        snapshot,
        desiredLines: [{ ...desired[0]!, qty: 3 }],
        billState: { kind: 'pending' },
        mutation: {
          id: 2,
          type: 'increment',
          productId: 'ginger',
          variantId: 'ginger-200g',
          image: 'device-art.jpg',
        },
        syncing: true,
      })
    );

    expect(result.phase).toBe('content');
    if (result.phase !== 'content') return;
    const row = result.listItems.find((item) => item.type === 'line');
    expect(row).toMatchObject({
      type: 'line',
      line: {
        displayedQuantity: 3,
        pending: true,
        displayPrice: snapshot.shipments[0]!.lines[0]!.displayPrice,
      },
    });
    expect(result.displayTotal).toBeUndefined();
    expect(result.canCheckout).toBe(false);
  });

  test('a failed mutation restores reconciled quantity and leaves retry visible', () => {
    const snapshot = actionableSnapshot();
    const result = deriveCartPresentation(
      input({
        snapshot,
        desiredLines: [{ ...desired[0]!, qty: 3 }],
        billState: { kind: 'unavailable' },
        mutation: {
          id: 3,
          type: 'increment',
          productId: 'ginger',
          variantId: 'ginger-200g',
          image: 'device-art.jpg',
        },
        syncFailed: true,
      })
    );

    expect(result.phase).toBe('content');
    if (result.phase !== 'content') return;
    const row = result.listItems.find((item) => item.type === 'line');
    expect(row).toMatchObject({
      type: 'line',
      line: { displayedQuantity: 2, pending: false },
    });
    expect(result.refreshFailed).toBe(true);
    expect(result.canCheckout).toBe(false);
  });

  test('header-only ETA and item count survive presentation unchanged', () => {
    const snapshot = actionableSnapshot();
    const withHeaderOnlyEta: CartSnapshot = {
      ...snapshot,
      header: {
        ...snapshot.header,
        displayEta: '21–26 min',
        displayItemCount: '2 items',
      },
      shipments: snapshot.shipments.map((shipment) => ({
        ...shipment,
        displayEta: undefined,
      })),
    };
    const result = deriveCartPresentation(
      input({
        snapshot: withHeaderOnlyEta,
        billState: ready(withHeaderOnlyEta),
      })
    );

    expect(result.phase).toBe('content');
    if (result.phase !== 'content') return;
    expect(result.listItems[0]).toMatchObject({
      type: 'shipment-header',
      etaText: '21–26 min',
      itemCountText: '2 items',
    });
  });

  test('duplicate variants use opaque line identity for pending quantity', () => {
    const snapshot = actionableSnapshot();
    const first = snapshot.shipments[0]!.lines[0]!;
    const duplicate: CartSnapshot = {
      ...snapshot,
      shipments: [
        {
          ...snapshot.shipments[0]!,
          lines: [
            { ...first, lineId: 'line-a', reconciledQuantity: 2 },
            { ...first, lineId: 'line-b', reconciledQuantity: 1 },
          ],
        },
      ],
    };
    const result = deriveCartPresentation(
      input({
        snapshot: duplicate,
        desiredLines: [
          { ...desired[0]!, lineId: 'line-a', qty: 2 },
          { ...desired[0]!, lineId: 'line-b', qty: 4 },
        ],
        billState: { kind: 'pending' },
        mutation: {
          id: 8,
          type: 'increment',
          productId: 'ginger',
          variantId: 'ginger-200g',
          lineId: 'line-b',
          image: '',
        },
        syncing: true,
      })
    );

    expect(result.phase).toBe('content');
    if (result.phase !== 'content') return;
    const rows = result.listItems.flatMap((item) =>
      item.type === 'line' ? [item.line] : []
    );
    expect(rows.map((row) => [row.lineId, row.displayedQuantity, row.pending])).toEqual([
      ['line-a', 2, false],
      ['line-b', 4, true],
    ]);
  });

  test('split and unserviceable shipments remain ordered and block checkout', () => {
    const snapshot = actionableSnapshot();
    const first = snapshot.shipments[0]!;
    const split: CartSnapshot = {
      ...snapshot,
      fulfillment: { mode: 'split', displayMessage: 'Two deliveries' },
      shipments: [
        first,
        {
          ...first,
          shipmentId: 'cart-1:2',
          displayTitle: 'Later delivery',
          serviceability: 'unserviceable',
          serviceabilityDisplay: 'Choose another address',
          lines: first.lines.map((line) => ({
            ...line,
            lineId: `${line.lineId}:second`,
            shipmentId: 'cart-1:2',
          })),
        },
      ],
    };
    const result = deriveCartPresentation(
      input({ snapshot: split, billState: ready(split) })
    );

    expect(result.phase).toBe('content');
    if (result.phase !== 'content') return;
    expect(result.listItems.map((item) => item.type)).toEqual([
      'shipment-header',
      'line',
      'shipment-footer',
      'shipment-header',
      'line',
      'shipment-footer',
    ]);
    expect(result.canCheckout).toBe(false);
    const unserviceable = result.listItems.find(
      (item) =>
        item.type === 'line' &&
        item.line.lineId.endsWith(':second')
    );
    expect(unserviceable).toMatchObject({
      type: 'line',
      line: {
        canIncrement: false,
        canDecrement: false,
        canRemove: true,
      },
    });
  });
});
