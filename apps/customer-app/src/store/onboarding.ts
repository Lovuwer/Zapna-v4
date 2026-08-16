// src/store/onboarding.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { persistStorage } from './persist';

export interface OnboardingStore {
  /** True once the user has reached the tabs through the flow (or skipped it). */
  hasOnboarded: boolean;
  /** Signed in vs. continued as guest. Purely cosmetic today; no auth exists. */
  signedIn: boolean;
  guest: boolean;
  /** The ten digits the phone screen collected — the OTP screen's "Sent to" line reads
   *  it back. Session-only: a number typed into a fake login is never persisted. */
  phone: string;
  /** Set once the user has answered (or been shown) the notification prompt. */
  notifPrimingSeen: boolean;
  /** Foreground-location permission was granted at least once. Drives Location STATE A/B. */
  locationGranted: boolean;
  /** Rehydration flag — the root layout holds the splash until this is true. */
  _hydrated: boolean;

  setPhone(phone: string): void;
  signIn(): void;
  skip(): void;
  grantLocation(): void;
  markNotifSeen(): void;
  complete(): void;
  /** Dev only — replays the flow on the next launch. */
  reset(): void;
}

export const useOnboarding = create<OnboardingStore>()(
  persist(
    (set) => ({
      hasOnboarded: false,
      signedIn: false,
      guest: false,
      phone: '',
      notifPrimingSeen: false,
      locationGranted: false,
      _hydrated: false,
      setPhone: (phone) => set({ phone }),
      signIn: () => set({ signedIn: true, guest: false }),
      skip: () => set({ guest: true, signedIn: false }),
      grantLocation: () => set({ locationGranted: true }),
      markNotifSeen: () => set({ notifPrimingSeen: true }),
      complete: () => set({ hasOnboarded: true }),
      reset: () =>
        set({
          hasOnboarded: false,
          signedIn: false,
          guest: false,
          phone: '',
          notifPrimingSeen: false,
          locationGranted: false,
        }),
    }),
    {
      name: 'zapna-onboarding',
      storage: persistStorage,
      // `_hydrated` is runtime-only: persisting it would rehydrate as `true` before
      // the store has actually rehydrated, and the gate would race the splash.
      partialize: (s) => ({
        hasOnboarded: s.hasOnboarded,
        signedIn: s.signedIn,
        guest: s.guest,
        notifPrimingSeen: s.notifPrimingSeen,
        locationGranted: s.locationGranted,
      }),
      onRehydrateStorage: () => () => {
        useOnboarding.setState({ _hydrated: true });
      },
    }
  )
);
