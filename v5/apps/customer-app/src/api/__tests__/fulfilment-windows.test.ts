import { describe, expect, test } from 'bun:test';
import type { ZapnaApiClient } from '@zapna/api-client-ts';

import { listCustomerFulfilmentWindows } from '../fulfilment-windows';

describe('customer fulfilment-window transport', () => {
  test('uses the confirmed address and trusted store scope and preserves server slot identity', async () => {
    const calls: unknown[] = [];
    const client = {
      GET: async (path: string, request: unknown) => {
        calls.push({ path, request });
        return {
          data: {
            data: {
              address_id: '10000000-0000-4000-8000-000000000001',
              address_version: 3,
              windows: [{
                slot_id: '20000000-0000-4000-8000-000000000001',
                version: 7,
                local_service_date: '2026-08-14',
                starts_at: '2026-08-14T10:00:00+05:30',
                ends_at: '2026-08-14T12:00:00+05:30',
                cutoff_at: '2026-08-14T09:00:00+05:30',
              }],
            },
          },
        };
      },
    } as unknown as ZapnaApiClient;

    const slots = await listCustomerFulfilmentWindows(
      {
        addressId: '10000000-0000-4000-8000-000000000001',
        addressVersion: 3,
        storeId: '30000000-0000-4000-8000-000000000001',
        outletId: '40000000-0000-4000-8000-000000000001',
      },
      {
        client,
        now: new Date('2026-08-13T12:00:00+05:30'),
      },
    );

    expect(calls).toEqual([{
      path: '/v1/customer/fulfilment-windows',
      request: {
        params: {
          header: {
            'X-Zapna-Store-ID': '30000000-0000-4000-8000-000000000001',
            'X-Zapna-Outlet-ID': '40000000-0000-4000-8000-000000000001',
          },
          query: {
            address_id: '10000000-0000-4000-8000-000000000001',
            address_version: 3,
          },
        },
        signal: undefined,
      },
    }]);
    expect(slots).toEqual([expect.objectContaining({
      id: '20000000-0000-4000-8000-000000000001',
      version: 7,
      date: '2026-08-14',
      dayLabel: 'Tomorrow',
      timeLabel: '10 AM – 12 PM',
    })]);
  });

  test('fails closed when the server echoes another address version', async () => {
    const client = {
      GET: async () => ({
        data: {
          data: {
            address_id: '10000000-0000-4000-8000-000000000001',
            address_version: 4,
            windows: [],
          },
        },
      }),
    } as unknown as ZapnaApiClient;

    await expect(listCustomerFulfilmentWindows(
      {
        addressId: '10000000-0000-4000-8000-000000000001',
        addressVersion: 3,
        storeId: '30000000-0000-4000-8000-000000000001',
        outletId: '40000000-0000-4000-8000-000000000001',
      },
      { client },
    )).rejects.toThrow('fulfilment_window.address_mismatch');
  });
});
