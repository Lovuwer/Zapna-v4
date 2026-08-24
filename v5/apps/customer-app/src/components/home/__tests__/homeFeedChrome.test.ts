import { describe, expect, test } from 'bun:test';
import {
  CART_PILL_LAYOUT,
  cartPillDimensions,
} from '../../cart-pill/cartPillMotion';
import { tokens } from '../../../theme/tokens';
import {
  homeBackToTopBottom,
  homeFeedBottomPadding,
  homeSkeletonLayout,
} from '../homeFeedChrome';

describe('Home floating-chrome clearance', () => {
  test('an empty cart leaves one content gap instead of the old fixed 160 dp tail', () => {
    expect(homeFeedBottomPadding(false, 1)).toBe(tokens.space.bannerTop);
    expect(homeFeedBottomPadding(false, 3)).toBe(tokens.space.bannerTop);
    expect(homeFeedBottomPadding(false, 1)).toBeLessThan(160);
  });

  test('a visible cart pill reserves its current font-scaled shell height', () => {
    const fontScale = 2.5;
    expect(homeFeedBottomPadding(true, fontScale)).toBe(
      cartPillDimensions(
        CART_PILL_LAYOUT.expandedMaxWidth,
        fontScale
      ).fullHeight + tokens.space.bannerTop
    );
  });

  test('back-to-top rises above the pill only while the pill is visible', () => {
    const fontScale = 2;
    const empty = homeBackToTopBottom(12, false, fontScale);
    const populated = homeBackToTopBottom(12, true, fontScale);

    expect(populated - empty).toBe(
      cartPillDimensions(
        CART_PILL_LAYOUT.expandedMaxWidth,
        fontScale
      ).fullHeight
    );
  });
});

describe('first-paint placeholder geometry (F-064)', () => {
  // 1080 px at the reference density 2.8125 — Joel's device, in dp.
  const DEVICE = 384;
  const RAIL_RATIO = 0.28;

  test('cards are the rail width, so nothing resizes when the real rail lands', () => {
    const { cardWidth } = homeSkeletonLayout(DEVICE, RAIL_RATIO);
    const content = DEVICE - tokens.space.feedEdge * 2;
    const gap = tokens.space.gridColumnGap;
    const row = (n: number) => cardWidth * n + gap * (n - 1);

    // ProductRail sizes its cards off the FULL window width. Deriving them off the padded
    // content width instead is the near-miss that leaves the rail still resizing on load.
    expect(cardWidth).toBe(Math.floor(DEVICE * RAIL_RATIO));
    expect(cardWidth).toBeGreaterThan(Math.floor(content * RAIL_RATIO));

    // The old placeholder stretched three blocks edge to edge, so the real rail's peeking
    // fourth card appeared out of nowhere on load. Three fit with room; the fourth overhangs.
    expect(row(3)).toBeLessThan(content);
    expect(row(4)).toBeGreaterThan(content);
  });

  test('the chip band shows two and a half chips, the way the tab strip overflows', () => {
    const { chipWidth } = homeSkeletonLayout(DEVICE, RAIL_RATIO);
    const content = DEVICE - tokens.space.feedEdge * 2;

    expect(chipWidth * 2).toBeLessThan(content);
    expect(chipWidth * 3).toBeGreaterThan(content);
  });

  test('a chip is wider than a rail card — the two are not the same block', () => {
    // The bug F-064 named: four small squares stood in for a band of wide picker chips.
    const { cardWidth, chipWidth } = homeSkeletonLayout(DEVICE, RAIL_RATIO);
    expect(chipWidth).toBeGreaterThan(cardWidth);
  });

  test('never returns a negative width on a degenerate viewport', () => {
    const { cardWidth, chipWidth } = homeSkeletonLayout(0, RAIL_RATIO);
    expect(cardWidth).toBe(0);
    expect(chipWidth).toBe(0);
  });
});
