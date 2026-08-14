import { describe, expect, test } from 'bun:test';
import type { ZapnaApiClient } from '@zapna/api-client-ts';

import {
  CustomerCheckoutError,
  shouldRotateCustomerCheckoutAttempt,
  submitCustomerCODOrder,
} from '../checkout';

describe('customer checkout transport', () => {
  test('rotates keys only when the server proves that no order was admitted', () => {
    for (const code of [
      'checkout.preview_scope_mismatch',
      'order.quote_stale',
      'order.insufficient_stock',
      'order.window_unavailable',
      'order.cart_changed',
      'order.catalog_changed',
      'cart.version_conflict',
      'cart.catalog_changed',
      'cart.stock_changed',
      'request.invalid_json',
      'request.body_too_large',
      'request.validation_failed',
    ]) {
      expect(
        shouldRotateCustomerCheckoutAttempt(new CustomerCheckoutError(code))
      ).toBeTrue();
    }
    for (const code of [
      'checkout.admission_projection_mismatch',
      'checkout.admission_unavailable',
      'checkout.preview_unavailable',
      'idempotency.in_progress',
      'idempotency.key_reuse',
      'system.internal',
    ]) {
      expect(
        shouldRotateCustomerCheckoutAttempt(new CustomerCheckoutError(code))
      ).toBeFalse();
    }
    expect(shouldRotateCustomerCheckoutAttempt(new Error('AbortError'))).toBeFalse();
  });

  test('previews from server-bound address and slot facts, then admits only the returned quote', async () => {
    const calls: unknown[] = [];
    const client = {
      POST: async (path: string, request: unknown) => {
        calls.push({ path, request });
        if (path === '/v1/customer/checkout/preview') {
          return {
            data: {
              data: {
                quote_id: '50000000-0000-4000-8000-000000000001',
                cart_id: '50000000-0000-4000-8000-000000000002',
                cart_version: 4,
                address_id: '10000000-0000-4000-8000-000000000001',
                address_version: 3,
                serviceability_version: 5,
                window: {
                  slot_id: '20000000-0000-4000-8000-000000000001',
                  version: 7,
                  local_service_date: '2026-08-14',
                  starts_at: '2026-08-14T10:00:00+05:30',
                  ends_at: '2026-08-14T12:00:00+05:30',
                  cutoff_at: '2026-08-14T09:00:00+05:30',
                },
                commercial_configuration_version: 6,
                subtotal_paise: 15000,
                delivery_fee_paise: 500,
                total_paise: 15500,
                payment_method: 'cod',
                expires_at: '2026-08-14T09:10:00Z',
              },
            },
          };
        }
        return {
          data: {
            data: {
              order_id: '60000000-0000-4000-8000-000000000001',
              order_number: 'ZP-600000000001',
              status: 'confirmed',
              subtotal_paise: 15000,
              delivery_fee_paise: 500,
              total_paise: 15500,
              cod_due_paise: 15500,
            },
          },
        };
      },
    } as unknown as ZapnaApiClient;

    const result = await submitCustomerCODOrder(
      {
        addressId: '10000000-0000-4000-8000-000000000001',
        addressVersion: 3,
        storeId: '30000000-0000-4000-8000-000000000001',
        outletId: '40000000-0000-4000-8000-000000000001',
        windowSlotId: '20000000-0000-4000-8000-000000000001',
        windowSlotVersion: 7,
        paymentMethod: 'cod',
      },
      {
        client,
        previewIdempotencyKey: 'preview-idempotency-0001',
        admissionIdempotencyKey: 'admission-idempotency-0001',
      },
    );

    expect(calls).toEqual([
      {
        path: '/v1/customer/checkout/preview',
        request: {
          params: {
            header: {
              'X-Zapna-Store-ID': '30000000-0000-4000-8000-000000000001',
              'X-Zapna-Outlet-ID': '40000000-0000-4000-8000-000000000001',
              'Idempotency-Key': 'preview-idempotency-0001',
            },
          },
          body: {
            address_id: '10000000-0000-4000-8000-000000000001',
            address_version: 3,
            window_slot_id: '20000000-0000-4000-8000-000000000001',
            window_slot_version: 7,
            payment_method: 'cod',
          },
          signal: undefined,
        },
      },
      {
        path: '/v1/customer/orders',
        request: {
          params: {
            header: {
              'Idempotency-Key': 'admission-idempotency-0001',
            },
          },
          body: {
            quote_id: '50000000-0000-4000-8000-000000000001',
          },
          signal: undefined,
        },
      },
    ]);
    expect(result).toEqual({
      orderId: '60000000-0000-4000-8000-000000000001',
      orderNumber: 'ZP-600000000001',
      status: 'confirmed',
      totalPaise: 15500,
      codDuePaise: 15500,
    });
  });

  test('fails closed before admission when the quote changes the selected scope or totals', async () => {
    let calls = 0;
    const client = {
      POST: async () => {
        calls += 1;
        return {
          data: {
            data: {
              quote_id: '50000000-0000-4000-8000-000000000001',
              cart_id: '50000000-0000-4000-8000-000000000002',
              cart_version: 4,
              address_id: '10000000-0000-4000-8000-000000000009',
              address_version: 3,
              serviceability_version: 5,
              window: {
                slot_id: '20000000-0000-4000-8000-000000000001',
                version: 7,
                local_service_date: '2026-08-14',
                starts_at: '2026-08-14T10:00:00+05:30',
                ends_at: '2026-08-14T12:00:00+05:30',
                cutoff_at: '2026-08-14T09:00:00+05:30',
              },
              commercial_configuration_version: 6,
              subtotal_paise: 15000,
              delivery_fee_paise: 500,
              total_paise: 15500,
              payment_method: 'cod',
              expires_at: '2026-08-14T09:10:00Z',
            },
          },
        };
      },
    } as unknown as ZapnaApiClient;

    await expect(submitCustomerCODOrder(
      {
        addressId: '10000000-0000-4000-8000-000000000001',
        addressVersion: 3,
        storeId: '30000000-0000-4000-8000-000000000001',
        outletId: '40000000-0000-4000-8000-000000000001',
        windowSlotId: '20000000-0000-4000-8000-000000000001',
        windowSlotVersion: 7,
        paymentMethod: 'cod',
      },
      {
        client,
        previewIdempotencyKey: 'preview-idempotency-0001',
        admissionIdempotencyKey: 'admission-idempotency-0001',
      },
    )).rejects.toThrow('checkout.preview_scope_mismatch');
    expect(calls).toBe(1);
  });
});
