import { create } from 'zustand';

export type SearchSurfaceMode = 'idle' | 'suggest' | 'results';

export interface SearchSurfaceOwner {
  id: string;
  mode: SearchSurfaceMode;
}

interface SearchSurfaceStore {
  mode: SearchSurfaceMode;
  owners: SearchSurfaceOwner[];
  mount(id: string, mode: SearchSurfaceMode): void;
  update(id: string, mode: SearchSurfaceMode): void;
  unmount(id: string): void;
}

let nextOwnerId = 0;

export function createSearchSurfaceOwner(): string {
  nextOwnerId += 1;
  return `search-surface-${nextOwnerId}`;
}

function visibleMode(owners: SearchSurfaceOwner[]): SearchSurfaceMode {
  return owners.length > 0 ? owners[owners.length - 1].mode : 'idle';
}

/** Bridges Search's page state to global chrome without coupling either renderer. */
export const useSearchSurface = create<SearchSurfaceStore>((set) => ({
  mode: 'idle',
  owners: [],
  mount: (id, mode) =>
    set((state) => {
      const existingIndex = state.owners.findIndex((owner) => owner.id === id);
      const owners =
        existingIndex === -1
          ? [...state.owners, { id, mode }]
          : state.owners.map((owner) => (owner.id === id ? { ...owner, mode } : owner));
      return { owners, mode: visibleMode(owners) };
    }),
  update: (id, mode) =>
    set((state) => {
      if (!state.owners.some((owner) => owner.id === id)) return state;
      const owners = state.owners.map((owner) => (owner.id === id ? { ...owner, mode } : owner));
      return { owners, mode: visibleMode(owners) };
    }),
  unmount: (id) =>
    set((state) => {
      const owners = state.owners.filter((owner) => owner.id !== id);
      return { owners, mode: visibleMode(owners) };
    }),
}));
