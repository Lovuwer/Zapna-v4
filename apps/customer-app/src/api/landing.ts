import { API_BASE_URL } from './config';
import {
  isAny,
  isCardInfo,
  isPageConfigBucket,
  type HomeFeedEnvelope,
  type RailEntry,
  type SearchFacetOption,
} from './envelope';
import { useSession } from '../store/session';
import type { ProductSort } from './catalog';

/** Give up rather than hang a spinner forever when the base URL points nowhere. */
const FEED_TIMEOUT_MS = 4000;

export type FeedRequestFailureKind = 'transport' | 'http' | 'decode';

/**
 * Keeps diagnostics actionable without turning technical/client copy into visible UI.
 * `serverMessage` is populated only from a control-plane response.
 */
export class FeedRequestError extends Error {
  override name = 'FeedRequestError';

  constructor(
    public readonly kind: FeedRequestFailureKind,
    public readonly serverMessage?: string,
    cause?: unknown,
  ) {
    super(kind);
    this.cause = cause;
  }
}

/**
 * Envelopes handed back from the last-good cache after a transport failure (F-071 / F-072).
 *
 * A WeakSet rather than a field on `HomeFeedEnvelope`: that type is the shared *wire* contract
 * (`server/envelope.ts`), so a client-only marker does not belong in it — and a mark the wire
 * cannot carry is a mark a response cannot forge. `getEnvelope` clones the cached envelope
 * before marking it, so the identity is per-serve and a second failed refresh still re-renders.
 */
const staleEnvelopes = new WeakSet<HomeFeedEnvelope>();

/**
 * True when this envelope came from the last-good cache because the control plane was
 * unreachable. Serving the cache is right; saying nothing about it is not — the user pulled to
 * refresh (or opened a tab) specifically to get fresh data, and silence is indistinguishable
 * from "this is fresh".
 */
export const isStaleFeed = (feed: HomeFeedEnvelope | null | undefined): boolean =>
  feed != null && staleEnvelopes.has(feed);

export function getFeedErrorMessage(error: unknown): string | undefined {
  if (!(error instanceof FeedRequestError)) return undefined;
  const message = error.serverMessage?.trim();
  return message ? message : undefined;
}

/**
 * `AbortSignal.timeout` is NOT in React Native's AbortController polyfill — calling it on
 * device throws `TypeError: AbortSignal.timeout is not a function`. That would be caught by
 * the transport handler below and could silently serve stale cache forever, so the app would
 * look fine while never once reaching the control plane. Hand-rolled controller instead.
 */
async function fetchWithTimeout(url: string, externalSignal?: AbortSignal): Promise<Response> {
  const controller = new AbortController();
  const abortFromCaller = () => controller.abort();
  if (externalSignal?.aborted) controller.abort();
  else externalSignal?.addEventListener('abort', abortFromCaller, { once: true });
  const timer = setTimeout(() => controller.abort(), FEED_TIMEOUT_MS);
  try {
    return await fetch(url, { signal: controller.signal });
  } finally {
    clearTimeout(timer);
    externalSignal?.removeEventListener('abort', abortFromCaller);
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function isRailEntry(value: unknown): value is RailEntry {
  return (
    isRecord(value) &&
    (value.id === null || typeof value.id === 'string') &&
    typeof value.name === 'string' &&
    typeof value.image === 'string' &&
    (value.store === undefined || typeof value.store === 'boolean')
  );
}

function isFacetOption(value: unknown): value is SearchFacetOption {
  return (
    isRecord(value) &&
    typeof value.value === 'string' &&
    typeof value.label === 'string' &&
    typeof value.count === 'number' &&
    Number.isFinite(value.count)
  );
}

/**
 * Validates only the real CardInfo/Any boundary. Unknown type URLs must survive transport so
 * the registry can diagnose them in development and safely no-op in production.
 */
export function normalizeEnvelope(payload: unknown, pageId: string): HomeFeedEnvelope {
  if (!isRecord(payload) || typeof payload.request_id !== 'string' || typeof payload.page_id !== 'string' || !isRecord(payload.success)) {
    throw new FeedRequestError('decode');
  }

  const cards = payload.success.cards;
  if (!Array.isArray(cards)) throw new FeedRequestError('decode');

  const usable = cards.filter(isCardInfo);
  if (usable.length !== cards.length) {
    console.warn(`[landing] dropped ${cards.length - usable.length} malformed CardInfo value(s) on "${pageId}"`);
  }

  // Server-authored PLP composition (plp.md §5). These fields are absent on a home feed and
  // malformed entries degrade independently, never blanking the grid.
  const success: HomeFeedEnvelope['success'] = { cards: usable };
  const { configs, title, rail, facets } = payload.success;
  if (isRecord(configs)) {
    const decodedConfigs = Object.fromEntries(Object.entries(configs).flatMap(([key, value]) => {
      if (!isPageConfigBucket(value)) return [];
      return [[key, {
        config_info: value.config_info
          ? value.config_info.flatMap((card) => isRecord(card) && isAny(card.card)
            ? [{ card: card.card, relevance: card.relevance }]
            : [])
          : undefined,
      }]];
    }));
    success.configs = decodedConfigs;
  }
  if (typeof title === 'string') success.title = title;
  if (Array.isArray(rail)) success.rail = rail.filter(isRailEntry);
  if (Array.isArray(facets)) success.facets = facets.filter(isFacetOption);

  return { request_id: payload.request_id, page_id: payload.page_id, success };
}

/**
 * Fetches a tab's merchandising feed from the control plane (see `server/`).
 *
 * `tabId` is deliberately a plain `string`, not a union. WHICH tabs exist is a server
 * decision — the control plane 404s an id it does not serve. Narrowing this to a literal
 * union would put the catalogue of live tabs back in the client, which is exactly the
 * coupling this architecture exists to remove: a seasonal tab could then only ship with an
 * app release. ('all' stays the default purely as a bootstrap page id.)
 *
 * A transport failure may serve only the exact location-scoped last-good envelope. An HTTP
 * error is NOT a transport failure — the server answered — so it propagates to the caller's
 * error state rather than silently showing different content.
 */
async function getEnvelope(
  path: string,
  cacheKey: string,
  signal?: AbortSignal
): Promise<HomeFeedEnvelope> {
  let response: Response;
  try {
    response = await fetchWithTimeout(`${API_BASE_URL}${path}`, signal);
  } catch (error) {
    if (signal?.aborted) throw error;
    const cached = useSession.getState().lastFeeds[cacheKey];
    console.warn(
      `[landing] control plane unreachable for page "${cacheKey}", serving ${cached ? 'cached envelope' : 'error'}:`,
      error
    );
    if (cached) {
      const served = { ...cached };
      staleEnvelopes.add(served);
      return served;
    }
    throw new FeedRequestError('transport', undefined, error);
  }

  if (!response.ok) {
    let serverMessage: string | undefined;
    try {
      const payload: unknown = await response.json();
      if (isRecord(payload) && typeof payload.error === 'string') {
        serverMessage = payload.error;
      }
    } catch {
      // A non-JSON failure still remains a distinct HTTP failure; no client copy is invented.
    }
    throw new FeedRequestError('http', serverMessage);
  }

  let payload: unknown;
  try {
    payload = await response.json();
  } catch (error) {
    throw new FeedRequestError('decode', undefined, error);
  }
  const feed = normalizeEnvelope(payload, cacheKey);
  // Cache unconditionally. Gating this on the tab appearing in the cached session meant a
  // feed fetched before the session landed was silently never cached.
  useSession.getState().setLastFeed(cacheKey, feed);
  return feed;
}

export interface PageLocation {
  lat: number;
  lng: number;
}

export function getLanding(
  tabId: string = 'all',
  location?: PageLocation,
  signal?: AbortSignal
): Promise<HomeFeedEnvelope> {
  const locationQuery = location
    ? `&lat=${encodeURIComponent(location.lat)}&lng=${encodeURIComponent(location.lng)}`
    : '';
  const cacheKey = `home:${tabId}${
    location ? `?lat=${location.lat}&lng=${location.lng}` : ''
  }`;
  return getEnvelope(
    `/feed?tabId=${encodeURIComponent(tabId)}${locationQuery}`,
    cacheKey,
    signal
  );
}

/** Fetches any server-authored page with only an exact last-good cache fallback. */
export function getPage(
  pageId: string,
  sort?: ProductSort,
  /** The PLP's Price Drop facet. Server-applied: the grid ships as one card the client cannot filter. */
  priceDrop = false,
  location?: PageLocation,
  signal?: AbortSignal
): Promise<HomeFeedEnvelope> {
  const params = [
    sort ? `sort=${encodeURIComponent(sort)}` : '',
    priceDrop ? 'priceDrop=1' : '',
    location ? `lat=${encodeURIComponent(location.lat)}&lng=${encodeURIComponent(location.lng)}` : '',
  ].filter(Boolean);
  const query = params.length > 0 ? `&${params.join('&')}` : '';
  return getEnvelope(
    `/page?pageId=${encodeURIComponent(pageId)}${query}`,
    // Distinct options must not share a last-good entry: a cached unfiltered grid served under a
    // filtered request is the same class of lie as a chip that does nothing.
    params.length > 0 ? `${pageId}?${params.join('&')}` : pageId,
    signal
  );
}
