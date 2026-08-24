export interface LatLng {
  lat: number;
  lng: number;
}

const EARTH_RADIUS_KM = 6371;
const toRad = (deg: number): number => (deg * Math.PI) / 180;

/** Great-circle distance in kilometres between two points. */
export function haversineKm(a: LatLng, b: LatLng): number {
  const dLat = toRad(b.lat - a.lat);
  const dLng = toRad(b.lng - a.lng);
  const lat1 = toRad(a.lat);
  const lat2 = toRad(b.lat);
  const h =
    Math.sin(dLat / 2) ** 2 + Math.sin(dLng / 2) ** 2 * Math.cos(lat1) * Math.cos(lat2);
  return 2 * EARTH_RADIUS_KM * Math.asin(Math.min(1, Math.sqrt(h)));
}

/** Distance rounded to one decimal, for the saved-address distance chips. */
export function distanceKm(a: LatLng, b: LatLng): number {
  return Math.round(haversineKm(a, b) * 10) / 10;
}

/** True iff `point` is within the store's delivery radius (inclusive). */
export function isServiceable(
  store: { lat: number; lng: number; radiusKm: number },
  point: LatLng
): boolean {
  return haversineKm({ lat: store.lat, lng: store.lng }, point) <= store.radiusKm;
}
