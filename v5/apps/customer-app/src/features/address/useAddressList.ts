import { useCallback, useEffect, useState } from 'react';
import { getAddressList, AddressApiError } from '../../api/address';
import { addressQueryKey, type AddressList, type AddressScope } from '../../api/address-contract';

/**
 * Client query layer for the address book — `saved-address.md:1188` ("client query layer: no").
 *
 * Follows `useSearchData.ts` rather than introducing React Query: the branch has no such dependency,
 * and one screen does not justify adding one. Retries are manual by design — privacy contract
 * `saved-address.md:1213` requires that mutations never retry automatically, and a read that
 * silently re-fires is the same failure shape on a PII endpoint.
 */

export type AddressLoadStatus = 'idle' | 'loading' | 'ready' | 'error';
export type AddressFailure = 'timeout' | 'unavailable';

export interface AddressListState {
  status: AddressLoadStatus;
  data: AddressList | null;
  error: AddressFailure | null;
}

const idleState = (): AddressListState => ({ status: 'idle', data: null, error: null });

function failureOf(error: unknown): AddressFailure {
  return error instanceof AddressApiError && error.code === 'timeout' ? 'timeout' : 'unavailable';
}

function isCancellation(error: unknown): boolean {
  return error instanceof Error && error.name === 'AbortError';
}

export function useAddressList(scope: AddressScope | null) {
  const [state, setState] = useState<AddressListState>(idleState);
  const [attempt, setAttempt] = useState(0);

  // The query key is the effect's identity, so a scope change refetches and an equivalent scope
  // object does not. It holds opaque values only, which is what makes it safe to keep in state.
  const key = scope ? addressQueryKey(scope).join('|') : null;

  useEffect(() => {
    if (!scope || !key) {
      setState(idleState());
      return;
    }

    const controller = new AbortController();
    let active = true;
    setState({ status: 'loading', data: null, error: null });

    getAddressList(scope, { signal: controller.signal })
      .then((data) => {
        if (active) setState({ status: 'ready', data, error: null });
      })
      .catch((error: unknown) => {
        if (active && !isCancellation(error)) {
          setState({ status: 'error', data: null, error: failureOf(error) });
        }
      });

    return () => {
      active = false;
      controller.abort();
    };
    // `scope` is intentionally not a dependency: `key` is its opaque projection, and depending on the
    // object itself would refetch on every render that rebuilds it.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [attempt, key]);

  const retry = useCallback(() => setAttempt((value) => value + 1), []);

  return { ...state, retry };
}
