import {
  canBrowseFeed,
  canPlaceOrder,
  type ServiceabilityDetails,
  type UnserviceableBanner,
} from '../../api/serviceability';

/**
 * Home's screen state and compact-header thresholds, kept free of React Native imports so
 * they stay unit-testable under bun (same reason as `skins.ts`).
 *
 * Home never compares a `ServiceabilityStatus` itself: the browse/order boundary is SYS-17's
 * and is imported from its module (home.md §6.C.10). `NEEDS-EVIDENCE: SYS-17-E2` is open, so
 * a Home-local gate constant here would be inventing the answer.
 */

/** Scroll offset (dp) at which the compact sticky bar starts revealing. home.md §4 row 1 [P]. */
export const COLLAPSE_AT = 56;
/** Travel (dp) over which the compact bar fades/slides in. */
export const COMPACT_REVEAL_DISTANCE = 36;
/** Where the compact header's search affordance goes on tap (home.md §3.3 [P], §6.C.18). */
export const SEARCH_ROUTE = '/search';

/**
 * 0 below `COLLAPSE_AT` (full Home chrome restored), 1 once fully revealed, and it stays 1
 * however much further the feed scrolls — the bar is fixed, not parallaxed.
 */
export function compactRevealProgress(scrollY: number): number {
  const t = (scrollY - COLLAPSE_AT) / COMPACT_REVEAL_DISTANCE;
  return Math.min(1, Math.max(0, t));
}

export const isCompactRevealed = (scrollY: number): boolean =>
  compactRevealProgress(scrollY) === 1;

/** SYS-01 feed load state, independent of the SYS-17 verdict. */
export type FeedStatus = 'loading' | 'ready' | 'error';

export type HomeState =
  | 'loading'
  | 'unserviceable'
  | 'refreshing'
  | 'error'
  | 'ready'
  | 'storeClosed';

export interface HomeStateInput {
  /** `null` until the first SYS-17 verdict parses (SYS-17 B1). */
  serviceability: ServiceabilityDetails | null;
  feed: FeedStatus;
  refreshing: boolean;
}

/**
 * Exactly one state, and every status maps to one (SYS-17 B2).
 *
 * `INVALID` and any value the client cannot interpret are not browsable, so they fall out of
 * `canBrowseFeed` onto `unserviceable` — the non-orderable fallback — rather than needing a
 * branch of their own. A status with no branch would be a defect; there is no such status.
 */
export function homeState({ serviceability, feed, refreshing }: HomeStateInput): HomeState {
  // SYS-17 B1: before the first verdict, neither a serviceable feed with active checkout nor
  // an unserviceable block — a neutral pending screen.
  if (!serviceability) return 'loading';
  if (!canBrowseFeed(serviceability.serviceabilityStatus)) return 'unserviceable';
  // Refresh keeps the feed it is refreshing on screen; it is not a reload to skeleton.
  if (refreshing) return 'refreshing';
  if (feed === 'error') return 'error';
  if (feed === 'loading') return 'loading';
  return canPlaceOrder(serviceability.serviceabilityStatus) ? 'ready' : 'storeClosed';
}

/** The states that render feed cards. */
export function showsFeed(state: HomeState): boolean {
  return state === 'ready' || state === 'storeClosed' || state === 'refreshing';
}

/**
 * Whether the SYS-17 degraded banner sits above the feed. Deliberately derived from the
 * verdict alone and not from `homeState`, so a pull-to-refresh cannot make the banner blink
 * out — and so the banner stays a *sibling* of the list rather than a state that swaps it
 * (SYS-17 B2: entering or leaving this state must not remount the feed).
 */
export function showsClosedBanner(serviceability: ServiceabilityDetails | null): boolean {
  if (!serviceability) return false;
  const { serviceabilityStatus } = serviceability;
  return canBrowseFeed(serviceabilityStatus) && !canPlaceOrder(serviceabilityStatus);
}

/**
 * The banner's non-empty lines in render order. `''` means the operator left that line blank
 * (SYS-17 A4-empty) — it is omitted, never printed and never replaced by a placeholder.
 */
export function bannerLines(banner: UnserviceableBanner | null | undefined): string[] {
  return banner ? [banner.title, banner.subtitle, banner.description].filter(Boolean) : [];
}

/**
 * Last resort only. The INVALID verdict is non-browsable and may carry no banner at all, and
 * a blocking screen with no copy is not acceptable — but this is reachable *only* when the
 * server supplied nothing (home.md §6.C.9).
 */
export const UNSERVICEABLE_FALLBACK: readonly string[] = [
  'Store not available nearby',
  'Try another delivery address to see stores in your area.',
];

export function unserviceableLines(banner: UnserviceableBanner | null | undefined): string[] {
  const lines = bannerLines(banner);
  return lines.length > 0 ? lines : [...UNSERVICEABLE_FALLBACK];
}
