import { describe, expect, test } from 'bun:test';
import { isPayableMethod, defaultPaymentMethodId, PAYMENT_METHODS } from '../paymentMethods';

describe('payment method order placement', () => {
  test('allows only Pay on Delivery to place an order', () => {
    expect(isPayableMethod('pod')).toBe(true);

    for (const method of PAYMENT_METHODS.filter(({ id }) => id !== 'pod')) {
      expect(isPayableMethod(method.id)).toBe(false);
    }
  });

  test('defaults to the first placeable method', () => {
    expect(defaultPaymentMethodId()).toBe('pod');
  });

  test('returns null when no method is placeable', () => {
    expect(defaultPaymentMethodId([])).toBeNull();
  });
});
