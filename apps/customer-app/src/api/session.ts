import { ApiError } from './client';
import { API_BASE_URL } from './config';
import {
  canBrowseFeed,
  normalizeServiceability,
  type ServiceabilityDetails,
} from './serviceability';
import { useSession } from '../store/session';

export interface Tab {
  id: string;
  label: string;
  icon: string;
}

export interface Session {
  /** SYS-17 A1: the verdict is not a boolean — four states, and the client computes none. */
  serviceability: ServiceabilityDetails;
  tabs: Tab[];
  /** Server-issued pilot commerce scope for this confirmed address. */
  storeId?: string;
  outletId?: string;
}

const SESSION_TIMEOUT_MS = 4000;

async function fetchWithTimeout(url: string, init: RequestInit): Promise<Response> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), SESSION_TIMEOUT_MS);
  try {
    return await fetch(url, { ...init, signal: controller.signal });
  } finally {
    clearTimeout(timer);
  }
}

/** Cached sessions are only reusable for the location they were resolved for. */
export const sessionLocationKey = (lat: number, lng: number): string =>
  `${lat.toFixed(4)},${lng.toFixed(4)}`;

/**
 * Resolves what this location can be served.
 *
 * On a transport failure we reuse a session cached for THIS location if we have one. If we
 * do not, we throw rather than inventing an answer. Returning `serviceable: false` here
 * would be the app telling the user they live outside the delivery area because the network
 * happened to be down — a wrong statement about the world, not a degraded one. An HTTP error
 * throws for the same reason.
 */
export async function getSession(lat: number, lng: number): Promise<Session> {
  const key = sessionLocationKey(lat, lng);
  let response: Response;
  try {
    response = await fetchWithTimeout(`${API_BASE_URL}/session`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ lat, lng }),
    });
  } catch (error) {
    const { lastSession, lastSessionKey } = useSession.getState();
    if (lastSession && lastSessionKey === key) {
      console.warn('[session] control plane unreachable, serving cached session:', error);
      return lastSession;
    }
    console.warn('[session] control plane unreachable and no session cached for this location');
    throw error;
  }

  if (!response.ok) throw new ApiError('not_found');
  const raw = (await response.json()) as Record<string, unknown> | null;
  if (!Array.isArray(raw?.tabs)) throw new ApiError('not_found');

  // An unreadable verdict is normalised to INVALID rather than thrown (SYS-17 A3): the client
  // must have an explicit fallback branch for a status it does not know, and a throw here
  // would send it down the transport-failure path instead, which means something different.
  const session: Session = {
    serviceability: normalizeServiceability(raw.serviceability),
    tabs: raw.tabs as Tab[],
    ...(typeof raw.store_id === 'string' ? { storeId: raw.store_id } : {}),
    ...(typeof raw.outlet_id === 'string' ? { outletId: raw.outlet_id } : {}),
  };

  // A browsable verdict with nothing to show is malformed, not a renderable state — it would
  // otherwise leave the feed screen in a permanent skeleton with no tab to load.
  if (canBrowseFeed(session.serviceability.serviceabilityStatus) && session.tabs.length === 0) {
    throw new ApiError('not_found');
  }

  // The cache key is the location, so a verdict never outlives the coordinates it was resolved
  // for — SYS-17 A4-stale requires exactly that invalidation on any pin or address change.
  useSession.getState().setLastSession(session, key);
  return session;
}
