import { afterAll, beforeEach, describe, expect, test } from 'bun:test';

import { endLocalSession, resetLocalSession } from '../session';
import { useAddresses } from '../../../store/addresses';
import { useAccountSettings } from '../../../store/accountSettings';
import { useCart } from '../../../store/cart';
import { useMembership } from '../../../store/membership';
import { useOnboarding } from '../../../store/onboarding';
import { useOrders } from '../../../store/orders';
import { useProfile } from '../../../store/profile';
import { useSearches } from '../../../store/searches';
import { useSession } from '../../../store/session';

const realFetch = globalThis.fetch;
afterAll(() => {
  globalThis.fetch = realFetch;
});

describe('logout reset', () => {
  beforeEach(() => {
    // The reset re-seeds the order history over the wire. This suite is about the local clear —
    // whether the re-seed lands is `src/store/__tests__/orders.test.ts`'s business — so the
    // control plane is held down rather than actually called.
    globalThis.fetch = ((_input: RequestInfo | URL): Promise<Response> =>
      Promise.reject(new Error('offline'))) as typeof fetch;
    resetLocalSession();
  });

  test('clears the signed-in shopping session and restores seeded local data', () => {
    const priorCacheIdentity = useSession.getState().cacheIdentity;
    useProfile.getState().updateField('name', 'Changed User');
    useProfile.getState().updateField('email', 'changed@example.com');
    useAccountSettings.getState().setChannel('whatsapp', false);
    useOnboarding.setState({ hasOnboarded: true, signedIn: true, phone: '9876543210' });
    useAddresses.setState({ addresses: [], selectedId: null, nextId: 99 });
    useSearches.getState().add({ term: 'milk' });
    useMembership.getState().join('2027-01-01');
    useCart.getState().setGstin('27AAPFU0939F1ZV');
    useOrders.setState({ nextSeq: 9 });

    resetLocalSession();

    expect(useProfile.getState()).toMatchObject({
      name: 'Demo User',
      email: '',
      mobile: '9000000000',
    });
    expect(useAccountSettings.getState().channels.whatsapp).toBe(true);
    expect(useOnboarding.getState()).toMatchObject({
      hasOnboarded: false,
      signedIn: false,
      guest: false,
      phone: '',
    });
    expect(useAddresses.getState().addresses.length).toBeGreaterThan(0);
    expect(useAddresses.getState().selectedId).not.toBeNull();
    expect(useSearches.getState().searches).toEqual([]);
    expect(useMembership.getState().active).toBe(false);
    expect(useCart.getState().gstin).toBeUndefined();
    expect(useOrders.getState()).toMatchObject({ orders: [], nextSeq: 1 });
    expect(useSession.getState().cacheIdentity).not.toBe(priorCacheIdentity);
    expect(useSession.getState()).toMatchObject({
      lastSession: null,
      lastSessionKey: null,
      lastFeeds: {},
    });
  });

  test('resets before navigating to onboarding', () => {
    useOnboarding.setState({ hasOnboarded: true, signedIn: true });
    let observedOnboardedState = true;
    let destination = '';

    endLocalSession({
      replace: (path) => {
        observedOnboardedState = useOnboarding.getState().hasOnboarded;
        destination = path;
      },
    });

    expect(observedOnboardedState).toBe(false);
    expect(destination).toBe('/onboarding/login');
  });
});
