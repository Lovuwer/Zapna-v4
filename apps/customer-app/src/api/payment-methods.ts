import { fetch } from 'expo/fetch';

import { API_BASE_URL } from './config';
import {
  parseCheckoutPaymentMethods,
  type CheckoutPaymentMethods,
} from './payment-methods-contract';

export * from './payment-methods-contract';

export interface CheckoutPaymentMethodsPartition {
  cacheIdentity: string;
  cartId: string;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

export async function getCheckoutPaymentMethods(
  partition: CheckoutPaymentMethodsPartition,
  options: { signal?: AbortSignal } = {}
): Promise<CheckoutPaymentMethods> {
  const query = new URLSearchParams({
    cacheIdentity: partition.cacheIdentity,
    cartId: partition.cartId,
  }).toString();
  const response = await fetch(
    `${API_BASE_URL}/cart/payment-methods?${query}`,
    {
      credentials: 'include',
      signal: options.signal,
    }
  );
  if (!response.ok) {
    throw new Error(`payment-method request failed (${response.status})`);
  }
  const body: unknown = await response.json();
  const payload = isRecord(body) && 'success' in body ? body.success : body;
  return parseCheckoutPaymentMethods(payload);
}
