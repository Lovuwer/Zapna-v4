/**
 * The single supermarket this RetailOS instance serves. Serviceability is a radius
 * from (lat,lng): an address is deliverable iff within `radiusKm` (LOCKED #21).
 * Coordinates approximate the footage's delivery area (Kottayam / Chungam, Kerala).
 */
export const STORE = {
  id: 'zapna-chungam',
  name: 'Zapna Supermarket',
  branch: 'Chungam',
  lat: 9.5916,
  lng: 76.5222,
  radiusKm: 6,
  openHour: 8, // first delivery-slot start
  closeHour: 22, // last slot ends here (last start = 20)
} as const;

export type Store = typeof STORE;
