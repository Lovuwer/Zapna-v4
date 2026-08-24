import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import {
  getSearchLanding,
  getSearchResults,
  getSearchSuggestions,
} from '../search';
import { handle } from '../../../server/index';

const realFetch = globalThis.fetch;
let latencyMin = 0;
let latencyMax = 0;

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

afterEach(() => {
  setLatency(0, 0);
  globalThis.fetch = realFetch;
});

beforeEach(() => {
  globalThis.fetch = mockFetch as typeof fetch;
});

describe('Search endpoint-shaped responses', () => {
  test('pre-search preserves order-again order and returns a deals rail', async () => {
    const page = await getSearchLanding(['body-wash', 'salted-chips']);

    expect(page.pageType).toBe('PRE_SEARCH');
    expect(page.orderAgain.map((product) => product.id)).toEqual(['body-wash', 'salted-chips']);
    expect(page.deals).toMatchObject({
      id: 'cleaners-repellents',
      title: 'Top deals on cleaning essentials',
    });
    expect(page.deals.products.length).toBeGreaterThan(0);
  });

  test('auto-suggest returns a nested category suggestion in server order', async () => {
    const page = await getSearchSuggestions('snacks');
    const category = [...page.primary, ...page.more].find(
      (suggestion) => suggestion.collectionId === 'snacks-drinks'
    );

    expect(page.pageType).toBe('AUTO_SUGGEST');
    expect(category?.children?.length).toBeGreaterThan(0);
    expect(page.primary).toHaveLength(1);
    expect(page.more.length).toBeGreaterThan(0);
  });

  test('alias-backed unbranded products remain visible in auto-suggest', async () => {
    const page = await getSearchSuggestions('sprite z');

    expect(
      [...page.primary, ...page.more].some((suggestion) => suggestion.productId === 'lime-soda')
    ).toBe(true);
  });

  test('results paginate deterministically without duplicate products', async () => {
    const first = await getSearchResults({ query: 'snacks', limit: 6 });
    const second = await getSearchResults({
      query: 'snacks',
      offset: first.nextOffset ?? 0,
      limit: 6,
    });

    expect(first.pageType).toBe('SEARCH');
    expect(first.items).toHaveLength(6);
    expect(first.total).toBeGreaterThan(first.items.length);
    expect(first.nextOffset).toBe(6);
    expect(second.items.every((item) => !first.items.some((firstItem) => firstItem.id === item.id))).toBe(true);
  });

  test('a narrow screenshot query returns local equivalents plus a separate related rail', async () => {
    const page = await getSearchResults({ query: 'Sprite Zero' });

    expect(page.items[0]?.id).toBe('lime-soda');
    expect(page.related.length).toBeGreaterThan(0);
    expect(page.related.every((item) => !page.items.some((result) => result.id === item.id))).toBe(true);
  });

  test('result metadata drives browse tabs and brand facets', async () => {
    const page = await getSearchResults({ query: 'snacks', limit: 100 });
    const chips = page.browse.find((option) => option.value === 'chips-namkeens');

    expect(page.browse[0]).toMatchObject({ value: null, label: 'All' });
    expect(chips?.count).toBeGreaterThan(0);

    const chipsPage = await getSearchResults({
      query: 'snacks',
      browseId: chips?.value,
      limit: 100,
    });
    const brand = chipsPage.facets.brands[0];
    expect(brand?.count).toBeGreaterThan(0);

    const narrowed = await getSearchResults({
      query: 'snacks',
      browseId: chips?.value,
      filters: { brand: brand?.value ?? null },
      limit: 100,
    });
    expect(narrowed.items.length).toBeGreaterThan(0);
    expect(narrowed.items.every((item) => item.subcategoryId === chips?.value)).toBe(true);
    expect(narrowed.items.every((item) => item.brand === brand?.value)).toBe(true);
  });

  test('distinguishes caller cancellation from a retryable timeout', async () => {
    setLatency(40, 40);
    const controller = new AbortController();
    const cancelled = getSearchSuggestions('chips', { signal: controller.signal });
    controller.abort();

    await expect(cancelled).rejects.toMatchObject({ name: 'AbortError' });
    await expect(
      getSearchResults({ query: 'chips', timeoutMs: 1 })
    ).rejects.toMatchObject({ code: 'timeout' });
  });
});
