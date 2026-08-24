// src/store/sheetPresence.ts
import { create } from 'zustand';

/**
 * Counts open backdrop bottom-sheets (PDP/variant). The cart pill hides while any are
 * open — the sheet owns the bottom edge and has its own cart affordances.
 */
interface SheetPresence {
  count: number;
  acquire(): void;
  release(): void;
}

export const useSheetPresence = create<SheetPresence>((set) => ({
  count: 0,
  acquire: () => set((s) => ({ count: s.count + 1 })),
  release: () => set((s) => ({ count: Math.max(0, s.count - 1) })),
}));
