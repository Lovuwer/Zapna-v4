import { describe, expect, test } from 'bun:test';

import { parseCheckoutPaymentMethods } from '../payment-methods-contract';

describe('checkout payment-method response', () => {
  test('preserves server order, enabled state, and display strings', () => {
    const parsed = parseCheckoutPaymentMethods({
      checkoutContextId: 'checkout:1',
      selectedMethodId: 'method:b',
      groups: [
        {
          groupId: 'group:1',
          displayTitle: 'Server group',
          methods: [
            {
              id: 'method:a',
              kind: 'card',
              displayName: 'First',
              payUsingDisplay: 'First method',
              enabled: false,
            },
            {
              id: 'method:b',
              kind: 'cod',
              displayName: 'Second',
              supportingText: 'Server supporting copy',
              payUsingDisplay: 'Second method',
              actionDisplay: 'Selected by server',
              enabled: true,
            },
          ],
        },
      ],
    });

    expect(parsed.groups[0]?.methods.map((method) => method.id)).toEqual([
      'method:a',
      'method:b',
    ]);
    expect(parsed.groups[0]?.methods[0]?.enabled).toBe(false);
    expect(parsed.groups[0]?.methods[1]?.actionDisplay).toBe(
      'Selected by server'
    );
  });

  test('maps an unknown semantic icon role to the generic role', () => {
    const parsed = parseCheckoutPaymentMethods({
      checkoutContextId: 'checkout:1',
      groups: [
        {
          groupId: 'group:1',
          displayTitle: 'Methods',
          methods: [
            {
              id: 'method:1',
              kind: 'future-provider-kind',
              displayName: 'Future method',
              payUsingDisplay: 'Future method',
              enabled: true,
            },
          ],
        },
      ],
    });
    expect(parsed.groups[0]?.methods[0]?.kind).toBe('other');
  });

  test('fails closed on a malformed envelope and omits malformed groups', () => {
    expect(() => parseCheckoutPaymentMethods(null)).toThrow();
    expect(
      parseCheckoutPaymentMethods({
        checkoutContextId: 'checkout:1',
        groups: [{ groupId: 'bad', displayTitle: 'Bad', methods: 'not-array' }],
      }).groups
    ).toEqual([]);
  });
});
