// src/store/searches.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { persistStorage } from './persist';
import { pushSearch, type PastSearch } from '../lib/searchHistory';

export interface SearchStore {
  searches: PastSearch[];
  add(entry: PastSearch): void;
  clear(): void;
}

export const useSearches = create<SearchStore>()(
  persist(
    (set, get) => ({
      searches: [],
      add: (entry) => set({ searches: pushSearch(get().searches, entry) }),
      clear: () => set({ searches: [] }),
    }),
    { name: 'zapna-searches', storage: persistStorage }
  )
);
