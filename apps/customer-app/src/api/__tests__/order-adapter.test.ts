import { describe, expect, test } from 'bun:test';

import {
  adaptOrderProjection,
  OrderSchemaError,
  type OrderProjectionWire,
} from '../order-contract';

function wire(
  overrides: Partial<OrderProjectionWire> = {},
): OrderProjectionWire {
  return {
    order_id: '44444444-4444-4444-8444-444444444444',
    order_number: 'ZP-444444444444',
    store_name: 'Pilot Supermarket',
    status: 'out_for_delivery',
    payment_method: 'cod',
    subtotal_paise: 20000,
    display_subtotal: '₹200.00',
    delivery_fee_paise: 500,
    display_delivery_fee: '₹5.00',
    total_paise: 20500,
    display_total: '₹205.00',
    cod_due_paise: 20500,
    display_cod_due: '₹205.00',
    cod_collected_paise: 0,
    display_cod_collected: '₹0.00',
    address_snapshot: {
      label: 'Home',
      address_line_1: '12 Market Road',
      address_line_2: 'Near Pilot Store',
      city: 'Kottayam',
      state_name: 'Kerala',
      postal_code: '686001',
      latitude_e7: 95940000,
      longitude_e7: 765238000,
    },
    window_snapshot: {
      slot_id: '66666666-6666-4666-8666-666666666666',
      starts_at: '2026-08-12T10:30:00Z',
      ends_at: '2026-08-12T12:30:00Z',
      mode: 'delivery',
      version: 1,
    },
    lines: [
      {
        order_line_id: '77777777-7777-4777-8777-777777777777',
        listing_id: '88888888-8888-4888-8888-888888888888',
        product_id: '99999999-9999-4999-8999-999999999999',
        approved_name: 'Pilot Rice',
        pack_snapshot: { pack_size: '1 kg', unit_of_measure: 'kg' },
        quantity: 2,
        unit_price_paise: 10000,
        display_unit_price: '₹100.00',
        line_total_paise: 20000,
        display_line_total: '₹200.00',
        state: 'picked',
      },
    ],
    delivery_task_id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
    delivery_task_state: 'out_for_delivery',
    version: 4,
    admitted_at: '2026-08-12T08:00:00Z',
    updated_at: '2026-08-12T09:00:00Z',
    ...overrides,
  };
}

describe('customer order adapter', () => {
  test('preserves server identity, status, snapshots, and display money', () => {
    const order = adaptOrderProjection(wire());
    expect(order).toMatchObject({
      id: '44444444-4444-4444-8444-444444444444',
      orderNumber: 'ZP-444444444444',
      storeName: 'Pilot Supermarket',
      status: 'out_for_delivery',
      paymentMethod: 'cod',
      displayCODDue: '₹205.00',
      address: {
        saveAs: 'Home',
        building: '12 Market Road',
      },
      lines: [
        {
          orderLineId: '77777777-7777-4777-8777-777777777777',
          productId: '88888888-8888-4888-8888-888888888888',
          variantId: '88888888-8888-4888-8888-888888888888',
          displayLineTotal: '₹200.00',
          state: 'picked',
        },
      ],
    });
    expect(order.bill.displayTotal).toBe('₹205.00');
    expect(order.deliverySlot.id).toBe(
      '66666666-6666-4666-8666-666666666666',
    );
  });

  test('fails closed on missing customer snapshots', () => {
    expect(() =>
      adaptOrderProjection(wire({ address_snapshot: undefined })),
    ).toThrow(OrderSchemaError);
    expect(() =>
      adaptOrderProjection(wire({ window_snapshot: {} })),
    ).toThrow(OrderSchemaError);
  });
});
