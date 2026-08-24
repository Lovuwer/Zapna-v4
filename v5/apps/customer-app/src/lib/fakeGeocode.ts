// src/lib/fakeGeocode.ts
import { STORE } from '../api/store';
import { WORLD_CENTRE } from '../api/fixtures/mapWorld';
import type { LatLng } from './serviceability';

/**
 * Reverse geocoding without a network, a maps SDK or a key: the pin's world coordinate
 * snaps to the nearest fixture POI. The 350 ms latency is there so the card's skeleton
 * is a real state the UI has to handle, not a frame that never renders.
 */

export interface Place {
  world: readonly [number, number];
  name: string;
  sub: string;
}

export const PLACES: readonly Place[] = [
  { world: [540, 780], name: 'Chungam', sub: 'Kottayam, Kerala 686001, India' },
  { world: [500, 545], name: 'Chungam Junction', sub: 'Kottayam, Kerala 686001, India' },
  { world: [960, 570], name: 'Marian Residency', sub: 'Kottayam, Kerala 686001, India' },
  { world: [960, 930], name: 'Nagampadam', sub: 'Kottayam, Kerala 686001, India' },
  { world: [555, 1180], name: 'Kodimatha', sub: 'Kottayam, Kerala 686013, India' },
  {
    world: [700, 1400],
    name: 'Kanjikuzhy Junction',
    sub: 'Kanjikuzhi, Kottayam, Kerala',
  },
];

const FAKE_LATENCY_MS = 350;

/** Nearest fixture POI, euclidean in world units. */
export function nearestPlace(world: readonly [number, number]): Place {
  let best = PLACES[0];
  let bestD = Infinity;
  for (const p of PLACES) {
    const d = (p.world[0] - world[0]) ** 2 + (p.world[1] - world[1]) ** 2;
    if (d < bestD) {
      bestD = d;
      best = p;
    }
  }
  return best;
}

export function geocode(world: readonly [number, number]): Promise<Place> {
  return new Promise((resolve) => {
    setTimeout(() => resolve(nearestPlace(world)), FAKE_LATENCY_MS);
  });
}

/**
 * The linear fake projection the address book is written through: 1 world unit ~ 0.9 m,
 * anchored on the store. At that scale the whole 1080 x 1560 world sits within ~0.9 km of
 * the store, so every pin the map can produce is serviceable — onboarding can never hand
 * the cart an address it then refuses. (The blueprint's "+/-4.4 km x +/-6.3 km, far edge
 * outside the radius" line contradicts its own 0.9 m/unit and is wrong by ~9x; the
 * constants below are the normative ones. A real "we don't deliver here" state needs a
 * coarser scale, which is a product decision, not a bug fix.)
 */
export function worldToLatLng(world: readonly [number, number]): LatLng {
  return {
    lat: STORE.lat - (world[1] - WORLD_CENTRE[1]) * 0.0000081,
    lng: STORE.lng + (world[0] - WORLD_CENTRE[0]) * 0.0000082,
  };
}

/** Exact inverse of `worldToLatLng`, used to centre app-owned map previews on a saved pin. */
export function latLngToWorld(point: LatLng): readonly [number, number] {
  return [
    WORLD_CENTRE[0] + (point.lng - STORE.lng) / 0.0000082,
    WORLD_CENTRE[1] + (STORE.lat - point.lat) / 0.0000081,
  ];
}
