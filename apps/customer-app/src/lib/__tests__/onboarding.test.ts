// src/lib/__tests__/onboarding.test.ts
import { beforeEach, describe, expect, test } from 'bun:test';
import { STORE } from '../../api/store';
import { WORLD, WORLD_CENTRE } from '../../api/fixtures/mapWorld';
import {
  FAKE_CURRENT,
  RECENT_SEARCHES,
  SEED_ADDRESSES,
} from '../../api/fixtures/onboarding';
import { useOnboarding } from '../../store/onboarding';
import { useAddresses } from '../../store/addresses';
import {
  latLngToWorld,
  nearestPlace,
  worldToLatLng,
} from '../fakeGeocode';
import { formatDistance } from '../geo';
import { isServiceable, type LatLng } from '../serviceability';

const at = (lat: number, lng: number): LatLng => ({ lat, lng });

describe('onboarding fixture geography (blueprint §3.1 — non-negotiable)', () => {
  test('every address onboarding can hand the app is inside the delivery radius', () => {
    // An unserviceable fixture would let onboarding select an address the cart then
    // refuses — the flow would "succeed" straight into a dead shopping surface.
    for (const a of SEED_ADDRESSES) {
      expect(isServiceable(STORE, a)).toBe(true);
    }
    for (const r of RECENT_SEARCHES) {
      expect(isServiceable(STORE, r)).toBe(true);
    }
    expect(isServiceable(STORE, FAKE_CURRENT)).toBe(true);
  });

  test('the seed address is what the fake current-location fix lands on', () => {
    expect(formatDistance(FAKE_CURRENT, SEED_ADDRESSES[0])).toBe('10 m');
  });

  test('the map pin projects back onto the store, and its centre is serviceable', () => {
    const centre = worldToLatLng(WORLD_CENTRE);
    expect(centre.lat).toBeCloseTo(STORE.lat, 6);
    expect(centre.lng).toBeCloseTo(STORE.lng, 6);
    expect(isServiceable(STORE, centre)).toBe(true);
    expect(latLngToWorld(centre)[0]).toBeCloseTo(WORLD_CENTRE[0], 6);
    expect(latLngToWorld(centre)[1]).toBeCloseTo(WORLD_CENTRE[1], 6);
  });

  test('the pin snaps to the nearest fixture POI, not the first one', () => {
    expect(nearestPlace(WORLD_CENTRE).name).toBe('Chungam');
    expect(nearestPlace([950, 580]).name).toBe('Marian Residency');
    expect(nearestPlace([705, 1395])).toMatchObject({
      name: 'Kanjikuzhy Junction',
      sub: 'Kanjikuzhi, Kottayam, Kerala',
    });
  });

  test('every pin the map can produce is serviceable — all four corners included', () => {
    // At 0.9 m per world unit the whole world sits within ~0.9 km of the store, so the
    // map cannot hand the cart an address serviceability then refuses. (The blueprint's
    // "far southern edge falls outside the 6 km radius" is wrong by ~9x — see
    // fakeGeocode.ts.) If the projection is ever rescaled, this test is the tripwire.
    for (const corner of [
      [0, 0],
      [WORLD.width, 0],
      [0, WORLD.height],
      [WORLD.width, WORLD.height],
    ] as const) {
      expect(isServiceable(STORE, worldToLatLng(corner))).toBe(true);
    }
  });
});

describe('formatDistance (the APK rule verbatim)', () => {
  test('under a kilometre reads as whole metres', () => {
    expect(formatDistance(at(9.5916, 76.5222), at(9.5916, 76.5222))).toBe('0 m');
    expect(formatDistance(FAKE_CURRENT, RECENT_SEARCHES[0])).toMatch(/^\d+ m$/);
  });

  test('a kilometre and over reads as km with the trailing zero dropped', () => {
    // ~1.111 km due north.
    expect(formatDistance(at(9.5916, 76.5222), at(9.6016, 76.5222))).toBe('1.1 km');
    // ~2.223 km — one decimal that happens to be zero must not print "2.0 km".
    expect(formatDistance(at(9.5916, 76.5222), at(9.6116, 76.5222))).toBe('2.2 km');
    expect(formatDistance(at(9.5916, 76.5222), at(9.6816, 76.5222))).toBe('10 km');
  });
});

describe('the onboarding gate', () => {
  beforeEach(() => {
    useOnboarding.getState().reset();
  });

  test('skip is not an escape hatch: it authenticates nothing and finishes nothing (C14)', () => {
    useOnboarding.getState().skip();
    const s = useOnboarding.getState();
    expect(s.guest).toBe(true);
    expect(s.signedIn).toBe(false);
    // The gate only lets go of the flow on `hasOnboarded`, which Skip does not set.
    expect(s.hasOnboarded).toBe(false);
  });

  test('signing in clears guest, and only complete() opens the tabs', () => {
    useOnboarding.getState().signIn();
    expect(useOnboarding.getState().signedIn).toBe(true);
    expect(useOnboarding.getState().guest).toBe(false);
    expect(useOnboarding.getState().hasOnboarded).toBe(false);

    useOnboarding.getState().complete();
    expect(useOnboarding.getState().hasOnboarded).toBe(true);
  });

  test('the notification prompt is primed at most once', () => {
    expect(useOnboarding.getState().notifPrimingSeen).toBe(false);
    useOnboarding.getState().markNotifSeen();
    expect(useOnboarding.getState().notifPrimingSeen).toBe(true);
  });
});

describe('address book hand-off', () => {
  test('compatibility reset cannot manufacture a serviceable fixture address', () => {
    useAddresses.setState({
      addresses: [{ ...SEED_ADDRESSES[0], serviceable: true }],
      selectedId: SEED_ADDRESSES[0].id,
      nextId: 2,
    });
    useAddresses.getState().hydrateSeed();

    const s = useAddresses.getState();
    expect(s.addresses).toEqual([]);
    expect(s.selectedId).toBeNull();
    const added = useAddresses.getState().add({
      ...SEED_ADDRESSES[0],
      saveAs: 'Confirmed',
      serverAddressId: '00000000-0000-4000-8000-000000000001',
      storeId: '00000000-0000-4000-8000-000000000002',
      outletId: '00000000-0000-4000-8000-000000000003',
      serviceable: true,
    });
    expect(added.id).toBe('addr-1');
    expect(useAddresses.getState().selectedId).toBe(added.id);
  });
});
