export type ResultSort = 'relevance' | 'price_asc' | 'price_desc' | 'discount';

export interface ResultFilters {
  sort: ResultSort;
  bestseller: boolean;
  brand: string | null;
  /** An opaque filter token echoed back to the server; never rendered as money. */
  maxPrice: number | null;
}

export const DEFAULT_FILTERS: ResultFilters = {
  sort: 'relevance',
  bestseller: false,
  brand: null,
  maxPrice: null,
};

// Applying these filters is server work and lives in `server/search.ts`. Ranking by discount
// needs a price/MRP percentage, and SYS-20 keeps every money derivation behind the boundary —
// so only the selection the user made travels from the device, never the arithmetic.
