import { afterEach, describe, expect, test } from 'bun:test';
import { AddressApiError, getAddressList } from '../address';

const realFetch = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = realFetch;
});

const scope = { entityId: 'opaque-entity', entityType: 'CUSTOMER' };

function stubFetch(handler: (url: string, init: RequestInit) => Promise<Response>) {
  const calls: string[] = [];
  globalThis.fetch = ((url: string, init: RequestInit = {}) => {
    calls.push(String(url));
    return handler(String(url), init);
  }) as typeof fetch;
  return calls;
}

function jsonResponse(body: unknown, ok = true): Promise<Response> {
  return Promise.resolve({
    ok,
    status: ok ? 200 : 500,
    json: () => Promise.resolve(body),
  } as Response);
}

/** Rejects the way `fetch` does when its signal aborts, so timeout handling is exercised for real. */
function abortingFetch(_url: string, init: RequestInit): Promise<Response> {
  return new Promise((_resolve, reject) => {
    init.signal?.addEventListener('abort', () => {
      const error = new Error('aborted');
      error.name = 'AbortError';
      reject(error);
    });
  });
}

describe('address transport', () => {
  test('sends opaque scope only, and no personal value reaches the URL', async () => {
    const calls = stubFetch(() =>
      jsonResponse({ addresses: [{ id: 'opaque-a', actual_address: { contact_name: 'Synthetic' } }] })
    );

    const list = await getAddressList({ ...scope, marketPlaceId: 'mp-1' });

    expect(list.records.map((r) => r.id)).toEqual(['opaque-a']);
    const url = calls[0]!;
    expect(url).toContain('/addresses?');
    expect(url).toContain('entityId=opaque-entity');
    expect(url).toContain('entityType=CUSTOMER');
    expect(url).toContain('marketPlaceId=mp-1');
    // The response carried a contact name; the request must not echo anything personal back.
    for (const personal of ['Synthetic', 'contact_name']) {
      expect(url).not.toContain(personal);
    }
  });

  test('omits an absent marketPlaceId rather than sending an empty parameter', async () => {
    const calls = stubFetch(() => jsonResponse({ addresses: [] }));
    await getAddressList(scope);
    expect(calls[0]).not.toContain('marketPlaceId');
  });

  test('an empty list is a valid answer, not an error', async () => {
    stubFetch(() => jsonResponse({ addresses: [] }));
    const list = await getAddressList(scope);
    expect(list.isEmpty).toBe(true);
    expect(list.records).toEqual([]);
  });

  test('a failed response raises a coded error that carries no status or detail', async () => {
    stubFetch(() => jsonResponse({}, false));
    try {
      await getAddressList(scope);
      throw new Error('expected a rejection');
    } catch (error) {
      expect(error).toBeInstanceOf(AddressApiError);
      expect((error as AddressApiError).code).toBe('unavailable');
      // A message that ends up in a log must not carry upstream detail.
      expect((error as AddressApiError).message).toBe('Address request failed (unavailable)');
      expect((error as AddressApiError).message).not.toContain('500');
    }
  });

  test('a timeout is reported as a timeout, not as unavailable', async () => {
    stubFetch(abortingFetch);
    try {
      await getAddressList(scope, { timeoutMs: 1 });
      throw new Error('expected a rejection');
    } catch (error) {
      expect(error).toBeInstanceOf(AddressApiError);
      expect((error as AddressApiError).code).toBe('timeout');
    }
  });

  test('a caller-initiated abort propagates as cancellation, not as a failure', async () => {
    stubFetch(abortingFetch);
    const controller = new AbortController();
    const pending = getAddressList(scope, { signal: controller.signal });
    controller.abort();

    try {
      await pending;
      throw new Error('expected a rejection');
    } catch (error) {
      // Must stay an AbortError so the hook can distinguish cancellation from an error state.
      expect(error).not.toBeInstanceOf(AddressApiError);
      expect((error as Error).name).toBe('AbortError');
    }
  });
});
