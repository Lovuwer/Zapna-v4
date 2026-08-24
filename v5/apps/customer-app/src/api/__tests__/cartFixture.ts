import type { CartBill, CartSnapshot } from '../cart-contract';

/**
 * A literal, server-authored SYS-20/SYS-21 snapshot. Money assertions read these display
 * strings verbatim — the device never parses, sums, rounds or re-formats them (cart.md C9).
 * The bill's shape mirrors what `server/cart-upstream.ts` composes, so a test that passes
 * here is asserting against the same row set the real BFF emits.
 */
export const SERVER_BILL: CartBill = {
  lines: [
    {
      lineId: 'itemTotal',
      label: 'Item Total',
      displayValue: '₹179',
      displayOriginalValue: '₹225',
      emphasisRole: 'standard',
    },
    {
      lineId: 'handlingFee',
      label: 'Handling Fee',
      displayValue: '₹1',
      displayOriginalValue: '₹11.15',
      emphasisRole: 'standard',
    },
    {
      lineId: 'deliveryFee',
      label: 'Delivery Fee',
      displayValue: 'FREE',
      displayOriginalValue: '₹30',
      emphasisRole: 'savings',
    },
    {
      lineId: 'gst',
      label: 'GST and Charges',
      displayValue: '₹24',
      emphasisRole: 'muted',
    },
  ],
  displayOriginalTotal: '₹286',
  displayTotal: '₹240',
};

export const serverCart = (bill: Partial<CartBill> = {}): CartSnapshot => {
  const merged: CartBill = { ...SERVER_BILL, ...bill };
  return {
    cartId: 'cart-1',
    revision: 'r1',
    header: { displayTitle: 'Your cart', displayItemCount: '2 items' },
    fulfillment: { mode: 'single' },
    shipments: [
      {
        shipmentId: 'cart-1:1',
        serviceability: 'serviceable',
        lines: [
          {
            lineId: 'ginger:ginger-200g',
            productId: 'ginger',
            variantId: 'ginger-200g',
            shipmentId: 'cart-1:1',
            displayName: 'Ginger',
            displayVariant: '200 g',
            displayPrice: '₹114',
            reconciledQuantity: 2,
            availability: 'available',
            allowedActions: [],
          },
        ],
      },
    ],
    retainedModules: [],
    bill: merged,
    footer: {
      ...(merged.displayTotal === undefined ? {} : { displayTotal: merged.displayTotal }),
      allowedActions: [],
    },
    availableActions: [],
  };
};
