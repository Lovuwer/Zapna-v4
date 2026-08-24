import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import { SEED_ADDRESSES } from '../api/fixtures/onboarding';
import type { ProfileFieldName } from '../features/account/profile';
import { persistStorage } from './persist';

const SEED_PROFILE = SEED_ADDRESSES[0];
export const DEFAULT_PROFILE = {
  name: SEED_PROFILE.receiverName,
  email: '',
  mobile: SEED_PROFILE.receiverPhone,
} as const;

export interface ProfileStore {
  name: string;
  email: string;
  mobile: string;
  /** Contact edit awaiting the local OTP screen; never persisted. */
  pendingMobile?: string;
  updateField(field: ProfileFieldName, value: string): void;
  beginMobileUpdate(mobile: string): void;
  confirmMobileUpdate(): void;
  cancelMobileUpdate(): void;
  reset(): void;
}

export const useProfile = create<ProfileStore>()(
  persist(
    (set) => ({
      ...DEFAULT_PROFILE,
      pendingMobile: undefined,
      updateField: (field, value) => {
        if (field === 'name') set({ name: value.trim() });
        else if (field === 'email') set({ email: value.trim() });
        else set({ mobile: value });
      },
      beginMobileUpdate: (pendingMobile) => set({ pendingMobile }),
      confirmMobileUpdate: () =>
        set((state) =>
          state.pendingMobile
            ? { mobile: state.pendingMobile, pendingMobile: undefined }
            : { pendingMobile: undefined }
        ),
      cancelMobileUpdate: () => set({ pendingMobile: undefined }),
      reset: () => set({ ...DEFAULT_PROFILE, pendingMobile: undefined }),
    }),
    {
      name: 'zapna-profile',
      storage: persistStorage,
      partialize: ({ name, email, mobile }) => ({ name, email, mobile }),
    }
  )
);
