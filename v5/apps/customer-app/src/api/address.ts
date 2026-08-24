import { API_BASE_URL } from './config';
import {
  ADDRESS_LIST_ROUTE,
  normalizeAddressList,
  type AddressList,
  type AddressScope,
} from './address-contract';

/**
 * Address-book transport (`docs/live-blueprint/saved-address.md` §B).
 *
 * Uses global `fetch`, never `expo/fetch` — that import pulls react-native in and Bun rejects the
 * Flow syntax when the test file loads. Validation is not duplicated here: `normalizeAddressList`
 * is the single implementation and lives with the recovered contract in `server/address.ts`.
 */

const DEFAULT_TIMEOUT_MS = 10_000;

export class AddressApiError extends Error {
  constructor(readonly code: 'timeout' | 'unavailable') {
    super(`Address request failed (${code})`);
    this.name = 'AddressApiError';
  }
}

export interface AddressRequestOptions {
  signal?: AbortSignal;
  timeoutMs?: number;
}

/**
 * Builds the query from opaque scope values only. There is no personal field to omit because
 * `AddressScope` cannot carry one (`saved-address.md:1214`).
 */
function addressListPath(scope: AddressScope): string {
  const query = new URLSearchParams({
    entityId: scope.entityId,
    entityType: scope.entityType,
    ...(scope.marketPlaceId ? { marketPlaceId: scope.marketPlaceId } : {}),
  });
  return `${ADDRESS_LIST_ROUTE}?${query.toString()}`;
}

/**
 * Reads one page of saved addresses.
 *
 * Deliberately has no `loadMore`. The response carries `pagination_key` (`messages.proto:11775`), but
 * the *request* parameter that consumes it is not in the recovered contract — `saved-address.md:241`
 * documents only `entityId`, `entityType` and `marketPlaceId`. Naming a cursor parameter would be
 * inventing wire surface, so pagination stays unimplemented until the contract is captured.
 */
export async function getAddressList(
  scope: AddressScope,
  options: AddressRequestOptions = {}
): Promise<AddressList> {
  const controller = new AbortController();
  let timedOut = false;
  const onCallerAbort = () => controller.abort();
  if (options.signal?.aborted) controller.abort();
  else options.signal?.addEventListener('abort', onCallerAbort, { once: true });

  const timer = setTimeout(() => {
    timedOut = true;
    controller.abort();
  }, options.timeoutMs ?? DEFAULT_TIMEOUT_MS);

  try {
    const response = await fetch(`${API_BASE_URL}${addressListPath(scope)}`, {
      signal: controller.signal,
    });
    // The status is deliberately not interpolated into the message: an address error string can end
    // up in a log, and only the code is safe to carry (`saved-address.md:1222`).
    if (!response.ok) throw new AddressApiError('unavailable');
    return normalizeAddressList(await response.json());
  } catch (error) {
    if (timedOut && error instanceof Error && error.name === 'AbortError') {
      throw new AddressApiError('timeout');
    }
    throw error;
  } finally {
    clearTimeout(timer);
    options.signal?.removeEventListener('abort', onCallerAbort);
  }
}
