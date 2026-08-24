import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import {
  DEFAULT_RECOMMENDATION_CHANNELS,
  type RecommendationChannel,
} from '../features/account/settings';
import { persistStorage } from './persist';

interface AccountSettingsStore {
  channels: Record<RecommendationChannel, boolean>;
  setChannel(channel: RecommendationChannel, enabled: boolean): void;
  reset(): void;
}

export const useAccountSettings = create<AccountSettingsStore>()(
  persist(
    (set) => ({
      channels: DEFAULT_RECOMMENDATION_CHANNELS,
      setChannel: (channel, enabled) =>
        set((state) => ({ channels: { ...state.channels, [channel]: enabled } })),
      reset: () => set({ channels: DEFAULT_RECOMMENDATION_CHANNELS }),
    }),
    { name: 'zapna-account-settings', storage: persistStorage }
  )
);
