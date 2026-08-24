import { QueryClient } from '@tanstack/react-query';

import type { PageLocation } from '../../api/landing';

export const appQueryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      staleTime: 30_000,
      gcTime: 5 * 60_000,
      refetchOnWindowFocus: false,
    },
  },
});

export function categoriesQueryKey(location: PageLocation | undefined) {
  return [
    'page',
    'categories',
    location?.lat ?? null,
    location?.lng ?? null,
  ] as const;
}
