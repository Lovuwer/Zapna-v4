import { useEffect } from 'react';
import { getSession, sessionLocationKey } from '../api/session';
import type { ServiceabilityDetails } from '../api/serviceability';
import { useSession } from '../store/session';

/** Read the shared verdict synchronously for an event-time gate. */
export function serviceabilityForLocation(
  lat: number | undefined,
  lng: number | undefined
): ServiceabilityDetails | null {
  if (lat === undefined || lng === undefined) return null;
  const key = sessionLocationKey(lat, lng);
  const state = useSession.getState();
  return state.lastSessionKey === key ? state.lastSession?.serviceability ?? null : null;
}

/**
 * Resolve and read the verdict for one selected location. Both cart and payment use this hook,
 * so a refreshed/degraded session in the shared store immediately closes payment as well.
 */
export function useServiceabilityVerdict(
  lat: number | undefined,
  lng: number | undefined
): ServiceabilityDetails | null {
  const key = lat === undefined || lng === undefined ? null : sessionLocationKey(lat, lng);
  const serviceability = useSession((state) =>
    key && state.lastSessionKey === key ? state.lastSession?.serviceability ?? null : null
  );

  useEffect(() => {
    if (lat === undefined || lng === undefined) return;
    void getSession(lat, lng).catch(() => {
      // No cached verdict means the selector remains null, which is the fail-closed result.
    });
  }, [lat, lng]);

  return serviceability;
}
