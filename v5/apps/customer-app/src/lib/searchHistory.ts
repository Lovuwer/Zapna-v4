// src/lib/searchHistory.ts
// "Your past searches" chips: newest-first, case-insensitively deduped, capped.

export interface PastSearch {
  term: string;
  /** Fixture image path of the product that was opened for this term, if any. */
  image?: string;
  /** Needed alongside `image` to resolve the bundled asset. */
  productId?: string;
}

export const MAX_PAST_SEARCHES = 8;

/** Prepend `entry`, dropping older entries with the same term (newest wins). */
export function pushSearch(
  list: PastSearch[],
  entry: PastSearch,
  max: number = MAX_PAST_SEARCHES
): PastSearch[] {
  const term = entry.term.trim();
  if (!term) return list;
  const next = [
    { ...entry, term },
    ...list.filter((s) => s.term.toLowerCase() !== term.toLowerCase()),
  ];
  return next.slice(0, max);
}
