import { useQuery } from '@tanstack/react-query';

import { getCheckoutPaymentMethods } from '../../api/payment-methods';

export function cartPaymentMethodsQueryKey(
  cacheIdentity: string,
  cartId: string | undefined
): readonly ['cart', 'payment-methods', string, string | null] {
  return ['cart', 'payment-methods', cacheIdentity, cartId ?? null];
}

/** Payment-owned query; Cart never eagerly fetches or mirrors this server list. */
export function useCheckoutPaymentMethods(
  cacheIdentity: string,
  cartId: string | undefined
) {
  return useQuery({
    queryKey: cartPaymentMethodsQueryKey(cacheIdentity, cartId),
    enabled: cartId !== undefined,
    queryFn: ({ signal }) =>
      getCheckoutPaymentMethods(
        { cacheIdentity, cartId: cartId! },
        { signal }
      ),
    staleTime: 30_000,
  });
}
