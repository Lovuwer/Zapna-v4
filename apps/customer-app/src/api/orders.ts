import { getCustomerAppApiClient } from '../api-client';
import { adaptOrderList } from './order-contract';
import type { Order } from '../lib/orderBook';

export class OrderApiError extends Error {
  override name = 'OrderApiError';
}

/** Reads the current authenticated customer's persisted order projections. */
export async function listCustomerOrders(signal?: AbortSignal): Promise<Order[]> {
  try {
    const result = await getCustomerAppApiClient().GET('/v1/customer/orders', {
      signal,
    });
    if (result.error !== undefined || result.data === undefined) {
      throw new OrderApiError(`order list failed (${result.response.status})`);
    }
    return adaptOrderList(result.data.data);
  } catch (error) {
    if (error instanceof OrderApiError) throw error;
    if (error instanceof Error && error.name === 'AbortError') throw error;
    throw new OrderApiError('order list unavailable');
  }
}
