import { useAddresses } from '../../store/addresses';
import { useAccountSettings } from '../../store/accountSettings';
import { useCart } from '../../store/cart';
import { useMembership } from '../../store/membership';
import { useOnboarding } from '../../store/onboarding';
import { useOrders } from '../../store/orders';
import { useProfile } from '../../store/profile';
import { useSearches } from '../../store/searches';
import { useSession } from '../../store/session';

/** Clears user-owned local state before routing back into onboarding. */
export function resetLocalSession(): void {
  useProfile.getState().reset();
  useAccountSettings.getState().reset();
  useOnboarding.getState().reset();
  useAddresses.getState().hydrateSeed();
  useSearches.getState().clear();
  useSession.getState().rotateCacheIdentity();
  // `reset()`, not `cancel()`: cancelling keeps the lapse date so the card can say EXPIRED (F-086),
  // and a logged-out device must come back as never-subscribed, not as somebody's lapsed member.
  useMembership.getState().reset();
  useCart.getState().clear();
  // Clear first, re-seed second, and never collapse the two. `hydrateSeed()` is a replace, but it
  // is also a network round trip: if it were the only call and the control plane were down, the
  // previous session's order history would still be on screen after sign-out. `useAddresses` above
  // can seed in one call because its seed is local and synchronous; this one cannot.
  useOrders.getState().clear();
  void useOrders.getState().hydrateSeed();
}

interface OnboardingNavigator {
  replace(path: '/onboarding/login'): void;
}

/** The single session-ending invariant: clear state before onboarding can render. */
export function endLocalSession(navigator: OnboardingNavigator): void {
  resetLocalSession();
  navigator.replace('/onboarding/login');
}
