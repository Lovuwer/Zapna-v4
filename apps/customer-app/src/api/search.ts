import { API_BASE_URL } from './config';
import type { Product } from './types';
import type { ResultFilters } from '../lib/search-filters';
import type { SearchSuggestion } from '../lib/searchSuggestions';

const DEFAULT_TIMEOUT_MS = 5_000;

export interface SearchRequestOptions {
  signal?: AbortSignal;
  timeoutMs?: number;
}

export class SearchApiError extends Error {
  constructor(public code: 'timeout') {
    super(code);
  }
}

export interface SearchLandingPage {
  pageType: 'PRE_SEARCH';
  popularSearches: string[];
  orderAgain: Product[];
  deals: {
    id: string;
    title: string;
    products: Product[];
  };
}

export interface SearchSuggestionPage {
  pageType: 'AUTO_SUGGEST';
  query: string;
  primary: SearchSuggestion[];
  more: SearchSuggestion[];
}

export interface SearchFacetOption {
  value: string;
  label: string;
  count: number;
}

export interface SearchBrowseOption {
  value: string | null;
  label: string;
  count: number;
}

/**
 * A price facet. `label` is the server's display text, rendered verbatim (SYS-20); `value` is an
 * opaque filter token the client only ever echoes back or compares for selection, never renders.
 */
export interface SearchPriceCapOption {
  value: number;
  label: string;
}

export interface SearchResultPage {
  pageType: 'SEARCH';
  query: string;
  items: Product[];
  total: number;
  offset: number;
  nextOffset: number | null;
  browse: SearchBrowseOption[];
  facets: {
    brands: SearchFacetOption[];
    priceCaps: SearchPriceCapOption[];
  };
  related: Product[];
}

export interface SearchResultsRequest extends SearchRequestOptions {
  query: string;
  offset?: number;
  limit?: number;
  browseId?: string | null;
  filters?: Partial<ResultFilters>;
}

/**
 * `AbortSignal.timeout` is not present in React Native's AbortController polyfill. Compose a
 * caller-owned signal with a hand-rolled timeout signal so hook cancellation remains distinct
 * from a retryable transport timeout.
 */
async function respond<T>(path: string, options: SearchRequestOptions = {}): Promise<T> {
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
    const response = await fetch(`${API_BASE_URL}${path}`, { signal: controller.signal });
    if (!response.ok) throw new Error(`Search request failed (${response.status})`);
    return (await response.json()) as T;
  } catch (error) {
    if (timedOut && error instanceof Error && error.name === 'AbortError') {
      throw new SearchApiError('timeout');
    }
    throw error;
  } finally {
    clearTimeout(timer);
    options.signal?.removeEventListener('abort', onCallerAbort);
  }
}

export function getSearchLanding(
  orderProductIds: readonly string[],
  options: SearchRequestOptions = {}
): Promise<SearchLandingPage> {
  return respond<SearchLandingPage>(
    `/search/landing?orderProductIds=${encodeURIComponent(orderProductIds.join(','))}`,
    options
  );
}

export function getSearchSuggestions(
  query: string,
  options: SearchRequestOptions = {}
): Promise<SearchSuggestionPage> {
  return respond<SearchSuggestionPage>(
    `/search/suggestions?query=${encodeURIComponent(query)}`,
    options
  );
}

export function getSearchResults(request: SearchResultsRequest): Promise<SearchResultPage> {
  const params = [`query=${encodeURIComponent(request.query)}`];
  if (request.offset !== undefined) params.push(`offset=${encodeURIComponent(String(request.offset))}`);
  if (request.limit !== undefined) params.push(`limit=${encodeURIComponent(String(request.limit))}`);
  if (request.browseId !== undefined && request.browseId !== null) {
    params.push(`browseId=${encodeURIComponent(request.browseId)}`);
  }
  if (request.filters !== undefined) {
    params.push(`filters=${encodeURIComponent(JSON.stringify(request.filters))}`);
  }

  return respond<SearchResultPage>(`/search/results?${params.join('&')}`, {
    signal: request.signal,
    timeoutMs: request.timeoutMs,
  });
}
