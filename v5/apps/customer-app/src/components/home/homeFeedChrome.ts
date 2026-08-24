import {
  CART_PILL_LAYOUT,
  cartPillDimensions,
} from '../cart-pill/cartPillMotion';
import { tokens } from '../../theme/tokens';

function cartPillHeight(fontScale: number): number {
  return cartPillDimensions(
    CART_PILL_LAYOUT.expandedMaxWidth,
    fontScale
  ).fullHeight;
}

/**
 * The scroll tail clears only chrome that is actually present. Empty carts need one ordinary
 * content gap; a visible pill additionally reserves its font-scaled shell height.
 */
export function homeFeedBottomPadding(
  cartPillVisible: boolean,
  fontScale: number
): number {
  return cartPillVisible
    ? cartPillHeight(fontScale) + tokens.space.bannerTop
    : tokens.space.bannerTop;
}

/**
 * Block geometry for the first-paint feed placeholder (F-064).
 *
 * The placeholder used to describe a layout Home never renders — four small squares where the
 * feed puts a tinted band of picker chips, then two rails of cards with no text rows — so the
 * page reflowed the instant content landed. These are the same numbers the real widgets lay
 * out with (`ProductRail`'s peeking-card ratio, `tokens.space.feedEdge`), derived rather than
 * restated so the two cannot drift apart again.
 *
 * `chipWidth` shows two and a half picker chips across the band, matching how the tab strip
 * overflows on a phone. `cardWidth` is `ProductRail`'s own card width — the ratio applies to the
 * FULL window width there, not the padded content width, so it does the same here; deriving it
 * off content width instead made the placeholder card 9 dp narrow and the rail still jumped.
 */
export function homeSkeletonLayout(width: number, railCardRatio: number) {
  const content = Math.max(0, width - tokens.space.feedEdge * 2);
  return {
    cardWidth: Math.floor(Math.max(0, width) * railCardRatio),
    chipWidth: Math.floor(content / 2.5),
  };
}

/** Back-to-top sits above the tab bar, and above the cart pill only while that pill exists. */
export function homeBackToTopBottom(
  safeAreaBottom: number,
  cartPillVisible: boolean,
  fontScale: number
): number {
  return (
    safeAreaBottom +
    CART_PILL_LAYOUT.tabBarHeight +
    (cartPillVisible ? cartPillHeight(fontScale) : 0) +
    tokens.space.gridColumnGap
  );
}
