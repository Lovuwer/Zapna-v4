import { describe, expect, mock, test } from 'bun:test';

mock.module('../../api-client', () => ({
  getCustomerAppApiClient() {
    throw new Error('transport is not used by adapter tests');
  },
}));

describe('customer cart adapter', () => {
  test('accepts the live empty-cart contract before the first desired-list replacement', async () => {
    const { adaptCustomerCart } = await import('../cart');
    const snapshot = adaptCustomerCart(
      {
        data: {
          version: 0,
          state: 'empty',
          lines: [],
          subtotal_paise: 0,
          display_subtotal: '₹0.00',
        },
      },
      {
        cacheIdentity: 'session:test',
        locationKey: 'location:test',
        storeId: 'store-test',
        outletId: 'outlet-test',
      },
    );

    expect(snapshot.revision).toBe('0');
    expect(snapshot.shipments).toEqual([]);
    expect(snapshot.bill.displayTotal).toBe('₹0.00');
  });
});
