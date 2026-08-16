import { useMemo } from 'react';

import { useSelectedAddress } from '../../store/addresses';
import { useCartReconciliation } from './cartQuery';

/** Global lifecycle owner so cart reconciliation never depends on a particular route mounting. */
export function CartReconciliationHost() {
  const address = useSelectedAddress();
  const coordinates = useMemo(
    () =>
      address &&
      Number.isFinite(address.lat) &&
      Number.isFinite(address.lng)
        ? { lat: address.lat, lng: address.lng }
        : undefined,
    [address]
  );

  useCartReconciliation(coordinates);
  return null;
}
