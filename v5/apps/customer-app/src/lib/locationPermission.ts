import { useCallback } from 'react';
import * as Location from 'expo-location';

import type { LatLng } from './serviceability';

export type PermissionOutcome = 'granted' | 'denied' | 'blocked';

export function useLocationPermission(): () => Promise<PermissionOutcome> {
  const [, requestPermission] = Location.useForegroundPermissions();

  return useCallback(async () => {
    const result = await requestPermission();
    if (result.granted) return 'granted';
    return result.canAskAgain ? 'denied' : 'blocked';
  }, [requestPermission]);
}

const FIX_TIMEOUT_MS = 10_000;

export async function currentFix(): Promise<LatLng> {
  const fix = await Promise.race([
    Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced }),
    new Promise<never>((_, reject) =>
      setTimeout(
        () => reject(new Error('customer_location_fix_timeout')),
        FIX_TIMEOUT_MS,
      ),
    ),
  ]);
  return {
    lat: fix.coords.latitude,
    lng: fix.coords.longitude,
  };
}
