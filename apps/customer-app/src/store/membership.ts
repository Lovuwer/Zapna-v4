import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { persistStorage } from './persist';

export interface MembershipStore {
  active: boolean;
  /**
   * ISO date the membership renews on, kept after `cancel()` as the date it lapsed on.
   *
   * Its absence is the only signal that separates *never subscribed* from *expired* (F-086) — a
   * brand-new account used to be shown a red EXPIRED badge. Clearing it on cancel, as this store
   * used to, would make a lapsed member look brand-new again.
   */
  renewsAt?: string;
  join(renewsAt?: string): void;
  cancel(): void;
  /** Logout only — back to the never-subscribed default, history and all. */
  reset(): void;
}

export const useMembership = create<MembershipStore>()(
  persist(
    (set) => ({
      active: false,
      renewsAt: undefined,
      join: (renewsAt) => set({ active: true, renewsAt }),
      cancel: () => set({ active: false }),
      reset: () => set({ active: false, renewsAt: undefined }),
    }),
    { name: 'zapna-membership', storage: persistStorage }
  )
);
