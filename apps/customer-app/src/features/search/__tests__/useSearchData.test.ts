import React from 'react';
import TestRenderer, { act, type ReactTestRenderer } from 'react-test-renderer';
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { handle } from '../../../../server/index';
import { DEFAULT_FILTERS } from '../../../lib/search-filters';
import { useSearchResults } from '../useSearchData';

(globalThis as typeof globalThis & { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

type HookValue = ReturnType<typeof useSearchResults>;
let latest: HookValue | null = null;
let renderer: ReactTestRenderer | null = null;

function Harness({ query }: { query: string }) {
  latest = useSearchResults({
    query,
    filters: DEFAULT_FILTERS,
    browseId: null,
    enabled: true,
  });
  return null;
}

const wait = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

const realFetch = globalThis.fetch;
let latencyMin = 300;
let latencyMax = 600;

function setLatency(min: number, max: number): void {
  latencyMin = min;
  latencyMax = max;
}

function abortError(): Error {
  const error = new Error('The request was cancelled');
  error.name = 'AbortError';
  return error;
}

function mockFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const url = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
  const signal = init?.signal;
  const delay = latencyMin + Math.random() * (latencyMax - latencyMin);
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      reject(abortError());
      return;
    }
    const timer = setTimeout(() => {
      signal?.removeEventListener('abort', onAbort);
      handle(new Request(url, { ...init, signal })).then(resolve, reject);
    }, delay);
    const onAbort = () => {
      clearTimeout(timer);
      signal?.removeEventListener('abort', onAbort);
      reject(abortError());
    };
    signal?.addEventListener('abort', onAbort, { once: true });
  });
}

/**
 * Polls for a condition instead of sleeping a fixed duration.
 *
 * The debounce here is real time, so a flat `wait(30)` assumes the machine schedules the
 * timer promptly. Under load — an emulator and a bundler running alongside the suite — it
 * does not, and this test failed roughly four runs in five while the code under test was
 * perfectly correct. A flaky gate is worse than no gate: it trains you to ignore red.
 */
async function waitUntil(predicate: () => boolean, timeoutMs = 2000): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  while (!predicate()) {
    if (Date.now() > deadline) throw new Error('waitUntil timed out');
    await act(async () => wait(10));
  }
}

function current(): HookValue {
  if (!latest) throw new Error('Search hook did not render');
  return latest;
}

afterEach(() => {
  if (renderer) act(() => renderer?.unmount());
  renderer = null;
  latest = null;
  setLatency(300, 600);
  globalThis.fetch = realFetch;
});

beforeEach(() => {
  globalThis.fetch = mockFetch as typeof fetch;
});

describe('useSearchResults request ownership', () => {
  test('an in-flight next page cannot append after the query changes', async () => {
    setLatency(0, 0);

    act(() => {
      renderer = TestRenderer.create(React.createElement(Harness, { query: 'snacks' }));
    });
    await waitUntil(() => latest?.status === 'ready');
    expect(current().status).toBe('ready');
    expect(current().data?.nextOffset).not.toBeNull();

    setLatency(60, 60);
    let pendingPage: Promise<void> | undefined;
    act(() => {
      pendingPage = current().loadMore();
    });

    act(() => {
      renderer?.update(React.createElement(Harness, { query: 'Shower Gel' }));
    });
    await act(async () => {
      await wait(100);
      await pendingPage;
    });

    expect(current().status).toBe('ready');
    expect(current().data?.query).toBe('Shower Gel');
    expect(current().data?.items.map((product) => product.id)).toEqual(['body-wash']);

  });
});
