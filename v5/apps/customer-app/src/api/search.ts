import { DEFAULT_FILTERS, type ResultFilters } from '../lib/search-filters';
import {
  buildSuggestions,
  type SearchSuggestion,
} from '../lib/searchSuggestions';
import { searchProductPage, searchProducts } from './catalog';
import type { Product } from './types';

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

function throwIfAborted(signal?: AbortSignal): void {
  if (signal?.aborted) {
    if (signal.reason !== undefined) throw signal.reason;
    const error = new Error('Request aborted');
    error.name = 'AbortError';
    throw error;
  }
}

export async function getSearchLanding(
  _orderProductIds: readonly string[],
  options: SearchRequestOptions = {},
): Promise<SearchLandingPage> {
  throwIfAborted(options.signal);
  return {
    pageType: 'PRE_SEARCH',
    popularSearches: [],
    orderAgain: [],
    deals: { id: 'phase1-catalog', title: 'Available now', products: [] },
  };
}

export async function getSearchSuggestions(
  query: string,
  options: SearchRequestOptions = {},
): Promise<SearchSuggestionPage> {
  throwIfAborted(options.signal);
  const products = await searchProducts(query);
  throwIfAborted(options.signal);
  const groups = buildSuggestions(query, products, [], {
    productsAreMatches: true,
  });
  return {
    pageType: 'AUTO_SUGGEST',
    query,
    primary: groups.primary,
    more: groups.more,
  };
}

export async function getSearchResults(
  request: SearchResultsRequest,
): Promise<SearchResultPage> {
  throwIfAborted(request.signal);
  const offset = Math.max(0, request.offset ?? 0);
  const limit = Math.max(1, request.limit ?? 24);
  const filters = { ...DEFAULT_FILTERS, ...request.filters };
  const page = await searchProductPage(request.query, {
    offset,
    limit,
    categoryId: request.browseId,
    sort: filters.sort,
    brand: filters.brand,
    maxPrice: filters.maxPrice,
    bestseller: filters.bestseller,
  });
  throwIfAborted(request.signal);
  const nextOffset = page.page.has_more && page.page.next_cursor !== null
    ? Number(page.page.next_cursor)
    : null;

  return {
    pageType: 'SEARCH',
    query: request.query,
    items: page.products,
    total: page.total,
    offset,
    nextOffset,
    browse: page.browse,
    facets: page.facets,
    related: [],
  };
}
