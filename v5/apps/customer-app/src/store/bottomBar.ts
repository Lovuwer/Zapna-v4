import { create } from 'zustand';

import type { BottomBar } from '../api/envelope';

interface BottomBarStore {
  card: BottomBar | null;
  publish(card: BottomBar | null): void;
}

/**
 * Bridges Home's page response to the persistent Expo tab shell.
 *
 * It is intentionally session-memory only: persisting a campaign option would let stale content
 * survive a process restart. The server response remains the sole source of option order/content.
 */
export const useBottomBar = create<BottomBarStore>((set) => ({
  card: null,
  publish: (card) => set((state) => (state.card === card ? state : { card })),
}));
