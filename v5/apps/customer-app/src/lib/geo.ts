// src/lib/geo.ts
import { haversineKm, type LatLng } from './serviceability';

/**
 * The APK's distance rule verbatim: under 1 km reads as whole metres, otherwise
 * kilometres on a `0.#` pattern (one decimal, trailing zero dropped).
 */
export function formatDistance(from: LatLng, to: LatLng): string {
  const km = haversineKm(from, to);
  const m = km * 1000;
  if (m < 1000) return `${Math.round(m)} m`;
  return `${Number(km.toFixed(1))} km`;
}
