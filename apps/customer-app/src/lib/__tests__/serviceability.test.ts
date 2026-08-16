import { describe, expect, test } from 'bun:test';
import { haversineKm, distanceKm, isServiceable } from '../serviceability';
import { STORE } from '../../api/store';

describe('haversineKm', () => {
  test('is ~0 for identical points', () => {
    expect(haversineKm({ lat: 9.59, lng: 76.52 }, { lat: 9.59, lng: 76.52 })).toBeLessThan(0.001);
  });
  test('~1.11 km per 0.01° of latitude', () => {
    const d = haversineKm({ lat: 9.59, lng: 76.52 }, { lat: 9.6, lng: 76.52 });
    expect(d).toBeGreaterThan(1.0);
    expect(d).toBeLessThan(1.2);
  });
});

describe('isServiceable', () => {
  const store = { lat: STORE.lat, lng: STORE.lng, radiusKm: 6 };
  test('a point ~1 km away is serviceable', () => {
    expect(isServiceable(store, { lat: STORE.lat + 0.01, lng: STORE.lng })).toBe(true);
  });
  test('a point ~40 km away is not serviceable', () => {
    expect(isServiceable(store, { lat: STORE.lat + 0.36, lng: STORE.lng })).toBe(false);
  });
  test('exactly on the boundary is serviceable (inclusive)', () => {
    // ~6 km north ≈ 0.054° latitude
    const near = { lat: store.lat + 6 / 111.32, lng: store.lng };
    expect(isServiceable(store, near)).toBe(true);
  });
});

describe('distanceKm', () => {
  test('rounds to one decimal place', () => {
    const d = distanceKm({ lat: 9.59, lng: 76.52 }, { lat: 9.6, lng: 76.52 });
    expect(d).toBe(Math.round(d * 10) / 10);
  });
});
