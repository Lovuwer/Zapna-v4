import type { ImOfferData } from '../../api/offer';
import type { CartSnapshotRow } from '../../lib/cartSnapshot';
import type { CartBillState } from '../../store/cartBillState';
import type { CartMutation } from '../../store/cartMutation';
import type { SearchSurfaceMode } from '../../store/searchSurface';
import type {
  CartPillActiveMode,
  CartPillMode,
} from './cartPillMachine';
import type {
  CartPillSnapshotBase,
  DerivedCartPillSnapshot,
} from './cartPillTypes';
import { CART_PILL_LAYOUT } from './cartPillMotion';

export interface CartPillCopy {
  headline: string;
  itemLabel: string;
  accessibilityLabel: string;
}

const itemLabel = (count: number): string =>
  `${count} ITEM${count === 1 ? '' : 'S'}`;

/**
 * The pill's inputs from the reconciled cart. There is one bill authority, so the pill reads
 * the very snapshot the cart bill renders — `cartId` addresses the presentation-only offer,
 * whose server-authored nudge text is the pill's only copy (cart.md §5, C10). No amount
 * crosses this boundary: with no ready bill there is no cart to address, rather than a zero.
 */
export function cartPillBillInputs(state: CartBillState): { cartId?: string } {
  if (state.kind !== 'ready') return {};
  return { cartId: state.cart.cartId };
}

export function buildCartPillSnapshot(
  lines: readonly CartSnapshotRow[],
  itemCount: number,
  mutation: CartMutation | undefined
): DerivedCartPillSnapshot {
  const stackItems = lines.flatMap((line) =>
    Array.from({ length: line.qty }, (_, unit) => ({
      key: `${line.lineId}:${unit}`,
      productId: line.productId,
      variantId: line.variantId,
      name: line.name,
    }))
  );

  return { itemCount, lines, stackItems, mutation };
}

export function cartPillCopy(
  mode: CartPillActiveMode,
  snapshot: CartPillSnapshotBase,
  offer?: ImOfferData | null,
  /** The desired list has failed to reconcile; the count and the bar are not settled (F-073). */
  pending = false
): CartPillCopy {
  const items = itemLabel(snapshot.itemCount);
  // The server offer's nudge (roles/text resolved server-side). With no offer resolved
  // (degraded fetch) there is no nudge, and none may be invented — SYS-20 forbids the client
  // computing the amount the sentence would need anyway.
  const nudge = offer
    ? offer.movCrossed
      ? offer.postNudges[0]?.title.text
      : offer.progressingNudges[0]?.title.text
    : undefined;
  // F-065. The compact surface has ~58 dp of text room between its left padding and the
  // thumbnail rail — it physically cannot carry a 36-character nudge, so the bar was dropped
  // there instead. Assistive tech has no such constraint, and the offer used to be announced
  // in neither state (`MultiSegmentProgress` hides itself from the tree, and the compact label
  // was a bare "Open cart, 2 ITEMS"). It is announced in both states now.
  const spokenNudge = nudge ? `${nudge}. ` : '';
  const spokenSync = pending ? ', not up to date' : '';
  const accessibilityLabel = `${spokenNudge}Open cart, ${items}${spokenSync}`;

  if (mode === 'expanded') {
    return { headline: nudge ?? 'CART', itemLabel: items, accessibilityLabel };
  }

  return { headline: 'CART', itemLabel: items, accessibilityLabel };
}

export const isCartRoute = (pathname: string): boolean =>
  pathname === '/cart' || pathname.startsWith('/cart/');

/** The pill is a shopping-surface affordance; it must never float over onboarding. */
export const isOnboardingRoute = (pathname: string): boolean =>
  pathname === '/onboarding' || pathname.startsWith('/onboarding/');

const ACCOUNT_ROUTES = new Set([
  '/account',
  '/edit-account',
  '/profile-otp',
  '/settings',
  '/logout-options',
]);

/** Account management screens own the entire viewport and never surface shopping UI. */
export const isAccountRoute = (pathname: string): boolean => ACCOUNT_ROUTES.has(pathname);

/** Checkout and post-order surfaces own the bottom edge; the pill stays out. */
export const isCheckoutRoute = (pathname: string): boolean =>
  pathname === '/payment' || pathname === '/order' || pathname.startsWith('/order/');

/**
 * The bottom bar's own tab destinations (`bottomBarModel.destinationTabRoute`). Spelled out
 * here so the rule below reads as "every tab, plus search, plus the PLPs" rather than as an
 * arbitrary list of paths.
 */
const PILL_TAB_ROUTES = new Set<string>(['/', '/categories', '/reorder']);

/**
 * The floating cart belongs to every shopping surface: **the bottom-bar tabs, plus search,
 * plus the category PLPs**. Keep it an allowlist so a newly added full-screen flow (address,
 * checkout, account, wishlist, etc.) cannot accidentally inherit shopping chrome.
 *
 * F-074: `/reorder` used to be missing. It is a bottom-bar tab whose entire purpose is filling
 * the cart, and it was the only tab without the pill — add from Reorder and the cart changed
 * with no confirmation on screen and no way to reach the cart but switching tabs. Stating the
 * rule as "the tabs" (and pinning it with a test against `destinationTabRoute`) is what stops
 * the next tab falling through the same gap.
 */
export const isPillShoppingRoute = (pathname: string): boolean =>
  PILL_TAB_ROUTES.has(pathname) ||
  pathname === '/search' ||
  pathname === '/category' ||
  pathname.startsWith('/category/');

/** Routes where the host renders no view at all. */
export const isPillHiddenRoute = (pathname: string): boolean =>
  !isPillShoppingRoute(pathname);

/**
 * An exit animation reports its own completion — but on a route where the view is not
 * mounted, nothing is animating and nothing will ever report. The host retires the exit
 * itself, or the machine would still be `exiting` when the pill next becomes visible and
 * the (now non-empty again) cart pill would play an exit it no longer means.
 */
export const shouldFinishHiddenExit = (
  pathname: string,
  mode: CartPillMode
): boolean => isPillHiddenRoute(pathname) && mode === 'exiting';

/** Root discovery surfaces and pre-search show the empty-cart delivery nudge above their shell. */
export const shouldShowFreeDeliveryNudge = (
  pathname: string,
  mode: CartPillMode,
  searchMode: SearchSurfaceMode
): boolean =>
  (pathname === '/categories' || pathname === '/search') &&
  mode === 'hidden' &&
  searchMode === 'idle';

export function cartPillBottomOffset(pathname: string, insetBottom: number): number {
  // Category PLPs and search have no tab bar — the pill hugs the bottom edge.
  return pathname.startsWith('/category') || pathname === '/search'
    ? insetBottom + CART_PILL_LAYOUT.plpGap
    : insetBottom + CART_PILL_LAYOUT.tabBarHeight;
}

/** The empty-cart pre-nudge band sits flush — no floating gap like the pill. */
export function freeDeliveryStripBottomOffset(
  pathname: string,
  insetBottom: number
): number {
  return pathname.startsWith('/category') || pathname === '/search'
    ? insetBottom
    : insetBottom + CART_PILL_LAYOUT.tabBarHeight;
}
