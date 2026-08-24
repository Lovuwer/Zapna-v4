/**
 * Destinations a server-authored CTA is allowed to reach.
 *
 * Captured destination shapes stay exact. `/categories` comes from the Reorder empty-state CTA
 * (`reorder.md:338`); `/` from the Wishlist empty-state CTA creative, whose captured action is a
 * store-home deep link that `wishlist.md:145` maps to Zapna `/`. `/account` is the explicit [P]
 * app-owned result boundary for the de-branded OneTap membership campaign; it never opens or
 * reproduces a provider body. Adding any other route still requires a source-backed or owner-pinned
 * boundary so the client never grows a guessed catalogue of destinations.
 */
const ALLOWED_STATIC_DESTINATIONS = [
  '/categories',
  '/reorder',
  '/',
  '/search',
  '/onboarding/location',
  '/account',
  // F-036. Owner-pinned boundary, not a captured shape: the BottomBar's third option is an
  // app-authored destination (`assembleBottomBar`), and the page it opens is app-authored too
  // (`assembleDailyPicksPage`). It is listed here for the same reason `/reorder` is — a shell tab
  // the server may point an option at — and it is a tab route, so `destinationTabRoute` maps it
  // and the bar survives the tap.
  '/daily-picks',
] as const;

export type CtaDestination =
  | (typeof ALLOWED_STATIC_DESTINATIONS)[number]
  | `/category/${string}`;

/** Single navigation contract shared by every server-CTA entry point. */
export interface CtaNavigator {
  push(href: CtaDestination): void;
}

/**
 * Resolves a server CTA to a typed route, or `null` when nothing in the allow-list matches.
 *
 * `null` is the designed outcome for an unrecognised action, not a failure — `reorder.md:337`
 * requires unknown CTA actions to be disabled with a development diagnostic rather than guessed.
 * The vendor `link` is only ever compared against the allow-list; it is never parsed to select
 * local content (`reorder.md:336`).
 */
export function resolveCtaDestination(cta: { link?: string } | undefined): CtaDestination | null {
  const match = ALLOWED_STATIC_DESTINATIONS.find((destination) => destination === cta?.link);
  if (match) return match;
  if (
    typeof cta?.link === 'string' &&
    /^\/category\/[a-z0-9]+(?:-[a-z0-9]+)*$/.test(cta.link)
  ) {
    return cta.link as `/category/${string}`;
  }
  if (typeof __DEV__ !== 'undefined' && __DEV__) {
    console.warn(`[cta] no allow-listed destination for link ${JSON.stringify(cta?.link)}; CTA disabled`);
  }
  return null;
}
