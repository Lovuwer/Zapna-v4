import { useCallback, useEffect, useRef, useState } from 'react';
import {
  getSearchLanding,
  getSearchResults,
  getSearchSuggestions,
  type SearchLandingPage,
  type SearchResultPage,
  type SearchSuggestionPage,
} from '../../api/search';
import type { ResultFilters } from '../../lib/search-filters';

export type SearchFailure = 'timeout' | 'unavailable';
export type SearchLoadStatus = 'idle' | 'loading' | 'ready' | 'error';

export interface SearchLoadable<T> {
  status: SearchLoadStatus;
  data: T | null;
  error: SearchFailure | null;
}

const idleState = <T,>(): SearchLoadable<T> => ({ status: 'idle', data: null, error: null });

function failureOf(error: unknown): SearchFailure {
  return error instanceof Error && 'code' in error && error.code === 'timeout'
    ? 'timeout'
    : 'unavailable';
}

function isCancellation(error: unknown): boolean {
  return error instanceof Error && error.name === 'AbortError';
}

function useSearchRequest<T>(
  loader: (signal: AbortSignal) => Promise<T>,
  enabled: boolean,
  debounceMs = 0
): [SearchLoadable<T>, () => void, React.Dispatch<React.SetStateAction<SearchLoadable<T>>>] {
  const [state, setState] = useState<SearchLoadable<T>>(idleState);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    if (!enabled) {
      setState(idleState());
      return;
    }

    const controller = new AbortController();
    let active = true;
    setState({ status: 'loading', data: null, error: null });
    const timer = setTimeout(() => {
      loader(controller.signal)
        .then((data) => {
          if (active) setState({ status: 'ready', data, error: null });
        })
        .catch((error: unknown) => {
          if (active && !isCancellation(error)) {
            setState({ status: 'error', data: null, error: failureOf(error) });
          }
        });
    }, debounceMs);

    return () => {
      active = false;
      clearTimeout(timer);
      controller.abort();
    };
  }, [attempt, debounceMs, enabled, loader]);

  const retry = useCallback(() => setAttempt((value) => value + 1), []);
  return [state, retry, setState];
}

export function useSearchLanding(orderProductIdsKey: string) {
  const load = useCallback(
    (signal: AbortSignal) =>
      getSearchLanding(orderProductIdsKey ? orderProductIdsKey.split(',') : [], { signal }),
    [orderProductIdsKey]
  );
  const [state, retry] = useSearchRequest<SearchLandingPage>(load, true);
  return { ...state, retry };
}

export function useSearchSuggestions(query: string, enabled: boolean) {
  const load = useCallback(
    (signal: AbortSignal) => getSearchSuggestions(query, { signal }),
    [query]
  );
  const [state, retry] = useSearchRequest<SearchSuggestionPage>(load, enabled, 200);
  return { ...state, retry };
}

interface SearchResultsInput {
  query: string;
  filters: ResultFilters;
  browseId: string | null;
  enabled: boolean;
}

export function useSearchResults({ query, filters, browseId, enabled }: SearchResultsInput) {
  const loadFirstPage = useCallback(
    (signal: AbortSignal) =>
      getSearchResults({ query, filters, browseId, signal }),
    [browseId, filters, query]
  );
  const [state, retry, setState] = useSearchRequest<SearchResultPage>(loadFirstPage, enabled);
  const [loadingMore, setLoadingMore] = useState(false);
  const [loadMoreError, setLoadMoreError] = useState(false);
  const paginationController = useRef<AbortController | null>(null);
  const paginationGeneration = useRef(0);

  useEffect(() => {
    paginationGeneration.current += 1;
    paginationController.current?.abort();
    setLoadingMore(false);
    setLoadMoreError(false);
  }, [loadFirstPage]);

  useEffect(() => () => paginationController.current?.abort(), []);

  const loadMore = useCallback(async () => {
    if (
      state.status !== 'ready' ||
      !state.data?.nextOffset ||
      loadingMore ||
      paginationController.current
    ) {
      return;
    }
    const controller = new AbortController();
    const generation = paginationGeneration.current;
    paginationController.current = controller;
    setLoadingMore(true);
    setLoadMoreError(false);
    try {
      const next = await getSearchResults({
        query,
        filters,
        browseId,
        offset: state.data.nextOffset,
        signal: controller.signal,
      });
      setState((current) => {
        if (
          generation !== paginationGeneration.current ||
          current.status !== 'ready' ||
          !current.data
        ) {
          return current;
        }
        const seen = new Set(current.data.items.map((product) => product.id));
        return {
          status: 'ready',
          error: null,
          data: {
            ...next,
            items: [
              ...current.data.items,
              ...next.items.filter((product) => !seen.has(product.id)),
            ],
          },
        };
      });
    } catch (error) {
      if (!isCancellation(error)) setLoadMoreError(true);
    } finally {
      if (paginationController.current === controller) {
        setLoadingMore(false);
        paginationController.current = null;
      }
    }
  }, [browseId, filters, loadingMore, query, setState, state]);

  return {
    ...state,
    retry,
    loadMore,
    loadingMore,
    loadMoreError,
  };
}
