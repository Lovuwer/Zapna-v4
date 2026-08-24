// src/api/fixtures/onboarding.ts
import type { Address } from '../../lib/addressBook';

/**
 * Onboarding's fake backend. Every coordinate below is invented Kerala geography
 * inside the store's 6 km radius (src/api/store.ts) — an address outside it would
 * hand the app a delivery point the cart then refuses (isServiceable).
 */

/** Where the fake "current location" fix lands. ~10 m from SEED_ADDRESSES[0]. */
export const FAKE_CURRENT = { lat: 9.59409, lng: 76.5238 } as const;

/** Seeded into useAddresses the moment location permission is granted. */
export const SEED_ADDRESSES: Address[] = [
  {
    id: 'addr-0',
    type: 'house',
    saveAs: 'Home',
    building: 'Flat 4B, Marian Residency',
    street: 'Chungam Junction Road',
    area: 'Chungam, Kottayam, Kerala 686001',
    receiverName: 'Demo User',
    receiverPhone: '9000000000',
    lat: 9.594,
    lng: 76.5238, // → "10 m"
  },
  {
    id: 'addr-1',
    type: 'other',
    saveAs: 'Studio',
    building: 'Unit 7, Palm Grove Arcade',
    street: 'Kanjikuzhy Bypass',
    area: 'Kanjikuzhy, Kottayam, Kerala 686004',
    receiverName: 'Demo User',
    receiverPhone: '9000000000',
    lat: 9.556,
    lng: 76.539, // → "4.4 km"
  },
];

export interface RecentSearch {
  id: string;
  /** Bold row label. */
  title: string;
  /** Grey one-line address. */
  subtitle: string;
  lat: number;
  lng: number;
}

/** Two rows, not one — a single row exercises neither the interior divider nor the card radii. */
export const RECENT_SEARCHES: RecentSearch[] = [
  {
    id: 'rec-0',
    title: 'Nagampadam Bus Stand',
    subtitle: 'MC Road, Nagampadam, Kottayam, Kerala 686001, India',
    lat: 9.5865,
    lng: 76.5195, // → "964 m"
  },
  {
    id: 'rec-1',
    title: 'Kanjikuzhy Junction',
    subtitle: 'Kanjikuzhy, Kottayam, Kerala 686004, India',
    lat: 9.568,
    lng: 76.534, // → "3.1 km"
  },
];
